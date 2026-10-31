import React, { memo } from 'react';
import { Handle, Position, NodeProps } from '@xyflow/react';
import { Play, Globe, CheckCircle2, XCircle, Loader2 } from 'lucide-react';
import { WorkflowNode } from '../types/workflow';

const getIcon = (type: string) => {
  switch (type) {
    case 'deskmation.manualTrigger':
      return <Play className="w-5 h-5 text-emerald-400" />;
    case 'deskmation.httpRequest':
      return <Globe className="w-5 h-5 text-sky-400" />;
    default:
      return <Play className="w-5 h-5 text-indigo-400" />;
  }
};

export const CustomNode = memo(({ data, selected }: NodeProps) => {
  const node = data as unknown as {
    nodeData: WorkflowNode;
    status?: 'success' | 'error' | 'running';
  };
  const isTrigger = node.nodeData?.type === 'deskmation.manualTrigger';

  return (
    <div
      className={`relative min-w-[220px] rounded-xl border bg-slate-900/90 backdrop-blur-md px-4 py-3 shadow-lg transition-all duration-200 ${
        selected ? 'border-sky-500 ring-2 ring-sky-500/30' : 'border-slate-700/80 hover:border-slate-600'
      }`}
    >
      {/* Target handle (Input) - không hiển thị nếu là Trigger node */}
      {!isTrigger && (
        <Handle
          type="target"
          position={Position.Left}
          className="!w-3 !h-3 !bg-sky-500 !border-2 !border-slate-900 !-left-1.5 transition-transform hover:scale-125"
        />
      )}

      <div className="flex items-center gap-3">
        <div className="flex items-center justify-center w-10 h-10 rounded-lg bg-slate-800 border border-slate-700/60 shadow-inner">
          {getIcon(node.nodeData?.type || '')}
        </div>
        <div className="flex-1 min-w-0">
          <div className="text-sm font-semibold text-slate-100 truncate">
            {node.nodeData?.name || 'Node'}
          </div>
          <div className="text-xs text-slate-400 truncate">
            {node.nodeData?.type?.split('.').pop() || 'Action'}
          </div>
        </div>

        {/* Trạng thái thực thi */}
        {node.status === 'running' && (
          <Loader2 className="w-4 h-4 text-amber-400 animate-spin" />
        )}
        {node.status === 'success' && (
          <CheckCircle2 className="w-4 h-4 text-emerald-400" />
        )}
        {node.status === 'error' && (
          <XCircle className="w-4 h-4 text-rose-500" />
        )}
      </div>

      {/* Source handle (Output) */}
      <Handle
        type="source"
        position={Position.Right}
        className="!w-3 !h-3 !bg-emerald-500 !border-2 !border-slate-900 !-right-1.5 transition-transform hover:scale-125"
      />
    </div>
  );
});

CustomNode.displayName = 'CustomNode';
