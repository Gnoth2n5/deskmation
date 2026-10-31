import React, { useState, useEffect } from 'react';
import { X, Settings, Database, Save, CheckCircle2, XCircle, Clock, Copy, Check } from 'lucide-react';
import { WorkflowNode, NodeExecutionResult } from '../types/workflow';

interface PropertyPanelProps {
  node: WorkflowNode | null;
  nodeResult?: NodeExecutionResult;
  onClose: () => void;
  onUpdate: (node: WorkflowNode) => void;
}

export const PropertyPanel: React.FC<PropertyPanelProps> = ({
  node,
  nodeResult,
  onClose,
  onUpdate,
}) => {
  if (!node) return null;

  const [activeTab, setActiveTab] = useState<'parameters' | 'output'>('parameters');
  const [name, setName] = useState(node.name);
  const [params, setParams] = useState<Record<string, any>>({ ...node.parameters });
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    setName(node.name);
    setParams({ ...node.parameters });
  }, [node]);

  const handleSave = () => {
    onUpdate({
      ...node,
      name,
      parameters: params,
    });
  };

  const updateParam = (key: string, value: any) => {
    setParams((prev) => ({ ...prev, [key]: value }));
  };

  const handleCopyJSON = () => {
    if (nodeResult?.data) {
      navigator.clipboard.writeText(JSON.stringify(nodeResult.data, null, 2));
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    }
  };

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
            <span className={`w-2 h-2 rounded-full ${
              nodeResult.status === 'success' ? 'bg-emerald-400' : 'bg-rose-400'
            }`} />
          )}
        </button>
      </div>

      {/* Tab: Parameters */}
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

          <div className="h-px bg-slate-800/80 my-1" />

          {/* Parameters based on Node Type */}
          {node.type === 'deskmation.httpRequest' && (
            <div className="flex flex-col gap-3">
              <div className="flex flex-col gap-1.5">
                <label className="text-slate-400 font-medium">HTTP Method</label>
                <select
                  value={params.method || 'GET'}
                  onChange={(e) => updateParam('method', e.target.value)}
                  className="w-full bg-slate-950 border border-slate-700/80 rounded-lg px-3 py-2 text-slate-100 focus:outline-none focus:border-sky-500"
                >
                  <option value="GET">GET</option>
                  <option value="POST">POST</option>
                  <option value="PUT">PUT</option>
                  <option value="DELETE">DELETE</option>
                  <option value="PATCH">PATCH</option>
                </select>
              </div>

              <div className="flex flex-col gap-1.5">
                <label className="text-slate-400 font-medium">Request URL</label>
                <input
                  type="text"
                  placeholder="https://api.example.com/data"
                  value={params.url || ''}
                  onChange={(e) => updateParam('url', e.target.value)}
                  className="w-full bg-slate-950 border border-slate-700/80 rounded-lg px-3 py-2 text-slate-100 focus:outline-none focus:border-sky-500"
                />
              </div>

              {(params.method === 'POST' || params.method === 'PUT' || params.method === 'PATCH') && (
                <div className="flex flex-col gap-1.5">
                  <label className="text-slate-400 font-medium">Body (JSON text)</label>
                  <textarea
                    rows={4}
                    placeholder='{"name": "test"}'
                    value={params.body || ''}
                    onChange={(e) => updateParam('body', e.target.value)}
                    className="w-full bg-slate-950 border border-slate-700/80 rounded-lg px-3 py-2 text-slate-100 font-mono text-xs focus:outline-none focus:border-sky-500"
                  />
                </div>
              )}
            </div>
          )}

          {node.type === 'deskmation.if' && (
            <div className="flex flex-col gap-3">
              <div className="flex flex-col gap-1.5">
                <label className="text-slate-400 font-medium">Field to check</label>
                <input
                  type="text"
                  placeholder="statusCode hoặc fieldName"
                  value={params.field || ''}
                  onChange={(e) => updateParam('field', e.target.value)}
                  className="w-full bg-slate-950 border border-slate-700/80 rounded-lg px-3 py-2 text-slate-100 focus:outline-none focus:border-sky-500"
                />
              </div>

              <div className="flex flex-col gap-1.5">
                <label className="text-slate-400 font-medium">Operation</label>
                <select
                  value={params.operation || 'equals'}
                  onChange={(e) => updateParam('operation', e.target.value)}
                  className="w-full bg-slate-950 border border-slate-700/80 rounded-lg px-3 py-2 text-slate-100 focus:outline-none focus:border-sky-500"
                >
                  <option value="equals">Equals (==)</option>
                  <option value="notEquals">Not Equals (!=)</option>
                  <option value="contains">Contains (Chứa)</option>
                  <option value="notContains">Not Contains (Không chứa)</option>
                  <option value="isEmpty">Is Empty (Rỗng)</option>
                  <option value="isNotEmpty">Is Not Empty (Không rỗng)</option>
                </select>
              </div>

              {params.operation !== 'isEmpty' && params.operation !== 'isNotEmpty' && (
                <div className="flex flex-col gap-1.5">
                  <label className="text-slate-400 font-medium">Compare Value</label>
                  <input
                    type="text"
                    placeholder="Giá trị đối chiếu (ví dụ 200)"
                    value={params.value || ''}
                    onChange={(e) => updateParam('value', e.target.value)}
                    className="w-full bg-slate-950 border border-slate-700/80 rounded-lg px-3 py-2 text-slate-100 focus:outline-none focus:border-sky-500"
                  />
                </div>
              )}
            </div>
          )}

          {node.type === 'deskmation.fileSystem' && (
            <div className="flex flex-col gap-3">
              <div className="flex flex-col gap-1.5">
                <label className="text-slate-400 font-medium">File Operation</label>
                <select
                  value={params.operation || 'read'}
                  onChange={(e) => updateParam('operation', e.target.value)}
                  className="w-full bg-slate-950 border border-slate-700/80 rounded-lg px-3 py-2 text-slate-100 focus:outline-none focus:border-sky-500"
                >
                  <option value="read">Read File (Đọc file)</option>
                  <option value="write">Write File (Ghi đè file)</option>
                  <option value="append">Append File (Ghi nối tiếp)</option>
                </select>
              </div>

              <div className="flex flex-col gap-1.5">
                <label className="text-slate-400 font-medium">File Path</label>
                <input
                  type="text"
                  placeholder="C:\data\output.txt hoặc ./log.txt"
                  value={params.path || ''}
                  onChange={(e) => updateParam('path', e.target.value)}
                  className="w-full bg-slate-950 border border-slate-700/80 rounded-lg px-3 py-2 text-slate-100 focus:outline-none focus:border-sky-500"
                />
              </div>

              {params.operation !== 'read' && (
                <div className="flex flex-col gap-1.5">
                  <label className="text-slate-400 font-medium">File Content</label>
                  <textarea
                    rows={4}
                    placeholder="Nội dung file cần ghi..."
                    value={params.content || ''}
                    onChange={(e) => updateParam('content', e.target.value)}
                    className="w-full bg-slate-950 border border-slate-700/80 rounded-lg px-3 py-2 text-slate-100 font-mono text-xs focus:outline-none focus:border-sky-500"
                  />
                </div>
              )}
            </div>
          )}

          {node.type === 'deskmation.code' && (
          <div className="flex flex-col gap-3">
            <div className="flex flex-col gap-1.5">
              <div className="flex items-center justify-between">
                <label className="text-slate-400 font-medium">JavaScript Code</label>
                <span className="text-[10px] text-slate-500 font-mono">$input.all(), $input.first()</span>
              </div>
              <textarea
                rows={10}
                placeholder={`// Access input items:
const items = $input.all();
return items.map(item => ({
  json: {
    ...item.json,
    processedAt: new Date().toISOString()
  }
}));`}
                value={params.jsCode || ''}
                onChange={(e) => updateParam('jsCode', e.target.value)}
                className="w-full bg-slate-950 border border-slate-700/80 rounded-lg p-3 text-emerald-400 font-mono text-xs focus:outline-none focus:border-sky-500 leading-relaxed"
              />
            </div>
          </div>
        )}

        {node.type === 'deskmation.scheduleTrigger' && (
          <div className="flex flex-col gap-3">
            <div className="flex flex-col gap-1.5">
              <label className="text-slate-400 font-medium">Cron Expression</label>
              <input
                type="text"
                placeholder="*/5 * * * * (mỗi 5 phút) hoặc 0 9 * * * (9h sáng)"
                value={params.cronExpression || ''}
                onChange={(e) => updateParam('cronExpression', e.target.value)}
                className="w-full bg-slate-950 border border-slate-700/80 rounded-lg px-3 py-2 text-slate-100 font-mono text-xs focus:outline-none focus:border-sky-500"
              />
              <p className="text-[11px] text-slate-500 mt-1">
                Định dạng 5 trường chuẩn Cron: phút, giờ, ngày trong tháng, tháng, ngày trong tuần.
              </p>
            </div>
          </div>
        )}

        {node.type === 'deskmation.webhookTrigger' && (
          <div className="flex flex-col gap-3">
            <div className="flex flex-col gap-1.5">
              <label className="text-slate-400 font-medium">HTTP Method</label>
              <select
                value={params.httpMethod || 'POST'}
                onChange={(e) => updateParam('httpMethod', e.target.value)}
                className="w-full bg-slate-950 border border-slate-700/80 rounded-lg px-3 py-2 text-slate-100 focus:outline-none focus:border-sky-500"
              >
                <option value="POST">POST</option>
                <option value="GET">GET</option>
                <option value="ALL">ALL (Mọi method)</option>
              </select>
            </div>

            <div className="flex flex-col gap-1.5">
              <label className="text-slate-400 font-medium">Webhook Path</label>
              <input
                type="text"
                placeholder="/my-webhook-path"
                value={params.path || ''}
                onChange={(e) => updateParam('path', e.target.value)}
                className="w-full bg-slate-950 border border-slate-700/80 rounded-lg px-3 py-2 text-slate-100 font-mono text-xs focus:outline-none focus:border-sky-500"
              />
              <p className="text-[11px] text-slate-500 mt-1">
                Endpoint lắng nghe: <code className="text-sky-400">http://localhost:5678{params.path || '/webhook'}</code>
              </p>
            </div>
          </div>
        )}

        {node.type === 'deskmation.manualTrigger' && (
            <p className="text-slate-400 italic">
              Node này kích hoạt luồng thủ công khi bấm nút "Test Workflow" và không yêu cầu thêm tham số.
            </p>
          )}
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

              <pre className="flex-1 min-h-[200px] overflow-auto bg-slate-950 p-3 rounded-lg border border-slate-800 text-emerald-400 font-mono text-[11px]">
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
