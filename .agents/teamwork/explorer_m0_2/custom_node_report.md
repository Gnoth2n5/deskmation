# Technical Investigation Report: Dynamic CustomNode Output Handles (Feature F0.4)

**Document Version:** 1.0.0  
**Author:** `explorer_m0_2` (Teamwork Explorer)  
**Date:** 2026-11-03  
**Target Feature:** Milestone 0 (Phase 0) — Feature F0.4 (Dynamic CustomNode Output Handles)  
**Files Examined:**
- `deskmation/frontend/src/nodes/CustomNode.tsx`
- `deskmation/frontend/src/App.tsx`
- `deskmation/frontend/src/types/workflow.ts`
- `deskmation/internal/nodes/**/node.go` (Go backend node descriptors)

---

## 1. Executive Summary

Feature F0.4 replaces the brittle, hardcoded output port branches in `CustomNode.tsx` with dynamic, descriptor-driven React Flow `<Handle type="source">` elements.

Currently:
1. `CustomNode.tsx` (lines 80–150) explicitly hardcodes Switch ports `['0', '1', '2', '3', 'fallback']` and IF ports `['true', 'false']` using string comparisons on `node.nodeData?.type`. All other nodes fall through to a single output.
2. `App.tsx` does **not** pass `descriptor` into React Flow's `node.data`. `loadWorkflowToCanvas` and `handleAddNode` only inject `{ nodeData: n, status: undefined }`. As a result, `CustomNode.tsx` cannot inspect `descriptor.outputs`.
3. In the backend, node descriptors already define `Outputs`:
   - Standard action/trigger nodes (25 nodes): `Outputs: []string{"main"}`
   - IF node: `Outputs: []string{"true", "false"}`
   - Switch node: `Outputs: []string{"0", "1", "2", "3", "fallback"}`
   - Stop and Error node: `Outputs: []string{}` (empty array — terminal/sink node)

This report details the architectural findings, lifecycle timing considerations, edge cases, and provides a drop-in design for both `CustomNode.tsx` and `App.tsx` to enable robust, dynamic handle rendering adhering to n8n UI/UX standards.

---

## 2. Examination of `CustomNode.tsx` (Lines 80–160)

### 2.1 Current Implementation Analysis

In `deskmation/frontend/src/nodes/CustomNode.tsx`:

```tsx
// Lines 43-47: Data type assertion
export const CustomNode = memo(({ data, selected }: NodeProps) => {
  const node = data as unknown as {
    nodeData: WorkflowNode;
    status?: 'success' | 'error' | 'running';
  };

// Lines 48-56: Brittle string-matching logic
  const isTrigger =
    node.nodeData?.type === 'deskmation.manualTrigger' ||
    node.nodeData?.type === 'deskmation.scheduleTrigger' ||
    node.nodeData?.type === 'deskmation.webhookTrigger' ||
    node.nodeData?.type === 'deskmation.localFileTrigger';
  const isIf = node.nodeData?.type === 'deskmation.if';
  const isSwitch = node.nodeData?.type === 'deskmation.switch';
  const isStopAndError = node.nodeData?.type === 'deskmation.stopAndError';

// Lines 97-150: Output handle rendering
  {/* Source handles (Output) */}
  {isStopAndError ? null : isSwitch ? (
    <div className="absolute -right-1.5 top-0 bottom-0 flex flex-col justify-around py-0.5">
      {['0', '1', '2', '3', 'fallback'].map((port, idx) => (
        <div key={port} className="relative flex items-center">
          <Handle
            type="source"
            position={Position.Right}
            id={`output-${idx}`}
            className="!w-2.5 !h-2.5 !bg-amber-500 !border-2 !border-slate-900 transition-transform hover:scale-125"
          />
          <span className="absolute right-2.5 text-[8px] font-semibold text-amber-400 pointer-events-none select-none">
            {port}
          </span>
        </div>
      ))}
    </div>
  ) : isIf ? (
    <div className="absolute -right-1.5 top-0 bottom-0 flex flex-col justify-around py-1">
      {/* Output 0: True */}
      <div className="relative flex items-center">
        <Handle
          type="source"
          position={Position.Right}
          id="output-0"
          className="!w-3 !h-3 !bg-emerald-500 !border-2 !border-slate-900 transition-transform hover:scale-125"
        />
        <span className="absolute right-3 text-[10px] font-semibold text-emerald-400 pointer-events-none select-none">
          true
        </span>
      </div>

      {/* Output 1: False */}
      <div className="relative flex items-center">
        <Handle
          type="source"
          position={Position.Right}
          id="output-1"
          className="!w-3 !h-3 !bg-rose-500 !border-2 !border-slate-900 transition-transform hover:scale-125"
        />
        <span className="absolute right-3 text-[10px] font-semibold text-rose-400 pointer-events-none select-none">
          false
        </span>
      </div>
    </div>
  ) : (
    <Handle
      type="source"
      position={Position.Right}
      id="output-0"
      className="!w-3 !h-3 !bg-emerald-500 !border-2 !border-slate-900 !-right-1.5 transition-transform hover:scale-125"
    />
  )}
```

