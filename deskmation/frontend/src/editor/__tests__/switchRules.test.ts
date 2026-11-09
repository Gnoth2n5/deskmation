import { describe, expect, it } from 'vitest';
import { upgradeSwitch, remapSwitchRules } from '../switchRules';
import type { WorkflowNode } from '../../types/workflow';

describe('Switch connection changes', () => {
	const node: WorkflowNode = {
		id: 'switch',
		name: 'Switch',
		type: 'deskmation.switch',
		typeVersion: 1,
		position: { x: 20, y: 30 },
		parameters: {
			rules: [
				{ field: 'a', output: 0 },
				{ field: 'b', output: 3 },
			],
			custom: 'keep',
		},
	};
	it('remaps legacy branches and fallback without changing target metadata', () => {
		const edges = [0, 3, 4].map((index) => ({
			id: `edge-${index}`,
			source: 'switch',
			sourceHandle: `output-${index}`,
			target: `target-${index}`,
			data: { keep: true },
		}));
		const result = upgradeSwitch(node, edges);
		expect(result.edges.map((edge) => edge.sourceHandle)).toEqual([
			'output-0',
			'output-1',
			'output-2',
		]);
		expect(result.edges.map((edge) => edge.target)).toEqual(['target-0', 'target-3', 'target-4']);
		expect(result.node.parameters.custom).toBe('keep');
		expect(result.edges.every((edge) => edge.data?.keep)).toBe(true);
	});
	it('keeps a connected rule attached to its identity after reorder', () => {
		const before = {
			...node,
			typeVersion: 2,
			parameters: { rules: [{ id: 'one' }, { id: 'two' }] },
		};
		const after = { ...before, parameters: { rules: [{ id: 'two' }, { id: 'one' }] } };
		const edges = [{ id: 'edge', source: 'switch', sourceHandle: 'output-0', target: 'target' }];
		expect(remapSwitchRules(before, after, edges)[0].sourceHandle).toBe('output-1');
		expect(() =>
			remapSwitchRules(before, { ...after, parameters: { rules: [{ id: 'two' }] } }, edges),
		).toThrow('Disconnect');
	});
});
