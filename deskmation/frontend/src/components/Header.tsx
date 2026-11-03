import React, { useRef, useState } from 'react';
import { Play, Save, Download, Upload, Check, Workflow as WorkflowIcon, Key, Square, Settings, ArrowLeft } from 'lucide-react';

interface HeaderProps {
  workflowName: string;
  isActive: boolean;
  onNameChange: (name: string) => void;
  onToggleActive: () => void;
  onRun: () => void;
  onCancelRun?: () => void;
  onSave: () => Promise<void>;
  onOpenCredentials: () => void;
  onOpenSettings: () => void;
  onBackToDashboard?: () => void;
  isRunning: boolean;
  onExport: () => void;
  onImport: (content: string) => void;
}

export const Header: React.FC<HeaderProps> = ({
  workflowName,
  isActive,
  onNameChange,
  onToggleActive,
  onRun,
  onCancelRun,
  onSave,
  onOpenCredentials,
  onOpenSettings,
  onBackToDashboard,
  isRunning,
  onExport,
  onImport,
}) => {
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [saved, setSaved] = useState(false);

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;

    const reader = new FileReader();
    reader.onload = (event) => {
      const content = event.target?.result as string;
      if (content) {
        onImport(content);
      }
    };
    reader.readAsText(file);
    e.target.value = '';
  };

  const handleSaveClick = async () => {
    await onSave();
    setSaved(true);
    setTimeout(() => setSaved(false), 2000);
  };

  return (
    <header className="h-14 border-b border-slate-800 bg-slate-950/80 backdrop-blur-md px-5 flex items-center justify-between select-none">
      <div className="flex items-center gap-3">
        {onBackToDashboard ? (
          <button
            onClick={onBackToDashboard}
            title="Back to Workflows Dashboard"
            className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold text-slate-300 hover:text-white bg-slate-900 hover:bg-slate-800 border border-slate-800 transition-all cursor-pointer"
          >
            <ArrowLeft className="w-3.5 h-3.5 text-indigo-400" />
            <span>Workflows</span>
          </button>
        ) : (
          <div className="flex items-center justify-center w-8 h-8 rounded-lg bg-indigo-600 text-white shadow-sm shadow-indigo-500/20">
            <WorkflowIcon className="w-5 h-5" />
          </div>
        )}
        <div className="flex items-center gap-2">
          <span className="text-slate-600">/</span>
          <input
            type="text"
            value={workflowName}
            onChange={(e) => onNameChange(e.target.value)}
            className="bg-transparent text-slate-300 hover:text-white focus:text-white font-medium text-sm px-2 py-1 rounded hover:bg-slate-900 focus:bg-slate-900 border border-transparent focus:border-slate-700 outline-none transition-all"
          />

          {/* Active Toggle Switch */}
          <button
            onClick={onToggleActive}
            title={isActive ? 'Workflow đang chạy ngầm (Webhook & Cron). Bấm để tắt.' : 'Bật workflow để chạy ngầm theo Webhook / Cron'}
            className={`flex items-center gap-1.5 ml-2 px-2.5 py-0.5 rounded-full text-xs font-medium border transition-all ${
              isActive
                ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-400'
                : 'bg-slate-900 border-slate-800 text-slate-400 hover:text-slate-200'
            }`}
          >
            <span className={`w-2 h-2 rounded-full ${isActive ? 'bg-emerald-400 shadow-[0_0_8px_#34d399]' : 'bg-slate-600'}`} />
            <span>{isActive ? 'Active' : 'Inactive'}</span>
          </button>
        </div>
      </div>

      <div className="flex items-center gap-2">
        {/* Hidden file input for import */}
        <input
          type="file"
          ref={fileInputRef}
          onChange={handleFileChange}
          accept=".json"
          className="hidden"
        />

        {/* Credentials Manager Modal Trigger */}
        <button
          onClick={onOpenCredentials}
          title="Quản lý Credentials bảo mật"
          className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium text-amber-300 hover:text-amber-200 hover:bg-amber-500/10 border border-amber-500/30 transition-all"
        >
          <Key className="w-3.5 h-3.5" />
          <span>Credentials</span>
        </button>

        {/* System Settings & Lifecycle Modal Trigger */}
        <button
          onClick={onOpenSettings}
          title="Cài đặt hệ thống, khởi động & chạy ngầm"
          className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium text-slate-300 hover:text-white hover:bg-slate-900 border border-slate-800 transition-all"
        >
          <Settings className="w-3.5 h-3.5 text-sky-400" />
          <span>Settings</span>
        </button>

        <button
          onClick={() => fileInputRef.current?.click()}
          title="Import Workflow JSON"
          className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium text-slate-300 hover:text-white hover:bg-slate-900 border border-slate-800 transition-all"
        >
          <Upload className="w-3.5 h-3.5 text-sky-400" />
          <span>Import</span>
        </button>

        <button
          onClick={onExport}
          title="Export Workflow JSON"
          className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium text-slate-300 hover:text-white hover:bg-slate-900 border border-slate-800 transition-all"
        >
          <Download className="w-3.5 h-3.5 text-emerald-400" />
          <span>Export</span>
        </button>

        <button
          onClick={handleSaveClick}
          title="Lưu vào SQLite cục bộ"
          className={`flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium transition-all border ${
            saved
              ? 'bg-emerald-600/20 border-emerald-500/40 text-emerald-400'
              : 'text-slate-300 hover:text-white hover:bg-slate-900 border-slate-800'
          }`}
        >
          {saved ? <Check className="w-3.5 h-3.5 text-emerald-400" /> : <Save className="w-3.5 h-3.5" />}
          <span>{saved ? 'Saved' : 'Save'}</span>
        </button>

        <div className="h-4 w-px bg-slate-800 mx-1" />

        {isRunning ? (
          <button
            onClick={onCancelRun}
            title="Dừng khẩn cấp workflow"
            className="flex items-center gap-1.5 px-3.5 py-1.5 rounded-lg text-xs font-semibold bg-rose-600 hover:bg-rose-500 text-white shadow-sm shadow-rose-600/20 transition-all animate-pulse"
          >
            <Square className="w-3.5 h-3.5 fill-current" />
            <span>Stop Workflow</span>
          </button>
        ) : (
          <button
            onClick={onRun}
            className="flex items-center gap-2 px-4 py-1.5 rounded-lg text-xs font-semibold shadow-sm transition-all bg-emerald-600 hover:bg-emerald-500 text-white hover:shadow-emerald-500/20 active:scale-95"
          >
            <Play className="w-3.5 h-3.5 fill-current" />
            <span>Test Workflow</span>
          </button>
        )}
      </div>
    </header>
  );
};
