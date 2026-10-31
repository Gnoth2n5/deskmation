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
import { NodeDescriptor, Workflow, WorkflowNode, ExecutionResult } from './types/workflow';

// Fallback data khi chạy thử nghiệm bằng Vite trên trình duyệt web thông thường
const fallbackNodesList: NodeDescriptor[] = [
  {
    type: 'deskmation.manualTrigger',
    name: 'Manual Trigger',
    category: 'trigger',
    description: 'Bắt đầu workflow thủ công',
    icon: 'play',
    outputs: ['main'],
  },
  {
    type: 'deskmation.scheduleTrigger',
    name: 'Schedule Trigger',
    category: 'trigger',
    description: 'Kích hoạt định kỳ theo Cron/Lịch trình',
    icon: 'clock',
    outputs: ['main'],
  },
  {
    type: 'deskmation.webhookTrigger',
    name: 'Webhook Trigger',
    category: 'trigger',
    description: 'Lắng nghe HTTP request cục bộ',
    icon: 'radio',
    outputs: ['main'],
  },
  {
    type: 'deskmation.httpRequest',
    name: 'HTTP Request',
    category: 'action',
    description: 'Gọi REST API và nhận kết quả JSON',
    icon: 'globe',
    outputs: ['main'],
  },
  {
    type: 'deskmation.if',
    name: 'If Condition',
    category: 'logic',
    description: 'Rẽ nhánh True / False theo điều kiện',
    icon: 'git-branch',
    outputs: ['true', 'false'],
  },
  {
    type: 'deskmation.setFields',
    name: 'Edit Fields (Set)',
    category: 'action',
    description: 'Gán và biến đổi các trường dữ liệu JSON',
    icon: 'edit',
    outputs: ['main'],
  },
  {
    type: 'deskmation.code',
    name: 'Code (JavaScript)',
    category: 'action',
    description: 'Thực thi mã JS để xử lý dữ liệu ($input)',
    icon: 'code',
    outputs: ['main'],
  },
  {
    type: 'deskmation.fileSystem',
    name: 'File System',
    category: 'action',
    description: 'Đọc/ghi tệp tin trên máy tính',
    icon: 'file-text',
    outputs: ['main'],
  },
];

const fallbackWorkflow: Workflow = {
  id: 'wf_local',
  name: 'Sample Workflow',
  active: false,
  nodes: [
    {
      id: 'node_1',
      name: 'Manual Trigger',
      type: 'deskmation.manualTrigger',
      typeVersion: 1,
      position: { x: 100, y: 220 },
      parameters: {},
    },
    {
      id: 'node_2',
      name: 'HTTP Request',
      type: 'deskmation.httpRequest',
      typeVersion: 1,
      position: { x: 400, y: 220 },
      parameters: {
        url: 'https://httpbin.org/json',
        method: 'GET',
      },
    },
    {
      id: 'node_3',
      name: 'Check Status',
      type: 'deskmation.if',
      typeVersion: 1,
      position: { x: 700, y: 220 },
      parameters: {
        field: 'statusCode',
        operation: 'equals',
        value: '200',
      },
    },
  ],
  connections: {
    node_1: {
      main: [[{ node: 'node_2', type: 'main', index: 0 }]],
    },
    node_2: {
      main: [[{ node: 'node_3', type: 'main', index: 0 }]],
    },
  },
};

