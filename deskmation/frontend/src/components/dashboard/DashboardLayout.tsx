import { t } from '../../i18n';
import { Button } from '../ui/Button';
import React from 'react';
import {
	Workflow as WorkflowIcon,
	Activity,
	Key,
	Settings,
	Minimize2,
	Radio,
	Power,
	Database,
} from 'lucide-react';
import { DashboardTab, Workflow } from '../../types/workflow';
import { WorkflowsTab } from './WorkflowsTab';
import { ExecutionsTab } from './ExecutionsTab';
import { CredentialsTab } from './CredentialsTab';
import { SettingsTab } from './SettingsTab';
import { DatabaseConnectionsTab } from './DatabaseConnectionsTab';

interface DashboardLayoutProps {
	onConnectionsChange?: () => void;
	onLoadExecution?: (id: string) => Promise<void>;
	activeTab: DashboardTab;
	onTabChange: (tab: DashboardTab) => void;
	workflows: Workflow[];
	onOpenWorkflow: (workflow: Workflow) => void;
	onCreateWorkflow: () => void;
	onDeleteWorkflow: (id: string) => void;
	onDuplicateWorkflow: (workflow: Workflow) => void;
	onToggleActive: (workflow: Workflow) => void;
	onImportWorkflow: (jsonText: string) => void;
	onExportWorkflow: (workflow: Workflow) => void;
	onOpenWorkflowById: (workflowId: string) => void;
}

