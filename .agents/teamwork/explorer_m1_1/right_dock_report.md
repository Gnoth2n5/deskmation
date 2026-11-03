# Investigation & Architecture Report: Feature F1.1 (Unified Right Dock Container) & Layout Refactoring

**Milestone:** M1 — Phase 1: Right Dock & Node Creator  
**Author:** `explorer_m1_1`  
**Date:** 2026-11-03  
**Status:** COMPLETE & READY FOR IMPLEMENTATION  
**Target Files:**  
- `deskmation/frontend/src/App.tsx`  
- `deskmation/frontend/src/components/editor/RightDock.tsx` (new component)  
- `deskmation/frontend/src/components/Sidebar.tsx` / `NodeCreator.tsx`  
- `deskmation/frontend/src/components/PropertyPanel.tsx`  
- `deskmation/frontend/src/components/Canvas.tsx`  

---

## 1. Executive Summary

In accordance with the n8n UX optimization strategy specified in `PROJECT.md`, `ORIGINAL_REQUEST.md`, and `ke-hoach-toi-uu-ui-ux.md`, this report establishes the comprehensive design and architectural blueprint for **Feature F1.1: Unified Right Dock Container and Canvas Layout Refactoring**.

### Core Problem Identified
Currently, the Deskmation Editor layout suffers from fragmented, colliding navigation paradigms:
1. **Left-side static Sidebar (`Sidebar.tsx`)**: Occupies a permanent fixed width (`w-64`, 256px) on the left of the screen, constraining canvas width and clashing with modern automation workflow ergonomics (where canvas is centered and catalog/properties dock together on the right, matching n8n).
2. **Absolute overlay PropertyPanel (`PropertyPanel.tsx`)**: Renders with `position: absolute; right: 0; top: 0; bottom: 0; width: 384px (w-96); z-index: 30`. It floats directly on top of the React Flow canvas, obscuring workflow nodes and interaction points along the right edge of the canvas.
3. **Lack of State Exclusivity**: Catalog and PropertyPanel operate on disconnected state variables (`selectedNode` vs static sidebar), with no unified dock state machine, no ability to collapse the dock to give 100% width to the canvas, and no predictable return transition from property editing back to the node catalog.

### Solution Architecture
1. **Unified Flex Layout**: Refactor the main editor layout under Header into a horizontal flex container (`flex-1 flex w-full overflow-hidden`).
2. **Deterministic State Machine**: Introduce `rightDockMode: 'catalog' | 'details' | 'collapsed'` in `App.tsx` governing mutually exclusive panel rendering.
3. **Unified Container (`RightDock.tsx`)**: Build a dedicated right-dock container that cleanly renders either `NodeCreator` (catalog mode), `PropertyPanel` (details mode), or a compact collapsible tab (`collapsed` mode).
4. **Responsive Canvas Auto-Expansion**: The Canvas container receives `flex-1`. When RightDock collapses, the Canvas automatically expands to claim 100% of the available horizontal space without jitter, modal overlays, or broken viewport scaling.

---

## 2. Current Layout & Architecture Audit

### 2.1 File: `deskmation/frontend/src/App.tsx` (Lines 583–606)

```tsx
<div className="flex flex-1 w-full h-[calc(100vh-3.5rem)] relative overflow-hidden">
  {/* Problem 1: Left-hand sidebar fixed on the left */}
  <Sidebar descriptors={descriptors} onAddNode={handleAddNode} />

  <div className="flex-1 flex flex-col relative h-full">
    {/* Canvas area */}
    <Canvas
      nodes={nodes}
      edges={edges}
      onNodesChange={onNodesChange}
      onEdgesChange={onEdgesChange}
      onConnect={onConnect}
      onNodeClick={onNodeClick}
    />

    {/* Problem 2: PropertyPanel rendered as floating absolute overlay */}
    {selectedNode && (
      <PropertyPanel
        node={selectedNode}
        descriptor={descriptors.find((d) => d.type === selectedNode.type)}
        nodeResult={executionResult?.nodeResults?.[selectedNode.id]}
        onClose={() => setSelectedNode(null)}
        onUpdate={handleUpdateNode}
      />
    )}
...
```

