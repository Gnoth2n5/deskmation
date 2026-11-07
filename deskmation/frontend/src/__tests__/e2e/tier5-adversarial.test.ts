import type { Edge, Node } from '@xyflow/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { deserializeConnections, serializeConnections } from '../../editor/connectionUtils';
import { calculateClickPosition, generateUniqueNodeId } from '../../editor/nodePlacement';
import { getWorkflowViewport, saveWorkflowViewport } from '../../editor/viewportStorage';
import { parseWorkflowImport } from '../../editor/workflowImport';
import type { Connections, Workflow } from '../../types/workflow';

const identities = [
	['workflow with spaces / : [ ]', 'node with spaces', 'target Việt 😀', 'custom.queue/v2'],
	['workflow-Δ', '__proto__', 'constructor', 'deskmation.httpRequest'],
	['workflow-punctuation', 'a-0-b', 'b-0-c', 'custom.worker'],
	['workflow-quotes', 'source "quoted"', 'target\\path', 'custom.branch'],
];
function fixture([id, source, target, type]: string[]): Workflow {
	return {
		id,
		name: 'Name / : [ ] Việt 😀',
		active: true,
		nodes: [source, target].map((nodeId, index) => ({
			id: nodeId,
			name: `Node ${index} with Unicode Δ`,
			type: index ? type : 'deskmation.switch',
			typeVersion: 1,
			position: { x: -120 + index * 600, y: 80 },
			parameters: { nested: { list: [1, false, null, { text: 'Việt 😀' }] } },
			credentials: { customAuth: 'fixture-credential' },
			disabled: index === 1,
		})),
		connections: {
			[source]: {
				main: [
					[],
					[],
					[],
					[],
					[
						{ node: target, type: 'auxiliary', index: 2 },
						{ node: target, type: 'main', index: 1 },
					],
				],
				'custom lane': [[{ node: target, type: 'main', index: 0 }]],
			},
		},
		settings: { nested: { enabled: true, timeout: 20 } },
	};
}

