import React, { useState, useEffect, useMemo } from 'react';
import {
  Activity,
  CheckCircle2,
  XCircle,
  Clock,
  RefreshCw,
  Trash2,
  Eye,
  Search,
  Filter,
  X,
  Workflow as WorkflowIcon,
} from 'lucide-react';
import { ExecutionSummary, ExecutionResult } from '../../types/workflow';

interface ExecutionsTabProps {
  onOpenWorkflowById?: (workflowId: string) => void;
}

export const ExecutionsTab: React.FC<ExecutionsTabProps> = ({ onOpenWorkflowById }) => {
  const [executions, setExecutions] = useState<ExecutionSummary[]>([]);
  const [loading, setLoading] = useState(false);
  const [statusFilter, setStatusFilter] = useState<'all' | 'success' | 'error'>('all');
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedExecution, setSelectedExecution] = useState<ExecutionResult | null>(null);
  const [inspectLoading, setInspectLoading] = useState(false);

  const fetchExecutions = async () => {
    setLoading(true);
    try {
      // @ts-ignore
      if (window.go?.main?.App?.ListExecutions) {
        // @ts-ignore
        const list = await window.go.main.App.ListExecutions(100);
        setExecutions(list || []);
      }
    } catch (err) {
      console.error('Failed to load executions:', err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchExecutions();
  }, []);

  const handleClear = async () => {
    if (!confirm('Are you sure you want to clear all execution history?')) return;
    try {
      // @ts-ignore
      if (window.go?.main?.App?.ClearExecutions) {
        // @ts-ignore
        await window.go.main.App.ClearExecutions();
        setExecutions([]);
      }
    } catch (err) {
      console.error('Failed to clear executions:', err);
    }
  };

  const handleInspect = async (executionId: string) => {
    setInspectLoading(true);
    try {
      // @ts-ignore
      if (window.go?.main?.App?.GetExecution) {
        // @ts-ignore
        const res = await window.go.main.App.GetExecution(executionId);
        setSelectedExecution(res);
      }
    } catch (err) {
      console.error('Failed to fetch execution detail:', err);
    } finally {
      setInspectLoading(false);
    }
  };

  const filteredExecutions = useMemo(() => {
    return executions.filter((ex) => {
      const matchSearch =
        (ex.workflowName || '').toLowerCase().includes(searchQuery.toLowerCase()) ||
        ex.executionId.toLowerCase().includes(searchQuery.toLowerCase());
      if (statusFilter === 'success') return matchSearch && ex.status === 'success';
      if (statusFilter === 'error') return matchSearch && ex.status === 'error';
      return matchSearch;
    });
  }, [executions, searchQuery, statusFilter]);

  const formatDuration = (ms: number) => {
    if (ms < 1000) return `${ms}ms`;
    return `${(ms / 1000).toFixed(2)}s`;
  };

  const formatTimestamp = (dateStr: string) => {
    try {
      const d = new Date(dateStr);
      if (isNaN(d.getTime())) return dateStr;
      return d.toLocaleString(undefined, {
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
      });
    } catch {
      return dateStr;
    }
  };

  return (
    <div className="flex-1 flex flex-col h-full overflow-y-auto px-8 py-6 relative">
      {/* Header */}
      <div className="flex items-center justify-between pb-6 border-b border-slate-800/80">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-white flex items-center gap-2.5">
            <Activity className="w-6 h-6 text-sky-400" />
            <span>Executions</span>
          </h1>
          <p className="text-xs text-slate-400 mt-1">
            Real-time execution log and output records for manual, cron, and webhook runs
          </p>
        </div>

        <div className="flex items-center gap-3">
          <button
            onClick={fetchExecutions}
            disabled={loading}
            className="flex items-center gap-2 px-3.5 py-2 rounded-lg text-xs font-medium text-slate-300 hover:text-white bg-slate-900 hover:bg-slate-800 border border-slate-800 transition-all cursor-pointer"
          >
            <RefreshCw className={`w-3.5 h-3.5 text-sky-400 ${loading ? 'animate-spin' : ''}`} />
            <span>Refresh</span>
          </button>

          {executions.length > 0 && (
            <button
              onClick={handleClear}
              className="flex items-center gap-2 px-3.5 py-2 rounded-lg text-xs font-medium text-rose-300 hover:text-white bg-rose-500/10 hover:bg-rose-600/30 border border-rose-500/30 transition-all cursor-pointer"
            >
              <Trash2 className="w-3.5 h-3.5" />
              <span>Clear History</span>
            </button>
          )}
        </div>
      </div>

      {/* Search & Filters */}
      <div className="flex items-center justify-between gap-4 my-6">
        <div className="relative flex-1 max-w-md">
          <Search className="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-slate-500" />
          <input
            type="text"
            placeholder="Search by workflow name or execution ID..."
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            className="w-full bg-slate-900/80 border border-slate-800 rounded-lg pl-9 pr-4 py-2 text-xs text-white placeholder-slate-500 focus:outline-none focus:border-sky-500 transition-all"
          />
        </div>

        <div className="flex items-center gap-1 bg-slate-900/80 p-1 rounded-lg border border-slate-800">
          <button
            onClick={() => setStatusFilter('all')}
            className={`px-3 py-1 rounded text-xs font-medium transition-all cursor-pointer ${
              statusFilter === 'all' ? 'bg-sky-600 text-white shadow-sm' : 'text-slate-400 hover:text-white'
            }`}
          >
            All ({executions.length})
          </button>
          <button
            onClick={() => setStatusFilter('success')}
            className={`px-3 py-1 rounded text-xs font-medium transition-all cursor-pointer ${
              statusFilter === 'success' ? 'bg-emerald-600 text-white shadow-sm' : 'text-slate-400 hover:text-white'
            }`}
          >
            Success
          </button>
          <button
            onClick={() => setStatusFilter('error')}
            className={`px-3 py-1 rounded text-xs font-medium transition-all cursor-pointer ${
              statusFilter === 'error' ? 'bg-rose-600 text-white shadow-sm' : 'text-slate-400 hover:text-white'
            }`}
          >
            Error
          </button>
        </div>
      </div>

      {/* Executions Table */}
      {filteredExecutions.length === 0 ? (
        <div className="flex-1 flex flex-col items-center justify-center py-16 border border-dashed border-slate-800 rounded-2xl bg-slate-900/20 text-center">
          <div className="w-14 h-14 rounded-2xl bg-slate-900 border border-slate-800 flex items-center justify-center text-slate-500 mb-4">
            <Activity className="w-7 h-7" />
          </div>
          <h3 className="text-base font-semibold text-white">No executions recorded</h3>
          <p className="text-xs text-slate-400 max-w-sm mt-1">
            Trigger a workflow manually or wait for background cron/webhooks to run.
          </p>
        </div>
      ) : (
        <div className="bg-slate-900/40 border border-slate-800/80 rounded-xl overflow-hidden">
          <table className="w-full text-left text-xs">
            <thead className="bg-slate-900/80 text-slate-400 uppercase font-semibold border-b border-slate-800/80">
              <tr>
                <th className="py-3 px-4">Status</th>
                <th className="py-3 px-4">Workflow</th>
                <th className="py-3 px-4">Started</th>
                <th className="py-3 px-4">Duration</th>
                <th className="py-3 px-4">Execution ID</th>
                <th className="py-3 px-4 text-right">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60">
              {filteredExecutions.map((ex) => (
                <tr key={ex.executionId} className="hover:bg-slate-800/30 transition-colors">
                  <td className="py-3 px-4">
                    <span
                      className={`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[11px] font-semibold border ${
                        ex.status === 'success'
                          ? 'bg-emerald-500/10 text-emerald-400 border-emerald-500/30'
                          : ex.status === 'error'
                          ? 'bg-rose-500/10 text-rose-400 border-rose-500/30'
                          : 'bg-amber-500/10 text-amber-400 border-amber-500/30'
                      }`}
                    >
                      {ex.status === 'success' && <CheckCircle2 className="w-3.5 h-3.5" />}
                      {ex.status === 'error' && <XCircle className="w-3.5 h-3.5" />}
                      <span className="capitalize">{ex.status}</span>
                    </span>
                  </td>

                  <td className="py-3 px-4 font-medium text-slate-200">
                    <button
                      onClick={() => onOpenWorkflowById && onOpenWorkflowById(ex.workflowId)}
                      className="hover:text-indigo-400 transition-colors flex items-center gap-1.5 text-left cursor-pointer"
                    >
                      <WorkflowIcon className="w-3.5 h-3.5 text-slate-500" />
                      <span>{ex.workflowName || ex.workflowId}</span>
                    </button>
                  </td>

                  <td className="py-3 px-4 text-slate-400">{formatTimestamp(ex.startedAt)}</td>

                  <td className="py-3 px-4 text-slate-400 font-mono flex items-center gap-1 mt-1">
                    <Clock className="w-3 h-3 text-slate-500" />
                    <span>{formatDuration(ex.durationMs)}</span>
                  </td>

                  <td className="py-3 px-4 text-slate-500 font-mono text-[11px]">
                    {ex.executionId.slice(0, 12)}...
                  </td>

                  <td className="py-3 px-4 text-right">
                    <button
                      onClick={() => handleInspect(ex.executionId)}
                      className="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-xs font-medium text-sky-300 hover:text-white bg-sky-500/10 hover:bg-sky-600/30 border border-sky-500/30 transition-all cursor-pointer"
                    >
                      <Eye className="w-3.5 h-3.5" />
                      <span>Inspect</span>
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {/* Inspect Modal Drawer */}
      {selectedExecution && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/70 backdrop-blur-sm p-6">
          <div className="bg-slate-900 border border-slate-700/80 rounded-2xl max-w-3xl w-full max-h-[85vh] flex flex-col shadow-2xl overflow-hidden">
            {/* Modal Header */}
            <div className="px-6 py-4 border-b border-slate-800 flex items-center justify-between">
              <div className="flex items-center gap-3">
                <span
                  className={`px-2.5 py-0.5 rounded text-xs font-semibold ${
                    selectedExecution.status === 'success'
                      ? 'bg-emerald-500/20 text-emerald-400'
                      : 'bg-rose-500/20 text-rose-400'
                  }`}
                >
                  {selectedExecution.status.toUpperCase()}
                </span>
                <span className="font-semibold text-white text-sm">
                  Execution #{selectedExecution.executionId}
                </span>
              </div>
              <button
                onClick={() => setSelectedExecution(null)}
                className="text-slate-400 hover:text-white p-1 rounded-lg hover:bg-slate-800 cursor-pointer"
              >
                <X className="w-5 h-5" />
              </button>
            </div>

            {/* Modal Content */}
            <div className="p-6 overflow-y-auto flex-1 flex flex-col gap-4">
              {selectedExecution.error && (
                <div className="p-3 rounded-lg bg-rose-500/10 border border-rose-500/30 text-rose-300 text-xs">
                  <span className="font-bold">Error:</span> {selectedExecution.error}
                </div>
              )}

              <div>
                <h4 className="text-xs font-bold text-slate-400 uppercase tracking-wider mb-2">
                  Node Output Packets ({Object.keys(selectedExecution.nodeResults || {}).length} nodes)
                </h4>
                <div className="space-y-3">
                  {Object.entries(selectedExecution.nodeResults || {}).map(([nodeId, res]) => (
                    <div
                      key={nodeId}
                      className="border border-slate-800 rounded-lg p-3 bg-slate-950/60"
                    >
                      <div className="flex items-center justify-between mb-2">
                        <span className="font-medium text-xs text-white">
                          {res.nodeName} <span className="text-slate-500 font-mono text-[10px]">({nodeId})</span>
                        </span>
                        <span
                          className={`text-[10px] px-2 py-0.5 rounded font-semibold ${
                            res.status === 'success'
                              ? 'bg-emerald-500/20 text-emerald-400'
                              : 'bg-rose-500/20 text-rose-400'
                          }`}
                        >
                          {res.status}
                        </span>
                      </div>
                      <pre className="text-[11px] font-mono text-emerald-300 bg-slate-950 p-2.5 rounded border border-slate-800/80 overflow-x-auto max-h-40">
                        {JSON.stringify(res.data, null, 2)}
                      </pre>
                      {res.error && (
                        <div className="mt-2 text-[11px] text-rose-400 bg-rose-500/5 p-2 rounded">
                          {res.error}
                        </div>
                      )}
                    </div>
                  ))}
                </div>
              </div>
            </div>

            {/* Modal Footer */}
            <div className="px-6 py-3 border-t border-slate-800 flex justify-end">
              <button
                onClick={() => setSelectedExecution(null)}
                className="px-4 py-1.5 rounded-lg text-xs font-medium bg-slate-800 text-white hover:bg-slate-700 cursor-pointer"
              >
                Close
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

