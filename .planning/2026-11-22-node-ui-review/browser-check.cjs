const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { chromium } = require('../../node_modules/.pnpm/playwright@1.62.1/node_modules/playwright');

const output = __dirname;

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
        ListCredentials: async () => [],
        GetWebhookBaseURL: async () => 'http://127.0.0.1:5678',
        PreviewExpression: async () => ({ value: 'Sample value' }),
      } } };
      const host = document.createElement('div');
      document.body.append(host);
      const root = ReactDOM.createRoot(host);
      function Harness({ type, parameters = {}, populated = false }) {
        const descriptor = catalog.find((entry) => entry.type === type);
        const [node, setNode] = React.useState({
          id: 'review-node', name: descriptor.name, type, typeVersion: 1,
          position: { x: 0, y: 0 },
          parameters: getDefaultParameters(descriptor.properties, parameters),
        });
        const items = [{ json: { user: { profile: { email: 'user@example.com' } }, count: 2 } }];
        const result = populated ? {
          nodeId: node.id, nodeName: node.name, status: 'success', executionTime: 1000,
          data: [items], inputData: items,
        } : undefined;
        return React.createElement(NodeEditor, {
          workflow: { id: 'review', name: 'Review', active: false, nodes: [node], connections: {} },
          node, descriptor, result, running: false, stale: false, pinned: false,
          onUpdate: setNode, onClose() {}, async onRun() {}, async onCancel() {}, onPin() {},
        });
      }
      let serial = 0;
      window.renderReview = (props) => root.render(React.createElement(Harness, { ...props, key: ++serial }));
    });
    const findings = {};
    const mount = async (props) => {
      await page.evaluate((props) => window.renderReview(props), props);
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
    await mount({ type: 'deskmation.httpRequest' });
    findings.http = {
      credentials: await page.locator('.form-credentials select').count(),
      parameters: await page.locator('.dynamic-form > .form-field > label').allTextContents(),
      scroll: await page.locator('.configuration-scroll').evaluate((element) => ({
        height: element.clientHeight, contentHeight: element.scrollHeight,
      })),
      grid: await grid(),
    };
    assert.equal(findings.http.credentials, 6);
    assert(findings.http.parameters.includes('Pagination mode'));
    await page.screenshot({ path: path.join(output, 'http-default.png') });
    await page.locator('.configuration-scroll').evaluate((element) => element.scrollTop = element.scrollHeight);
    await page.screenshot({ path: path.join(output, 'http-options.png') });

    await mount({ type: 'deskmation.httpRequest', parameters: { url: '' } });
    await page.getByRole('button', { name: 'Execute step', exact: true }).click();
    findings.validation = {
      alert: await page.getByRole('alert').innerText(),
      invalidFields: await page.locator('.configuration-scroll [aria-invalid="true"]').count(),
      focus: await page.evaluate(() => document.activeElement.textContent),
      url: await page.locator('.form-field').filter({ has: page.locator('label', { hasText: /^URL/ }) }).evaluate((element) => ({
        y: element.getBoundingClientRect().y,
        scrollBottom: element.closest('.configuration-scroll').getBoundingClientRect().bottom,
      })),
    };
    assert.equal(findings.validation.invalidFields, 0);
    assert(findings.validation.alert.includes('URL is required'));
    await page.screenshot({ path: path.join(output, 'http-validation.png') });

    await mount({ type: 'deskmation.httpRequest', parameters: { queryParameters: [{ name: 'userId', value: '{{ $json.user.id }}' }] }, populated: true });
    const query = page.locator('.dynamic-form > .form-field').filter({ has: page.locator('label', { hasText: 'Query Parameters' }) });
    await query.scrollIntoViewIfNeeded();
    findings.keyValue = await query.evaluate((element) => ({
      fieldWidth: element.clientWidth,
      scrollWidth: element.scrollWidth,
      inputs: Array.from(element.querySelectorAll('input')).map((input) => ({
        width: input.getBoundingClientRect().width,
        right: input.getBoundingClientRect().right,
        label: input.labels.length,
      })),
      right: element.getBoundingClientRect().right,
      expressionControls: element.querySelectorAll('.expression-switch, .expression-preview').length,
    }));
    assert.equal(findings.keyValue.expressionControls, 0);
    await page.screenshot({ path: path.join(output, 'http-key-value.png') });

    await mount({ type: 'deskmation.webhookTrigger' });
    await page.waitForSelector('.node-editor-grid > label');
    findings.webhook = { grid: await grid(), url: await page.locator('.node-editor-grid > label input').inputValue() };
    assert.equal(findings.webhook.grid.children.length, 6);
    assert.equal(findings.webhook.grid.children[3].width, 8);
    assert(findings.webhook.grid.children[5].y > findings.webhook.grid.children[0].y);
    await page.screenshot({ path: path.join(output, 'webhook-layout.png') });

    await mount({ type: 'deskmation.formTrigger', parameters: { path: 'review-form' } });
    await page.waitForSelector('.node-editor-grid > label');
    findings.form = { grid: await grid(), testAction: await page.getByRole('button', { name: 'Listen for test event', exact: true }).count() };
    assert.equal(findings.form.grid.children[3].width, 8);
    await page.screenshot({ path: path.join(output, 'form-layout.png') });

    await mount({ type: 'deskmation.set', populated: true, parameters: { assignments: [{ name: 'total', type: 'number', numberValue: 42 }] } });
    const assignments = page.locator('.dynamic-form > .form-field').filter({ has: page.locator('label', { hasText: 'Typed assignments' }) });
    await assignments.scrollIntoViewIfNeeded();
    findings.assignments = await assignments.innerText();
    assert(findings.assignments.includes('Rule'));
    await page.screenshot({ path: path.join(output, 'set-assignments.png') });

    await mount({ type: 'deskmation.code', populated: true });
    findings.code = await page.locator('.form-code').evaluate((element) => ({
      tag: element.tagName, width: element.clientWidth, height: element.clientHeight,
    }));
    await page.screenshot({ path: path.join(output, 'code-editor.png') });
    await page.setViewportSize({ width: 1280, height: 720 });
    findings.code1280 = await page.locator('.form-code').evaluate((element) => ({ width: element.clientWidth, height: element.clientHeight }));
    await page.screenshot({ path: path.join(output, 'code-1280.png') });
    await page.setViewportSize({ width: 1024, height: 768 });
    findings.code1024 = await grid();
    await page.screenshot({ path: path.join(output, 'code-1024.png') });
    findings.pageErrors = errors;
    assert.deepEqual(errors, []);
    fs.writeFileSync(path.join(output, 'browser-findings.json'), JSON.stringify(findings, null, 2));
    console.log(JSON.stringify(findings, null, 2));
  } finally {
    await browser.close();
  }
})().catch((error) => { console.error(error); process.exitCode = 1; });
