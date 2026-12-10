const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { chromium } = require('../../node_modules/.pnpm/playwright@1.62.1/node_modules/playwright');

(async () => {
  const browser = await chromium.launch({ executablePath: '/home/v25050017/.local/bin/google-chrome', headless: true, args: ['--no-sandbox'] });
  const output = path.join(__dirname, 'screenshots');
  fs.mkdirSync(output, { recursive: true });
  try {
    const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
    const errors = [];
    page.on('pageerror', error => errors.push(error.message));
    await page.goto('http://127.0.0.1:5187/', { waitUntil: 'networkidle' });
    await page.evaluate(async () => {
      const { default: React } = await import('/node_modules/.vite/deps/react.js');
      const { default: ReactDOM } = await import('/node_modules/.vite/deps/react-dom_client.js');
      const { DatabaseConnectionsTab } = await import('/src/components/dashboard/DatabaseConnectionsTab.tsx');
      const { NodeEditor } = await import('/src/components/editor/NodeEditor.tsx');
      const { default: catalog } = await import('/src/generated/nodeCatalog.json?import');
      const { default: types } = await import('/src/generated/credentialTypes.json?import');
      document.getElementById('root').style.display = 'none';
      window.reviewConnections = [{ id: 'warehouse', name: 'Warehouse', type: 'postgresAuth', data: { host: 'db.example', database: 'warehouse', user: 'reader', password: 'fixture' } }];
      window.reviewTests = 0;
      window.go = { main: { App: {
        ListCredentials: async () => window.reviewConnections.map(({ data, ...summary }) => ({ ...summary, createdAt: '', updatedAt: '' })),
        GetCredentialTypes: async () => types,
        GetCredential: async id => window.reviewConnections.find(connection => connection.id === id),
        SaveCredential: async credential => { window.reviewConnections = [...window.reviewConnections.filter(connection => connection.id !== credential.id), credential]; },
        TestDatabaseConnection: async credential => { window.reviewTests++; if (credential.data.host === 'offline') throw new Error('Connection failed. Check the server settings.'); },
        GetNodeDatabaseConnection: async node => ({ id: '', name: node.name, type: 'postgresAuth', data: { connectionString: 'postgres://reader:fixture@legacy.example/classic' } }),
        GetWebhookBaseURL: async () => 'http://127.0.0.1:5679',
        PreviewExpression: async () => ({ value: 'sample' }),
      } } };
      const host = document.createElement('div'); document.body.append(host);
      const root = ReactDOM.createRoot(host);
      function Harness({ type, parameters = {}, credentials = {} }) {
        const descriptor = catalog.find(node => node.type === type);
        const [node, setNode] = React.useState({ id: 'node', name: descriptor.name, type, typeVersion: 1, position: { x: 0, y: 0 }, parameters, credentials });
        window.reviewNode = node;
        return React.createElement(NodeEditor, { node, descriptor, workflow: { id: 'workflow', name: 'Test', active: false, nodes: [node], connections: {} }, running: false, stale: false, pinned: false, onUpdate: setNode, onClose() {}, async onRun() {}, async onCancel() {}, onPin() {} });
      }
      window.showConnections = () => root.render(React.createElement(DatabaseConnectionsTab));
      let serial = 0;
      window.showNode = props => root.render(React.createElement(Harness, { ...props, key: ++serial }));
      window.showConnections();
    });
    await page.getByText('Warehouse', { exact: true }).waitFor();
    await page.screenshot({ path: path.join(output, 'connections.png') });
    await page.getByRole('button', { name: 'Create connection', exact: true }).click();
    await page.getByRole('button', { name: 'PostgreSQL', exact: true }).click();
    const dialog = page.getByRole('dialog', { name: 'Database connections', exact: true });
    await dialog.getByLabel('Connection name').fill('Reporting');
    await dialog.getByLabel(/^Host/).fill('db.example');
    await dialog.getByLabel(/^Database/).fill('reports');
    await dialog.getByLabel(/^User/).fill('reader');
    await dialog.getByLabel(/^Password/).fill('fixture');
    await dialog.getByRole('button', { name: 'Test connection', exact: true }).click();
    await dialog.getByRole('status').filter({ hasText: 'Connection successful' }).waitFor();
    assert(await dialog.getByRole('button', { name: 'Save connection', exact: true }).isVisible());
    await page.screenshot({ path: path.join(output, 'postgres-settings.png') });
    await dialog.getByRole('button', { name: 'Save connection', exact: true }).click();
    await page.getByText('Reporting', { exact: true }).waitFor();
    const reporting = await page.evaluate(() => window.reviewConnections.find(connection => connection.name === 'Reporting'));
    await page.locator('article').filter({ hasText: 'Reporting' }).getByRole('button', { name: 'Edit connection', exact: true }).click();
    await dialog.getByLabel(/^Host/).fill('updated.example');
    await dialog.getByRole('button', { name: 'Save connection', exact: true }).click();
    assert.equal(await page.evaluate(() => window.reviewConnections.find(connection => connection.name === 'Reporting').id), reporting.id);
    await page.getByRole('button', { name: 'Create connection', exact: true }).click();
    await page.getByRole('button', { name: 'MySQL', exact: true }).click();
    await dialog.getByLabel('Connection name').fill('Jobs');
    await dialog.getByLabel(/^Database/).fill('jobs');
    await dialog.getByLabel(/^Host/).fill('offline');
    await dialog.getByRole('button', { name: 'Test connection', exact: true }).click();
    await dialog.getByRole('alert').waitFor();
    await page.screenshot({ path: path.join(output, 'connection-error.png') });
    await dialog.getByRole('button', { name: 'Cancel', exact: true }).click();
    await page.getByRole('button', { name: 'Create connection', exact: true }).click();
    await page.getByRole('button', { name: 'SQLite', exact: true }).click();
    await dialog.getByLabel('Connection name').fill('Local file');
    await dialog.getByLabel(/^Database file/).fill('/tmp/test.db');
    await dialog.getByRole('button', { name: 'Save connection', exact: true }).click();
    await page.evaluate(id => window.showNode({ type: 'deskmation.postgres', parameters: { connectionMode: 'credential', query: 'SELECT 1' }, credentials: { postgresAuth: id } }), reporting.id);
    await page.waitForSelector('.node-editor');
    assert.equal(await page.locator('[data-parameter-path="host"]').count(), 0);
    assert.equal(await page.locator('[data-parameter-path="connectionMode"]').count(), 0);
    await page.screenshot({ path: path.join(output, 'node-connection.png') });
    await page.evaluate(() => window.showNode({ type: 'deskmation.postgres', parameters: { host: 'legacy.example', database: 'classic', user: 'reader', query: 'SELECT 1' } }));
    await page.getByRole('button', { name: 'Save as database connection', exact: true }).click();
    await dialog.getByLabel('Connection name').fill('Converted');
    await dialog.getByRole('button', { name: 'Save connection', exact: true }).click();
    await page.waitForFunction(() => window.reviewNode.parameters.connectionMode === 'credential');
    const node = await page.evaluate(() => window.reviewNode);
    assert(!('host' in node.parameters)); assert(!('password' in node.parameters)); assert.equal(node.parameters.query, 'SELECT 1');
    for (const viewport of [{ width: 1440, height: 900 }, { width: 960, height: 600 }]) {
      await page.setViewportSize(viewport);
      await page.locator('.form-credentials').getByRole('button', { name: 'Create connection', exact: true }).click();
      const overflow = await dialog.evaluate(element => element.scrollWidth > element.clientWidth + 1);
      assert.equal(overflow, false);
      await page.screenshot({ path: path.join(output, `node-dialog-${viewport.width}.png`) });
      await dialog.getByRole('button', { name: 'Cancel', exact: true }).click();
    }
    assert.deepEqual(errors, []);
    fs.writeFileSync(path.join(__dirname, 'browser-results.json'), JSON.stringify({ tests: await page.evaluate(() => window.reviewTests), profiles: await page.evaluate(() => window.reviewConnections.length), errors, converted: node.parameters }, null, 2));
    console.log('PASS: create, edit, test, failure, node selection, conversion, and narrow layouts');
  } finally { await browser.close(); }
})().catch(error => { console.error(error); process.exitCode = 1; });
