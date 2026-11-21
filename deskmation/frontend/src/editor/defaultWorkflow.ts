import type { Workflow } from '../types/workflow';
export const defaultWorkflow: Workflow = {
	id: 'wf_default',
	name: 'My Workflow',
	active: false,
	nodes: [
		{
			id: 'node_1',
			name: 'Manual Trigger',
			type: 'deskmation.manualTrigger',
			typeVersion: 1,
			position: { x: 120, y: 220 },
			parameters: {},
		},
		{
			id: 'node_2',
			name: 'HTTP Request',
			type: 'deskmation.httpRequest',
			typeVersion: 1,
			position: { x: 440, y: 220 },
			parameters: { url: 'https://httpbin.org/json', method: 'GET' },
		},
	],
	connections: {
		node_1: { main: [[{ node: 'node_2', type: 'main', index: 0 }]] },
	},
};
