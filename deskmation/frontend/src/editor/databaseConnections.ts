import { t, localizeCredential } from '../i18n';
import credentialTypes from '../generated/credentialTypes.json';
import type { Credential, PropertyDefinition, WorkflowNode } from '../types/workflow';

export const databaseDrivers = [
	{ type: 'postgresAuth', nodeType: 'deskmation.postgres', name: 'PostgreSQL' },
	{ type: 'mysqlAuth', nodeType: 'deskmation.mysql', name: 'MySQL' },
	{ type: 'sqliteConnection', nodeType: 'deskmation.sqlite', name: 'SQLite' },
];

export const databaseConnectionFields = [
	'connectionString',
	'host',
	'port',
	'database',
	'user',
	'password',
	'sslMode',
	'tlsMode',
	'databasePath',
];

export function isDatabaseCredential(type: string) {
	return databaseDrivers.some((driver) => driver.type === type);
}

export function databaseTypeForNode(type: string) {
	return databaseDrivers.find((driver) => driver.nodeType === type)?.type;
}

export function createDatabaseConnection(type: string): Credential {
	const driver = databaseDrivers.find((driver) => driver.type === type);
	return {
		id: `db_${crypto.randomUUID()}`,
		type,
		name: t('databaseConnections.defaultName', { type: driver?.name ?? type }),
		data:
			type === 'postgresAuth'
				? { database: 'postgres', user: 'postgres' }
				: type === 'mysqlAuth'
					? { user: 'root' }
					: {},
	};
}

export function databaseConnectionProperties(
	credential: Credential,
	useURL: boolean,
): PropertyDefinition[] {
	if (useURL)
		return [
			{
				name: 'connectionString',
				displayName: t('databaseConnections.connectionString'),
				type: 'password',
				required: true,
				placeholder:
					credential.type === 'mysqlAuth'
						? 'user:password@tcp(localhost:3306)/database'
						: 'postgres://user:password@localhost:5432/database',
			},
		];
	const fields =
		credentialTypes.map(localizeCredential).find((type) => type.type === credential.type)
			?.properties ?? [];
	return fields.map((field) => ({
		...field,
		noExpression: true,
		row: ['host', 'port'].includes(field.name) ? 'address' : undefined,
		min: field.name === 'port' ? 1 : field.min,
		max: field.name === 'port' ? 65535 : field.max,
	}));
}

export function useDatabaseConnection(node: WorkflowNode, id: string): WorkflowNode {
	const type = databaseTypeForNode(node.type);
	if (!type) return node;
	const parameters: Record<string, unknown> = { ...node.parameters, connectionMode: 'credential' };
	for (const name of databaseConnectionFields)
		if (type === 'sqliteConnection' ? name === 'databasePath' : name !== 'databasePath')
			delete parameters[name];
	const credentials = { ...node.credentials };
	if (id) credentials[type] = id;
	else delete credentials[type];
	return { ...node, parameters, credentials };
}

export function selectDatabaseConnection(node: WorkflowNode, credential: Credential): WorkflowNode {
	return useDatabaseConnection(node, credential.id);
}
