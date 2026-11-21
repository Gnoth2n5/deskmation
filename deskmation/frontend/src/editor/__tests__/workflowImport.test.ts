import { describe, expect, it } from 'vitest';
import { deserializeConnections, serializeConnections } from '../connectionUtils';
import { parseWorkflowImport } from '../workflowImport';

const node = (id = 'source') => ({
	id,
	name: id,
	type: 'deskmation.switch',
	typeVersion: 1,
	position: { x: -20, y: 300 },
	parameters: {},
});
const workflow = () => ({
	id: 'imported',
	name: 'Imported',
	active: false,
	nodes: [node(), node('target')],
	connections: {},
});

describe('workflow JSON import', () => {
	it('accepts an empty workflow and fills absent workflow metadata', () => {
		expect(parseWorkflowImport('{"nodes":[]}')).toMatchObject({
			id: expect.stringMatching(/^wf_/),
			name: 'Imported workflow',
			active: false,
			nodes: [],
			connections: {},
		});
	});

	it('keeps supplied IDs, positions, parameters, credentials, and settings', () => {
		const value = {
			...workflow(),
			active: true,
			settings: { timeout: 20 },
			nodes: [
				{
					...node(),
					credentials: { service: 'credential_1' },
					disabled: true,
					parameters: { url: 'https://example.com', values: [1, null] },
				},
				node('target'),
			],
		};
		expect(parseWorkflowImport(JSON.stringify(value))).toMatchObject(value);
	});

	it.each([
		'',
		'{',
		'null',
		'[]',
		'{}',
		'{"nodes":null}',
		JSON.stringify({ ...workflow(), id: 1 }),
		JSON.stringify({ ...workflow(), id: '' }),
		JSON.stringify({ ...workflow(), name: false }),
		JSON.stringify({ ...workflow(), active: 'false' }),
		JSON.stringify({ ...workflow(), settings: [] }),
		JSON.stringify({ ...workflow(), createdAt: 1 }),
		JSON.stringify({ ...workflow(), updatedAt: 'invalid' }),
		JSON.stringify({ ...workflow(), nodes: [null] }),
		JSON.stringify({ ...workflow(), nodes: [{ ...node(), id: '' }] }),
		JSON.stringify({ ...workflow(), nodes: [node(), node()] }),
		JSON.stringify({ ...workflow(), nodes: [{ ...node(), name: 1 }] }),
		JSON.stringify({ ...workflow(), nodes: [{ ...node(), type: '' }] }),
		JSON.stringify({ ...workflow(), nodes: [{ ...node(), typeVersion: 1.5 }] }),
		JSON.stringify({ ...workflow(), nodes: [{ ...node(), position: [0, 0] }] }),
		JSON.stringify({ ...workflow(), nodes: [{ ...node(), position: { x: '1', y: 0 } }] }),
		JSON.stringify({ ...workflow(), nodes: [{ ...node(), parameters: [] }] }),
		JSON.stringify({ ...workflow(), nodes: [{ ...node(), credentials: { service: 3 } }] }),
		JSON.stringify({ ...workflow(), nodes: [{ ...node(), disabled: 'false' }] }),
		JSON.stringify({ ...workflow(), connections: null }),
		JSON.stringify({ ...workflow(), connections: [] }),
		JSON.stringify({ ...workflow(), connections: { absent: { main: [] } } }),
		JSON.stringify({ ...workflow(), connections: { source: { main: [null] } } }),
		JSON.stringify({ ...workflow(), connections: { source: { main: [[null]] } } }),
		JSON.stringify({
			...workflow(),
			connections: { source: { main: [[{ node: 'absent', type: 'main', index: 0 }]] } },
		}),
		JSON.stringify({
			...workflow(),
			connections: { source: { main: [[{ node: 'target', type: 3, index: 0 }]] } },
		}),
		JSON.stringify({
			...workflow(),
			connections: { source: { main: [[{ node: 'target', type: 'main', index: -1 }]] } },
		}),
		JSON.stringify({
			...workflow(),
			connections: { source: { main: [[{ node: 'target', type: 'main', index: 0.5 }]] } },
		}),
	])('rejects malformed JSON or workflow data before returning a workflow (%#)', (text) => {
		expect(() => parseWorkflowImport(text)).toThrow();
	});

	it('keeps distinct connections when conventional edge IDs collide', () => {
		const connections = {
			a: { main: [[{ node: 'b-0-c', type: 'main', index: 0 }]] },
			'a-0-b': { main: [[{ node: 'c', type: 'main', index: 0 }]] },
		};
		const imported = parseWorkflowImport(
			JSON.stringify({
				...workflow(),
				nodes: ['a', 'b-0-c', 'a-0-b', 'c'].map((id) => node(id)),
				connections,
			}),
		);
		const edges = deserializeConnections(imported.connections);
		expect(edges).toHaveLength(2);
		expect(new Set(edges.map((edge) => edge.id)).size).toBe(2);
		expect(serializeConnections(edges)).toEqual(connections);
	});

	it.each(['__proto__', 'constructor', 'toString'])(
		'round-trips arbitrary node ID %s and connection types',
		(sourceId) => {
			const connections = JSON.parse(
				`{"${sourceId}":{"main":[[],[],[],[],[{"node":"target","type":"main","index":0},{"node":"target","type":"main","index":2}]],"__proto__":[[{"node":"target","type":"custom","index":1}]]}}`,
			);
			const imported = parseWorkflowImport(
				JSON.stringify({ ...workflow(), nodes: [node(sourceId), node('target')], connections }),
			);
			const edges = deserializeConnections(imported.connections);
			expect(new Set(edges.map((edge) => edge.id)).size).toBe(edges.length);
			expect(serializeConnections(edges)).toEqual(imported.connections);
			expect(serializeConnections(edges)[sourceId].main[4]).toHaveLength(2);
		},
	);
});
