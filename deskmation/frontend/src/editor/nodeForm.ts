import { t } from '../i18n';
import type { NodeDescriptor, PropertyDefinition, WorkflowNode } from '../types/workflow';
import { collectionRows, getDefaultParameters } from './formUtils';
import {
	databaseTypeForNode,
	databaseConnectionFields,
	useDatabaseConnection,
} from './databaseConnections';

interface Layout {
	main: string[];
	sections?: Record<string, string[]>;
	first?: string[];
}

const layouts: Record<string, Layout> = {
	'deskmation.compression': {
		main: ['operation', 'sourceMode', 'sourcePath', 'destinationPath', 'binaryProperty'],
	},
	'deskmation.crypto': {
		main: ['action', 'binaryData', 'value', 'binaryProperty', 'algorithm', 'secretKey'],
		sections: { outputOptions: ['encoding', 'outputField', 'keepInput'] },
	},
	'deskmation.dataTable': {
		main: ['operation', 'tableId', 'values'],
		sections: { rowSelection: ['rowId', 'filter'], queryOptions: ['limit'] },
	},
	'deskmation.dateTime': {
		main: [
			'action',
			'date',
			'secondDate',
			'operation',
			'amount',
			'unit',
			'part',
			'roundMode',
			'format',
			'customFormat',
		],
		sections: { options: ['inputFormat', 'timezone', 'outputField'] },
	},
	'deskmation.discord': {
		main: ['content'],
		sections: {
			appearance: ['username', 'avatarUrl', 'tts'],
			messageOptions: ['embeds', 'allowedMentions'],
			attachments: ['sendBinary', 'binaryProperty'],
		},
	},
	'deskmation.emailSend': {
		main: ['to', 'subject', 'bodyType', 'body', 'plainBody'],
		sections: {
			connection: ['host', 'port', 'user', 'password', 'tlsMode'],
			sender: ['from', 'replyTo'],
			recipients: ['cc', 'bcc'],
			attachments: ['attachments'],
		},
	},
	'deskmation.executeCommand': {
		main: ['command'],
		sections: { options: ['shell', 'cwd', 'timeout', 'continueOnError'] },
	},
	'deskmation.extractPdf': {
		main: ['sourceMode', 'binaryProperty', 'filePath'],
		sections: { pageRange: ['startPage', 'endPage'] },
	},
	'deskmation.fileSystem': {
		main: ['operation', 'filePath', 'destinationPath', 'content', 'binaryProperty'],
		sections: { processing: ['executeMode'] },
	},
	'deskmation.htmlExtract': {
		main: ['sourceMode', 'source', 'dataProperty', 'binaryProperty', 'extractionValues'],
	},
	'deskmation.httpRequest': {
		main: [],
		first: ['method', 'url'],
		sections: {
			queryParameters: ['queryParameters'],
			headers: ['headerParameters', 'headers'],
			requestBody: [
				'_bodyMode',
				'sendBody',
				'sendBinary',
				'bodyContentType',
				'body',
				'contentType',
				'uploadSource',
				'binaryFilePath',
				'inputBinaryField',
				'binaryUploadField',
			],
			responseOptions: ['responseFormat', 'itemsPath', 'outputBinaryField', 'errorOnStatus'],
			requestRetries: ['retryOnFail', 'maxRetries', 'retryDelayMs'],
			pagination: [
				'paginate',
				'paginationMode',
				'nextUrlPath',
				'paginationParameter',
				'paginationStart',
				'paginationStep',
				'cursorPath',
				'maxPages',
				'pageIntervalMs',
			],
			processing: ['executeMode', 'concurrency', 'batchSize', 'batchIntervalMs', 'timeoutMs'],
		},
	},
	'deskmation.itemLists': {
		main: [
			'operation',
			'fieldToSplitOut',
			'destinationField',
			'sortFields',
			'maxItems',
			'keep',
			'compareField',
			'summaryField',
			'aggregation',
		],
	},
	'deskmation.localFileTrigger': {
		main: ['folderPath', 'events'],
		sections: {
			filters: ['fileFilter', 'ignorePatterns'],
			watchOptions: ['recursive', 'maxDepth', 'debounceMs'],
		},
	},
	'deskmation.loop': { main: ['batchSize'] },
	'deskmation.merge': {
		main: ['mode', 'inputCount', 'field1', 'field2', 'joinMode', 'includeUnmatched', 'query'],
	},
	'deskmation.mysql': {
		main: ['operation', 'query', 'table', 'data', 'where', 'columns', 'limit', 'conflictColumns'],
		first: ['connectionMode'],
		sections: {
			connection: ['connectionString', 'host', 'port', 'database', 'user', 'password', 'tlsMode'],
			queryOptions: ['queryParameters', 'queryBatching', 'largeNumbersOutput'],
		},
	},
	'deskmation.postgres': {
		main: ['operation', 'query', 'table', 'data', 'where', 'columns', 'limit', 'conflictColumns'],
		first: ['connectionMode'],
		sections: {
			connection: ['connectionString', 'host', 'port', 'database', 'user', 'password', 'sslMode'],
			queryOptions: ['queryParameters', 'queryBatching', 'largeNumbersOutput'],
		},
	},
	'deskmation.respondToWebhook': {
		main: ['responseType', 'responseBody', 'responseText', 'binaryProperty'],
		sections: { responseOptions: ['responseCode', 'responseHeaders'] },
	},
	'deskmation.scheduleTrigger': {
		main: ['rule', 'cronExpression', 'weekday', '_scheduleTime', 'hour', 'minute'],
	},
	'deskmation.set': {
		main: ['mode', '_fieldEditor', 'fieldsList', 'assignments', 'fields'],
		sections: { inputFields: ['includeFields', 'excludeFields'] },
	},
	'deskmation.slack': {
		main: ['text'],
		sections: { messageOptions: ['blocks'], appearance: ['channel', 'username', 'iconEmoji'] },
	},
	'deskmation.spreadsheet': {
		main: [
			'operation',
			'sourceMode',
			'filePath',
			'binaryProperty',
			'_outputBinaryField',
			'fileFormat',
			'sheetName',
		],
		sections: { fileOptions: ['headerRow', 'delimiter', 'encoding', 'readAsString', 'range'] },
	},
	'deskmation.sqlite': {
		main: [
			'operation',
			'databasePath',
			'query',
			'table',
			'data',
			'where',
			'columns',
			'limit',
			'conflictColumns',
		],
		sections: { queryOptions: ['queryParameters', 'queryBatching', 'largeNumbersOutput'] },
	},
	'deskmation.stopAndError': { main: ['errorType', 'errorMessage', 'errorObject'] },
	'deskmation.switch': { main: ['rules'] },
	'deskmation.telegram': {
		main: ['operation', 'chatId', 'text', 'binaryProperty'],
		sections: {
			messageOptions: ['parseMode', 'disableNotification'],
			replyOptions: ['replyParameters', 'replyMarkup'],
		},
	},
	'deskmation.wait': { main: ['mode', 'amount', 'unit', 'dateTime', 'formTitle', 'formFields'] },
	'deskmation.webhookTrigger': {
		main: ['responseMode', 'responseType', 'responseBody', 'responseText', 'binaryProperty'],
		first: ['path', 'httpMethod', 'authentication', 'user', 'password', 'name', 'value'],
		sections: { responseOptions: ['responseCode', 'responseHeaders', 'rawBody'] },
	},
};

