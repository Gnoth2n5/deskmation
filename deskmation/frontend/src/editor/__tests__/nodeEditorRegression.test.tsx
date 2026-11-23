// @vitest-environment jsdom
import { act, useState } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { NodeEditor } from '../../components/editor/NodeEditor';
import catalog from '../../generated/nodeCatalog.json';
import { getDefaultParameters } from '../formUtils';
import { isNodeDescriptor } from '../nodePorts';
import type { WorkflowNode } from '../../types/workflow';

const candidates: unknown[] = catalog;
const descriptors = candidates.filter(isNodeDescriptor);
let root: Root;
let container: HTMLDivElement;
let savedNode: WorkflowNode;
const run = vi.fn().mockResolvedValue(undefined);

function Harness({
	type = 'deskmation.httpRequest',
	parameters = {},
	credentials = {},
}: {
	type?: string;
	parameters?: Record<string, unknown>;
	credentials?: Record<string, string>;
}) {
	const descriptor = descriptors.find((entry) => entry.type === type);
	if (!descriptor) throw new Error('Missing descriptor');
	const [node, setNode] = useState<WorkflowNode>({
		id: 'target',
		name: descriptor.name,
		type,
		typeVersion: 1,
		position: { x: 0, y: 0 },
		parameters: getDefaultParameters(descriptor.properties ?? [], parameters),
		credentials,
	});
	savedNode = node;
	return (
		<NodeEditor
			workflow={{ id: 'workflow', name: 'Example', active: false, nodes: [node], connections: {} }}
			node={node}
			descriptor={descriptor}
			result={{
				nodeId: node.id,
				nodeName: node.name,
				status: 'success',
				executionTime: 0,
				data: [],
				inputData: [{ json: { user: { email: 'example@example.com' } } }],
			}}
			running={false}
			stale={false}
			pinned={false}
			onClose={() => {}}
			onUpdate={setNode}
			onRun={run}
			onCancel={async () => {}}
			onPin={() => {}}
		/>
	);
}

function click(text: string, scope: ParentNode = container) {
	const button = Array.from(scope.querySelectorAll('button')).find(
		(entry) => entry.textContent?.trim() === text,
	);
	if (!button) throw new Error(`Missing button: ${text}`);
	button.click();
}

function field(path: string) {
	const input = container.querySelector<HTMLInputElement>(`[data-parameter-path="${path}"] input`);
	if (!input) throw new Error(`Missing field: ${path}`);
	return input;
}

function fill(input: HTMLInputElement, value: string) {
	Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set?.call(input, value);
	input.dispatchEvent(new Event('input', { bubbles: true }));
}

beforeEach(() => {
	vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
	vi.stubGlobal('requestAnimationFrame', (callback: FrameRequestCallback) => {
		callback(0);
		return 0;
	});
	vi.stubGlobal('cancelAnimationFrame', () => {});
	run.mockClear();
	Object.defineProperty(window, 'go', {
		configurable: true,
		value: {
			main: {
				App: {
					ListCredentials: async () => [
						{ id: 'bearer', name: 'Example', type: 'httpBearerAuth' },
						{ id: 'header', name: 'Example', type: 'httpHeaderAuth' },
					],
					GetWebhookBaseURL: async () => 'http://127.0.0.1:5678',
					PreviewExpression: async () => ({ value: 'example@example.com' }),
				},
			},
		},
	});
	container = document.createElement('div');
	document.body.append(container);
	root = createRoot(container);
});

afterEach(async () => {
	await act(async () => root.unmount());
	container.remove();
	vi.unstubAllGlobals();
});

it('keeps trigger URLs inside Parameters after the native URL response', async () => {
	await act(async () => root.render(<Harness type="deskmation.webhookTrigger" />));
	expect(container.querySelector('.node-editor-grid')?.children).toHaveLength(5);
	const urls = Array.from(container.querySelectorAll<HTMLInputElement>('.trigger-urls input')).map(
		(input) => input.value,
	);
	expect(urls).toEqual([
		'http://127.0.0.1:5678/webhook-test/my-webhook',
		'http://127.0.0.1:5678/webhook/my-webhook',
	]);
	await act(async () => click('Listen for test event'));
	expect(run).toHaveBeenCalledWith(savedNode, false, true);
});

