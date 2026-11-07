const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { chromium } = require(
	path.join(
		__dirname,
		'../../../node_modules/.pnpm/playwright-core@1.62.1/node_modules/playwright-core',
	),
);
const phase = process.argv[2];
const owned = process.argv[3];
assert(owned && path.basename(owned).startsWith('deskmation-m5-'));

const node = (id, type, x, y, parameters = {}) => ({
	id,
	name: id,
	type,
	typeVersion: 1,
	position: { x, y },
	parameters,
});
const target = (id) => ({ node: id, type: 'main', index: 0 });
const branches = {
	id: 'native-branch-round-trip',
	name: 'Native branch round trip',
	active: false,
	nodes: [
		node('start', 'deskmation.manualTrigger', 0, 100),
		node('seed', 'deskmation.set', 300, 100, { fields: '{"route":"r2","ok":true}' }),
		node('if', 'deskmation.if', 600, 100, { field: 'ok', operation: 'equals', value: 'true' }),
		node('switch', 'deskmation.switch', 900, 100, {
			rules: [0, 1, 2, 3].map((output) => ({
				output,
				field: 'route',
				operation: 'equals',
				value: `r${output}`,
			})),
		}),
		...[0, 1, 2, 3, 4].map((port) =>
			node(`target-${port}`, 'deskmation.set', 1200, port * 120, { fields: `{"port":${port}}` }),
		),
		node('false-target', 'deskmation.set', 900, 650, { fields: '{"falseBranch":true}' }),
	],
	connections: {
		start: { main: [[target('seed')]] },
		seed: { main: [[target('if')]] },
		if: { main: [[target('switch')], [target('false-target')]] },
		switch: { main: [0, 1, 2, 3, 4].map((port) => [target(`target-${port}`)]) },
	},
};

