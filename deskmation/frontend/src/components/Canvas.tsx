import React, { useCallback, useEffect, useMemo, useRef } from 'react';
import {
  ReactFlow,
  ReactFlowProvider,
  useReactFlow,
  Controls,
  Background,
  BackgroundVariant,
  MiniMap,
  Node,
  Edge,
  OnNodesChange,
  OnEdgesChange,
  OnConnect,
  OnConnectStart,
  OnConnectEnd,
  NodeMouseHandler,
  OnMove,
} from '@xyflow/react';
import '@xyflow/react/dist/style.css';
import { CustomNode } from '../nodes/CustomNode';
import { NodeDescriptor } from '../types/workflow';
import {
  DEFAULT_FIT_VIEW_OPTIONS,
  getWorkflowViewport,
  saveWorkflowViewport,
} from '../editor/viewportStorage';

/**
 * Standard drag-and-drop MIME type for Deskmation workflow nodes (F1.5).
 */
export const NODE_DRAG_MIME_TYPE = 'application/deskmation-node';

const nodeTypes = {
  custom: CustomNode,
};

export interface ConnectToCreateParams {
  sourceNodeId: string;
  sourceHandleId: string;
  position: { x: number; y: number };
}

export interface CanvasProps {
  workflowId?: string;
  nodes: Node[];
  edges: Edge[];
  descriptors?: NodeDescriptor[];
  onNodesChange: OnNodesChange;
  onEdgesChange: OnEdgesChange;
  onConnect: OnConnect;
  onNodeClick: NodeMouseHandler;
  onPaneClick?: () => void;
  onAddNode?: (type: string, position?: { x: number; y: number }) => void;
  onConnectToCreate?: (params: ConnectToCreateParams) => void;
  className?: string;
}

/**
 * Inner canvas component executing within ReactFlowProvider context (F1.6).
 * Safely accesses useReactFlow() for coordinate projection and viewport manipulation.
 */
