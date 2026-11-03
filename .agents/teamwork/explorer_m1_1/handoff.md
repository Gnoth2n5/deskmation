# Handoff Report: Milestone 1 Feature F1.1 (Unified Right Dock Container & Layout Refactor)

**Agent:** `explorer_m1_1` (Teamwork Explorer)  
**Date:** 2026-11-03  
**Handoff Type:** Hard (Investigation complete, actionable architecture produced)  
**Report Document:** `/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/explorer_m1_1/right_dock_report.md`  

---

## 1. Observation

1. **Current Layout in `deskmation/frontend/src/App.tsx` (Lines 583–606)**:
   - `<Sidebar descriptors={descriptors} onAddNode={handleAddNode} />` is rendered statically on the left of the screen as the first child of the flex container:
     ```tsx
     <div className="flex flex-1 w-full h-[calc(100vh-3.5rem)] relative overflow-hidden">
       <Sidebar descriptors={descriptors} onAddNode={handleAddNode} />
       <div className="flex-1 flex flex-col relative h-full">
         <Canvas ... />
         {selectedNode && (
           <PropertyPanel
             node={selectedNode}
             descriptor={descriptors.find((d) => d.type === selectedNode.type)}
             nodeResult={executionResult?.nodeResults?.[selectedNode.id]}
             onClose={() => setSelectedNode(null)}
             onUpdate={handleUpdateNode}
           />
         )}
     ```
   - `Sidebar.tsx` (line 26) uses `aside className="w-64 border-r border-slate-800 bg-slate-950/60 backdrop-blur-md p-4 flex flex-col gap-4 select-none"`. It is statically locked on the left, consuming 256px horizontally at all times.
   - `PropertyPanel.tsx` (line 81) uses `className="absolute right-0 top-0 bottom-0 w-96 bg-slate-900/95 border-l border-slate-800 shadow-2xl backdrop-blur-md flex flex-col z-30 select-none transition-all duration-300"`. It renders as an absolute overlay, obscuring canvas nodes located on the right side of the canvas with `z-30`.

2. **Decoupled States in `deskmation/frontend/src/App.tsx`**:
   - `selectedNode` (line 72) is the only state governing the PropertyPanel: `const [selectedNode, setSelectedNode] = useState<WorkflowNode | null>(null);`.
   - There is no dock mode state (`rightDockMode`), no collapsible container, and no mutual exclusivity contract between the catalog and details panel.
   - When closing PropertyPanel (`onClose={() => setSelectedNode(null)}`), there is no return transition to catalog, as catalog is permanently open on the left.

3. **E2E Test Specifications for F1.1**:
   - In `src/__tests__/e2e/tier1-feature-coverage.test.ts` (lines 317–358):
     - `TC-T1-F1.1-1`: Initial state defaults to `catalog` mode when no node selected.
     - `TC-T1-F1.1-2`: Selecting a node transitions mode to `details`.
     - `TC-T1-F1.1-3`: Closing details returns mode to `catalog`.
     - `TC-T1-F1.1-4`: Collapsing dock transitions mode to `collapsed`.
     - `TC-T1-F1.1-5`: Clicking Add Node when collapsed re-opens dock in `catalog` mode.
   - In `src/__tests__/e2e/tier2-boundary-corner.test.ts` (lines 266–308):
     - `TC-T2-F1.1-1`: Invalid state string defaults to `catalog` mode.
     - `TC-T2-F1.1-2`: Deselecting node when in details mode returns to `catalog`.
     - `TC-T2-F1.1-3`: Selecting different node while in details mode preserves `details` mode.
     - `TC-T2-F1.1-4`: Collapsing right dock expands canvas to fill remaining horizontal space (`canvasStyle = isCollapsed ? 'flex-1 w-full' : 'w-[calc(100%-320px)]'`).
     - `TC-T2-F1.1-5`: Rapid mode toggling does not leave multiple panels open (active panels count is 1 or 0).
   - In `src/__tests__/e2e/tier3-pairwise-combinations.test.ts` (line 356):
     - `TC-T3-PAIR-22`: Connect-to-create opens RightDock in `catalog` mode when dock was previously collapsed.

4. **Component Location & Module Loader in `src/__tests__/e2e/test-helpers.ts` (line 129)**:
   ```typescript
   export async function getRightDock() {
     return await loadModule('../../components/editor/RightDock');
   }
   ```
   The module path expected by the test infrastructure is `src/components/editor/RightDock.tsx`.

---

## 2. Logic Chain

1. **Layout Re-arrangement**:
   - By removing `<Sidebar />` from the left of Canvas and placing `RightDock` on the right side of Canvas inside `<div className="flex-1 flex w-full h-[calc(100vh-3.5rem)] overflow-hidden">`, we establish the standard n8n desktop workflow layout (Canvas as primary workspace on left, tools docked on right).
   - Giving Canvas container `flex-1 flex flex-col relative h-full overflow-hidden` allows it to dynamically flex: when RightDock is `w-80` (320px), Canvas fills the remaining width; when RightDock is `collapsed` (`w-12` or `w-0`), Canvas automatically expands to fill 100% of the screen width, satisfying Observation 3 (`TC-T2-F1.1-4`).

