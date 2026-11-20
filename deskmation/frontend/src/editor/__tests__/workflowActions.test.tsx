import React, { type ReactNode } from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import App from '../../App';
import { Header } from '../../components/Header';
import type { Workflow } from '../../types/workflow';

const hooks = vi.hoisted(() => ({
	values: [] as unknown[],
	refs: [] as { current: unknown }[],
	state: 0,
	ref: 0,
	effects: [] as (() => void)[],
}));
vi.mock('../../../wailsjs/runtime/runtime', () => ({ EventsOn: vi.fn() }));
vi.mock('react', async (importOriginal) => {
	const actual = await importOriginal<typeof import('react')>();
	return {
		...actual,
		useId: () => 'workflow-menu',
		useEffect: (effect: () => void) => {
			hooks.effects.push(effect);
		},
		useMemo: (factory: () => unknown) => factory(),
		useCallback: (callback: unknown) => callback,
		useRef: (initial: unknown) => {
			const index = hooks.ref++;
			return hooks.refs[index] ?? (hooks.refs[index] = { current: initial });
		},
		useState: (initial: unknown) => {
			const index = hooks.state++;
			if (!(index in hooks.values)) hooks.values[index] = initial;
			return [
				hooks.values[index],
				(value: unknown) => {
					hooks.values[index] = typeof value === 'function' ? value(hooks.values[index]) : value;
				},
			];
		},
	};
});

interface Actions {
	onErrorWorkflowChange?: (id: string) => void;
	onRun: () => Promise<void>;
	onSave: () => Promise<void>;
	onBackToDashboard: () => Promise<void>;
	onImport: (text: string) => Promise<void>;
	onDuplicate: () => Promise<void>;
	onExport: () => void;
	onToggleActive: () => Promise<void>;
	onNameChange: (name: string) => void;
	isActive: boolean;
	isPersisting: boolean;
}
function findActions(tree: ReactNode): Actions | undefined {
	if (!React.isValidElement<{ children?: ReactNode }>(tree)) return;
	if (tree.type === Header) return tree.props as unknown as Actions;
	for (const child of React.Children.toArray(tree.props.children)) {
		const found = findActions(child);
		if (found) return found;
	}
}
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
	connections: {},
};
const saves = vi.fn();
const storage = new Map<string, string>();
function render(): Actions {
	hooks.state = 0;
	hooks.ref = 0;
	const result = findActions(App());
	if (!result) throw new Error('The test editor did not render.');
	return result;
}

beforeEach(() => {
	hooks.effects = [];
	hooks.values = [
		'editor',
		'workflows',
		[stored],
		false,
		{ ...stored, name: 'Live name' },
		[],
		stored.nodes.map((node) => ({
			id: node.id,
			position: { x: node.position.x + 25, y: 60 },
			data: { nodeData: node },
		})),
		[{ id: 'live', source: 'source', target: 'target', sourceHandle: 'output-4' }],
		false,
		null,
		null,
		'catalog',
		null,
	];
	hooks.refs = [];
	hooks.state = 0;
	hooks.ref = 0;
	saves.mockReset().mockResolvedValue(undefined);
	storage.clear();
	vi.stubGlobal('window', { go: { main: { App: { SaveWorkflow: saves } } } });
	vi.stubGlobal('localStorage', {
		getItem: (key: string) => storage.get(key) ?? null,
		setItem: (key: string, value: string) => storage.set(key, value),
	});
	vi.stubGlobal('alert', vi.fn());
	render();
});
afterEach(() => vi.unstubAllGlobals());