let browser;
(async () => {
	browser = await chromium.connectOverCDP('http://127.0.0.1:9227');
	const page = browser.contexts()[0].pages()[0];
	assert(page, 'No native WebView2 page is present');
	const errors = [];
	const alerts = [];
	page.on('pageerror', (error) => errors.push(error.message));
	page.on('dialog', async (dialog) => {
		if (dialog.type() === 'alert') alerts.push(dialog.message());
		await dialog.accept();
	});
	await page.waitForFunction(() => Boolean(window.go?.main?.App?.GetWorkflow));
	const expectedAssets = fs
		.readdirSync(path.join(__dirname, '../../../deskmation/frontend/dist/assets'))
		.filter((name) => /^index-.*\.js$/.test(name));
	assert.equal(expectedAssets.length, 1);
	const asset = await page.locator('script[type="module"]').getAttribute('src');
	assert(
		asset.endsWith(`/${expectedAssets[0]}`),
		'Native assets differ from the frozen frontend build',
	);
	await page.getByRole('region', { name: 'Workflow list', exact: true }).waitFor();
	const call = (name, args = []) =>
		page.evaluate(({ name, args }) => window.go.main.App[name](...args), { name, args });
	const back = async () => {
		await page.getByRole('button', { name: 'Back to workflows', exact: true }).click();
		await page.getByRole('region', { name: 'Workflow list', exact: true }).waitFor();
	};
	const savedBranches = async () => {
		const saved = await call('GetWorkflow', [branches.id]);
		assert.deepEqual(saved.connections, branches.connections);
		assert.deepEqual(
			saved.nodes.map((item) => item.position),
			branches.nodes.map((item) => item.position),
		);
		assert.deepEqual(
			saved.nodes.map((item) => item.parameters),
			branches.nodes.map((item) => item.parameters),
		);
	};
	if (phase === 'initial') {
		const initial = await call('GetDefaultWorkflow');
		const initialManual = initial.nodes.find((item) => item.type === 'deskmation.manualTrigger');
		console.log(
			JSON.stringify({ initialDefault: initial.id, manualParameters: initialManual?.parameters }),
		);
		await page.getByRole('button', { name: `Open workflow ${initial.name}`, exact: true }).click();
		await page.getByRole('button', { name: 'Save workflow', exact: true }).click();
		await back();
		assert.equal((await call('GetWorkflow', [initial.id])).nodes.length, initial.nodes.length);
		await page.getByRole('button', { name: 'Add workflow', exact: true }).click();
		await page.getByRole('textbox', { name: 'Workflow name', exact: true }).fill('Native UI local');
		await page.getByRole('button', { name: 'Save workflow', exact: true }).click();
		await back();
		await page.getByRole('button', { name: 'Open workflow Native UI local', exact: true }).click();
		assert.equal(
			await page.getByRole('textbox', { name: 'Workflow name', exact: true }).inputValue(),
			'Native UI local',
		);
		await page.getByRole('button', { name: 'Test workflow', exact: true }).click();
		await page.getByRole('region', { name: 'Execution output JSON', exact: true }).waitFor();
		await back();
		await page
			.getByRole('region', { name: 'Workflow list', exact: true })
			.locator('input[type=file]')
			.setInputFiles({
				name: 'local-branches.json',
				mimeType: 'application/json',
				buffer: Buffer.from(JSON.stringify(branches)),
			});
		await page.getByRole('textbox', { name: 'Workflow name', exact: true }).waitFor();
		assert.equal(
			await page.getByRole('textbox', { name: 'Workflow name', exact: true }).inputValue(),
			branches.name,
		);
		await page.getByRole('button', { name: 'Save workflow', exact: true }).click();
		await back();
		await page.getByRole('button', { name: `Open workflow ${branches.name}`, exact: true }).click();
		await savedBranches();
		assert.equal(await page.locator('.react-flow__edge').count(), 9);
		assert.equal(await page.locator('.react-flow__node[data-id="switch"] .source').count(), 5);
		assert.equal(await page.locator('.react-flow__node[data-id="if"] .source').count(), 2);
		await page.locator('.react-flow__node[data-id="switch"]').click();
		await page.locator('aside[aria-label="Right Dock (Node Details)"]').waitFor();
		await page.getByRole('button', { name: 'Close node details', exact: true }).click();
		await page.getByRole('button', { name: 'Close catalog', exact: true }).click();
		await page.getByRole('button', { name: 'Expand Right Dock', exact: true }).click();
		await page.getByRole('button', { name: 'Test workflow', exact: true }).click();
		await page.getByRole('region', { name: 'Execution output JSON', exact: true }).waitFor();
		const history = await call('ListExecutions', [20]);
		const record = await call('GetExecution', [
			history.find((item) => item.workflowId === branches.id).executionId,
		]);
		assert.deepEqual(Object.keys(record.nodeResults).sort(), [
			'if',
			'seed',
			'start',
			'switch',
			'target-2',
		]);
		assert.equal(record.nodeResults['target-2'].data[0][0].json.port, 2);
		await page.screenshot({ path: path.join(owned, 'native-editor.png') });
		await back();
		await page
			.getByRole('button', { name: `Duplicate workflow ${branches.name}`, exact: true })
			.click();
		await page
			.getByRole('button', { name: `Delete workflow ${branches.name} (Copy)`, exact: true })
			.click();
		await page
			.getByRole('button', { name: `Delete workflow ${branches.name} (Copy)`, exact: true })
			.waitFor({ state: 'detached' });
		await page.getByRole('button', { name: 'Credentials', exact: true }).click();
		await page.getByRole('button', { name: 'New Credential', exact: true }).click();
		await page.getByRole('button', { name: 'Tạo Mới', exact: true }).click();
		const details = page.getByRole('region', { name: 'Credential details', exact: true });
		await details.locator('input[type=text]').first().fill('Native local credential');
		await details.locator('input[type=password]').fill('native-final-fake-value');
		await page.getByRole('button', { name: 'Lưu Bảo Mật', exact: true }).click();
		await details
			.getByRole('button', { name: 'Edit credential Native local credential', exact: true })
			.waitFor();
		await page.getByRole('button', { name: 'Close credentials', exact: true }).click();
	} else {
		assert.equal(phase, 'reopen');
		await savedBranches();
		const credentials = await call('ListCredentials');
		const credential = credentials.find((item) => item.name === 'Native local credential');
		assert(credential, 'Native credential did not survive the process restart');
		assert.equal(
			(await call('GetCredential', [credential.id])).data.token,
			'native-final-fake-value',
		);
		await page.getByRole('button', { name: `Open workflow ${branches.name}`, exact: true }).click();
		assert.equal(await page.locator('.react-flow__edge').count(), 9);
		await back();
		await page
			.getByRole('button', { name: 'Delete workflow Native UI local', exact: true })
			.click();
		await page
			.getByRole('button', { name: 'Delete workflow Native UI local', exact: true })
			.waitFor({ state: 'detached' });
		await page
			.getByRole('button', { name: `Delete workflow ${branches.name}`, exact: true })
			.click();
		await page
			.getByRole('button', { name: `Delete workflow ${branches.name}`, exact: true })
			.waitFor({ state: 'detached' });
		assert(
			(await call('ListWorkflows')).every(
				(item) => !['Native UI local', branches.name].includes(item.name),
			),
		);
		await page.getByRole('button', { name: 'Credentials', exact: true }).click();
		await page
			.getByRole('button', { name: 'Delete credential Native local credential', exact: true })
			.click();
		await page
			.getByRole('button', { name: 'Delete credential Native local credential', exact: true })
			.waitFor({ state: 'detached' });
		assert.equal(((await call('ListCredentials')) || []).length, 0);
	}
	assert.deepEqual(errors, []);
	assert.deepEqual(alerts, []);
	const result = {
		phase,
		result: 'PASS',
		realWailsBridge: true,
		asset,
		browser: browser.version(),
		pageErrors: errors,
		alerts,
	};
	console.log(JSON.stringify(result));
	fs.writeFileSync(path.join(owned, `${phase}.json`), JSON.stringify(result));
	await browser.close();
})().catch(async (error) => {
	console.error(error);
	if (browser) await browser.close();
	process.exitCode = 1;
});
