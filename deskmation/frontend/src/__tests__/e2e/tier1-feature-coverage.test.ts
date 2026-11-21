import { describe, it, expect, beforeEach } from 'vitest';
import {
	getConnectionUtils,
	getNodePlacement,
	getViewportStorage,
	createMockEdge,
	createMockNode,
	MockLocalStorage,
	isValidConnectionsSchema,
} from './test-helpers';
describe('Tier 1: Feature Coverage (Isolated Happy Paths)', () => {
	// --------------------------------------------------------------------------
	// Phase 0: Workflow Data Preservation (F0.1 - F0.5)
	// --------------------------------------------------------------------------
	describe('F0.1: Output Index Parser (getOutputIndex)', () => {
		it('TC-T1-F0.1-1: parses standard port output-0 to 0', async () => {
			const utils = await getConnectionUtils();
			expect(utils.getOutputIndex('output-0')).toBe(0);
		});
		it('TC-T1-F0.1-2: parses standard port output-1 to 1', async () => {
			const utils = await getConnectionUtils();
			expect(utils.getOutputIndex('output-1')).toBe(1);
		});
		it('TC-T1-F0.1-3: parses standard port output-2 to 2', async () => {
			const utils = await getConnectionUtils();
			expect(utils.getOutputIndex('output-2')).toBe(2);
		});
		it('TC-T1-F0.1-4: parses standard port output-3 to 3', async () => {
			const utils = await getConnectionUtils();
			expect(utils.getOutputIndex('output-3')).toBe(3);
		});
		it('TC-T1-F0.1-5: parses standard port output-4 to 4', async () => {
			const utils = await getConnectionUtils();
			expect(utils.getOutputIndex('output-4')).toBe(4);
		});
		it('TC-T1-F0.1-6: parses high port output-10 to 10', async () => {
			const utils = await getConnectionUtils();
			expect(utils.getOutputIndex('output-10')).toBe(10);
		});
	});
	describe('F0.2: Accurate Edge Serialization (serializeConnections)', () => {
		it('TC-T1-F0.2-1: serializes single edge from output-0 to slot 0', async () => {
			const utils = await getConnectionUtils();
			const edges = [createMockEdge('node1', 'node2', 'output-0')];
			const connections = utils.serializeConnections(edges);
			expect(isValidConnectionsSchema(connections)).toBe(true);
			expect(connections.node1.main[0]).toEqual([{ node: 'node2', type: 'main', index: 0 }]);
		});
		it('TC-T1-F0.2-2: serializes IF node edges to slots 0 and 1', async () => {
			const utils = await getConnectionUtils();
			const edges = [
				createMockEdge('if_node', 'target_true', 'output-0'),
				createMockEdge('if_node', 'target_false', 'output-1'),
			];
			const connections = utils.serializeConnections(edges);
			expect(connections.if_node.main[0]).toEqual([
				{ node: 'target_true', type: 'main', index: 0 },
			]);
			expect(connections.if_node.main[1]).toEqual([
				{ node: 'target_false', type: 'main', index: 0 },
			]);
		});
		it('TC-T1-F0.2-3: serializes Switch node edges preserving indices 2, 3, 4', async () => {
			const utils = await getConnectionUtils();
			const edges = [
				createMockEdge('switch_node', 'nodeA', 'output-0'),
				createMockEdge('switch_node', 'nodeB', 'output-1'),
				createMockEdge('switch_node', 'nodeC', 'output-2'),
				createMockEdge('switch_node', 'nodeD', 'output-3'),
				createMockEdge('switch_node', 'nodeE', 'output-4'),
			];
			const connections = utils.serializeConnections(edges);
			expect(connections.switch_node.main.length).toBe(5);
			expect(connections.switch_node.main[2]).toEqual([{ node: 'nodeC', type: 'main', index: 0 }]);
			expect(connections.switch_node.main[3]).toEqual([{ node: 'nodeD', type: 'main', index: 0 }]);
			expect(connections.switch_node.main[4]).toEqual([{ node: 'nodeE', type: 'main', index: 0 }]);
		});
		it('TC-T1-F0.2-4: serializes multiple target connections from same output handle (fan-out)', async () => {
			const utils = await getConnectionUtils();
			const edges = [
				createMockEdge('src', 'target1', 'output-0'),
				createMockEdge('src', 'target2', 'output-0'),
			];
			const connections = utils.serializeConnections(edges);
			expect(connections.src.main[0]).toHaveLength(2);
			expect(connections.src.main[0]).toEqual([
				{ node: 'target1', type: 'main', index: 0 },
				{ node: 'target2', type: 'main', index: 0 },
			]);
		});
		it('TC-T1-F0.2-5: preserves intermediate empty arrays for sparse output connections', async () => {
			const utils = await getConnectionUtils();
			const edges = [createMockEdge('sparse_src', 'targetX', 'output-3')];
			const connections = utils.serializeConnections(edges);
			expect(connections.sparse_src.main[0]).toEqual([]);
			expect(connections.sparse_src.main[1]).toEqual([]);
			expect(connections.sparse_src.main[2]).toEqual([]);
			expect(connections.sparse_src.main[3]).toEqual([{ node: 'targetX', type: 'main', index: 0 }]);
		});
	});
	describe('F0.3: Connection Deserialization (deserializeConnections)', () => {
		it('TC-T1-F0.3-1: deserializes single edge with sourceHandle output-0', async () => {
			const utils = await getConnectionUtils();
			const connections = {
				n1: {
					main: [[{ node: 'n2', type: 'main', index: 0 }]],
				},
			};
			const edges = utils.deserializeConnections(connections);
			expect(edges).toHaveLength(1);
			expect(edges[0].source).toBe('n1');
			expect(edges[0].target).toBe('n2');
			expect(edges[0].sourceHandle).toBe('output-0');
		});
		it('TC-T1-F0.3-2: deserializes multi-branch connections with output-0 and output-1', async () => {
			const utils = await getConnectionUtils();
			const connections = {
				if_node: {
					main: [
						[{ node: 'true_target', type: 'main', index: 0 }],
						[{ node: 'false_target', type: 'main', index: 0 }],
					],
				},
			};
			const edges = utils.deserializeConnections(connections);
			expect(edges).toHaveLength(2);
			expect(edges.find((e) => e.target === 'true_target')?.sourceHandle).toBe('output-0');
			expect(edges.find((e) => e.target === 'false_target')?.sourceHandle).toBe('output-1');
		});
		it('TC-T1-F0.3-3: deserializes high output slot (output-4) correctly', async () => {
			const utils = await getConnectionUtils();
			const connections = {
				switch_node: {
					main: [[], [], [], [], [{ node: 'slot4_target', type: 'main', index: 0 }]],
				},
			};
			const edges = utils.deserializeConnections(connections);
			expect(edges).toHaveLength(1);
			expect(edges[0].sourceHandle).toBe('output-4');
			expect(edges[0].target).toBe('slot4_target');
		});
		it('TC-T1-F0.3-4: deserializes fan-out targets into separate edges with identical sourceHandle', async () => {
			const utils = await getConnectionUtils();
			const connections = {
				src: {
					main: [
						[
							{ node: 'branchA', type: 'main', index: 0 },
							{ node: 'branchB', type: 'main', index: 0 },
						],
					],
				},
			};
			const edges = utils.deserializeConnections(connections);
			expect(edges).toHaveLength(2);
			expect(edges[0].sourceHandle).toBe('output-0');
			expect(edges[1].sourceHandle).toBe('output-0');
		});
		it('TC-T1-F0.3-5: generates deterministic edge id format matching e-{source}-{outputIndex}-{target}', async () => {
			const utils = await getConnectionUtils();
			const connections = {
				alpha: {
					main: [[], [{ node: 'beta', type: 'main', index: 0 }]],
				},
			};
			const edges = utils.deserializeConnections(connections);
			expect(edges[0].id).toBe('e-alpha-1-beta');
		});
	});
	describe('F0.5: Connection Round-Trip Tests', () => {
		it('TC-T1-F0.5-1: full round-trip preserves all 5 output ports of Switch node', async () => {
			const utils = await getConnectionUtils();
			const originalEdges = [
				createMockEdge('switch_1', 'dest_0', 'output-0'),
				createMockEdge('switch_1', 'dest_1', 'output-1'),
				createMockEdge('switch_1', 'dest_2', 'output-2'),
				createMockEdge('switch_1', 'dest_3', 'output-3'),
				createMockEdge('switch_1', 'dest_4', 'output-4'),
			];
			const serialized = utils.serializeConnections(originalEdges);
			const deserialized = utils.deserializeConnections(serialized);
			expect(deserialized).toHaveLength(5);
			for (let i = 0; i <= 4; i++) {
				const edge = deserialized.find((e) => e.target === `dest_${i}`);
				expect(edge?.sourceHandle).toBe(`output-${i}`);
			}
		});
		it('TC-T1-F0.5-2: full round-trip preserves both output ports of IF node', async () => {
			const utils = await getConnectionUtils();
			const originalEdges = [
				createMockEdge('if_1', 'true_dest', 'output-0'),
				createMockEdge('if_1', 'false_dest', 'output-1'),
			];
			const serialized = utils.serializeConnections(originalEdges);
			const deserialized = utils.deserializeConnections(serialized);
			expect(deserialized).toHaveLength(2);
			expect(deserialized.find((e) => e.target === 'true_dest')?.sourceHandle).toBe('output-0');
			expect(deserialized.find((e) => e.target === 'false_dest')?.sourceHandle).toBe('output-1');
		});
		it('TC-T1-F0.5-3: full round-trip preserves linear 3-node sequence', async () => {
			const utils = await getConnectionUtils();
			const originalEdges = [
				createMockEdge('n1', 'n2', 'output-0'),
				createMockEdge('n2', 'n3', 'output-0'),
			];
			const serialized = utils.serializeConnections(originalEdges);
			const deserialized = utils.deserializeConnections(serialized);
			expect(deserialized).toHaveLength(2);
			expect(deserialized[0].source).toBe('n1');
			expect(deserialized[1].source).toBe('n2');
		});
		it('TC-T1-F0.5-4: full round-trip preserves fan-out target connections', async () => {
			const utils = await getConnectionUtils();
			const originalEdges = [
				createMockEdge('src_hub', 'worker1', 'output-0'),
				createMockEdge('src_hub', 'worker2', 'output-0'),
				createMockEdge('src_hub', 'worker3', 'output-0'),
			];
			const serialized = utils.serializeConnections(originalEdges);
			const deserialized = utils.deserializeConnections(serialized);
			expect(deserialized).toHaveLength(3);
			deserialized.forEach((e) => {
				expect(e.source).toBe('src_hub');
				expect(e.sourceHandle).toBe('output-0');
			});
		});
		it('TC-T1-F0.5-5: full round-trip preserves sparse Switch outputs (port 1 and 4 only)', async () => {
			const utils = await getConnectionUtils();
			const originalEdges = [
				createMockEdge('switch_sparse', 'dest_1', 'output-1'),
				createMockEdge('switch_sparse', 'dest_4', 'output-4'),
			];
			const serialized = utils.serializeConnections(originalEdges);
			const deserialized = utils.deserializeConnections(serialized);
			expect(deserialized).toHaveLength(2);
			expect(deserialized.find((e) => e.target === 'dest_1')?.sourceHandle).toBe('output-1');
			expect(deserialized.find((e) => e.target === 'dest_4')?.sourceHandle).toBe('output-4');
		});
	});
	describe('F1.4: Deterministic Node Placement (nodePlacement)', () => {
		it('TC-T1-F1.4-1: places new node at viewport center when no selected node provided', async () => {
			const placement = await getNodePlacement();
			const pos = placement.calculateClickPosition([], null, { x: 500, y: 300 });
			expect(pos).toEqual({ x: 500, y: 300 });
		});
		it('TC-T1-F1.4-2: places new node at structured right offset from selected node', async () => {
			const placement = await getNodePlacement();
			const selected = createMockNode('node1', 'webhook', 100, 100);
			const pos = placement.calculateClickPosition([selected], selected);
			expect(pos.x).toBeGreaterThan(selected.position.x);
			expect(pos.y).toBe(selected.position.y);
		});
		it('TC-T1-F1.4-3: sequential additions without overlap produce unique non-overlapping coordinates', async () => {
			const placement = await getNodePlacement();
			const n1 = createMockNode('n1', 'webhook', 200, 200);
			const pos2 = placement.calculateClickPosition([n1], null, { x: 200, y: 200 });
			expect(pos2).not.toEqual({ x: 200, y: 200 });
		});
		it('TC-T1-F1.4-4: generates unique collision-free node IDs', async () => {
			const placement = await getNodePlacement();
			const existing = [createMockNode('node_1', 'webhook')];
			const newId = placement.generateUniqueNodeId(existing, 'node');
			expect(newId).not.toBe('node_1');
			expect(newId.startsWith('node_')).toBe(true);
		});
		it('TC-T1-F1.4-5: ID generator increments prefix index if candidate already exists', async () => {
			const placement = await getNodePlacement();
			const existing = [createMockNode('node_1', 'webhook'), createMockNode('node_2', 'action')];
			const newId = placement.generateUniqueNodeId(existing, 'node');
			expect(existing.map((n) => n.id)).not.toContain(newId);
		});
	});
	describe('F2.2: Viewport Storage & Restore (viewportStorage)', () => {
		beforeEach(() => {
			const mockStorage = new MockLocalStorage();
			Object.defineProperty(globalThis, 'localStorage', {
				value: mockStorage,
				writable: true,
			});
		});
		it('TC-T1-F2.2-1: saves viewport state {x, y, zoom} keyed by workflow.id', async () => {
			const storage = await getViewportStorage();
			storage.saveWorkflowViewport('wf_test_1', { x: 120, y: 180, zoom: 0.8 });
			const raw = localStorage.getItem('deskmation_viewport_wf_test_1');
			expect(raw).not.toBeNull();
		});
		it('TC-T1-F2.2-2: retrieves exact saved viewport state by workflow.id', async () => {
			const storage = await getViewportStorage();
			storage.saveWorkflowViewport('wf_test_2', { x: 250, y: 350, zoom: 0.65 });
			const restored = storage.getWorkflowViewport('wf_test_2');
			expect(restored).toEqual({ x: 250, y: 350, zoom: 0.65 });
		});
		it('TC-T1-F2.2-3: stores distinct viewports for separate workflow IDs independently', async () => {
			const storage = await getViewportStorage();
			storage.saveWorkflowViewport('wf_A', { x: 10, y: 10, zoom: 0.9 });
			storage.saveWorkflowViewport('wf_B', { x: 99, y: 99, zoom: 0.3 });
			expect(storage.getWorkflowViewport('wf_A')).toEqual({ x: 10, y: 10, zoom: 0.9 });
			expect(storage.getWorkflowViewport('wf_B')).toEqual({ x: 99, y: 99, zoom: 0.3 });
		});
		it('TC-T1-F2.2-4: overwrites existing viewport on subsequent save for same workflow ID', async () => {
			const storage = await getViewportStorage();
			storage.saveWorkflowViewport('wf_overwrite', { x: 50, y: 50, zoom: 0.5 });
			storage.saveWorkflowViewport('wf_overwrite', { x: 150, y: 250, zoom: 0.85 });
			expect(storage.getWorkflowViewport('wf_overwrite')).toEqual({ x: 150, y: 250, zoom: 0.85 });
		});
		it('TC-T1-F2.2-5: returns null when no viewport has been saved for a workflow ID', async () => {
			const storage = await getViewportStorage();
			expect(storage.getWorkflowViewport('unseen_wf_id')).toBeNull();
		});
	});
	describe('F3.4: Non-Destructive JSON Import', () => {
		it('TC-T1-F3.4-3: imported workflow connections are deserialized to canvas edges', async () => {
			const utils = await getConnectionUtils();
			const importedConnections = {
				imp_1: {
					main: [[{ node: 'imp_2', type: 'main', index: 0 }]],
				},
			};
			const edges = utils.deserializeConnections(importedConnections);
			expect(edges).toHaveLength(1);
			expect(edges[0].source).toBe('imp_1');
		});
	});
	describe('F3.5: Live Canvas State Export', () => {
		it('TC-T1-F3.5-2: export workflow captures current live serialized edges', async () => {
			const utils = await getConnectionUtils();
			const liveEdges = [createMockEdge('live_1', 'live_2', 'output-0')];
			const connections = utils.serializeConnections(liveEdges);
			expect(connections.live_1.main[0]).toHaveLength(1);
		});
	});
});
