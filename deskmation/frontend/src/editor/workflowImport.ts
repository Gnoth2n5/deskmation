import { isRecord } from '../../../../packages/@n8n/utils/src/is-record';
import type { Connections, Workflow, WorkflowNode } from '../types/workflow';

const hasText = (value: unknown): value is string =>
	typeof value === 'string' && value.trim().length > 0;

export function isWorkflowNode(value: unknown): value is WorkflowNode {
	return (
		isRecord(value) &&
		hasText(value.id) &&
		hasText(value.name) &&
		hasText(value.type) &&
		typeof value.typeVersion === 'number' &&
		Number.isSafeInteger(value.typeVersion) &&
		value.typeVersion >= 1 &&
		isRecord(value.position) &&
		typeof value.position.x === 'number' &&
		Number.isFinite(value.position.x) &&
		typeof value.position.y === 'number' &&
		Number.isFinite(value.position.y) &&
		isRecord(value.parameters) &&
		(value.disabled === undefined || typeof value.disabled === 'boolean') &&
		(value.credentials === undefined ||
			(isRecord(value.credentials) && Object.values(value.credentials).every(hasText)))
	);
}

function isConnections(value: unknown, nodeIds: Set<string>): value is Connections {
	return (
		isRecord(value) &&
		Object.entries(value).every(
			([source, outputMap]) =>
				nodeIds.has(source) &&
				isRecord(outputMap) &&
				Object.entries(outputMap).every(
					([type, slots]) =>
						hasText(type) &&
						Array.isArray(slots) &&
						slots.every(
							(targets) =>
								Array.isArray(targets) &&
								targets.every(
									(target: unknown) =>
										isRecord(target) &&
										hasText(target.node) &&
										nodeIds.has(target.node) &&
										hasText(target.type) &&
										typeof target.index === 'number' &&
										Number.isSafeInteger(target.index) &&
										target.index >= 0,
								),
						),
				),
		)
	);
}

export function parseWorkflowImport(jsonText: string): Workflow {
	let value: unknown;
	try {
		value = JSON.parse(jsonText);
	} catch {
		throw new Error('The file is not valid JSON. Choose a workflow JSON file.');
	}

	if (!isRecord(value) || !Array.isArray(value.nodes) || !value.nodes.every(isWorkflowNode)) {
		throw new Error(
			'The workflow needs valid nodes with IDs, names, types, versions, positions, and parameters. Check the file and try again.',
		);
	}
	const nodeIds = new Set(value.nodes.map((node) => node.id));
	if (nodeIds.size !== value.nodes.length) {
		throw new Error('Node IDs must be unique. Check the file and try again.');
	}
	const connections = value.connections === undefined ? {} : value.connections;
	if (!isConnections(connections, nodeIds)) {
		throw new Error(
			'The workflow connections are invalid. Check the node references, output slots, types, and indices.',
		);
	}
	if (
		(value.id !== undefined && !hasText(value.id)) ||
		(value.name !== undefined && !hasText(value.name)) ||
		(value.active !== undefined && typeof value.active !== 'boolean') ||
		(value.settings !== undefined && !isRecord(value.settings)) ||
		(value.createdAt !== undefined &&
			(typeof value.createdAt !== 'string' || !Number.isFinite(Date.parse(value.createdAt)))) ||
		(value.updatedAt !== undefined &&
			(typeof value.updatedAt !== 'string' || !Number.isFinite(Date.parse(value.updatedAt))))
	) {
		throw new Error(
			'The workflow metadata is invalid. Check the ID, name, active status, settings, and dates.',
		);
	}
	return {
		...value,
		id: value.id ?? `wf_${crypto.randomUUID()}`,
		name: value.name ?? 'Imported workflow',
		active: value.active ?? false,
		nodes: value.nodes,
		connections,
		updatedAt: new Date().toISOString(),
	};
}
