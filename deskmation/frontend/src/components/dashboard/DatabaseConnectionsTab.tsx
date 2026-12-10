import { useEffect, useState } from 'react';
import { Database, Plus, Pencil, Trash2, Plug } from 'lucide-react';
import { t } from '../../i18n';
import { databaseDrivers, isDatabaseCredential } from '../../editor/databaseConnections';
import type { Credential, CredentialSummary } from '../../types/workflow';
import { CredentialsModal } from '../CredentialsModal';
import { Button } from '../ui/Button';

export function DatabaseConnectionsTab({ onChange }: { onChange?: () => void }) {
	const [connections, setConnections] = useState<CredentialSummary[]>([]);
	const [search, setSearch] = useState('');
	const [editing, setEditing] = useState<Credential>();
	const [open, setOpen] = useState(false);
	const [busy, setBusy] = useState('');
	const [message, setMessage] = useState('');
	const [failed, setFailed] = useState(false);
	const refresh = async () => {
		if (!window.go?.main?.App?.ListCredentials) return;
		setConnections(
			(await window.go.main.App.ListCredentials()).filter((connection) =>
				isDatabaseCredential(connection.type),
			),
		);
	};
	useEffect(() => {
		void refresh().catch(() => {
			setFailed(true);
			setMessage(t('databaseConnections.loadFailed'));
		});
	}, []);
	const act = async (id: string, action: () => Promise<void>) => {
		setBusy(id);
		setMessage('');
		setFailed(false);
		try {
			await action();
		} catch (error) {
			setFailed(true);
			setMessage(
				error instanceof Error
					? error.message
					: typeof error === 'string'
						? error
						: t('databaseConnections.loadFailed'),
			);
		} finally {
			setBusy('');
		}
	};
	const filtered = connections.filter((connection) =>
		`${connection.name} ${databaseDrivers.find((driver) => driver.type === connection.type)?.name}`
			.toLowerCase()
			.includes(search.toLowerCase()),
	);
	return (
		<section className="database-connections-page" aria-label={t('databaseConnections.title')}>
			<header className="database-connections-header">
				<div>
					<h1>
						<Database aria-hidden="true" />
						{t('databaseConnections.title')}
					</h1>
					<p className="form-help">{t('databaseConnections.description')}</p>
				</div>
				<Button
					size="sm"
					onClick={() => {
						setEditing(undefined);
						setOpen(true);
					}}
				>
					<Plus aria-hidden="true" />
					{t('databaseConnections.create')}
				</Button>
			</header>
			<label className="form-field">
				<span>{t('databaseConnections.search')}</span>
				<input
					className="form-input"
					value={search}
					onChange={(event) => setSearch(event.target.value)}
				/>
			</label>
			{message && (
				<p className={failed ? 'form-error' : 'form-help'} role={failed ? 'alert' : 'status'}>
					{message}
				</p>
			)}
			{!filtered.length ? (
				<div className="database-connections-empty">
					<Database aria-hidden="true" />
					<h2>{t('databaseConnections.empty')}</h2>
					<p className="form-help">{t('databaseConnections.emptyHelp')}</p>
				</div>
			) : (
				<div className="database-connection-list">
					{filtered.map((connection) => (
						<article className="database-connection-card" key={connection.id}>
							<div>
								<h2>{connection.name}</h2>
								<p className="form-help">
									{databaseDrivers.find((driver) => driver.type === connection.type)?.name}
								</p>
							</div>
							<div className="database-connection-actions">
								<Button
									size="sm"
									variant="secondary"
									loading={busy === `test:${connection.id}`}
									disabled={!!busy}
									onClick={() =>
										void act(`test:${connection.id}`, async () => {
											const credential = await window.go.main.App.GetCredential(connection.id);
											if (!window.go.main.App.TestDatabaseConnection)
												throw new Error(t('databaseConnections.nativeRequired'));
											await window.go.main.App.TestDatabaseConnection(credential);
											setMessage(t('databaseConnections.testSuccess'));
										})
									}
								>
									<Plug aria-hidden="true" />
									{t('databaseConnections.test')}
								</Button>
								<Button
									size="sm"
									variant="ghost"
									disabled={!!busy}
									onClick={() =>
										void act(connection.id, async () => {
											setEditing(await window.go.main.App.GetCredential(connection.id));
											setOpen(true);
										})
									}
								>
									<Pencil aria-hidden="true" />
									{t('databaseConnections.edit')}
								</Button>
								<Button
									size="sm"
									variant="ghost"
									disabled={!!busy}
									onClick={() => {
										if (confirm(t('databaseConnections.deleteConfirm', { name: connection.name })))
											void act(connection.id, async () => {
												await window.go.main.App.DeleteCredential(connection.id);
												await refresh();
												onChange?.();
											});
									}}
								>
									<Trash2 aria-hidden="true" />
									{t('databaseConnections.delete')}
								</Button>
							</div>
						</article>
					))}
				</div>
			)}
			<CredentialsModal
				databaseMode
				isOpen={open}
				initialCredential={editing}
				onClose={() => setOpen(false)}
				onSaved={() => {
					void refresh();
					onChange?.();
				}}
			/>
		</section>
	);
}