export const FlowCanvas: React.FC<CanvasProps> = ({
  workflowId,
  nodes,
  edges,
  descriptors = [],
  onNodesChange,
  onEdgesChange,
  onConnect,
  onNodeClick,
  onPaneClick,
  onAddNode,
  onConnectToCreate,
  className = '',
}) => {
  const { screenToFlowPosition, getViewport } = useReactFlow();
  const viewportInitialized = useRef(false);
  const savedViewport = useMemo(
    () => (workflowId ? getWorkflowViewport(workflowId) : null),
    [workflowId],
  );
  const onMoveEnd: OnMove = useCallback(
    (_event, viewport) => {
      if (workflowId) saveWorkflowViewport(workflowId, viewport);
    },
    [workflowId],
  );

  useEffect(() => {
    return () => {
      // Capture the final transform if the editor closes during a pan or zoom.
      if (workflowId && viewportInitialized.current) {
        saveWorkflowViewport(workflowId, getViewport());
      }
    };
  }, [workflowId, getViewport]);

  // Tracks active connection start parameters for Connect-to-Create (F1.8)
  const connectingHandleRef = useRef<{
    nodeId: string | null;
    handleId: string | null;
    handleType: string | null;
  } | null>(null);

  // Drag over handler: allow drop and show move indicator (F1.5)
  const onDragOver = useCallback((event: React.DragEvent) => {
    event.preventDefault();
    event.dataTransfer.dropEffect = 'move';
  }, []);

  // Drop handler: extract MIME, validate descriptor, project coordinates, and add node (F1.5)
  const onDrop = useCallback(
    (event: React.DragEvent) => {
      event.preventDefault();

      // Read MIME type (canonical or reactflow-node fallback)
      const nodeType =
        event.dataTransfer.getData('application/deskmation-node') ||
        event.dataTransfer.getData('application/reactflow-node');

      if (!nodeType) {
        return;
      }

      // Validate nodeType against available descriptors (if descriptors provided)
      if (descriptors && descriptors.length > 0) {
        const descriptor = descriptors.find((d) => d.type === nodeType);
        if (!descriptor) {
          console.warn(`[Canvas] Rejected dropped node of unknown type: "${nodeType}"`);
          return;
        }
      }

      // Translate viewport screen coordinates to Flow canvas coordinates
      const flowPos = screenToFlowPosition({
        x: event.clientX,
        y: event.clientY,
      });

      // Guard against invalid coordinates
      if (!Number.isFinite(flowPos.x) || !Number.isFinite(flowPos.y)) {
        return;
      }

      onAddNode?.(nodeType, flowPos);
    },
    [descriptors, screenToFlowPosition, onAddNode]
  );

  // Track start of connection drag from a handle (F1.8)
  const onConnectStart: OnConnectStart = useCallback((_event, params) => {
    connectingHandleRef.current = {
      nodeId: params.nodeId,
      handleId: params.handleId,
      handleType: params.handleType,
    };
  }, []);

  // Handle connection drag end: trigger Connect-to-Create if dropped on empty canvas (F1.8)
  const onConnectEnd: OnConnectEnd = useCallback(
    (event, connectionState) => {
      // If connection completed successfully to a valid handle, let onConnect handle it
      if (connectionState?.isValid) {
        connectingHandleRef.current = null;
        return;
      }

      const connecting = connectingHandleRef.current;
      if (!connecting || !connecting.nodeId) {
        connectingHandleRef.current = null;
        return;
      }

      // Extract client coordinates from mouse or touch event
      let clientX: number | undefined;
      let clientY: number | undefined;

      if ('clientX' in event) {
        clientX = event.clientX;
        clientY = event.clientY;
      } else if ('changedTouches' in event && (event as any).changedTouches?.length) {
        clientX = (event as any).changedTouches[0].clientX;
        clientY = (event as any).changedTouches[0].clientY;
      }

      if (clientX === undefined || clientY === undefined) {
        connectingHandleRef.current = null;
        return;
      }

      // Verify drop target is within the canvas pane (not on Header, Dock, or Modal)
      const target = event.target as HTMLElement | null;
      const isInsideCanvas =
        target &&
        (target.classList.contains('react-flow__pane') ||
          Boolean(target.closest('.react-flow__pane')) ||
          Boolean(target.closest('.react-flow')));

      if (!isInsideCanvas) {
        connectingHandleRef.current = null;
        return;
      }

      const position = screenToFlowPosition({ x: clientX, y: clientY });

      if (Number.isFinite(position.x) && Number.isFinite(position.y)) {
        onConnectToCreate?.({
          sourceNodeId: connecting.nodeId,
          sourceHandleId: connecting.handleId || 'output-0',
          position,
        });
      }

      connectingHandleRef.current = null;
    },
    [screenToFlowPosition, onConnectToCreate]
  );

  return (
    <div
      className={`flex-1 w-full h-full bg-slate-950 relative overflow-hidden ${className}`}
      onDragOver={onDragOver}
      onDrop={onDrop}
    >
      <ReactFlow
        nodes={nodes}
        edges={edges}
        onNodesChange={onNodesChange}
        onEdgesChange={onEdgesChange}
        onConnect={onConnect}
        onConnectStart={onConnectStart}
        onConnectEnd={onConnectEnd}
        onNodeClick={onNodeClick}
        onPaneClick={onPaneClick}
        nodeTypes={nodeTypes}
        defaultViewport={savedViewport ?? undefined}
        fitView={!savedViewport}
        minZoom={DEFAULT_FIT_VIEW_OPTIONS.minZoom}
        maxZoom={DEFAULT_FIT_VIEW_OPTIONS.maxZoom}
        fitViewOptions={DEFAULT_FIT_VIEW_OPTIONS}
        onInit={() => {
          viewportInitialized.current = true;
        }}
        onMoveEnd={onMoveEnd}
        deleteKeyCode={['Backspace', 'Delete']}
        colorMode="dark"
        proOptions={{ hideAttribution: true }}
      >
        <Background
          variant={BackgroundVariant.Dots}
          gap={20}
          size={1.5}
          color="#334155"
        />
        <Controls
          position="bottom-left"
          fitViewOptions={DEFAULT_FIT_VIEW_OPTIONS}
          className="!bg-slate-900 !border-slate-800 !shadow-lg [&>button]:!border-slate-800 [&>button]:!bg-slate-900 [&>button]:!fill-slate-300 hover:[&>button]:!bg-slate-800"
        />
        <MiniMap
          position="bottom-right"
          className="!bg-slate-900/90 !border-slate-800 !rounded-lg !shadow-lg"
          nodeColor="#38bdf8"
          maskColor="rgba(15, 23, 42, 0.7)"
        />
      </ReactFlow>
    </div>
  );
};

/**
 * Public Canvas component providing the mandatory ReactFlowProvider context (F1.6).
 */
export const Canvas: React.FC<CanvasProps> = (props) => {
  return (
    <ReactFlowProvider>
      <FlowCanvas {...props} />
    </ReactFlowProvider>
  );
};

export default Canvas;
