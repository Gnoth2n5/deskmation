// @vitest-environment jsdom
import React, { act, useState } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { useWorkflowEditor } from '../../hooks/useWorkflowEditor';
import { useExecution } from '../../hooks/useExecution';
import { useWorkflows } from '../../hooks/useWorkflows';
import { Header } from '../../components/Header';
import type { AppView, Workflow } from '../../types/workflow';

const events = vi.hoisted(() => ({
	callback: null as ((...args: unknown[]) => void) | null,
	off: vi.fn(),
}));
vi.mock('../../../wailsjs/runtime/runtime', () => ({
	EventsOn: (_name: string, callback: (...args: unknown[]) => void) => {
		events.callback = callback;
		return events.off;
	},
}));

type Editor = ReturnType<typeof useWorkflowEditor>;
type Execution = ReturnType<typeof useExecution>;
type Workflows = ReturnType<typeof useWorkflows>;
let current: { editor: Editor; execution: Execution; saved: Workflows; view: AppView } | undefined;
let root: Root;
let container: HTMLDivElement;
const stored: Workflow = {
	id: 'current',
	name: 'Original',
	active: false,
	nodes: [
		{
			id: 'source',
			name: 'Source',
			type: 'deskmation.switch',
			typeVersion: 1,
			position: { x: 0, y: 0 },
			parameters: {},
		},
		{
			id: 'target',
			name: 'Target',
			type: 'deskmation.httpRequest',
			typeVersion: 1,
			position: { x: 300, y: 0 },
			parameters: {},
		},
	],
	connections: { source: { main: [[], [], [], [], [{ node: 'target', type: 'main', index: 0 }]] } },
};
const saves = vi.fn();
const list = vi.fn();
const run = vi.fn();
const step = vi.fn();
const cancel = vi.fn();
const alert = vi.fn();
function state() {
	if (!current) throw new Error('The workflow hooks did not mount');
	return current;
}

it('keeps connected Merge inputs until the connection is removed', async () => {
	const merge = {
		...stored.nodes[1],
		type: 'deskmation.merge',
		parameters: { mode: 'append', inputCount: 3 },
	};
	const workflow: Workflow = {
		...stored,
		nodes: [stored.nodes[0], merge],
		connections: { source: { main: [[{ node: 'target', type: 'main', index: 2 }]] } },
	};
	await act(async () => state().editor.loadWorkflow(workflow));
	const updated = { ...merge, parameters: { ...merge.parameters, mode: 'fields' } };
	await act(async () => state().editor.handleUpdateNode(updated));
	expect(state().editor.workflowNodes.find((node) => node.id === merge.id)?.parameters.mode).toBe(
		'append',
	);
	expect(state().editor.getSerializedWorkflow().connections).toEqual(workflow.connections);
	expect(state().editor.nodeError).toContain('Disconnect inputs above 2');
	await act(async () =>
		state().editor.onEdgesChange([{ id: state().editor.edges[0].id, type: 'remove' }]),
	);
	await act(async () => state().editor.handleUpdateNode(updated));
	expect(state().editor.workflowNodes.find((node) => node.id === merge.id)?.parameters.mode).toBe(
		'fields',
	);
	expect(state().editor.nodeError).toBe('');
});

