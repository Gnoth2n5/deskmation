const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { chromium } = require('../../node_modules/.pnpm/playwright@1.62.1/node_modules/playwright');

(async () => {
  const browser = await chromium.launch({ executablePath: '/home/v25050017/.local/bin/google-chrome', headless: true, args: ['--no-sandbox'] });
  try {
    const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
    const errors = [];
    page.on('pageerror', error => errors.push(error.message));
    await page.goto('http://127.0.0.1:5187/', { waitUntil: 'networkidle' });
    await page.evaluate(async () => {
      const { default: React } = await import('/node_modules/.vite/deps/react.js');
      const { default: ReactDOM } = await import('/node_modules/.vite/deps/react-dom_client.js');
      const { SettingsTab } = await import('/src/components/dashboard/SettingsTab.tsx');
      document.getElementById('root').style.display = 'none';
      window.settingsTestMode = 'fail';
      window.tableLoads = 0;
      window.go = { main: { App: {
        IsAutoStartEnabled: async () => false,
        Notify: async () => { await new Promise(resolve => setTimeout(resolve, 400)); if (window.settingsTestMode === 'fail') throw new Error('Notifications are disabled. Allow notifications in system settings.'); },
        ListDataTables: async () => { window.tableLoads++; return []; },
      } } };
      const host = document.createElement('div'); document.body.append(host);
      ReactDOM.createRoot(host).render(React.createElement(SettingsTab, { workflows: [] }));
    });
    const test = page.getByRole('button', { name: 'Test notification', exact: true });
    await test.click();
    assert(await test.isDisabled());
    await page.getByRole('alert').filter({ hasText: 'Notifications are disabled' }).waitFor();
    assert(await test.isEnabled());
    await test.scrollIntoViewIfNeeded();
    await page.screenshot({ path: path.join(__dirname, 'notification-error.png') });
    await page.evaluate(() => window.settingsTestMode = 'success');
    await test.click();
    await page.getByRole('status').filter({ hasText: 'Notification sent.' }).waitFor();
    await test.scrollIntoViewIfNeeded();
    await page.screenshot({ path: path.join(__dirname, 'notification-success.png') });
    assert.equal(await page.evaluate(() => window.tableLoads), 0);
    const tables = page.locator('section.data-tables').filter({ has: page.getByRole('heading', { name: 'Data tables', exact: true }) });
    await tables.scrollIntoViewIfNeeded();
    assert((await tables.innerText()).includes('Optional local storage'));
    await page.screenshot({ path: path.join(__dirname, 'optional-tables.png') });
    await tables.locator('summary').click();
    await page.getByRole('button', { name: 'Create table', exact: true }).waitFor();
    assert.equal(await page.evaluate(() => window.tableLoads), 1);
    assert.deepEqual(errors, []);
    fs.writeFileSync(path.join(__dirname, 'browser-results.json'), JSON.stringify({ errors, tableLoads: 1, deliveryFeedback: true }, null, 2));
    console.log('PASS: pending, error, retry, success, and optional table editor');
  } finally { await browser.close(); }
})().catch(error => { console.error(error); process.exitCode = 1; });
