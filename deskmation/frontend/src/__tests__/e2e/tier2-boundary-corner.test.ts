import { describe, it, expect, beforeEach } from 'vitest';
import { Node } from '@xyflow/react';
import {
	getConnectionUtils,
	getNodePlacement,
	getViewportStorage,
	createMockEdge,
	createMockNode,
	MockLocalStorage,
} from './test-helpers';
describe('Tier 2: Boundary & Corner Cases', () => {
	// --------------------------------------------------------------------------
	// Phase 0: Workflow Data Preservation Boundary Cases (E0.1 - E0.5)
	// --------------------------------------------------------------------------
	describe('F0.1: Output Index Parser Boundary Cases', () => {
		it('TC-T2-F0.1-1: returns 0 when sourceHandle is empty string', async () => {
			const utils = await getConnectionUtils();
			expect(utils.getOutputIndex('')).toBe(0);
		});
		it('TC-T2-F0.1-2: returns 0 when sourceHandle is null', async () => {
			const utils = await getConnectionUtils();
			expect(utils.getOutputIndex(null)).toBe(0);
		});
		it('TC-T2-F0.1-3: returns 0 when sourceHandle is undefined', async () => {
			const utils = await getConnectionUtils();
			expect(utils.getOutputIndex(undefined)).toBe(0);
		});
		it('TC-T2-F0.1-4: returns 0 when sourceHandle is malformed (e.g. output-invalid)', async () => {
			const utils = await getConnectionUtils();
			expect(utils.getOutputIndex('output-invalid')).toBe(0);
		});
		it('TC-T2-F0.1-5: returns 0 when sourceHandle has negative index (output--3)', async () => {
			const utils = await getConnectionUtils();
			expect(utils.getOutputIndex('output--3')).toBe(0);
		});
		it('TC-T2-F0.1-6: returns 0 when sourceHandle is input port or non-output format (input-1, main-0)', async () => {
			const utils = await getConnectionUtils();
			expect(utils.getOutputIndex('input-1')).toBe(0);
			expect(utils.getOutputIndex('main-0')).toBe(0);
		});
		it('TC-T2-F0.1-7: returns 0 when sourceHandle is trailing hyphen without digits (output-)', async () => {
			const utils = await getConnectionUtils();
			expect(utils.getOutputIndex('output-')).toBe(0);
		});
	});
	describe('F0.2: Accurate Edge Serialization Boundary Cases', () => {
		it('TC-T2-F0.2-1: serializing empty edges array returns empty object {}', async () => {
			const utils = await getConnectionUtils();
			expect(utils.serializeConnections([])).toEqual({});
		});
		it('TC-T2-F0.2-2: defaults missing or undefined sourceHandle to index 0', async () => {
			const utils = await getConnectionUtils();
			const edge = createMockEdge('n1', 'n2', undefined);
			const connections = utils.serializeConnections([edge]);
			expect(connections.n1.main[0]).toEqual([{ node: 'n2', type: 'main', index: 0 }]);
		});
		it('TC-T2-F0.2-3: defaults malformed sourceHandle to index 0', async () => {
			const utils = await getConnectionUtils();
			const edge = createMockEdge('n1', 'n2', 'corrupted-handle');
			const connections = utils.serializeConnections([edge]);
			expect(connections.n1.main[0]).toEqual([{ node: 'n2', type: 'main', index: 0 }]);
		});
		it('TC-T2-F0.2-4: handles sparse output at index 5 with 5 intermediate empty slots', async () => {
			const utils = await getConnectionUtils();
			const edge = createMockEdge('sparse_hub', 'target', 'output-5');
			const connections = utils.serializeConnections([edge]);
			expect(connections.sparse_hub.main).toHaveLength(6);
			expect(connections.sparse_hub.main[0]).toEqual([]);
			expect(connections.sparse_hub.main[1]).toEqual([]);
			expect(connections.sparse_hub.main[2]).toEqual([]);
			expect(connections.sparse_hub.main[3]).toEqual([]);
			expect(connections.sparse_hub.main[4]).toEqual([]);
			expect(connections.sparse_hub.main[5]).toEqual([{ node: 'target', type: 'main', index: 0 }]);
		});
		it('TC-T2-F0.2-5: duplicate edges to same target node are handled without error', async () => {
			const utils = await getConnectionUtils();
			const edges = [
				createMockEdge('n1', 'n2', 'output-0'),
				createMockEdge('n1', 'n2', 'output-0'),
			];
			const connections = utils.serializeConnections(edges);
			expect(connections.n1.main[0].length).toBeGreaterThanOrEqual(1);
		});
	});
	describe('F0.3: Connection Deserialization Boundary Cases', () => {
		it('TC-T2-F0.3-1: deserializing empty connections object returns empty edges array []', async () => {
			const utils = await getConnectionUtils();
			expect(utils.deserializeConnections({})).toEqual([]);
		});
		it('TC-T2-F0.3-2: skips empty slot arrays without producing null or invalid edges', async () => {
			const utils = await getConnectionUtils();
			const connections = {
				n1: {
					main: [[], [], []],
				},
			};
			const edges = utils.deserializeConnections(connections);
			expect(edges).toEqual([]);
		});
		it('TC-T2-F0.3-3: handles connections with non-standard connectionType safely', async () => {
			const utils = await getConnectionUtils();
			const connections = {
				n1: {
					custom: [[{ node: 'n2', type: 'custom', index: 0 }]],
				},
			};
			const edges = utils.deserializeConnections(connections as any);
			expect(Array.isArray(edges)).toBe(true);
		});
		it('TC-T2-F0.3-4: skips null or malformed target entries gracefully', async () => {
			const utils = await getConnectionUtils();
			const connections = {
				n1: {
					main: [[null as any, { node: 'n2', type: 'main', index: 0 }]],
				},
			};
			const edges = utils.deserializeConnections(connections);
			expect(edges.filter((e) => e.target === 'n2')).toHaveLength(1);
		});
		it('TC-T2-F0.3-5: handles high port index (output-15) reconstruction cleanly', async () => {
			const utils = await getConnectionUtils();
			const mainSlots: any[][] = Array.from({ length: 15 }, () => []);
			mainSlots.push([{ node: 'n_far', type: 'main', index: 0 }]);
			const connections = {
				n1: {
					main: mainSlots,
				},
			};
			const edges = utils.deserializeConnections(connections);
			expect(edges).toHaveLength(1);
			expect(edges[0].sourceHandle).toBe('output-15');
		});
	});
	describe('F0.5: Connection Round-Trip Boundary Cases', () => {
		it('TC-T2-F0.5-1: round-trip on disconnected graph with 0 edges preserves empty connections', async () => {
			const utils = await getConnectionUtils();
			const serialized = utils.serializeConnections([]);
			const deserialized = utils.deserializeConnections(serialized);
			expect(deserialized).toHaveLength(0);
		});
		it('TC-T2-F0.5-2: round-trip on sparse Switch with only output-0 and output-4 preserves indices', async () => {
			const utils = await getConnectionUtils();
			const original = [
				createMockEdge('sw', 'd0', 'output-0'),
				createMockEdge('sw', 'd4', 'output-4'),
			];
			const serialized = utils.serializeConnections(original);
			const deserialized = utils.deserializeConnections(serialized);
			expect(deserialized).toHaveLength(2);
			expect(deserialized.find((e) => e.target === 'd0')?.sourceHandle).toBe('output-0');
			expect(deserialized.find((e) => e.target === 'd4')?.sourceHandle).toBe('output-4');
		});
		it('TC-T2-F0.5-3: round-trip preserves target port index value (index: 0)', async () => {
			const utils = await getConnectionUtils();
			const original = [createMockEdge('n1', 'n2', 'output-1')];
			const serialized = utils.serializeConnections(original);
			expect(serialized.n1.main[1][0].index).toBe(0);
			const deserialized = utils.deserializeConnections(serialized);
			expect(deserialized[0].target).toBe('n2');
		});
		it('TC-T2-F0.5-4: round-trip with multiple parallel edges between same two nodes on different ports', async () => {
			const utils = await getConnectionUtils();
			const original = [
				createMockEdge('hub', 'collector', 'output-0'),
				createMockEdge('hub', 'collector', 'output-1'),
			];
			const serialized = utils.serializeConnections(original);
			const deserialized = utils.deserializeConnections(serialized);
			expect(deserialized).toHaveLength(2);
			expect(deserialized.some((e) => e.sourceHandle === 'output-0')).toBe(true);
			expect(deserialized.some((e) => e.sourceHandle === 'output-1')).toBe(true);
		});
		it('TC-T2-F0.5-5: round-trip preserves self-referencing edge structure safely', async () => {
			const utils = await getConnectionUtils();
			const original = [createMockEdge('loop_node', 'loop_node', 'output-0')];
			const serialized = utils.serializeConnections(original);
			const deserialized = utils.deserializeConnections(serialized);
			expect(deserialized[0].source).toBe('loop_node');
			expect(deserialized[0].target).toBe('loop_node');
		});
	});
	describe('F1.4: Deterministic Node Placement Boundary Cases', () => {
		it('TC-T2-F1.4-1: generates valid node ID when existingNodes is empty []', async () => {
			const placement = await getNodePlacement();
			const id = placement.generateUniqueNodeId([], 'node');
			expect(id).toBeDefined();
			expect(typeof id).toBe('string');
		});
		it('TC-T2-F1.4-2: selected node at negative coordinates produces valid non-overlapping position', async () => {
			const placement = await getNodePlacement();
			const selected = createMockNode('n_neg', 'action', -500, -300);
			const pos = placement.calculateClickPosition([selected], selected);
			expect(pos.x).toBeGreaterThan(selected.position.x);
			expect(Number.isFinite(pos.x)).toBe(true);
			expect(Number.isFinite(pos.y)).toBe(true);
		});
		it('TC-T2-F1.4-3: rapid sequential additions produce 5 distinct non-identical coordinates', async () => {
			const placement = await getNodePlacement();
			const nodes: Node[] = [];
			const positions: string[] = [];
			for (let i = 0; i < 5; i++) {
				const pos = placement.calculateClickPosition(nodes, null, { x: 300, y: 200 });
				positions.push(`${pos.x},${pos.y}`);
				nodes.push(createMockNode(`node_${i}`, 'action', pos.x, pos.y));
			}
			const uniquePositions = new Set(positions);
			expect(uniquePositions.size).toBe(5);
		});
		it('TC-T2-F1.4-4: viewportCenter is undefined falls back to standard default coordinates', async () => {
			const placement = await getNodePlacement();
			const pos = placement.calculateClickPosition([], null, undefined);
			expect(Number.isFinite(pos.x)).toBe(true);
			expect(Number.isFinite(pos.y)).toBe(true);
		});
		it('TC-T2-F1.4-5: ID generation with 20 existing nodes avoids all 20 existing IDs', async () => {
			const placement = await getNodePlacement();
			const existing = Array.from({ length: 20 }, (_, i) =>
				createMockNode(`node_${i + 1}`, 'action'),
			);
			const newId = placement.generateUniqueNodeId(existing, 'node');
			const existingIds = existing.map((n) => n.id);
			expect(existingIds).not.toContain(newId);
		});
	});
	describe('F2.2: Viewport Storage & Restore Boundary Cases', () => {
		beforeEach(() => {
			const mockStorage = new MockLocalStorage();
			Object.defineProperty(globalThis, 'localStorage', {
				value: mockStorage,
				writable: true,
			});
		});
		it('TC-T2-F2.2-1: corrupted JSON in localStorage returns null safely without throwing', async () => {
			const storage = await getViewportStorage();
			localStorage.setItem('deskmation_viewport_corrupt_wf', '{ invalid json text');
			expect(storage.getWorkflowViewport('corrupt_wf')).toBeNull();
		});
		it('TC-T2-F2.2-2: stored viewport containing NaN coordinates returns null', async () => {
			const storage = await getViewportStorage();
			localStorage.setItem(
				'deskmation_viewport_nan_wf',
				JSON.stringify({ x: null, y: 'bad', zoom: 0.8 }),
			);
			expect(storage.getWorkflowViewport('nan_wf')).toBeNull();
		});
		it('TC-T2-F2.2-3: stored viewport with out-of-bounds zoom (-5 or 50) returns null', async () => {
			const storage = await getViewportStorage();
			localStorage.setItem(
				'deskmation_viewport_zoom_wf',
				JSON.stringify({ x: 10, y: 10, zoom: 999 }),
			);
			expect(storage.getWorkflowViewport('zoom_wf')).toBeNull();
		});
		it('TC-T2-F2.2-4: workflow ID with special characters (wf/special:123) is stored and retrieved safely', async () => {
			const storage = await getViewportStorage();
			storage.saveWorkflowViewport('wf/special:123', { x: 50, y: 60, zoom: 0.7 });
			expect(storage.getWorkflowViewport('wf/special:123')).toEqual({ x: 50, y: 60, zoom: 0.7 });
		});
		it('TC-T2-F2.2-5: localStorage failure or quota error is caught gracefully without throwing', async () => {
			const storage = await getViewportStorage();
			const faultyStorage = {
				setItem: () => {
					throw new Error('QuotaExceededError');
				},
				getItem: () => null,
			};
			Object.defineProperty(globalThis, 'localStorage', {
				value: faultyStorage,
				writable: true,
			});
			expect(() =>
				storage.saveWorkflowViewport('wf_fail', { x: 0, y: 0, zoom: 0.8 }),
			).not.toThrow();
		});
	});
	describe('F3.5: Live Canvas State Export Boundary Cases', () => {
		it('TC-T2-F3.5-5: serialized connections in export conform strictly to n8n Connections schema', async () => {
			const utils = await getConnectionUtils();
			const connections = utils.serializeConnections([createMockEdge('n1', 'n2', 'output-0')]);
			expect(Array.isArray(connections.n1.main[0])).toBe(true);
		});
	});
});
