import { describe, expect, it } from 'vitest';
import { CanvasHistory, getCanvasSnapshotKey, type CanvasSnapshot } from '../canvasHistory';

function snapshot(value: string): CanvasSnapshot {
	return {
		nodes: [
			{
				id: value,
				position: { x: 10, y: 20 },
				data: { nodeData: { parameters: { custom: value } } },
			},
		],
		edges: [],
		pinData: undefined,
	};
}

describe('canvas history', () => {
	it('restores node and edge metadata and supports redo', () => {
		const history = new CanvasHistory();
		const before = snapshot('before');
		before.edges = [
			{
				id: 'fallback',
				source: 'switch',
				sourceHandle: 'output-4',
				target: 'target',
				data: { connectionTarget: { node: 'target', type: 'main', index: 3, custom: 'keep' } },
			},
		];
		const after = snapshot('after');
		history.record(before);
		expect(history.undo(after)).toEqual(before);
		expect(history.redo(before)).toEqual(after);
	});
	it('clears redo after another edit and resets between workflows', () => {
		const history = new CanvasHistory();
		history.record(snapshot('first'));
		history.undo(snapshot('second'));
		history.record(snapshot('third'));
		expect(history.redo(snapshot('fourth'))).toBeUndefined();
		history.clear();
		expect(history.undo(snapshot('fourth'))).toBeUndefined();
	});
	it('ignores selection and execution updates but tracks graph edits and pins', () => {
		const before = snapshot('node');
		const display = {
			...before,
			nodes: before.nodes.map((node) => ({
				...node,
				selected: true,
				measured: { width: 230, height: 152 },
				data: { ...node.data, status: 'running', outputCounts: [5] },
			})),
		};
		expect(getCanvasSnapshotKey(display)).toBe(getCanvasSnapshotKey(before));
		expect(
			getCanvasSnapshotKey({
				...before,
				nodes: before.nodes.map((node) => ({ ...node, position: { x: 40, y: 20 } })),
			}),
		).not.toBe(getCanvasSnapshotKey(before));
		expect(
			getCanvasSnapshotKey({ ...before, pinData: { node: [[{ json: { value: 'pinned' } }]] } }),
		).not.toBe(getCanvasSnapshotKey(before));
	});
	it('bounds history to the last 100 edits', () => {
		const history = new CanvasHistory();
		for (let index = 0; index < 105; index++) history.record(snapshot(String(index)));
		for (let index = 104; index >= 5; index--)
			expect(history.undo(snapshot('current'))?.nodes[0].id).toBe(String(index));
		expect(history.undo(snapshot('current'))).toBeUndefined();
	});
});
