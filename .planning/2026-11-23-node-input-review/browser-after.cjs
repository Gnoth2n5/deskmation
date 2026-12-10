const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { chromium } = require('../../node_modules/.pnpm/playwright@1.62.1/node_modules/playwright');

(async () => {
  const browser = await chromium.launch({
    executablePath: '/home/v25050017/.local/bin/google-chrome',
    headless: true,
    args: ['--no-sandbox'],
  });
  try {
    const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
    const errors = [];
    const output = path.join(__dirname, 'after');
    fs.mkdirSync(output, { recursive: true });
    page.on('pageerror', error => errors.push(error.message));
    await page.goto('http://127.0.0.1:5187/', { waitUntil: 'networkidle' });
    await page.evaluate(async () => {
      const { default: React } = await import('/node_modules/.vite/deps/react.js');
      const { default: ReactDOM } = await import('/node_modules/.vite/deps/react-dom_client.js');
      const { NodeEditor } = await import('/src/components/editor/NodeEditor.tsx');
      const { default: catalog } = await import('/src/generated/nodeCatalog.json?import');
      const { getDefaultParameters } = await import('/src/editor/formUtils.ts');
      document.getElementById('root').style.display = 'none';
      window.go = { main: { App: {
        ListCredentials: async () => [],
        ListDataTables: async () => [],
        ListWorkflows: async () => [],
        GetWebhookBaseURL: async () => 'http://127.0.0.1:5679',
        PreviewExpression: async () => ({ value: 'Sample value' }),
      } } };
      const host = document.createElement('div');
      document.body.append(host);
      const root = ReactDOM.createRoot(host);
      let serial = 0;
      function Harness({ type, parameters = {}, credentials = {}, typeVersion = 2 }) {
        const descriptor = catalog.find(entry => entry.type === type);
        const [node, setNode] = React.useState({
          id: 'review-node', name: descriptor.name, type, typeVersion,
          position: { x: 0, y: 0 }, credentials,
          parameters: getDefaultParameters(descriptor.properties || [], parameters),
        });
        window.reviewNode = node;
        return React.createElement(NodeEditor, {
          workflow: { id: 'review', name: 'Review', active: false, nodes: [node], connections: {} },
          node, descriptor, running: false, stale: false, pinned: false,
          onUpdate: setNode, onClose() {}, async onRun() {}, async onCancel() {}, onPin() {},
        });
      }
      window.reviewCatalog = catalog;
      window.renderReview = props => root.render(React.createElement(Harness, { ...props, key: ++serial }));
    });
    const mount = async props => {
      await page.evaluate(props => window.renderReview(props), props);
      await page.waitForFunction(type => document.querySelector('.configuration-scroll input')?.value === window.reviewCatalog.find(n => n.type === type).name, props.type);
      await page.waitForTimeout(150);
    };
    const measure = async () => page.locator('.configuration-scroll').evaluate(element => {
      const shown = field => {
        for (let parent = field.parentElement; parent && parent !== element; parent = parent.parentElement) {
          if (parent instanceof HTMLDetailsElement && !parent.open) return false;
        }
        return true;
      };
      const fields = Array.from(element.querySelectorAll('[data-parameter-path]'));
      return {
        activeFields: fields.map(field => field.dataset.parameterPath),
        expandedFields: fields.filter(shown).map(field => field.dataset.parameterPath),
        labels: fields.map(field => field.querySelector(':scope > label')?.textContent),
        credentialSelects: element.querySelectorAll('.form-credentials select').length,
        height: element.clientHeight,
        contentHeight: element.scrollHeight,
      };
    });
    const defaults = [];
    const catalog = await page.evaluate(() => window.reviewCatalog.map(node => ({ type: node.type, name: node.name, count: (node.properties || []).length })));
    for (const node of catalog) {
      await mount({ type: node.type });
      defaults.push({ ...node, ...await measure() });
    }
    assert.equal(defaults.length, 38);
    const cases = [
      ['data-table-get', 'deskmation.dataTable', { operation: 'get' }],
      ['data-table-delete', 'deskmation.dataTable', { operation: 'delete' }],
      ['merge-append', 'deskmation.merge', { mode: 'append' }],
      ['merge-fields', 'deskmation.merge', { mode: 'fields', inputCount: 3 }],
      ['respond-text', 'deskmation.respondToWebhook', { responseType: 'text' }],
      ['respond-binary', 'deskmation.respondToWebhook', { responseType: 'binary' }],
      ['webhook-node-response', 'deskmation.webhookTrigger', { responseMode: 'node' }],
      ['webhook-header-credential', 'deskmation.webhookTrigger', { authentication: 'header' }, { httpHeaderAuth: 'review-header' }],
      ['spreadsheet-write-binary', 'deskmation.spreadsheet', { operation: 'writeToFile', sourceMode: 'binary', binaryProperty: 'report' }],
      ['spreadsheet-read-xlsx', 'deskmation.spreadsheet', { operation: 'readFromFile', fileFormat: 'xlsx' }],
      ['crypto-base64-binary', 'deskmation.crypto', { action: 'base64Encode', binaryData: true }],
      ['date-custom-then-difference', 'deskmation.dateTime', { action: 'timeBetween', format: 'custom' }],
      ['date-round', 'deskmation.dateTime', { action: 'roundDate' }],
      ['item-lists-sort', 'deskmation.itemLists', { operation: 'sort', sortFields: [{ field: 'name', order: 'asc' }] }],
      ['if-exists', 'deskmation.if', { conditions: [{ field: 'value', operation: 'exists', value: 'unused', type: 'auto', ignoreCase: false }] }],
      ['filter-empty', 'deskmation.filter', { conditions: [{ field: 'value', operation: 'isEmpty', value: 'unused', type: 'auto', ignoreCase: false }] }],
      ['switch-exists', 'deskmation.switch', { rules: [{ field: 'value', operation: 'exists', value: 'unused', type: 'auto', ignoreCase: false, label: 'Present' }] }],
      ['postgres-credential', 'deskmation.postgres', {}, { postgresAuth: 'review-database' }],
      ['mysql-credential', 'deskmation.mysql', {}, { mysqlAuth: 'review-database' }],
      ['email-credential', 'deskmation.emailSend', {}, { smtp: 'review-mail' }],
      ['http-two-bodies', 'deskmation.httpRequest', { method: 'POST', sendBody: true, sendBinary: true }],
    ];
    const states = {};
    for (const [key, type, parameters, credentials] of cases) {
      await mount({ type, parameters, credentials });
      states[key] = await measure();
      if (['merge-append', 'respond-text', 'spreadsheet-write-binary', 'crypto-base64-binary', 'item-lists-sort', 'if-exists'].includes(key)) {
        await page.screenshot({ path: path.join(output, key + '.png') });
      }
    }
    assert(!states['merge-append'].activeFields.includes('joinMode'));
    assert(!states['respond-binary'].activeFields.includes('responseText'));
    assert(!states['spreadsheet-write-binary'].activeFields.includes('binaryProperty'));
    assert(states['spreadsheet-write-binary'].activeFields.includes('_outputBinaryField'));
    assert(!states['if-exists'].activeFields.includes('conditions.0.value'));
    assert(!states['postgres-credential'].activeFields.includes('connectionString'));
    assert(!states['webhook-header-credential'].activeFields.includes('value'));
    assert(states['date-round'].activeFields.includes('unit'));
    assert(states['date-round'].activeFields.includes('format'));
    assert(!states['item-lists-sort'].activeFields.includes('sortField'));
    assert(!states['http-two-bodies'].activeFields.includes('body'));
    await mount({ type: 'deskmation.httpRequest', parameters: { method: 'POST', sendBody: true, body: 'keep', custom: 'keep' } });
    await page.locator('[data-parameter-path="_bodyMode"] select').selectOption('binary');
    await page.waitForSelector('[data-parameter-path="uploadSource"] select');
    let saved = await page.evaluate(() => window.reviewNode);
    assert.equal(saved.parameters.sendBinary, true);
    assert.equal(saved.parameters.sendBody, false);
    assert.equal(saved.parameters.body, 'keep');
    assert.equal(saved.parameters.custom, 'keep');
    assert(!Object.keys(saved.parameters).some(key => key.startsWith('_')));
    await page.locator('[data-parameter-path="uploadSource"] select').selectOption('path');
    await page.waitForSelector('[data-parameter-path="binaryFilePath"] input');
    assert.equal(await page.locator('[data-parameter-path="inputBinaryField"]').count(), 0);
    await mount({ type: 'deskmation.postgres', parameters: { connectionString: 'postgres://localhost/saved' }, credentials: { postgresAuth: 'saved' } });
    await page.locator('[data-parameter-path="connectionMode"] select').selectOption('credential');
    saved = await page.evaluate(() => window.reviewNode);
    assert.equal(saved.parameters.connectionString, 'postgres://localhost/saved');
    assert.equal(saved.credentials.postgresAuth, 'saved');
    assert.equal(await page.locator('[data-parameter-path="connectionString"]').count(), 0);
    await mount({ type: 'deskmation.set', parameters: { assignments: [{ name: 'value', type: 'number', numberValue: 2 }], fields: '{"value":3}' } });
    await page.locator('[data-parameter-path="_fieldEditor"] select').selectOption('json');
    saved = await page.evaluate(() => window.reviewNode);
    assert.equal(saved.parameters.assignments[0].numberValue, 2);
    assert.equal(saved.parameters.fieldEditor, 'json');
    assert.equal(await page.locator('[data-parameter-path="assignments"]').count(), 0);
    await mount({ type: 'deskmation.scheduleTrigger', parameters: { rule: 'everyWeek', hour: 9, minute: 30 } });
    await page.locator('[data-parameter-path="_scheduleTime"] input').fill('14:45');
    saved = await page.evaluate(() => window.reviewNode);
    assert.equal(saved.parameters.hour, 14);
    assert.equal(saved.parameters.minute, 45);
    assert.equal(await page.locator('[data-parameter-path="weekday"] option').first().innerText(), 'Sunday');
    await page.screenshot({ path: path.join(output, 'weekly-schedule.png') });
    for (const [type, name, parameters] of [
      ['deskmation.emailSend', 'email', {}],
      ['deskmation.wait', 'duration', { mode: 'interval' }],
      ['deskmation.dateTime', 'round', { action: 'roundDate' }],
      ['deskmation.spreadsheet', 'spreadsheet', { operation: 'writeToFile', sourceMode: 'binary' }],
    ]) {
      await mount({ type, parameters });
      await page.screenshot({ path: path.join(output, name + '-1440.png') });
      await page.setViewportSize({ width: 960, height: 600 });
      const overflow = await page.locator('.configuration-scroll').evaluate(element => element.scrollWidth > element.clientWidth + 1);
      assert.equal(overflow, false, type + ' overflows');
      await page.screenshot({ path: path.join(output, name + '-960.png') });
      await page.setViewportSize({ width: 1440, height: 900 });
    }
    const findings = { defaults, states, pageErrors: errors };
    fs.writeFileSync(path.join(output, 'browser-findings.json'), JSON.stringify(findings, null, 2));
    assert.deepEqual(errors, []);
    console.log(JSON.stringify({ nodes: defaults.length, states: cases.length, pageErrors: errors }));
  } finally {
    await browser.close();
  }
})().catch(error => { console.error(error); process.exitCode = 1; });