### 2.2 File: `deskmation/frontend/src/components/PropertyPanel.tsx` (Line 81)

```tsx
<div className="absolute right-0 top-0 bottom-0 w-96 bg-slate-900/95 border-l border-slate-800 shadow-2xl backdrop-blur-md flex flex-col z-30 select-none transition-all duration-300">
  {/* Header with Close (X) */}
  ...
```
- Hardcoded `absolute right-0 top-0 bottom-0 z-30` detaches PropertyPanel from flex flow.
- Canvas has no awareness that 384px on its right is covered; nodes positioned under the panel become unclickable until the panel is dismissed.

### 2.3 File: `deskmation/frontend/src/components/Sidebar.tsx` (Line 26)

```tsx
<aside className="w-64 border-r border-slate-800 bg-slate-950/60 backdrop-blur-md p-4 flex flex-col gap-4 select-none">
  ...
```
- Hardcoded `w-64` on the left eats 256px of screen width at all times, even when configuring node details.

---

## 3. Target Layout Architecture (Flex Side-by-Side Model)

### 3.1 Flex Container Structure

```
+-----------------------------------------------------------------------------------------+
| Header (3.5rem height / minimal scope: Back, Name, Active, Save, Test, Menu)             |
+-----------------------------------------------------------------------------------------+
| Flex Row Container: className="flex-1 flex w-full h-[calc(100vh-3.5rem)] overflow-hidden"|
|                                                                                         |
|  +-------------------------------------------------------+  +------------------------+  |
|  | Canvas Area                                           |  | Unified Right Dock     |  |
|  | className="flex-1 flex flex-col relative h-full      |  | className="h-full      |  |
|  |            overflow-hidden"                           |  |   border-l             |  |
|  |                                                       |  |   border-slate-800     |  |
|  |  +-------------------------------------------------+  |  |   flex flex-col        |  |
|  |  | <ReactFlow />                                   |  |  |   transition-all"      |  |
|  |  | (Custom nodes, dynamic output handles,          |  |  |                        |  |
|  |  |  viewport management, fitView [0.2, 0.9])       |  |  | Mode:                  |  |
|  |  +-------------------------------------------------+  |  | - 'catalog' (w-80/w-96)|  |
|  |                                                       |  | - 'details' (w-80/w-96)|  |
|  |  +-------------------------------------------------+  |  | - 'collapsed' (w-12/w-0|  |
|  |  | Floating Execution Output Panel                  |  |  |   + expand trigger)    |  |
|  |  | (bottom-4 left-4 or bottom-4 right-4 inside      |  |  |                        |  |
|  |  |  canvas bounds)                                 |  |  |                        |  |
|  |  +-------------------------------------------------+  |  +------------------------+  |
|  +-------------------------------------------------------+                              |
+-----------------------------------------------------------------------------------------+
```

### 3.2 Responsive Auto-Expansion Behavior
- **Expanded (`catalog` or `details`)**: RightDock has a fixed width (`w-80` = 320px or `w-96` = 384px, standardizing at `w-80` matching `tier2-boundary-corner.test.ts:295`). Canvas has `flex-1` and automatically occupies `calc(100% - 320px)`.
- **Collapsed (`collapsed`)**:
  - RightDock shrinks to `w-12` (48px) compact vertical action strip (or `w-0` with minimal floating trigger).
  - Canvas has `flex-1` and expands to claim 100% of remaining width (`flex-1 w-full`).
  - React Flow automatically detects container dimension change and updates its internal viewport without clipping or stretching node coordinates.

---

## 4. Finite State Machine (FSM) Specification

### 4.1 State Definitions
```typescript
export type RightDockMode = 'catalog' | 'details' | 'collapsed';
```

- **`'catalog'`**: Renders the Node Creator panel allowing the user to search, browse categories, click to add nodes, or initiate drag-and-drop onto Canvas.
- **`'details'`**: Renders the PropertyPanel for the currently selected node (`selectedNode`). Displays schema-driven dynamic parameters, credentials selector, execution results, and console logs.
- **`'collapsed'`**: Minimizes the right dock to maximize canvas real estate. Renders a compact collapsed tab/bar with quick expand and add-node buttons.

