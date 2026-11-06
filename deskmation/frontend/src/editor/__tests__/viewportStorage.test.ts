import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { MockLocalStorage } from '../../__tests__/e2e/test-helpers';
import {
	clearWorkflowViewport,
	getWorkflowViewport,
	saveWorkflowViewport,
} from '../viewportStorage';

describe('workflow viewport storage', () => {
	beforeEach(() => {
		vi.stubGlobal('localStorage', new MockLocalStorage());
	});

	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('restores each workflow independently and replaces only its own viewport', () => {
		const first = { x: -120.5, y: 400, zoom: 0.2 };
		const second = { x: 90, y: -10, zoom: 0.9 };
		saveWorkflowViewport('wf/a:1', first);
		saveWorkflowViewport('wf_b', second);
		expect(getWorkflowViewport('wf/a:1')).toEqual(first);
		expect(getWorkflowViewport('wf_b')).toEqual(second);
		saveWorkflowViewport('wf/a:1', second);
		clearWorkflowViewport('wf_b');
		expect(getWorkflowViewport('wf/a:1')).toEqual(second);
		expect(getWorkflowViewport('wf_b')).toBeNull();
	});

	it.each([
		'{ broken',
		'null',
		'[]',
		'42',
		'{}',
		'{"x":null,"y":0,"zoom":0.8}',
		'{"x":0,"y":"bad","zoom":0.8}',
		'{"x":0,"y":0,"zoom":0.1}',
		'{"x":0,"y":0,"zoom":1}',
		'{"x":1e400,"y":0,"zoom":0.8}',
	])('falls back to fit view for invalid stored data: %s', (raw) => {
		localStorage.setItem('deskmation_viewport_wf', raw);
		expect(getWorkflowViewport('wf')).toBeNull();
	});

	it.each([
		{ x: NaN, y: 0, zoom: 0.8 },
		{ x: 0, y: Infinity, zoom: 0.8 },
		{ x: 0, y: 0, zoom: NaN },
		{ x: 0, y: 0, zoom: 0.1 },
		{ x: 0, y: 0, zoom: 1 },
	])('keeps the last valid viewport when a new transform is invalid: %j', (invalid) => {
		const previous = { x: 10, y: 20, zoom: 0.8 };
		saveWorkflowViewport('wf', previous);
		saveWorkflowViewport('wf', invalid);
		expect(getWorkflowViewport('wf')).toEqual(previous);
	});

	it('ignores an empty workflow ID', () => {
		saveWorkflowViewport('', { x: 0, y: 0, zoom: 0.8 });
		clearWorkflowViewport('');
		expect(getWorkflowViewport('')).toBeNull();
		expect(localStorage.length).toBe(0);
	});

	it('handles storage read, write, and delete failures', () => {
		const unavailable = () => {
			throw new Error('Storage is unavailable');
		};
		vi.stubGlobal('localStorage', {
			getItem: unavailable,
			setItem: unavailable,
			removeItem: unavailable,
		});
		expect(getWorkflowViewport('wf')).toBeNull();
		expect(() => saveWorkflowViewport('wf', { x: 0, y: 0, zoom: 0.8 })).not.toThrow();
		expect(() => clearWorkflowViewport('wf')).not.toThrow();
	});

	it('handles an unavailable storage global', () => {
		vi.stubGlobal('localStorage', undefined);
		expect(getWorkflowViewport('wf')).toBeNull();
		expect(() => saveWorkflowViewport('wf', { x: 0, y: 0, zoom: 0.8 })).not.toThrow();
		expect(() => clearWorkflowViewport('wf')).not.toThrow();
	});
});