it('keeps dynamic Merge connections during an unrelated edit', async () => {
	const merge = {
		...stored.nodes[1],
		type: 'deskmation.merge',
		parameters: { mode: 'append', inputCount: '{{ 3 }}' },
	};
	const workflow: Workflow = {
		...stored,
		nodes: [stored.nodes[0], merge],
		connections: { source: { main: [[{ node: 'target', type: 'main', index: 2 }]] } },
	};
	await act(async () => state().editor.loadWorkflow(workflow));
	await act(async () => state().editor.handleUpdateNode({ ...merge, name: 'Renamed' }));
	expect(state().editor.workflowNodes.find((node) => node.id === merge.id)?.name).toBe('Renamed');
	expect(state().editor.getSerializedWorkflow().connections).toEqual(workflow.connections);
	expect(state().editor.nodeError).toBe('');
});
function Harness() {
	const [view, setView] = useState<AppView>('dashboard');
	const editor = useWorkflowEditor(view === 'editor');
	const execution = useExecution(editor);
	const saved = useWorkflows(editor, execution, view, setView);
	current = { editor, execution, saved, view };
	return null;
}
async function draft() {
	await act(async () => state().saved.handleOpenWorkflow(stored));
	await act(async () => {
		state().editor.setWorkflow((previous) => ({ ...previous, name: 'Live name' }));
		state().editor.onNodesChange([
			{ id: 'source', type: 'position', position: { x: 25, y: 60 } },
			{ id: 'target', type: 'position', position: { x: 325, y: 60 } },
		]);
	});
}
function pending<T>() {
	let resolve!: (value: T) => void;
	const promise = new Promise<T>((done) => {
		resolve = done;
	});
	return { promise, resolve };
}
beforeEach(async () => {
	current = undefined;
	events.callback = null;
	events.off.mockReset();
	saves.mockReset().mockResolvedValue(undefined);
	list.mockReset().mockResolvedValue([stored]);
	run.mockReset();
	step.mockReset();
	cancel.mockReset().mockResolvedValue(undefined);
	alert.mockReset();
	localStorage.clear();
	vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
	vi.stubGlobal('alert', alert);
	Object.defineProperty(window, 'go', {
		configurable: true,
		value: {
			main: {
				App: {
					GetStartupError: vi.fn().mockResolvedValue(''),
					GetAvailableNodes: vi.fn().mockResolvedValue([]),
					ListWorkflows: list,
					SaveWorkflow: saves,
					RunWorkflowWithRequest: run,
					RunNode: step,
					CancelExecution: cancel,
				},
			},
		},
	});
	container = document.createElement('div');
	document.body.appendChild(container);
	root = createRoot(container);
	await act(async () => root.render(<Harness />));
	await draft();
});
afterEach(async () => {
	await act(async () => root.unmount());
	container.remove();
	expect(events.off).toHaveBeenCalled();
	Reflect.deleteProperty(window, 'go');
	vi.unstubAllGlobals();
});

