import React, { useState, useEffect } from 'react';
import { X, Settings, Globe, GitBranch, Play, Save, FileText, Plus, Trash2 } from 'lucide-react';
import { WorkflowNode } from '../types/workflow';

interface PropertyPanelProps {
  node: WorkflowNode | null;
  onClose: () => void;
  onUpdate: (node: WorkflowNode) => void;
}

export const PropertyPanel: React.FC<PropertyPanelProps> = ({ node, onClose, onUpdate }) => {
  if (!node) return null;

  const [name, setName] = useState(node.name);
  const [params, setParams] = useState<Record<string, any>>({ ...node.parameters });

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

  return (
    <div className="absolute right-0 top-0 bottom-0 w-96 bg-slate-900/95 border-l border-slate-800 shadow-2xl backdrop-blur-md flex flex-col z-30 select-none transition-all duration-300">
      {/* Header */}
      <div className="flex items-center justify-between p-4 border-b border-slate-800">
        <div className="flex items-center gap-2">
          <Settings className="w-5 h-5 text-sky-400" />
          <h3 className="font-semibold text-slate-100 text-sm">Node Properties</h3>
        </div>
        <button
          onClick={onClose}
          className="p-1 rounded-md text-slate-400 hover:text-white hover:bg-slate-800 transition-colors"
        >
          <X className="w-4 h-4" />
        </button>
      </div>

      {/* Body Content */}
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

        {node.type === 'deskmation.manualTrigger' && (
          <p className="text-slate-400 italic">
            Node này kích hoạt luồng thủ công khi bấm nút "Test Workflow" và không yêu cầu thêm tham số.
          </p>
        )}
      </div>

      {/* Footer Save Button */}
      <div className="p-4 border-t border-slate-800 flex items-center justify-end gap-2">
        <button
          onClick={onClose}
          className="px-3 py-2 rounded-lg text-slate-400 hover:text-white hover:bg-slate-800 transition-colors"
        >
          Cancel
        </button>
        <button
          onClick={handleSave}
          className="flex items-center gap-1.5 px-4 py-2 rounded-lg bg-sky-600 hover:bg-sky-500 text-white font-medium shadow-md shadow-sky-600/20 active:scale-95 transition-all"
        >
          <Save className="w-3.5 h-3.5" />
          <span>Apply Changes</span>
        </button>
      </div>
    </div>
  );
};
