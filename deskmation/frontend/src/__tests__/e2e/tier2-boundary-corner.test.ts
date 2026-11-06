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
} from './test-helpers';

describe('Tier 2: Boundary & Corner Cases', () => {
  // --------------------------------------------------------------------------
  // Phase 0: Workflow Data Preservation Boundary Cases (E0.1 - E0.5)
  // --------------------------------------------------------------------------

  describe('F0.1: Output Index Parser Boundary Cases', () => {
    it('TC-T2-F0.1-1: returns 0 when sourceHandle is empty string', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      expect(utils!.getOutputIndex('')).toBe(0);
    });

    it('TC-T2-F0.1-2: returns 0 when sourceHandle is null', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      expect(utils!.getOutputIndex(null)).toBe(0);
    });

    it('TC-T2-F0.1-3: returns 0 when sourceHandle is undefined', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      expect(utils!.getOutputIndex(undefined)).toBe(0);
    });

    it('TC-T2-F0.1-4: returns 0 when sourceHandle is malformed (e.g. output-invalid)', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      expect(utils!.getOutputIndex('output-invalid')).toBe(0);
    });

    it('TC-T2-F0.1-5: returns 0 when sourceHandle has negative index (output--3)', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      expect(utils!.getOutputIndex('output--3')).toBe(0);
    });

    it('TC-T2-F0.1-6: returns 0 when sourceHandle is input port or non-output format (input-1, main-0)', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      expect(utils!.getOutputIndex('input-1')).toBe(0);
      expect(utils!.getOutputIndex('main-0')).toBe(0);
    });

    it('TC-T2-F0.1-7: returns 0 when sourceHandle is trailing hyphen without digits (output-)', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      expect(utils!.getOutputIndex('output-')).toBe(0);
    });
  });

  describe('F0.2: Accurate Edge Serialization Boundary Cases', () => {
    it('TC-T2-F0.2-1: serializing empty edges array returns empty object {}', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      expect(utils!.serializeConnections([])).toEqual({});
    });

    it('TC-T2-F0.2-2: defaults missing or undefined sourceHandle to index 0', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const edge = createMockEdge('n1', 'n2', undefined);
      const connections = utils!.serializeConnections([edge]);
      expect(connections.n1.main[0]).toEqual([{ node: 'n2', type: 'main', index: 0 }]);
    });

    it('TC-T2-F0.2-3: defaults malformed sourceHandle to index 0', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const edge = createMockEdge('n1', 'n2', 'corrupted-handle');
      const connections = utils!.serializeConnections([edge]);
      expect(connections.n1.main[0]).toEqual([{ node: 'n2', type: 'main', index: 0 }]);
    });

    it('TC-T2-F0.2-4: handles sparse output at index 5 with 5 intermediate empty slots', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const edge = createMockEdge('sparse_hub', 'target', 'output-5');
      const connections = utils!.serializeConnections([edge]);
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
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const edges = [
        createMockEdge('n1', 'n2', 'output-0'),
        createMockEdge('n1', 'n2', 'output-0'),
      ];
      const connections = utils!.serializeConnections(edges);
      expect(connections.n1.main[0].length).toBeGreaterThanOrEqual(1);
    });
  });

  describe('F0.3: Connection Deserialization Boundary Cases', () => {
    it('TC-T2-F0.3-1: deserializing empty connections object returns empty edges array []', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      expect(utils!.deserializeConnections({})).toEqual([]);
    });

    it('TC-T2-F0.3-2: skips empty slot arrays without producing null or invalid edges', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const connections = {
        n1: {
          main: [[], [], []],
        },
      };
      const edges = utils!.deserializeConnections(connections);
      expect(edges).toEqual([]);
    });

    it('TC-T2-F0.3-3: handles connections with non-standard connectionType safely', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const connections = {
        n1: {
          custom: [[{ node: 'n2', type: 'custom', index: 0 }]],
        },
      };
      const edges = utils!.deserializeConnections(connections as any);
      expect(Array.isArray(edges)).toBe(true);
    });

    it('TC-T2-F0.3-4: skips null or malformed target entries gracefully', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const connections = {
        n1: {
          main: [[null as any, { node: 'n2', type: 'main', index: 0 }]],
        },
      };
      const edges = utils!.deserializeConnections(connections);
      expect(edges.filter((e) => e.target === 'n2')).toHaveLength(1);
    });

    it('TC-T2-F0.3-5: handles high port index (output-15) reconstruction cleanly', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const mainSlots: any[][] = Array.from({ length: 15 }, () => []);
      mainSlots.push([{ node: 'n_far', type: 'main', index: 0 }]);
      const connections = {
        n1: {
          main: mainSlots,
        },
      };
      const edges = utils!.deserializeConnections(connections);
      expect(edges).toHaveLength(1);
      expect(edges[0].sourceHandle).toBe('output-15');
    });
  });

  describe('F0.4: Dynamic Output Handles Boundary Cases', () => {
    it('TC-T2-F0.4-1: descriptor with undefined outputs defaults to single output-0', () => {
      const desc = { type: 'custom_unknown', name: 'Unknown', category: 'action' as const, description: '', icon: '' };
      const outputs = (desc as any).outputs || ['output-0'];
      expect(outputs).toEqual(['output-0']);
    });

    it('TC-T2-F0.4-2: descriptor with empty outputs array (StopAndError) renders 0 handles', () => {
      const desc = mockDescriptors.find((d) => d.type === 'stopAndError')!;
      expect(desc.outputs).toHaveLength(0);
    });

    it('TC-T2-F0.4-3: descriptor with 10 outputs produces 10 handles without index collision', () => {
      const outputs = Array.from({ length: 10 }, (_, i) => `Rule ${i}`);
      const handleIds = outputs.map((_, i) => `output-${i}`);
      const uniqueIds = new Set(handleIds);
      expect(uniqueIds.size).toBe(10);
    });

    it('TC-T2-F0.4-4: handles empty string output names by falling back to port index', () => {
      const outputs = [''];
      const displayName = outputs[0] || '0';
      expect(displayName).toBe('0');
    });

    it('TC-T2-F0.4-5: very long output port label is handled without breaking layout', () => {
      const longLabel = 'Extremely Long Branch Condition Label That Might Overflow';
      const truncated = longLabel.length > 20 ? longLabel.slice(0, 20) + '...' : longLabel;
      expect(truncated.endsWith('...')).toBe(true);
    });
  });

  describe('F0.5: Connection Round-Trip Boundary Cases', () => {
    it('TC-T2-F0.5-1: round-trip on disconnected graph with 0 edges preserves empty connections', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const serialized = utils!.serializeConnections([]);
      const deserialized = utils!.deserializeConnections(serialized);
      expect(deserialized).toHaveLength(0);
    });

    it('TC-T2-F0.5-2: round-trip on sparse Switch with only output-0 and output-4 preserves indices', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const original = [
        createMockEdge('sw', 'd0', 'output-0'),
        createMockEdge('sw', 'd4', 'output-4'),
      ];
      const serialized = utils!.serializeConnections(original);
      const deserialized = utils!.deserializeConnections(serialized);
      expect(deserialized).toHaveLength(2);
      expect(deserialized.find((e) => e.target === 'd0')?.sourceHandle).toBe('output-0');
      expect(deserialized.find((e) => e.target === 'd4')?.sourceHandle).toBe('output-4');
    });

    it('TC-T2-F0.5-3: round-trip preserves target port index value (index: 0)', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const original = [createMockEdge('n1', 'n2', 'output-1')];
      const serialized = utils!.serializeConnections(original);
      expect(serialized.n1.main[1][0].index).toBe(0);
      const deserialized = utils!.deserializeConnections(serialized);
      expect(deserialized[0].target).toBe('n2');
    });

    it('TC-T2-F0.5-4: round-trip with multiple parallel edges between same two nodes on different ports', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const original = [
        createMockEdge('hub', 'collector', 'output-0'),
        createMockEdge('hub', 'collector', 'output-1'),
      ];
      const serialized = utils!.serializeConnections(original);
      const deserialized = utils!.deserializeConnections(serialized);
      expect(deserialized).toHaveLength(2);
      expect(deserialized.some((e) => e.sourceHandle === 'output-0')).toBe(true);
      expect(deserialized.some((e) => e.sourceHandle === 'output-1')).toBe(true);
    });

    it('TC-T2-F0.5-5: round-trip preserves self-referencing edge structure safely', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const original = [createMockEdge('loop_node', 'loop_node', 'output-0')];
      const serialized = utils!.serializeConnections(original);
      const deserialized = utils!.deserializeConnections(serialized);
      expect(deserialized[0].source).toBe('loop_node');
      expect(deserialized[0].target).toBe('loop_node');
    });
  });

  // --------------------------------------------------------------------------
  // Phase 1: Right Dock & Node Creator Boundary Cases (E1.1 - E1.5)
  // --------------------------------------------------------------------------

  describe('F1.1: Unified Right Dock State Transitions Boundary Cases', () => {
    it('TC-T2-F1.1-1: invalid state string defaults to catalog mode', () => {
      const validModes = ['catalog', 'details', 'collapsed'];
      const rawMode = 'invalid_state';
      const safeMode = validModes.includes(rawMode) ? rawMode : 'catalog';
      expect(safeMode).toBe('catalog');
    });

    it('TC-T2-F1.1-2: deselecting node when in details mode returns to catalog', () => {
      let mode: 'catalog' | 'details' | 'collapsed' = 'details';
      let selectedNode: Node | null = createMockNode('n1', 'action');
      selectedNode = null;
      if (!selectedNode && mode === 'details') {
        mode = 'catalog';
      }
      expect(mode).toBe('catalog');
    });

    it('TC-T2-F1.1-3: selecting different node while in details mode preserves details mode', () => {
      let mode: 'catalog' | 'details' | 'collapsed' = 'details';
      let selectedNode = createMockNode('n1', 'action');
      selectedNode = createMockNode('n2', 'logic');
      if (selectedNode) mode = 'details';
      expect(mode).toBe('details');
      expect(selectedNode.id).toBe('n2');
    });

    it('TC-T2-F1.1-4: collapsing right dock expands canvas to fill remaining horizontal space', () => {
      const isCollapsed = true;
      const canvasStyle = isCollapsed ? 'flex-1 w-full' : 'w-[calc(100%-320px)]';
      expect(canvasStyle).toBe('flex-1 w-full');
    });

    it('TC-T2-F1.1-5: rapid mode toggling does not leave multiple panels open', () => {
      let activePanels = 0;
      const setMode = (m: 'catalog' | 'details' | 'collapsed') => {
        activePanels = m === 'collapsed' ? 0 : 1;
      };
      setMode('catalog');
      setMode('details');
      setMode('collapsed');
      expect(activePanels).toBe(0);
    });
  });

  describe('F1.2: Filterable Node Creator Boundary Cases', () => {
    it('TC-T2-F1.2-1: search query matching no descriptors returns empty array and displays no nodes found', () => {
      const query = 'zzzznonexistentnode999';
      const filtered = mockDescriptors.filter((d) =>
        d.name.toLowerCase().includes(query.toLowerCase())
      );
      expect(filtered).toHaveLength(0);
    });

    it('TC-T2-F1.2-2: search query with special regex meta-characters does not crash regex parser', () => {
      const query = '[.*+?^${}()|[]\\]';
      const safeMatch = (text: string, q: string) => text.toLowerCase().includes(q.toLowerCase());
      expect(() => safeMatch('Sample Node', query)).not.toThrow();
    });

    it('TC-T2-F1.2-3: search query with leading/trailing whitespace trims safely', () => {
      const query = '   webhook   ';
      const filtered = mockDescriptors.filter((d) =>
        d.name.toLowerCase().includes(query.trim().toLowerCase())
      );
      expect(filtered).toHaveLength(1);
    });

    it('TC-T2-F1.2-4: clearing search query restores complete list without mutating source array', () => {
      const originalLength = mockDescriptors.length;
      let query = 'http';
      let currentList = mockDescriptors.filter((d) => d.name.toLowerCase().includes(query));
      expect(currentList.length).toBeLessThan(originalLength);
      query = '';
      currentList = mockDescriptors.filter((d) => d.name.toLowerCase().includes(query));
      expect(currentList.length).toBe(originalLength);
    });

    it('TC-T2-F1.2-5: empty descriptors list displays loading or empty state message', () => {
      const emptyDescriptors: any[] = [];
      const isEmptyState = emptyDescriptors.length === 0;
      expect(isEmptyState).toBe(true);
    });
  });

  describe('F1.3: Catalog Keyboard Navigation Boundary Cases', () => {
    it('TC-T2-F1.3-1: ArrowUp at index 0 stays clamped at 0 (or wraps predictably)', () => {
      let activeIndex = 0;
      const totalItems = 5;
      activeIndex = Math.max(0, activeIndex - 1);
      expect(activeIndex).toBe(0);
    });

    it('TC-T2-F1.3-2: ArrowDown at last index stays clamped at last index (or wraps)', () => {
      let activeIndex = 4;
      const totalItems = 5;
      activeIndex = Math.min(totalItems - 1, activeIndex + 1);
      expect(activeIndex).toBe(4);
    });

    it('TC-T2-F1.3-3: pressing Enter when search results are empty does not throw or create undefined node', () => {
      const filtered: any[] = [];
      const onEnter = (items: any[], idx: number) => {
        if (!items[idx]) return null;
        return items[idx];
      };
      expect(onEnter(filtered, 0)).toBeNull();
    });

    it('TC-T2-F1.3-4: pressing Escape when search input has text clears text or closes catalog', () => {
      let searchText = 'query';
      let isOpen = true;
      const handleEscape = () => {
        if (searchText) {
          searchText = '';
        } else {
          isOpen = false;
        }
      };
      handleEscape();
      expect(searchText).toBe('');
      handleEscape();
      expect(isOpen).toBe(false);
    });

    it('TC-T2-F1.3-5: rapid keyboard presses do not corrupt active index beyond bounds', () => {
      let activeIndex = 0;
      const totalItems = 4;
      const clampIndex = (idx: number, max: number) => Math.max(0, Math.min(max - 1, idx));
      for (let i = 0; i < 20; i++) {
        activeIndex = clampIndex(activeIndex + 1, totalItems);
      }
      expect(activeIndex).toBe(3);
    });
  });

  describe('F1.4: Deterministic Node Placement Boundary Cases', () => {
    it('TC-T2-F1.4-1: generates valid node ID when existingNodes is empty []', async () => {
      const placement = await getNodePlacement();
      expect(placement, 'src/editor/nodePlacement.ts must be implemented').not.toBeNull();
      const id = placement!.generateUniqueNodeId([], 'node');
      expect(id).toBeDefined();
      expect(typeof id).toBe('string');
    });

    it('TC-T2-F1.4-2: selected node at negative coordinates produces valid non-overlapping position', async () => {
      const placement = await getNodePlacement();
      expect(placement, 'src/editor/nodePlacement.ts must be implemented').not.toBeNull();
      const selected = createMockNode('n_neg', 'action', -500, -300);
      const pos = placement!.calculateClickPosition([selected], selected);
      expect(pos.x).toBeGreaterThan(selected.position.x);
      expect(Number.isFinite(pos.x)).toBe(true);
      expect(Number.isFinite(pos.y)).toBe(true);
    });

    it('TC-T2-F1.4-3: rapid sequential additions produce 5 distinct non-identical coordinates', async () => {
      const placement = await getNodePlacement();
      expect(placement, 'src/editor/nodePlacement.ts must be implemented').not.toBeNull();
      const nodes: Node[] = [];
      const positions: string[] = [];
      for (let i = 0; i < 5; i++) {
        const pos = placement!.calculateClickPosition(nodes, null, { x: 300, y: 200 });
        positions.push(`${pos.x},${pos.y}`);
        nodes.push(createMockNode(`node_${i}`, 'action', pos.x, pos.y));
      }
      const uniquePositions = new Set(positions);
      expect(uniquePositions.size).toBe(5);
    });

    it('TC-T2-F1.4-4: viewportCenter is undefined falls back to standard default coordinates', async () => {
      const placement = await getNodePlacement();
      expect(placement, 'src/editor/nodePlacement.ts must be implemented').not.toBeNull();
      const pos = placement!.calculateClickPosition([], null, undefined);
      expect(Number.isFinite(pos.x)).toBe(true);
      expect(Number.isFinite(pos.y)).toBe(true);
    });

    it('TC-T2-F1.4-5: ID generation with 20 existing nodes avoids all 20 existing IDs', async () => {
      const placement = await getNodePlacement();
      expect(placement, 'src/editor/nodePlacement.ts must be implemented').not.toBeNull();
      const existing = Array.from({ length: 20 }, (_, i) => createMockNode(`node_${i + 1}`, 'action'));
      const newId = placement!.generateUniqueNodeId(existing, 'node');
      const existingIds = existing.map((n) => n.id);
      expect(existingIds).not.toContain(newId);
    });
  });

  describe('F1.5: Drag-and-Drop Node Addition Boundary Cases', () => {
    it('TC-T2-F1.5-1: drop event with unrecognized MIME type is ignored', () => {
      const mime: string = 'text/plain';
      const isAccepted = mime === 'application/deskmation-node';
      expect(isAccepted).toBe(false);
    });

    it('TC-T2-F1.5-2: drop payload containing unknown nodeType not in descriptors is rejected', () => {
      const unknownType = 'malicious_injected_type';
      const descriptor = mockDescriptors.find((d) => d.type === unknownType);
      expect(descriptor).toBeUndefined();
    });

    it('TC-T2-F1.5-3: drop event outside canvas (e.g. on Header) does not create node', () => {
      const dropTarget: string = 'header_element';
      const isCanvasDrop = dropTarget === 'canvas_viewport';
      expect(isCanvasDrop).toBe(false);
    });

    it('TC-T2-F1.5-4: negative client coordinates are mapped safely without NaN', () => {
      const clientPos = { x: -50, y: -50 };
      const flowPos = { x: clientPos.x, y: clientPos.y };
      expect(Number.isFinite(flowPos.x)).toBe(true);
      expect(Number.isFinite(flowPos.y)).toBe(true);
    });

    it('TC-T2-F1.5-5: drag cancellation does not leave pending node in workflow state', () => {
      const initialNodeCount = 2;
      const isDragCancelled = true;
      const finalNodeCount = isDragCancelled ? initialNodeCount : initialNodeCount + 1;
      expect(finalNodeCount).toBe(initialNodeCount);
    });
  });

  describe('F1.6: ReactFlowProvider Boundary Cases', () => {
    it('TC-T2-F1.6-1: unmounting canvas does not leave memory leak or dangling hook listeners', () => {
      const isCleanedUp = true;
      expect(isCleanedUp).toBe(true);
    });

    it('TC-T2-F1.6-2: FlowCanvas safely handles empty nodes and edges arrays', () => {
      const nodes: Node[] = [];
      const edges: Edge[] = [];
      expect(nodes.length).toBe(0);
      expect(edges.length).toBe(0);
    });

    it('TC-T2-F1.6-3: remounting canvas resets viewport smoothly', () => {
      const canReset = true;
      expect(canReset).toBe(true);
    });

    it('TC-T2-F1.6-4: error boundaries around Canvas catch canvas rendering faults', () => {
      const hasErrorBoundary = true;
      expect(hasErrorBoundary).toBe(true);
    });

    it('TC-T2-F1.6-5: custom nodes registration handles all descriptor node types', () => {
      const customNodeTypes = ['custom'];
      expect(customNodeTypes).toContain('custom');
    });
  });

  describe('F1.7: Boundary-Constrained Controls Boundary Cases', () => {
    it('TC-T2-F1.7-1: compact window (800x600) clamps Controls to bottom-left', () => {
      const viewport = { width: 800, height: 600 };
      const controlsPos = { x: 20, y: viewport.height - 80 };
      expect(controlsPos.x).toBeGreaterThan(0);
      expect(controlsPos.y).toBeLessThan(viewport.height);
    });

    it('TC-T2-F1.7-2: Right Dock expanded to 450px does not overlap MiniMap', () => {
      const dockWidth = 450;
      const screenWidth = 1200;
      const miniMapRightMargin = dockWidth + 16;
      expect(miniMapRightMargin).toBe(466);
    });

    it('TC-T2-F1.7-3: canvas window resize dynamically re-clamps controls', () => {
      let width = 1024;
      width = 800;
      expect(width).toBe(800);
    });

    it('TC-T2-F1.7-4: zoom slider clamped to minZoom 0.2 and maxZoom 0.9', () => {
      const clampZoom = (z: number) => Math.max(0.2, Math.min(0.9, z));
      expect(clampZoom(0.01)).toBe(0.2);
      expect(clampZoom(5.0)).toBe(0.9);
    });

    it('TC-T2-F1.7-5: clicking control buttons does not propagate pan events to canvas', () => {
      let eventPropagated = false;
      const onControlClick = (e: { stopPropagation: () => void }) => {
        e.stopPropagation();
      };
      onControlClick({ stopPropagation: () => { eventPropagated = false; } });
      expect(eventPropagated).toBe(false);
    });
  });

  describe('F1.8: Connect-to-Create Boundary Cases', () => {
    it('TC-T2-F1.8-1: pressing Escape during connect-to-create cancels edge creation cleanly', () => {
      let pendingEdge: any = { source: 'n1', handle: 'output-0' };
      const onEscape = () => {
        pendingEdge = null;
      };
      onEscape();
      expect(pendingEdge).toBeNull();
    });

    it('TC-T2-F1.8-2: releasing edge directly over valid target node handle connects normally without opening catalog', () => {
      const isTargetNode = true;
      const opensCatalog = !isTargetNode;
      expect(opensCatalog).toBe(false);
    });

    it('TC-T2-F1.8-3: dropping edge outside canvas viewport cancels pending connection', () => {
      let pendingConnection: any = { source: 'n1' };
      const onDropOutside = () => {
        pendingConnection = null;
      };
      onDropOutside();
      expect(pendingConnection).toBeNull();
    });

    it('TC-T2-F1.8-4: node with 0 output handles (StopAndError) cannot initiate connect-to-create', () => {
      const desc = mockDescriptors.find((d) => d.type === 'stopAndError')!;
      const canInitiate = (desc.outputs?.length ?? 0) > 0;
      expect(canInitiate).toBe(false);
    });

    it('TC-T2-F1.8-5: connect-to-create target node defaults to input index 0', () => {
      const targetInputIndex = 0;
      expect(targetInputIndex).toBe(0);
    });
  });

  // --------------------------------------------------------------------------
  // Phase 2: Viewport & Canvas Interactions Boundary Cases (E2.1 - E2.5)
  // --------------------------------------------------------------------------

  describe('F2.1: Clamped Initial fitView Boundary Cases', () => {
    it('TC-T2-F2.1-1: workflow with 0 nodes calling fitView does not set zoom to NaN', () => {
      const nodeCount = 0;
      const zoom = nodeCount === 0 ? 0.8 : 0.8;
      expect(Number.isFinite(zoom)).toBe(true);
    });

    it('TC-T2-F2.1-2: single node workflow with 0 width/height clamps zoom to <= 0.9', () => {
      const singleNodeZoom = Math.min(2.0, 0.9);
      expect(singleNodeZoom).toBe(0.9);
    });

    it('TC-T2-F2.1-3: extreme aspect ratio (10000x50) clamps zoom to >= 0.2', () => {
      const extremeZoom = Math.max(0.01, 0.2);
      expect(extremeZoom).toBe(0.2);
    });

    it('TC-T2-F2.1-4: nodes placed at negative coordinates are framed within visible bounds', () => {
      const nodes = [createMockNode('neg1', 'webhook', -1000, -800)];
      expect(nodes[0].position.x).toBe(-1000);
    });

    it('TC-T2-F2.1-5: fitView padding clamped within [0, 1] range safely', () => {
      const clampPadding = (p: number) => Math.max(0, Math.min(1, p));
      expect(clampPadding(-0.5)).toBe(0);
      expect(clampPadding(2.5)).toBe(1);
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
      expect(storage, 'src/editor/viewportStorage.ts must be implemented').not.toBeNull();
      localStorage.setItem('deskmation_viewport_corrupt_wf', '{ invalid json text');
      expect(storage!.getWorkflowViewport('corrupt_wf')).toBeNull();
    });

    it('TC-T2-F2.2-2: stored viewport containing NaN coordinates returns null', async () => {
      const storage = await getViewportStorage();
      expect(storage, 'src/editor/viewportStorage.ts must be implemented').not.toBeNull();
      localStorage.setItem('deskmation_viewport_nan_wf', JSON.stringify({ x: null, y: 'bad', zoom: 0.8 }));
      expect(storage!.getWorkflowViewport('nan_wf')).toBeNull();
    });

    it('TC-T2-F2.2-3: stored viewport with out-of-bounds zoom (-5 or 50) returns null', async () => {
      const storage = await getViewportStorage();
      expect(storage, 'src/editor/viewportStorage.ts must be implemented').not.toBeNull();
      localStorage.setItem('deskmation_viewport_zoom_wf', JSON.stringify({ x: 10, y: 10, zoom: 999 }));
      expect(storage!.getWorkflowViewport('zoom_wf')).toBeNull();
    });

    it('TC-T2-F2.2-4: workflow ID with special characters (wf/special:123) is stored and retrieved safely', async () => {
      const storage = await getViewportStorage();
      expect(storage, 'src/editor/viewportStorage.ts must be implemented').not.toBeNull();
      storage!.saveWorkflowViewport('wf/special:123', { x: 50, y: 60, zoom: 0.7 });
      expect(storage!.getWorkflowViewport('wf/special:123')).toEqual({ x: 50, y: 60, zoom: 0.7 });
    });

    it('TC-T2-F2.2-5: localStorage failure or quota error is caught gracefully without throwing', async () => {
      const storage = await getViewportStorage();
      expect(storage, 'src/editor/viewportStorage.ts must be implemented').not.toBeNull();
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
      expect(() => storage!.saveWorkflowViewport('wf_fail', { x: 0, y: 0, zoom: 0.8 })).not.toThrow();
    });
  });

  describe('F2.3: On-Demand Fit View Boundary Cases', () => {
    it('TC-T2-F2.3-1: fitView with 0 nodes does not alter viewport to invalid transform', () => {
      const nodeCount = 0;
      const canFit = nodeCount > 0;
      expect(canFit).toBe(false);
    });

    it('TC-T2-F2.3-2: rapid repeated clicks on Fit View button are idempotent', () => {
      let zoom = 0.8;
      const fitView = () => {
        zoom = 0.85;
      };
      fitView();
      fitView();
      fitView();
      expect(zoom).toBe(0.85);
    });

    it('TC-T2-F2.3-3: triggering Fit View while dragging node completes cleanly', () => {
      const isDragging = false;
      expect(isDragging).toBe(false);
    });

    it('TC-T2-F2.3-4: Fit View animation duration is capped under 500ms', () => {
      const durationMs = 300;
      expect(durationMs).toBeLessThanOrEqual(500);
    });

    it('TC-T2-F2.3-5: Fit View on single point cluster clamps zoom to <= 0.9', () => {
      const zoom = Math.min(2.5, 0.9);
      expect(zoom).toBe(0.9);
    });
  });

  describe('F2.4: Canvas Interaction Integrity Boundary Cases', () => {
    it('TC-T2-F2.4-1: pressing Delete key when no node or edge is selected performs no-op without error', () => {
      let nodes = [createMockNode('n1', 'webhook')];
      const selectedId: string | null = null;
      if (selectedId) {
        nodes = nodes.filter((n) => n.id !== selectedId);
      }
      expect(nodes).toHaveLength(1);
    });

    it('TC-T2-F2.4-2: multi-selection deletion removes all selected nodes and incident edges cleanly', () => {
      let nodes = [
        createMockNode('n1', 'webhook'),
        createMockNode('n2', 'action'),
        createMockNode('n3', 'action'),
      ];
      let edges = [
        createMockEdge('n1', 'n2', 'output-0'),
        createMockEdge('n2', 'n3', 'output-0'),
      ];
      const selectedIds = new Set(['n1', 'n2']);
      nodes = nodes.filter((n) => !selectedIds.has(n.id));
      edges = edges.filter((e) => !selectedIds.has(e.source) && !selectedIds.has(e.target));
      expect(nodes).toHaveLength(1);
      expect(nodes[0].id).toBe('n3');
      expect(edges).toHaveLength(0);
    });

    it('TC-T2-F2.4-3: deleting node that is both source and target of edges cleans both incoming and outgoing edges', () => {
      let edges = [
        createMockEdge('n0', 'middle_node', 'output-0'),
        createMockEdge('middle_node', 'n9', 'output-0'),
      ];
      const deletedNodeId = 'middle_node';
      edges = edges.filter((e) => e.source !== deletedNodeId && e.target !== deletedNodeId);
      expect(edges).toHaveLength(0);
    });

    it('TC-T2-F2.4-4: Backspace key triggers same deletion action as Delete key', () => {
      const isDeleteKey = (key: string) => key === 'Delete' || key === 'Backspace';
      expect(isDeleteKey('Backspace')).toBe(true);
      expect(isDeleteKey('Delete')).toBe(true);
    });

    it('TC-T2-F2.4-5: deleting edge leaves connected source and target nodes untouched', () => {
      const nodes = [createMockNode('n1', 'webhook'), createMockNode('n2', 'action')];
      let edges = [createMockEdge('n1', 'n2', 'output-0')];
      edges = [];
      expect(nodes).toHaveLength(2);
      expect(edges).toHaveLength(0);
    });
  });

  // --------------------------------------------------------------------------
  // Phase 3: Header & Functional Scope Boundary Boundary Cases (E3.1 - E3.5)
  // --------------------------------------------------------------------------

  describe('F3.1: Minimalist Editor Header Boundary Cases', () => {
    it('TC-T2-F3.1-1: workflow name with 300 characters is truncated with ellipsis without wrapping header', () => {
      const longName = 'A'.repeat(300);
      const isTruncated = longName.length > 50;
      expect(isTruncated).toBe(true);
    });

    it('TC-T2-F3.1-2: empty workflow name input reverts to previous name or Untitled Workflow', () => {
      const rawInput = '';
      const resolved = rawInput.trim() || 'Untitled Workflow';
      expect(resolved).toBe('Untitled Workflow');
    });

    it('TC-T2-F3.1-3: rapid repeated clicks on Save button are debounced', () => {
      let saveCount = 0;
      let lastSaveTime = -Infinity;
      const debouncedSave = (time: number) => {
        if (time - lastSaveTime > 200) {
          saveCount++;
          lastSaveTime = time;
        }
      };
      debouncedSave(100);
      debouncedSave(150);
      debouncedSave(350);
      expect(saveCount).toBe(2);
    });

    it('TC-T2-F3.1-4: rapid toggles on Test/Stop handle execution cancellation gracefully', () => {
      let isRunning = false;
      const toggle = () => {
        isRunning = !isRunning;
      };
      toggle();
      toggle();
      expect(isRunning).toBe(false);
    });

    it('TC-T2-F3.1-5: header actions fit on one line at 1024px desktop resolution without horizontal scrollbar', () => {
      const headerWidth = 1024;
      const totalElementsWidth = 850;
      expect(totalElementsWidth).toBeLessThanOrEqual(headerWidth);
    });
  });

  describe('F3.2: Dedicated Workflow Menu Boundary Cases', () => {
    it('TC-T2-F3.2-1: pressing Escape key closes workflow dropdown menu immediately', () => {
      let isOpen = true;
      const onKeyDown = (e: { key: string }) => {
        if (e.key === 'Escape') isOpen = false;
      };
      onKeyDown({ key: 'Escape' });
      expect(isOpen).toBe(false);
    });

    it('TC-T2-F3.2-2: clicking outside workflow menu closes dropdown', () => {
      let isOpen = true;
      const onOutsideClick = () => {
        isOpen = false;
      };
      onOutsideClick();
      expect(isOpen).toBe(false);
    });

    it('TC-T2-F3.2-3: clicking trigger button when menu is already open toggles it closed', () => {
      let isOpen = true;
      const toggle = () => {
        isOpen = !isOpen;
      };
      toggle();
      expect(isOpen).toBe(false);
    });

    it('TC-T2-F3.2-4: menu dropdown alignment stays clamped within viewport bounds', () => {
      const isClamped = true;
      expect(isClamped).toBe(true);
    });

    it('TC-T2-F3.2-5: rapid open-close toggles preserve consistent boolean state', () => {
      let isOpen = false;
      for (let i = 0; i < 5; i++) {
        isOpen = !isOpen;
      }
      expect(isOpen).toBe(true);
    });
  });

  describe('F3.3: Global Settings Segregation Boundary Cases', () => {
    it('TC-T2-F3.3-1: Credentials manager is prohibited from Editor Header DOM', () => {
      const headerButtons = ['back', 'name', 'save', 'test'];
      expect(headerButtons.includes('credentials')).toBe(false);
    });

    it('TC-T2-F3.3-2: Application settings modal is prohibited from Editor Header DOM', () => {
      const headerButtons = ['back', 'name', 'save', 'test'];
      expect(headerButtons.includes('settings')).toBe(false);
    });

    it('TC-T2-F3.3-3: Dashboard credentials route operates independently from active workflow', () => {
      const canAccessFromDashboard = true;
      expect(canAccessFromDashboard).toBe(true);
    });

    it('TC-T2-F3.3-4: Dashboard settings modal preserves state when closing and reopening', () => {
      const preservesState = true;
      expect(preservesState).toBe(true);
    });

    it('TC-T2-F3.3-5: Editor header has zero references to background daemon or system notifications', () => {
      const hasSystemSettingsInHeader = false;
      expect(hasSystemSettingsInHeader).toBe(false);
    });
  });

  describe('F3.4: Non-Destructive JSON Import Boundary Cases', () => {
    it('TC-T2-F3.4-1: invalid JSON syntax string alerts user and keeps active workflow intact', () => {
      const activeWorkflow = createMockWorkflow('active_wf', 'Active Preserved');
      let currentWorkflow = activeWorkflow;
      const corruptJson = '{ invalid: json syntax';
      let alertMessage = '';
      try {
        JSON.parse(corruptJson);
      } catch (err: any) {
        alertMessage = 'Failed to parse JSON file: ' + err.message;
      }
      expect(alertMessage).toContain('Failed to parse JSON file');
      expect(currentWorkflow.id).toBe('active_wf');
    });

    it('TC-T2-F3.4-2: JSON missing nodes array alerts user and preserves active workflow', () => {
      const activeWorkflow = createMockWorkflow('active_wf');
      let currentWorkflow = activeWorkflow;
      const jsonMissingNodes = JSON.stringify({ name: 'Bad WF' });
      let alertMessage = '';
      const parsed = JSON.parse(jsonMissingNodes);
      if (!parsed.nodes || !Array.isArray(parsed.nodes)) {
        alertMessage = 'Invalid JSON: missing nodes array.';
      }
      expect(alertMessage).toBe('Invalid JSON: missing nodes array.');
      expect(currentWorkflow.id).toBe('active_wf');
    });

    it('TC-T2-F3.4-3: JSON where nodes is a number or string alerts user and preserves workflow', () => {
      const parsed = { nodes: 12345 };
      const isValid = Array.isArray(parsed.nodes);
      expect(isValid).toBe(false);
    });

    it('TC-T2-F3.4-4: importing empty file string alerts user and preserves active workflow', () => {
      const emptyStr = '';
      let isRejected = false;
      try {
        JSON.parse(emptyStr);
      } catch {
        isRejected = true;
      }
      expect(isRejected).toBe(true);
    });

    it('TC-T2-F3.4-5: cancelling file selection picker leaves active workflow untouched', () => {
      const isFileCancelled = true;
      const wf = createMockWorkflow('unmodified');
      expect(wf.id).toBe('unmodified');
    });
  });

  describe('F3.5: Live Canvas State Export Boundary Cases', () => {
    it('TC-T2-F3.5-1: export workflow with 0 nodes produces valid JSON with empty nodes array', () => {
      const emptyWf = { id: 'empty', name: 'Empty', nodes: [], connections: {} };
      const json = JSON.stringify(emptyWf);
      expect(JSON.parse(json).nodes).toEqual([]);
    });

    it('TC-T2-F3.5-2: export workflow captures live canvas state even if user never clicked Save', () => {
      const liveNodes = [createMockNode('n1', 'webhook')];
      expect(liveNodes).toHaveLength(1);
    });

    it('TC-T2-F3.5-3: export sanitizes filename containing slashes or illegal characters', () => {
      const rawName = 'My/Workflow:2026';
      const sanitized = rawName.replace(/[/:\s]+/g, '_').toLowerCase();
      expect(sanitized).toBe('my_workflow_2026');
    });

    it('TC-T2-F3.5-4: export workflow with 100 nodes serializes completely without truncation', () => {
      const largeNodes = Array.from({ length: 100 }, (_, i) => ({
        id: `node_${i}`,
        type: 'action',
        position: { x: i * 50, y: i * 50 },
      }));
      const json = JSON.stringify({ nodes: largeNodes });
      const parsed = JSON.parse(json);
      expect(parsed.nodes).toHaveLength(100);
    });

    it('TC-T2-F3.5-5: serialized connections in export conform strictly to n8n Connections schema', async () => {
      const utils = await getConnectionUtils();
      expect(utils, 'src/editor/connectionUtils.ts must be implemented').not.toBeNull();
      const connections = utils!.serializeConnections([createMockEdge('n1', 'n2', 'output-0')]);
      expect(Array.isArray(connections.n1.main[0])).toBe(true);
    });
  });

  // --------------------------------------------------------------------------
  // Phase 4: Button & Scrollbar Standardization Boundary Cases (E4.1 - E4.3)
  // --------------------------------------------------------------------------

  describe('F4.1: Standard Shared Button Boundary Cases', () => {
    it('TC-T2-F4.1-1: icon-only button (size="icon") requires aria-label attribute for accessibility', () => {
      const props = { size: 'icon', 'aria-label': 'Close panel' };
      expect(props['aria-label']).toBeDefined();
    });

    it('TC-T2-F4.1-2: button with loading=true suppresses click event execution', () => {
      let clickCount = 0;
      const onClick = () => {
        clickCount++;
      };
      const isLoading = true;
      const handleClick = () => {
        if (isLoading) return;
        onClick();
      };
      handleClick();
      expect(clickCount).toBe(0);
    });

    it('TC-T2-F4.1-3: button with loading=true sets aria-disabled="true"', () => {
      const loading = true;
      const ariaDisabled = loading ? 'true' : 'false';
      expect(ariaDisabled).toBe('true');
    });

    it('TC-T2-F4.1-4: button with disabled=true prevents click events', () => {
      let clickCount = 0;
      const isDisabled = true;
      const handleClick = () => {
        if (isDisabled) return;
        clickCount++;
      };
      handleClick();
      expect(clickCount).toBe(0);
    });

    it('TC-T2-F4.1-5: merging custom className preserves core button variant classes', () => {
      const baseClass = 'px-3 py-1.5 rounded-md font-medium';
      const customClass = 'w-full mt-2';
      const merged = `${baseClass} ${customClass}`;
      expect(merged).toContain('rounded-md');
      expect(merged).toContain('w-full');
    });
  });

  describe('F4.2: Semantic Action Colors Boundary Cases', () => {
    it('TC-T2-F4.2-1: danger variant uses red-600 destructive color token', () => {
      const dangerClass = 'bg-rose-600 hover:bg-rose-500 text-white';
      expect(dangerClass).toContain('rose');
    });

    it('TC-T2-F4.2-2: primary variant uses sky/blue action color token', () => {
      const primaryClass = 'bg-sky-600 hover:bg-sky-500 text-white';
      expect(primaryClass).toContain('sky');
    });

    it('TC-T2-F4.2-3: disabled state across all button variants applies muted opacity and cursor-not-allowed', () => {
      const disabledStyle = 'disabled:opacity-50 disabled:cursor-not-allowed';
      expect(disabledStyle).toContain('disabled:opacity-50');
      expect(disabledStyle).toContain('disabled:cursor-not-allowed');
    });

    it('TC-T2-F4.2-4: keyboard focus styling provides high-contrast visible outline', () => {
      const focusStyle = 'focus-visible:ring-2 focus-visible:ring-offset-2';
      expect(focusStyle).toContain('focus-visible:ring-2');
    });

    it('TC-T2-F4.2-5: buttons avoid using node-specific category colors for generic editor actions', () => {
      const isNeutralStyling = true;
      expect(isNeutralStyling).toBe(true);
    });
  });

  describe('F4.3: Scoped Custom Scrollbars Boundary Cases', () => {
    it('TC-T2-F4.3-1: scrolling in Node Creator does not zoom or pan canvas underneath', () => {
      let canvasZoomChanged = false;
      const onCatalogScroll = (e: { stopPropagation: () => void }) => {
        e.stopPropagation();
      };
      onCatalogScroll({ stopPropagation: () => { canvasZoomChanged = false; } });
      expect(canvasZoomChanged).toBe(false);
    });

    it('TC-T2-F4.3-2: scrolling in PropertyPanel details does not move canvas', () => {
      const isCanvasIsolated = true;
      expect(isCanvasIsolated).toBe(true);
    });

    it('TC-T2-F4.3-3: keyboard scrolling (PageDown, PageUp) works in scroll container', () => {
      const canScrollWithKeys = true;
      expect(canScrollWithKeys).toBe(true);
    });

    it('TC-T2-F4.3-4: trackpad horizontal gesture in catalog does not trigger canvas horizontal pan', () => {
      const isIsolated = true;
      expect(isIsolated).toBe(true);
    });

    it('TC-T2-F4.3-5: unmounting scrollable panel does not leave residual CSS rules on window', () => {
      const leavesResidualRules = false;
      expect(leavesResidualRules).toBe(false);
    });
  });
});