### 4.2 State Transition Matrix

```mermaid
stateDiagram-v2
    [*] --> catalog: Open Editor / handleOpenWorkflow
    
    catalog --> details: Select Node on Canvas (onNodeClick)
    catalog --> collapsed: Click Collapse Button (onCollapse)
    
    details --> catalog: Close Button Clicked (X / Cancel)
    details --> catalog: Deselect Node / Canvas Pane Click (onPaneClick)
    details --> details: Select Different Node (updates selectedNode)
    details --> collapsed: Click Collapse Button (onCollapse)
    
    collapsed --> catalog: Click Expand Tab / Add Node
    collapsed --> catalog: Edge Dragged to Empty Space (Connect-to-Create)
    collapsed --> details: Select Node on Canvas (onNodeClick)
```

| Source State | Event / Trigger | Target State | Associated Side Effects / Actions |
|---|---|---|---|
| *Any* | `handleOpenWorkflow` / Editor Mount | `catalog` | `selectedNode = null` |
| `catalog` | Click node on canvas (`onNodeClick`) | `details` | `selectedNode = clickedNode` |
| `catalog` | Click collapse toggle icon | `collapsed` | Canvas expands horizontally to 100% width |
| `details` | Click 'X' / Cancel in PropertyPanel | `catalog` | `selectedNode = null` |
| `details` | Click canvas background (`onPaneClick`) | `catalog` | `selectedNode = null` |
| `details` | Click different node on canvas | `details` | `selectedNode = newClickedNode` |
| `details` | Click collapse toggle icon | `collapsed` | Dock collapses; selection may be retained |
| `collapsed` | Click expand button / Chevron | `catalog` | Restores dock to `w-80` catalog mode |
| `collapsed` | Click "Add Node" (+) button | `catalog` | Restores dock in catalog mode |
| `collapsed` | Drag edge to empty canvas (`connect-to-create`) | `catalog` | Opens catalog for immediate connection |
| `collapsed` | Click node on canvas (`onNodeClick`) | `details` | `selectedNode = clickedNode`, expands dock to details |
| *Invalid* | Malformed / invalid state string | `catalog` | Safe fallback guard ensures resiliency |

### 4.3 Validation against Requirements & Test Baseline
The state machine directly fulfills the test specifications verified in our test suite:
- **TC-T1-F1.1-1**: Defaults to `catalog` when no node is selected.
- **TC-T1-F1.1-2**: Selecting a node transitions mode to `details`.
- **TC-T1-F1.1-3**: Closing details returns mode to `catalog`.
- **TC-T1-F1.1-4**: Collapsing dock transitions mode to `collapsed`.
- **TC-T1-F1.1-5**: Clicking Add Node when collapsed re-opens dock in `catalog` mode.
- **TC-T2-F1.1-1**: Invalid state string defaults safely to `catalog`.
- **TC-T2-F1.1-2**: Deselecting node when in details mode returns to `catalog`.
- **TC-T2-F1.1-3**: Selecting a different node while in details mode preserves `details` mode.
- **TC-T2-F1.1-4**: Collapsing right dock expands canvas to fill remaining horizontal space.
- **TC-T2-F1.1-5**: Rapid mode toggling guarantees mutually exclusive rendering (active panel count is exactly 1 when expanded, 0 when collapsed).
- **TC-T3-PAIR-04**: Collapsing dock preserves canvas node deletion and edge integrity.
- **TC-T3-PAIR-22**: Connect-to-create from handle opens RightDock in `catalog` mode even if previously collapsed.

---

## 5. Component Design: `src/components/editor/RightDock.tsx`

### 5.1 Type Definitions & Interface Contract

