import { t } from "../../i18n";
import { Button } from '../ui/Button';
import React, { useState, useMemo, useRef } from 'react';
import {
  Workflow as WorkflowIcon,
  Plus,
  Search,
  Upload,
  Download,
  Copy,
  Trash2,
  ExternalLink,
  CheckCircle2,
  Zap,
  Activity,
  Layers,
  Clock,
} from 'lucide-react';
import { Workflow } from '../../types/workflow';

interface WorkflowsTabProps {
  workflows: Workflow[];
  onOpenWorkflow: (workflow: Workflow) => void;
  onCreateWorkflow: () => void;
  onDeleteWorkflow: (id: string) => void;
  onDuplicateWorkflow: (workflow: Workflow) => void;
  onToggleActive: (workflow: Workflow) => void;
  onImportWorkflow: (jsonText: string) => void;
  onExportWorkflow: (workflow: Workflow) => void;
}

export const WorkflowsTab: React.FC<WorkflowsTabProps> = ({
  workflows,
  onOpenWorkflow,
  onCreateWorkflow,
  onDeleteWorkflow,
  onDuplicateWorkflow,
  onToggleActive,
  onImportWorkflow,
  onExportWorkflow,
}) => {
  const [searchQuery, setSearchQuery] = useState('');
  const [filterStatus, setFilterStatus] = useState<'all' | 'active' | 'inactive'>('all');
  const fileInputRef = useRef<HTMLInputElement>(null);
  const importRef = useRef(onImportWorkflow);
  importRef.current = onImportWorkflow;

  const activeCount = useMemo(() => workflows.filter((w) => w.active).length, [workflows]);

  const filteredWorkflows = useMemo(() => {
    return workflows.filter((w) => {
      const matchesSearch = (w.name || '').toLowerCase().includes(searchQuery.toLowerCase());
      if (filterStatus === 'active') return matchesSearch && w.active;
      if (filterStatus === 'inactive') return matchesSearch && !w.active;
      return matchesSearch;
    });
  }, [workflows, searchQuery, filterStatus]);

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;

    void file.text().then((content) => importRef.current(content)).catch(() => {
      alert(t("workflowsTab.theFileCouldnTBeReadCheckThatYou"));
    });
    e.target.value = '';
  };

  const formatDate = (dateStr?: string) => {
    if (!dateStr) return 'Recently';
    try {
      const d = new Date(dateStr);
      if (isNaN(d.getTime())) return 'Recently';
      return d.toLocaleDateString(undefined, {
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
      });
    } catch {
      return 'Recently';
    }
  };

  return (
    <div role="region" aria-label={t("workflowsTab.workflowList")} tabIndex={0} className="flex-1 flex flex-col h-full min-h-0 overflow-y-auto custom-scrollbar px-8 py-6">
      {/* Hidden file input for import */}
      <input
        type="file"
        ref={fileInputRef}
        onChange={handleFileChange}
        accept=".json"
        className="hidden"
      />

      {/* Top Section: Title & Actions */}
      <div className="flex items-center justify-between pb-6 border-b border-slate-800/80">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-white flex items-center gap-2.5">
            <WorkflowIcon className="w-6 h-6 text-indigo-400" />
            <span>{t("workflowsTab.workflows")}</span>
          </h1>
          <p className="text-xs text-slate-400 mt-1">{t("workflowsTab.manageScheduleAndAutomateTasksWithVisualFlowWorkflows")}</p>
        </div>

        <div className="flex items-center gap-3">
          <Button variant="secondary" size="sm" onClick={() => fileInputRef.current?.click()}>
            <Upload className="w-3.5 h-3.5 text-sky-400" />
            <span>{t("workflowsTab.import")}</span>
          </Button>

          <Button variant="primary" size="sm" onClick={onCreateWorkflow}>
            <Plus className="w-4 h-4" />
            <span>{t("workflowsTab.addWorkflow")}</span>
          </Button>
        </div>
      </div>

      {/* Metrics Row */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4 my-6">
        <div className="bg-slate-900/60 border border-slate-800/80 rounded-xl p-4 flex items-center justify-between">
          <div>
            <span className="text-xs font-medium text-slate-400">{t("workflowsTab.totalWorkflows")}</span>
            <div className="text-2xl font-bold text-white mt-0.5">{workflows.length}</div>
          </div>
          <div className="w-10 h-10 rounded-lg bg-indigo-500/10 border border-indigo-500/20 flex items-center justify-center text-indigo-400">
            <Layers className="w-5 h-5" />
          </div>
        </div>

        <div className="bg-slate-900/60 border border-slate-800/80 rounded-xl p-4 flex items-center justify-between">
          <div>
            <span className="text-xs font-medium text-slate-400">{t("workflowsTab.activeBackgroundTriggers")}</span>
            <div className="text-2xl font-bold text-emerald-400 mt-0.5 flex items-center gap-2">
              <span>{activeCount}</span>
              {activeCount > 0 && (
                <span className="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-semibold bg-emerald-500/20 text-emerald-300 border border-emerald-500/30">
                  <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 mr-1 animate-pulse" />{t("workflowsTab.online")}</span>
              )}
            </div>
          </div>
          <div className="w-10 h-10 rounded-lg bg-emerald-500/10 border border-emerald-500/20 flex items-center justify-center text-emerald-400">
            <Zap className="w-5 h-5" />
          </div>
        </div>

        <div className="bg-slate-900/60 border border-slate-800/80 rounded-xl p-4 flex items-center justify-between">
          <div>
            <span className="text-xs font-medium text-slate-400">{t("workflowsTab.executionMode")}</span>
            <div className="text-sm font-semibold text-sky-400 mt-1">{t("workflowsTab.localPrivateCleanRoom")}</div>
          </div>
          <div className="w-10 h-10 rounded-lg bg-sky-500/10 border border-sky-500/20 flex items-center justify-center text-sky-400">
            <Activity className="w-5 h-5" />
          </div>
        </div>
      </div>

      {/* Search & Filters */}
      <div className="flex items-center justify-between gap-4 mb-4">
        <div className="relative flex-1 max-w-md">
          <Search className="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-slate-500" />
          <input
            type="text"
            placeholder={t("workflowsTab.searchWorkflowsByName")}
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            className="w-full bg-slate-900/80 border border-slate-800 rounded-lg pl-9 pr-4 py-2 text-xs text-white placeholder-slate-500 focus:outline-none focus:border-indigo-500 transition-all"
          />
        </div>

        <div className="flex items-center gap-1 bg-slate-900/80 p-1 rounded-lg border border-slate-800">
          <Button
            variant={filterStatus === 'all' ? 'primary' : 'ghost'}
            size="sm"
            aria-pressed={filterStatus === 'all'}
            onClick={() => setFilterStatus('all')}
          >{t("workflowsTab.all")}{workflows.length})
          </Button>
          <Button
            variant={filterStatus === 'active' ? 'primary' : 'ghost'}
            size="sm"
            aria-pressed={filterStatus === 'active'}
            onClick={() => setFilterStatus('active')}
          >{t("workflowsTab.active")}{activeCount})
          </Button>
          <Button
            variant={filterStatus === 'inactive' ? 'primary' : 'ghost'}
            size="sm"
            aria-pressed={filterStatus === 'inactive'}
            onClick={() => setFilterStatus('inactive')}
          >{t("workflowsTab.inactive")}{workflows.length - activeCount})
          </Button>
        </div>
      </div>

      {/* Workflows List */}
      {filteredWorkflows.length === 0 ? (
        <div className="flex-1 flex flex-col items-center justify-center py-16 border border-dashed border-slate-800 rounded-2xl bg-slate-900/20 text-center">
          <div className="w-14 h-14 rounded-2xl bg-slate-900 border border-slate-800 flex items-center justify-center text-slate-500 mb-4">
            <WorkflowIcon className="w-7 h-7" />
          </div>
          <h3 className="text-base font-semibold text-white">{t("workflowsTab.noWorkflowsFound")}</h3>
          <p className="text-xs text-slate-400 max-w-sm mt-1 mb-6">
            {searchQuery
              ? t("workflowsTab.noWorkflowsMatchedTryClearingSearchFilter", { p0: searchQuery })
              : t("workflowsTab.createYourFirstWorkflowOrImportFromAnN8n")}
          </p>
          <Button variant="primary" size="sm" onClick={onCreateWorkflow}>
            <Plus className="w-4 h-4" />
            <span>{t("workflowsTab.createNewWorkflow")}</span>
          </Button>
        </div>
      ) : (
        <div className="shrink-0 bg-slate-900/40 border border-slate-800/80 rounded-xl overflow-hidden divide-y divide-slate-800/80">
          {filteredWorkflows.map((wf) => {
            const nodeCount = wf.nodes?.length || 0;
            const nodeTypes = Array.from(new Set(wf.nodes?.map((n) => n.name) || [])).slice(0, 4);

            return (
              <div
                key={wf.id}
                className="group flex items-center justify-between p-4 hover:bg-slate-800/30 transition-all"
              >
                {/* Left: Workflow Info */}
                <div
                  onClick={() => onOpenWorkflow(wf)}
                  className="flex items-center gap-4 flex-1 cursor-pointer pr-4 min-w-0"
                >
                  <div className="w-10 h-10 rounded-xl bg-slate-800/80 border border-slate-700/60 flex items-center justify-center text-indigo-400 group-hover:border-indigo-500/50 group-hover:bg-indigo-500/10 transition-all flex-shrink-0">
                    <WorkflowIcon className="w-5 h-5" />
                  </div>

                  <div className="min-w-0">
                    <div className="flex items-center gap-2.5">
                      <h4 className="font-semibold text-sm text-slate-100 group-hover:text-indigo-300 transition-all truncate">
                        {wf.name || 'Untitled Workflow'}
                      </h4>
                      {wf.active && (
                        <span className="flex-shrink-0 inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-medium bg-emerald-500/10 text-emerald-400 border border-emerald-500/30">{t("workflowsTab.active2")}</span>
                      )}
                    </div>

                    {/* Nodes preview */}
                    <div className="flex items-center gap-2 mt-1 flex-wrap">
                      <span className="text-[11px] text-slate-500 flex items-center gap-1">
                        <Layers className="w-3 h-3" />
                        {nodeCount} {nodeCount === 1 ? t("workflowsTab.node") : t("workflowsTab.nodes")}
                      </span>

                      {nodeTypes.length > 0 && (
                        <>
                          <span className="text-slate-700">•</span>
                          <div className="flex items-center gap-1.5 flex-wrap">
                            {nodeTypes.map((nt, i) => (
                              <span
                                key={i}
                                className="px-1.5 py-0.5 text-[10px] rounded bg-slate-800 text-slate-400 border border-slate-700/50"
                              >
                                {nt}
                              </span>
                            ))}
                            {(wf.nodes?.length || 0) > 4 && (
                              <span className="text-[10px] text-slate-500">
                                +{(wf.nodes?.length || 0) - 4}{t("workflowsTab.more")}</span>
                            )}
                          </div>
                        </>
                      )}
                    </div>
                  </div>
                </div>

                {/* Right: Active Switch & Actions */}
                <div className="flex items-center gap-4 flex-shrink-0">
                  <div className="text-right hidden sm:block">
                    <span className="text-[11px] text-slate-500 flex items-center gap-1 justify-end">
                      <Clock className="w-3 h-3" />
                      {formatDate(wf.updatedAt || wf.createdAt)}
                    </span>
                  </div>

                  {/* Active Toggle Switch */}
                  <Button
                    variant="ghost"
                    size="sm"
                    role="switch"
                    aria-label={t("workflowsTab.activateWorkflow", { p0: wf.name })}
                    aria-checked={wf.active}
                    onClick={(e) => {
                      e.stopPropagation();
                      onToggleActive(wf);
                    }}
                    title={
                      wf.active
                        ? t("workflowsTab.activeBackgroundTriggersRunningClickToDeactivate")
                        : t("workflowsTab.inactiveClickToActivateBackgroundTriggers")
                    }
                  >
                    <span
                      aria-hidden="true"
                      className={`relative inline-flex h-6 w-11 items-center rounded-full transition-colors cursor-pointer border ${
                        wf.active
                          ? 'bg-emerald-600 border-emerald-500'
                          : 'bg-slate-800 border-slate-700 hover:bg-slate-700'
                      }`}
                    >
                      <span
                        className={`inline-block h-4 w-4 transform rounded-full bg-white transition-transform ${
                          wf.active ? 'translate-x-6' : 'translate-x-1'
                        }`}
                      />
                    </span>
                  </Button>

                  <div className="h-4 w-px bg-slate-800" />

                  {/* Action Buttons */}
                  <div className="flex items-center gap-1">
                    <Button
                      variant="ghost"
                      size="icon"
                      aria-label={t("workflowsTab.openWorkflow", { p0: wf.name })}
                      onClick={() => onOpenWorkflow(wf)}
                      title={t("workflowsTab.openInCanvasEditor")}
                    >
                      <ExternalLink className="w-4 h-4" />
                    </Button>

                    <Button
                      variant="ghost"
                      size="icon"
                      aria-label={t("workflowsTab.duplicateWorkflow", { p0: wf.name })}
                      onClick={() => onDuplicateWorkflow(wf)}
                      title={t("workflowsTab.duplicateWorkflow2")}
                    >
                      <Copy className="w-4 h-4" />
                    </Button>

                    <Button
                      variant="ghost"
                      size="icon"
                      aria-label={t("workflowsTab.exportWorkflow", { p0: wf.name })}
                      onClick={() => onExportWorkflow(wf)}
                      title={t("workflowsTab.exportJson")}
                    >
                      <Download className="w-4 h-4" />
                    </Button>

                    <Button
                      variant="danger"
                      size="icon"
                      aria-label={t("workflowsTab.deleteWorkflow", { p0: wf.name })}
                      onClick={() => {
                        if (confirm(t("workflowsTab.areYouSureYouWantToDeleteWorkflow", { p0: wf.name }))) {
                          onDeleteWorkflow(wf.id);
                        }
                      }}
                      title={t("workflowsTab.deleteWorkflow2")}
                    >
                      <Trash2 className="w-4 h-4" />
                    </Button>
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
};

