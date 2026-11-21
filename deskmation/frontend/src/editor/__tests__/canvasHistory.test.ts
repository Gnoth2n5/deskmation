import { describe, expect, it, vi } from 'vitest';
import { CanvasHistory, isSameCanvasSnapshot, type CanvasSnapshot } from '../canvasHistory';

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
		expect(isSameCanvasSnapshot(display, before)).toBe(true);
		expect(
			isSameCanvasSnapshot(
				{
					...before,
					nodes: before.nodes.map((node) => ({ ...node, position: { x: 40, y: 20 } })),
				},
				before,
			),
		).toBe(false);
		expect(
			isSameCanvasSnapshot(
				{ ...before, pinData: { node: [[{ json: { value: 'pinned' } }]] } },
				before,
			),
		).toBe(false);
	});
	it('bounds history to the last 100 edits', () => {
		const history = new CanvasHistory();
		for (let index = 0; index < 105; index++) history.record(snapshot(String(index)));
		for (let index = 104; index >= 5; index--)
			expect(history.undo(snapshot('current'))?.nodes[0].id).toBe(String(index));
		expect(history.undo(snapshot('current'))).toBeUndefined();
	});
	it('accepts equal cloned configuration and detects parameter and connection changes', () => {
		const before = snapshot('node');
		before.edges = [{ id: 'edge', source: 'node', target: 'target', data: { index: 0 } }];
		before.pinData = { node: [[{ json: { value: 'pinned' } }]] };
		const clone = structuredClone(before);
		expect(isSameCanvasSnapshot(before, clone)).toBe(true);
		clone.nodes[0].data.nodeData = { parameters: { custom: 'edited' } };
		expect(isSameCanvasSnapshot(before, clone)).toBe(false);
		const rewired = structuredClone(before);
		rewired.edges[0].data = { index: 1 };
		expect(isSameCanvasSnapshot(before, rewired)).toBe(false);
		rewired.edges[0] = { ...before.edges[0], targetHandle: 'input-1' };
		expect(isSameCanvasSnapshot(before, rewired)).toBe(false);
	});
	it('does not traverse unchanged pin data during display updates or movement', () => {
		const before = snapshot('node');
		const read = vi.fn(() => 'large pin data');
		before.pinData = {
			node: [
				[
					{
						json: {
							get value() {
								return read();
							},
						},
					},
				],
			],
		};
		const moved = {
			...before,
			nodes: before.nodes.map((node) => ({ ...node, position: { x: 50, y: 20 } })),
		};
		expect(isSameCanvasSnapshot(before, { ...before })).toBe(true);
		expect(isSameCanvasSnapshot(before, moved)).toBe(false);
		expect(read).not.toHaveBeenCalled();
	});
});