function sectionLabel(name: string): string {
	const labels: Record<string, string> = {
		options: t('propertyPanel.options'),
		connection: t('propertyPanel.connection'),
		rowSelection: t('propertyPanel.rowSelection'),
		inputFields: t('propertyPanel.inputFields'),
		queryOptions: t('propertyPanel.queryOptions'),
		outputOptions: t('propertyPanel.outputOptions'),
		appearance: t('propertyPanel.appearance'),
		messageOptions: t('propertyPanel.messageOptions'),
		attachments: t('propertyPanel.attachments'),
		sender: t('propertyPanel.sender'),
		recipients: t('propertyPanel.recipients'),
		processing: t('propertyPanel.processing'),
		pageRange: t('propertyPanel.pageRange'),
		queryParameters: t('propertyPanel.queryParameters'),
		headers: t('propertyPanel.headers'),
		requestBody: t('propertyPanel.requestBody'),
		responseOptions: t('propertyPanel.responseOptions'),
		requestRetries: t('propertyPanel.requestRetries'),
		pagination: t('propertyPanel.pagination'),
		filters: t('propertyPanel.filters'),
		watchOptions: t('propertyPanel.watchOptions'),
		replyOptions: t('propertyPanel.replyOptions'),
		fileOptions: t('propertyPanel.fileOptions'),
	};
	return labels[name] ?? t('propertyPanel.options');
}

