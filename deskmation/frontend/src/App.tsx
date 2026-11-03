import React, { useState, useEffect, useCallback } from 'react';
import {
  Node,
  Edge,
  applyNodeChanges,
  applyEdgeChanges,
  addEdge,
  OnNodesChange,
  OnEdgesChange,
  OnConnect,
  NodeMouseHandler,
} from '@xyflow/react';
import { Header } from './components/Header';
import { Sidebar } from './components/Sidebar';
import { Canvas } from './components/Canvas';
import { PropertyPanel } from './components/PropertyPanel';
import { CredentialsModal } from './components/CredentialsModal';
import { SettingsModal } from './components/SettingsModal';
import { DashboardLayout } from './components/dashboard/DashboardLayout';
import {
  NodeDescriptor,
  Workflow,
  WorkflowNode,
  ExecutionResult,
  DashboardTab,
  AppView,
} from './types/workflow';

const defaultWorkflow: Workflow = {
  id: 'wf_default',
  name: 'My Workflow',
  active: false,
  nodes: [
    {
      id: 'node_1',
      name: 'Manual Trigger',
      type: 'deskmation.manualTrigger',
      typeVersion: 1,
      position: { x: 120, y: 220 },
      parameters: {},
    },
    {
      id: 'node_2',
      name: 'HTTP Request',
      type: 'deskmation.httpRequest',
      typeVersion: 1,
      position: { x: 440, y: 220 },
      parameters: { url: 'https://httpbin.org/json', method: 'GET' },
    },
  ],
  connections: {
    node_1: { main: [[{ node: 'node_2', type: 'main', index: 0 }]] },
  },
};

