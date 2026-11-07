import { describe, it, expect } from 'vitest';
import { Node } from '@xyflow/react';
import {
  generateUniqueNodeId,
  calculateClickPosition,
  isPositionOccupied,
  HORIZONTAL_OFFSET,
  VERTICAL_BRANCH_OFFSET,
  CASCADE_STEP,
  COLLISION_THRESHOLD,
} from '../nodePlacement';

function createNode(id: string, x: number, y: number): Node {
  return {
    id,
    type: 'custom',
    position: { x, y },
    data: {},
  };
}

describe('nodePlacement Unit Test Suite (F1.4)', () => {
  describe('generateUniqueNodeId', () => {
    it('generates "node_1" when existingNodes is empty', () => {
      const id = generateUniqueNodeId([], 'node');
      expect(id).toBe('node_1');
    });

    it('increments suffix when "node_1" already exists', () => {
      const nodes = [createNode('node_1', 100, 100)];
      const id = generateUniqueNodeId(nodes, 'node');
      expect(id).toBe('node_2');
    });

    it('finds maximum index and increments past gap', () => {
      const nodes = [
        createNode('node_1', 100, 100),
        createNode('node_5', 200, 200),
      ];
      const id = generateUniqueNodeId(nodes, 'node');
      expect(id).toBe('node_6');
    });

    it('supports custom prefixes like "trigger"', () => {
      const nodes = [createNode('trigger_1', 100, 100)];
      const id = generateUniqueNodeId(nodes, 'trigger');
      expect(id).toBe('trigger_2');
    });

    it('handles prefix with trailing underscores cleanly', () => {
      const id = generateUniqueNodeId([], 'node_');
      expect(id).toBe('node_1');
    });

    it('handles non-prefixed or foreign IDs without crash', () => {
      const nodes = [
        createNode('custom-id-xyz', 100, 100),
        createNode('special_abc', 200, 200),
      ];
      const id = generateUniqueNodeId(nodes, 'node');
      expect(id).toBe('node_1');
    });

    it('generates sequential unique IDs in a loop', () => {
      const nodes: Node[] = [];
      const ids: string[] = [];
      for (let i = 0; i < 10; i++) {
        const id = generateUniqueNodeId(nodes, 'node');
        ids.push(id);
        nodes.push(createNode(id, i * 10, i * 10));
      }
      expect(new Set(ids).size).toBe(10);
      expect(ids[0]).toBe('node_1');
      expect(ids[9]).toBe('node_10');
    });
  });

  describe('isPositionOccupied', () => {
    it('returns false for empty node list', () => {
      expect(isPositionOccupied(100, 100, [])).toBe(false);
    });

    it('returns true if a node is within proximity threshold (20px)', () => {
      const nodes = [createNode('n1', 105, 105)];
      expect(isPositionOccupied(100, 100, nodes, COLLISION_THRESHOLD)).toBe(true);
    });

    it('returns false outside the card bounds and gap', () => {
      const nodes = [createNode('n1', 350, 100)];
      expect(isPositionOccupied(100, 100, nodes, COLLISION_THRESHOLD)).toBe(false);
    });

    it('uses measured card dimensions when selecting a free grid position', () => {
      const node = createNode('wide', 100, 100);
      node.measured = { width: 420, height: 140 };
      expect(isPositionOccupied(300, 160, [node])).toBe(true);
      expect(calculateClickPosition([node], null, { x: 300, y: 160 })).toEqual({ x: 420, y: 280 });
    });

    it('safely handles nodes with malformed positions', () => {
      const nodes = [
        { id: 'bad1', position: null as any, data: {} },
        { id: 'bad2', position: { x: NaN, y: 100 } as any, data: {} },
      ] as Node[];
      expect(isPositionOccupied(100, 100, nodes)).toBe(false);
    });
  });

  describe('calculateClickPosition', () => {
    it('returns exact viewportCenter when canvas is empty', () => {
      const pos = calculateClickPosition([], null, { x: 500, y: 300 });
      expect(pos).toEqual({ x: 500, y: 300 });
    });

    it('falls back to default (300, 200) when viewportCenter is undefined and no selected node', () => {
      const pos = calculateClickPosition([], null, undefined);
      expect(pos).toEqual({ x: 300, y: 200 });
    });

    it('places with structured right offset (x + 250, y) from selected node', () => {
      const selected = createNode('n1', 100, 200);
      const pos = calculateClickPosition([selected], selected);
      expect(pos).toEqual({ x: 100 + HORIZONTAL_OFFSET, y: 200 });
    });

    it('uses vertical grid steps to clear an occupied card', () => {
      const selected = createNode('n1', 100, 200);
      const occupied = createNode('n2', 350, 200);
      const pos = calculateClickPosition([selected, occupied], selected);
      expect(pos).toEqual({ x: 350, y: 200 + 2 * VERTICAL_BRANCH_OFFSET });
    });

    it('cascades diagonally (x + 40, y + 40) on repeated center additions', () => {
      const nodes: Node[] = [];
      const positions: { x: number; y: number }[] = [];
      for (let i = 0; i < 5; i++) {
        const pos = calculateClickPosition(nodes, null, { x: 300, y: 200 });
        positions.push(pos);
        nodes.push(createNode(`n_${i}`, pos.x, pos.y));
      }

      expect(positions[0]).toEqual({ x: 300, y: 200 });
      expect(positions[1]).toEqual({ x: 300 + 3 * CASCADE_STEP, y: 200 + 3 * CASCADE_STEP });
      expect(positions[2]).toEqual({ x: 300 + 6 * CASCADE_STEP, y: 200 + 6 * CASCADE_STEP });
      expect(positions[3]).toEqual({ x: 300 + 9 * CASCADE_STEP, y: 200 + 9 * CASCADE_STEP });
      expect(positions[4]).toEqual({ x: 300 + 12 * CASCADE_STEP, y: 200 + 12 * CASCADE_STEP });
    });

    it('handles negative coordinates correctly', () => {
      const selected = createNode('n1', -500, -300);
      const pos = calculateClickPosition([selected], selected);
      expect(pos).toEqual({ x: -500 + HORIZONTAL_OFFSET, y: -300 });
    });

    it('is 100% deterministic with zero Math.random jitter', () => {
      const selected = createNode('n1', 200, 150);
      const posA = calculateClickPosition([selected], selected);
      const posB = calculateClickPosition([selected], selected);
      expect(posA).toEqual(posB);
    });
  });
});