function selector(name: string, label: string, options: [string, string][]): PropertyDefinition {
	return {
		name,
		displayName: label,
		type: 'options',
		noExpression: true,
		options: options.map(([value, name]) => ({ value, name })),
	};
}

export function getNodeForm(
	node: WorkflowNode,
	descriptor?: NodeDescriptor,
	authentication?: string,
) {
	const parameters = getDefaultParameters(descriptor?.properties ?? [], node.parameters);
	let properties = (descriptor?.properties ?? [])
		.filter((property) => property.type !== 'hidden')
		.map((property) => ({ ...property }));
	const supported = descriptor?.supportedCredentials ?? [];
	let credentialTypes = supported;
	const saved = supported.filter((type) => node.credentials?.[type]);
	const database = node.type === 'deskmation.mysql' || node.type === 'deskmation.postgres';
	if (database) {
		const dynamicURL =
			typeof parameters.connectionString === 'string' && parameters.connectionString.includes('{{');
		const mixed =
			saved.length > 0 &&
			(descriptor?.properties ?? []).some(
				(property) =>
					['host', 'port', 'database', 'user', 'password', 'sslMode', 'tlsMode'].includes(
						property.name,
					) &&
					node.parameters[property.name] !== undefined &&
					node.parameters[property.name] !== '' &&
					JSON.stringify(node.parameters[property.name]) !== JSON.stringify(property.default),
			);
		parameters.connectionMode ??=
			parameters.connectionString && !dynamicURL
				? 'url'
				: mixed || dynamicURL
					? 'combined'
					: saved.length
						? 'credential'
						: 'fields';
		const sources: [string, string][] = [
			['credential', t('propertyPanel.savedCredential')],
			['url', t('propertyPanel.connectionString')],
			['fields', t('propertyPanel.connectionFields')],
		];
		if (parameters.connectionMode === 'combined')
			sources.push(['combined', t('propertyPanel.savedConnectionSettings')]);
		properties.unshift(selector('connectionMode', t('propertyPanel.connectionSource'), sources));
		credentialTypes = ['credential', 'combined'].includes(String(parameters.connectionMode))
			? supported
			: [];
		properties = properties.filter((property) => {
			if (property.name === 'connectionString')
				return parameters.connectionMode === 'url' || parameters.connectionMode === 'combined';
			if (
				['host', 'port', 'database', 'user', 'password', 'sslMode', 'tlsMode'].includes(
					property.name,
				)
			)
				return parameters.connectionMode === 'fields' || parameters.connectionMode === 'combined';
			return true;
		});
		properties = properties.map((property) =>
			property.name === 'connectionString'
				? { ...property, required: parameters.connectionMode === 'url' }
				: property,
		);
		if (parameters.connectionMode === 'combined')
			properties = properties.map((property) =>
				[
					'connectionString',
					'host',
					'port',
					'database',
					'user',
					'password',
					'sslMode',
					'tlsMode',
				].includes(property.name)
					? { ...property, displayOptions: undefined }
					: property,
			);
	} else if (node.type === 'deskmation.webhookTrigger') {
		const type =
			parameters.authentication === 'basic'
				? 'httpBasicAuth'
				: parameters.authentication === 'header'
					? 'httpHeaderAuth'
					: '';
		credentialTypes = supported.filter((entry) => entry === type);
		if (type && node.credentials?.[type])
			properties = properties.filter(
				(property) => !['user', 'password', 'name', 'value'].includes(property.name),
			);
	} else {
		if (node.type === 'deskmation.httpRequest') {
			const auth = authentication ?? (saved.length > 1 ? 'multiple' : (saved[0] ?? ''));
			credentialTypes = auth === 'multiple' ? saved : supported.filter((type) => type === auth);
		}
		if (saved.length)
			properties = properties.filter(
				(property) =>
					!['host', 'port', 'database', 'user', 'password', 'botToken', 'webhookUrl'].includes(
						property.name,
					),
			);
	}
	if (node.type === 'deskmation.httpRequest') {
		const dynamicBody = [parameters.sendBody, parameters.sendBinary].some(
			(value) => typeof value === 'string' && value.includes('{{'),
		);
		parameters._bodyMode = dynamicBody
			? 'existing'
			: parameters.sendBinary === true
				? 'binary'
				: parameters.sendBody === true
					? parameters.bodyContentType
					: 'none';
		parameters.uploadSource ??= parameters.binaryFilePath ? 'path' : 'binary';
		if (!dynamicBody)
			properties = properties.filter(
				(property) => !['sendBody', 'sendBinary', 'bodyContentType'].includes(property.name),
			);
		if (
			['POST', 'PUT', 'PATCH'].includes(String(parameters.method)) ||
			parameters.sendBody === true ||
			parameters.sendBinary === true ||
			dynamicBody
		) {
			const choices: [string, string][] = [
				['none', t('propertyPanel.noBody')],
				['json', t('propertyPanel.jsonBody')],
				['raw', t('propertyPanel.textBody')],
				['form', t('propertyPanel.formBody')],
				['binary', t('propertyPanel.fileBody')],
			];
			if (dynamicBody) choices.push(['existing', t('propertyPanel.savedBodySettings')]);
			properties.push({
				...selector('_bodyMode', t('propertyPanel.bodyMode'), choices),
				default: 'none',
			});
			if (parameters._bodyMode === 'binary')
				properties.push(
					selector('uploadSource', t('propertyPanel.uploadSource'), [
						['binary', t('propertyPanel.binaryInput')],
						['path', t('propertyPanel.filePath')],
					]),
				);
		}
		properties = properties.filter((property) => {
			if (
				dynamicBody &&
				['body', 'contentType', 'binaryFilePath', 'inputBinaryField', 'binaryUploadField'].includes(
					property.name,
				)
			)
				return true;
			if (property.name === 'body')
				return ['json', 'raw', 'form'].includes(String(parameters._bodyMode));
			if (property.name === 'contentType') return parameters._bodyMode === 'raw';
			if (property.name === 'binaryFilePath')
				return parameters._bodyMode === 'binary' && parameters.uploadSource === 'path';
			if (property.name === 'inputBinaryField')
				return parameters._bodyMode === 'binary' && parameters.uploadSource === 'binary';
			if (property.name === 'binaryUploadField') return parameters._bodyMode === 'binary';
			if (property.name === 'batchSize') return parameters.executeMode === 'eachItem';
			if (property.name === 'batchIntervalMs')
				return parameters.executeMode === 'eachItem' && Number(parameters.batchSize) > 0;
			return true;
		});
		properties = properties.map((property) =>
			['body', 'contentType', 'binaryFilePath', 'inputBinaryField', 'binaryUploadField'].includes(
				property.name,
			)
				? { ...property, displayOptions: undefined }
				: property,
		);
	}
	if (
		node.type === 'deskmation.crypto' &&
		parameters.binaryData === true &&
		!['hash', 'hmac'].includes(String(parameters.action))
	)
		properties = properties.map((property) =>
			property.name === 'binaryData'
				? { ...property, displayOptions: undefined, description: t('propertyPanel.binaryHashOnly') }
				: property,
		);
	if (node.type === 'deskmation.merge') {
		properties = properties.map((property) =>
			property.name === 'inputCount' ? { ...property, min: 2, max: 8 } : property,
		);
		const dynamic =
			(parameters.joinMode === 'legacy' || !parameters.joinMode) &&
			typeof parameters.includeUnmatched === 'string' &&
			parameters.includeUnmatched.includes('{{');
		if (!dynamic)
			properties = properties.filter((property) => property.name !== 'includeUnmatched');
		if (!dynamic && (parameters.joinMode === 'legacy' || !parameters.joinMode))
			parameters.joinMode = parameters.includeUnmatched === true ? 'full' : 'inner';
		properties = properties.map((property) =>
			property.name === 'joinMode'
				? {
						...property,
						options: property.options?.filter((option) => dynamic || option.value !== 'legacy'),
					}
				: property,
		);
	}
	if (node.type === 'deskmation.itemLists') {
		properties = properties.filter(
			(property) => !['sortField', 'sortOrder'].includes(property.name),
		);
		if (!collectionRows(parameters.sortFields).length)
			parameters.sortFields = [
				{ field: parameters.sortField ?? 'id', order: parameters.sortOrder ?? 'asc' },
			];
	}
	if (node.type === 'deskmation.set') {
		const editors = [
			collectionRows(parameters.fieldsList).length > 0,
			collectionRows(parameters.assignments).length > 0,
			Boolean(parameters.fields),
		].filter(Boolean).length;
		parameters._fieldEditor =
			parameters.fieldEditor ??
			(editors > 1 || collectionRows(parameters.fieldsList).length
				? 'combined'
				: parameters.fields
					? 'json'
					: 'manual');
		const options: [string, string][] = [
			['manual', t('propertyPanel.manualFields')],
			['json', t('propertyPanel.jsonFields')],
		];
		if (parameters._fieldEditor === 'combined')
			options.push(['combined', t('propertyPanel.combinedFields')]);
		properties.push(selector('_fieldEditor', t('propertyPanel.fieldEditor'), options));
		properties = properties.filter((property) => {
			if (property.name === 'assignments') return parameters._fieldEditor !== 'json';
			if (property.name === 'fields') return parameters._fieldEditor !== 'manual';
			if (property.name === 'fieldsList') return parameters._fieldEditor === 'combined';
			return true;
		});
		properties = properties.map((property) =>
			property.name === 'assignments'
				? { ...property, displayName: t('propertyPanel.manualFields') }
				: property.name === 'fields'
					? { ...property, type: 'json', displayName: t('propertyPanel.jsonFields') }
					: property.name === 'fieldsList'
						? { ...property, displayName: t('propertyPanel.savedFields') }
						: property,
		);
	}
	if (node.type === 'deskmation.emailSend') {
		properties = properties.filter(
			(property) => !['secure', 'attachmentPath', 'binaryProperties'].includes(property.name),
		);
		if (parameters.secure === true && parameters.tlsMode === 'auto') parameters.tlsMode = 'tls';
		if (!Object.hasOwn(node.parameters, 'attachments')) {
			parameters.attachments = [
				...(parameters.attachmentPath
					? [{ source: 'path', filePath: parameters.attachmentPath }]
					: []),
				...(typeof parameters.binaryProperties === 'string'
					? parameters.binaryProperties
							.split(',')
							.map((field) => field.trim())
							.filter(Boolean)
							.map((binaryProperty) => ({ source: 'binary', binaryProperty }))
					: []),
			];
		}
	}
	if (node.type === 'deskmation.switch')
		properties = properties.filter((property) => property.name !== 'mode');
	if (node.type === 'deskmation.telegram')
		properties = properties.map((property) =>
			property.name === 'text'
				? {
						...property,
						required: parameters.operation === 'sendMessage',
						displayName:
							parameters.operation === 'sendMessage'
								? property.displayName
								: t('propertyPanel.caption'),
					}
				: property,
		);
	if (node.type === 'deskmation.dateTime' && parameters.action === 'roundDate')
		properties = properties.map((property) =>
			property.name === 'unit'
				? {
						...property,
						options: property.options?.filter((option) =>
							['seconds', 'minutes', 'hours', 'days'].includes(String(option.value)),
						),
					}
				: property,
		);
	if (
		node.type === 'deskmation.spreadsheet' &&
		parameters.operation === 'writeToFile' &&
		parameters.sourceMode === 'binary'
	) {
		if (parameters.fileFormat === 'auto') parameters.fileFormat = 'xlsx';
		properties = properties.map((property) =>
			property.name === 'fileFormat'
				? { ...property, options: property.options?.filter((option) => option.value !== 'auto') }
				: property,
		);
		properties.push({
			name: '_outputBinaryField',
			displayName: t('propertyPanel.outputBinaryField'),
			type: 'notice',
		});
		parameters._outputBinaryField = 'data';
	}
	if (node.type === 'deskmation.scheduleTrigger') {
		properties = properties.map((property) =>
			property.name === 'weekday'
				? {
						...property,
						type: 'options',
						options: [
							t('propertyPanel.sunday'),
							t('propertyPanel.monday'),
							t('propertyPanel.tuesday'),
							t('propertyPanel.wednesday'),
							t('propertyPanel.thursday'),
							t('propertyPanel.friday'),
							t('propertyPanel.saturday'),
						].map((name, value) => ({ name, value })),
					}
				: property,
		);
		if (typeof parameters.hour === 'number' && typeof parameters.minute === 'number') {
			properties = properties.filter((property) => !['hour', 'minute'].includes(property.name));
			properties.push({
				name: '_scheduleTime',
				displayName: t('propertyPanel.time'),
				type: 'time',
				noExpression: true,
				displayOptions: { show: { rule: ['everyDay', 'everyWeek'] } },
			});
			parameters._scheduleTime = `${String(parameters.hour).padStart(2, '0')}:${String(parameters.minute).padStart(2, '0')}`;
		}
	}
	const layout = layouts[node.type];
	const first = layout?.first ?? [];
	const sections = layout?.sections ?? {};
	const order = [...first, ...(layout?.main ?? []), ...Object.values(sections).flat()];
	properties = properties.map((property) => {
		const section = Object.entries(sections).find(([, names]) =>
			names.includes(property.name),
		)?.[0];
		const optional =
			layout && !layout.main.includes(property.name) && !first.includes(property.name);
		const nested = property.name === 'conditions' || property.name === 'rules';
		return {
			...property,
			section: section ? sectionLabel(section) : optional ? sectionLabel('options') : undefined,
			row:
				['amount', 'unit'].includes(property.name) &&
				['deskmation.wait', 'deskmation.dateTime'].includes(node.type)
					? 'duration'
					: ['startPage', 'endPage'].includes(property.name)
						? 'pages'
						: undefined,
			properties: nested
				? property.properties?.map((child) =>
						['type', 'ignoreCase'].includes(child.name)
							? { ...child, section: sectionLabel('options') }
							: child,
					)
				: property.properties,
		};
	});
	properties.sort((a, b) => {
		const rank = (name: string) => (order.includes(name) ? order.indexOf(name) : order.length);
		return rank(a.name) - rank(b.name);
	});
	const databaseType = databaseTypeForNode(node.type);
	const explicit = node.parameters.connectionMode;
	const inline = (descriptor?.properties ?? []).some(
		(property) =>
			databaseConnectionFields.includes(property.name) &&
			node.parameters[property.name] !== undefined &&
			node.parameters[property.name] !== '' &&
			JSON.stringify(node.parameters[property.name]) !== JSON.stringify(property.default),
	);
	const legacyConnection =
		!!databaseType &&
		explicit !== 'credential' &&
		(explicit === 'fields' || explicit === 'url' || inline || !node.credentials?.[databaseType]);
	if (databaseType) {
		credentialTypes = [databaseType];
		properties = properties.filter(
			(property) =>
				property.name !== 'connectionMode' &&
				(legacyConnection || !databaseConnectionFields.includes(property.name)),
		);
		properties = properties.map((property) =>
			databaseConnectionFields.includes(property.name)
				? { ...property, section: t('databaseConnections.savedNodeSettings') }
				: property,
		);
	}
	return {
		properties,
		parameters,
		credentialTypes,
		beforeCredentials: properties.filter((property) => first.includes(property.name)),
		databaseType,
		legacyConnection,
		combined: parameters._fieldEditor === 'combined',
		combinedConnection: database && parameters.connectionMode === 'combined',
	};
}