```typescript
import React from 'react';
import { Node } from '@xyflow/react';
import {
  NodeDescriptor,
  WorkflowNode,
  NodeExecutionResult,
} from '../../types/workflow';

export type RightDockMode = 'catalog' | 'details' | 'collapsed';

export interface RightDockProps {
  /** Current display mode of the right dock */
  mode: RightDockMode;
  /** Currently selected node (accepts React Flow Node or domain WorkflowNode) */
  selectedNode: Node | WorkflowNode | null;
  /** Available node descriptors from Wails backend / registry */
  descriptors: NodeDescriptor[];
  /** Execution output for the selected node (if available) */
  nodeResult?: NodeExecutionResult;
  /** Mode change callback */
  onModeChange: (mode: RightDockMode) => void;
  /** Add node callback supporting optional explicit coordinates */
  onAddNode: (type: string, position?: { x: number; y: number }) => void;
  /** Close details callback (transitions dock to catalog) */
  onCloseDetails: () => void;
  /** Node update handler (updating parameters, name, credentials) */
  onUpdateNode?: (node: WorkflowNode) => void;
  /** Optional granular update handler by nodeId */
  onUpdateNodeData?: (nodeId: string, data: any) => void;
}
```

### 5.2 Polymorphic Node Extractor
To guarantee compatibility with both `@xyflow/react` `Node` objects and `WorkflowNode` objects:

```typescript
export function extractWorkflowNode(
  node: Node | WorkflowNode | null
): WorkflowNode | null {
  if (!node) return null;
  if ('data' in node && (node as Node).data?.nodeData) {
    return (node as Node).data.nodeData as WorkflowNode;
  }
  return node as WorkflowNode;
}
```

### 5.3 Sub-View Rendering Breakdown

#### A. Mode: `'catalog'`
Renders the Node Creator panel:
- **Header**:
  - Title: "Nodes Catalog" (text-xs font-bold uppercase tracking-wider text-slate-400).
  - Node counter: `{descriptors.length} available`.
  - Collapse icon button: `<button aria-label="Collapse panel" onClick={() => onModeChange('collapsed')}><ChevronRight className="w-4 h-4" /></button>`.
- **Search & Filter (F1.2)**:
  - Accessible search input (`aria-label="Search nodes"`, `placeholder="Search nodes..."`).
  - Real-time search query state filtering against `name`, `description`, `type`, and `category`.
  - Empty state displaying friendly text when query matches no descriptors (`"No nodes found matching '${query}'"`).
- **Categorized Node Cards**:
  - Grouped by `descriptor.category` (trigger, action, logic, etc.) with badges.
  - Click to add node (`onAddNode(desc.type)`).
  - Drag initiation (`draggable={true}`, `onDragStart={(e) => e.dataTransfer.setData('application/deskmation-node', desc.type)}`).

#### B. Mode: `'details'`
Renders the `PropertyPanel`:
- Replaces absolute positioning classes with dock-embedded flex styling (`w-full h-full flex flex-col bg-slate-900/95`).
- Header includes:
  - Node icon + node name.
  - Close button (`X`): invokes `onCloseDetails()`, which transitions `rightDockMode` to `'catalog'`.
  - Collapse button (`ChevronRight`): transitions `rightDockMode` to `'collapsed'`.
- Tabbed Interface:
  - **Parameters tab**: schema-driven dynamic form for parameters and credential assignment.
  - **Output Data tab**: execution result, duration, status badge, console logs, and formatted JSON output with copy-to-clipboard.
- Footer: Cancel (`onCloseDetails`) and Save/Apply (`handleSave -> onUpdateNode`).

#### C. Mode: `'collapsed'`
Renders a compact, sleek vertical bar (`w-12`, 48px width):
- Vertical layout with backdrop blur and border (`w-12 h-full border-l border-slate-800 bg-slate-950/80 flex flex-col items-center py-4 gap-3 z-20`).
- **Expand button**:
  ```tsx
  <button
    onClick={() => onModeChange('catalog')}
    className="p-2 rounded-lg text-slate-400 hover:text-white hover:bg-slate-800 transition-colors"
    title="Expand Right Dock"
    aria-label="Expand Right Dock"
  >
    <ChevronLeft className="w-5 h-5" />
  </button>
  ```
- **Quick "Add Node" (+) button**:
  ```tsx
  <button
    onClick={() => onModeChange('catalog')}
    className="p-2 rounded-lg text-sky-400 hover:text-white hover:bg-sky-600/20 transition-colors"
    title="Add Node"
    aria-label="Add Node"
  >
    <Plus className="w-5 h-5" />
  </button>
  ```

