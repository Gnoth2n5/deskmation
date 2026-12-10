const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { chromium } = require('../../node_modules/.pnpm/playwright@1.62.1/node_modules/playwright');

const output = path.join(__dirname, 'after');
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
    await mount({ type: 'deskmation.webhookTrigger' });
    assert.equal(await page.getByLabel('Test URL', { exact: true }).inputValue(), 'http://127.0.0.1:5678/webhook-test/my-webhook');
    assert.equal(await page.getByLabel('Production URL', { exact: true }).inputValue(), 'http://127.0.0.1:5678/webhook/my-webhook');
    findings.webhook = await grid();
    assert.equal(findings.webhook.children.length, 5);
    assert(findings.webhook.children[2].width > 300);
    assert.equal(findings.webhook.children[4].y, findings.webhook.children[0].y);
    await page.evaluate(() => Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { writeText: async (value) => { window.copiedText = value; } } }));
    await page.getByRole('button', { name: 'Copy URL', exact: true }).first().click();
    assert((await page.evaluate(() => window.copiedText)).includes('/webhook-test/'));
    await page.screenshot({ path: path.join(output, 'webhook.png') });

    await mount({ type: 'deskmation.formTrigger', parameters: { path: 'example' } });
    findings.form = await grid();
    assert.equal(findings.form.children.length, 5);
    assert(findings.form.children[2].width > 300);

    await mount({ type: 'deskmation.httpRequest', parameters: { custom: 'keep', paginationStart: 7, cursorPath: 'saved.cursor' } });
    assert(await page.getByRole('textbox', { name: /^URL/ }).isVisible());
    assert.equal(await page.locator('.form-credentials select').count(), 1);
    assert.equal(await page.getByLabel('Authentication', { exact: true }).inputValue(), '');
    findings.http = await page.locator('.configuration-scroll').evaluate((element) => ({ height: element.clientHeight, contentHeight: element.scrollHeight }));
    await page.screenshot({ path: path.join(output, 'http-default.png') });
    await page.getByRole('textbox', { name: /^URL/ }).fill('https://example.com');
    let saved = await page.evaluate(() => window.reviewNode);
    assert.equal(saved.parameters.custom, 'keep');
    assert.equal(saved.parameters.paginationStart, 7);
    assert.equal(saved.parameters.cursorPath, 'saved.cursor');
    await page.getByText('Options', { exact: true }).click();
    assert.equal(await page.getByLabel('Pagination mode', { exact: true }).count(), 0);
    await page.getByLabel('Auto-Pagination', { exact: true }).check();
    await page.getByLabel('Pagination mode', { exact: true }).selectOption('cursor');
    assert(await page.getByLabel('Response cursor path', { exact: true }).isVisible());
    assert.equal(await page.getByLabel('Start value', { exact: true }).count(), 0);
    assert.equal(await page.getByLabel('Next Page URL Path', { exact: true }).count(), 0);

    await mount({ type: 'deskmation.httpRequest', credentials: { httpBearerAuth: 'bearer', httpHeaderAuth: 'header' } });
    assert.equal(await page.getByLabel('Authentication', { exact: true }).inputValue(), 'multiple');
    await page.getByRole('textbox', { name: /^URL/ }).fill('https://example.com/kept');
    saved = await page.evaluate(() => window.reviewNode);
    assert.deepEqual(saved.credentials, { httpBearerAuth: 'bearer', httpHeaderAuth: 'header' });
    await page.getByLabel('Authentication', { exact: true }).selectOption('httpBearerAuth');
    saved = await page.evaluate(() => window.reviewNode);
    assert.deepEqual(saved.credentials, { httpBearerAuth: 'bearer' });

    await mount({ type: 'deskmation.httpRequest', parameters: { url: '' } });
    await page.getByRole('button', { name: 'Execute step', exact: true }).click();
    await page.waitForTimeout(100);
    assert.equal(await page.locator('[aria-invalid="true"]').count(), 1);
    assert.equal(await page.getByRole('textbox', { name: /^URL/ }).getAttribute('aria-invalid'), 'true');
    assert.equal(await page.getByRole('textbox', { name: /^URL/ }).evaluate((element) => document.activeElement === element), true);
    await page.getByRole('textbox', { name: /^URL/ }).fill('https://example.com');
    assert.equal(await page.locator('[aria-invalid="true"]').count(), 0);
    await page.screenshot({ path: path.join(output, 'http-validation.png') });

    await mount({ type: 'deskmation.httpRequest', populated: true, parameters: { queryParameters: [{ name: 'email', value: '' }] } });
    const query = page.locator('.form-field').filter({ has: page.locator('label', { hasText: 'Query Parameters (Key-Value Builder)' }) });
    await query.getByLabel('Value', { exact: true }).focus();
    await page.locator('.editor-input').getByRole('button', { name: 'Schema', exact: true }).click();
    await page.locator('.editor-input').getByRole('button', { name: 'Insert $json.user.profile.email', exact: true }).click();
    assert.equal(await query.locator('textarea').inputValue(), '{{ $json.user.profile.email }}');
    await page.waitForTimeout(500);
    assert.equal(await page.evaluate(() => window.lastPreview.expression), '{{ $json.user.profile.email }}');
    await query.getByRole('button', { name: 'Add row', exact: true }).click();
    await page.locator('.editor-input').getByRole('button', { name: 'Insert $json.count', exact: true }).dragTo(query.locator('textarea'));
    saved = await page.evaluate(() => window.reviewNode);
    assert.equal(saved.parameters.queryParameters.length, 2);
    assert.equal(saved.parameters.queryParameters[0].value, '{{ $json.count }}');
    await page.waitForTimeout(500);
    await page.screenshot({ path: path.join(output, 'http-mapping.png') });

    await mount({ type: 'deskmation.set', populated: true, parameters: { assignments: [{ name: 'total', type: 'number', numberValue: 42 }], fields: '{"legacy":true}', fieldsList: [{ name: 'keep', value: 'yes' }] } });
    assert.equal(await page.getByRole('button', { name: 'Add field', exact: true }).count(), 1);
    assert.equal(await page.getByRole('button', { name: 'Add rule', exact: true }).count(), 0);
    await page.getByRole('textbox', { name: /^Field path/ }).fill('result.total');
    saved = await page.evaluate(() => window.reviewNode);
    assert.equal(saved.parameters.fields, '{"legacy":true}');
    assert.deepEqual(saved.parameters.fieldsList, [{ name: 'keep', value: 'yes' }]);
    await page.screenshot({ path: path.join(output, 'set-fields.png') });

    await mount({ type: 'deskmation.code', populated: true, parameters: { jsCode: 'return $json;' } });
    await page.waitForSelector('.cm-editor');
    const code = page.getByRole('textbox', { name: 'JavaScript code', exact: true });
    await code.click();
    await page.keyboard.press('Control+End');
    await page.keyboard.type('\n// edited');
    assert((await page.evaluate(() => window.reviewNode.parameters.jsCode)).includes('// edited'));
    await page.getByRole('button', { name: 'Expand editor', exact: true }).click();
    assert((await code.boundingBox()).width > 1000);
    await page.getByRole('button', { name: 'Collapse editor', exact: true }).click();
    assert((await page.evaluate(() => window.reviewNode.parameters.jsCode)).includes('// edited'));
    await code.focus();
    await page.keyboard.press('Control+z');
    assert.equal(await page.evaluate(() => window.reviewNode.parameters.jsCode), 'return $json;');
    await page.keyboard.press('Control+Space');
    await page.locator('.cm-tooltip-autocomplete').waitFor({ state: 'visible', timeout: 5000 });
    await page.keyboard.press('Escape');
    assert.equal(await page.evaluate(() => window.reviewClosed), false);
    await page.screenshot({ path: path.join(output, 'code-editor.png') });
    await page.setViewportSize({ width: 1024, height: 768 });
    await page.screenshot({ path: path.join(output, 'code-1024.png') });
    findings.pageErrors = errors;
    assert.deepEqual(errors, []);
    fs.writeFileSync(path.join(output, 'browser-findings.json'), JSON.stringify(findings, null, 2));
    console.log('Browser checks passed: trigger layout and URLs, HTTP configuration, saved values, nested mapping, validation, assignments, and Code editing.');
  } finally {
    await browser.close();
  }
})().catch((error) => { console.error(error); process.exitCode = 1; });