describe('workflow owners', () => {
	it('uses one graph for selection, serialization, and saving', async () => {
		await act(async () => state().editor.handleOpenNode('source'));
		const selected = state().editor.selectedNode;
		if (!selected) throw new Error('Node was not selected');
		await act(async () =>
			state().editor.handleUpdateNode({
				...selected,
				name: 'Edited source',
				parameters: { custom: true },
			}),
		);
		expect(state().editor.selectedNode?.name).toBe('Edited source');
		expect(state().editor.workflow).not.toHaveProperty('nodes');
		await act(async () => state().saved.handleSaveWorkflow());
		expect(saves.mock.calls[0][0]).toMatchObject({
			name: 'Live name',
			nodes: [
				{ name: 'Edited source', position: { x: 25, y: 60 } },
				{ position: { x: 325, y: 60 } },
			],
		});
		expect(saves.mock.calls[0][0].connections.source.main[4][0].node).toBe('target');
	});
	it('keeps saved data and the draft when save fails', async () => {
		saves.mockRejectedValue(new Error('Storage failure'));
		await act(async () => {
			await expect(state().saved.handleSaveWorkflow()).rejects.toThrow('Storage failure');
		});
		expect(state().saved.workflows).toEqual([stored]);
		expect(state().editor.workflow.name).toBe('Live name');
		await act(async () => {
			await expect(state().saved.handleBackToDashboard()).rejects.toThrow('Storage failure');
		});
		expect(state().view).toBe('editor');
	});
	it('keeps later edits when a pending save finishes', async () => {
		const waiting = pending<void>();
		saves.mockImplementationOnce(() => waiting.promise);
		let saving: Promise<void>;
		await act(async () => {
			saving = state().saved.handleSaveWorkflow();
		});
		await act(async () =>
			state().editor.setWorkflow((previous) => ({ ...previous, name: 'Edited during save' })),
		);
		await act(async () => {
			waiting.resolve();
			await saving;
		});
		expect(state().editor.workflow.name).toBe('Edited during save');
		expect(saves.mock.calls[0][0].name).toBe('Live name');
	});
	it.each(['back', 'import'])(
		'keeps edits made while pending %s would leave the editor',
		async (action) => {
			const waiting = pending<void>();
			saves.mockImplementationOnce(() => waiting.promise);
			let operation: Promise<void>;
			await act(async () => {
				operation =
					action === 'back'
						? state().saved.handleBackToDashboard()
						: state().saved.handleImportWorkflow(JSON.stringify({ ...stored, id: 'new' }));
			});
			await act(async () =>
				state().editor.setWorkflow((previous) => ({ ...previous, name: 'Later edit' })),
			);
			await act(async () => {
				waiting.resolve();
				if (action === 'back') await expect(operation).rejects.toThrow('changed');
				else await operation;
			});
			expect(state().view).toBe('editor');
			expect(state().editor.workflow.name).toBe('Later edit');
			expect(saves).toHaveBeenCalledTimes(1);
		},
	);
	it('blocks overlapping Active and Save writes', async () => {
		const waiting = pending<void>();
		saves.mockImplementationOnce(() => waiting.promise);
		let operation: Promise<void>;
		await act(async () => {
			operation = state().saved.handleToggleActiveInEditor();
		});
		expect(state().saved.isPersisting).toBe(true);
		await act(async () => {
			await expect(state().saved.handleSaveWorkflow()).rejects.toThrow('Wait');
		});
		await act(async () => {
			waiting.resolve();
			await operation;
		});
		expect(state().editor.workflow.active).toBe(true);
		expect(saves).toHaveBeenCalledTimes(1);
	});
	it('rejects invalid imports without touching the graph or backend', async () => {
		const before = state().editor.getSerializedWorkflow();
		await act(async () => state().saved.handleImportWorkflow('{'));
		expect(state().editor.getSerializedWorkflow().nodes).toEqual(before.nodes);
		expect(saves).not.toHaveBeenCalled();
		expect(alert).toHaveBeenCalled();
	});
	it('saves the live draft and preserves both workflows on colliding import', async () => {
		await act(async () => state().saved.handleImportWorkflow(JSON.stringify(stored)));
		expect(saves).toHaveBeenCalledTimes(2);
		expect(saves.mock.calls[0][0].name).toBe('Live name');
		expect(saves.mock.calls[1][0].id).not.toBe(stored.id);
		expect(state().saved.workflows).toHaveLength(2);
		expect(state().editor.workflow.id).toBe(saves.mock.calls[1][0].id);
	});
	it('keeps the draft when imported workflow persistence fails', async () => {
		saves
			.mockImplementationOnce(() => Promise.resolve())
			.mockRejectedValueOnce(new Error('Storage failure'));
		await act(async () =>
			state().saved.handleImportWorkflow(JSON.stringify({ ...stored, id: 'new' })),
		);
		expect(state().editor.workflow.id).toBe(stored.id);
		expect(state().view).toBe('editor');
		expect(alert).toHaveBeenCalled();
	});
	it('duplicates the current graph with a new inactive ID', async () => {
		await act(async () =>
			state().saved.handleDuplicateWorkflow(state().editor.getSerializedWorkflow()),
		);
		expect(saves.mock.calls[0][0]).toMatchObject({
			name: 'Live name (Copy)',
			active: false,
			nodes: [{ position: { x: 25, y: 60 } }, { position: { x: 325, y: 60 } }],
		});
		expect(saves.mock.calls[0][0].id).not.toBe(stored.id);
		expect(state().editor.workflow.id).toBe(stored.id);
	});
	it('persists browser fallback imports and rejects a failed duplicate write', async () => {
		Reflect.deleteProperty(window, 'go');
		await act(async () =>
			state().saved.handleImportWorkflow(JSON.stringify({ ...stored, id: 'new' })),
		);
		expect(JSON.parse(localStorage.getItem('deskmation_workflows') ?? '[]')).toHaveLength(2);
		const before = state().saved.workflows;
		const failed = vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
			throw new Error('Quota');
		});
		await act(async () =>
			state().saved.handleDuplicateWorkflow(state().editor.getSerializedWorkflow()),
		);
		expect(state().saved.workflows).toEqual(before);
		failed.mockRestore();
	});
	it('supports undo and redo without copying the graph into metadata', async () => {
		await act(async () => state().editor.handleAddNode('deskmation.set', { x: 700, y: 60 }));
		expect(state().editor.nodes).toHaveLength(3);
		await act(async () =>
			window.dispatchEvent(
				new KeyboardEvent('keydown', { key: 'z', ctrlKey: true, bubbles: true }),
			),
		);
		expect(state().editor.nodes).toHaveLength(2);
		await act(async () =>
			window.dispatchEvent(
				new KeyboardEvent('keydown', { key: 'z', ctrlKey: true, shiftKey: true, bubbles: true }),
			),
		);
		expect(state().editor.getSerializedWorkflow().nodes).toHaveLength(3);
	});
	it('saves the error workflow setting as part of the live metadata', async () => {
		await act(async () =>
			state().editor.setWorkflow((previous) => ({
				...previous,
				settings: { ...previous.settings, errorWorkflowId: 'handler' },
			})),
		);
		await act(async () => state().saved.handleSaveWorkflow());
		expect(saves.mock.calls[0][0].settings.errorWorkflowId).toBe('handler');
	});
});