export default function App() {
  const [workflow, setWorkflow] = useState<Workflow>(fallbackWorkflow);
  const [descriptors, setDescriptors] = useState<NodeDescriptor[]>(fallbackNodesList);
  const [nodes, setNodes] = useState<Node[]>([]);
  const [edges, setEdges] = useState<Edge[]>([]);
  const [isRunning, setIsRunning] = useState(false);
  const [executionResult, setExecutionResult] = useState<ExecutionResult | null>(null);
  const [selectedNode, setSelectedNode] = useState<WorkflowNode | null>(null);
  const [isCredsModalOpen, setIsCredsModalOpen] = useState(false);

  // Khởi tạo và nạp dữ liệu từ Wails backend (hoặc fallback)
  useEffect(() => {
    async function initData() {
      try {
        // @ts-ignore
        if (window.go?.main?.App) {
          // @ts-ignore
          const availableNodes = await window.go.main.App.GetAvailableNodes();
          // @ts-ignore
          const defaultWf = await window.go.main.App.GetDefaultWorkflow();
          if (availableNodes?.length) setDescriptors(availableNodes);
          if (defaultWf) setWorkflow(defaultWf);
          loadWorkflowToCanvas(defaultWf || fallbackWorkflow);
          return;
        }
      } catch (err) {
        console.warn('Wails backend chưa sẵn sàng, dùng dữ liệu fallback:', err);
      }
      loadWorkflowToCanvas(fallbackWorkflow);
    }
    initData();
  }, []);

  // Chuyển đổi Workflow Model sang React Flow Nodes & Edges
  const loadWorkflowToCanvas = (wf: Workflow) => {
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
  };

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

  // Thêm node mới vào canvas từ Sidebar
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

  // Lưu workflow vào SQLite (hoặc localStorage trên web fallback)
  const handleSaveWorkflow = async () => {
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

    const currentWf: Workflow = {
      ...workflow,
      nodes: nodes.map((n) => ({
        ...((n.data as any)?.nodeData || {}),
        position: n.position,
      })),
      connections: newConnections,
      updatedAt: new Date().toISOString(),
    };

    setWorkflow(currentWf);

    try {
      // @ts-ignore
      if (window.go?.main?.App) {
        // @ts-ignore
        await window.go.main.App.SaveWorkflow(currentWf);
      } else {
        localStorage.setItem(`wf_${currentWf.id}`, JSON.stringify(currentWf));
      }
    } catch (err) {
      console.error('Lỗi lưu workflow:', err);
    }
  };

  // Export workflow ra định dạng file JSON (tương thích n8n)
  const handleExportWorkflow = () => {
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

    const exportData: Workflow = {
      ...workflow,
      nodes: nodes.map((n) => ({
        ...((n.data as any)?.nodeData || {}),
        position: n.position,
      })),
      connections: newConnections,
      updatedAt: new Date().toISOString(),
    };

    const dataStr = 'data:text/json;charset=utf-8,' + encodeURIComponent(JSON.stringify(exportData, null, 2));
    const downloadAnchor = document.createElement('a');
    downloadAnchor.setAttribute('href', dataStr);
    downloadAnchor.setAttribute('download', `${(workflow.name || 'workflow').toLowerCase().replace(/\s+/g, '_')}.json`);
    document.body.appendChild(downloadAnchor);
    downloadAnchor.click();
    downloadAnchor.remove();
  };

  // Import workflow từ file JSON
  const handleImportWorkflow = (jsonText: string) => {
    try {
      const parsed = JSON.parse(jsonText);
      if (parsed.nodes && Array.isArray(parsed.nodes)) {
        setWorkflow(parsed);
        loadWorkflowToCanvas(parsed);
      } else {
        alert('File JSON không hợp lệ: Không tìm thấy mảng nodes.');
      }
    } catch (err: any) {
      alert('Không thể phân tích cú pháp file JSON: ' + err.message);
    }
  };

  // Dừng workflow đang chạy
  const handleCancelWorkflow = async () => {
    try {
      // @ts-ignore
      if (window.go?.main?.App?.CancelExecution) {
        // @ts-ignore
        await window.go.main.App.CancelExecution();
      }
    } catch (err: any) {
      console.error('Lỗi khi hủy workflow:', err);
    }
  };

  // Chạy workflow và cập nhật kết quả
  const handleRunWorkflow = async () => {
    setIsRunning(true);
    setExecutionResult(null);

    // Cập nhật cấu trúc connections n8n chuẩn đa cổng ra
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

    const currentWf: Workflow = {
      ...workflow,
      nodes: nodes.map((n) => ({
        ...((n.data as any)?.nodeData || {}),
        position: n.position,
      })),
      connections: newConnections,
    };

    // Đổi trạng thái hiển thị các node thành 'running'
    setNodes((nds) =>
      nds.map((n) => ({
        ...n,
        data: { ...n.data, status: 'running' },
      }))
    );

    try {
      let result: ExecutionResult;
      // @ts-ignore
      if (window.go?.main?.App) {
        // @ts-ignore
        result = await window.go.main.App.RunWorkflow(currentWf);
      } else {
        // Giả lập chạy trên web nếu không có Wails
        await new Promise((r) => setTimeout(r, 600));
        result = {
          executionId: `mock_${Date.now()}`,
          workflowId: currentWf.id,
          status: 'success',
          startedAt: new Date().toISOString(),
          finishedAt: new Date().toISOString(),
          nodeResults: {
            node_1: {
              nodeId: 'node_1',
              nodeName: 'Manual Trigger',
              status: 'success',
              executionTime: 1200000,
              data: [[{ json: { triggered: true, timestamp: new Date().toISOString() } }]],
            },
            node_2: {
              nodeId: 'node_2',
              nodeName: 'HTTP Request',
              status: 'success',
              executionTime: 180000000,
              data: [[{ json: { statusCode: 200, message: 'Simulated HTTP Response OK' } }]],
            },
            node_3: {
              nodeId: 'node_3',
              nodeName: 'Check Status',
              status: 'success',
              executionTime: 500000,
              data: [
                [{ json: { statusCode: 200, message: 'Simulated HTTP Response OK' } }],
                [],
              ],
            },
          },
        };
      }

      setExecutionResult(result);

      // Cập nhật trạng thái từng node theo kết quả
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
      console.error('Lỗi khi chạy workflow:', err);
    } finally {
      setIsRunning(false);
    }
  };

  return (
    <div className="flex flex-col w-screen h-screen bg-slate-950 text-slate-100 overflow-hidden font-sans">
      <Header
        workflowName={workflow.name}
        onNameChange={(name) => setWorkflow((w) => ({ ...w, name }))}
        onRun={handleRunWorkflow}
        onCancelRun={handleCancelWorkflow}
        onSave={handleSaveWorkflow}
        onOpenCredentials={() => setIsCredsModalOpen(true)}
        isRunning={isRunning}
        onExport={handleExportWorkflow}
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

          {/* Panel hiển thị kết quả JSON tổng sau khi chạy xong */}
          {executionResult && (
            <div className="absolute bottom-4 right-4 max-w-lg max-h-72 w-full bg-slate-900/95 border border-slate-700/80 rounded-xl shadow-2xl backdrop-blur-md p-4 flex flex-col gap-2 z-20">
              <div className="flex items-center justify-between border-b border-slate-800 pb-2">
                <div className="flex items-center gap-2">
                  <span className="text-xs font-bold uppercase tracking-wider text-slate-400">Execution Output</span>
                  <span className={`px-2 py-0.5 text-xs font-semibold rounded ${
                    executionResult.status === 'success' ? 'bg-emerald-500/20 text-emerald-400' : 'bg-rose-500/20 text-rose-400'
                  }`}>
                    {executionResult.status}
                  </span>
                </div>
                <button
                  onClick={() => setExecutionResult(null)}
                  className="text-xs text-slate-400 hover:text-white"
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
