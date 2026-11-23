import { t } from '../../i18n';
import { Button } from '../ui/Button';
import React, { useState, useEffect } from 'react';
import {
	Settings as SettingsIcon,
	Power,
	Bell,
	Minimize2,
	Database,
	Radio,
	Check,
	Laptop,
} from 'lucide-react';
import { Workflow } from '../../types/workflow';
import { DataTables } from '../DataTables';

interface SettingsTabProps {
	workflows: Workflow[];
	onDatabaseConnections?: () => void;
}

export const SettingsTab: React.FC<SettingsTabProps> = ({ workflows, onDatabaseConnections }) => {
	const [cleanupMessage, setCleanupMessage] = useState('');
	const [autoStart, setAutoStart] = useState<boolean>(false);
	const [loading, setLoading] = useState<boolean>(false);
	const [notifSent, setNotifSent] = useState<boolean>(false);
	const [testingNotification, setTestingNotification] = useState(false);
	const [notificationError, setNotificationError] = useState('');
	const [tablesOpen, setTablesOpen] = useState(false);

	useEffect(() => {
		// @ts-ignore
		if (window.go?.main?.App?.IsAutoStartEnabled) {
			// @ts-ignore
			window.go.main.App.IsAutoStartEnabled().then((enabled: boolean) => {
				setAutoStart(!!enabled);
			});
		}
	}, []);

	const handleToggleAutoStart = async () => {
		setLoading(true);
		try {
			const nextVal = !autoStart;
			// @ts-ignore
			if (window.go?.main?.App?.SetAutoStart) {
				// @ts-ignore
				await window.go.main.App.SetAutoStart(nextVal);
				setAutoStart(nextVal);
			}
		} catch (err) {
			console.error('Failed to update autostart:', err);
		} finally {
			setLoading(false);
		}
	};

	const handleTestNotification = async () => {
		if (testingNotification) return;
		setTestingNotification(true);
		setNotifSent(false);
		setNotificationError('');
		try {
			if (!window.go?.main?.App?.Notify)
				throw new Error(t('settingsTab.notificationDesktopRequired'));
			await window.go.main.App.Notify(
				t('settingsTab.deskmationDesktop'),
				t('settingsTab.notificationSystemIsWorkingProperly'),
			);
			setNotifSent(true);
		} catch (error) {
			setNotificationError(
				error instanceof Error
					? error.message
					: typeof error === 'string'
						? error
						: t('settingsTab.notificationFailed'),
			);
		} finally {
			setTestingNotification(false);
		}
	};

	const handleHideWindow = () => {
		// @ts-ignore
		if (window.go?.main?.App?.HideWindow) {
			// @ts-ignore
			window.go.main.App.HideWindow();
		}
	};

	const handleQuitApp = () => {
		if (confirm(t('settingsTab.areYouSureYouWantToCompletelyExitDeskmation'))) {
			// @ts-ignore
			if (window.go?.main?.App?.QuitApp) {
				// @ts-ignore
				window.go.main.App.QuitApp();
			}
		}
	};

	const handleExportAll = () => {
		const dataStr =
			'data:text/json;charset=utf-8,' + encodeURIComponent(JSON.stringify(workflows, null, 2));
		const downloadAnchor = document.createElement('a');
		downloadAnchor.setAttribute('href', dataStr);
		downloadAnchor.setAttribute(
			'download',
			`deskmation_all_workflows_${new Date().toISOString().slice(0, 10)}.json`,
		);
		document.body.appendChild(downloadAnchor);
		downloadAnchor.click();
		downloadAnchor.remove();
	};

	return (
		<div
			role="region"
			aria-label={t('settingsTab.applicationSettings')}
			tabIndex={0}
			className="flex-1 flex flex-col h-full min-h-0 overflow-y-auto custom-scrollbar px-8 py-6"
		>
			{/* Header */}
			<div className="flex items-center justify-between pb-6 border-b border-slate-800/80">
				<div>
					<h1 className="text-2xl font-bold tracking-tight text-white flex items-center gap-2.5">
						<SettingsIcon className="w-6 h-6 text-slate-400" />
						<span>{t('settingsTab.settingsSystem')}</span>
					</h1>
					<p className="text-xs text-slate-400 mt-1">
						{t('settingsTab.configureSystemAutostartBackgroundTriggerServerAndStorageBackups')}
					</p>
				</div>
			</div>

			<div className="max-w-3xl space-y-6 my-6">
				{onDatabaseConnections && (
					<section className="database-settings-link">
						<div>
							<h2>{t('databaseConnections.title')}</h2>
							<p className="form-help">{t('databaseConnections.description')}</p>
						</div>
						<Button size="sm" variant="secondary" onClick={onDatabaseConnections}>
							{t('databaseConnections.settings')}
						</Button>
					</section>
				)}
				{/* Card: Autostart & Lifecycle */}
				<div className="bg-slate-900/40 border border-slate-800/80 rounded-xl p-5">
					<div className="flex items-center justify-between">
						<div className="flex items-start gap-3">
							<div className="w-9 h-9 rounded-lg bg-indigo-500/10 flex items-center justify-center text-indigo-400 flex-shrink-0 mt-0.5">
								<Laptop className="w-5 h-5" />
							</div>
							<div>
								<h3 className="text-sm font-semibold text-white">
									{t('settingsTab.startWithWindows')}
								</h3>
								<p className="text-xs text-slate-400 mt-0.5">
									{t('settingsTab.automaticallyStartDeskmationInTheSystemTrayWhenLogging')}
								</p>
							</div>
						</div>

						<Button
							variant="ghost"
							size="sm"
							role="switch"
							aria-label={t('settingsTab.startWithWindows2')}
							aria-checked={autoStart}
							loading={loading}
							onClick={handleToggleAutoStart}
							disabled={loading}
						>
							<span
								aria-hidden="true"
								className={`relative inline-flex h-6 w-11 items-center rounded-full transition-colors cursor-pointer border ${
									autoStart ? 'bg-indigo-600 border-indigo-500' : 'bg-slate-800 border-slate-700'
								}`}
							>
								<span
									className={`inline-block h-4 w-4 transform rounded-full bg-white transition-transform ${
										autoStart ? 'translate-x-6' : 'translate-x-1'
									}`}
								/>
							</span>
						</Button>
					</div>
				</div>

				{/* Card: Local Webhook Trigger Server */}
				<div className="bg-slate-900/40 border border-slate-800/80 rounded-xl p-5 space-y-3">
					<div className="flex items-center gap-3">
						<div className="w-9 h-9 rounded-lg bg-emerald-500/10 flex items-center justify-center text-emerald-400 flex-shrink-0">
							<Radio className="w-5 h-5" />
						</div>
						<div>
							<h3 className="text-sm font-semibold text-white">
								{t('settingsTab.localWebhookServer')}
							</h3>
							<p className="text-xs text-slate-400 mt-0.5">
								{t('settingsTab.embeddedHttpDaemonListeningForIncomingTriggers')}
							</p>
						</div>
					</div>

					<div className="bg-slate-950/80 border border-slate-800 rounded-lg p-3 space-y-2 text-xs font-mono">
						<div className="flex items-center justify-between text-slate-300">
							<span className="text-slate-500">{t('settingsTab.port')}</span>
							<span className="text-emerald-400 font-bold">{t('settingsTab.5679Active')}</span>
						</div>
						<div className="flex items-center justify-between text-slate-300">
							<span className="text-slate-500">{t('settingsTab.productionUrl')}</span>
							<span className="text-sky-300">{t('settingsTab.httpLocalhost5679WebhookPath')}</span>
						</div>
						<div className="flex items-center justify-between text-slate-300">
							<span className="text-slate-500">{t('settingsTab.testUrl')}</span>
							<span className="text-sky-300">
								{t('settingsTab.httpLocalhost5679WebhookTestPath')}
							</span>
						</div>
					</div>
				</div>

				{/* Card: Desktop Notifications */}
				<div className="bg-slate-900/40 border border-slate-800/80 rounded-xl p-5">
					<div className="flex items-center justify-between">
						<div className="flex items-start gap-3">
							<div className="w-9 h-9 rounded-lg bg-sky-500/10 flex items-center justify-center text-sky-400 flex-shrink-0 mt-0.5">
								<Bell className="w-5 h-5" />
							</div>
							<div>
								<h3 className="text-sm font-semibold text-white">
									{t('settingsTab.osDesktopNotifications')}
								</h3>
								<p className="text-xs text-slate-400 mt-0.5">
									{t('settingsTab.sendsNativeOsToastsWhenScheduledWorkflowsSucceedOr')}
								</p>
							</div>
						</div>

						<Button
							variant="secondary"
							size="sm"
							loading={testingNotification}
							disabled={testingNotification}
							onClick={() => void handleTestNotification()}
						>
							{notifSent ? (
								<Check className="w-3.5 h-3.5 text-emerald-400" />
							) : (
								<Bell className="w-3.5 h-3.5" />
							)}
							<span>{t('settingsTab.testNotification')}</span>
						</Button>
					</div>
					{notificationError && (
						<p role="alert" className="form-error">
							{notificationError}
						</p>
					)}
					{notifSent && (
						<p role="status" className="form-help">
							{t('settingsTab.notificationSentHelp')}
						</p>
					)}
				</div>

				{/* Card: Data & Backups */}
				<div className="bg-slate-900/40 border border-slate-800/80 rounded-xl p-5 space-y-3">
					<div className="flex items-center justify-between">
						<div className="flex items-start gap-3">
							<div className="w-9 h-9 rounded-lg bg-purple-500/10 flex items-center justify-center text-purple-400 flex-shrink-0 mt-0.5">
								<Database className="w-5 h-5" />
							</div>
							<div>
								<h3 className="text-sm font-semibold text-white">
									{t('settingsTab.databaseBackup')}
								</h3>
								<p className="text-xs text-slate-400 mt-0.5">
									{t('settingsTab.workflowsAndExecutionLogsAreStoredLocallyInSqlite')}
								</p>
							</div>
						</div>

						<Button variant="secondary" size="sm" onClick={handleExportAll}>
							<span>
								{t('settingsTab.exportAll')}
								{workflows.length})
							</span>
						</Button>
					</div>
				</div>

				{/* System Actions */}
				<div className="flex items-center justify-between pt-4 border-t border-slate-800">
					<Button variant="secondary" size="sm" onClick={handleHideWindow}>
						<Minimize2 className="w-3.5 h-3.5 text-sky-400" />
						<span>{t('settingsTab.minimizeToSystemTray')}</span>
					</Button>

					<Button variant="danger" size="sm" onClick={handleQuitApp}>
						<Power className="w-3.5 h-3.5" />
						<span>{t('settingsTab.quitDeskmation')}</span>
					</Button>
				</div>
			</div>
			<section className="data-tables">
				<h2>{t('binary.retention')}</h2>
				<p>{t('binary.retentionHelp')}</p>
				<Button
					onClick={async () => {
						try {
							const count = await window.go.main.App.CleanupBinaryFiles(7);
							setCleanupMessage(t('binary.removed', { count }));
						} catch {
							setCleanupMessage(t('binary.cleanupFailed'));
						}
					}}
				>
					{t('binary.cleanup')}
				</Button>
				<p role="status">{cleanupMessage}</p>
			</section>
			{window.go?.main?.App?.ListDataTables && (
				<section className="data-tables">
					<h2>{t('tables.title')}</h2>
					<p>{t('tables.optionalHelp')}</p>
					<details
						className="form-section"
						open={tablesOpen}
						onToggle={(event) => setTablesOpen(event.currentTarget.open)}
					>
						<summary>{t('tables.manage')}</summary>
						<p className="form-help">{t('tables.exampleHelp')}</p>
						{tablesOpen && <DataTables />}
					</details>
				</section>
			)}
		</div>
	);
};
