import React from 'react';
import {
  Workflow as WorkflowIcon,
  Activity,
  Key,
  Settings,
  Minimize2,
  Zap,
  Radio,
  Power,
} from 'lucide-react';
import { DashboardTab, Workflow } from '../../types/workflow';
import { WorkflowsTab } from './WorkflowsTab';
import { ExecutionsTab } from './ExecutionsTab';
import { CredentialsTab } from './CredentialsTab';
import { SettingsTab } from './SettingsTab';

interface DashboardLayoutProps {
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
    if (confirm('Are you sure you want to quit Deskmation?')) {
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
              <div className="font-bold tracking-tight text-white text-base leading-tight">Deskmation</div>
              <div className="text-[10px] text-slate-400 font-medium">Desktop Automation</div>
            </div>
          </div>

          {/* Navigation Links */}
          <nav className="p-3 space-y-1">
            <button
              onClick={() => onTabChange('workflows')}
              className={`w-full flex items-center justify-between px-3.5 py-2.5 rounded-xl text-xs font-medium transition-all cursor-pointer ${
                activeTab === 'workflows'
                  ? 'bg-indigo-600 text-white shadow-sm shadow-indigo-600/20'
                  : 'text-slate-400 hover:text-white hover:bg-slate-900'
              }`}
            >
              <div className="flex items-center gap-3">
                <WorkflowIcon className="w-4 h-4" />
                <span>Workflows</span>
              </div>
              <span
                className={`px-2 py-0.5 rounded-full text-[10px] font-semibold ${
                  activeTab === 'workflows' ? 'bg-indigo-700 text-indigo-100' : 'bg-slate-800 text-slate-400'
                }`}
              >
                {workflows.length}
              </span>
            </button>

            <button
              onClick={() => onTabChange('executions')}
              className={`w-full flex items-center justify-between px-3.5 py-2.5 rounded-xl text-xs font-medium transition-all cursor-pointer ${
                activeTab === 'executions'
                  ? 'bg-indigo-600 text-white shadow-sm shadow-indigo-600/20'
                  : 'text-slate-400 hover:text-white hover:bg-slate-900'
              }`}
            >
              <div className="flex items-center gap-3">
                <Activity className="w-4 h-4" />
                <span>Executions</span>
              </div>
              {activeCount > 0 && (
                <span className="w-2 h-2 rounded-full bg-emerald-400 shadow-[0_0_8px_#34d399]" />
              )}
            </button>

            <button
              onClick={() => onTabChange('credentials')}
              className={`w-full flex items-center gap-3 px-3.5 py-2.5 rounded-xl text-xs font-medium transition-all cursor-pointer ${
                activeTab === 'credentials'
                  ? 'bg-indigo-600 text-white shadow-sm shadow-indigo-600/20'
                  : 'text-slate-400 hover:text-white hover:bg-slate-900'
              }`}
            >
              <Key className="w-4 h-4" />
              <span>Credentials</span>
            </button>

            <button
              onClick={() => onTabChange('settings')}
              className={`w-full flex items-center gap-3 px-3.5 py-2.5 rounded-xl text-xs font-medium transition-all cursor-pointer ${
                activeTab === 'settings'
                  ? 'bg-indigo-600 text-white shadow-sm shadow-indigo-600/20'
                  : 'text-slate-400 hover:text-white hover:bg-slate-900'
              }`}
            >
              <Settings className="w-4 h-4" />
              <span>Settings</span>
            </button>
          </nav>
        </div>

        {/* Bottom Status Panel */}
        <div className="p-3 border-t border-slate-800/80 space-y-2">
          {/* Daemon Status */}
          <div className="p-2.5 rounded-xl bg-slate-900/60 border border-slate-800/80 text-[11px] space-y-1.5">
            <div className="flex items-center justify-between">
              <span className="text-slate-400 font-medium flex items-center gap-1.5">
                <Radio className="w-3.5 h-3.5 text-emerald-400" />
                <span>Webhook Engine</span>
              </span>
              <span className="text-emerald-400 font-mono text-[10px] font-bold">:5679</span>
            </div>
            <div className="flex items-center justify-between text-slate-500 text-[10px]">
              <span>Active Triggers:</span>
              <span className="text-slate-300 font-semibold">{activeCount} online</span>
            </div>
          </div>

          <div className="grid grid-cols-2 gap-2 pt-1">
            <button
              onClick={handleMinimize}
              title="Minimize to System Tray (Keep running in background)"
              className="flex items-center justify-center gap-1.5 px-2.5 py-1.5 rounded-lg text-xs font-medium text-slate-300 hover:text-white bg-slate-900 hover:bg-slate-800 border border-slate-800 transition-all cursor-pointer"
            >
              <Minimize2 className="w-3.5 h-3.5 text-sky-400" />
              <span>Minimize</span>
            </button>

            <button
              onClick={handleQuit}
              title="Exit Deskmation"
              className="flex items-center justify-center gap-1.5 px-2.5 py-1.5 rounded-lg text-xs font-medium text-rose-300 hover:text-white bg-rose-500/10 hover:bg-rose-600/30 border border-rose-500/20 transition-all cursor-pointer"
            >
              <Power className="w-3.5 h-3.5" />
              <span>Quit</span>
            </button>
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
          <ExecutionsTab onOpenWorkflowById={onOpenWorkflowById} />
        )}
        {activeTab === 'credentials' && <CredentialsTab />}
        {activeTab === 'settings' && <SettingsTab workflows={workflows} />}
      </main>
    </div>
  );
};