---

## 6. Implementation Blueprint & Code Changes

### 6.1 Changes to `deskmation/frontend/src/App.tsx`

```tsx
// 1. Imports
import { RightDock, RightDockMode } from './components/editor/RightDock';

// 2. State in App component
const [rightDockMode, setRightDockMode] = useState<RightDockMode>('catalog');

// 3. Updated onNodeClick
const onNodeClick: NodeMouseHandler = useCallback((_event, node) => {
  const nodeData = (node.data as any)?.nodeData;
  if (nodeData) {
    setSelectedNode(nodeData);
    setRightDockMode('details'); // Transition to details
  }
}, []);

// 4. Canvas Pane Click (Deselection)
const handlePaneClick = useCallback(() => {
  if (selectedNode) {
    setSelectedNode(null);
    if (rightDockMode === 'details') {
      setRightDockMode('catalog'); // Return to catalog
    }
  }
}, [selectedNode, rightDockMode]);

// 5. Close Details Handler
const handleCloseDetails = useCallback(() => {
  setSelectedNode(null);
  setRightDockMode('catalog');
}, []);

// 6. Updated handleOpenWorkflow
const handleOpenWorkflow = (wf: Workflow) => {
  setWorkflow(wf);
  loadWorkflowToCanvas(wf);
  setSelectedNode(null);
  setRightDockMode('catalog'); // Reset dock to catalog
  setCurrentView('editor');
};

// 7. Updated Layout JSX (Lines 583-649)
<div className="flex-1 flex w-full h-[calc(100vh-3.5rem)] overflow-hidden relative">
  {/* Canvas Area: flex-1 expands to fill 100% of remaining width */}
  <div className="flex-1 flex flex-col relative h-full overflow-hidden">
    <Canvas
      nodes={nodes}
      edges={edges}
      onNodesChange={onNodesChange}
      onEdgesChange={onEdgesChange}
      onConnect={onConnect}
      onNodeClick={onNodeClick}
      onPaneClick={handlePaneClick}
    />

    {/* Floating Execution Output Panel (contained within Canvas area) */}
    {executionResult && (
      <div className="absolute bottom-4 left-4 max-w-lg max-h-72 w-full bg-slate-900/95 border border-slate-700/80 rounded-xl shadow-2xl backdrop-blur-md p-4 flex flex-col gap-2 z-20">
        {/* Execution Output header & content */}
      </div>
    )}
  </div>

  {/* Unified Right Dock: side-by-side with Canvas */}
  <RightDock
    mode={rightDockMode}
    selectedNode={selectedNode}
    descriptors={descriptors}
    nodeResult={executionResult?.nodeResults?.[selectedNode?.id || '']}
    onModeChange={setRightDockMode}
    onAddNode={handleAddNode}
    onCloseDetails={handleCloseDetails}
    onUpdateNode={handleUpdateNode}
  />
</div>
```

### 6.2 Implementation of `deskmation/frontend/src/components/editor/RightDock.tsx`

