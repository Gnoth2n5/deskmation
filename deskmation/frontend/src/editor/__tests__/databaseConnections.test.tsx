// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { beforeEach, afterEach, it, expect, vi } from 'vitest';
import { DatabaseConnectionsTab } from '../../components/dashboard/DatabaseConnectionsTab';
import { CredentialsModal } from '../../components/CredentialsModal';
import { useDatabaseConnection } from '../databaseConnections';
import { getNodeForm } from '../nodeForm';
import type { Credential, WorkflowNode } from '../../types/workflow';

let root: Root;
let host: HTMLDivElement;
const saved = vi.fn(),
	tested = vi.fn(),
	changed = vi.fn();
const credential: Credential = {
	id: 'shared',
	name: 'Local database',
	type: 'sqliteConnection',
	data: { databasePath: '/test/data.db' },
};
function click(text: string) {
	const button = [...host.querySelectorAll('button')].find(
		(button) => button.textContent?.trim() === text,
	);
	if (!button) throw new Error(`Missing action ${text}`);
	button.click();
}
beforeEach(() => {
	vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
	saved.mockReset().mockResolvedValue(undefined);
	tested.mockReset().mockResolvedValue(undefined);
	changed.mockReset();
	Object.defineProperty(window, 'go', {
		configurable: true,
		value: {
			main: {
				App: {
					ListCredentials: async () => [{ ...credential, createdAt: '', updatedAt: '' }],
					GetCredential: async () => credential,
					SaveCredential: saved,
					TestDatabaseConnection: tested,
				},
			},
		},
	});
	host = document.createElement('div');
	document.body.append(host);
	root = createRoot(host);
});
afterEach(async () => {
	await act(async () => root.unmount());
	host.remove();
	vi.unstubAllGlobals();
});

it('opens the selected connection directly for editing and tests without saving', async () => {
	await act(async () => root.render(<DatabaseConnectionsTab onChange={changed} />));
	await act(async () => click('Edit connection'));
	expect(host.querySelector<HTMLInputElement>('#connection-name')?.value).toBe('Local database');
	expect(host.querySelector('[data-parameter-path="databasePath"]')).not.toBeNull();
	await act(async () => click('Test connection'));
	expect(tested).toHaveBeenCalledWith(credential);
	expect(saved).not.toHaveBeenCalled();
	await act(async () => click('Save connection'));
	expect(saved).toHaveBeenCalledWith(credential);
	expect(changed).toHaveBeenCalledOnce();
});

it('offers only the supported databases before a new connection form', async () => {
	await act(async () => root.render(<CredentialsModal databaseMode isOpen onClose={() => {}} />));
	expect(
		[...host.querySelectorAll('.database-driver-card')].map((button) => button.textContent),
	).toEqual(['PostgreSQL', 'MySQL', 'SQLite']);
	await act(async () => click('PostgreSQL'));
	expect(host.querySelector('[data-parameter-path="host"]')).not.toBeNull();
	expect(host.querySelector('[data-parameter-path="port"]')).not.toBeNull();
	expect(host.querySelector('[data-parameter-path="sslMode"]')).not.toBeNull();
	expect(host.textContent).not.toContain('SSH');
});

it('keeps connection settings and error feedback after a failed test', async () => {
	tested.mockRejectedValue(new Error('Connection failed'));
	await act(async () =>
		root.render(
			<CredentialsModal databaseMode isOpen initialCredential={credential} onClose={() => {}} />,
		),
	);
	await act(async () => click('Test connection'));
	expect(host.querySelector('[role="alert"]')?.textContent).toBe('Connection failed');
	expect(host.querySelector<HTMLInputElement>('#connection-name')?.value).toBe('Local database');
	expect(saved).not.toHaveBeenCalled();
});

it('removes node connection fields only after selecting a shared connection', () => {
	const node: WorkflowNode = {
		id: 'query',
		name: 'Query',
		type: 'deskmation.postgres',
		typeVersion: 1,
		position: { x: 0, y: 0 },
		parameters: {
			host: 'legacy.example',
			password: 'test-value',
			query: 'SELECT 1',
			custom: 'keep',
		},
	};
	const updated = useDatabaseConnection(node, 'shared');
	expect(updated.parameters).toEqual({
		connectionMode: 'credential',
		query: 'SELECT 1',
		custom: 'keep',
	});
	expect(updated.credentials?.postgresAuth).toBe('shared');
	expect(node.parameters.password).toBe('test-value');
	expect(getNodeForm(updated).properties.map((property) => property.name)).not.toContain('host');
});