### 2.2 Key Flaws Identified

1. **Violation of Principle 3 (Descriptor-Driven UI):**
   The ports for Switch (`0`, `1`, `2`, `3`, `fallback`) and IF (`true`, `false`) are hardcoded string literals inside JSX rather than driven by the backend descriptor. Any future node or port schema modification requires modifying component code.
2. **Missing `descriptor` in `NodeProps.data`:**
   The `data` prop received by `CustomNode` only contains `nodeData` and `status`. There is no `descriptor` property in `data`, so `CustomNode` cannot query `descriptor.outputs` even if it wanted to.
3. **Hardcoded Trigger Detection:**
   `isTrigger` (lines 48–52) manually enumerates 4 specific trigger string types. If a new trigger node is introduced, input handles are improperly rendered unless this list is manually updated. With `descriptor` attached, this can check `descriptor.category === 'trigger'`.
4. **Non-Uniform Port Color Semantics:**
   In Switch, all 5 output handles use `!bg-amber-500`, while IF uses `!bg-emerald-500` for output 0 and `!bg-rose-500` for output 1, and default nodes use `!bg-emerald-500`. Standardizing to **Primary accent for `output-0`** and **Neutral (`slate-400`) for `output-1..N`** creates a clean, predictable hierarchy.

---

## 3. Examination of `App.tsx` (Node Instantiation and Loading)

### 3.1 Current Code Analysis

In `deskmation/frontend/src/App.tsx`:

#### Case A: Loading Workflow to Canvas (Lines 125–135)
```tsx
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
    ...
  }, []);
```
**Finding:** `descriptor` is **not** attached to `data`. Furthermore, `loadWorkflowToCanvas` has an empty dependency array `[]`, meaning it does not capture the component-level `descriptors` state.

#### Case B: Adding a New Node (Lines 452–478)
```tsx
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
    ...
```
**Finding:** At line 453, `desc` is already looked up via `descriptors.find((d) => d.type === nodeType)`, but at line 470 it is **discarded** instead of being placed into `newFlowNode.data.descriptor`!

#### Case C: Descriptor Loading Lifecycle & Timing (Lines 107–122)
```tsx
  useEffect(() => {
    async function initData() {
      try {
        if (window.go?.main?.App) {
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
```
**Finding:** `GetAvailableNodes()` resolves asynchronously. If `loadWorkflowToCanvas` is called before descriptors finish loading, or if the canvas nodes exist before `setDescriptors` executes, nodes on canvas will initially have `descriptor: undefined`.

### 3.2 Solution for `App.tsx`

To guarantee that `descriptor` is always attached:
1. **In `loadWorkflowToCanvas`:**
   Attach `descriptor: descriptors.find((d) => d.type === n.type)` to `data`. Include `descriptors` in the `useCallback` dependency array: `[descriptors]`.
2. **In `handleAddNode`:**
   Add `descriptor: desc` directly to `newFlowNode.data`:
   ```tsx
   data: {
     nodeData: newNodeData,
     descriptor: desc,
   }
   ```
3. **Reactive Re-hydration Effect in `App.tsx`:**
   Add a `useEffect` watching `descriptors`:
   ```tsx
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
   ```
   This guarantees that if descriptors load a few milliseconds after canvas mount, existing canvas nodes are immediately updated without a full workflow reload.