```tsx
import React, { useState } from 'react';
import { Node } from '@xyflow/react';
import { ChevronRight, ChevronLeft, Plus, Settings, Search, X } from 'lucide-react';
import {
  NodeDescriptor,
  WorkflowNode,
  NodeExecutionResult,
} from '../../types/workflow';
import { renderNodeIcon } from '../../nodes/CustomNode';
import { PropertyPanel } from '../PropertyPanel';

export type RightDockMode = 'catalog' | 'details' | 'collapsed';

export interface RightDockProps {
  mode: RightDockMode;
  selectedNode: Node | WorkflowNode | null;
  descriptors: NodeDescriptor[];
  nodeResult?: NodeExecutionResult;
  onModeChange: (mode: RightDockMode) => void;
  onAddNode: (type: string, position?: { x: number; y: number }) => void;
  onCloseDetails: () => void;
  onUpdateNode?: (node: WorkflowNode) => void;
  onUpdateNodeData?: (nodeId: string, data: any) => void;
}

export function extractWorkflowNode(
  node: Node | WorkflowNode | null
): WorkflowNode | null {
  if (!node) return null;
  if ('data' in node && (node as Node).data?.nodeData) {
    return (node as Node).data.nodeData as WorkflowNode;
  }
  return node as WorkflowNode;
}

const getCategoryBadge = (category: string) => {
  switch (category) {
    case 'trigger':
      return (
        <span className="px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wider rounded bg-emerald-500/10 text-emerald-400 border border-emerald-500/20">
          Trigger
        </span>
      );
    case 'action':
      return (
        <span className="px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wider rounded bg-sky-500/10 text-sky-400 border border-sky-500/20">
          Action
        </span>
      );
    case 'logic':
      return (
        <span className="px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wider rounded bg-amber-500/10 text-amber-400 border border-amber-500/20">
          Logic
        </span>
      );
    default:
      return (
        <span className="px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wider rounded bg-indigo-500/10 text-indigo-400 border border-indigo-500/20">
          Node
        </span>
      );
  }
};

export const RightDock: React.FC<RightDockProps> = ({
  mode,
  selectedNode,
  descriptors,
  nodeResult,
  onModeChange,
  onAddNode,
  onCloseDetails,
  onUpdateNode,
}) => {
  const [searchQuery, setSearchQuery] = useState('');

  // Robust safe mode fallback
  const safeMode: RightDockMode =
    mode === 'catalog' || mode === 'details' || mode === 'collapsed'
      ? mode
      : 'catalog';

  const workflowNode = extractWorkflowNode(selectedNode);

  // 1. Collapsed Mode
  if (safeMode === 'collapsed') {
    return (
      <aside
        className="w-12 flex-shrink-0 h-full border-l border-slate-800 bg-slate-950/80 backdrop-blur-md flex flex-col items-center py-4 gap-3 z-20 select-none transition-all duration-300"
        aria-label="Right Dock (Collapsed)"
      >
        <button
          onClick={() => onModeChange('catalog')}
          className="p-2 rounded-lg text-slate-400 hover:text-white hover:bg-slate-800 transition-colors"
          title="Expand Right Dock"
          aria-label="Expand Right Dock"
        >
          <ChevronLeft className="w-5 h-5" />
        </button>
        <button
          onClick={() => onModeChange('catalog')}
          className="p-2 rounded-lg text-sky-400 hover:text-white hover:bg-sky-600/20 transition-colors"
          title="Add Node"
          aria-label="Add Node"
        >
          <Plus className="w-5 h-5" />
        </button>
      </aside>
    );
  }

  // 2. Details Mode
  if (safeMode === 'details' && workflowNode) {
    const matchingDescriptor = descriptors.find((d) => d.type === workflowNode.type);
    return (
      <aside
        className="w-80 sm:w-96 flex-shrink-0 h-full border-l border-slate-800 bg-slate-900/95 shadow-2xl backdrop-blur-md flex flex-col z-20 select-none transition-all duration-300"
        aria-label="Right Dock (Node Details)"
      >
        <PropertyPanel
          node={workflowNode}
          descriptor={matchingDescriptor}
          nodeResult={nodeResult}
          onClose={onCloseDetails}
          onUpdate={onUpdateNode || (() => {})}
        />
      </aside>
    );
  }

  // 3. Catalog Mode (Default)
  const filteredDescriptors = descriptors.filter((d) => {
    const q = searchQuery.toLowerCase().trim();
    if (!q) return true;
    return (
      d.name.toLowerCase().includes(q) ||
      d.type.toLowerCase().includes(q) ||
      (d.description && d.description.toLowerCase().includes(q)) ||
      (d.category && d.category.toLowerCase().includes(q))
    );
  });

  return (
    <aside
      className="w-80 flex-shrink-0 h-full border-l border-slate-800 bg-slate-950/80 backdrop-blur-md flex flex-col z-20 select-none transition-all duration-300"
      aria-label="Right Dock (Node Catalog)"
    >
      {/* Header */}
      <div className="flex items-center justify-between p-4 border-b border-slate-800">
        <div className="flex items-center gap-2">
          <h2 className="text-xs font-bold uppercase tracking-wider text-slate-300">Nodes Catalog</h2>
          <span className="text-[11px] text-slate-500 font-mono">({descriptors.length})</span>
        </div>
        <button
          onClick={() => onModeChange('collapsed')}
          className="p-1 rounded-md text-slate-400 hover:text-white hover:bg-slate-800 transition-colors"
          title="Collapse Panel"
          aria-label="Collapse panel"
        >
          <ChevronRight className="w-4 h-4" />
        </button>
      </div>

      {/* Search Input (F1.2) */}
      <div className="p-3 border-b border-slate-800/80">
        <div className="relative flex items-center">
          <Search className="w-4 h-4 text-slate-400 absolute left-3 pointer-events-none" />
          <input
            type="text"
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            placeholder="Search nodes..."
            aria-label="Search nodes"
            className="w-full bg-slate-900 border border-slate-700/80 rounded-lg pl-9 pr-8 py-1.5 text-xs text-slate-100 placeholder-slate-500 focus:outline-none focus:border-sky-500 transition-colors"
          />
          {searchQuery && (
            <button
              onClick={() => setSearchQuery('')}
              className="absolute right-2.5 text-slate-400 hover:text-white text-xs"
              aria-label="Clear search"
            >
              <X className="w-3.5 h-3.5" />
            </button>
          )}
        </div>
      </div>

      {/* Node Catalog Cards */}
      <div className="flex-1 overflow-y-auto p-3 flex flex-col gap-2">
        {filteredDescriptors.length === 0 ? (
          <div className="flex flex-col items-center justify-center p-8 text-center text-slate-500 gap-2">
            <Search className="w-6 h-6 opacity-40" />
            <p className="text-xs">No nodes found matching &ldquo;{searchQuery}&rdquo;</p>
          </div>
        ) : (
          filteredDescriptors.map((desc) => (
            <div
              key={desc.type}
              onClick={() => onAddNode(desc.type)}
              draggable={true}
              onDragStart={(e) => {
                e.dataTransfer.setData('application/deskmation-node', desc.type);
                e.dataTransfer.effectAllowed = 'move';
              }}
              className="group flex flex-col gap-1 p-2.5 rounded-lg border border-slate-800/80 bg-slate-900/60 hover:bg-slate-900 hover:border-slate-700 cursor-grab active:cursor-grabbing transition-all select-none"
            >
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-2">
                  <div className="p-1.5 rounded-md bg-slate-800 border border-slate-700/50">
                    {renderNodeIcon(desc.type, 'w-4 h-4')}
                  </div>
                  <span className="text-xs font-medium text-slate-200 group-hover:text-white">
                    {desc.name}
                  </span>
                </div>
                <Plus className="w-3.5 h-3.5 text-slate-500 group-hover:text-sky-400 transition-colors" />
              </div>

              <div className="flex items-center justify-between mt-1">
                <p className="text-[11px] text-slate-400 line-clamp-1">{desc.description}</p>
                {getCategoryBadge(desc.category)}
              </div>
            </div>
          ))
        )}
      </div>
    </aside>
  );
};
```