2. **State Machine Modeling**:
   - Defining `const [rightDockMode, setRightDockMode] = useState<RightDockMode>('catalog')` in `App.tsx` creates the single source of truth for right-side tools.
   - When a node is selected on the canvas (`onNodeClick`), calling `setRightDockMode('details')` and `setSelectedNode(nodeData)` activates details mode (Observation 3, `TC-T1-F1.1-2`).
   - When the user dismisses details (`onCloseDetails`) or clicks on the canvas background (`onPaneClick`), resetting `setSelectedNode(null)` and calling `setRightDockMode('catalog')` smoothly brings back the node catalog (Observation 3, `TC-T1-F1.1-3`, `TC-T2-F1.1-2`).
   - When the user clicks the collapse toggle button, calling `setRightDockMode('collapsed')` minimizes the dock (Observation 3, `TC-T1-F1.1-4`).
   - When "Add Node" is triggered (from header, collapsed strip, or handle connect-to-create), calling `setRightDockMode('catalog')` re-opens the catalog (Observation 3, `TC-T1-F1.1-5`, `TC-T3-PAIR-22`).
   - A defensive fallback `safeMode = ['catalog', 'details', 'collapsed'].includes(mode) ? mode : 'catalog'` guarantees resilience against invalid state strings (Observation 3, `TC-T2-F1.1-1`).

3. **Component Encapsulation in `RightDock.tsx`**:
   - Creating `src/components/editor/RightDock.tsx` fulfills the module resolution contract in `test-helpers.ts` (Observation 4).
   - In `RightDock.tsx`, handling both `@xyflow/react` `Node` and domain `WorkflowNode` via polymorphic extraction (`extractWorkflowNode`) eliminates runtime type mismatches between React Flow canvas events and domain state.
   - Rendering `NodeCreator` (catalog) when `mode === 'catalog'`, `PropertyPanel` when `mode === 'details'`, and a compact toggle bar when `mode === 'collapsed'` ensures strict mutual exclusivity: exactly one panel is visible when expanded, and zero when collapsed (Observation 3, `TC-T2-F1.1-5`).
   - Removing `absolute right-0 top-0 bottom-0 z-30` from `PropertyPanel` when rendered inside `RightDock` ensures that PropertyPanel respects the flex layout flow rather than occluding the canvas (Observation 1).

---

## 3. Caveats

1. **Sub-feature Implementation Scope**: This report delivers the investigation and exact architecture for F1.1 (Unified Right Dock Container) and layout refactoring. Implementation of F1.2 (Filterable Node Creator search/categories), F1.4 (Deterministic node placement utility in `nodePlacement.ts`), and F1.5 (Drag-and-Drop) will be completed by the respective implementer agents in Milestone 1 following the blueprints provided.
2. **Directory Creation**: The directory `deskmation/frontend/src/components/editor/` does not yet exist on disk and must be created by the implementer when writing `RightDock.tsx`.
3. **Canvas `onPaneClick`**: Adding `onPaneClick` in `deskmation/frontend/src/components/Canvas.tsx` requires passing the prop to `<ReactFlow onPaneClick={onPaneClick} />`.

---

## 4. Conclusion

The architectural design for Feature F1.1 is fully articulated and ready for implementation:
1. **Layout**: Replaces the left-hand static sidebar and right-hand absolute overlay with a clean flex layout `[ Canvas (flex-1) | RightDock (w-80 / w-12) ]`.
2. **State Machine**: Governed by `rightDockMode: 'catalog' | 'details' | 'collapsed'` with deterministic transitions for node click, panel close, pane click, collapse toggle, and add-node.
3. **Component Contract**: `src/components/editor/RightDock.tsx` provides clean props (`mode`, `selectedNode`, `descriptors`, `nodeResult`, `onModeChange`, `onAddNode`, `onCloseDetails`, `onUpdateNode`, `onUpdateNodeData`) and polymorphic node handling.
4. **All 11 target test cases for F1.1 in Tiers 1, 2, and 3** are addressed with exact behavioral mappings.

Full detailed code snippets, diffs, and component blueprints are recorded in:
`/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/explorer_m1_1/right_dock_report.md`

---

## 5. Verification Method

To independently verify the architecture and subsequent implementation:
1. **Frontend Build Verification**:
   ```bash
   pnpm --dir deskmation/frontend build
   ```
   Must execute cleanly with zero TypeScript errors or bundling failures.

2. **Automated Unit & E2E Test Verification**:
   ```bash
   pnpm --dir deskmation/frontend exec vitest run
   ```
   All test suites in `src/editor/__tests__/` and `src/__tests__/e2e/` must pass cleanly.

3. **Inspection of Key Artifacts**:
   - Verify `deskmation/frontend/src/components/editor/RightDock.tsx` exports `RightDock`, `RightDockMode`, and `RightDockProps`.
   - Verify `deskmation/frontend/src/App.tsx` uses `rightDockMode` state and flex layout with no left sidebar.
   - Verify `PropertyPanel.tsx` is embedded within RightDock without `absolute` overlay positioning.