describe('actual workflow editor handlers', () => {
	it.each(['startup', 'workflow loading'])(
		'shows an error from %s and blocks the editor',
		async (source) => {
			const message = 'The database could not be opened. Check the application folder.';
			const list = vi.fn().mockRejectedValue(new Error(message));
			vi.stubGlobal('window', {
				addEventListener: vi.fn(),
				removeEventListener: vi.fn(),
				go: {
					main: {
						App: {
							GetStartupError: vi.fn().mockResolvedValue(source === 'startup' ? message : ''),
							ListWorkflows: list,
							GetAvailableNodes: vi.fn().mockResolvedValue([]),
							QuitApp: vi.fn(),
						},
					},
				},
			});
			for (const effect of [...hooks.effects]) effect();
			await vi.waitFor(() => expect(hooks.values).toContain(message));
			hooks.state = 0;
			hooks.ref = 0;
			const tree = App();
			const html = renderToStaticMarkup(tree);
			expect(html).toContain('role="alert"');
			expect(html).toContain('Deskmation could not start');
			expect(html).toContain(message);
			expect(findActions(tree)).toBeUndefined();
			if (source === 'startup') expect(list).not.toHaveBeenCalled();
			else expect(list).toHaveBeenCalledOnce();
			expect(saves).not.toHaveBeenCalled();
		},
	);
	it('runs the current workflow and shows its results', async () => {
		const run = vi.fn().mockResolvedValue({
			executionId: 'execution',
			workflowId: stored.id,
			status: 'success',
			nodeResults: {},
		});
		window.go.main.App.RunWorkflow = run;
		await render().onRun();
		expect(run).toHaveBeenCalledWith(expect.objectContaining({ id: stored.id, name: 'Live name' }));
		expect(hooks.values[9]).toEqual(expect.objectContaining({ executionId: 'execution' }));
	});
	it('keeps the current workflow, canvas, and backend untouched for invalid import', async () => {
		const before = [...hooks.values];
		await render().onImport('{"nodes":[{}]}');
		expect(saves).not.toHaveBeenCalled();
		expect(hooks.values).toEqual(before);
		expect(alert).toHaveBeenCalledWith(expect.stringContaining('valid nodes'));
	});

	it('keeps the current workflow and canvas when the backend rejects an import', async () => {
		saves.mockResolvedValueOnce(undefined).mockRejectedValueOnce(new Error('storage failure'));
		const before = hooks.values.slice(4);
		await render().onImport(JSON.stringify({ ...stored, id: 'new' }));
		expect(hooks.values.slice(4)).toEqual(before);
		expect(alert).toHaveBeenCalledWith(expect.stringContaining('still open'));
	});

	it('preserves the live original and uses a separate ID for a colliding import', async () => {
		await render().onImport(JSON.stringify(stored));
		expect(saves).toHaveBeenCalledTimes(2);
		expect(saves.mock.calls[0][0]).toMatchObject({
			id: 'current',
			name: 'Live name',
			nodes: [{ position: { x: 25, y: 60 } }, { position: { x: 325, y: 60 } }],
		});
		expect(saves.mock.calls[1][0].id).not.toBe(stored.id);
		expect(hooks.values[2] as Workflow[]).toHaveLength(2);
		expect((hooks.values[4] as Workflow).id).toBe(saves.mock.calls[1][0].id);
	});

	it('keeps both persisted workflows in browser fallback storage after import', async () => {
		vi.stubGlobal('window', {});
		await render().onImport(JSON.stringify({ ...stored, id: 'new' }));
		const list = JSON.parse(storage.get('deskmation_workflows') ?? '[]');
		expect(list).toHaveLength(2);
		expect(list.find((item: Workflow) => item.id === 'current').name).toBe('Live name');
	});

	it('propagates failed Save and Back without leaving the editor or updating saved data', async () => {
		saves.mockRejectedValue(new Error('storage failure'));
		const actions = render();
		await expect(actions.onSave()).rejects.toThrow();
		await expect(actions.onBackToDashboard()).rejects.toThrow();
		expect(hooks.values[0]).toBe('editor');
		expect(hooks.values[2]).toEqual([stored]);
		expect((hooks.values[4] as Workflow).name).toBe('Live name');
	});

	it('keeps later name edits when a pending Save finishes', async () => {
		let finish!: () => void;
		saves.mockImplementationOnce(
			() =>
				new Promise<void>((resolve) => {
					finish = resolve;
				}),
		);
		const actions = render();
		const pending = actions.onSave();
		actions.onNameChange('Edited during save');
		finish();
		await pending;
		expect((hooks.values[4] as Workflow).name).toBe('Edited during save');
		expect(saves.mock.calls[0][0].name).toBe('Live name');
	});

	it.each(['back', 'import'])(
		'keeps later draft edits when pending %s would leave the canvas',
		async (action) => {
			let finish!: () => void;
			saves.mockImplementationOnce(
				() =>
					new Promise<void>((resolve) => {
						finish = resolve;
					}),
			);
			const actions = render();
			const pending =
				action === 'back'
					? actions.onBackToDashboard()
					: actions.onImport(JSON.stringify({ ...stored, id: 'new' }));
			actions.onNameChange('Edited while leaving');
			render();
			finish();
			if (action === 'back') await expect(pending).rejects.toThrow('changed');
			else await pending;
			expect(hooks.values[0]).toBe('editor');
			expect((hooks.values[4] as Workflow).name).toBe('Edited while leaving');
			if (action === 'import') expect(saves).toHaveBeenCalledTimes(1);
		},
	);

	it('blocks overlapping Active and Save writes and keeps UI and stored active status equal', async () => {
		let finish!: () => void;
		saves.mockImplementationOnce(
			() =>
				new Promise<void>((resolve) => {
					finish = resolve;
				}),
		);
		const actions = render();
		const active = actions.onToggleActive();
		expect(render().isPersisting).toBe(true);
		await expect(actions.onSave()).rejects.toThrow('Wait');
		expect(saves).toHaveBeenCalledTimes(1);
		finish();
		await active;
		expect(render().isActive).toBe(true);
		expect(saves.mock.calls[0][0].active).toBe(true);
	});

	it('duplicates live nodes, positions, and Switch output 4 without changing the original', async () => {
		await render().onDuplicate();
		const clone: Workflow = saves.mock.calls[0][0];
		expect(clone.id).not.toBe(stored.id);
		expect(clone.name).toBe('Live name (Copy)');
		expect(clone.nodes[0].position).toEqual({ x: 25, y: 60 });
		expect(clone.connections.source.main).toEqual([
			[],
			[],
			[],
			[],
			[{ node: 'target', type: 'main', index: 0 }],
		]);
		expect((hooks.values[4] as Workflow).id).toBe('current');
	});

	it('does not add a duplicate when browser storage fails', async () => {
		vi.stubGlobal('window', {});
		vi.stubGlobal('localStorage', {
			setItem: () => {
				throw new Error('quota');
			},
		});
		await render().onDuplicate();
		expect(hooks.values[2]).toEqual([stored]);
		expect(alert).toHaveBeenCalledWith(expect.stringContaining("couldn't be duplicated"));
	});

	it('exports live nodes and edges through the actual download handler', () => {
		const attributes = new Map<string, string>();
		const anchor = {
			setAttribute: (key: string, value: string) => attributes.set(key, value),
			click: vi.fn(),
			remove: vi.fn(),
		};
		vi.stubGlobal('document', { createElement: () => anchor, body: { appendChild: vi.fn() } });
		render().onExport();
		const href = attributes.get('href') ?? '';
		const exported: Workflow = JSON.parse(decodeURIComponent(href.slice(href.indexOf(',') + 1)));
		expect(exported.name).toBe('Live name');
		expect(exported.nodes[0].position).toEqual({ x: 25, y: 60 });
		expect(exported.connections.source.main[4][0].node).toBe('target');
		expect(anchor.click).toHaveBeenCalledOnce();
	});
});