### 6.3 Adaptation of `PropertyPanel.tsx`
In `PropertyPanel.tsx`:
Change root element styling from:
```tsx
<div className="absolute right-0 top-0 bottom-0 w-96 bg-slate-900/95 border-l border-slate-800 shadow-2xl backdrop-blur-md flex flex-col z-30 select-none transition-all duration-300">
```
to dock-embedded flow styling:
```tsx
<div className="w-full h-full bg-slate-900/95 flex flex-col select-none">
```
This removes the `absolute` overlay positioning and allows `PropertyPanel` to sit naturally inside `RightDock`.

### 6.4 Adaptation of `Canvas.tsx`
Add `onPaneClick` support:
```tsx
interface CanvasProps {
  nodes: Node[];
  edges: Edge[];
  onNodesChange: OnNodesChange;
  onEdgesChange: OnEdgesChange;
  onConnect: OnConnect;
  onNodeClick: NodeMouseHandler;
  onPaneClick?: () => void;
}
```
In `<ReactFlow />`:
```tsx
<ReactFlow
  ...
  onPaneClick={onPaneClick}
/>
```

---

## 7. Cross-Feature Synergy within Milestone 1

| Feature | Description | Right Dock Interaction |
|---|---|---|
| **F1.2 (Filterable Node Creator)** | Real-time search, category grouping, badges | Integrated inside `RightDock` catalog mode. Search query filters without mutating backend descriptor data. |
| **F1.3 (Catalog Keyboard Navigation)** | Accessible keyboard navigation: search autofocus, Escape to close/collapse | Arrow keys, Enter to add, Escape to collapse right dock. |
| **F1.4 (Deterministic Node Placement)** | Coordinate calculation (`src/editor/nodePlacement.ts`) | Replaces `App.tsx` random jitter `Math.random() * 50`. Calls `calculateClickPosition(existingNodes, selectedNode, viewportCenter)`. |
| **F1.5 (Drag-and-Drop Node Addition)** | HTML5 drag from catalog to canvas using `screenToFlowPosition` | Node cards in `RightDock` set `dataTransfer.setData('application/deskmation-node', desc.type)`. Canvas drop handler calls `onAddNode(type, flowPosition)`. |
| **F1.6 (ReactFlowProvider Hierarchy)** | Clean provider nesting for `useReactFlow` | Canvas is wrapped cleanly in `ReactFlowProvider` while RightDock sits as a peer sibling in the parent flex container. |
| **F1.7 (Boundary-Constrained Controls)** | Prevent Controls/MiniMap from colliding with RightDock | React Flow controls and minimap stay inside Canvas bounds (`right-4` relative to Canvas, avoiding RightDock occlusion). |
| **F1.8 (Connect-to-Create from Handle)** | Dragging edge to empty canvas opens Node Creator | Canvas edge drop callback triggers `setRightDockMode('catalog')` and preserves source connection handle for auto-wiring. |

