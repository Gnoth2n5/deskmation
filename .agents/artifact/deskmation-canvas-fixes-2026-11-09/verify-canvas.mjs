import { chromium } from '../../../node_modules/.pnpm/node_modules/playwright/index.mjs';
import { readFileSync } from 'node:fs';
import assert from 'node:assert/strict';

const catalog = JSON.parse(
	readFileSync(
		new URL('../../../deskmation/frontend/src/generated/nodeCatalog.json', import.meta.url),
	),
);
const workflow = {
	id: 'canvas-check',
	name: 'Canvas repair',
	active: false,
	nodes: [
		{
			id: 'trigger',
			name: 'Local File Trigger',
			type: 'deskmation.localFileTrigger',
			typeVersion: 1,
			position: { x: 60, y: 160 },
			parameters: {},
		},
		{
			id: 'files',
			name: 'File System',
			type: 'deskmation.fileSystem',
			typeVersion: 1,
			position: { x: 400, y: 60 },
			parameters: { custom: 'keep' },
		},
		{
			id: 'if',
			name: 'If Condition',
			type: 'deskmation.if',
			typeVersion: 1,
			position: { x: 400, y: 340 },
			parameters: {},
		},
		{
			id: 'leaf',
			name: 'Set Fields',
			type: 'deskmation.set',
			typeVersion: 1,
			position: { x: 1000, y: 340 },
			parameters: {},
		},
	],
	connections: {
		trigger: {
			main: [
				[
					{ node: 'files', type: 'main', index: 0 },
					{ node: 'if', type: 'main', index: 0 },
				],
			],
		},
		if: { main: [[], [{ node: 'leaf', type: 'main', index: 2, custom: 'keep' }]] },
	},
};
const browser = await chromium.launch();
try {
	const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
	const errors = [];
	page.on('pageerror', (error) => errors.push(error.message));
	await page.addInitScript(
		({ workflow, catalog }) => {
			window.runtime = { EventsOnMultiple: () => () => {} };
			window.go = {
				main: {
					App: {
						ListWorkflows: async () => [workflow],
						GetDefaultWorkflow: async () => workflow,
						GetAvailableNodes: async () => catalog,
						ListCredentials: async () => [],
						SaveWorkflow: async (value) => {
							window.savedCanvas = value;
							window.saveCount = (window.saveCount ?? 0) + 1;
						},
					},
				},
			};
		},
		{ workflow, catalog },
	);
	await page.goto('http://127.0.0.1:5198');
	await page.getByRole('button', { name: 'Open workflow Canvas repair', exact: true }).click();
	const frames = () =>
		page.evaluate(
			() => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve))),
		);
	const save = async () => {
		const count = await page.evaluate(() => window.saveCount ?? 0);
		await page.getByRole('button', { name: 'Save workflow', exact: true }).click();
		await page.waitForFunction((previous) => window.saveCount > previous, count);
		return page.evaluate(() => window.savedCanvas);
	};
	await frames();
	assert.equal(await page.locator('.node-input-line').count(), 3);
	assert.equal(await page.locator('[data-id="trigger"] .node-input-line').count(), 0);
	const anchors = await page.evaluate(() =>
		Array.from(document.querySelectorAll('.react-flow__edge')).map((edge) => {
			const path = edge.querySelector('.react-flow__edge-path');
			const matrix = path.getScreenCTM();
			const start = new DOMPoint(
				path.getPointAtLength(0).x,
				path.getPointAtLength(0).y,
			).matrixTransform(matrix);
			const endPoint = path.getPointAtLength(path.getTotalLength());
			const end = new DOMPoint(endPoint.x, endPoint.y).matrixTransform(matrix);
			const id = edge.getAttribute('data-id');
			const source = id.includes('trigger') ? 'trigger' : 'if';
			const target = id.includes('files') ? 'files' : id.includes('leaf') ? 'leaf' : 'if';
			const output = source === 'if' ? 'output-1' : 'output-0';
			const dot = (element) => {
				const rect = element.getBoundingClientRect();
				const style = getComputedStyle(element, '::after');
				return {
					x: rect.x + (parseFloat(style.left) * rect.width) / element.offsetWidth,
					y: rect.y + (parseFloat(style.top) * rect.height) / element.offsetHeight,
				};
			};
			const sourceDot = dot(
				document.querySelector(
					`[data-id="${source}"] .node-output-handle[data-handleid="${output}"]`,
				),
			);
			const targetDot = dot(document.querySelector(`[data-id="${target}"] .node-input-handle`));
			return {
				id,
				sourceGap: Math.hypot(start.x - sourceDot.x, start.y - sourceDot.y),
				targetGap: Math.hypot(end.x - targetDot.x, end.y - targetDot.y),
			};
		}),
	);
	assert(
		anchors.every((edge) => edge.sourceGap < 1 && edge.targetGap < 1),
		JSON.stringify(anchors),
	);
	await page.screenshot({ path: new URL('connectors.png', import.meta.url).pathname });
	const initial = await save();
	await page
		.locator('[data-id="if"]')
		.getByRole('button', { name: 'Add node from output true', exact: true })
		.click();
	await page.getByRole('button', { name: 'Add Wait', exact: true }).click();
	await frames();
	const added = await save();
	assert.equal(added.nodes.length, 5);
	assert.equal(added.connections.if.main[0].length, 1);
	await page.keyboard.press('Control+z');
	await frames();
	const undoAdd = await save();
	assert.equal(undoAdd.nodes.length, 4);
	assert.deepEqual(undoAdd.connections, initial.connections);
	await page.keyboard.press('Control+Shift+z');
	await frames();
	assert.equal((await save()).nodes.length, 5);
	const body = page.locator('[data-id="files"] .node-body');
	const bounds = await body.boundingBox();
	assert(bounds);
	const beforeDrag = await save();
	await page.mouse.move(bounds.x + bounds.width / 2, bounds.y + bounds.height / 2);
	await page.mouse.down();
	await page.mouse.move(bounds.x + bounds.width / 2 + 100, bounds.y + bounds.height / 2 + 40, {
		steps: 10,
	});
	await page.mouse.up();
	await frames();
	const moved = await save();
	assert.notDeepEqual(
		moved.nodes.find((node) => node.id === 'files').position,
		beforeDrag.nodes.find((node) => node.id === 'files').position,
	);
	await page.keyboard.press('Control+z');
	await frames();
	assert.deepEqual(
		(await save()).nodes.find((node) => node.id === 'files').position,
		beforeDrag.nodes.find((node) => node.id === 'files').position,
	);
	await body.click();
	await page.keyboard.press('Delete');
	await frames();
	assert.equal(await page.locator('[data-id="files"]').count(), 0);
	await page.keyboard.press('Control+z');
	await frames();
	const restored = await save();
	assert(restored.nodes.some((node) => node.id === 'files'));
	assert.deepEqual(restored.connections, beforeDrag.connections);
	assert.equal(restored.nodes.find((node) => node.id === 'files').parameters.custom, 'keep');

	const source = await page.locator('[data-id="files"] .node-output-handle').boundingBox();
	const target = await page.locator('[data-id="leaf"] .node-input-handle').boundingBox();
	assert(source && target);
	await page.mouse.move(source.x + source.width, source.y + source.height / 2);
	await page.mouse.down();
	await page.mouse.move(target.x, target.y + target.height / 2, { steps: 10 });
	await page.mouse.up();
	await frames();
	const connected = await save();
	assert.equal(connected.connections.files.main[0][0].node, 'leaf');
	await page.keyboard.press('Control+z');
	await frames();
	assert.equal((await save()).connections.files, undefined);
	await page.keyboard.press('Control+Shift+z');
	await frames();
	assert.equal((await save()).connections.files.main[0][0].node, 'leaf');
	const name = page.getByRole('textbox', { name: 'Workflow name', exact: true });
	await name.focus();
	await name.press('End');
	await page.keyboard.type(' text');
	await page.keyboard.press('Control+z');
	assert.equal(await page.locator('.react-flow__node').count(), 5);
	assert.notEqual(await name.inputValue(), 'Canvas repair text');
	assert((await name.inputValue()).startsWith('Canvas repair'));
	assert.deepEqual(errors, []);
	console.log(
		JSON.stringify(
			{
				anchors,
				checks: [
					'input stubs',
					'add and redo',
					'drag as one undo',
					'delete with connections',
					'metadata',
					'native text undo',
				],
			},
			null,
			2,
		),
	);
} finally {
	await browser.close();
}