describe('startup and export behavior', () => {
	it.each(['startup', 'workflow loading'])('reports %s errors from the backend', async (source) => {
		const message = 'Storage could not be opened';
		const list = vi.fn().mockRejectedValue(new Error(message));
		Object.defineProperty(window, 'go', {
			configurable: true,
			value: {
				main: {
					App: {
						GetStartupError: vi.fn().mockResolvedValue(source === 'startup' ? message : ''),
						GetAvailableNodes: vi.fn().mockResolvedValue([]),
						ListWorkflows: list,
					},
				},
			},
		});
		await act(async () => root.render(<Harness key="error" />));
		expect(state().saved.startupError).toBe(message);
		if (source === 'startup') expect(list).not.toHaveBeenCalled();
		else expect(list).toHaveBeenCalledOnce();
	});
	it('exports the live graph through the actual download handler', () => {
		const links: string[] = [];
		const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (
			this: HTMLAnchorElement,
		) {
			links.push(this.href);
		});
		state().saved.handleExportWorkflow();
		const exported = JSON.parse(decodeURIComponent(links[0].slice(links[0].indexOf(',') + 1)));
		expect(exported.name).toBe('Live name');
		expect(exported.nodes[0].position).toEqual({ x: 25, y: 60 });
		expect(exported.connections.source.main[4][0].node).toBe('target');
		click.mockRestore();
	});
});

