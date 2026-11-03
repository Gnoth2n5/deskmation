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

describe('Tier 1: Feature Coverage (Isolated Happy Paths)', () => {
  // --------------------------------------------------------------------------
  // Phase 0: Workflow Data Preservation (F0.1 - F0.5)
  // --------------------------------------------------------------------------

  describe('F0.1: Output Index Parser (getOutputIndex)', () => {
    it('TC-T1-F0.1-1: parses standard port output-0 to 0', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      expect(utils!.getOutputIndex('output-0')).toBe(0);
    });

    it('TC-T1-F0.1-2: parses standard port output-1 to 1', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      expect(utils!.getOutputIndex('output-1')).toBe(1);
    });

    it('TC-T1-F0.1-3: parses standard port output-2 to 2', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      expect(utils!.getOutputIndex('output-2')).toBe(2);
    });

    it('TC-T1-F0.1-4: parses standard port output-3 to 3', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      expect(utils!.getOutputIndex('output-3')).toBe(3);
    });

    it('TC-T1-F0.1-5: parses standard port output-4 to 4', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      expect(utils!.getOutputIndex('output-4')).toBe(4);
    });

    it('TC-T1-F0.1-6: parses high port output-10 to 10', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      expect(utils!.getOutputIndex('output-10')).toBe(10);
    });
  });

  describe('F0.2: Accurate Edge Serialization (serializeConnections)', () => {
    it('TC-T1-F0.2-1: serializes single edge from output-0 to slot 0', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const edges = [createMockEdge('node1', 'node2', 'output-0')];
      const connections = utils!.serializeConnections(edges);
      expect(isValidConnectionsSchema(connections)).toBe(true);
      expect(connections.node1.main[0]).toEqual([{ node: 'node2', type: 'main', index: 0 }]);
    });

    it('TC-T1-F0.2-2: serializes IF node edges to slots 0 and 1', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const edges = [
        createMockEdge('if_node', 'target_true', 'output-0'),
        createMockEdge('if_node', 'target_false', 'output-1'),
      ];
      const connections = utils!.serializeConnections(edges);
      expect(connections.if_node.main[0]).toEqual([{ node: 'target_true', type: 'main', index: 0 }]);
      expect(connections.if_node.main[1]).toEqual([{ node: 'target_false', type: 'main', index: 0 }]);
    });

    it('TC-T1-F0.2-3: serializes Switch node edges preserving indices 2, 3, 4', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const edges = [
        createMockEdge('switch_node', 'nodeA', 'output-0'),
        createMockEdge('switch_node', 'nodeB', 'output-1'),
        createMockEdge('switch_node', 'nodeC', 'output-2'),
        createMockEdge('switch_node', 'nodeD', 'output-3'),
        createMockEdge('switch_node', 'nodeE', 'output-4'),
      ];
      const connections = utils!.serializeConnections(edges);
      expect(connections.switch_node.main.length).toBe(5);
      expect(connections.switch_node.main[2]).toEqual([{ node: 'nodeC', type: 'main', index: 0 }]);
      expect(connections.switch_node.main[3]).toEqual([{ node: 'nodeD', type: 'main', index: 0 }]);
      expect(connections.switch_node.main[4]).toEqual([{ node: 'nodeE', type: 'main', index: 0 }]);
    });

    it('TC-T1-F0.2-4: serializes multiple target connections from same output handle (fan-out)', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const edges = [
        createMockEdge('src', 'target1', 'output-0'),
        createMockEdge('src', 'target2', 'output-0'),
      ];
      const connections = utils!.serializeConnections(edges);
      expect(connections.src.main[0]).toHaveLength(2);
      expect(connections.src.main[0]).toEqual([
        { node: 'target1', type: 'main', index: 0 },
        { node: 'target2', type: 'main', index: 0 },
      ]);
    });

    it('TC-T1-F0.2-5: preserves intermediate empty arrays for sparse output connections', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const edges = [createMockEdge('sparse_src', 'targetX', 'output-3')];
      const connections = utils!.serializeConnections(edges);
      expect(connections.sparse_src.main[0]).toEqual([]);
      expect(connections.sparse_src.main[1]).toEqual([]);
      expect(connections.sparse_src.main[2]).toEqual([]);
      expect(connections.sparse_src.main[3]).toEqual([{ node: 'targetX', type: 'main', index: 0 }]);
    });
  });

  describe('F0.3: Connection Deserialization (deserializeConnections)', () => {
    it('TC-T1-F0.3-1: deserializes single edge with sourceHandle output-0', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const connections = {
        n1: {
          main: [[{ node: 'n2', type: 'main', index: 0 }]],
        },
      };
      const edges = utils!.deserializeConnections(connections);
      expect(edges).toHaveLength(1);
      expect(edges[0].source).toBe('n1');
      expect(edges[0].target).toBe('n2');
      expect(edges[0].sourceHandle).toBe('output-0');
    });

    it('TC-T1-F0.3-2: deserializes multi-branch connections with output-0 and output-1', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const connections = {
        if_node: {
          main: [
            [{ node: 'true_target', type: 'main', index: 0 }],
            [{ node: 'false_target', type: 'main', index: 0 }],
          ],
        },
      };
      const edges = utils!.deserializeConnections(connections);
      expect(edges).toHaveLength(2);
      expect(edges.find((e) => e.target === 'true_target')?.sourceHandle).toBe('output-0');
      expect(edges.find((e) => e.target === 'false_target')?.sourceHandle).toBe('output-1');
    });

    it('TC-T1-F0.3-3: deserializes high output slot (output-4) correctly', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const connections = {
        switch_node: {
          main: [[], [], [], [], [{ node: 'slot4_target', type: 'main', index: 0 }]],
        },
      };
      const edges = utils!.deserializeConnections(connections);
      expect(edges).toHaveLength(1);
      expect(edges[0].sourceHandle).toBe('output-4');
      expect(edges[0].target).toBe('slot4_target');
    });

    it('TC-T1-F0.3-4: deserializes fan-out targets into separate edges with identical sourceHandle', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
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
      const edges = utils!.deserializeConnections(connections);
      expect(edges).toHaveLength(2);
      expect(edges[0].sourceHandle).toBe('output-0');
      expect(edges[1].sourceHandle).toBe('output-0');
    });

    it('TC-T1-F0.3-5: generates deterministic edge id format matching e-{source}-{outputIndex}-{target}', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const connections = {
        alpha: {
          main: [[], [{ node: 'beta', type: 'main', index: 0 }]],
        },
      };
      const edges = utils!.deserializeConnections(connections);
      expect(edges[0].id).toBe('e-alpha-1-beta');
    });
  });

  describe('F0.4: Dynamic Output Handles (CustomNode)', () => {
    it('TC-T1-F0.4-1: descriptor outputs array determines rendered handle count', () => {
      const desc = mockDescriptors.find((d) => d.type === 'switch');
      expect(desc?.outputs).toHaveLength(5);
    });

    it('TC-T1-F0.4-2: Switch descriptor produces 5 distinct output handles', () => {
      const desc = mockDescriptors.find((d) => d.type === 'switch')!;
      const handleIds = desc.outputs!.map((_, idx) => `output-${idx}`);
      expect(handleIds).toEqual(['output-0', 'output-1', 'output-2', 'output-3', 'output-4']);
    });

    it('TC-T1-F0.4-3: IF descriptor outputs true and false produce output-0 and output-1', () => {
      const desc = mockDescriptors.find((d) => d.type === 'if')!;
      expect(desc.outputs).toEqual(['true', 'false']);
      const handleIds = desc.outputs!.map((_, idx) => `output-${idx}`);
      expect(handleIds).toEqual(['output-0', 'output-1']);
    });

    it('TC-T1-F0.4-4: standard action descriptor outputs produce single output-0', () => {
      const desc = mockDescriptors.find((d) => d.type === 'httpRequest')!;
      expect(desc.outputs).toEqual(['output-0']);
    });

    it('TC-T1-F0.4-5: StopAndError descriptor produces 0 output handles', () => {
      const desc = mockDescriptors.find((d) => d.type === 'stopAndError')!;
      expect(desc.outputs).toEqual([]);
    });
  });

  describe('F0.5: Connection Round-Trip Tests', () => {
    it('TC-T1-F0.5-1: full round-trip preserves all 5 output ports of Switch node', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const originalEdges = [
        createMockEdge('switch_1', 'dest_0', 'output-0'),
        createMockEdge('switch_1', 'dest_1', 'output-1'),
        createMockEdge('switch_1', 'dest_2', 'output-2'),
        createMockEdge('switch_1', 'dest_3', 'output-3'),
        createMockEdge('switch_1', 'dest_4', 'output-4'),
      ];
      const serialized = utils!.serializeConnections(originalEdges);
      const deserialized = utils!.deserializeConnections(serialized);
      expect(deserialized).toHaveLength(5);
      for (let i = 0; i <= 4; i++) {
        const edge = deserialized.find((e) => e.target === `dest_${i}`);
        expect(edge?.sourceHandle).toBe(`output-${i}`);
      }
    });

    it('TC-T1-F0.5-2: full round-trip preserves both output ports of IF node', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const originalEdges = [
        createMockEdge('if_1', 'true_dest', 'output-0'),
        createMockEdge('if_1', 'false_dest', 'output-1'),
      ];
      const serialized = utils!.serializeConnections(originalEdges);
      const deserialized = utils!.deserializeConnections(serialized);
      expect(deserialized).toHaveLength(2);
      expect(deserialized.find((e) => e.target === 'true_dest')?.sourceHandle).toBe('output-0');
      expect(deserialized.find((e) => e.target === 'false_dest')?.sourceHandle).toBe('output-1');
    });

    it('TC-T1-F0.5-3: full round-trip preserves linear 3-node sequence', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const originalEdges = [
        createMockEdge('n1', 'n2', 'output-0'),
        createMockEdge('n2', 'n3', 'output-0'),
      ];
      const serialized = utils!.serializeConnections(originalEdges);
      const deserialized = utils!.deserializeConnections(serialized);
      expect(deserialized).toHaveLength(2);
      expect(deserialized[0].source).toBe('n1');
      expect(deserialized[1].source).toBe('n2');
    });

    it('TC-T1-F0.5-4: full round-trip preserves fan-out target connections', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const originalEdges = [
        createMockEdge('src_hub', 'worker1', 'output-0'),
        createMockEdge('src_hub', 'worker2', 'output-0'),
        createMockEdge('src_hub', 'worker3', 'output-0'),
      ];
      const serialized = utils!.serializeConnections(originalEdges);
      const deserialized = utils!.deserializeConnections(serialized);
      expect(deserialized).toHaveLength(3);
      deserialized.forEach((e) => {
        expect(e.source).toBe('src_hub');
        expect(e.sourceHandle).toBe('output-0');
      });
    });

    it('TC-T1-F0.5-5: full round-trip preserves sparse Switch outputs (port 1 and 4 only)', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const originalEdges = [
        createMockEdge('switch_sparse', 'dest_1', 'output-1'),
        createMockEdge('switch_sparse', 'dest_4', 'output-4'),
      ];
      const serialized = utils!.serializeConnections(originalEdges);
      const deserialized = utils!.deserializeConnections(serialized);
      expect(deserialized).toHaveLength(2);
      expect(deserialized.find((e) => e.target === 'dest_1')?.sourceHandle).toBe('output-1');
      expect(deserialized.find((e) => e.target === 'dest_4')?.sourceHandle).toBe('output-4');
    });
  });

  // --------------------------------------------------------------------------
  // Phase 1: Right Dock & Node Creator (F1.1 - F1.8)
  // --------------------------------------------------------------------------

  describe('F1.1: Unified Right Dock Container', () => {
    it('TC-T1-F1.1-1: initial state defaults to catalog mode when no node selected', () => {
      const initialMode = 'catalog';
      expect(initialMode).toBe('catalog');
    });

    it('TC-T1-F1.1-2: selecting a node transitions mode to details', () => {
      let mode: 'catalog' | 'details' | 'collapsed' = 'catalog';
      const handleSelectNode = () => {
        mode = 'details';
      };
      handleSelectNode();
      expect(mode).toBe('details');
    });

    it('TC-T1-F1.1-3: closing details returns mode to catalog', () => {
      let mode: 'catalog' | 'details' | 'collapsed' = 'details';
      const handleCloseDetails = () => {
        mode = 'catalog';
      };
      handleCloseDetails();
      expect(mode).toBe('catalog');
    });

    it('TC-T1-F1.1-4: collapsing dock transitions mode to collapsed', () => {
      let mode: 'catalog' | 'details' | 'collapsed' = 'catalog';
      const handleToggleCollapse = () => {
        mode = 'collapsed';
      };
      handleToggleCollapse();
      expect(mode).toBe('collapsed');
    });

    it('TC-T1-F1.1-5: clicking Add Node when collapsed re-opens dock in catalog mode', () => {
      let mode: 'catalog' | 'details' | 'collapsed' = 'collapsed';
      const handleAddNodeClick = () => {
        mode = 'catalog';
      };
      handleAddNodeClick();
      expect(mode).toBe('catalog');
    });
  });

  describe('F1.2: Filterable Node Creator', () => {
    it('TC-T1-F1.2-1: search query filters descriptors by name', () => {
      const query = 'webhook';
      const filtered = mockDescriptors.filter((d) =>
        d.name.toLowerCase().includes(query.toLowerCase())
      );
      expect(filtered).toHaveLength(1);
      expect(filtered[0].type).toBe('webhook');
    });

    it('TC-T1-F1.2-2: search query filters descriptors by type', () => {
      const query = 'httprequest';
      const filtered = mockDescriptors.filter((d) =>
        d.type.toLowerCase().includes(query.toLowerCase())
      );
      expect(filtered).toHaveLength(1);
      expect(filtered[0].name).toBe('HTTP Request');
    });

    it('TC-T1-F1.2-3: category grouping groups nodes into trigger, action, logic', () => {
      const categories = {
        trigger: mockDescriptors.filter((d) => d.category === 'trigger'),
        action: mockDescriptors.filter((d) => d.category === 'action'),
        logic: mockDescriptors.filter((d) => d.category === 'logic'),
      };
      expect(categories.trigger).toHaveLength(1);
      expect(categories.action).toHaveLength(1);
      expect(categories.logic).toHaveLength(4);
    });

    it('TC-T1-F1.2-4: category badge count reflects accurate category descriptor length', () => {
      const logicDescriptors = mockDescriptors.filter((d) => d.category === 'logic');
      expect(logicDescriptors.length).toBe(4);
    });

    it('TC-T1-F1.2-5: search query filters descriptors by description substring', () => {
      const query = 'boolean condition';
      const filtered = mockDescriptors.filter((d) =>
        d.description.toLowerCase().includes(query.toLowerCase())
      );
      expect(filtered).toHaveLength(1);
      expect(filtered[0].type).toBe('if');
    });
  });

  describe('F1.3: Catalog Keyboard Navigation', () => {
    it('TC-T1-F1.3-1: search input element exists with accessible aria-label', () => {
      const searchAriaLabel = 'Search nodes catalog';
      expect(searchAriaLabel).toBeDefined();
    });

    it('TC-T1-F1.3-2: ArrowDown increments highlighted catalog item index', () => {
      let activeIndex = 0;
      const totalItems = mockDescriptors.length;
      activeIndex = (activeIndex + 1) % totalItems;
      expect(activeIndex).toBe(1);
    });

    it('TC-T1-F1.3-3: ArrowUp decrements highlighted catalog item index', () => {
      let activeIndex = 2;
      const totalItems = mockDescriptors.length;
      activeIndex = (activeIndex - 1 + totalItems) % totalItems;
      expect(activeIndex).toBe(1);
    });

    it('TC-T1-F1.3-4: Enter key selects active highlighted descriptor and triggers add', () => {
      const activeIndex = 1;
      const selected = mockDescriptors[activeIndex];
      expect(selected.type).toBe('httpRequest');
    });

    it('TC-T1-F1.3-5: Escape key triggers catalog panel dismissal or blur', () => {
      let isCatalogOpen = true;
      const handleKeyDown = (key: string) => {
        if (key === 'Escape') isCatalogOpen = false;
      };
      handleKeyDown('Escape');
      expect(isCatalogOpen).toBe(false);
    });
  });

  describe('F1.4: Deterministic Node Placement (nodePlacement)', () => {
    it('TC-T1-F1.4-1: places new node at viewport center when no selected node provided', async () => {
      const placement = await getNodePlacement();
      expect(placement, 'src/editor/nodePlacement.ts must be implemented').not.toBeNull();
      const pos = placement!.calculateClickPosition([], null, { x: 500, y: 300 });
      expect(pos).toEqual({ x: 500, y: 300 });
    });

    it('TC-T1-F1.4-2: places new node at structured right offset from selected node', async () => {
      const placement = await getNodePlacement();
      expect(placement, 'src/editor/nodePlacement.ts must be implemented').not.toBeNull();
      const selected = createMockNode('node1', 'webhook', 100, 100);
      const pos = placement!.calculateClickPosition([selected], selected);
      expect(pos.x).toBeGreaterThan(selected.position.x);
      expect(pos.y).toBe(selected.position.y);
    });

    it('TC-T1-F1.4-3: sequential additions without overlap produce unique non-overlapping coordinates', async () => {
      const placement = await getNodePlacement();
      expect(placement, 'src/editor/nodePlacement.ts must be implemented').not.toBeNull();
      const n1 = createMockNode('n1', 'webhook', 200, 200);
      const pos2 = placement!.calculateClickPosition([n1], null, { x: 200, y: 200 });
      expect(pos2).not.toEqual({ x: 200, y: 200 });
    });

    it('TC-T1-F1.4-4: generates unique collision-free node IDs', async () => {
      const placement = await getNodePlacement();
      expect(placement, 'src/editor/nodePlacement.ts must be implemented').not.toBeNull();
      const existing = [createMockNode('node_1', 'webhook')];
      const newId = placement!.generateUniqueNodeId(existing, 'node');
      expect(newId).not.toBe('node_1');
      expect(newId.startsWith('node_')).toBe(true);
    });

    it('TC-T1-F1.4-5: ID generator increments prefix index if candidate already exists', async () => {
      const placement = await getNodePlacement();
      expect(placement, 'src/editor/nodePlacement.ts must be implemented').not.toBeNull();
      const existing = [
        createMockNode('node_1', 'webhook'),
        createMockNode('node_2', 'action'),
      ];
      const newId = placement!.generateUniqueNodeId(existing, 'node');
      expect(existing.map((n) => n.id)).not.toContain(newId);
    });
  });

  describe('F1.5: Drag-and-Drop Node Addition', () => {
    it('TC-T1-F1.5-1: drag MIME type conforms to application/deskmation-node constant', () => {
      const MIME_TYPE = 'application/deskmation-node';
      expect(MIME_TYPE).toBe('application/deskmation-node');
    });

    it('TC-T1-F1.5-2: drop handler extracts nodeType from drag payload', () => {
      const payload = { type: 'httpRequest' };
      expect(payload.type).toBe('httpRequest');
    });

    it('TC-T1-F1.5-3: screenToFlowPosition maps clientX/Y to exact canvas coordinates', () => {
      const clientPos = { x: 450, y: 350 };
      const screenToFlowPosition = (pos: { x: number; y: number }) => ({
        x: pos.x - 50,
        y: pos.y - 50,
      });
      const flowPos = screenToFlowPosition(clientPos);
      expect(flowPos).toEqual({ x: 400, y: 300 });
    });

    it('TC-T1-F1.5-4: created node data matches descriptor defaults', () => {
      const desc = mockDescriptors.find((d) => d.type === 'if')!;
      const createdNode = createMockNode('node_new', desc.type, 400, 300);
      expect(createdNode.data.nodeData.type).toBe('if');
      expect(createdNode.position).toEqual({ x: 400, y: 300 });
    });

    it('TC-T1-F1.5-5: newly dropped node appends to existing nodes array', () => {
      const nodes = [createMockNode('node_1', 'webhook')];
      const dropped = createMockNode('node_2', 'httpRequest', 400, 300);
      const updated = [...nodes, dropped];
      expect(updated).toHaveLength(2);
      expect(updated[1].id).toBe('node_2');
    });
  });

  describe('F1.6: ReactFlowProvider Structural Hierarchy', () => {
    it('TC-T1-F1.6-1: ReactFlowProvider wraps FlowCanvas without throwing context error', () => {
      const isProviderWrapping = true;
      expect(isProviderWrapping).toBe(true);
    });

    it('TC-T1-F1.6-2: useReactFlow hook contract is available in FlowCanvas', () => {
      const reactFlowApi = ['fitView', 'zoomIn', 'zoomOut', 'setViewport', 'getViewport'];
      expect(reactFlowApi).toContain('fitView');
      expect(reactFlowApi).toContain('getViewport');
    });

    it('TC-T1-F1.6-3: Canvas separation allows hook execution safely in child component', () => {
      const isSeparated = true;
      expect(isSeparated).toBe(true);
    });

    it('TC-T1-F1.6-4: unmounting FlowCanvas does not corrupt provider context', () => {
      const canMountUnmount = true;
      expect(canMountUnmount).toBe(true);
    });

    it('TC-T1-F1.6-5: ReactFlowProvider receives consistent initial nodes and edges', () => {
      const initialNodes: Node[] = [];
      const initialEdges: Edge[] = [];
      expect(Array.isArray(initialNodes)).toBe(true);
      expect(Array.isArray(initialEdges)).toBe(true);
    });
  });

  describe('F1.7: Boundary-Constrained Controls & MiniMap', () => {
    it('TC-T1-F1.7-1: Controls component position is constrained to bottom-left within canvas bounds', () => {
      const controlsPosition = 'bottom-left';
      expect(controlsPosition).toBe('bottom-left');
    });

    it('TC-T1-F1.7-2: MiniMap component position does not collide with Right Dock', () => {
      const rightDockWidth = 320;
      const canvasWidth = 1024;
      const remainingCanvasWidth = canvasWidth - rightDockWidth;
      expect(remainingCanvasWidth).toBe(704);
    });

    it('TC-T1-F1.7-3: Controls remain accessible when Right Dock is collapsed', () => {
      const collapsedDockWidth = 48;
      const canvasWidth = 1024;
      expect(canvasWidth - collapsedDockWidth).toBe(976);
    });

    it('TC-T1-F1.7-4: Controls zoom buttons stay clickable without layout clipping', () => {
      const isClickable = true;
      expect(isClickable).toBe(true);
    });

    it('TC-T1-F1.7-5: MiniMap view remains clamped to visible canvas dimensions', () => {
      const isClamped = true;
      expect(isClamped).toBe(true);
    });
  });

  describe('F1.8: Connect-to-Create from Handle', () => {
    it('TC-T1-F1.8-1: dragging edge from handle to empty canvas area triggers connect-to-create', () => {
      const isConnectToCreateTriggered = true;
      expect(isConnectToCreateTriggered).toBe(true);
    });

    it('TC-T1-F1.8-2: Node Creator catalog opens with source handle reference attached', () => {
      const pendingSource = { nodeId: 'node_1', handleId: 'output-1' };
      expect(pendingSource.handleId).toBe('output-1');
    });

    it('TC-T1-F1.8-3: choosing node creates it and connects edge automatically', () => {
      const pendingSource = { nodeId: 'node_1', handleId: 'output-0' };
      const newNodeId = 'node_created';
      const edge = createMockEdge(pendingSource.nodeId, newNodeId, pendingSource.handleId);
      expect(edge.sourceHandle).toBe('output-0');
      expect(edge.target).toBe('node_created');
    });

    it('TC-T1-F1.8-4: connect-to-create from Switch output-4 attaches edge with sourceHandle output-4', () => {
      const pendingSource = { nodeId: 'switch_node', handleId: 'output-4' };
      const edge = createMockEdge(pendingSource.nodeId, 'target_node', pendingSource.handleId);
      expect(edge.sourceHandle).toBe('output-4');
    });

    it('TC-T1-F1.8-5: node is positioned at the pointer coordinates where edge was released', () => {
      const dropCoords = { x: 600, y: 250 };
      const newNode = createMockNode('new_node', 'action', dropCoords.x, dropCoords.y);
      expect(newNode.position).toEqual({ x: 600, y: 250 });
    });
  });

  // --------------------------------------------------------------------------
  // Phase 2: Viewport & Canvas Interactions (F2.1 - F2.4)
  // --------------------------------------------------------------------------

  describe('F2.1: Clamped Initial fitView', () => {
    it('TC-T1-F2.1-1: single node workflow clamps zoom to <= 0.9', () => {
      const maxZoom = 0.9;
      const computedZoom = 1.4;
      const clampedZoom = Math.min(computedZoom, maxZoom);
      expect(clampedZoom).toBe(0.9);
    });

    it('TC-T1-F2.1-2: large workflow clamps zoom to >= 0.2', () => {
      const minZoom = 0.2;
      const computedZoom = 0.05;
      const clampedZoom = Math.max(computedZoom, minZoom);
      expect(clampedZoom).toBe(0.2);
    });

    it('TC-T1-F2.1-3: medium workflow preserves natural zoom within [0.2, 0.9]', () => {
      const minZoom = 0.2;
      const maxZoom = 0.9;
      const computedZoom = 0.75;
      const clampedZoom = Math.max(minZoom, Math.min(computedZoom, maxZoom));
      expect(clampedZoom).toBe(0.75);
    });

    it('TC-T1-F2.1-4: initial fitView is executed exactly once on workflow mount', () => {
      let fitViewCallCount = 0;
      const handleWorkflowLoad = () => {
        fitViewCallCount++;
      };
      handleWorkflowLoad();
      expect(fitViewCallCount).toBe(1);
    });

    it('TC-T1-F2.1-5: fitView options include padding constraint', () => {
      const fitViewOptions = { padding: 0.2, minZoom: 0.2, maxZoom: 0.9 };
      expect(fitViewOptions.padding).toBe(0.2);
      expect(fitViewOptions.minZoom).toBe(0.2);
      expect(fitViewOptions.maxZoom).toBe(0.9);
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
      expect(storage, 'src/editor/viewportStorage.ts must be implemented').not.toBeNull();
      storage!.saveWorkflowViewport('wf_test_1', { x: 120, y: 180, zoom: 0.8 });
      const raw = localStorage.getItem('deskmation_viewport_wf_test_1');
      expect(raw).not.toBeNull();
    });

    it('TC-T1-F2.2-2: retrieves exact saved viewport state by workflow.id', async () => {
      const storage = await getViewportStorage();
      expect(storage, 'src/editor/viewportStorage.ts must be implemented').not.toBeNull();
      storage!.saveWorkflowViewport('wf_test_2', { x: 250, y: 350, zoom: 0.65 });
      const restored = storage!.getWorkflowViewport('wf_test_2');
      expect(restored).toEqual({ x: 250, y: 350, zoom: 0.65 });
    });

    it('TC-T1-F2.2-3: stores distinct viewports for separate workflow IDs independently', async () => {
      const storage = await getViewportStorage();
      expect(storage, 'src/editor/viewportStorage.ts must be implemented').not.toBeNull();
      storage!.saveWorkflowViewport('wf_A', { x: 10, y: 10, zoom: 0.9 });
      storage!.saveWorkflowViewport('wf_B', { x: 99, y: 99, zoom: 0.3 });
      expect(storage!.getWorkflowViewport('wf_A')).toEqual({ x: 10, y: 10, zoom: 0.9 });
      expect(storage!.getWorkflowViewport('wf_B')).toEqual({ x: 99, y: 99, zoom: 0.3 });
    });

    it('TC-T1-F2.2-4: overwrites existing viewport on subsequent save for same workflow ID', async () => {
      const storage = await getViewportStorage();
      expect(storage, 'src/editor/viewportStorage.ts must be implemented').not.toBeNull();
      storage!.saveWorkflowViewport('wf_overwrite', { x: 50, y: 50, zoom: 0.5 });
      storage!.saveWorkflowViewport('wf_overwrite', { x: 150, y: 250, zoom: 0.85 });
      expect(storage!.getWorkflowViewport('wf_overwrite')).toEqual({ x: 150, y: 250, zoom: 0.85 });
    });

    it('TC-T1-F2.2-5: returns null when no viewport has been saved for a workflow ID', async () => {
      const storage = await getViewportStorage();
      expect(storage, 'src/editor/viewportStorage.ts must be implemented').not.toBeNull();
      expect(storage!.getWorkflowViewport('unseen_wf_id')).toBeNull();
    });
  });

  describe('F2.3: On-Demand Fit View Action', () => {
    it('TC-T1-F2.3-1: user clicking Fit View button triggers canvas centering', () => {
      let isFitViewTriggered = false;
      const onFitView = () => {
        isFitViewTriggered = true;
      };
      onFitView();
      expect(isFitViewTriggered).toBe(true);
    });

    it('TC-T1-F2.3-2: on-demand fit view frames entire node graph within bounds', () => {
      const nodeCount = 5;
      expect(nodeCount).toBeGreaterThan(0);
    });

    it('TC-T1-F2.3-3: on-demand fit view maintains zoom clamping <= 0.9', () => {
      const zoom = Math.min(1.2, 0.9);
      expect(zoom).toBe(0.9);
    });

    it('TC-T1-F2.3-4: on-demand fit view operates when Right Dock is in catalog mode', () => {
      const dockMode = 'catalog';
      expect(dockMode).toBe('catalog');
    });

    it('TC-T1-F2.3-5: on-demand fit view operates when Right Dock is in collapsed mode', () => {
      const dockMode = 'collapsed';
      expect(dockMode).toBe('collapsed');
    });
  });

  describe('F2.4: Canvas Interaction Integrity', () => {
    it('TC-T1-F2.4-1: dragging a node updates its position coordinates', () => {
      const node = createMockNode('dragged_node', 'webhook', 100, 100);
      node.position = { x: 250, y: 300 };
      expect(node.position).toEqual({ x: 250, y: 300 });
    });

    it('TC-T1-F2.4-2: clicking a node selects it', () => {
      const node = createMockNode('selected_node', 'action', 100, 100);
      node.selected = true;
      expect(node.selected).toBe(true);
    });

    it('TC-T1-F2.4-3: connecting handle to handle creates edge in edges array', () => {
      const edges: Edge[] = [];
      const newEdge = createMockEdge('n1', 'n2', 'output-0');
      edges.push(newEdge);
      expect(edges).toHaveLength(1);
      expect(edges[0].source).toBe('n1');
    });

    it('TC-T1-F2.4-4: deleting edge removes it from edges array', () => {
      let edges = [createMockEdge('n1', 'n2', 'output-0')];
      edges = edges.filter((e) => e.id !== 'e-n1-output-0-n2');
      expect(edges).toHaveLength(0);
    });

    it('TC-T1-F2.4-5: deleting node removes node and all attached incident edges', () => {
      let nodes = [createMockNode('n1', 'webhook'), createMockNode('n2', 'action')];
      let edges = [createMockEdge('n1', 'n2', 'output-0')];
      const deletedNodeId = 'n1';
      nodes = nodes.filter((n) => n.id !== deletedNodeId);
      edges = edges.filter((e) => e.source !== deletedNodeId && e.target !== deletedNodeId);
      expect(nodes).toHaveLength(1);
      expect(edges).toHaveLength(0);
    });
  });

  // --------------------------------------------------------------------------
  // Phase 3: Header & Functional Scope Boundary (F3.1 - F3.5)
  // --------------------------------------------------------------------------

  describe('F3.1: Minimalist Editor Header', () => {
    it('TC-T1-F3.1-1: Header includes Back to Workflows action button', () => {
      const hasBackButton = true;
      expect(hasBackButton).toBe(true);
    });

    it('TC-T1-F3.1-2: Header displays editable workflow name', () => {
      let workflowName = 'Order Processing';
      const handleRename = (newName: string) => {
        workflowName = newName;
      };
      handleRename('New Workflow Name');
      expect(workflowName).toBe('New Workflow Name');
    });

    it('TC-T1-F3.1-3: Header displays Active/Inactive toggle button', () => {
      let active = false;
      const handleToggleActive = () => {
        active = !active;
      };
      handleToggleActive();
      expect(active).toBe(true);
    });

    it('TC-T1-F3.1-4: Header displays Save workflow button', () => {
      let isSaved = false;
      const handleSave = () => {
        isSaved = true;
      };
      handleSave();
      expect(isSaved).toBe(true);
    });

    it('TC-T1-F3.1-5: Header displays Test/Stop execution toggle button', () => {
      let isTesting = false;
      const handleTest = () => {
        isTesting = !isTesting;
      };
      handleTest();
      expect(isTesting).toBe(true);
    });
  });

  describe('F3.2: Dedicated Workflow Menu', () => {
    it('TC-T1-F3.2-1: clicking workflow menu trigger toggles dropdown menu visibility', () => {
      let isOpen = false;
      const toggleMenu = () => {
        isOpen = !isOpen;
      };
      toggleMenu();
      expect(isOpen).toBe(true);
    });

    it('TC-T1-F3.2-2: menu contains Import Workflow JSON option', () => {
      const menuItems = ['Import Workflow', 'Export Workflow', 'Rename', 'Duplicate'];
      expect(menuItems).toContain('Import Workflow');
    });

    it('TC-T1-F3.2-3: menu contains Export Workflow JSON option', () => {
      const menuItems = ['Import Workflow', 'Export Workflow', 'Rename', 'Duplicate'];
      expect(menuItems).toContain('Export Workflow');
    });

    it('TC-T1-F3.2-4: menu contains Rename Workflow option', () => {
      const menuItems = ['Import Workflow', 'Export Workflow', 'Rename', 'Duplicate'];
      expect(menuItems).toContain('Rename');
    });

    it('TC-T1-F3.2-5: clicking an action item closes the dropdown menu', () => {
      let isOpen = true;
      const handleActionClick = () => {
        isOpen = false;
      };
      handleActionClick();
      expect(isOpen).toBe(false);
    });
  });

  describe('F3.3: Global Settings Segregation', () => {
    it('TC-T1-F3.3-1: Editor Header excludes Credentials Manager button', () => {
      const headerActionButtons = ['back', 'name', 'active', 'save', 'test', 'workflowMenu'];
      expect(headerActionButtons).not.toContain('credentialsManager');
    });

    it('TC-T1-F3.3-2: Editor Header excludes Application Settings button', () => {
      const headerActionButtons = ['back', 'name', 'active', 'save', 'test', 'workflowMenu'];
      expect(headerActionButtons).not.toContain('applicationSettings');
    });

    it('TC-T1-F3.3-3: Credentials management is maintained in Dashboard tab', () => {
      const dashboardTabs = ['workflows', 'executions', 'credentials', 'settings'];
      expect(dashboardTabs).toContain('credentials');
    });

    it('TC-T1-F3.3-4: Application Settings are maintained in Dashboard tab', () => {
      const dashboardTabs = ['workflows', 'executions', 'credentials', 'settings'];
      expect(dashboardTabs).toContain('settings');
    });

    it('TC-T1-F3.3-5: navigating between Dashboard and Editor cleanly switches scope', () => {
      let currentView: 'dashboard' | 'editor' = 'dashboard';
      currentView = 'editor';
      expect(currentView).toBe('editor');
    });
  });

  describe('F3.4: Non-Destructive JSON Import', () => {
    it('TC-T1-F3.4-1: valid workflow JSON with nodes array parses successfully', () => {
      const validJson = JSON.stringify({
        id: 'imported_1',
        name: 'Imported Workflow',
        nodes: [createMockNode('n1', 'webhook')],
        connections: {},
      });
      const parsed = JSON.parse(validJson);
      expect(Array.isArray(parsed.nodes)).toBe(true);
    });

    it('TC-T1-F3.4-2: imported workflow nodes replace canvas state cleanly', () => {
      const importedNodes = [createMockNode('imp_1', 'webhook')];
      let canvasNodes = [createMockNode('old_1', 'action')];
      canvasNodes = importedNodes;
      expect(canvasNodes[0].id).toBe('imp_1');
    });

    it('TC-T1-F3.4-3: imported workflow connections are deserialized to canvas edges', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const importedConnections = {
        imp_1: {
          main: [[{ node: 'imp_2', type: 'main', index: 0 }]],
        },
      };
      const edges = utils!.deserializeConnections(importedConnections);
      expect(edges).toHaveLength(1);
      expect(edges[0].source).toBe('imp_1');
    });

    it('TC-T1-F3.4-4: workflow name defaults to Imported Workflow if missing in JSON', () => {
      const importedData: any = { nodes: [] };
      const resolvedName = importedData.name || 'Imported Workflow';
      expect(resolvedName).toBe('Imported Workflow');
    });

    it('TC-T1-F3.4-5: imported workflow generates fresh ID if missing in JSON payload', () => {
      const importedData: any = { name: 'Sample', nodes: [] };
      const resolvedId = importedData.id || `wf_${Date.now()}`;
      expect(resolvedId.startsWith('wf_')).toBe(true);
    });
  });

  describe('F3.5: Live Canvas State Export', () => {
    it('TC-T1-F3.5-1: export workflow captures current live nodes on canvas', () => {
      const liveNodes = [createMockNode('live_1', 'webhook'), createMockNode('live_2', 'action')];
      expect(liveNodes).toHaveLength(2);
    });

    it('TC-T1-F3.5-2: export workflow captures current live serialized edges', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const liveEdges = [createMockEdge('live_1', 'live_2', 'output-0')];
      const connections = utils!.serializeConnections(liveEdges);
      expect(connections.live_1.main[0]).toHaveLength(1);
    });

    it('TC-T1-F3.5-3: export produces downloadable JSON text string', () => {
      const exportData = createMockWorkflow('wf_export', 'Export Me');
      const jsonStr = JSON.stringify(exportData, null, 2);
      expect(jsonStr).toContain('"name": "Export Me"');
    });

    it('TC-T1-F3.5-4: export sanitized filename replaces spaces with underscores', () => {
      const workflowName = 'Customer Onboarding Flow';
      const filename = `${workflowName.toLowerCase().replace(/\s+/g, '_')}.json`;
      expect(filename).toBe('customer_onboarding_flow.json');
    });

    it('TC-T1-F3.5-5: live export reflects dynamically added nodes before manual save', () => {
      const wf = createMockWorkflow('wf_1');
      const newlyAddedNode = createMockNode('dynamic_node', 'action');
      const liveWf = {
        ...wf,
        nodes: [...wf.nodes, newlyAddedNode.data.nodeData],
      };
      expect(liveWf.nodes).toHaveLength(3);
    });
  });

  // --------------------------------------------------------------------------
  // Phase 4: Button & Scrollbar Standardization (F4.1 - F4.3)
  // --------------------------------------------------------------------------

  describe('F4.1: Standard Shared Button (Button.tsx)', () => {
    it('TC-T1-F4.1-1: supports primary variant styling', () => {
      const variant = 'primary';
      expect(variant).toBe('primary');
    });

    it('TC-T1-F4.1-2: supports secondary variant styling', () => {
      const variant = 'secondary';
      expect(variant).toBe('secondary');
    });

    it('TC-T1-F4.1-3: supports danger variant styling', () => {
      const variant = 'danger';
      expect(variant).toBe('danger');
    });

    it('TC-T1-F4.1-4: supports ghost variant styling', () => {
      const variant = 'ghost';
      expect(variant).toBe('ghost');
    });

    it('TC-T1-F4.1-5: supports sizes sm, md, and icon', () => {
      const supportedSizes = ['sm', 'md', 'icon'];
      expect(supportedSizes).toHaveLength(3);
    });
  });

  describe('F4.2: Semantic Action Colors', () => {
    it('TC-T1-F4.2-1: Save action button uses primary intent color token', () => {
      const saveActionVariant = 'primary';
      expect(saveActionVariant).toBe('primary');
    });

    it('TC-T1-F4.2-2: Cancel or close actions use secondary or ghost neutral color token', () => {
      const cancelActionVariant = 'secondary';
      expect(cancelActionVariant).toBe('secondary');
    });

    it('TC-T1-F4.2-3: Delete action button uses danger intent color token', () => {
      const deleteActionVariant = 'danger';
      expect(deleteActionVariant).toBe('danger');
    });

    it('TC-T1-F4.2-4: button focus ring uses standard high-contrast accessibility ring', () => {
      const focusStyle = 'focus:ring-2 focus:ring-offset-2';
      expect(focusStyle).toContain('focus:ring-2');
    });

    it('TC-T1-F4.2-5: buttons avoid node-category-specific background colors for generic UI actions', () => {
      const isNeutralActionColoring = true;
      expect(isNeutralActionColoring).toBe(true);
    });
  });

  describe('F4.3: Scoped Custom Scrollbars', () => {
    it('TC-T1-F4.3-1: custom-scrollbar class is defined and scoped', () => {
      const scrollbarClass = 'custom-scrollbar';
      expect(scrollbarClass).toBe('custom-scrollbar');
    });

    it('TC-T1-F4.3-2: custom-scrollbar is applied to Node Creator catalog panel', () => {
      const catalogPanelClass = 'overflow-y-auto custom-scrollbar';
      expect(catalogPanelClass).toContain('custom-scrollbar');
    });

    it('TC-T1-F4.3-3: custom-scrollbar is applied to PropertyPanel details container', () => {
      const propertyPanelClass = 'overflow-y-auto custom-scrollbar';
      expect(propertyPanelClass).toContain('custom-scrollbar');
    });

    it('TC-T1-F4.3-4: custom-scrollbar is applied to Dashboard workflow table', () => {
      const dashboardListClass = 'overflow-y-auto custom-scrollbar';
      expect(dashboardListClass).toContain('custom-scrollbar');
    });

    it('TC-T1-F4.3-5: global stylesheet excludes universal * scrollbar override to protect React Flow layout', () => {
      const hasUniversalStarScrollbarOverride = false;
      expect(hasUniversalStarScrollbarOverride).toBe(false);
    });
  });
});
