import type { Edge } from '@xyflow/react';
import { collectionRows } from './formUtils';
import { getOutputIndex } from './connectionUtils';
import type { WorkflowNode } from '../types/workflow';

export function upgradeSwitch(
	node: WorkflowNode,
	edges: Edge[],
): { node: WorkflowNode; edges: Edge[] } {
	const rules = collectionRows(node.parameters.rules).map((rule, index) => ({
		...rule,
		id: typeof rule.id === 'string' && rule.id ? rule.id : `rule_${index}`,
		label: typeof rule.label === 'string' ? rule.label : `Output ${index}`,
	}));
	const legacyOutput = (index: number) => {
		const output = collectionRows(node.parameters.rules)[index]?.output;
		const value =
			typeof output === 'number'
				? output
				: typeof output === 'string' && output !== ''
					? Number(output)
					: index;
		return value >= 0 && value <= 3 ? Math.trunc(value) : 3;
	};
	const nextEdges = edges.flatMap((edge) => {
		if (edge.source !== node.id) return [edge];
		const old = getOutputIndex(edge.sourceHandle);
		if (old === 4) return [{ ...edge, sourceHandle: `output-${rules.length}` }];
		const targets = rules.flatMap((_, index) => (legacyOutput(index) === old ? [index] : []));
		if (!targets.length)
			throw new Error(`Add a rule for connected output ${old} before enabling dynamic outputs`);
		return targets.map((index) => ({
			...edge,
			id: `${edge.id}-rule-${index}`,
			sourceHandle: `output-${index}`,
		}));
	});
	return {
		node: { ...node, typeVersion: 2, parameters: { ...node.parameters, rules } },
		edges: nextEdges,
	};
}

export function remapSwitchRules(before: WorkflowNode, after: WorkflowNode, edges: Edge[]) {
	const oldRules = collectionRows(before.parameters.rules);
	const newRules = collectionRows(after.parameters.rules);
	return edges.map((edge) => {
		if (edge.source !== before.id) return edge;
		const old = getOutputIndex(edge.sourceHandle);
		if (old === oldRules.length) return { ...edge, sourceHandle: `output-${newRules.length}` };
		const id = oldRules[old]?.id;
		const index = newRules.findIndex((rule) => id !== undefined && rule.id === id);
		if (index < 0)
			throw new Error(
				`Disconnect output ${oldRules[old]?.label ?? old} from ${edge.target} before removing its rule`,
			);
		return { ...edge, sourceHandle: `output-${index}` };
	});
}
