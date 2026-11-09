import assert from 'node:assert/strict';
import { readFileSync, writeFileSync } from 'node:fs';
import { cpus, platform, release, totalmem } from 'node:os';
import { chromium } from '../../../node_modules/.pnpm/node_modules/playwright/index.mjs';

const catalog = JSON.parse(
	readFileSync(
		new URL('../../../deskmation/frontend/src/generated/nodeCatalog.json', import.meta.url),
	),
);
const credentials = JSON.parse(
	readFileSync(
		new URL('../../../deskmation/frontend/src/generated/credentialTypes.json', import.meta.url),
	),
);
const baseline = process.env.BASELINE === '1';
const target = process.env.DESKMATION_UI_URL ?? 'http://127.0.0.1:5198';
const browser = await chromium.launch({ headless: true });
const report = {
	target,
	baseline,
	bridge: 'Mock Wails bridge. Real Chromium renderer.',
	hardware: {
		os: platform(),
		release: release(),
		cpu: cpus()[0]?.model,
		memoryGiB: totalmem() / 1024 ** 3,
	},
	measurements: [],
};
try {
	for (const count of (process.env.COUNTS ?? '50,200,500').split(',').map(Number)) {
		const context = await browser.newContext({ viewport: { width: 1280, height: 800 } });
		const page = await context.newPage();
		const errors = [];
		page.on('pageerror', (error) => errors.push(error.message));
		const columns = Math.ceil(Math.sqrt(count));
		const cells = Array.from({ length: columns * columns + columns }, (_, index) => ({
			x: ((index % columns) - Math.floor(columns / 2)) * 260,
			y: (Math.floor(index / columns) - Math.floor(columns / 2)) * 260,
		})).filter((point) => point.y !== 0 || (point.x !== 0 && point.x !== 260));
		const positions = [{ x: 0, y: 0 }, { x: 260, y: 0 }, ...cells];
		const workflow = {
			id: 'ui-check',
			name: 'UI acceptance',
			active: false,
			nodes: Array.from({ length: count }, (_, index) => ({
				id: `node-${index}`,
				name: `Node ${index}`,
				type:
					index === 0
						? 'deskmation.manualTrigger'
						: index === 1
							? 'deskmation.switch'
							: index === 2
								? 'deskmation.postgres'
								: 'deskmation.set',
				typeVersion: 1,
				position: positions[index],
				parameters:
					index === 1
						? {
								rules: [{ field: 'status', operator: 'equals', value: 'ok', output: 0 }],
								unknownOption: 'keep',
							}
						: {},
			})),
			connections: {
				'node-0': { main: [[{ node: 'node-1', type: 'main', index: 0 }]] },
				'node-1': { main: [[], [], [], [], [{ node: 'node-2', type: 'main', index: 0 }]] },
			},
		};
		await page.addInitScript(
			({ workflow, catalog, credentials }) => {
				const listeners = new Set();
				window.runtime = {
					EventsOnMultiple: (_name, callback) => {
						listeners.add(callback);
						return () => listeners.delete(callback);
					},
				};
				const load = () =>
					JSON.parse(localStorage.getItem('acceptance-workflow') ?? JSON.stringify(workflow));
				const run = async (request) => {
					const items = Array.from({ length: 10000 }, (_, id) => ({
						binary:
							id === 0
								? {
										data: {
											fileName: 'report.txt',
											mimeType: 'text/plain',
											filePath: '/unavailable-test-file',
											fileSize: 128,
											temporary: true,
										},
									}
								: undefined,
						json: {
							id,
							userText: 'Dữ liệu người dùng',
							configured:
								request.workflow.nodes.find((node) => node.id === request.nodeId)?.parameters
									.marker ?? 'default',
						},
					}));
					for (const callback of listeners) callback(request.requestId, request.nodeId, 'running');
					return {
						executionId: crypto.randomUUID(),
						workflowId: workflow.id,
						status: 'success',
						startedAt: new Date().toISOString(),
						finishedAt: new Date().toISOString(),
						nodeResults: {
							[request.nodeId]: {
								nodeId: request.nodeId,
								nodeName: request.nodeId,
								status: request.runPrevious ? 'ready' : 'success',
								executionTime: 1000000,
								inputData: items,
								inputSources: [],
								data: request.runPrevious ? [] : [items, [], [], [], []],
							},
						},
					};
				};
				window.go = {
					main: {
						App: {
							ListWorkflows: async () => [load()],
							GetDefaultWorkflow: async () => load(),
							GetAvailableNodes: async () => catalog,
							GetCredentialTypes: async () => credentials,
							ListCredentials: async () => [
								{ id: 'fixture-db', name: 'Test database', type: 'postgresAuth' },
							],
							ListExecutions: async () => [],
							IsAutoStartEnabled: async () => false,
							SaveWorkflow: async (value) =>
								localStorage.setItem('acceptance-workflow', JSON.stringify(value)),
							RunNode: run,
							RunWorkflowWithRequest: async (workflow, requestId) =>
								run({ workflow, requestId, nodeId: 'node-0' }),
							CancelExecution: async () => {},
						},
					},
				};
			},
			{ workflow, catalog, credentials },
		);
		await page.goto(target);
		await page.getByRole('button', { name: 'Open workflow UI acceptance', exact: true }).click();
		const body = page.locator('[data-id="node-1"] .node-body');
		await body.waitFor();
		const frame = () =>
			page.evaluate(
				() => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve))),
			);
		const measure = async (action) => {
			const start = performance.now();
			await action();
			await frame();
			return performance.now() - start;
		};
		const selection = await measure(() => body.click());
		const open = await measure(() => body.press('Enter'));
		await page.getByRole('dialog').waitFor();
		if (count === 50) {
			const input = page.locator('.editor-input');
			const output = page.locator('.editor-output');
			const config = page.locator('.node-configuration');
			assert(
				(await input.isVisible()) && (await output.isVisible()) && (await config.isVisible()),
				'Three panes must be visible at 1280',
			);
			await page.screenshot({
				path: new URL(baseline ? 'baseline-editor-1280.png' : 'editor-1280.png', import.meta.url)
					.pathname,
			});
			if (!baseline) {
				await page.getByRole('button', { name: 'Run previous nodes', exact: true }).click();
				const previewMs = await measure(() =>
					page.getByRole('button', { name: 'Execute step', exact: true }).last().click(),
				);
				report.preview10000ItemsMs = previewMs;
				assert.equal(await output.locator('tbody tr').count(), 50);
				assert((await output.innerText()).includes('report.txt'));
				assert((await output.innerText()).includes('Temporary file'));
				assert((await output.innerText()).includes('Dữ liệu người dùng'));
				await page.getByLabel('Node name', { exact: true }).fill('Renamed switch');
				await page.setViewportSize({ width: 1024, height: 768 });
				assert(await config.isVisible());
				assert.equal(await input.isVisible(), false);
				assert(await output.isVisible());
				await page.getByRole('button', { name: 'Input', exact: true }).click();
				assert(await input.isVisible());
				await page.screenshot({ path: new URL('editor-1024.png', import.meta.url).pathname });
				await page.setViewportSize({ width: 1280, height: 800 });
			}
		}
		if (baseline)
			await page.getByRole('button', { name: 'Close node editor', exact: true }).click();
		else await page.keyboard.press('Escape');
		await page.getByRole('dialog').waitFor({ state: 'hidden' });
		if (!baseline && count === 50) {
			await page.locator('[data-id="node-2"] .node-body').press('Enter');
			const editor = page.getByRole('dialog').first();
			await editor.waitFor();
			await editor.locator('#credential-postgresAuth').selectOption('fixture-db');
			await editor.locator('#credential-postgresAuth').selectOption('');
			await editor.getByRole('button', { name: 'Create credential', exact: true }).click();
			const credentialDialog = page.getByRole('dialog', { name: 'Credentials', exact: true });
			await credentialDialog.waitFor();
			await page.keyboard.press('Tab');
			assert(
				await credentialDialog.evaluate((element) => element.contains(document.activeElement)),
			);
			await page.keyboard.press('Escape');
			await credentialDialog.waitFor({ state: 'hidden' });
			assert(await editor.isVisible(), 'Closing credentials must keep the node editor open');
			await page.keyboard.press('Escape');
			await editor.waitFor({ state: 'hidden' });
		}
		const box = await body.boundingBox();
		assert(box);
		const bounds = await page.locator('[data-id="node-1"] .compact-node').boundingBox();
		assert(bounds);
		for (const selector of ['.node-name', '.node-toolbar', '.node-ports']) {
			const child = await page.locator('[data-id="node-1"] ' + selector).boundingBox();
			assert(child);
			if (!baseline)
				assert(
					child.x >= bounds.x - 1 &&
						child.y >= bounds.y - 1 &&
						child.x + child.width <= bounds.x + bounds.width + 1 &&
						child.y + child.height <= bounds.y + bounds.height + 1,
					selector + ' must fit the measured node bounds',
				);
		}
		const drag = await measure(async () => {
			await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
			await page.mouse.down();
			await page.mouse.move(box.x + box.width / 2 + 20, box.y + box.height / 2 + 20, { steps: 5 });
			await page.mouse.up();
		});
		const branch = await measure(() =>
			page
				.locator('[data-id="node-1"]')
				.getByRole('button', {
					name: `Add node from output ${catalog.find((node) => node.type === 'deskmation.switch').outputs[0]}`,
					exact: true,
				})
				.click(),
		);
		await page.getByText('Set Fields', { exact: true }).click();
		await page.getByRole('button', { name: 'Save workflow', exact: true }).click();
		await page.waitForFunction(() => localStorage.getItem('acceptance-workflow'));
		await page.reload();
		await page.getByRole('button', { name: 'Open workflow UI acceptance', exact: true }).click();
		const saved = await page.evaluate(() =>
			JSON.parse(localStorage.getItem('acceptance-workflow')),
		);
		assert.equal(saved.nodes.length, count + 1);
		assert.equal(saved.nodes[1].parameters.unknownOption, 'keep');
		assert.equal(saved.connections['node-1'].main[4][0].node, 'node-2');
		assert.equal(saved.connections['node-1'].main[0].length, 1);
		report.measurements.push({
			nodes: count,
			selectionMs: selection,
			editorOpenMs: open,
			dragMs: drag,
			branchCatalogOpenMs: branch,
		});
		assert.deepEqual(errors, []);
		await context.close();
	}
} finally {
	await browser.close();
}
writeFileSync(
	new URL(baseline ? 'baseline-performance.json' : 'performance.json', import.meta.url),
	JSON.stringify(report, null, 2) + '\n',
);
console.log(JSON.stringify(report, null, 2));