4. **Persistence Safety (`getSerializedWorkflow`):**
   In `App.tsx` lines 183–186:
   ```tsx
   nodes: nodes.map((n) => ({
     ...((n.data as any)?.nodeData || {}),
     position: n.position,
   }))
   ```
   `getSerializedWorkflow` extracts only `nodeData` and `position`. Placing `descriptor` in `n.data` will NOT leak into the saved JSON or backend workflow schema, preserving invariant C1.

---

## 4. Design of Dynamic Handle Rendering in `CustomNode.tsx`

### 4.1 Type Contract

Define and export `CustomNodeData` in `types/workflow.ts` or in `CustomNode.tsx`:

```typescript
import { WorkflowNode, NodeDescriptor } from '../types/workflow';

export interface CustomNodeData {
  nodeData: WorkflowNode;
  descriptor?: NodeDescriptor;
  status?: 'success' | 'error' | 'running';
}
```

### 4.2 Detailed Logic Rules

1. **Sink Node Detection:**
   A node is a sink node if:
   - `descriptor?.outputs !== undefined && descriptor.outputs.length === 0`, OR
   - `node.nodeData?.type === 'deskmation.stopAndError'` (graceful fallback).
   Sink nodes return `null` (zero output handles).

2. **Trigger Node Input Suppression:**
   A node is a trigger node if:
   - `descriptor?.category === 'trigger'`, OR
   - `node.nodeData?.type?.includes('Trigger')`.
   Trigger nodes do not render the target (input) handle on the left.

3. **Multi-Port Output Rendering (`outputs.length > 1`):**
   - Container:
     ```tsx
     <div className="absolute -right-1.5 top-0 bottom-0 flex flex-col justify-around py-1">
     ```
   - For each output at `idx` with name `outputName`:
     - React Flow Handle:
       - `type="source"`
       - `position={Position.Right}`
       - `id={`output-${idx}`}`
       - Size: `!w-2.5 !h-2.5`
       - Colors:
         - `idx === 0`: `!bg-emerald-500` (primary accent)
         - `idx > 0`: `!bg-slate-400` (neutral secondary)
       - Border: `!border-2 !border-slate-900`
     - Label display:
       - Placed at `absolute right-2.5 text-[9px] font-semibold select-none pointer-events-none`
       - Label text color:
         - `idx === 0`: `text-emerald-400`
         - `idx > 0`: `text-slate-400`
       - Text content: `outputName` (e.g. `'0'`, `'1'`, `'fallback'`, `'true'`, `'false'`).

4. **Single-Port Output Rendering (`outputs.length === 1`):**
   - For standard nodes (25 backend nodes) where `outputs: ["main"]`:
     - Render single `<Handle type="source" position={Position.Right} id="output-0" className="!w-3 !h-3 !bg-emerald-500 !border-2 !border-slate-900 !-right-1.5" />`.
     - Do **not** display the text `'main'` by default, keeping standard nodes clean and uncluttered.
     - If `outputs[0] !== 'main'` and `outputs[0]` is a descriptive label, display label text at `absolute right-3`.

5. **Fallback Rendering (`outputs` undefined or empty fallback):**
   - If `descriptor` has not yet loaded and node is not a sink node:
     - Render a single `<Handle type="source" position={Position.Right} id="output-0" ... />`.
     - This guarantees zero UI breaks during initial load or when viewing legacy/custom workflows without descriptors.

---

## 5. Concrete Proposed Code Changes

### 5.1 Proposed `CustomNode.tsx` Implementation

