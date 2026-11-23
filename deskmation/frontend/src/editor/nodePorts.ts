import { isRecord } from '../../../../packages/@n8n/utils/src/is-record';
import type { NodeDescriptor, WorkflowNode } from '../types/workflow';

export const NODE_SIZE = 80;
export const NODE_PORT_ROW_HEIGHT = 28;
export const NODE_NAME_HEIGHT = 40;
export const NODE_TOOLBAR_HEIGHT = 32;
export const NODE_FOOTPRINT_WIDTH = 230;

export function getNodeOutputs(node: WorkflowNode, descriptor?: NodeDescriptor): string[] {
	let outputs = node.type === 'deskmation.stopAndError' ? [] : (descriptor?.outputs ?? ['main']);
	if (node.type === 'deskmation.switch' && node.typeVersion >= 2) {
		const rules = Array.isArray(node.parameters.rules)
			? node.parameters.rules.filter(isRecord)
			: [];
		outputs = [
			...rules.map((rule, index) =>
				typeof rule.label === 'string' && rule.label ? rule.label : `Output ${index}`,
			),
			'fallback',
		];
	}
	return node.onError === 'errorOutput' ? [...outputs, 'error'] : outputs;
}

export function isNodeDescriptor(value: unknown): value is NodeDescriptor {
	return (
		isRecord(value) &&
		typeof value.type === 'string' &&
		typeof value.name === 'string' &&
		typeof value.description === 'string' &&
		typeof value.icon === 'string' &&
		['trigger', 'action', 'logic'].includes(String(value.category))
	);
}

export function getNodeInputs(descriptor?: NodeDescriptor, node?: WorkflowNode): string[] {
	if (node?.type === 'deskmation.merge') {
		const join = node.parameters.mode === 'fields' || node.parameters.mode === 'position';
		const value = Number(node.parameters.inputCount ?? 2);
		const count = !join && Number.isFinite(value) ? value : 2;
		return Array.from(
			{ length: Math.min(8, Math.max(2, count)) },
			(_, index) => `Input ${index + 1}`,
		);
	}
	return descriptor?.inputs ?? (descriptor?.category === 'trigger' ? [] : ['main']);
}
