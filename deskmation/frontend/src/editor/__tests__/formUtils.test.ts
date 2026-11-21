import { describe, expect, it } from 'vitest';
import { getDefaultParameters, isPropertyVisible, validateParameters } from '../formUtils';
import type { PropertyDefinition } from '../../types/workflow';

describe('Node form parameters', () => {
	it('uses defaults when checking show and hide rules', () => {
		const properties: PropertyDefinition[] = [{ name: 'method', displayName: 'Method', type: 'options', default: 'POST' }];
		const values = getDefaultParameters(properties);
		expect(isPropertyVisible({ name: 'body', displayName: 'Body', type: 'json', displayOptions: { show: { method: ['POST'] } } }, values)).toBe(true);
		expect(isPropertyVisible({ name: 'hidden', displayName: 'Hidden', type: 'string', displayOptions: { hide: { method: ['POST'] } } }, values)).toBe(false);
	});
	it('keeps legacy condition fields and unknown parameters', () => {
		const children: PropertyDefinition[] = [{ name: 'field', displayName: 'Field', type: 'string' }, { name: 'value', displayName: 'Value', type: 'string' }];
		const values = getDefaultParameters([{ name: 'conditions', displayName: 'Conditions', type: 'collection', properties: children }], { field: 'status', value: 'active', custom: true });
		expect(values.conditions).toEqual([{ field: 'status', value: 'active', custom: true }]);
		expect(values.custom).toBe(true);
	});
	it('reports invalid JSON and finite numeric ranges', () => {
		expect(validateParameters([{ name: 'body', displayName: 'Body', type: 'json' }, { name: 'count', displayName: 'Count', type: 'number', min: 0 }], { body: '{', count: Number.NaN })).toHaveLength(2);
	});
});