// These checks call production helpers. Browser checks cover mounted editor callbacks.
describe('Tier 5 production workflow pipeline', () => {
	it.each(identities)(
		'keeps diverse IDs and typed sparse outputs through repeated JSON cycles (%s)',
		(...identity) => {
			const original = fixture(identity);
			let current = original;
			for (let cycle = 0; cycle < 4; cycle++) {
				const imported = parseWorkflowImport(JSON.stringify(current));
				const edges = deserializeConnections(imported.connections);
				expect(new Set(edges.map((edge) => edge.id)).size).toBe(3);
				current = { ...imported, connections: serializeConnections(edges) };
				expect(current).toMatchObject(original);
			}
		},
	);

	it('keeps distinct endpoint indices while ignoring duplicate visual edges', () => {
		const imported = parseWorkflowImport(JSON.stringify(fixture(identities[0])));
		const edges = deserializeConnections(imported.connections);
		const repeated: Edge[] = [
			...edges,
			...edges.map((edge) => ({ ...edge, id: `copy-${edge.id}` })),
		];
		expect(serializeConnections(repeated)).toEqual(imported.connections);
		expect(imported.connections[identities[0][1]].main[4]).toHaveLength(2);
	});

	it('creates distinct edge IDs when endpoint separators produce the same conventional ID', () => {
		const connections: Connections = {
			a: { main: [[{ node: 'b-0-c', type: 'main', index: 0 }]] },
			'a-0-b': { main: [[{ node: 'c', type: 'main', index: 0 }]] },
		};
		const edges = deserializeConnections(connections);
		expect(new Set(edges.map((edge) => edge.id)).size).toBe(2);
		expect(serializeConnections(edges)).toEqual(connections);
	});

	it.each([
		'{',
		'null',
		JSON.stringify({ nodes: [{ id: 'incomplete' }] }),
		JSON.stringify({ ...fixture(identities[0]), connections: { absent: { main: [] } } }),
	])('does not mutate earlier accepted work after a later invalid file (%#)', (text) => {
		const previous = parseWorkflowImport(JSON.stringify(fixture(identities[0])));
		const before = structuredClone(previous);
		expect(() => parseWorkflowImport(text)).toThrow();
		expect(previous).toEqual(before);
		expect(serializeConnections(deserializeConnections(previous.connections))).toEqual(
			before.connections,
		);
	});

	it('finds free placement after more than 100 occupied cascade positions', () => {
		const nodes: Node[] = Array.from({ length: 101 }, (_, index) => ({
			id: `node_${index}`,
			position: { x: 300 + index * 40, y: 200 + index * 40 },
			data: {},
		}));
		const position = calculateClickPosition(nodes);
		expect(
			nodes.some((node) => node.position.x === position.x && node.position.y === position.y),
		).toBe(false);
	});

	it('keeps IDs unique across and above the safe integer boundary', () => {
		const nodes: Node[] = ['node_9007199254740991', 'node_9007199254740992'].map((id) => ({
			id,
			position: { x: 0, y: 0 },
			data: {},
		}));
		for (let index = 0; index < 4; index++) {
			const id = generateUniqueNodeId(nodes);
			expect(nodes.some((node) => node.id === id)).toBe(false);
			nodes.push({ id, position: { x: index * 40, y: 0 }, data: {} });
		}
		expect(nodes[2].id).toBe('node_9007199254740993');
	});

	it('finds free selected-node placement after 100 occupied branch positions', () => {
		const nodes: Node[] = Array.from({ length: 101 }, (_, index) => ({
			id: `branch_${index}`,
			position: { x: 250, y: index * 80 },
			data: {},
		}));
		const position = calculateClickPosition(nodes, { position: { x: 0, y: 0 } });
		expect(
			nodes.some((node) => node.position.x === position.x && node.position.y === position.y),
		).toBe(false);
	});

	it('uses a finite free point when a large coordinate cannot advance by a local step', () => {
		const position = { x: Number.MAX_VALUE, y: Number.MAX_VALUE };
		const nodes: Node[] = [{ id: 'large-coordinate', position, data: {} }];
		const next = calculateClickPosition(nodes, nodes[0], position);
		expect(Number.isFinite(next.x) && Number.isFinite(next.y)).toBe(true);
		expect(next).not.toEqual(position);
	});

	it('places repeated additions relative to a supplied panned viewport center', () => {
		const center = { x: -1800, y: 900 };
		const nodes: Node[] = [];
		for (let index = 0; index < 8; index++) {
			const position = calculateClickPosition(nodes, null, center);
			const id = generateUniqueNodeId(nodes);
			expect(
				nodes.some(
					(node) =>
						node.id === id || (node.position.x === position.x && node.position.y === position.y),
				),
			).toBe(false);
			nodes.push({ id, position, data: {} });
		}
		expect(nodes[0].position).toEqual(center);
	});
});

const storage = new Map<string, string>();
describe('Tier 5 viewport preference isolation', () => {
	beforeEach(() => {
		storage.clear();
		vi.stubGlobal('localStorage', {
			getItem: (key: string) => storage.get(key) ?? null,
			setItem: (key: string, value: string) => storage.set(key, value),
		});
	});
	afterEach(() => vi.unstubAllGlobals());

	it('keeps independent transforms for arbitrary workflow IDs', () => {
		identities.forEach(([id], index) =>
			saveWorkflowViewport(id, { x: 10 - index * 100, y: index * 40, zoom: 0.2 + index * 0.2 }),
		);
		identities.forEach(([id], index) =>
			expect(getWorkflowViewport(id)).toEqual({
				x: 10 - index * 100,
				y: index * 40,
				zoom: 0.2 + index * 0.2,
			}),
		);
	});

	it.each(['SecurityError', 'QuotaExceededError'])(
		'retains prior transforms after %s and can recover',
		(name) => {
			const previous = { x: 120, y: -70, zoom: 0.4 };
			saveWorkflowViewport('previous', previous);
			const before = new Map(storage);
			vi.stubGlobal('localStorage', {
				getItem: () => {
					throw new DOMException('Test storage read failure', name);
				},
				setItem: () => {
					throw new DOMException('Test storage write failure', name);
				},
			});
			expect(() => saveWorkflowViewport('previous', { x: 500, y: 600, zoom: 0.8 })).not.toThrow();
			expect(getWorkflowViewport('previous')).toBeNull();
			expect(storage).toEqual(before);
			vi.stubGlobal('localStorage', { getItem: (key: string) => storage.get(key) ?? null });
			expect(getWorkflowViewport('previous')).toEqual(previous);
		},
	);
});
