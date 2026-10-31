import React from 'react';
import { Play, Globe, GitBranch, FileText, Edit, Code, Clock, Radio, Plus } from 'lucide-react';
import { NodeDescriptor } from '../types/workflow';

interface SidebarProps {
  descriptors: NodeDescriptor[];
  onAddNode: (type: string) => void;
}

const getCategoryBadge = (category: string) => {
  switch (category) {
    case 'trigger':
      return <span className="px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wider rounded bg-emerald-500/10 text-emerald-400 border border-emerald-500/20">Trigger</span>;
    case 'action':
      return <span className="px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wider rounded bg-sky-500/10 text-sky-400 border border-sky-500/20">Action</span>;
    case 'logic':
      return <span className="px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wider rounded bg-amber-500/10 text-amber-400 border border-amber-500/20">Logic</span>;
    default:
      return <span className="px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wider rounded bg-indigo-500/10 text-indigo-400 border border-indigo-500/20">Node</span>;
  }
};

const getIcon = (type: string) => {
  switch (type) {
    case 'deskmation.manualTrigger':
      return <Play className="w-4 h-4 text-emerald-400" />;
    case 'deskmation.scheduleTrigger':
      return <Clock className="w-4 h-4 text-emerald-400" />;
    case 'deskmation.webhookTrigger':
      return <Radio className="w-4 h-4 text-emerald-400" />;
    case 'deskmation.httpRequest':
      return <Globe className="w-4 h-4 text-sky-400" />;
    case 'deskmation.if':
      return <GitBranch className="w-4 h-4 text-amber-400" />;
    case 'deskmation.fileSystem':
      return <FileText className="w-4 h-4 text-purple-400" />;
    case 'deskmation.setFields':
      return <Edit className="w-4 h-4 text-teal-400" />;
    case 'deskmation.code':
      return <Code className="w-4 h-4 text-orange-400" />;
    default:
      return <Play className="w-4 h-4 text-indigo-400" />;
  }
};

export const Sidebar: React.FC<SidebarProps> = ({ descriptors, onAddNode }) => {
  return (
    <aside className="w-64 border-r border-slate-800 bg-slate-950/60 backdrop-blur-md p-4 flex flex-col gap-4 select-none">
      <div className="flex items-center justify-between">
        <h2 className="text-xs font-bold uppercase tracking-wider text-slate-400">Nodes Catalog</h2>
        <span className="text-xs text-slate-500">{descriptors.length} available</span>
      </div>

      <div className="flex flex-col gap-2 overflow-y-auto">
        {descriptors.map((desc) => (
          <div
            key={desc.type}
            onClick={() => onAddNode(desc.type)}
            className="group flex flex-col gap-1 p-3 rounded-lg border border-slate-800/80 bg-slate-900/60 hover:bg-slate-900 hover:border-slate-700 cursor-pointer transition-all"
          >
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                <div className="p-1.5 rounded-md bg-slate-800 border border-slate-700/50">
                  {getIcon(desc.type)}
                </div>
                <span className="text-sm font-medium text-slate-200 group-hover:text-white">
                  {desc.name}
                </span>
              </div>
              <Plus className="w-4 h-4 text-slate-500 group-hover:text-sky-400 transition-colors" />
            </div>

            <div className="flex items-center justify-between mt-1">
              <p className="text-xs text-slate-400 line-clamp-1">{desc.description}</p>
              {getCategoryBadge(desc.category)}
            </div>
          </div>
        ))}
      </div>
    </aside>
  );
};
