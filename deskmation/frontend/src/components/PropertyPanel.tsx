import { Button } from './ui/Button';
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
    <div className="w-full h-full bg-slate-900/95 flex flex-col select-none">
      {/* Header */}
      <div className="flex items-center justify-between p-3.5 border-b border-slate-800">
        <div className="flex items-center gap-2">
          <Settings className="w-4 h-4 text-sky-400" />
          <h3 className="font-semibold text-slate-100 text-sm truncate max-w-[200px]">{node.name}</h3>
        </div>
        <Button variant="ghost" size="icon" aria-label="Close node details" onClick={onClose}>
          <X className="w-4 h-4" />
        </Button>
      </div>

      {/* Tabs */}
      <div className="flex border-b border-slate-800 bg-slate-950/40 text-xs">
        <Button
          variant={activeTab === 'parameters' ? 'secondary' : 'ghost'}
          size="sm"
          className="flex-1"
          aria-pressed={activeTab === 'parameters'}
          onClick={() => setActiveTab('parameters')}
        >
          <Settings className="w-3.5 h-3.5" />
          <span>Parameters</span>
        </Button>

        <Button
          variant={activeTab === 'output' ? 'secondary' : 'ghost'}
          size="sm"
          className="flex-1"
          aria-pressed={activeTab === 'output'}
          onClick={() => setActiveTab('output')}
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
        </Button>
      </div>

      {/* Tab: Parameters (Schema-Driven) */}
      {activeTab === 'parameters' && (
        <div role="region" aria-label="Node parameters" tabIndex={0} className="flex-1 min-h-0 overflow-y-auto custom-scrollbar p-4 flex flex-col gap-4 text-xs">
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
        <div role="region" aria-label="Node output" tabIndex={0} className="flex-1 min-h-0 overflow-y-auto custom-scrollbar p-4 flex flex-col gap-3 text-xs">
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
                  <div role="region" aria-label="Node execution logs" tabIndex={0} className="bg-slate-950 p-2.5 rounded-lg border border-slate-800/80 font-mono text-[11px] text-amber-300 flex flex-col gap-1 max-h-36 overflow-y-auto custom-scrollbar">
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
                <Button variant="ghost" size="sm" onClick={handleCopyJSON}>
                  {copied ? (
                    <Check className="w-3.5 h-3.5 text-emerald-400" />
                  ) : (
                    <Copy className="w-3.5 h-3.5" />
                  )}
                  <span>{copied ? 'Copied' : 'Copy'}</span>
                </Button>
              </div>

              <pre role="region" aria-label="Node output JSON" tabIndex={0} className="flex-1 min-h-[160px] overflow-auto custom-scrollbar bg-slate-950 p-3 rounded-lg border border-slate-800 text-emerald-400 font-mono text-[11px]">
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
          <Button variant="secondary" size="sm" onClick={onClose}>
            Cancel
          </Button>
          <Button variant="primary" size="sm" onClick={handleSave}>
            <Save className="w-3.5 h-3.5" />
            <span>Apply Changes</span>
          </Button>
        </div>
      )}
    </div>
  );
};
