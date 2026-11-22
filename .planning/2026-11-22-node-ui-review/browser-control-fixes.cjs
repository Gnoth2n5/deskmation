const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { chromium } = require('../../node_modules/.pnpm/playwright@1.62.1/node_modules/playwright');

const output = path.join(__dirname, 'control-review', 'after');
fs.mkdirSync(output, { recursive: true });

(async () => {
  const browser = await chromium.launch({
    executablePath: '/home/v25050017/.local/bin/google-chrome',
    headless: true,
    args: ['--no-sandbox'],
  });
  try {
    const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
    const errors = [];
    page.on('pageerror', (error) => errors.push(error.message));
    await page.goto('http://127.0.0.1:5173/', { waitUntil: 'networkidle' });
    await page.evaluate(async () => {
      const { default: React } = await import('/node_modules/.vite/deps/react.js');
      const { default: ReactDOM } = await import('/node_modules/.vite/deps/react-dom_client.js');
      const { NodeEditor } = await import('/src/components/editor/NodeEditor.tsx');
      const { default: catalog } = await import('/src/generated/nodeCatalog.json?import');
      const { getDefaultParameters } = await import('/src/editor/formUtils.ts');
      document.getElementById('root').style.display = 'none';
      window.go = { main: { App: {
        ListCredentials: async () => [{ id: 'bearer', name: 'Example token', type: 'httpBearerAuth' }, { id: 'header', name: 'Example header', type: 'httpHeaderAuth' }],
        GetWebhookBaseURL: async () => 'http://127.0.0.1:5678',
        PreviewExpression: async (request) => { window.lastPreview = request; return { value: 'Sample value' }; },
      } } };
      const host = document.createElement('div');
      document.body.append(host);
      const root = ReactDOM.createRoot(host);
      function Harness({ type, parameters = {}, populated = false, credentials = {} }) {
        const descriptor = catalog.find((entry) => entry.type === type);
        const [node, setNode] = React.useState({
          id: 'review-node', name: descriptor.name, type, typeVersion: 1,
          position: { x: 0, y: 0 }, credentials,
          parameters: getDefaultParameters(descriptor.properties, parameters),
        });
        window.reviewNode = node;
        const items = [{ json: { user: { profile: { email: 'user@example.com' } }, count: 2 } }];
        const result = populated ? {
          nodeId: node.id, nodeName: node.name, status: 'success', executionTime: 1000,
          data: [items], inputData: items,
        } : undefined;
        return React.createElement(NodeEditor, {
          workflow: { id: 'review', name: 'Review', active: false, nodes: [node], connections: {} },
          node, descriptor, result, running: false, stale: false, pinned: false,
          onUpdate: setNode, onClose() { window.reviewClosed = true; }, async onRun() {}, async onCancel() {}, onPin() {},
        });
      }
      let serial = 0;
      window.renderReview = (props) => root.render(React.createElement(Harness, { ...props, key: ++serial }));
    });
    const findings = {};
    const mount = async (props) => {
      await page.evaluate((props) => { window.reviewClosed = false; window.renderReview(props); }, props);
      await page.waitForSelector('.node-editor');
      await page.waitForTimeout(400);
    };
    const grid = async () => page.locator('.node-editor-grid').evaluate((element) => ({
      columns: getComputedStyle(element).gridTemplateColumns,
      rows: getComputedStyle(element).gridTemplateRows,
      children: Array.from(element.children).map((child) => {
        const rect = child.getBoundingClientRect();
        return { class: child.className, x: rect.x, y: rect.y, width: rect.width, height: rect.height };
      }),
    }));
    await mount({ type: 'deskmation.httpRequest', populated: true, parameters: { queryParameters: [{ name: 'email', value: '' }], custom: 'keep' } });
    const query = page.locator('[data-parameter-path="queryParameters"]');
    await query.scrollIntoViewIfNeeded();
    const measure = async () => query.evaluate((element) => {
      const fields = Array.from(element.querySelector('.key-value-fields').children);
      const valueField = fields[1];
      const selector = valueField.querySelector('.expression-switch');
      const rectangle = (target) => {
        const r = target.getBoundingClientRect();
        return { x: r.x, y: r.y, width: r.width, height: r.height, right: r.right, bottom: r.bottom };
      };
      return {
        name: rectangle(fields[0]), value: rectangle(valueField), selector: rectangle(selector),
        buttons: Array.from(selector.querySelectorAll('button')).map((button) => ({ text: button.textContent, ...rectangle(button), fontSize: getComputedStyle(button).fontSize })),
        selectorFits: selector.getBoundingClientRect().left >= valueField.getBoundingClientRect().left && selector.getBoundingClientRect().right <= valueField.getBoundingClientRect().right,
      };
    });
    findings.normal = await measure();
    assert.equal(findings.normal.buttons[0].height, 24);
    assert(findings.normal.selectorFits);
    await query.screenshot({ path: path.join(output, 'normal-row.png') });
    const separators = page.getByRole('separator');
    await separators.first().focus();
    for (let i = 0; i < 10; i++) await page.keyboard.press('ArrowRight');
    await separators.last().focus();
    for (let i = 0; i < 10; i++) await page.keyboard.press('ArrowLeft');
    await query.scrollIntoViewIfNeeded();
    findings.narrow = await measure();
    assert(findings.narrow.selectorFits);
    assert(findings.narrow.value.y >= findings.narrow.name.bottom);
    await query.screenshot({ path: path.join(output, 'narrow-row.png') });
    assert.equal(await page.evaluate(() => window.reviewNode.parameters.custom), 'keep');

    await mount({ type: 'deskmation.httpRequest', populated: true });
    const url = page.locator('[data-parameter-path="url"]');
    await url.getByRole('radio', { name: 'Expression', exact: true }).click();
    const input = url.locator('textarea');
    await page.waitForTimeout(50);
    assert(await input.evaluate((element) => element === document.activeElement));
    await url.getByRole('button', { name: 'Insert field', exact: true }).click();
    await input.focus();
    for (let i = 0; i < 14; i++) await page.keyboard.press('ArrowDown');
    findings.completion = await url.locator('.expression-completions').evaluate((list) => {
      const option = list.querySelector('[aria-selected="true"]');
      const bounds = list.getBoundingClientRect();
      const selected = option.getBoundingClientRect();
      return { scrollTop: list.scrollTop, selected: option.textContent, selectedIsVisible: selected.bottom <= bounds.bottom && selected.top >= bounds.top };
    });
    assert(findings.completion.selectedIsVisible);
    assert(findings.completion.scrollTop > 0);
    await url.getByRole('radio', { name: 'Expression', exact: true }).focus();
    await page.keyboard.press('ArrowLeft');
    await page.waitForTimeout(50);
    const fixed = url.getByRole('radio', { name: 'Fixed', exact: true });
    assert.equal(await fixed.getAttribute('aria-checked'), 'true');
    assert(await fixed.evaluate((element) => element === document.activeElement));
    assert.equal(await page.evaluate(() => window.reviewNode.parameters.url), 'https://httpbin.org/json');
    await url.getByRole('radio', { name: 'Expression', exact: true }).click();
    await page.waitForTimeout(50);
    await page.locator('.editor-input').getByRole('button', { name: 'Insert $json.user.profile.email', exact: true }).click();
    assert.equal(await input.inputValue(), '{{ $json.user.profile.email }}');

    const outputPane = page.locator('.editor-output');
    await outputPane.getByRole('button', { name: 'Schema', exact: true }).click();
    assert.equal(await outputPane.locator('button.schema-path').count(), 0);
    assert(await outputPane.locator('code.schema-path').count() > 0);
    findings.outputSchema = 'read-only paths';
    await page.screenshot({ path: path.join(output, 'http-node.png') });

    await mount({ type: 'deskmation.code', populated: true });
    await page.waitForSelector('.cm-editor');
    await page.locator('[data-parameter-path="jsCode"] > label').click();
    findings.codeLabel = await page.locator('.cm-content').evaluate((element) => element === document.activeElement);
    assert(findings.codeLabel);
    await page.screenshot({ path: path.join(output, 'code-node.png') });
    await page.setViewportSize({ width: 960, height: 600 });
    await mount({ type: 'deskmation.httpRequest', populated: true, parameters: { queryParameters: [{ name: 'email', value: '' }] } });
    await query.scrollIntoViewIfNeeded();
    findings.minimumWindow = await measure();
    assert(findings.minimumWindow.selectorFits);
    await query.screenshot({ path: path.join(output, 'minimum-window-row.png') });
    findings.pageErrors = errors;
    assert.deepEqual(errors, []);
    fs.writeFileSync(path.join(output, 'findings.json'), JSON.stringify(findings, null, 2));
    console.log('Control checks passed: 24 px targets, narrow rows, mode focus and keyboard selection, completion scrolling, input mapping, read-only output, and Code label focus.');
  } finally {
    await browser.close();
  }
})().catch((error) => { console.error(error); process.exitCode = 1; });