it('keeps existing credentials and hidden parameters during an unrelated edit', async () => {
	await act(async () =>
		root.render(
			<Harness
				parameters={{ custom: 'keep', cursorPath: 'saved.cursor' }}
				credentials={{ httpBearerAuth: 'bearer', httpHeaderAuth: 'header' }}
			/>,
		),
	);
	await act(async () => fill(field('url'), 'https://example.com'));
	expect(savedNode.credentials).toEqual({ httpBearerAuth: 'bearer', httpHeaderAuth: 'header' });
	expect(savedNode.parameters).toMatchObject({
		url: 'https://example.com',
		custom: 'keep',
		cursorPath: 'saved.cursor',
	});
});

it('opens the field with a nested validation error and prevents execution', async () => {
	await act(async () =>
		root.render(
			<Harness
				type="deskmation.set"
				parameters={{ assignments: [{ name: '', type: 'string', stringValue: 'keep' }] }}
			/>,
		),
	);
	await act(async () => click('Execute step'));
	const input = field('assignments.0.name');
	expect(input.getAttribute('aria-invalid')).toBe('true');
	expect(document.activeElement).toBe(input);
	expect(run).not.toHaveBeenCalled();
	await act(async () => fill(input, 'result'));
	expect(input.hasAttribute('aria-invalid')).toBe(false);
	await act(async () => click('Execute step'));
	expect(run).toHaveBeenCalledWith(savedNode, false, false);
});

it('maps a nested input field without dropping a row added after focus', async () => {
	await act(async () =>
		root.render(<Harness parameters={{ queryParameters: [{ name: 'email', value: '' }] }} />),
	);
	const inputs = container.querySelectorAll<HTMLInputElement>(
		'[data-parameter-path="queryParameters"] input',
	);
	await act(async () => inputs[1].focus());
	await act(async () => click('Add row'));
	const pane = container.querySelector('.editor-input');
	if (!pane) throw new Error('Missing input pane');
	await act(async () => click('Schema', pane));
	const button = pane.querySelector<HTMLButtonElement>('[aria-label="Insert $json.user.email"]');
	if (!button) throw new Error('Missing nested field');
	await act(async () => button.click());
	expect(savedNode.parameters.queryParameters).toEqual([
		{ name: 'email', value: '{{ $json.user.email }}' },
		{ name: '', value: '' },
	]);
});

it('keeps the fixed value with its row after another row is removed', async () => {
	await act(async () =>
		root.render(
			<Harness
				parameters={{
					queryParameters: [
						{ name: 'first', value: 'A' },
						{ name: 'second', value: 'B' },
					],
				}}
			/>,
		),
	);
	let rows = container.querySelectorAll('.key-value-row');
	await act(async () => click('Expression', rows[1]));
	const remove = rows[0].querySelector<HTMLButtonElement>('[aria-label="Delete row 1"]');
	if (!remove) throw new Error('Missing delete action');
	await act(async () => remove.click());
	rows = container.querySelectorAll('.key-value-row');
	await act(async () => click('Fixed', rows[0]));
	expect(savedNode.parameters.queryParameters).toEqual([{ name: 'second', value: 'B' }]);
});

it('opens options that contain a saved false value different from the default', async () => {
	await act(async () =>
		root.render(<Harness type="deskmation.htmlExtract" parameters={{ trimValues: false }} />),
	);
	const input = field('trimValues');
	expect(input.checked).toBe(false);
	expect(input.closest('details')?.open).toBe(true);
});

it('keeps a selected body mode when its previous mapping field disappears', async () => {
	await act(async () =>
		root.render(<Harness parameters={{ method: 'POST', sendBody: true, body: 'keep' }} />),
	);
	const body = container.querySelector<HTMLTextAreaElement>(
		'[data-parameter-path="body"] textarea',
	);
	const mode = container.querySelector<HTMLSelectElement>(
		'[data-parameter-path="_bodyMode"] select',
	);
	if (!body || !mode) throw new Error('Missing body controls');
	await act(async () => body.focus());
	await act(async () => {
		mode.value = 'binary';
		mode.dispatchEvent(new Event('change', { bubbles: true }));
	});
	const pane = container.querySelector('.editor-input');
	if (!pane) throw new Error('Missing input pane');
	await act(async () => click('Schema', pane));
	const insert = pane.querySelector<HTMLButtonElement>('[aria-label="Insert $json.user.email"]');
	if (!insert) throw new Error('Missing field mapping action');
	await act(async () => insert.click());
	expect(savedNode.parameters).toMatchObject({ sendBinary: true, sendBody: false, body: 'keep' });
});
