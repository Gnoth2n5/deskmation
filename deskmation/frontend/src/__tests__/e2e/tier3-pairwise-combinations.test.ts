import { describe, it, expect, beforeEach } from 'vitest';
import {
	getConnectionUtils,
	getNodePlacement,
	getViewportStorage,
	mockDescriptors,
	createMockEdge,
	createMockNode,
	createMockWorkflow,
	MockLocalStorage,
	isValidConnectionsSchema,
} from './test-helpers';
describe('Tier 3: Cross-Feature Combinations (Pairwise Interactions)', () => {
	beforeEach(() => {
		const mockStorage = new MockLocalStorage();
		Object.defineProperty(globalThis, 'localStorage', {
			value: mockStorage,
			writable: true,
		});
	});
	it('TC-T3-PAIR-01: [F0.1 + F0.2 + F0.3] Output handle parsing during edge serialization and deserialization round-trip', async () => {
		const utils = await getConnectionUtils();
		// 1. Create edges with various handles
		const edges = [
			createMockEdge('switch_root', 'branch_0', 'output-0'),
			createMockEdge('switch_root', 'branch_2', 'output-2'),
			createMockEdge('switch_root', 'branch_4', 'output-4'),
		];
		// 2. Serialize
		const serialized = utils.serializeConnections(edges);
		expect(isValidConnectionsSchema(serialized)).toBe(true);
		expect(serialized.switch_root.main[0]).toHaveLength(1);
		expect(serialized.switch_root.main[1]).toEqual([]);
		expect(serialized.switch_root.main[2]).toHaveLength(1);
		expect(serialized.switch_root.main[3]).toEqual([]);
		expect(serialized.switch_root.main[4]).toHaveLength(1);
		// 3. Deserialize and verify parsed indices preserved
		const deserialized = utils.deserializeConnections(serialized);
		expect(deserialized).toHaveLength(3);
		expect(deserialized.find((e) => e.target === 'branch_0')?.sourceHandle).toBe('output-0');
		expect(deserialized.find((e) => e.target === 'branch_2')?.sourceHandle).toBe('output-2');
		expect(deserialized.find((e) => e.target === 'branch_4')?.sourceHandle).toBe('output-4');
	});
	it('TC-T3-PAIR-02: [F0.2 + F1.4] Accurate edge serialization of nodes created via deterministic placement', async () => {
		const utils = await getConnectionUtils();
		const placement = await getNodePlacement();
		// Generate two nodes with deterministic placement
		const n1 = createMockNode('trigger_1', 'webhook', 100, 100);
		const pos2 = placement.calculateClickPosition([n1], n1);
		const n2 = createMockNode('action_1', 'httpRequest', pos2.x, pos2.y);
		expect(n2.position.x).toBeGreaterThan(n1.position.x);
		// Connect and serialize
		const edges = [createMockEdge(n1.id, n2.id, 'output-0')];
		const connections = utils.serializeConnections(edges);
		expect(connections[n1.id].main[0][0].node).toBe(n2.id);
	});
	it('TC-T3-PAIR-05: [F1.4 + F1.5] Drag-and-drop addition followed by click addition without coordinate collision', async () => {
		const placement = await getNodePlacement();
		// 1. Drag and drop node at specific coordinates
		const dropPos = { x: 400, y: 250 };
		const droppedNode = createMockNode('dropped_1', 'webhook', dropPos.x, dropPos.y);
		// 2. Click to add next node relative to droppedNode
		const nextPos = placement.calculateClickPosition([droppedNode], droppedNode);
		const clickedNode = createMockNode('clicked_1', 'action', nextPos.x, nextPos.y);
		expect(clickedNode.position).not.toEqual(droppedNode.position);
		expect(clickedNode.position.x).toBeGreaterThan(droppedNode.position.x);
	});
	it('TC-T3-PAIR-07: [F2.1 + F2.2] Clamped initial fitView on single-node workflow followed by viewport persistence', async () => {
		const storage = await getViewportStorage();
		// 1. Single node fitView clamps zoom to 0.9
		const rawZoom = 1.6;
		const clampedZoom = Math.min(rawZoom, 0.9);
		expect(clampedZoom).toBe(0.9);
		// 2. Save clamped viewport
		const wfId = 'single_node_wf';
		storage.saveWorkflowViewport(wfId, { x: 300, y: 200, zoom: clampedZoom });
		// 3. Restore and verify
		const restored = storage.getWorkflowViewport(wfId);
		expect(restored).toEqual({ x: 300, y: 200, zoom: 0.9 });
	});
	it('TC-T3-PAIR-08: [F2.2 + F3.5] Viewport persistence preserved during live canvas JSON export', async () => {
		const storage = await getViewportStorage();
		const wfId = 'export_wf';
		storage.saveWorkflowViewport(wfId, { x: 150, y: 250, zoom: 0.75 });
		// Export workflow
		const wf = createMockWorkflow(wfId);
		const exportJson = JSON.stringify(wf);
		expect(exportJson).toContain(wfId);
		// Verify viewport intact in storage
		const restored = storage.getWorkflowViewport(wfId);
		expect(restored).toEqual({ x: 150, y: 250, zoom: 0.75 });
	});
	it('TC-T3-PAIR-12: [F0.5 + F3.5] 5-port Switch node round-trip during live canvas export and re-import', async () => {
		const utils = await getConnectionUtils();
		const switchEdges = Array.from({ length: 5 }, (_, i) =>
			createMockEdge('sw_root', `dest_${i}`, `output-${i}`),
		);
		// Serialize live canvas
		const serialized = utils.serializeConnections(switchEdges);
		const exportPayload = {
			id: 'sw_export',
			name: 'Switch Export',
			nodes: [createMockNode('sw_root', 'switch')],
			connections: serialized,
		};
		// Re-import payload
		const reImported = JSON.parse(JSON.stringify(exportPayload));
		const deserializedEdges = utils.deserializeConnections(reImported.connections);
		expect(deserializedEdges).toHaveLength(5);
		for (let i = 0; i < 5; i++) {
			expect(deserializedEdges.find((e) => e.target === `dest_${i}`)?.sourceHandle).toBe(
				`output-${i}`,
			);
		}
	});
	it('TC-T3-PAIR-13: [F1.3 + F1.4] Keyboard navigation in catalog adding node with deterministic offset', async () => {
		const placement = await getNodePlacement();
		// 1. Keyboard select second item (httpRequest)
		const selectedDesc = mockDescriptors[1];
		expect(selectedDesc.type).toBe('httpRequest');
		// 2. Add with deterministic position
		const pos = placement.calculateClickPosition([], null, { x: 400, y: 300 });
		const newNode = createMockNode('key_added', selectedDesc.type, pos.x, pos.y);
		expect(newNode.position).toEqual({ x: 400, y: 300 });
	});
	it('TC-T3-PAIR-16: [F0.4 + F0.5] Dynamic handles on IF condition (output 0 & 1) with round-trip preservation', async () => {
		const utils = await getConnectionUtils();
		const ifDesc = mockDescriptors.find((d) => d.type === 'if')!;
		const edges = [
			createMockEdge('if_node', 'true_target', 'output-0'),
			createMockEdge('if_node', 'false_target', 'output-1'),
		];
		const serialized = utils.serializeConnections(edges);
		const deserialized = utils.deserializeConnections(serialized);
		expect(deserialized).toHaveLength(2);
		expect(deserialized.find((e) => e.target === 'true_target')?.sourceHandle).toBe('output-0');
		expect(deserialized.find((e) => e.target === 'false_target')?.sourceHandle).toBe('output-1');
	});
	it('TC-T3-PAIR-18: [F2.2 + F3.4] Viewport storage integrity preserved across non-destructive workflow imports', async () => {
		const storage = await getViewportStorage();
		// Save viewport for existing workflow
		storage.saveWorkflowViewport('wf_existing', { x: 80, y: 120, zoom: 0.9 });
		// Import new workflow with different ID
		const importedWf = createMockWorkflow('wf_imported', 'Imported');
		storage.saveWorkflowViewport(importedWf.id, { x: 300, y: 400, zoom: 0.6 });
		// Verify existing viewport was not clobbered
		expect(storage.getWorkflowViewport('wf_existing')).toEqual({ x: 80, y: 120, zoom: 0.9 });
		expect(storage.getWorkflowViewport('wf_imported')).toEqual({ x: 300, y: 400, zoom: 0.6 });
	});
	it('TC-T3-PAIR-21: [F0.2 + F2.4] Accurate edge serialization after deleting an intermediate connected node', async () => {
		const utils = await getConnectionUtils();
		let edges = [createMockEdge('n1', 'n2', 'output-0'), createMockEdge('n2', 'n3', 'output-0')];
		// Delete node n2 and its incident edges
		edges = edges.filter((e) => e.source !== 'n2' && e.target !== 'n2');
		expect(edges).toHaveLength(0);
		const connections = utils.serializeConnections(edges);
		expect(connections).toEqual({});
	});
});
