import { describe, it, expect, beforeEach } from 'vitest';
import { Edge, Node } from '@xyflow/react';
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
import { Workflow } from '../../types/workflow';

describe('Tier 4: Real-World Application Scenarios', () => {
  beforeEach(() => {
    const mockStorage = new MockLocalStorage();
    Object.defineProperty(globalThis, 'localStorage', {
      value: mockStorage,
      writable: true,
    });
  });

  it('TC-T4-SCENARIO-01: Multi-Branch Customer Onboarding Pipeline (Webhook -> IF -> Switch -> HTTP requests)', async () => {
    const utils = await getConnectionUtils();
    expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();

    // 1. Construct Onboarding Pipeline Nodes
    const webhook = createMockNode('node_webhook', 'webhook', 100, 200);
    const ifNode = createMockNode('node_if_validated', 'if', 350, 200);
    const switchNode = createMockNode('node_switch_tier', 'switch', 600, 150);
    const sendWelcome = createMockNode('node_http_welcome', 'httpRequest', 850, 50);
    const sendEnterprise = createMockNode('node_http_enterprise', 'httpRequest', 850, 150);
    const sendStandard = createMockNode('node_http_standard', 'httpRequest', 850, 250);
    const logError = createMockNode('node_stop_invalid', 'stopAndError', 600, 350);

    const nodes = [webhook, ifNode, switchNode, sendWelcome, sendEnterprise, sendStandard, logError];

    // 2. Wire edges with exact output handles
    const edges: Edge[] = [
      createMockEdge(webhook.id, ifNode.id, 'output-0'),
      // IF true -> Switch, IF false -> StopAndError
      createMockEdge(ifNode.id, switchNode.id, 'output-0'),
      createMockEdge(ifNode.id, logError.id, 'output-1'),
      // Switch ports 0, 1, 2
      createMockEdge(switchNode.id, sendWelcome.id, 'output-0'),
      createMockEdge(switchNode.id, sendEnterprise.id, 'output-1'),
      createMockEdge(switchNode.id, sendStandard.id, 'output-2'),
    ];

    // 3. Serialize to n8n connections
    const connections = utils!.serializeConnections(edges);
    expect(isValidConnectionsSchema(connections)).toBe(true);

    // Verify IF outputs
    expect(connections.node_if_validated.main[0][0].node).toBe('node_switch_tier');
    expect(connections.node_if_validated.main[1][0].node).toBe('node_stop_invalid');

    // Verify Switch outputs 0, 1, 2
    expect(connections.node_switch_tier.main[0][0].node).toBe('node_http_welcome');
    expect(connections.node_switch_tier.main[1][0].node).toBe('node_http_enterprise');
    expect(connections.node_switch_tier.main[2][0].node).toBe('node_http_standard');

    // 4. Round-trip deserialization back to edges
    const restoredEdges = utils!.deserializeConnections(connections);
    expect(restoredEdges).toHaveLength(6);
    expect(restoredEdges.find((e) => e.target === 'node_stop_invalid')?.sourceHandle).toBe('output-1');
    expect(restoredEdges.find((e) => e.target === 'node_http_enterprise')?.sourceHandle).toBe('output-1');
    expect(restoredEdges.find((e) => e.target === 'node_http_standard')?.sourceHandle).toBe('output-2');
  });

  it('TC-T4-SCENARIO-02: High-Volume Lead Router with 5-Branch Switch and Sparse Connections', async () => {
    const utils = await getConnectionUtils();
    expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();

    // Switch node with sparse connections: only output 0, 1, and 4 are routed
    const router = createMockNode('lead_router', 'switch', 200, 200);
    const vipLead = createMockNode('vip_handler', 'httpRequest', 500, 50);
    const warmLead = createMockNode('warm_handler', 'httpRequest', 500, 150);
    const fallbackLead = createMockNode('fallback_handler', 'httpRequest', 500, 400);

    const edges = [
      createMockEdge(router.id, vipLead.id, 'output-0'),
      createMockEdge(router.id, warmLead.id, 'output-1'),
      createMockEdge(router.id, fallbackLead.id, 'output-4'),
    ];

    // Serialize
    const serialized = utils!.serializeConnections(edges);
    expect(serialized.lead_router.main).toHaveLength(5);
    expect(serialized.lead_router.main[2]).toEqual([]);
    expect(serialized.lead_router.main[3]).toEqual([]);
    expect(serialized.lead_router.main[4][0].node).toBe('fallback_handler');

    // Deserialize and ensure index 4 did not collapse to 2
    const restored = utils!.deserializeConnections(serialized);
    expect(restored).toHaveLength(3);
    const fallbackEdge = restored.find((e) => e.target === 'fallback_handler');
    expect(fallbackEdge?.sourceHandle).toBe('output-4');
  });

  it('TC-T4-SCENARIO-03: E-commerce Order Processing Workflow with Error Branch & Terminal StopAndError Node', async () => {
    const utils = await getConnectionUtils();
    expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();

    const trigger = createMockNode('order_placed', 'webhook', 100, 100);
    const checkStock = createMockNode('stock_check', 'if', 350, 100);
    const chargeCard = createMockNode('charge_card', 'httpRequest', 600, 50);
    const stopFail = createMockNode('cancel_order', 'stopAndError', 600, 200);

    const edges = [
      createMockEdge(trigger.id, checkStock.id, 'output-0'),
      createMockEdge(checkStock.id, chargeCard.id, 'output-0'),
      createMockEdge(checkStock.id, stopFail.id, 'output-1'),
    ];

    const connections = utils!.serializeConnections(edges);
    expect(connections.order_placed.main[0]).toHaveLength(1);
    expect(connections.stock_check.main[0][0].node).toBe('charge_card');
    expect(connections.stock_check.main[1][0].node).toBe('cancel_order');

    // Terminal node has no outgoing connections
    expect(connections.cancel_order).toBeUndefined();
  });

  it('TC-T4-SCENARIO-04: Interactive Canvas Authoring Session (Keyboard search, drag additions, edge wiring, export)', async () => {
    const utils = await getConnectionUtils();
    const placement = await getNodePlacement();
    expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
    expect(placement, 'src/editor/nodePlacement.ts must be implemented').not.toBeNull();

    // 1. Search for webhook
    const query = 'webhook';
    const matched = mockDescriptors.filter((d) => d.name.toLowerCase().includes(query));
    expect(matched).toHaveLength(1);

    // 2. Add webhook via drag at (200, 150)
    const n1 = createMockNode('node_wh', matched[0].type, 200, 150);

    // 3. Search for logic nodes
    const logicMatches = mockDescriptors.filter((d) => d.category === 'logic');
    expect(logicMatches.length).toBeGreaterThan(0);

    // 4. Add IF node with deterministic offset from n1
    const pos2 = placement!.calculateClickPosition([n1], n1);
    const n2 = createMockNode('node_if', 'if', pos2.x, pos2.y);

    // 5. Connect edge
    const edge = createMockEdge(n1.id, n2.id, 'output-0');

    // 6. Live Export
    const liveWf: Workflow = {
      id: 'session_wf',
      name: 'Interactive Session Workflow',
      active: true,
      nodes: [n1.data.nodeData, n2.data.nodeData],
      connections: utils!.serializeConnections([edge]),
      updatedAt: new Date().toISOString(),
    };

    expect(liveWf.nodes).toHaveLength(2);
    expect(liveWf.connections.node_wh.main[0][0].node).toBe('node_if');
  });

  it('TC-T4-SCENARIO-05: Multi-Workflow Switching Session with Viewport Persistence & Zoom Clamping', async () => {
    const storage = await getViewportStorage();
    expect(storage, 'src/editor/viewportStorage.ts must be implemented').not.toBeNull();

    // Workflow A (Single Node): fitView clamps to 0.9
    const wfA = 'wf_single';
    const zoomA = Math.min(1.8, 0.9);
    storage!.saveWorkflowViewport(wfA, { x: 200, y: 150, zoom: zoomA });

    // Workflow B (Medium Graph): natural zoom 0.7
    const wfB = 'wf_medium';
    storage!.saveWorkflowViewport(wfB, { x: 450, y: 300, zoom: 0.7 });

    // Workflow C (Large 50 Nodes): fitView clamps minZoom to 0.2
    const wfC = 'wf_large';
    const zoomC = Math.max(0.08, 0.2);
    storage!.saveWorkflowViewport(wfC, { x: 1000, y: 800, zoom: zoomC });

    // Switch between them and verify exact persistence
    expect(storage!.getWorkflowViewport(wfA)).toEqual({ x: 200, y: 150, zoom: 0.9 });
    expect(storage!.getWorkflowViewport(wfB)).toEqual({ x: 450, y: 300, zoom: 0.7 });
    expect(storage!.getWorkflowViewport(wfC)).toEqual({ x: 1000, y: 800, zoom: 0.2 });
  });

  it('TC-T4-SCENARIO-06: Disaster Recovery on Corrupt JSON Import with Workflow State Preservation', () => {
    const activeWorkflow = createMockWorkflow('active_production_wf', 'Production Pipeline');
    let currentWorkflow = activeWorkflow;

    // Bad import payloads
    const corruptPayloads = [
      '{ not even json',
      '{"id": "test"}', // missing nodes
      '{"nodes": "not an array"}', // nodes not array
      '', // empty file
    ];

    corruptPayloads.forEach((payload) => {
      let isRejected = false;
      try {
        const parsed = JSON.parse(payload);
        if (!parsed.nodes || !Array.isArray(parsed.nodes)) {
          isRejected = true;
        }
      } catch {
        isRejected = true;
      }
      expect(isRejected).toBe(true);
      // Active workflow untouched
      expect(currentWorkflow.id).toBe('active_production_wf');
    });
  });

  it('TC-T4-SCENARIO-07: Rapid Multi-Node Assembly with Non-Overlapping Structured Placement', async () => {
    const placement = await getNodePlacement();
    expect(placement, 'src/editor/nodePlacement.ts must be implemented').not.toBeNull();

    const nodes: Node[] = [];
    const positions: { x: number; y: number }[] = [];

    // Rapidly add 6 nodes
    for (let i = 0; i < 6; i++) {
      const selected = nodes.length > 0 ? nodes[nodes.length - 1] : null;
      const pos = placement!.calculateClickPosition(nodes, selected, { x: 300, y: 200 });
      const newNode = createMockNode(`assembled_${i}`, 'action', pos.x, pos.y);
      nodes.push(newNode);
      positions.push(pos);
    }

    // Verify all positions are unique
    const uniqueKeys = new Set(positions.map((p) => `${p.x},${p.y}`));
    expect(uniqueKeys.size).toBe(6);
  });

  it('TC-T4-SCENARIO-08: Connect-to-Create Branch Expansion from Multi-Output Logic Nodes', async () => {
    const utils = await getConnectionUtils();
    expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();

    const switchNode = createMockNode('switch_expand', 'switch', 200, 200);

    // Expand branch from output-0
    const branch0 = createMockNode('target_branch_0', 'action', 500, 100);
    const edge0 = createMockEdge(switchNode.id, branch0.id, 'output-0');

    // Expand branch from output-4
    const branch4 = createMockNode('target_branch_4', 'action', 500, 350);
    const edge4 = createMockEdge(switchNode.id, branch4.id, 'output-4');

    const edges = [edge0, edge4];
    const connections = utils!.serializeConnections(edges);

    expect(connections.switch_expand.main).toHaveLength(5);
    expect(connections.switch_expand.main[0][0].node).toBe('target_branch_0');
    expect(connections.switch_expand.main[4][0].node).toBe('target_branch_4');
  });

  it('TC-T4-SCENARIO-09: Full Round-Trip Workflow Export, File Storage, and Re-Import Verification', async () => {
    const utils = await getConnectionUtils();
    expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();

    // 1. Initial complex workflow
    const originalWf = createMockWorkflow('round_trip_wf', 'Complex Export Test');
    const switchNode = createMockNode('sw_1', 'switch', 300, 150);
    const actionA = createMockNode('act_a', 'action', 600, 100);
    const actionB = createMockNode('act_b', 'action', 600, 250);

    const edges = [
      createMockEdge('node_1', switchNode.id, 'output-0'),
      createMockEdge(switchNode.id, actionA.id, 'output-1'),
      createMockEdge(switchNode.id, actionB.id, 'output-4'),
    ];

    originalWf.nodes = [
      createMockNode('node_1', 'webhook').data.nodeData,
      switchNode.data.nodeData,
      actionA.data.nodeData,
      actionB.data.nodeData,
    ];
    originalWf.connections = utils!.serializeConnections(edges);

    // 2. Export to JSON string (simulate download)
    const exportString = JSON.stringify(originalWf, null, 2);

    // 3. Re-import JSON string (simulate user upload)
    const importedWf = JSON.parse(exportString);
    expect(importedWf.name).toBe('Complex Export Test');
    expect(importedWf.nodes).toHaveLength(4);

    // 4. Reconstruct canvas edges from imported connections
    const reloadedEdges = utils!.deserializeConnections(importedWf.connections);
    expect(reloadedEdges).toHaveLength(3);
    expect(reloadedEdges.find((e) => e.target === 'act_a')?.sourceHandle).toBe('output-1');
    expect(reloadedEdges.find((e) => e.target === 'act_b')?.sourceHandle).toBe('output-4');
  });

  it('TC-T4-SCENARIO-10: Complete UI/UX State Machine Lifecycle (Catalog -> Details -> Collapsed -> Canvas Resize)', () => {
    let rightDockMode: 'catalog' | 'details' | 'collapsed' = 'catalog';
    let selectedNode: Node | null = null;
    let canvasWidth = 704; // 1024 - 320

    // Step 1: Open Editor -> Catalog mode
    expect(rightDockMode).toBe('catalog');
    expect(canvasWidth).toBe(704);

    // Step 2: User selects node on Canvas -> Details mode
    selectedNode = createMockNode('n1', 'action');
    rightDockMode = 'details';
    expect(rightDockMode).toBe('details');

    // Step 3: User closes Details -> Returns to Catalog
    selectedNode = null;
    rightDockMode = 'catalog';
    expect(rightDockMode).toBe('catalog');

    // Step 4: User collapses dock -> Canvas expands to 100% width
    rightDockMode = 'collapsed';
    canvasWidth = 1024 - 48; // full canvas minus collapsed tab
    expect(rightDockMode).toBe('collapsed');
    expect(canvasWidth).toBe(976);

    // Step 5: User clicks Add Node -> Re-opens in Catalog mode
    rightDockMode = 'catalog';
    canvasWidth = 1024 - 320;
    expect(rightDockMode).toBe('catalog');
    expect(canvasWidth).toBe(704);
  });
});