export const DashboardLayout: React.FC<DashboardLayoutProps> = ({
	onConnectionsChange,
	onLoadExecution,
	activeTab,
	onTabChange,
	workflows,
	onOpenWorkflow,
	onCreateWorkflow,
	onDeleteWorkflow,
	onDuplicateWorkflow,
	onToggleActive,
	onImportWorkflow,
	onExportWorkflow,
	onOpenWorkflowById,
}) => {
	const activeCount = workflows.filter((w) => w.active).length;

	const handleMinimize = () => {
		// @ts-ignore
		if (window.go?.main?.App?.HideWindow) {
			// @ts-ignore
			window.go.main.App.HideWindow();
		}
	};

	const handleQuit = () => {
		if (confirm(t('dashboardLayout.areYouSureYouWantToQuitDeskmation'))) {
			// @ts-ignore
			if (window.go?.main?.App?.QuitApp) {
				// @ts-ignore
				window.go.main.App.QuitApp();
			}
		}
	};

	return (
		<div className="flex w-screen h-screen bg-slate-950 text-slate-100 overflow-hidden font-sans select-none">
			{/* Left Navigation Sidebar (n8n Style) */}
			<aside className="w-60 border-r border-slate-800/80 bg-slate-950 flex flex-col justify-between flex-shrink-0">
				<div>
					{/* Brand Header */}
					<div className="h-16 px-5 border-b border-slate-800/80 flex items-center gap-3">
						<div className="w-8 h-8 rounded-lg bg-indigo-600 flex items-center justify-center text-white shadow-sm shadow-indigo-500/30 flex-shrink-0">
							<WorkflowIcon className="w-5 h-5" />
						</div>
						<div>
							<div className="font-bold tracking-tight text-white text-base leading-tight">
								{t('dashboardLayout.deskmation')}
							</div>
							<div className="text-[10px] text-slate-400 font-medium">
								{t('dashboardLayout.desktopAutomation')}
							</div>
						</div>
					</div>

					{/* Navigation Links */}
					<nav className="p-3 space-y-1">
						<Button
							variant={activeTab === 'workflows' ? 'primary' : 'ghost'}
							size="md"
							className="w-full justify-between"
							aria-current={activeTab === 'workflows' ? 'page' : undefined}
							onClick={() => onTabChange('workflows')}
						>
							<div className="flex items-center gap-3">
								<WorkflowIcon className="w-4 h-4" />
								<span>{t('dashboardLayout.workflows')}</span>
							</div>
							<span
								className={`px-2 py-0.5 rounded-full text-[10px] font-semibold ${
									activeTab === 'workflows'
										? 'bg-indigo-700 text-indigo-100'
										: 'bg-slate-800 text-slate-400'
								}`}
							>
								{workflows.length}
							</span>
						</Button>

						<Button
							variant={activeTab === 'executions' ? 'primary' : 'ghost'}
							size="md"
							className="w-full justify-between"
							aria-current={activeTab === 'executions' ? 'page' : undefined}
							onClick={() => onTabChange('executions')}
						>
							<div className="flex items-center gap-3">
								<Activity className="w-4 h-4" />
								<span>{t('dashboardLayout.executions')}</span>
							</div>
							{activeCount > 0 && (
								<span className="w-2 h-2 rounded-full bg-emerald-400 shadow-[0_0_8px_#34d399]" />
							)}
						</Button>

						<Button
							variant={activeTab === 'credentials' ? 'primary' : 'ghost'}
							size="md"
							className="w-full justify-start"
							aria-current={activeTab === 'credentials' ? 'page' : undefined}
							onClick={() => onTabChange('credentials')}
						>
							<Key className="w-4 h-4" />
							<span>{t('dashboardLayout.credentials')}</span>
						</Button>

						<Button
							variant={activeTab === 'settings' ? 'primary' : 'ghost'}
							size="md"
							className="w-full justify-start"
							aria-current={activeTab === 'settings' ? 'page' : undefined}
							onClick={() => onTabChange('settings')}
						>
							<Settings className="w-4 h-4" />
							<span>{t('generic.settings')}</span>
						</Button>
						<Button
							variant={activeTab === 'databases' ? 'primary' : 'ghost'}
							size="md"
							className="w-full justify-start"
							aria-current={activeTab === 'databases' ? 'page' : undefined}
							onClick={() => onTabChange('databases')}
						>
							<Database className="w-4 h-4" />
							<span>{t('databaseConnections.title')}</span>
						</Button>
					</nav>
				</div>

				{/* Bottom Status Panel */}
				<div className="p-3 border-t border-slate-800/80 space-y-2">
					{/* Daemon Status */}
					<div className="p-2.5 rounded-xl bg-slate-900/60 border border-slate-800/80 text-[11px] space-y-1.5">
						<div className="flex items-center justify-between">
							<span className="text-slate-400 font-medium flex items-center gap-1.5">
								<Radio className="w-3.5 h-3.5 text-emerald-400" />
								<span>{t('dashboardLayout.webhookEngine')}</span>
							</span>
							<span className="text-emerald-400 font-mono text-[10px] font-bold">:5679</span>
						</div>
						<div className="flex items-center justify-between text-slate-500 text-[10px]">
							<span>{t('dashboardLayout.activeTriggers')}</span>
							<span className="text-slate-300 font-semibold">
								{activeCount}
								{t('dashboardLayout.online')}
							</span>
						</div>
					</div>

					<div className="grid grid-cols-2 gap-2 pt-1">
						<Button
							variant="secondary"
							size="sm"
							onClick={handleMinimize}
							title={t('dashboardLayout.minimizeToSystemTrayKeepRunningInBackground')}
						>
							<Minimize2 className="w-3.5 h-3.5 text-sky-400" />
							<span>{t('dashboardLayout.minimize')}</span>
						</Button>

						<Button
							variant="danger"
							size="sm"
							onClick={handleQuit}
							title={t('dashboardLayout.exitDeskmation')}
						>
							<Power className="w-3.5 h-3.5" />
							<span>{t('dashboardLayout.quit')}</span>
						</Button>
					</div>
				</div>
			</aside>

			{/* Main Content Area */}
			<main className="flex-1 flex flex-col h-full overflow-hidden bg-slate-950">
				{activeTab === 'workflows' && (
					<WorkflowsTab
						workflows={workflows}
						onOpenWorkflow={onOpenWorkflow}
						onCreateWorkflow={onCreateWorkflow}
						onDeleteWorkflow={onDeleteWorkflow}
						onDuplicateWorkflow={onDuplicateWorkflow}
						onToggleActive={onToggleActive}
						onImportWorkflow={onImportWorkflow}
						onExportWorkflow={onExportWorkflow}
					/>
				)}
				{activeTab === 'executions' && (
					<ExecutionsTab
						onOpenWorkflowById={onOpenWorkflowById}
						onLoadExecution={onLoadExecution}
					/>
				)}
				{activeTab === 'credentials' && <CredentialsTab />}
				{activeTab === 'databases' && <DatabaseConnectionsTab onChange={onConnectionsChange} />}
				{activeTab === 'settings' && (
					<SettingsTab
						workflows={workflows}
						onDatabaseConnections={() => onTabChange('databases')}
					/>
				)}
			</main>
		</div>
	);
};
