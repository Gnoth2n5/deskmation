import type { WorkflowNode } from '../../types/workflow';
import { describe, it, expect } from 'vitest';
import { Edge } from '@xyflow/react';
import {
	getOutputIndex,
	serializeConnections,
	deserializeConnections,
	getEdgeStrokeColor,
} from '../connectionUtils';
import { Connections } from '../../types/workflow';

describe('connectionUtils Unit & Round-Trip Test Suite (F0.5)', () => {
	// =========================================================================
	// Test: Helper getOutputIndex Unit Tests (F0.1)
	// =========================================================================
	describe('getOutputIndex parsing and fallback resilience (F0.1)', () => {
		it('parses valid output handles correctly', () => {
			expect(getOutputIndex('output-0')).toBe(0);
			expect(getOutputIndex('output-1')).toBe(1);
			expect(getOutputIndex('output-2')).toBe(2);
			expect(getOutputIndex('output-3')).toBe(3);
			expect(getOutputIndex('output-4')).toBe(4);
			expect(getOutputIndex('output-10')).toBe(10);
		});

		it('falls back to 0 for null, undefined, or empty string', () => {
			expect(getOutputIndex(null)).toBe(0);
			expect(getOutputIndex(undefined)).toBe(0);
			expect(getOutputIndex('')).toBe(0);
		});

		it('falls back to 0 for non-matching or malformed handle strings', () => {
			expect(getOutputIndex('output-abc')).toBe(0);
			expect(getOutputIndex('output-')).toBe(0);
			expect(getOutputIndex('input-0')).toBe(0);
			expect(getOutputIndex('main-1')).toBe(0);
			expect(getOutputIndex('output--1')).toBe(0);
			expect(getOutputIndex('output--5')).toBe(0);
			expect(getOutputIndex('random-string')).toBe(0);
		});
	});

	// =========================================================================
	// Test: Empty Workflow Connections Handling
	// =========================================================================
	describe('Empty workflow connections handling', () => {
		it('returns empty edge array when connections is empty object', () => {
			const result = deserializeConnections({});
			expect(result).toEqual([]);
		});

		it('returns empty edge array when connections is null or undefined without throwing', () => {
			expect(deserializeConnections(null)).toEqual([]);
			expect(deserializeConnections(undefined)).toEqual([]);
			expect(deserializeConnections(undefined as any)).toEqual([]);
		});

		it('returns empty connections object when serializing empty or invalid edge array', () => {
			expect(serializeConnections([])).toEqual({});
			expect(serializeConnections(null as any)).toEqual({});
			expect(serializeConnections(undefined as any)).toEqual({});
		});
	});

	// =========================================================================
	// Test: Switch Node with All 5 Outputs (0, 1, 2, 3, 4)
	// =========================================================================
	describe('Switch node with connections on all 5 outputs (F0.2 / F0.3)', () => {
		it('serializes and deserializes all 5 outputs preserving sourceHandle exactness', () => {
			const sourceNode = 'switch_node_1';
			const originalEdges: Edge[] = [
				{
					id: `e-${sourceNode}-0-target_case_0`,
					source: sourceNode,
					sourceHandle: 'output-0',
					target: 'target_case_0',
				},
				{
					id: `e-${sourceNode}-1-target_case_1`,
					source: sourceNode,
					sourceHandle: 'output-1',
					target: 'target_case_1',
				},
				{
					id: `e-${sourceNode}-2-target_case_2`,
					source: sourceNode,
					sourceHandle: 'output-2',
					target: 'target_case_2',
				},
				{
					id: `e-${sourceNode}-3-target_case_3`,
					source: sourceNode,
					sourceHandle: 'output-3',
					target: 'target_case_3',
				},
				{
					id: `e-${sourceNode}-4-target_case_4`,
					source: sourceNode,
					sourceHandle: 'output-4',
					target: 'target_case_4',
				},
			];

			// 1. Serialize
			const serialized = serializeConnections(originalEdges);
			expect(serialized[sourceNode]).toBeDefined();
			expect(serialized[sourceNode].main).toHaveLength(5);
			expect(serialized[sourceNode].main[0]).toEqual([
				{ node: 'target_case_0', type: 'main', index: 0 },
			]);
			expect(serialized[sourceNode].main[1]).toEqual([
				{ node: 'target_case_1', type: 'main', index: 0 },
			]);
			expect(serialized[sourceNode].main[2]).toEqual([
				{ node: 'target_case_2', type: 'main', index: 0 },
			]);
			expect(serialized[sourceNode].main[3]).toEqual([
				{ node: 'target_case_3', type: 'main', index: 0 },
			]);
			expect(serialized[sourceNode].main[4]).toEqual([
				{ node: 'target_case_4', type: 'main', index: 0 },
			]);

			// 2. Deserialize back
			const deserializedEdges = deserializeConnections(serialized);
			expect(deserializedEdges).toHaveLength(5);

			for (let i = 0; i <= 4; i++) {
				const expectedTarget = `target_case_${i}`;
				const edge = deserializedEdges.find((e) => e.target === expectedTarget);
				expect(edge).toBeDefined();
				expect(edge?.source).toBe(sourceNode);
				expect(edge?.sourceHandle).toBe(`output-${i}`);
			}
		});
	});

	// =========================================================================
	// Test: IF Node with Outputs 0 ("true") and 1 ("false")
	// =========================================================================
	describe('IF node connections round-trip preservation', () => {
		it('preserves true (output-0) and false (output-1) connections across round-trip', () => {
			const ifNodeId = 'if_node_1';
			const originalEdges: Edge[] = [
				{
					id: `e-${ifNodeId}-0-node_true_branch`,
					source: ifNodeId,
					sourceHandle: 'output-0',
					target: 'node_true_branch',
				},
				{
					id: `e-${ifNodeId}-1-node_false_branch`,
					source: ifNodeId,
					sourceHandle: 'output-1',
					target: 'node_false_branch',
				},
			];

			// 1. Serialize
			const serialized = serializeConnections(originalEdges);
			expect(serialized[ifNodeId].main).toHaveLength(2);
			expect(serialized[ifNodeId].main[0]).toEqual([
				{ node: 'node_true_branch', type: 'main', index: 0 },
			]);
			expect(serialized[ifNodeId].main[1]).toEqual([
				{ node: 'node_false_branch', type: 'main', index: 0 },
			]);

			// 2. Deserialize
			const roundTripEdges = deserializeConnections(serialized, [
				{
					id: ifNodeId,
					name: 'If',
					type: 'deskmation.if',
					typeVersion: 1,
					position: { x: 0, y: 0 },
					parameters: {},
				},
			]);
			expect(roundTripEdges).toHaveLength(2);

			const trueEdge = roundTripEdges.find((e) => e.target === 'node_true_branch');
			expect(trueEdge).toBeDefined();
			expect(trueEdge?.sourceHandle).toBe('output-0');
			expect(trueEdge?.style?.stroke).toBe('#38bdf8'); // Cyan/blue for true

			const falseEdge = roundTripEdges.find((e) => e.target === 'node_false_branch');
			expect(falseEdge).toBeDefined();
			expect(falseEdge?.sourceHandle).toBe('output-1');
			expect(falseEdge?.style?.stroke).toBe('#f43f5e'); // Rose/red for false
		});
	});

	// =========================================================================
	// Test: Sparse Output Connections (Switch with Only Output-4 Connected)
	// =========================================================================
	describe('Sparse output connections preservation (output-4 only)', () => {
		it('maintains empty arrays at indices 0, 1, 2, 3 and restores output-4 handle', () => {
			const switchId = 'switch_node_sparse';
			const originalEdges: Edge[] = [
				{
					id: `e-${switchId}-4-fallback_handler`,
					source: switchId,
					sourceHandle: 'output-4',
					target: 'fallback_handler',
				},
			];

			// 1. Serialize
			const serialized = serializeConnections(originalEdges);
			expect(serialized[switchId]).toBeDefined();
			const main = serialized[switchId].main;

			// Verify sparse array invariant
			expect(main).toHaveLength(5);
			expect(main[0]).toEqual([]);
			expect(main[1]).toEqual([]);
			expect(main[2]).toEqual([]);
			expect(main[3]).toEqual([]);
			expect(main[4]).toEqual([{ node: 'fallback_handler', type: 'main', index: 0 }]);

			// 2. Deserialize back
			const deserializedEdges = deserializeConnections(serialized);
			expect(deserializedEdges).toHaveLength(1);
			expect(deserializedEdges[0].source).toBe(switchId);
			expect(deserializedEdges[0].sourceHandle).toBe('output-4');
			expect(deserializedEdges[0].target).toBe('fallback_handler');
		});
	});

	// =========================================================================
	// Additional Edge Cases: Fan-out, Deduplication, and Stroke Colors
	// =========================================================================
	describe('Additional Edge Cases: Fan-out, Deduplication, Stroke Colors', () => {
		it('supports fan-out (multiple targets on the same output port)', () => {
			const edges: Edge[] = [
				{ id: 'e1', source: 'nodeA', sourceHandle: 'output-0', target: 'target1' },
				{ id: 'e2', source: 'nodeA', sourceHandle: 'output-0', target: 'target2' },
			];

			const serialized = serializeConnections(edges);
			expect(serialized.nodeA.main[0]).toHaveLength(2);
			expect(serialized.nodeA.main[0][0].node).toBe('target1');
			expect(serialized.nodeA.main[0][1].node).toBe('target2');

			const deserialized = deserializeConnections(serialized);
			expect(deserialized).toHaveLength(2);
			expect(deserialized.every((e) => e.sourceHandle === 'output-0')).toBe(true);
		});

		it('deduplicates identical connections from the same source port to same target', () => {
			const edges: Edge[] = [
				{ id: 'e1', source: 'nodeA', sourceHandle: 'output-0', target: 'target1' },
				{ id: 'e2', source: 'nodeA', sourceHandle: 'output-0', target: 'target1' },
			];

			const serialized = serializeConnections(edges);
			expect(serialized.nodeA.main[0]).toHaveLength(1);
		});

		it('returns proper stroke colors via getEdgeStrokeColor', () => {
			expect(getEdgeStrokeColor(1, 'deskmation.if')).toBe('#f43f5e'); // False branch
			expect(getEdgeStrokeColor(0)).toBe('#38bdf8'); // True/Main branch
			expect(getEdgeStrokeColor(2)).toBe('#38bdf8');
			expect(getEdgeStrokeColor(4)).toBe('#38bdf8');
		});
	});
});

describe('Merge input ports', () => {
	it('keeps input 1 through save, load, and rewiring', () => {
		const edge: Edge = {
			id: 'merge-edge',
			source: 'source',
			target: 'merge',
			sourceHandle: 'output-0',
			targetHandle: 'input-1',
		};
		const connections = serializeConnections([edge]);
		expect(connections.source.main[0][0].index).toBe(1);
		const nodes: WorkflowNode[] = [
			{
				id: 'merge',
				name: 'Merge',
				type: 'deskmation.merge',
				typeVersion: 1,
				position: { x: 0, y: 0 },
				parameters: {},
			},
		];
		const loaded = deserializeConnections(connections, nodes);
		expect(loaded[0].targetHandle).toBe('input-1');
		expect(
			serializeConnections([{ ...loaded[0], targetHandle: 'input-0' }]).source.main[0][0].index,
		).toBe(0);
	});
});
