import { describe, expect, it } from 'vitest';
import catalog from '../../generated/nodeCatalog.json';
import { getDataFields } from '../dataFields';
import { isNodeDescriptor } from '../nodePorts';
import {
	getDefaultParameters,
	getParameterIssues,
	isPropertyVisible,
	validateParameters,
} from '../formUtils';

const candidates: unknown[] = catalog;
const descriptors = candidates.filter(isNodeDescriptor);

describe('Node configuration', () => {
	it('uses nested field paths and quotes keys with special characters', () => {
		const fields = getDataFields({
			user: { profile: { email: 'example@example.com' } },
			rows: [{ 'full name': 'Example' }],
			'a"b': null,
		});
		expect(fields.map((field) => field.path)).toEqual([
			'$json.user',
			'$json.user.profile',
			'$json.user.profile.email',
			'$json.rows',
			'$json.rows[0]["full name"]',
			'$json["a\\"b"]',
		]);
	});
	it('keeps the invalid row path and the existing credential validation contract', () => {
		const properties = [
			{
				name: 'assignments',
				displayName: 'Fields',
				type: 'collection',
				properties: [{ name: 'name', displayName: 'Name', type: 'string', required: true }],
			},
		];
		expect(getParameterIssues(properties, { assignments: [{ name: '' }] })).toEqual([
			{ path: 'assignments.0.name', message: 'Name is required' },
		]);
		expect(validateParameters(properties, { assignments: [{ name: '' }] })).toEqual([
			'Name is required',
		]);
	});
	it('shows pagination controls only for the enabled mode and preserves hidden values', () => {
		const properties =
			descriptors.find((node) => node.type === 'deskmation.httpRequest')?.properties ?? [];
		const saved = { custom: 'keep', paginationStart: 7, cursorPath: 'saved.cursor' };
		const values = getDefaultParameters(properties, saved);
		const shown = (parameters: Record<string, unknown>) =>
			properties
				.filter((property) => isPropertyVisible(property, parameters))
				.map((property) => property.name);
		expect(shown(values)).not.toContain('paginationMode');
		expect(shown({ ...values, paginate: true, paginationMode: 'cursor' })).toContain('cursorPath');
		expect(shown({ ...values, paginate: true, paginationMode: 'cursor' })).not.toContain(
			'paginationStart',
		);
		expect(shown({ ...values, paginate: true, paginationMode: 'offset' })).toContain(
			'paginationStep',
		);
		expect(shown({ ...values, paginate: true, paginationMode: 'offset' })).not.toContain(
			'cursorPath',
		);
		expect(values).toMatchObject(saved);
		expect(
			shown({ ...values, method: 'GET', sendBody: true, bodyContentType: 'raw' }),
		).not.toContain('contentType');
	});
});
