import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Edge } from '@xyflow/react';
import {
	clearWorkflowViewport,
	getWorkflowViewport,
	saveWorkflowViewport,
} from '../../../deskmation/frontend/src/editor/viewportStorage';
import {
	deserializeConnections,
	serializeConnections,
} from '../../../deskmation/frontend/src/editor/connectionUtils';

describe('independent viewport boundary probe', () => {
	beforeEach(() => {
		const entries = new Map<string, string>();
		vi.stubGlobal('localStorage', {
			getItem: (key: string) => entries.get(key) ?? null,
			setItem: (key: string, value: string) => entries.set(key, value),
			removeItem: (key: string) => entries.delete(key),
		});
	});
	afterEach(() => vi.unstubAllGlobals());

	it('handles a denied global storage getter', () => {
		Object.defineProperty(globalThis, 'localStorage', {
			configurable: true,
			get: () => {
				throw new Error('Access denied');
			},
		});
		expect(getWorkflowViewport('wf')).toBeNull();
		expect(() => saveWorkflowViewport('wf', { x: 1, y: 2, zoom: 0.5 })).not.toThrow();
		expect(() => clearWorkflowViewport('wf')).not.toThrow();
	});

	it('handles storage that disappears between sessions', () => {
		vi.stubGlobal('localStorage', undefined);
		expect(getWorkflowViewport('wf')).toBeNull();
		expect(() => saveWorkflowViewport('wf', { x: 1, y: 2, zoom: 0.5 })).not.toThrow();
		expect(() => clearWorkflowViewport('wf')).not.toThrow();
	});

	it.each([0.2, 0.9])('preserves fractional coordinates at zoom %s', (zoom) => {
		const viewport = { x: -482.125, y: 0.0000001, zoom };
		saveWorkflowViewport('wf/a:1', viewport);
		expect(getWorkflowViewport('wf/a:1')).toEqual(viewport);
	});

	it('keeps unusual workflow IDs independent', () => {
		const ids = ['a', 'a/b', '__proto__', 'constructor', 'workflow tiếng Việt'];
		ids.forEach((id, index) => saveWorkflowViewport(id, { x: index, y: -index - 0.5, zoom: 0.5 }));
		clearWorkflowViewport('a/b');
		ids.forEach((id, index) => {
			expect(getWorkflowViewport(id)).toEqual(
				id === 'a/b' ? null : { x: index, y: -index - 0.5, zoom: 0.5 },
			);
		});
	});

	it.each([
		'not JSON',
		'null',
		'true',
		'42',
		'[]',
		'{}',
		'{"x":0,"y":0,"zoom":"0.5"}',
		'{"x":0,"y":0,"zoom":0.199999999999}',
		'{"x":0,"y":0,"zoom":0.900000000001}',
		'{"x":1e400,"y":0,"zoom":0.5}',
		'{"__proto__":{"x":0,"y":0,"zoom":0.5}}',
	])('rejects invalid persisted state: %s', (raw) => {
		localStorage.setItem('deskmation_viewport_wf', raw);
		expect(getWorkflowViewport('wf')).toBeNull();
	});

	it('does not overwrite a valid preference with invalid numeric values', () => {
		const previous = { x: 100, y: 200, zoom: 0.5 };
		saveWorkflowViewport('wf', previous);
		for (const viewport of [
			{ x: NaN, y: 0, zoom: 0.5 },
			{ x: 0, y: Infinity, zoom: 0.5 },
			{ x: 0, y: 0, zoom: NaN },
			{ x: 0, y: 0, zoom: -Infinity },
			{ x: 0, y: 0, zoom: 0.1 },
			{ x: 0, y: 0, zoom: 1 },
		]) {
			saveWorkflowViewport('wf', viewport);
			expect(getWorkflowViewport('wf')).toEqual(previous);
		}
	});

	it('keeps prior data when quota blocks updates and deletion', () => {
		const previous = { x: 100, y: 200, zoom: 0.5 };
		saveWorkflowViewport('wf', previous);
		const getItem = localStorage.getItem;
		vi.stubGlobal('localStorage', {
			getItem,
			setItem: () => {
				throw new Error('Quota');
			},
			removeItem: () => {
				throw new Error('Denied');
			},
		});
		expect(() => saveWorkflowViewport('wf', { x: 1, y: 2, zoom: 0.6 })).not.toThrow();
		expect(() => clearWorkflowViewport('wf')).not.toThrow();
		expect(getWorkflowViewport('wf')).toEqual(previous);
	});

	it('retains all Switch and IF output indices after JSON serialization', () => {
		const edges: Edge[] = [
			...Array.from({ length: 5 }, (_, index) => ({
				id: `switch-${index}`,
				source: 'switch',
				sourceHandle: `output-${index}`,
				target: `s${index}`,
			})),
			...Array.from({ length: 2 }, (_, index) => ({
				id: `if-${index}`,
				source: 'if',
				sourceHandle: `output-${index}`,
				target: `i${index}`,
			})),
		];
		const restored = deserializeConnections(
			JSON.parse(JSON.stringify(serializeConnections(edges))),
		);
		expect(
			restored.map(({ source, sourceHandle, target }) => ({ source, sourceHandle, target })),
		).toEqual(edges.map(({ source, sourceHandle, target }) => ({ source, sourceHandle, target })));
		expect(restored.every((edge) => edge.targetHandle === undefined)).toBe(true);
	});
});
