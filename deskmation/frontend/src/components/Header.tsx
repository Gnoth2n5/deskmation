import React, { useRef } from 'react';
import { Play, Save, Download, Upload, Workflow as WorkflowIcon } from 'lucide-react';

interface HeaderProps {
  workflowName: string;
  onNameChange: (name: string) => void;
  onRun: () => void;
  isRunning: boolean;
  onExport: () => void;
  onImport: (content: string) => void;
}

export const Header: React.FC<HeaderProps> = ({
  workflowName,
  onNameChange,
  onRun,
  isRunning,
  onExport,
  onImport,
}) => {
  const fileInputRef = useRef<HTMLInputElement>(null);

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
    // Reset file input value
    e.target.value = '';
  };

  return (
    <header className="h-14 border-b border-slate-800 bg-slate-950/80 backdrop-blur-md px-5 flex items-center justify-between select-none">
      <div className="flex items-center gap-3">
        <div className="flex items-center justify-center w-8 h-8 rounded-lg bg-indigo-600 text-white shadow-sm shadow-indigo-500/20">
          <WorkflowIcon className="w-5 h-5" />
        </div>
        <div className="flex items-center gap-2">
          <span className="font-bold tracking-tight text-white text-base">Deskmation</span>
          <span className="text-slate-600">/</span>
          <input
            type="text"
            value={workflowName}
            onChange={(e) => onNameChange(e.target.value)}
            className="bg-transparent text-slate-300 hover:text-white focus:text-white font-medium text-sm px-2 py-1 rounded hover:bg-slate-900 focus:bg-slate-900 border border-transparent focus:border-slate-700 outline-none transition-all"
          />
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

        <div className="h-4 w-px bg-slate-800 mx-1" />

        <button
          onClick={onRun}
          disabled={isRunning}
          className={`flex items-center gap-2 px-4 py-1.5 rounded-lg text-xs font-semibold shadow-sm transition-all ${
            isRunning
              ? 'bg-amber-600/60 text-amber-200 cursor-not-allowed'
              : 'bg-emerald-600 hover:bg-emerald-500 text-white hover:shadow-emerald-500/20 active:scale-95'
          }`}
        >
          <Play className={`w-3.5 h-3.5 ${isRunning ? 'animate-pulse' : 'fill-current'}`} />
          <span>{isRunning ? 'Running...' : 'Test Workflow'}</span>
        </button>
      </div>
    </header>
  );
};