describe('execution owner', () => {
	it('runs the current graph and subscribes and unsubscribes progress', async () => {
		run.mockResolvedValue({
			executionId: 'execution',
			workflowId: stored.id,
			status: 'success',
			nodeResults: {},
		});
		await act(async () => state().execution.handleRunWorkflow());
		expect(run.mock.calls[0][0].name).toBe('Live name');
		expect(state().execution.executionResult?.executionId).toBe('execution');
		expect(events.callback).not.toBeNull();
	});
	it('keeps the running state until cancellation completes and ignores old result after an edit', async () => {
		const waiting = pending<{
			executionId: string;
			workflowId: string;
			status: string;
			nodeResults: Record<string, never>;
		}>();
		run.mockImplementation(() => waiting.promise);
		let operation: Promise<void>;
		await act(async () => {
			operation = state().execution.handleRunWorkflow();
		});
		expect(state().execution.isRunning).toBe(true);
		await act(async () => state().execution.handleCancelWorkflow());
		expect(cancel).toHaveBeenCalledOnce();
		expect(state().execution.isRunning).toBe(true);
		await act(async () =>
			state().editor.setWorkflow((previous) => ({ ...previous, name: 'Changed during run' })),
		);
		await act(async () => {
			waiting.resolve({
				executionId: 'old',
				workflowId: stored.id,
				status: 'cancelled',
				nodeResults: {},
			});
			await operation;
		});
		expect(state().execution.isRunning).toBe(false);
		expect(state().execution.executionResult).toBeNull();
	});
	it('applies progress only to the active request', async () => {
		const waiting = pending<{
			executionId: string;
			workflowId: string;
			status: string;
			nodeResults: Record<string, never>;
		}>();
		run.mockImplementation(() => waiting.promise);
		let operation: Promise<void>;
		await act(async () => {
			operation = state().execution.handleRunWorkflow();
		});
		const requestId = run.mock.calls[0][1];
		await act(async () => events.callback?.('old-request', 'source', 'running', [2]));
		expect(state().editor.nodes[0].data.status).toBeUndefined();
		await act(async () => events.callback?.(requestId, 'source', 'running', [2]));
		expect(state().editor.nodes[0].data.status).toBe('running');
		await act(async () => {
			waiting.resolve({
				executionId: 'execution',
				workflowId: stored.id,
				status: 'success',
				nodeResults: {},
			});
			await operation;
		});
		expect(state().execution.isRunning).toBe(false);
		expect(state().editor.nodes[0].data.status).toBeUndefined();
	});
	it('opens a node and reports missing prepared input', async () => {
		await act(async () => state().execution.handleExecuteNode('target'));
		expect(state().editor.selectedNode?.id).toBe('target');
		expect(state().editor.nodeEditorOpen).toBe(true);
		expect(state().editor.nodeError).toContain('Run previous nodes');
		expect(step).not.toHaveBeenCalled();
	});
});

function headerProps(): React.ComponentProps<typeof Header> {
	return {
		workflowName: 'Draft',
		workflowRevision: {},
		isActive: false,
		isPersisting: false,
		onNameChange: vi.fn(),
		onToggleActive: vi.fn(),
		onRun: vi.fn(),
		onSave: vi.fn().mockResolvedValue(undefined),
		isRunning: false,
		onExport: vi.fn(),
		onImport: vi.fn().mockResolvedValue(undefined),
		onDuplicate: vi.fn().mockResolvedValue(undefined),
	};
}
function control(label: string) {
	const element = container.querySelector<HTMLElement>(`[aria-label="${label}"]`);
	if (!element) throw new Error('Missing control: ' + label);
	return element;
}
describe('Header behavior', () => {
	it('ignores repeated Save clicks while the promise is pending', async () => {
		const waiting = pending<void>();
		const props = headerProps();
		props.onSave = vi.fn(() => waiting.promise);
		await act(async () => root.render(<Header {...props} />));
		await act(async () => {
			control('Save workflow').click();
			control('Save workflow').click();
		});
		expect(props.onSave).toHaveBeenCalledOnce();
		await act(async () => waiting.resolve());
		expect(control('Save workflow').textContent).toContain('Saved');
	});
	it('does not show Saved for an older revision and reports a failed save', async () => {
		const waiting = pending<void>();
		const props = headerProps();
		props.onSave = vi.fn(() => waiting.promise);
		await act(async () => root.render(<Header {...props} />));
		await act(async () => control('Save workflow').click());
		await act(async () => root.render(<Header {...props} workflowRevision={{}} />));
		await act(async () => waiting.resolve());
		expect(control('Save workflow').textContent).not.toContain('Saved');
		await act(async () =>
			root.render(
				<Header {...props} onSave={vi.fn().mockRejectedValue(new Error('Storage failure'))} />,
			),
		);
		await act(async () => control('Save workflow').click());
		expect(container.textContent).toContain("couldn't be saved");
	});
	it('uses the current import callback after the file read completes', async () => {
		const waiting = pending<string>();
		const first = headerProps();
		const next = { ...first, onImport: vi.fn().mockResolvedValue(undefined) };
		await act(async () => root.render(<Header {...first} />));
		const input = control('Import workflow JSON file');
		Object.defineProperty(input, 'files', {
			configurable: true,
			value: [{ text: () => waiting.promise }],
		});
		await act(async () => input.dispatchEvent(new Event('change', { bubbles: true })));
		await act(async () => root.render(<Header {...next} />));
		await act(async () => waiting.resolve('{"nodes":[]}'));
		expect(first.onImport).not.toHaveBeenCalled();
		expect(next.onImport).toHaveBeenCalledWith('{"nodes":[]}');
	});
});

