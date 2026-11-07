import { EventsOn } from '../wailsjs/runtime/runtime';
import { NodeEditor } from './components/editor/NodeEditor';
import { getDefaultParameters } from './editor/formUtils';
import { getNodeInputSignature } from './editor/executionData';
import nodeCatalog from './generated/nodeCatalog.json';
import { isNodeDescriptor } from './editor/nodePorts';
import { Button } from './components/ui/Button';
import React, { useState, useEffect, useCallback, useRef, useMemo } from 'react';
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
  ReactFlowInstance,
} from '@xyflow/react';
import { Header } from './components/Header';
import { Canvas, ConnectToCreateParams } from './components/Canvas';
import { RightDock, RightDockMode } from './components/editor/RightDock';
import { DashboardLayout } from './components/dashboard/DashboardLayout';
import {
  NodeDescriptor,
  Workflow,
  WorkflowNode,
  ExecutionResult,
  DashboardTab,
  AppView,
} from './types/workflow';
import {
  serializeConnections,
  deserializeConnections,
  getEdgeStrokeColor,
  getOutputIndex,
} from './editor/connectionUtils';
import {
  generateUniqueNodeId,
  calculateClickPosition,
} from './editor/nodePlacement';
import { clearWorkflowViewport } from './editor/viewportStorage';
import { isWorkflowNode, parseWorkflowImport } from './editor/workflowImport';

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
  const workflowsRef = useRef(workflows);
  const persistencePending = useRef(false);
  const [isPersisting, setIsPersisting] = useState(false);
  useEffect(() => { workflowsRef.current = workflows; }, [workflows]);
  const [workflow, setWorkflow] = useState<Workflow>(defaultWorkflow);
  const candidates: unknown[] = nodeCatalog;
  const [descriptors, setDescriptors] = useState<NodeDescriptor[]>(() => candidates.filter(isNodeDescriptor));
  const [nodes, setNodes] = useState<Node[]>([]);
  const [edges, setEdges] = useState<Edge[]>([]);
  const revisionKey = JSON.stringify([workflow.id, workflow.name, workflow.active, workflow.pinData, nodes.map((node) => [node.data.nodeData, node.position]), edges.map((edge) => [edge.source, edge.sourceHandle, edge.target, edge.data])]);
  const workflowRevision = useMemo(() => ({}), [revisionKey]);
  const workflowRevisionRef = useRef(workflowRevision);
  workflowRevisionRef.current = workflowRevision;
  const [isRunning, setIsRunning] = useState(false);
  const [executionResult, setExecutionResult] = useState<ExecutionResult | null>(null);
  const [selectedNode, setSelectedNode] = useState<WorkflowNode | null>(null);
  const [rightDockMode, setRightDockMode] = useState<RightDockMode>('catalog');
  const [nodeEditorOpen, setNodeEditorOpen] = useState(false);
  const [executionRevision, setExecutionRevision] = useState<unknown>(null);
  const executionSnapshot = useRef<Workflow | null>(null);
  const activeRequest = useRef<string | null>(null);
  const nodesRef = useRef(nodes);
  nodesRef.current = nodes;
  const stepAction = useRef<(id: string) => void>(() => {});
  const [pendingConnection, setPendingConnection] = useState<ConnectToCreateParams | null>(null);
  const canvasRef = useRef<HTMLDivElement>(null);
  const flowRef = useRef<ReactFlowInstance | null>(null);

  // Escape key cancels pending connect-to-create (TC-T2-F1.8-1)
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        if (pendingConnection) {
          setPendingConnection(null);
        }
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [pendingConnection]);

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

  // Re-hydrate descriptors into existing canvas nodes if descriptors load after canvas
  useEffect(() => {
    if (descriptors.length > 0) {
      setNodes((prevNodes) =>
        prevNodes.map((n) => {
          const nodeData = (n.data as any)?.nodeData;
          if (!nodeData) return n;
          const currentDesc = (n.data as any)?.descriptor;
          if (currentDesc) return n;
          const matchingDesc = descriptors.find((d) => d.type === nodeData.type);
          return matchingDesc
            ? { ...n, data: { ...n.data, descriptor: matchingDesc } }
            : n;
        })
      );
    }
  }, [descriptors]);

  // Convert Workflow Model to React Flow Nodes & Edges
  const loadWorkflowToCanvas = useCallback((wf: Workflow) => {
    const flowNodes: Node[] = (wf.nodes || []).map((n) => ({
      id: n.id,
      type: 'custom',
      position: { x: n.position.x, y: n.position.y },
      data: {
        nodeData: n,
        descriptor: descriptors.find((d) => d.type === n.type),
        status: undefined,
      },
    }));

    const flowEdges: Edge[] = deserializeConnections(wf.connections);

    setNodes(flowNodes);
    setEdges(flowEdges);
    setSelectedNode(null);
    setNodeEditorOpen(false);
    setExecutionResult(null);
  }, [descriptors]);

  // Serialize current canvas state to Workflow object
  const getSerializedWorkflow = useCallback((): Workflow => {
    return {
      ...workflow,
      nodes: nodes.map((n) => {
        if (!isWorkflowNode(n.data.nodeData)) {
          throw new Error('The node data is invalid. Check the workflow before saving.');
        }
        return { ...n.data.nodeData, position: n.position };
      }),
      connections: serializeConnections(edges),
      updatedAt: new Date().toISOString(),
    };
  }, [edges, nodes, workflow]);

  const persistWorkflow = async (savedWorkflow: Workflow) => {
    if (persistencePending.current) {
      throw new Error('Wait for the current save and try again.');
    }
    persistencePending.current = true;
    setIsPersisting(true);
    try {
      // @ts-ignore
      if (window.go?.main?.App?.SaveWorkflow) {
        // @ts-ignore
        await window.go.main.App.SaveWorkflow(savedWorkflow);
      }
      const next = [savedWorkflow, ...workflowsRef.current.filter((item) => item.id !== savedWorkflow.id)];
      // @ts-ignore
      if (!window.go?.main?.App?.SaveWorkflow) {
        localStorage.setItem('deskmation_workflows', JSON.stringify(next));
      }
      workflowsRef.current = next;
      setWorkflows(next);
    } finally {
      persistencePending.current = false;
      setIsPersisting(false);
    }
  };

  // Open a specific workflow in Canvas Editor
  const handleOpenWorkflow = (wf: Workflow) => {
    flowRef.current = null;
    setWorkflow(wf);
    loadWorkflowToCanvas(wf);
    setSelectedNode(null);
    setRightDockMode('catalog');
    setPendingConnection(null);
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
      clearWorkflowViewport(id);
    } catch (err) {
      console.error('Failed to delete workflow:', err);
    }
  };

  // Duplicate workflow
  const handleDuplicateWorkflow = async (wf: Workflow) => {
    const cloneId = `wf_${crypto.randomUUID()}`;
    const clone: Workflow = {
      ...wf,
      id: cloneId,
      name: `${wf.name} (Copy)`,
      active: false,
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
    };

    try {
      await persistWorkflow(clone);
    } catch {
      alert("The workflow couldn't be duplicated. Check local storage and try again.");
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

  // Save the live canvas before updating its saved metadata.
  const handleSaveWorkflow = async () => {
    const currentWf = getSerializedWorkflow();
    await persistWorkflow(currentWf);
    setWorkflow((previous) => ({ ...previous, updatedAt: currentWf.updatedAt }));
  };

  // Return to Dashboard from Canvas Editor
  const handleBackToDashboard = async () => {
    const revision = workflowRevisionRef.current;
    await handleSaveWorkflow();
    await refreshWorkflowsList();
    if (revision !== workflowRevisionRef.current) {
      throw new Error('The workflow changed during save. Save your current work before leaving.');
    }
    setCurrentView('dashboard');
  };

  // Export workflow to JSON
  const handleExportWorkflow = (targetWf?: Workflow) => {
    const exportData = targetWf || getSerializedWorkflow();
    const dataStr = 'data:text/json;charset=utf-8,' + encodeURIComponent(JSON.stringify(exportData, null, 2));
    const downloadAnchor = document.createElement('a');
    downloadAnchor.setAttribute('href', dataStr);
    downloadAnchor.setAttribute('download', `${(exportData.name || 'workflow').toLowerCase().replace(/[<>:"/\\|?*\s]+/g, '_')}.json`);
    document.body.appendChild(downloadAnchor);
    downloadAnchor.click();
    downloadAnchor.remove();
  };

  // Validate the file before saving or replacing the current canvas.
  const handleImportWorkflow = async (jsonText: string) => {
    let imported: Workflow;
    try {
      imported = parseWorkflowImport(jsonText);
    } catch (error) {
      alert(error instanceof Error ? error.message : 'The file is invalid. Choose a workflow JSON file.');
      return;
    }
    // Keep both workflows when a file uses an existing ID.
    if (imported.id === workflow.id || workflows.some((item) => item.id === imported.id)) {
      imported = { ...imported, id: `wf_${crypto.randomUUID()}` };
    }
    const revision = workflowRevisionRef.current;
    try {
      if (currentView === 'editor') {
        await persistWorkflow(getSerializedWorkflow());
        if (revision !== workflowRevisionRef.current) {
          alert('The workflow changed during import. Save your current work and try Import again.');
          return;
        }
      }
      await persistWorkflow(imported);
      if (currentView === 'editor' && revision !== workflowRevisionRef.current) {
        alert('The workflow changed during import. Save your current work and try Import again.');
        return;
      }
      handleOpenWorkflow(imported);
    } catch {
      alert("The workflow couldn't be imported. Your current workflow is still open. Check local storage and try again.");
    }
  };

  // Canvas change handlers
  const onNodesChange: OnNodesChange = useCallback(
    (changes) => {
      setNodes((nds) => applyNodeChanges(changes, nds));
      if (changes.some((change) => change.type === 'remove' && change.id === selectedNode?.id)) {
        setSelectedNode(null);
        setRightDockMode('catalog');
      }
      if (changes.some((change) => change.type === 'remove' && change.id === pendingConnection?.sourceNodeId)) {
        setPendingConnection(null);
      }
    },
    [selectedNode, pendingConnection]
  );

  const onEdgesChange: OnEdgesChange = useCallback(
    (changes) => setEdges((eds) => applyEdgeChanges(changes, eds)),
    []
  );

  const onConnect: OnConnect = useCallback(
    (connection) => {
      const outputIndex = getOutputIndex(connection.sourceHandle);
      setEdges((eds) =>
        addEdge(
          {
            ...connection,
            animated: true,
            style: {
              stroke: getEdgeStrokeColor(outputIndex),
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
    const nodeData = node.data.nodeData;
    if (isWorkflowNode(nodeData)) {
      setPendingConnection(null);
      setSelectedNode(nodeData);
      setRightDockMode('collapsed');
    }
  }, []);

  const handlePaneClick = useCallback(() => {
    if (selectedNode) {
      setSelectedNode(null);
      if (rightDockMode === 'details') {
        setRightDockMode('catalog');
      }
    }
  }, [selectedNode, rightDockMode]);

  const handleCloseDetails = useCallback(() => {
    setNodeEditorOpen(false);
  }, []);

  const handleOpenNode = useCallback((id: string) => {
    const current = nodesRef.current.find((node) => node.id === id);
    if (current && isWorkflowNode(current.data.nodeData)) { setSelectedNode(current.data.nodeData); setPendingConnection(null); setNodeEditorOpen(true); }
  }, []);
  const handleExecuteNode = useCallback((id: string) => stepAction.current(id), []);

  const handleConnectToCreate = useCallback((params: ConnectToCreateParams) => {
    setPendingConnection(params);
    setRightDockMode('catalog');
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

  const handleAddNode = useCallback(
    (nodeType: string, position?: { x: number; y: number }) => {
      const desc = descriptors.find((d) => d.type === nodeType);
      const newId = generateUniqueNodeId(nodes, 'node');
      const pending = pendingConnection && nodes.some((node) => node.id === pendingConnection.sourceNodeId)
        ? pendingConnection : null;

      let finalPos = position;
      if (!finalPos && pending) {
        finalPos = pending.position;
      }
      if (!finalPos) {
        const bounds = canvasRef.current?.getBoundingClientRect();
        const center = bounds && flowRef.current?.screenToFlowPosition({
          x: bounds.left + bounds.width / 2,
          y: bounds.top + bounds.height / 2,
        });
        finalPos = calculateClickPosition(nodes, selectedNode, center || undefined);
      }

      const newNodeData: WorkflowNode = {
        id: newId,
        name: desc?.name || 'New Node',
        type: nodeType,
        typeVersion: 1,
        position: finalPos,
        parameters: getDefaultParameters(desc?.properties ?? []),
      };

      const newFlowNode: Node = {
        id: newId,
        type: 'custom',
        position: finalPos,
        data: {
          nodeData: newNodeData,
          descriptor: desc,
        },
      };

      setNodes((prev) => [...prev, newFlowNode]);
      setWorkflow((prev) => ({
        ...prev,
        nodes: [...prev.nodes, newNodeData],
      }));

      // Auto-wire edge if initiated from Connect-to-Create (F1.8)
      if (pending) {
        const sourceHandle = pending.sourceHandleId || 'output-0';
        const outputIndex = getOutputIndex(sourceHandle);
        const newEdge: Edge = {
          id: `e-${pending.sourceNodeId}-${outputIndex}-${newId}`,
          source: pending.sourceNodeId,
          sourceHandle,
          target: newId,
          animated: true,
          style: {
            stroke: getEdgeStrokeColor(outputIndex),
            strokeWidth: 2,
          },
        };
        setEdges((prev) => [...prev, newEdge]);
      }
      setPendingConnection(null);
    },
    [descriptors, nodes, selectedNode, pendingConnection]
  );

  const handleCancelWorkflow = async () => {
    try {
      // @ts-ignore
      if (window.go?.main?.App?.CancelExecution) {
        // @ts-ignore
        await window.go.main.App.CancelExecution();
      }
    } catch (err) {
      console.error('Error cancelling workflow:', err);
      throw err;
    }
  };

  const handleRunWorkflow = async () => {
    setIsRunning(true);
    setExecutionResult(null);

    const currentWf = getSerializedWorkflow();

    activeRequest.current = currentWf.id;
    executionSnapshot.current = currentWf;
    const revision = workflowRevisionRef.current;

    try {
      // @ts-ignore
      if (!window.go?.main?.App) {
        throw new Error('The execution service is unavailable.');
      }
      // @ts-ignore
      const result: ExecutionResult = await window.go.main.App.RunWorkflow(currentWf);
      if (workflowRevisionRef.current !== revision) return;
      setExecutionRevision(revision);
      setExecutionResult(result);

      setNodes((nds) =>
        nds.map((n) => {
          const nodeRes = result.nodeResults?.[n.id];
          return {
            ...n,
            data: {
              ...n.data,
              status: nodeRes ? nodeRes.status : undefined,
              outputCounts: nodeRes?.data?.map((items) => items.length),
            },
          };
        })
      );
    } catch (err) {
      setNodes((previous) => previous.map((node) => ({ ...node, data: { ...node.data, status: undefined } })));
      throw err;
    } finally {
      setIsRunning(false);
      activeRequest.current = null;
    }
  };

  const handleRunNode = async (selected: WorkflowNode, previous: boolean, listen = false) => {
    if (isRunning) return;
    const currentWf = getSerializedWorkflow();
    const result = executionResult?.nodeResults[selected.id];
    const hasParents = Object.values(currentWf.connections).some((types) => Object.values(types).some((ports) => ports.some((targets) => targets.some((target) => target.node === selected.id))));
    const validInput = executionSnapshot.current && getNodeInputSignature(executionSnapshot.current, selected.id) === getNodeInputSignature(currentWf, selected.id);
    if (!previous && !listen && hasParents && (!validInput || !result?.inputData)) throw new Error('Run previous nodes to load current input before executing this step.');
    const requestId = crypto.randomUUID();
    activeRequest.current = requestId;
    const revision = workflowRevisionRef.current;
    setIsRunning(true);
    try {
      if (!window.go?.main?.App) throw new Error('The execution service is unavailable.');
      const request = { workflow: currentWf, nodeId: selected.id, inputData: result?.inputData ?? [], runPrevious: previous, requestId };
      const next = listen ? await window.go.main.App.ListenForTrigger(request) : await window.go.main.App.RunNode(request);
      if (workflowRevisionRef.current !== revision) return;
      executionSnapshot.current = currentWf;
      setExecutionRevision(revision);
      setExecutionResult((prior) => ({ ...next, nodeResults: { ...prior?.nodeResults, ...next.nodeResults } }));
      setNodes((prior) => prior.map((node) => next.nodeResults[node.id] ? { ...node, data: { ...node.data, status: next.nodeResults[node.id].status, outputCounts: next.nodeResults[node.id].data?.map((items) => items.length) } } : node));
    } finally { setIsRunning(false); activeRequest.current = null; }
  };
  stepAction.current = (id) => {
    handleOpenNode(id);
    const node = nodesRef.current.find((item) => item.id === id);
    if (node && isWorkflowNode(node.data.nodeData)) void handleRunNode(node.data.nodeData, false).catch(() => {});
  };

  useEffect(() => {
    if (!window.go?.main?.App) return;
    return EventsOn('execution:node', (requestId: string, id: string, status: string) => {
      if (requestId !== activeRequest.current) return;
      setNodes((prior) => prior.map((node) => node.id === id ? { ...node, data: { ...node.data, status } } : node));
    });
  }, []);

  const handleToggleActiveInEditor = async () => {
    const updated = { ...getSerializedWorkflow(), active: !workflow.active };
    await persistWorkflow(updated);
    setWorkflow((previous) => ({ ...previous, active: updated.active, updatedAt: updated.updatedAt }));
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
        workflowRevision={workflowRevision}
        isActive={workflow.active}
        isPersisting={isPersisting}
        onNameChange={(name) => setWorkflow((w) => ({ ...w, name }))}
        onToggleActive={handleToggleActiveInEditor}
        onRun={handleRunWorkflow}
        onCancelRun={handleCancelWorkflow}
        onSave={handleSaveWorkflow}
        onBackToDashboard={handleBackToDashboard}
        isRunning={isRunning}
        onExport={() => handleExportWorkflow()}
        onImport={handleImportWorkflow}
        onDuplicate={() => handleDuplicateWorkflow(getSerializedWorkflow())}
      />

      <div className="flex flex-1 w-full h-[calc(100vh-3.5rem)] relative overflow-hidden">
        {/* Canvas Area: flex-1 expands to fill 100% of remaining width */}
        <div ref={canvasRef} className="flex-1 flex flex-col relative h-full overflow-hidden">
          <Canvas
            key={workflow.id}
            workflowId={workflow.id}
            nodes={nodes}
            edges={edges}
            descriptors={descriptors}
            onNodesChange={onNodesChange}
            onEdgesChange={onEdgesChange}
            onConnect={onConnect}
            onNodeClick={onNodeClick}
            onOpenNode={handleOpenNode}
            onExecuteNode={handleExecuteNode}
            onPaneClick={handlePaneClick}
            onAddNode={handleAddNode}
            onConnectToCreate={handleConnectToCreate}
            onInit={(instance) => { flowRef.current = instance; }}
          />

          {/* Execution Output Panel */}
          {executionResult && (
            <div className="absolute bottom-4 left-4 max-w-lg max-h-72 w-full bg-slate-900/95 border border-slate-700/80 rounded-xl shadow-2xl backdrop-blur-md p-4 flex flex-col gap-2 z-20">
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
                <Button
                  variant="ghost"
                  size="icon"
                  aria-label="Close execution output"
                  onClick={() => setExecutionResult(null)}
                >
                  ✕
                </Button>
              </div>

              <pre role="region" aria-label="Execution output JSON" tabIndex={0} className="text-xs text-emerald-300 font-mono overflow-auto custom-scrollbar bg-slate-950 p-3 rounded-lg border border-slate-800/80 max-h-48">
                {JSON.stringify(executionResult.nodeResults, null, 2)}
              </pre>
            </div>
          )}
        </div>

        {/* Unified Right Dock: side-by-side with Canvas */}
        <RightDock
          mode={rightDockMode}
          selectedNode={selectedNode}
          descriptors={descriptors}
          nodeResult={executionResult?.nodeResults?.[selectedNode?.id || '']}
          onModeChange={(mode) => {
            setRightDockMode(mode);
            if (mode !== 'catalog') setPendingConnection(null);
          }}
          onAddNode={handleAddNode}
          onCloseDetails={handleCloseDetails}
          onUpdateNode={handleUpdateNode}
        />
      </div>
      {nodeEditorOpen && selectedNode && <NodeEditor key={selectedNode.id} node={selectedNode} descriptor={descriptors.find((item) => item.type === selectedNode.type)} result={executionResult?.nodeResults[selectedNode.id]} running={isRunning} stale={!!executionResult && executionRevision !== workflowRevision} pinned={!!workflow.pinData?.[selectedNode.id]} onClose={handleCloseDetails} onUpdate={handleUpdateNode} onRun={handleRunNode} onCancel={handleCancelWorkflow} onPin={(data) => { const pins = { ...workflow.pinData }; if (data) pins[selectedNode.id] = data; else delete pins[selectedNode.id]; setWorkflow((prior) => ({ ...prior, pinData: pins })); }} />}
    </div>
  );
}