```tsx
import React, { memo } from 'react';
import { Handle, Position, NodeProps } from '@xyflow/react';
import {
  Play, Globe, GitBranch, FileText, Edit, Code, Clock, Radio,
  CheckCircle2, XCircle, Loader2, Terminal, FolderSync, Archive,
  Key, Bell, Shuffle, Filter, ListOrdered, Hourglass, AlertOctagon,
  FileSpreadsheet, CodeXml, Calendar, Database, Send, MessageCircle,
  Hash, Mail
} from 'lucide-react';
import { WorkflowNode, NodeDescriptor } from '../types/workflow';

export interface CustomNodeData {
  nodeData: WorkflowNode;
  descriptor?: NodeDescriptor;
  status?: 'success' | 'error' | 'running';
}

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

export const CustomNode = memo(({ data, selected }: NodeProps) => {
  const node = data as unknown as CustomNodeData;
  const descriptor = node.descriptor;
  const outputs = descriptor?.outputs;

  const isTrigger =
    descriptor?.category === 'trigger' ||
    node.nodeData?.type === 'deskmation.manualTrigger' ||
    node.nodeData?.type === 'deskmation.scheduleTrigger' ||
    node.nodeData?.type === 'deskmation.webhookTrigger' ||
    node.nodeData?.type === 'deskmation.localFileTrigger';

  const isSinkNode =
    node.nodeData?.type === 'deskmation.stopAndError' ||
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

      return (
        <div className="relative flex items-center">
          <Handle
            type="source"
            position={Position.Right}
            id="output-0"
            className="!w-3 !h-3 !bg-emerald-500 !border-2 !border-slate-900 !-right-1.5 transition-transform hover:scale-125"
          />
          {showLabel && (
            <span className="absolute right-3 text-[10px] font-semibold text-emerald-400 pointer-events-none select-none">
              {portName}
            </span>
          )}
        </div>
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
      {/* Target handle (Input) - not shown for Trigger nodes */}
      {!isTrigger && (
        <Handle
          type="target"
          position={Position.Left}
          className="!w-3 !h-3 !bg-sky-500 !border-2 !border-slate-900 !-left-1.5 transition-transform hover:scale-125"
        />
      )}

      <div className="flex items-center gap-3">
        <div className="flex items-center justify-center w-10 h-10 rounded-lg bg-slate-800 border border-slate-700/60 shadow-inner">
          {renderNodeIcon(node.nodeData?.type || '')}
        </div>
        <div className="flex-1 min-w-0">
          <div className="text-sm font-semibold text-slate-100 truncate">
            {node.nodeData?.name || 'Node'}
          </div>
          <div className="text-xs text-slate-400 truncate">
            {node.nodeData?.type?.split('.').pop() || 'Action'}
          </div>
        </div>

        {/* Status indicators */}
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

      {/* Dynamic Source handles */}
      {renderOutputs()}
    </div>
  );
});

CustomNode.displayName = 'CustomNode';
```

### 5.2 Proposed `App.tsx` Integration Changes

#### Edit 1: In `loadWorkflowToCanvas` (Lines 125–135)
```tsx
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
    ...
  }, [descriptors]);
```

#### Edit 2: In `handleAddNode` (Lines 452–474)
```tsx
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
        descriptor: desc,
      },
    };

    setNodes((prev) => [...prev, newFlowNode]);
    setWorkflow((prev) => ({
      ...prev,
      nodes: [...prev.nodes, newNodeData],
    }));
  };
```

#### Edit 3: In `useEffect` for Descriptor Re-hydration (After Line 122)
```tsx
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
```

---

## 6. Synthesis & Cross-Component Compatibility

| Component / Utility | Integration Point | Compatibility Guarantee |
|---|---|---|
| `connectionUtils.ts` (F0.1) | `getOutputIndex(sourceHandle)` | Expects `output-0`, `output-1`, ..., `output-4`. Dynamically generated handles match this exact template. |
| `connectionUtils.ts` (F0.2) | `serializeConnections(edges)` | Reads `edge.sourceHandle`. Handles produced by dynamic output ports serialize cleanly into sparse connection arrays. |
| `connectionUtils.ts` (F0.3) | `deserializeConnections(connections)` | Generates `sourceHandle: output-${outputIndex}`. Matches the `id: output-${idx}` of the dynamic handles 1:1. |
| `RightDock.tsx` / `PropertyPanel.tsx` | `node`, `descriptor` | Unaffected. `PropertyPanel` continues receiving `selectedNode` and descriptor as expected. |
| Wails Backend Execution | `RunWorkflow(workflow)` | Serialization strips `descriptor` and serializes pure `WorkflowNode` objects, preserving backend Go execution runtime intact. |

---
*Report certified by `explorer_m0_2`.*