export default function App() {
  const [currentView, setCurrentView] = useState<AppView>('dashboard');
  const [activeDashboardTab, setActiveDashboardTab] = useState<DashboardTab>('workflows');
  const [workflows, setWorkflows] = useState<Workflow[]>([]);
  const [workflow, setWorkflow] = useState<Workflow>(defaultWorkflow);
  const [descriptors, setDescriptors] = useState<NodeDescriptor[]>([]);
  const [nodes, setNodes] = useState<Node[]>([]);
  const [edges, setEdges] = useState<Edge[]>([]);
  const [isRunning, setIsRunning] = useState(false);
  const [executionResult, setExecutionResult] = useState<ExecutionResult | null>(null);
  const [selectedNode, setSelectedNode] = useState<WorkflowNode | null>(null);
  const [isCredsModalOpen, setIsCredsModalOpen] = useState(false);
  const [isSettingsOpen, setIsSettingsOpen] = useState(false);

  // Load workflows list from Wails backend
  const refreshWorkflowsList = useCallback(async () => {
    try {
      // @ts-ignore
      if (window.go?.main?.App?.ListWorkflows) {
        // @ts-ignore
        const list = await window.go.main.App.ListWorkflows();
        if (list && list.length > 0) {
          setWorkflows(list);
          return list;
        } else {
          // @ts-ignore
          const def = await window.go.main.App.GetDefaultWorkflow();
          if (def) {
            setWorkflows([def]);
            return [def];
          }
        }
      } else {
        // Fallback for web browser dev mode
        const saved = localStorage.getItem('deskmation_workflows');
        if (saved) {
          const parsed = JSON.parse(saved);
          setWorkflows(parsed);
          return parsed;
        } else {
          setWorkflows([defaultWorkflow]);
          return [defaultWorkflow];
        }
      }
    } catch (err) {
      console.warn('Failed to load workflows:', err);
    }
    return [];
  }, []);

  // Initialize and load descriptors and workflows
  useEffect(() => {
    async function initData() {
      try {
        // @ts-ignore
        if (window.go?.main?.App) {
          // @ts-ignore
          const availableNodes = await window.go.main.App.GetAvailableNodes();
          if (availableNodes?.length) setDescriptors(availableNodes);
        }
        await refreshWorkflowsList();
      } catch (err) {
        console.warn('Backend not ready yet:', err);
      }
    }
    initData();
  }, [refreshWorkflowsList]);

  // Convert Workflow Model to React Flow Nodes & Edges
  const loadWorkflowToCanvas = useCallback((wf: Workflow) => {
    const flowNodes: Node[] = (wf.nodes || []).map((n) => ({
      id: n.id,
      type: 'custom',
      position: { x: n.position.x, y: n.position.y },
      data: {
        nodeData: n,
        status: undefined,
      },
    }));

    const flowEdges: Edge[] = [];
    Object.entries(wf.connections || {}).forEach(([sourceNode, outputMap]) => {
      Object.entries(outputMap).forEach(([outputType, targetLists]) => {
        targetLists.forEach((targets, outputIndex) => {
          targets.forEach((target) => {
            flowEdges.push({
              id: `e-${sourceNode}-${outputIndex}-${target.node}`,
              source: sourceNode,
              sourceHandle: `output-${outputIndex}`,
              target: target.node,
              animated: true,
              style: {
                stroke: outputIndex === 1 ? '#f43f5e' : '#38bdf8',
                strokeWidth: 2,
              },
            });
          });
        });
      });
    });

    setNodes(flowNodes);
    setEdges(flowEdges);
    setSelectedNode(null);
    setExecutionResult(null);
  }, []);

  // Serialize current canvas state to Workflow object
  const getSerializedWorkflow = useCallback((): Workflow => {
    const newConnections: Record<string, Record<string, any[][]>> = {};
    edges.forEach((edge) => {
      const outputIndex = edge.sourceHandle === 'output-1' ? 1 : 0;
      if (!newConnections[edge.source]) {
        newConnections[edge.source] = { main: [] };
      }
      while (newConnections[edge.source].main.length <= outputIndex) {
        newConnections[edge.source].main.push([]);
      }
      newConnections[edge.source].main[outputIndex].push({
        node: edge.target,
        type: 'main',
        index: 0,
      });
    });

    return {
      ...workflow,
      nodes: nodes.map((n) => ({
        ...((n.data as any)?.nodeData || {}),
        position: n.position,
      })),
      connections: newConnections,
      updatedAt: new Date().toISOString(),
    };
  }, [edges, nodes, workflow]);

  // Open a specific workflow in Canvas Editor
  const handleOpenWorkflow = (wf: Workflow) => {
    setWorkflow(wf);
    loadWorkflowToCanvas(wf);
    setCurrentView('editor');
  };

  // Open a workflow by its ID (e.g. from Executions tab)
  const handleOpenWorkflowById = async (workflowId: string) => {
    const found = workflows.find((w) => w.id === workflowId);
    if (found) {
      handleOpenWorkflow(found);
      return;
    }
    try {
      // @ts-ignore
      if (window.go?.main?.App?.GetWorkflow) {
        // @ts-ignore
        const wf = await window.go.main.App.GetWorkflow(workflowId);
        if (wf) {
          handleOpenWorkflow(wf);
        }
      }
    } catch (err) {
      console.error('Failed to open workflow by ID:', err);
    }
  };

  // Create a brand new workflow and open in Editor
  const handleCreateWorkflow = async () => {
    const newId = `wf_${Date.now()}`;
    const newWf: Workflow = {
      id: newId,
      name: 'Untitled Workflow',
      active: false,
      nodes: [
        {
          id: 'node_1',
          name: 'Manual Trigger',
          type: 'deskmation.manualTrigger',
          typeVersion: 1,
          position: { x: 200, y: 220 },
          parameters: {},
        },
      ],
      connections: {},
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
    };

    try {
      // @ts-ignore
      if (window.go?.main?.App?.SaveWorkflow) {
        // @ts-ignore
        await window.go.main.App.SaveWorkflow(newWf);
      }
      setWorkflows((prev) => [newWf, ...prev]);
      handleOpenWorkflow(newWf);
    } catch (err) {
      console.error('Failed to create workflow:', err);
    }
  };

  // Delete workflow
  const handleDeleteWorkflow = async (id: string) => {
    try {
      // @ts-ignore
      if (window.go?.main?.App?.DeleteWorkflow) {
        // @ts-ignore
        await window.go.main.App.DeleteWorkflow(id);
      }
      setWorkflows((prev) => prev.filter((w) => w.id !== id));
    } catch (err) {
      console.error('Failed to delete workflow:', err);
    }
  };

  // Duplicate workflow
  const handleDuplicateWorkflow = async (wf: Workflow) => {
    const cloneId = `wf_${Date.now()}`;
    const clone: Workflow = {
      ...wf,
      id: cloneId,
      name: `${wf.name} (Copy)`,
      active: false,
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
    };

    try {
      // @ts-ignore
      if (window.go?.main?.App?.SaveWorkflow) {
        // @ts-ignore
        await window.go.main.App.SaveWorkflow(clone);
      }
      setWorkflows((prev) => [clone, ...prev]);
    } catch (err) {
      console.error('Failed to duplicate workflow:', err);
    }
  };

  // Toggle active directly from Dashboard
  const handleToggleWorkflowActive = async (wf: Workflow) => {
    const updated: Workflow = {
      ...wf,
      active: !wf.active,
      updatedAt: new Date().toISOString(),
    };

    try {
      // @ts-ignore
      if (window.go?.main?.App?.SaveWorkflow) {
        // @ts-ignore
        await window.go.main.App.SaveWorkflow(updated);
      }
      setWorkflows((prev) => prev.map((w) => (w.id === updated.id ? updated : w)));
      if (workflow.id === updated.id) {
        setWorkflow(updated);
      }
    } catch (err) {
      console.error('Failed to toggle workflow active:', err);
    }
  };

  // Save current workflow to SQLite
  const handleSaveWorkflow = async () => {
    const currentWf = getSerializedWorkflow();
    setWorkflow(currentWf);

    try {
      // @ts-ignore
      if (window.go?.main?.App?.SaveWorkflow) {
        // @ts-ignore
        await window.go.main.App.SaveWorkflow(currentWf);
      } else {
        localStorage.setItem(`wf_${currentWf.id}`, JSON.stringify(currentWf));
      }
      setWorkflows((prev) => {
        const idx = prev.findIndex((w) => w.id === currentWf.id);
        if (idx >= 0) {
          const next = [...prev];
          next[idx] = currentWf;
          return next;
        }
        return [currentWf, ...prev];
      });
    } catch (err) {
      console.error('Error saving workflow:', err);
    }
  };

  // Return to Dashboard from Canvas Editor
  const handleBackToDashboard = async () => {
    await handleSaveWorkflow();
    await refreshWorkflowsList();
    setCurrentView('dashboard');
  };

  // Export workflow to JSON
  const handleExportWorkflow = (targetWf?: Workflow) => {
    const exportData = targetWf || getSerializedWorkflow();
    const dataStr = 'data:text/json;charset=utf-8,' + encodeURIComponent(JSON.stringify(exportData, null, 2));
    const downloadAnchor = document.createElement('a');
    downloadAnchor.setAttribute('href', dataStr);
    downloadAnchor.setAttribute('download', `${(exportData.name || 'workflow').toLowerCase().replace(/\s+/g, '_')}.json`);
    document.body.appendChild(downloadAnchor);
    downloadAnchor.click();
    downloadAnchor.remove();
  };

  // Import workflow from JSON
  const handleImportWorkflow = async (jsonText: string) => {
    try {
      const parsed = JSON.parse(jsonText);
      if (parsed.nodes && Array.isArray(parsed.nodes)) {
        const importedId = parsed.id || `wf_${Date.now()}`;
        const imported: Workflow = {
          ...parsed,
          id: importedId,
          name: parsed.name || 'Imported Workflow',
          updatedAt: new Date().toISOString(),
        };

        // @ts-ignore
        if (window.go?.main?.App?.SaveWorkflow) {
          // @ts-ignore
          await window.go.main.App.SaveWorkflow(imported);
        }
        setWorkflows((prev) => [imported, ...prev]);
        handleOpenWorkflow(imported);
      } else {
        alert('Invalid JSON: missing nodes array.');
      }
    } catch (err: any) {
      alert('Failed to parse JSON file: ' + err.message);
    }
  };

  // Canvas change handlers
  const onNodesChange: OnNodesChange = useCallback(
    (changes) => setNodes((nds) => applyNodeChanges(changes, nds)),
    []
  );

  const onEdgesChange: OnEdgesChange = useCallback(
    (changes) => setEdges((eds) => applyEdgeChanges(changes, eds)),
    []
  );

  const onConnect: OnConnect = useCallback(
    (connection) => {
      const isFalseBranch = connection.sourceHandle === 'output-1';
      setEdges((eds) =>
        addEdge(
          {
            ...connection,
            animated: true,
            style: {
              stroke: isFalseBranch ? '#f43f5e' : '#38bdf8',
              strokeWidth: 2,
            },
          },
          eds
        )
      );
    },
    []
  );

  const onNodeClick: NodeMouseHandler = useCallback((_event, node) => {
    const nodeData = (node.data as any)?.nodeData;
    if (nodeData) {
      setSelectedNode(nodeData);
    }
  }, []);

  const handleUpdateNode = (updatedNode: WorkflowNode) => {
    setNodes((nds) =>
      nds.map((n) => {
        if (n.id === updatedNode.id) {
          return {
            ...n,
            data: {
              ...n.data,
              nodeData: updatedNode,
            },
          };
        }
        return n;
      })
    );

    setWorkflow((prev) => ({
      ...prev,
      nodes: prev.nodes.map((n) => (n.id === updatedNode.id ? updatedNode : n)),
    }));

    setSelectedNode(updatedNode);
  };

  const handleAddNode = (nodeType: string) => {
    const desc = descriptors.find((d) => d.type === nodeType);
    const newId = `node_${Date.now()}`;
    const newNodeData: WorkflowNode = {
      id: newId,
      name: desc?.name || 'New Node',
      type: nodeType,
      typeVersion: 1,
      position: { x: 300 + Math.random() * 50, y: 200 + Math.random() * 50 },
      parameters: {},
    };

    const newFlowNode: Node = {
      id: newId,
      type: 'custom',
      position: newNodeData.position,
      data: {
        nodeData: newNodeData,
      },
    };

    setNodes((prev) => [...prev, newFlowNode]);
    setWorkflow((prev) => ({
      ...prev,
      nodes: [...prev.nodes, newNodeData],
    }));
  };

  const handleCancelWorkflow = async () => {
    try {
      // @ts-ignore
      if (window.go?.main?.App?.CancelExecution) {
        // @ts-ignore
        await window.go.main.App.CancelExecution();
      }
    } catch (err: any) {
      console.error('Error cancelling workflow:', err);
    }
  };

  const handleRunWorkflow = async () => {
    setIsRunning(true);
    setExecutionResult(null);

    const currentWf = getSerializedWorkflow();

    setNodes((nds) =>
      nds.map((n) => ({
        ...n,
        data: { ...n.data, status: 'running' },
      }))
    );

    try {
      // @ts-ignore
      if (!window.go?.main?.App) {
        console.warn('Backend not ready.');
        return;
      }
      // @ts-ignore
      const result: ExecutionResult = await window.go.main.App.RunWorkflow(currentWf);
      setExecutionResult(result);

      setNodes((nds) =>
        nds.map((n) => {
          const nodeRes = result.nodeResults?.[n.id];
          return {
            ...n,
            data: {
              ...n.data,
              status: nodeRes ? nodeRes.status : undefined,
            },
          };
        })
      );
    } catch (err: any) {
      console.error('Error running workflow:', err);
    } finally {
      setIsRunning(false);
    }
  };

  const handleToggleActiveInEditor = async () => {
    const nextActive = !workflow.active;
    const updated = {
      ...getSerializedWorkflow(),
      active: nextActive,
      updatedAt: new Date().toISOString(),
    };
    setWorkflow(updated);
    setWorkflows((prev) => prev.map((w) => (w.id === updated.id ? updated : w)));
    try {
      // @ts-ignore
      if (window.go?.main?.App?.SaveWorkflow) {
        // @ts-ignore
        await window.go.main.App.SaveWorkflow(updated);
      }
    } catch (err) {
      console.error('Error toggling active:', err);
    }
  };

  // Render Dashboard View (Default entry screen)
  if (currentView === 'dashboard') {
    return (
      <DashboardLayout
        activeTab={activeDashboardTab}
        onTabChange={setActiveDashboardTab}
        workflows={workflows}
        onOpenWorkflow={handleOpenWorkflow}
        onCreateWorkflow={handleCreateWorkflow}
        onDeleteWorkflow={handleDeleteWorkflow}
        onDuplicateWorkflow={handleDuplicateWorkflow}
        onToggleActive={handleToggleWorkflowActive}
        onImportWorkflow={handleImportWorkflow}
        onExportWorkflow={handleExportWorkflow}
        onOpenWorkflowById={handleOpenWorkflowById}
      />
    );
  }

  // Render Canvas Editor View
  return (
    <div className="flex flex-col w-screen h-screen bg-slate-950 text-slate-100 overflow-hidden font-sans">
      <Header
        workflowName={workflow.name}
        isActive={workflow.active}
        onNameChange={(name) => setWorkflow((w) => ({ ...w, name }))}
        onToggleActive={handleToggleActiveInEditor}
        onRun={handleRunWorkflow}
        onCancelRun={handleCancelWorkflow}
        onSave={handleSaveWorkflow}
        onOpenCredentials={() => setIsCredsModalOpen(true)}
        onOpenSettings={() => setIsSettingsOpen(true)}
        onBackToDashboard={handleBackToDashboard}
        isRunning={isRunning}
        onExport={() => handleExportWorkflow()}
        onImport={handleImportWorkflow}
      />

      <div className="flex flex-1 w-full h-[calc(100vh-3.5rem)] relative overflow-hidden">
        <Sidebar descriptors={descriptors} onAddNode={handleAddNode} />

        <div className="flex-1 flex flex-col relative h-full">
          <Canvas
            nodes={nodes}
            edges={edges}
            onNodesChange={onNodesChange}
            onEdgesChange={onEdgesChange}
            onConnect={onConnect}
            onNodeClick={onNodeClick}
          />

          {/* Slide-over Property Panel */}
          {selectedNode && (
            <PropertyPanel
              node={selectedNode}
              descriptor={descriptors.find((d) => d.type === selectedNode.type)}
              nodeResult={executionResult?.nodeResults?.[selectedNode.id]}
              onClose={() => setSelectedNode(null)}
              onUpdate={handleUpdateNode}
            />
          )}

          {/* Credentials Manager Modal */}
          <CredentialsModal
            isOpen={isCredsModalOpen}
            onClose={() => setIsCredsModalOpen(false)}
          />

          {/* Settings & Lifecycle Modal */}
          <SettingsModal
            isOpen={isSettingsOpen}
            onClose={() => setIsSettingsOpen(false)}
          />

          {/* Execution Output Panel */}
          {executionResult && (
            <div className="absolute bottom-4 right-4 max-w-lg max-h-72 w-full bg-slate-900/95 border border-slate-700/80 rounded-xl shadow-2xl backdrop-blur-md p-4 flex flex-col gap-2 z-20">
              <div className="flex items-center justify-between border-b border-slate-800 pb-2">
                <div className="flex items-center gap-2">
                  <span className="text-xs font-bold uppercase tracking-wider text-slate-400">Execution Output</span>
                  <span
                    className={`px-2 py-0.5 text-xs font-semibold rounded ${
                      executionResult.status === 'success'
                        ? 'bg-emerald-500/20 text-emerald-400'
                        : 'bg-rose-500/20 text-rose-400'
                    }`}
                  >
                    {executionResult.status}
                  </span>
                </div>
                <button
                  onClick={() => setExecutionResult(null)}
                  className="text-xs text-slate-400 hover:text-white cursor-pointer"
                >
                  ✕
                </button>
              </div>

              <pre className="text-xs text-emerald-300 font-mono overflow-auto bg-slate-950 p-3 rounded-lg border border-slate-800/80 max-h-48">
                {JSON.stringify(executionResult.nodeResults, null, 2)}
              </pre>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