export function updateNodeParameter(
	node: WorkflowNode,
	descriptor: NodeDescriptor | undefined,
	key: string,
	value: unknown,
): WorkflowNode {
	const parameters = getDefaultParameters(descriptor?.properties ?? [], node.parameters);
	if (key === '_bodyMode') {
		if (value === 'existing') return node;
		parameters.sendBody = ['json', 'raw', 'form'].includes(String(value));
		parameters.sendBinary = value === 'binary';
		if (parameters.sendBody) parameters.bodyContentType = value;
	} else if (key === '_fieldEditor') parameters.fieldEditor = value;
	else if (key === '_scheduleTime' && typeof value === 'string') {
		const [hour, minute] = value.split(':').map(Number);
		if (Number.isFinite(hour) && Number.isFinite(minute)) {
			parameters.hour = hour;
			parameters.minute = minute;
		}
	} else if (key === 'connectionMode' && value === 'combined') delete parameters.connectionMode;
	else parameters[key] = value;
	if (
		node.type === 'deskmation.crypto' &&
		key === 'action' &&
		['base64Encode', 'base64Decode'].includes(String(value))
	)
		parameters.binaryData = false;
	if (node.type === 'deskmation.emailSend' && key === 'tlsMode') parameters.secure = false;
	if (
		node.type === 'deskmation.spreadsheet' &&
		['operation', 'sourceMode'].includes(key) &&
		parameters.operation === 'writeToFile' &&
		parameters.sourceMode === 'binary' &&
		parameters.fileFormat === 'auto'
	)
		parameters.fileFormat = 'xlsx';
	const updated = { ...node, parameters };
	const databaseType = databaseTypeForNode(node.type);
	return databaseType && parameters.connectionMode === 'credential'
		? useDatabaseConnection(updated, node.credentials?.[databaseType] ?? '')
		: updated;
}
