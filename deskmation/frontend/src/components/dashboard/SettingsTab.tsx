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
  ShieldCheck,
  ExternalLink,
  Laptop,
} from 'lucide-react';
import { Workflow } from '../../types/workflow';

interface SettingsTabProps {
  workflows: Workflow[];
}

export const SettingsTab: React.FC<SettingsTabProps> = ({ workflows }) => {
  const [autoStart, setAutoStart] = useState<boolean>(false);
  const [loading, setLoading] = useState<boolean>(false);
  const [notifSent, setNotifSent] = useState<boolean>(false);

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
    try {
      // @ts-ignore
      if (window.go?.main?.App?.Notify) {
        // @ts-ignore
        await window.go.main.App.Notify(
          'Deskmation Desktop',
          'Notification system is working properly!'
        );
        setNotifSent(true);
        setTimeout(() => setNotifSent(false), 2500);
      }
    } catch (err) {
      console.error('Failed to send notification:', err);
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
    if (confirm('Are you sure you want to completely exit Deskmation and stop background triggers?')) {
      // @ts-ignore
      if (window.go?.main?.App?.QuitApp) {
        // @ts-ignore
        window.go.main.App.QuitApp();
      }
    }
  };

  const handleExportAll = () => {
    const dataStr = 'data:text/json;charset=utf-8,' + encodeURIComponent(JSON.stringify(workflows, null, 2));
    const downloadAnchor = document.createElement('a');
    downloadAnchor.setAttribute('href', dataStr);
    downloadAnchor.setAttribute('download', `deskmation_all_workflows_${new Date().toISOString().slice(0, 10)}.json`);
    document.body.appendChild(downloadAnchor);
    downloadAnchor.click();
    downloadAnchor.remove();
  };

  return (
    <div role="region" aria-label="Application settings" tabIndex={0} className="flex-1 flex flex-col h-full min-h-0 overflow-y-auto custom-scrollbar px-8 py-6">
      {/* Header */}
      <div className="flex items-center justify-between pb-6 border-b border-slate-800/80">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-white flex items-center gap-2.5">
            <SettingsIcon className="w-6 h-6 text-slate-400" />
            <span>Settings & System</span>
          </h1>
          <p className="text-xs text-slate-400 mt-1">
            Configure system autostart, background trigger server, and storage backups
          </p>
        </div>
      </div>

      <div className="max-w-3xl space-y-6 my-6">
        {/* Card: Autostart & Lifecycle */}
        <div className="bg-slate-900/40 border border-slate-800/80 rounded-xl p-5">
          <div className="flex items-center justify-between">
            <div className="flex items-start gap-3">
              <div className="w-9 h-9 rounded-lg bg-indigo-500/10 flex items-center justify-center text-indigo-400 flex-shrink-0 mt-0.5">
                <Laptop className="w-5 h-5" />
              </div>
              <div>
                <h3 className="text-sm font-semibold text-white">Start With Windows</h3>
                <p className="text-xs text-slate-400 mt-0.5">
                  Automatically start Deskmation in the system tray when logging into Windows. Keeps your schedule and webhook triggers running.
                </p>
              </div>
            </div>

            <Button
              variant="ghost"
              size="sm"
              role="switch"
              aria-label="Start with Windows"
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
              <h3 className="text-sm font-semibold text-white">Local Webhook Server</h3>
              <p className="text-xs text-slate-400 mt-0.5">
                Embedded HTTP daemon listening for incoming triggers.
              </p>
            </div>
          </div>

          <div className="bg-slate-950/80 border border-slate-800 rounded-lg p-3 space-y-2 text-xs font-mono">
            <div className="flex items-center justify-between text-slate-300">
              <span className="text-slate-500">Port:</span>
              <span className="text-emerald-400 font-bold">5679 (Active)</span>
            </div>
            <div className="flex items-center justify-between text-slate-300">
              <span className="text-slate-500">Production URL:</span>
              <span className="text-sky-300">http://localhost:5679/webhook/[path]</span>
            </div>
            <div className="flex items-center justify-between text-slate-300">
              <span className="text-slate-500">Test URL:</span>
              <span className="text-sky-300">http://localhost:5679/webhook-test/[path]</span>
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
                <h3 className="text-sm font-semibold text-white">OS Desktop Notifications</h3>
                <p className="text-xs text-slate-400 mt-0.5">
                  Sends native OS toasts when scheduled workflows succeed or fail.
                </p>
              </div>
            </div>

            <Button variant="secondary" size="sm" onClick={handleTestNotification}>
              {notifSent ? (
                <Check className="w-3.5 h-3.5 text-emerald-400" />
              ) : (
                <Bell className="w-3.5 h-3.5" />
              )}
              <span>{notifSent ? 'Sent!' : 'Test Notification'}</span>
            </Button>
          </div>
        </div>

        {/* Card: Data & Backups */}
        <div className="bg-slate-900/40 border border-slate-800/80 rounded-xl p-5 space-y-3">
          <div className="flex items-center justify-between">
            <div className="flex items-start gap-3">
              <div className="w-9 h-9 rounded-lg bg-purple-500/10 flex items-center justify-center text-purple-400 flex-shrink-0 mt-0.5">
                <Database className="w-5 h-5" />
              </div>
              <div>
                <h3 className="text-sm font-semibold text-white">Database & Backup</h3>
                <p className="text-xs text-slate-400 mt-0.5">
                  Workflows and execution logs are stored locally in SQLite (`%APPDATA%/Deskmation/deskmation.db`).
                </p>
              </div>
            </div>

            <Button variant="secondary" size="sm" onClick={handleExportAll}>
              <span>Export All ({workflows.length})</span>
            </Button>
          </div>
        </div>

        {/* System Actions */}
        <div className="flex items-center justify-between pt-4 border-t border-slate-800">
          <Button variant="secondary" size="sm" onClick={handleHideWindow}>
            <Minimize2 className="w-3.5 h-3.5 text-sky-400" />
            <span>Minimize to System Tray</span>
          </Button>

          <Button variant="danger" size="sm" onClick={handleQuitApp}>
            <Power className="w-3.5 h-3.5" />
            <span>Quit Deskmation</span>
          </Button>
        </div>
      </div>
    </div>
  );
};

