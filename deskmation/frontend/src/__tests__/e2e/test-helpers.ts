import { Edge, Node } from '@xyflow/react';
import {
	NodeDescriptor,
	Workflow,
	WorkflowNode,
	Connections,
	ConnectionTarget,
} from '../../types/workflow';

/**
 * Standard Mock Node Descriptors for Testing
 */
export const mockDescriptors: NodeDescriptor[] = [
	{
		type: 'webhook',
		name: 'Webhook Trigger',
		category: 'trigger',
		description: 'Starts workflow on incoming HTTP webhook request',
		icon: 'webhook',
		outputs: ['output-0'],
	},
	{
		type: 'httpRequest',
		name: 'HTTP Request',
		category: 'action',
		description: 'Makes an HTTP request to any API endpoint',
		icon: 'globe',
		outputs: ['output-0'],
	},
	{
		type: 'if',
		name: 'IF Condition',
		category: 'logic',
		description: 'Routes execution based on boolean condition (true/false)',
		icon: 'git-branch',
		outputs: ['true', 'false'],
	},
	{
		type: 'switch',
		name: 'Switch Routing',
		category: 'logic',
		description: 'Multi-way branching router matching value against multiple rules',
		icon: 'shuffle',
		outputs: ['0', '1', '2', '3', '4'],
	},
	{
		type: 'code',
		name: 'Code Function',
		category: 'logic',
		description: 'Executes custom JavaScript code on items',
		icon: 'code',
		outputs: ['output-0'],
	},
	{
		type: 'stopAndError',
		name: 'Stop and Error',
		category: 'logic',
		description: 'Terminates workflow and throws custom execution error',
		icon: 'alert-triangle',
		outputs: [],
	},
];

/**
 * In-memory LocalStorage Mock for Viewport Persistence Tests
 */
export class MockLocalStorage implements Storage {
	private store: Record<string, string> = {};

	get length(): number {
		return Object.keys(this.store).length;
	}

	clear(): void {
		this.store = {};
	}

	getItem(key: string): string | null {
		return Object.prototype.hasOwnProperty.call(this.store, key) ? this.store[key] : null;
	}

	key(index: number): string | null {
		const keys = Object.keys(this.store);
		return keys[index] || null;
	}

	removeItem(key: string): void {
		delete this.store[key];
	}

	setItem(key: string, value: string): void {
		this.store[key] = String(value);
	}
}

export function getConnectionUtils() {
	return import('../../editor/connectionUtils');
}

export function getNodePlacement() {
	return import('../../editor/nodePlacement');
}

export function getViewportStorage() {
	return import('../../editor/viewportStorage');
}

/**
 * Fixture: Create a mock React Flow Edge
 */
export function createMockEdge(
	source: string,
	target: string,
	sourceHandle?: string,
	targetHandle?: string,
): Edge {
	return {
		id: `e-${source}-${sourceHandle || 'output-0'}-${target}`,
		source,
		target,
		sourceHandle,
		targetHandle,
	};
}

/**
 * Fixture: Create a mock React Flow Node
 */
export function createMockNode(
	id: string,
	type: string,
	x = 100,
	y = 100,
): Node<{ nodeData: WorkflowNode }> {
	return {
		id,
		type: 'custom',
		position: { x, y },
		data: {
			nodeData: {
				id,
				name: `Node ${id}`,
				type,
				typeVersion: 1,
				position: { x, y },
				parameters: {},
			},
		},
	};
}

/**
 * Fixture: Create a mock Workflow
 */
export function createMockWorkflow(id: string, name = 'Test Workflow'): Workflow {
	return {
		id,
		name,
		active: true,
		nodes: [
			{
				id: 'node_1',
				name: 'Webhook',
				type: 'webhook',
				typeVersion: 1,
				position: { x: 100, y: 100 },
				parameters: {},
			},
			{
				id: 'node_2',
				name: 'Switch',
				type: 'switch',
				typeVersion: 1,
				position: { x: 350, y: 100 },
				parameters: {},
			},
		],
		connections: {
			node_1: {
				main: [
					[
						{
							node: 'node_2',
							type: 'main',
							index: 0,
						},
					],
				],
			},
		},
		updatedAt: new Date().toISOString(),
	};
}

/**
 * Helper: Validate that a connections object conforms to standard n8n schema
 */
export function isValidConnectionsSchema(connections: any): connections is Connections {
	if (!connections || typeof connections !== 'object') return false;
	for (const [sourceId, outputMap] of Object.entries(connections)) {
		if (typeof sourceId !== 'string' || typeof outputMap !== 'object' || !outputMap) return false;
		for (const [outputType, targetLists] of Object.entries(outputMap as Record<string, any>)) {
			if (typeof outputType !== 'string' || !Array.isArray(targetLists)) return false;
			for (const slot of targetLists) {
				if (!Array.isArray(slot)) return false;
				for (const target of slot) {
					if (!target || typeof target !== 'object') return false;
					if (
						typeof target.node !== 'string' ||
						typeof target.type !== 'string' ||
						typeof target.index !== 'number'
					) {
						return false;
					}
				}
			}
		}
	}
	return true;
}
