import React, { memo } from 'react';
import { Handle, Position, NodeProps } from '@xyflow/react';
import { Play, Globe, GitBranch, FileText, Edit, Code, Clock, Radio, CheckCircle2, XCircle, Loader2, Terminal, FolderSync, Archive, Key, Bell, Shuffle, Filter, ListOrdered, Hourglass, AlertOctagon, FileSpreadsheet, CodeXml, Calendar, Database, Send, MessageCircle, Hash, Mail } from 'lucide-react';
import { WorkflowNode, NodeDescriptor } from '../types/workflow';

const ICON_MAP: Record<string, { icon: React.ComponentType<{ className?: string }>; color: string }> = {
  'deskmation.manualTrigger': { icon: Play, color: 'text-emerald-400' },
  'deskmation.scheduleTrigger': { icon: Clock, color: 'text-emerald-400' },
  'deskmation.webhookTrigger': { icon: Radio, color: 'text-emerald-400' },
  'deskmation.localFileTrigger': { icon: FolderSync, color: 'text-emerald-400' },
  'deskmation.httpRequest': { icon: Globe, color: 'text-sky-400' },
  'deskmation.if': { icon: GitBranch, color: 'text-amber-400' },
  'deskmation.fileSystem': { icon: FileText, color: 'text-purple-400' },
  'deskmation.setFields': { icon: Edit, color: 'text-teal-400' },
  'deskmation.code': { icon: Code, color: 'text-orange-400' },
  'deskmation.executeCommand': { icon: Terminal, color: 'text-lime-400' },
  'deskmation.compression': { icon: Archive, color: 'text-cyan-400' },
  'deskmation.crypto': { icon: Key, color: 'text-yellow-400' },
  'deskmation.desktopNotification': { icon: Bell, color: 'text-pink-400' },
  'deskmation.switch': { icon: Shuffle, color: 'text-amber-400' },
  'deskmation.filter': { icon: Filter, color: 'text-violet-400' },
  'deskmation.itemLists': { icon: ListOrdered, color: 'text-blue-400' },
  'deskmation.wait': { icon: Hourglass, color: 'text-yellow-400' },
  'deskmation.stopAndError': { icon: AlertOctagon, color: 'text-rose-500' },
  'deskmation.spreadsheet': { icon: FileSpreadsheet, color: 'text-emerald-500' },
  'deskmation.htmlExtract': { icon: CodeXml, color: 'text-blue-500' },
  'deskmation.dateTime': { icon: Calendar, color: 'text-teal-400' },
  'deskmation.sqlite': { icon: Database, color: 'text-blue-400' },
  'deskmation.postgres': { icon: Database, color: 'text-indigo-400' },
  'deskmation.mysql': { icon: Database, color: 'text-amber-500' },
  'deskmation.telegram': { icon: Send, color: 'text-sky-400' },
  'deskmation.discord': { icon: MessageCircle, color: 'text-indigo-400' },
  'deskmation.slack': { icon: Hash, color: 'text-emerald-400' },
  'deskmation.emailSend': { icon: Mail, color: 'text-rose-400' },
};

export const renderNodeIcon = (type: string, size = 'w-5 h-5') => {
  const meta = ICON_MAP[type] || { icon: Play, color: 'text-indigo-400' };
  const Icon = meta.icon;
  return <Icon className={`${size} ${meta.color}`} />;
};

export interface CustomNodeData {
  nodeData: WorkflowNode;
  descriptor?: NodeDescriptor;
  status?: 'success' | 'error' | 'running';
}

export const CustomNode = memo(({ data, selected }: NodeProps) => {
  const node = data as unknown as CustomNodeData;
  const descriptor = node?.descriptor;
  const outputs = descriptor?.outputs;

  const isTrigger =
    descriptor?.category === 'trigger' ||
    node?.nodeData?.type === 'deskmation.manualTrigger' ||
    node?.nodeData?.type === 'deskmation.scheduleTrigger' ||
    node?.nodeData?.type === 'deskmation.webhookTrigger' ||
    node?.nodeData?.type === 'deskmation.localFileTrigger';

  const isSinkNode =
    node?.nodeData?.type === 'deskmation.stopAndError' ||
    (Array.isArray(outputs) && outputs.length === 0);

  const renderOutputs = () => {
    if (isSinkNode) return null;

    if (Array.isArray(outputs) && outputs.length > 0) {
      if (outputs.length > 1) {
        return (
          <div className="absolute -right-1.5 top-0 bottom-0 flex flex-col justify-around py-1">
            {outputs.map((portName, idx) => {
              const isPrimary = idx === 0;
              return (
                <div key={`output-handle-${portName}-${idx}`} className="relative flex items-center">
                  <Handle
                    type="source"
                    position={Position.Right}
                    id={`output-${idx}`}
                    className={`!w-2.5 !h-2.5 ${
                      isPrimary ? '!bg-emerald-500' : '!bg-slate-400'
                    } !border-2 !border-slate-900 transition-transform hover:scale-125`}
                  />
                  <span
                    className={`absolute right-2.5 text-[9px] font-semibold ${
                      isPrimary ? 'text-emerald-400' : 'text-slate-400'
                    } pointer-events-none select-none`}
                  >
                    {portName}
                  </span>
                </div>
              );
            })}
          </div>
        );
      }

      // Single output in descriptor
      const portName = outputs[0];
      const showLabel = portName && portName !== 'main';

      if (showLabel) {
        return (
          <div className="absolute -right-1.5 top-0 bottom-0 flex flex-col justify-center">
            <div className="relative flex items-center">
              <Handle
                type="source"
                position={Position.Right}
                id="output-0"
                className="!w-3 !h-3 !bg-emerald-500 !border-2 !border-slate-900 transition-transform hover:scale-125"
              />
              <span className="absolute right-3 text-[10px] font-semibold text-emerald-400 pointer-events-none select-none">
                {portName}
              </span>
            </div>
          </div>
        );
      }

      return (
        <Handle
          type="source"
          position={Position.Right}
          id="output-0"
          className="!w-3 !h-3 !bg-emerald-500 !border-2 !border-slate-900 !-right-1.5 transition-transform hover:scale-125"
        />
      );
    }

    // Default fallback handle when descriptor is not yet loaded
    return (
      <Handle
        type="source"
        position={Position.Right}
        id="output-0"
        className="!w-3 !h-3 !bg-emerald-500 !border-2 !border-slate-900 !-right-1.5 transition-transform hover:scale-125"
      />
    );
  };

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
          {renderNodeIcon(node?.nodeData?.type || '')}
        </div>
        <div className="flex-1 min-w-0">
          <div className="text-sm font-semibold text-slate-100 truncate">
            {node?.nodeData?.name || 'Node'}
          </div>
          <div className="text-xs text-slate-400 truncate">
            {node?.nodeData?.type?.split('.').pop() || 'Action'}
          </div>
        </div>

        {/* Trạng thái thực thi */}
        {node?.status === 'running' && (
          <Loader2 className="w-4 h-4 text-amber-400 animate-spin" />
        )}
        {node?.status === 'success' && (
          <CheckCircle2 className="w-4 h-4 text-emerald-400" />
        )}
        {node?.status === 'error' && (
          <XCircle className="w-4 h-4 text-rose-500" />
        )}
      </div>

      {/* Dynamic Source handles (Output) */}
      {renderOutputs()}
    </div>
  );
});

CustomNode.displayName = 'CustomNode';