function findControl(tree: ReactNode, name: string): Record<string, unknown> | undefined {
	if (!React.isValidElement<Record<string, unknown>>(tree)) return;
	if (tree.props['aria-label'] === name) return tree.props;
	for (const child of React.Children.toArray(tree.props.children as ReactNode)) {
		const found = findControl(child, name);
		if (found) return found;
	}
}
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
function renderHeader(props: React.ComponentProps<typeof Header>): ReactNode {
	hooks.state = 0;
	hooks.ref = 0;
	return Header(props) as ReactNode;
}

describe('actual Header async actions', () => {
	beforeEach(() => {
		hooks.values = [];
		hooks.refs = [];
	});

	it('uses the current import callback after the file read finishes', async () => {
		let finish!: (text: string) => void;
		const file = {
			text: () =>
				new Promise<string>((resolve) => {
					finish = resolve;
				}),
		};
		const first = headerProps();
		const current = {
			...first,
			workflowName: 'Edited during read',
			workflowRevision: {},
			onImport: vi.fn().mockResolvedValue(undefined),
		};
		const input = findControl(renderHeader(first), 'Import workflow JSON file');
		const change = input?.onChange as (event: React.ChangeEvent<HTMLInputElement>) => Promise<void>;
		const pending = change({
			target: { files: [file], value: 'workflow.json' },
		} as unknown as React.ChangeEvent<HTMLInputElement>);
		renderHeader(current);
		finish('{"nodes":[]}');
		await pending;
		expect(first.onImport).not.toHaveBeenCalled();
		expect(current.onImport).toHaveBeenCalledWith('{"nodes":[]}');
	});

	it('ignores repeated Save clicks while the actual save promise is pending', async () => {
		let finish!: () => void;
		const props = headerProps();
		props.onSave = vi.fn(
			() =>
				new Promise<void>((resolve) => {
					finish = resolve;
				}),
		);
		const save = findControl(renderHeader(props), 'Save workflow')?.onClick as () => void;
		save();
		save();
		expect(props.onSave).toHaveBeenCalledOnce();
		finish();
		await Promise.resolve();
		expect(hooks.values[1]).toBe(true);
	});

	it('does not show Saved after an older snapshot finishes or a save fails', async () => {
		let finish!: () => void;
		const props = headerProps();
		props.onSave = vi.fn(
			() =>
				new Promise<void>((resolve) => {
					finish = resolve;
				}),
		);
		(findControl(renderHeader(props), 'Save workflow')?.onClick as () => void)();
		renderHeader({ ...props, workflowRevision: {} });
		finish();
		await Promise.resolve();
		expect(hooks.values[1]).toBe(false);
		props.onSave = vi.fn().mockRejectedValue(new Error('storage failure'));
		(findControl(renderHeader(props), 'Save workflow')?.onClick as () => void)();
		await Promise.resolve();
		expect(hooks.values[1]).toBe(false);
		expect(hooks.values[3]).toEqual(expect.stringContaining("couldn't be saved"));
	});
});

describe('error workflow selection', () => {
	it('updates saved workflow settings and the editor revision', async () => {
		const actions = render();
		const before = hooks.refs[2].current;
		expect(actions.onErrorWorkflowChange).toBeTypeOf('function');
		actions.onErrorWorkflowChange?.('handler');
		await render().onSave();
		expect(saves.mock.calls[0][0].settings.errorWorkflowId).toBe('handler');
		expect(hooks.refs[2].current).not.toBe(before);
	});
});
