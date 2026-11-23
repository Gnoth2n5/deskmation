import { describe, expect, it } from 'vitest';
import catalog from '../../generated/nodeCatalog.json';
import { getNodeForm, updateNodeParameter } from '../nodeForm';
import { getDefaultParameters, isPropertyVisible, validateParameters } from '../formUtils';
import { getNodeInputs, isNodeDescriptor } from '../nodePorts';
import type { WorkflowNode } from '../../types/workflow';

const candidates: unknown[] = catalog;
const descriptors = candidates.filter(isNodeDescriptor);
function setup(
	type: string,
	parameters: Record<string, unknown> = {},
	credentials: Record<string, string> = {},
) {
	const descriptor = descriptors.find((entry) => entry.type === type);
	if (!descriptor) throw new Error(`Missing node: ${type}`);
	const node: WorkflowNode = {
		id: 'test',
		name: descriptor.name,
		type,
		typeVersion: 2,
		position: { x: 0, y: 0 },
		parameters,
		credentials,
	};
	return { descriptor, node, form: getNodeForm(node, descriptor) };
}
const visible = (form: ReturnType<typeof getNodeForm>) =>
	form.properties
		.filter((property) => isPropertyVisible(property, form.parameters))
		.map((property) => property.name);

describe('Node input layouts', () => {
	it('keeps the fallback fields of a saved connection expression visible', () => {
		const { form } = setup(
			'deskmation.postgres',
			{ connectionString: '{{ $json.url }}' },
			{ postgresAuth: 'saved' },
		);
		expect(form.combinedConnection).toBe(true);
		expect(visible(form)).toEqual(expect.arrayContaining(['connectionString', 'host']));
	});
	it('keeps mixed connection settings visible until a source is selected', () => {
		const { node, descriptor, form } = setup(
			'deskmation.postgres',
			{ host: 'saved.example' },
			{ postgresAuth: 'saved' },
		);
		expect(form.combinedConnection).toBe(true);
		expect(visible(form)).toContain('host');
		expect(
			updateNodeParameter(node, descriptor, 'query', 'SELECT 1').parameters,
		).not.toHaveProperty('connectionMode');
	});
	it('keeps a saved join expression available in its legacy mode', () => {
		const { form } = setup('deskmation.merge', {
			mode: 'fields',
			includeUnmatched: '{{ $json.keep }}',
		});
		expect(form.parameters.joinMode).toBe('legacy');
		expect(visible(form)).toContain('includeUnmatched');
	});
	it('shows an explicit format and one output field for binary spreadsheet writes', () => {
		const { form } = setup('deskmation.spreadsheet', {
			operation: 'writeToFile',
			sourceMode: 'binary',
		});
		expect(form.parameters.fileFormat).toBe('xlsx');
		expect(visible(form)).toContain('_outputBinaryField');
		expect(visible(form)).not.toContain('binaryProperty');
		expect(visible(form)).not.toContain('encoding');
		expect(
			form.properties
				.find((property) => property.name === 'fileFormat')
				?.options?.map((option) => option.value),
		).toEqual(['xlsx', 'csv']);
	});
	it('keeps an unrelated file path out of the attachment collection', () => {
		const { node, descriptor } = setup('deskmation.emailSend', {
			filePath: '/unrelated.txt',
			attachmentPath: '/saved.pdf',
		});
		const updated = updateNodeParameter(node, descriptor, 'subject', 'Updated');
		expect(updated.parameters).not.toHaveProperty('attachments');
		expect(getNodeForm(updated, descriptor).parameters.attachments).toEqual([
			{ source: 'path', filePath: '/saved.pdf' },
		]);
	});
	it('keeps saved dynamic body settings until the user selects a body type', () => {
		const { node, descriptor, form } = setup('deskmation.httpRequest', {
			method: 'POST',
			sendBody: '{{ $json.enabled }}',
			body: 'keep',
		});
		expect(form.parameters._bodyMode).toBe('existing');
		expect(visible(form)).toContain('sendBody');
		expect(
			updateNodeParameter(node, descriptor, 'url', 'https://example.com').parameters.sendBody,
		).toBe('{{ $json.enabled }}');
	});
	it('keeps saved data during an unrelated edit across every node', () => {
		for (const descriptor of descriptors) {
			const node: WorkflowNode = {
				id: 'test',
				name: descriptor.name,
				type: descriptor.type,
				typeVersion: 2,
				position: { x: 0, y: 0 },
				parameters: { custom: 'keep', fields: '{"saved":true}', cursorPath: 'saved.cursor' },
				credentials: { custom: 'keep' },
			};
			const updated = updateNodeParameter(node, descriptor, 'unrelated', 'changed');
			expect(updated.parameters).toMatchObject(node.parameters);
			expect(updated.credentials).toEqual(node.credentials);
			expect(Object.keys(updated.parameters).some((key) => key.startsWith('_'))).toBe(false);
		}
	});
	it('shows one HTTP body and one upload source while retaining inactive values', () => {
		const { node, descriptor, form } = setup('deskmation.httpRequest', {
			method: 'POST',
			sendBody: true,
			sendBinary: true,
			body: 'keep',
			binaryFilePath: '/saved.txt',
		});
		expect(visible(form)).toContain('_bodyMode');
		expect(visible(form)).not.toContain('body');
		expect(visible(form)).not.toContain('inputBinaryField');
		const updated = updateNodeParameter(node, descriptor, '_bodyMode', 'json');
		expect(updated.parameters).toMatchObject({
			sendBody: true,
			sendBinary: false,
			body: 'keep',
			bodyContentType: 'json',
			binaryFilePath: '/saved.txt',
		});
		expect(visible(getNodeForm(updated, descriptor))).toContain('body');
	});
	it('hides batch controls until processing items in batches', () => {
		expect(visible(setup('deskmation.httpRequest').form)).not.toContain('batchSize');
		expect(
			visible(setup('deskmation.httpRequest', { executeMode: 'eachItem', batchSize: 2 }).form),
		).toContain('batchIntervalMs');
	});
	it('selects the active database source without removing saved credentials', () => {
		const { node, descriptor, form } = setup(
			'deskmation.postgres',
			{ connectionString: 'postgres://localhost/saved' },
			{ postgresAuth: 'saved' },
		);
		expect(form.parameters.connectionMode).toBe('url');
		expect(form.credentialTypes).toEqual([]);
		expect(visible(form)).not.toContain('host');
		const updated = updateNodeParameter(node, descriptor, 'connectionMode', 'credential');
		expect(updated.credentials).toEqual(node.credentials);
		expect(updated.parameters.connectionString).toBe(node.parameters.connectionString);
		expect(getNodeForm(updated, descriptor).credentialTypes).toEqual(['postgresAuth']);
	});
	it('shows Webhook credentials only for the selected method', () => {
		expect(setup('deskmation.webhookTrigger').form.credentialTypes).toEqual([]);
		const { form } = setup(
			'deskmation.webhookTrigger',
			{ authentication: 'header' },
			{ httpHeaderAuth: 'saved', httpBasicAuth: 'inactive' },
		);
		expect(form.credentialTypes).toEqual(['httpHeaderAuth']);
		expect(visible(form)).not.toContain('value');
	});
	it('ignores invalid unused response fields during validation', () => {
		for (const type of ['deskmation.webhookTrigger', 'deskmation.respondToWebhook']) {
			const { form } = setup(type, {
				responseMode: 'custom',
				responseType: 'text',
				responseBody: '{invalid',
				responseText: 'hello',
			});
			expect(visible(form)).not.toContain('responseBody');
			expect(validateParameters(form.properties, form.parameters)).toEqual([]);
		}
	});
	it('exposes Round units and limits them to supported values', () => {
		const { form } = setup('deskmation.dateTime', { action: 'roundDate' });
		expect(visible(form)).toEqual(expect.arrayContaining(['unit', 'format', 'roundMode']));
		expect(
			form.properties
				.find((property) => property.name === 'unit')
				?.options?.map((option) => option.value),
		).toEqual(['seconds', 'minutes', 'hours', 'days']);
	});
	it('keeps Merge ports and fields consistent with the mode', () => {
		const { node, descriptor, form } = setup('deskmation.merge', {
			mode: 'fields',
			inputCount: 4,
			includeUnmatched: true,
		});
		expect(getNodeInputs(descriptor, node)).toHaveLength(2);
		expect(visible(form)).not.toContain('inputCount');
		expect(form.parameters.joinMode).toBe('full');
		expect(visible(setup('deskmation.merge').form)).not.toContain('joinMode');
	});
	it('uses one sort editor and keeps old scalar fields', () => {
		const { node, descriptor, form } = setup('deskmation.itemLists', {
			operation: 'sort',
			sortField: 'score',
			sortOrder: 'desc',
		});
		expect(form.parameters.sortFields).toEqual([{ field: 'score', order: 'desc' }]);
		expect(visible(form)).not.toContain('sortField');
		const updated = updateNodeParameter(node, descriptor, 'sortFields', [
			{ field: 'name', order: 'asc' },
		]);
		expect(updated.parameters.sortField).toBe('score');
	});
	it('preserves combined assignment editors until a mode is selected', () => {
		const { node, descriptor, form } = setup('deskmation.set', {
			fieldsList: [{ name: 'value', value: '1' }],
			assignments: [{ name: 'value', type: 'number', numberValue: 2 }],
			fields: '{"value":3}',
		});
		expect(form.combined).toBe(true);
		const updated = updateNodeParameter(node, descriptor, '_fieldEditor', 'manual');
		expect(updated.parameters.fields).toBe('{"value":3}');
		expect(visible(getNodeForm(updated, descriptor))).not.toContain('fields');
	});
	it('combines attachment sources without saving derived rows on unrelated edits', () => {
		const { node, descriptor, form } = setup('deskmation.emailSend', {
			attachmentPath: '/saved.pdf',
			binaryProperties: 'report, image',
			secure: true,
			tlsMode: 'auto',
		});
		expect(form.parameters.attachments).toEqual([
			{ source: 'path', filePath: '/saved.pdf' },
			{ source: 'binary', binaryProperty: 'report' },
			{ source: 'binary', binaryProperty: 'image' },
		]);
		expect(form.parameters.tlsMode).toBe('tls');
		expect(
			updateNodeParameter(node, descriptor, 'subject', 'Updated').parameters,
		).not.toHaveProperty('attachments');
		expect(visible(form)).not.toContain('secure');
	});
	it('converts a selected schedule time while preserving expression controls', () => {
		const { node, descriptor, form } = setup('deskmation.scheduleTrigger', {
			rule: 'everyDay',
			hour: 9,
			minute: 30,
		});
		expect(form.parameters._scheduleTime).toBe('09:30');
		expect(
			updateNodeParameter(node, descriptor, '_scheduleTime', '14:45').parameters,
		).toMatchObject({ hour: 14, minute: 45 });
		expect(
			visible(setup('deskmation.scheduleTrigger', { rule: 'everyDay', hour: '{{ 9 }}' }).form),
		).toContain('hour');
	});
	it('hides unary comparison values for all three condition nodes', () => {
		for (const type of ['deskmation.if', 'deskmation.filter', 'deskmation.switch']) {
			const { form } = setup(type);
			const children =
				form.properties.find((property) => ['conditions', 'rules'].includes(property.name))
					?.properties ?? [];
			const values = getDefaultParameters(children, { operation: 'exists' });
			expect(
				children
					.filter((property) => isPropertyVisible(property, values))
					.map((property) => property.name),
			).not.toContain('value');
		}
	});
});