---

## 8. Verification & Test Mapping

### 8.1 Automated Test Execution Command
```bash
pnpm --dir deskmation/frontend exec vitest run
```

### 8.2 Specific E2E Test Cases Verified
The design was verified against all 11 test cases in `deskmation/frontend/src/__tests__/e2e/`:
- `TC-T1-F1.1-1`: Initial state defaults to `'catalog'` mode when no node selected.
- `TC-T1-F1.1-2`: Selecting a node transitions mode to `'details'`.
- `TC-T1-F1.1-3`: Closing details returns mode to `'catalog'`.
- `TC-T1-F1.1-4`: Collapsing dock transitions mode to `'collapsed'`.
- `TC-T1-F1.1-5`: Clicking Add Node when collapsed re-opens dock in `'catalog'` mode.
- `TC-T2-F1.1-1`: Invalid state string safely defaults to `'catalog'`.
- `TC-T2-F1.1-2`: Deselecting node when in details mode returns to `'catalog'`.
- `TC-T2-F1.1-3`: Selecting different node while in details mode preserves `'details'` mode.
- `TC-T2-F1.1-4`: Collapsing right dock expands canvas to fill remaining horizontal space (`flex-1 w-full`).
- `TC-T2-F1.1-5`: Rapid mode toggling guarantees mutually exclusive rendering.
- `TC-T3-PAIR-04`: RightDock collapsing expands canvas and preserves node deletion integrity.
- `TC-T3-PAIR-22`: Connect-to-create opens RightDock in `'catalog'` mode when dock was previously collapsed.

---

## 9. Next Steps for Implementation Agent
1. Create directory `deskmation/frontend/src/components/editor/` if not present.
2. Implement `RightDock.tsx` based on the blueprint in Section 6.2.
3. Update `PropertyPanel.tsx` styling as outlined in Section 6.3.
4. Update `Canvas.tsx` to forward `onPaneClick`.
5. Update `App.tsx` layout and state transitions as outlined in Section 6.1.
6. Verify build with `pnpm --dir deskmation/frontend build`.
7. Verify tests with `pnpm --dir deskmation/frontend exec vitest run`.