describe('Workflow snapshots and publishing', () => {
	it('keeps new edits while publishing the saved snapshot', async () => {
		await draft();
		const publication = pending<Workflow>();
		window.go.main.App.SaveDraft = vi.fn(async (workflow: Workflow) => ({
			...workflow,
			active: false,
			versionId: 'draft2',
			publishedVersionId: 'published1',
		}));
		window.go.main.App.PublishWorkflow = vi.fn(() => publication.promise);
		let publishing!: Promise<void>;
		await act(async () => {
			publishing = state().saved.handlePublishWorkflow();
		});
		expect(window.go.main.App.PublishWorkflow).toHaveBeenCalledWith('current', 'draft2');
		await act(async () => {
			await expect(state().saved.handleSaveWorkflow()).rejects.toThrow('Wait');
		});
		await act(async () =>
			state().editor.setWorkflow((previous) => ({ ...previous, name: 'New edit' })),
		);
		await act(async () => {
			publication.resolve({
				...stored,
				active: true,
				versionId: 'draft2',
				publishedVersionId: 'draft2',
			});
			await publishing;
		});
		expect(state().editor.workflow.name).toBe('New edit');
		expect(state().editor.workflow.active).toBe(true);
		expect(state().editor.workflow.publishedVersionId).toBe('draft2');
	});
	it('saves current edits before restoring another version as a draft', async () => {
		await draft();
		window.go.main.App.SaveDraft = vi.fn(async (workflow: Workflow) => ({
			...workflow,
			versionId: 'draft2',
		}));
		window.go.main.App.RestoreWorkflowVersion = vi.fn(async () => ({
			...stored,
			name: 'Restored',
			versionId: 'draft3',
			publishedVersionId: 'published1',
		}));
		await act(async () => state().saved.handleRestoreVersion('version1'));
		expect(window.go.main.App.SaveDraft).toHaveBeenCalledWith(
			expect.objectContaining({ name: 'Live name' }),
		);
		expect(window.go.main.App.RestoreWorkflowVersion).toHaveBeenCalledWith('current', 'version1');
		expect(state().editor.workflow.name).toBe('Restored');
		expect(state().editor.workflow.publishedVersionId).toBe('published1');
		expect(state().editor.nodes[0].position).toEqual({ x: 0, y: 0 });
	});
	it('loads a snapshot and uses its execution data to run a prepared node', async () => {
		const item = { json: { value: 7 } };
		const historical = { ...stored, name: 'Historical' };
		window.go.main.App.LoadExecution = vi.fn(async () => ({
			executionId: 'history',
			workflowId: stored.id,
			status: 'success' as const,
			startedAt: '',
			finishedAt: '',
			workflow: historical,
			nodeResults: {
				source: {
					nodeId: 'source',
					nodeName: 'Source',
					status: 'success' as const,
					executionTime: 0,
					data: [[], [], [], [], [item]],
				},
				target: {
					nodeId: 'target',
					nodeName: 'Target',
					status: 'ready' as const,
					executionTime: 0,
					inputData: [item],
					inputSources: [{ nodeId: 'source', outputIndex: 4, inputIndex: 0, data: [item] }],
				},
			},
		}));
		await act(async () => state().saved.handleLoadExecution('history'));
		expect(state().view).toBe('editor');
		expect(state().editor.workflow.name).toBe('Historical');
		step.mockResolvedValue({
			executionId: 'step',
			workflowId: stored.id,
			status: 'success',
			nodeResults: { target: { nodeId: 'target', status: 'success', data: [[item]] } },
		});
		await act(async () => state().execution.handleRunNode(stored.nodes[1], false));
		expect(step).toHaveBeenCalledWith(
			expect.objectContaining({ sourceExecutionId: 'history', runPrevious: false }),
		);
	});
});
