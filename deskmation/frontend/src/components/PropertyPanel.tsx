import React, { useState, useEffect } from 'react';
import { X, Settings, Database, Save, CheckCircle2, XCircle, Clock, Copy, Check, Key, Terminal } from 'lucide-react';
import { WorkflowNode, NodeDescriptor, NodeExecutionResult, CredentialSummary } from '../types/workflow';
import { DynamicForm } from './DynamicForm';

interface PropertyPanelProps {
  node: WorkflowNode | null;
  descriptor?: NodeDescriptor;
  nodeResult?: NodeExecutionResult;
  onClose: () => void;
  onUpdate: (node: WorkflowNode) => void;
}

export const PropertyPanel: React.FC<PropertyPanelProps> = ({
  node,
  descriptor,
  nodeResult,
  onClose,
  onUpdate,
}) => {
  if (!node) return null;

  const [activeTab, setActiveTab] = useState<'parameters' | 'output'>('parameters');
  const [name, setName] = useState(node.name);
  const [params, setParams] = useState<Record<string, any>>({ ...node.parameters });
  const [nodeCreds, setNodeCreds] = useState<Record<string, string>>({ ...(node.credentials || {}) });
  const [availableCreds, setAvailableCreds] = useState<CredentialSummary[]>([]);
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    setName(node.name);
    setParams({ ...node.parameters });
    setNodeCreds({ ...(node.credentials || {}) });
  }, [node]);

  useEffect(() => {
    // Tải danh sách credentials khả dụng
    if ((window as any).go?.main?.App?.ListCredentials) {
      (window as any).go.main.App.ListCredentials().then((list: CredentialSummary[]) => {
        setAvailableCreds(list || []);
      });
    }
  }, []);

  const handleSave = () => {
    onUpdate({
      ...node,
      name,
      parameters: params,
      credentials: nodeCreds,
    });
  };

  const updateParam = (key: string, value: any) => {
    setParams((prev) => ({ ...prev, [key]: value }));
  };

  const updateCredential = (credType: string, credId: string) => {
    setNodeCreds((prev) => {
      const next = { ...prev };
      if (!credId) {
        delete next[credType];
      } else {
        next[credType] = credId;
      }
      return next;
    });
  };

  const handleCopyJSON = () => {
    if (nodeResult?.data) {
      navigator.clipboard.writeText(JSON.stringify(nodeResult.data, null, 2));
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    }
  };

  const supportedCreds = descriptor?.supportedCredentials || [];

  return (
    <div className="absolute right-0 top-0 bottom-0 w-96 bg-slate-900/95 border-l border-slate-800 shadow-2xl backdrop-blur-md flex flex-col z-30 select-none transition-all duration-300">
      {/* Header */}
      <div className="flex items-center justify-between p-3.5 border-b border-slate-800">
        <div className="flex items-center gap-2">
          <Settings className="w-4 h-4 text-sky-400" />
          <h3 className="font-semibold text-slate-100 text-sm truncate max-w-[200px]">{node.name}</h3>
        </div>
        <button
          onClick={onClose}
          className="p-1 rounded-md text-slate-400 hover:text-white hover:bg-slate-800 transition-colors"
        >
          <X className="w-4 h-4" />
        </button>
      </div>

      {/* Tabs */}
      <div className="flex border-b border-slate-800 bg-slate-950/40 text-xs">
        <button
          onClick={() => setActiveTab('parameters')}
          className={`flex-1 py-2 font-medium flex items-center justify-center gap-1.5 transition-colors border-b-2 ${
            activeTab === 'parameters'
              ? 'border-sky-500 text-sky-400 bg-slate-900/50'
              : 'border-transparent text-slate-400 hover:text-slate-200'
          }`}
        >
          <Settings className="w-3.5 h-3.5" />
          <span>Parameters</span>
        </button>

        <button
          onClick={() => setActiveTab('output')}
          className={`flex-1 py-2 font-medium flex items-center justify-center gap-1.5 transition-colors border-b-2 ${
            activeTab === 'output'
              ? 'border-sky-500 text-sky-400 bg-slate-900/50'
              : 'border-transparent text-slate-400 hover:text-slate-200'
          }`}
        >
          <Database className="w-3.5 h-3.5" />
          <span>Output Data</span>
          {nodeResult && (
            <span
              className={`w-2 h-2 rounded-full ${
                nodeResult.status === 'success' ? 'bg-emerald-400' : 'bg-rose-400'
              }`}
            />
          )}
        </button>
      </div>

      {/* Tab: Parameters (Schema-Driven) */}
      {activeTab === 'parameters' && (
        <div className="flex-1 overflow-y-auto p-4 flex flex-col gap-4 text-xs">
          {/* Node Name */}
          <div className="flex flex-col gap-1.5">
            <label className="text-slate-400 font-medium">Node Name</label>
            <input
              type="text"
              value={name}
              onChange={(e) => setName(e.target.value)}
              className="w-full bg-slate-950 border border-slate-700/80 rounded-lg px-3 py-2 text-slate-100 focus:outline-none focus:border-sky-500 transition-colors"
            />
          </div>

          {/* Node Type Badge */}
          <div className="flex items-center justify-between py-1 px-2.5 rounded-md bg-slate-950 border border-slate-800">
            <span className="text-slate-400">Type</span>
            <span className="font-mono text-sky-400">{node.type}</span>
          </div>

          {/* Credentials Section (if supported by node) */}
          {supportedCreds.length > 0 && (
            <div className="p-3 rounded-lg bg-slate-950/80 border border-slate-800/80 flex flex-col gap-2.5">
              <div className="flex items-center gap-2 text-amber-400 font-medium">
                <Key className="w-3.5 h-3.5" />
                <span>Credential Authentication</span>
              </div>
              {supportedCreds.map((credType) => {
                const currentVal = nodeCreds[credType] || '';
                const matchedCreds = availableCreds.filter((c) => c.type === credType);

                return (
                  <div key={credType} className="flex flex-col gap-1">
                    <label className="text-[11px] text-slate-400 font-mono">{credType}</label>
                    <select
                      value={currentVal}
                      onChange={(e) => updateCredential(credType, e.target.value)}
                      className="w-full bg-slate-900 border border-slate-700 rounded-lg px-2.5 py-1.5 text-slate-200 text-xs focus:outline-none focus:border-sky-500"
                    >
                      <option value="">(Không dùng credential / Không xác thực)</option>
                      {matchedCreds.map((c) => (
                        <option key={c.id} value={c.id}>
                          {c.name}
                        </option>
                      ))}
                    </select>
                  </div>
                );
              })}
            </div>
          )}

          <div className="h-px bg-slate-800/80 my-1" />

          {/* Schema-Driven Dynamic Form: Tự động vẽ form từ đặc tả của Node */}
          <DynamicForm
            properties={descriptor?.properties || []}
            values={params}
            onChange={updateParam}
          />
        </div>
      )}

      {/* Tab: Output Data */}
      {activeTab === 'output' && (
        <div className="flex-1 overflow-y-auto p-4 flex flex-col gap-3 text-xs">
          {nodeResult ? (
            <>
              <div className="flex items-center justify-between p-2.5 rounded-lg bg-slate-950 border border-slate-800">
                <div className="flex items-center gap-1.5">
                  {nodeResult.status === 'success' ? (
                    <CheckCircle2 className="w-4 h-4 text-emerald-400" />
                  ) : (
                    <XCircle className="w-4 h-4 text-rose-400" />
                  )}
                  <span className="font-semibold text-slate-200 uppercase">{nodeResult.status}</span>
                </div>
                <div className="flex items-center gap-1 text-slate-400">
                  <Clock className="w-3.5 h-3.5" />
                  <span>{(nodeResult.executionTime / 1_000_000).toFixed(1)} ms</span>
                </div>
              </div>

              {nodeResult.error && (
                <div className="p-2.5 rounded-lg bg-rose-950/40 border border-rose-800/80 text-rose-300">
                  {nodeResult.error}
                </div>
              )}

              {/* Execution Logs (e.g. from Code node console.log) */}
              {nodeResult.logs && nodeResult.logs.length > 0 && (
                <div className="flex flex-col gap-1.5">
                  <div className="flex items-center gap-1.5 text-slate-400 font-medium">
                    <Terminal className="w-3.5 h-3.5 text-sky-400" />
                    <span>Console Logs ({nodeResult.logs.length})</span>
                  </div>
                  <div className="bg-slate-950 p-2.5 rounded-lg border border-slate-800/80 font-mono text-[11px] text-amber-300 flex flex-col gap-1 max-h-36 overflow-y-auto">
                    {nodeResult.logs.map((logMsg, idx) => (
                      <div key={idx} className="flex gap-2">
                        <span className="text-slate-600 select-none">{idx + 1}</span>
                        <span>{logMsg}</span>
                      </div>
                    ))}
                  </div>
                </div>
              )}

              <div className="flex items-center justify-between mt-1">
                <span className="text-slate-400 font-medium">Output JSON Data</span>
                <button
                  onClick={handleCopyJSON}
                  className="flex items-center gap-1 text-slate-400 hover:text-white transition-colors"
                >
                  {copied ? <Check className="w-3.5 h-3.5 text-emerald-400" /> : <Copy className="w-3.5 h-3.5" />}
                  <span>{copied ? 'Copied' : 'Copy'}</span>
                </button>
              </div>

              <pre className="flex-1 min-h-[160px] overflow-auto bg-slate-950 p-3 rounded-lg border border-slate-800 text-emerald-400 font-mono text-[11px]">
                {JSON.stringify(nodeResult.data, null, 2)}
              </pre>
            </>
          ) : (
            <div className="flex flex-col items-center justify-center flex-1 text-slate-500 gap-2 text-center p-6">
              <Database className="w-8 h-8 opacity-40" />
              <p>Chưa có dữ liệu thực thi cho node này.</p>
              <p className="text-[11px] text-slate-600">Bấm "Test Workflow" để chạy và quan sát dữ liệu trả về.</p>
            </div>
          )}
        </div>
      )}

      {/* Footer Save Button */}
      {activeTab === 'parameters' && (
        <div className="p-3.5 border-t border-slate-800 flex items-center justify-end gap-2">
          <button
            onClick={onClose}
            className="px-3 py-1.5 rounded-lg text-slate-400 hover:text-white hover:bg-slate-800 transition-colors"
          >
            Cancel
          </button>
          <button
            onClick={handleSave}
            className="flex items-center gap-1.5 px-3.5 py-1.5 rounded-lg bg-sky-600 hover:bg-sky-500 text-white font-medium shadow-md shadow-sky-600/20 active:scale-95 transition-all"
          >
            <Save className="w-3.5 h-3.5" />
            <span>Apply Changes</span>
          </button>
        </div>
      )}
    </div>
  );
};
