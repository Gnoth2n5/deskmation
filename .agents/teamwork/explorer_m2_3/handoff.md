# Handoff Report: App Workflow Lifecycle & Viewport Integration (M2)

- **Agent**: `explorer_m2_3` (App Workflow Lifecycle & Viewport Integration Explorer)
- **Handoff Type**: Hard (Task Complete)
- **Date**: 2026-11-03T09:25:00Z
- **Working Directory**: `/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/explorer_m2_3/`
- **Associated Artifacts**:
  - Full Report: `.agents/teamwork/explorer_m2_3/app_lifecycle_report.md`
  - BRIEFING: `.agents/teamwork/explorer_m2_3/BRIEFING.md`
  - Progress: `.agents/teamwork/explorer_m2_3/progress.md`

---

## 1. Observation

1. **`workflowStore.ts` Existence**:
   - Tool `view_file` on `deskmation/frontend/src/stores/workflowStore.ts` returned:
     `stat /home/v25050017/project/other/n8napp/n8n-app-desktop/deskmation/frontend/src/stores/workflowStore.ts: no such file or directory`.
   - `deskmation/frontend/package.json` contains no store libraries (no Zustand, Redux, or Pinia).
   - `deskmation/frontend/src/App.tsx:68-72` manages all workflow state via React `useState`:
     - Line 68: `const [workflows, setWorkflows] = useState<Workflow[]>([]);`
     - Line 69: `const [workflow, setWorkflow] = useState<Workflow>(defaultWorkflow);`
     - Line 71: `const [nodes, setNodes] = useState<Node[]>([]);`
     - Line 72: `const [edges, setEdges] = useState<Edge[]>([]);`

2. **Workflow ID Lifecycle**:
   - `defaultWorkflow.id = 'wf_default'` (`App.tsx:39`).
   - Creation: `handleCreateWorkflow` (`App.tsx:233`) generates `const newId = 'wf_' + Date.now();`.
   - Duplication: `handleDuplicateWorkflow` (`App.tsx:282`) generates `const cloneId = 'wf_' + Date.now();`.
   - Import: `handleImportWorkflow` (`App.tsx:378`) sets `importedId = parsed.id || 'wf_' + Date.now();`.
   - Open: `handleOpenWorkflow` (`App.tsx:201`) activates `wf` and calls `loadWorkflowToCanvas(wf)` (`App.tsx:167-185`).
   - Save: `handleSaveWorkflow` (`App.tsx:328-353`) serializes canvas state via `getSerializedWorkflow()` preserving `workflow.id`.

3. **Current Canvas Viewport Integration**:
   - In `App.tsx:659-671`, `<Canvas>` is rendered with:
     ```tsx
     <Canvas
       nodes={nodes}
       edges={edges}
       descriptors={descriptors}
       onNodesChange={onNodesChange}
       onEdgesChange={onEdgesChange}
       onConnect={onConnect}
       onNodeClick={onNodeClick}
       onPaneClick={handlePaneClick}
       onAddNode={handleAddNode}
       onConnectToCreate={handleConnectToCreate}
     />
     ```
     `Canvas` receives no `workflowId`, no `key`, no viewport props, and no viewport persistence handlers.
   - In `Canvas.tsx:209-212`, `<ReactFlow>` unconditionally specifies `fitView`:
     ```tsx
     <ReactFlow
       nodes={nodes}
       edges={edges}
       ...
       fitView
       minZoom={0.2}
       maxZoom={0.9}
       fitViewOptions={{ minZoom: 0.2, maxZoom: 0.9, padding: 0.2 }}
       ...
     >
     ```

4. **Test Suite Baseline & Execution**:
   - Command: `pnpm --dir deskmation/frontend test` passes 3/3 test files (31/31 unit tests pass).
   - Command: `pnpm --dir deskmation/frontend exec vitest run src/__tests__/e2e/` runs 285 tests: 269 pass, 16 fail.
   - All 16 failing tests fail exclusively on `AssertionError: src/editor/viewportStorage.ts must be implemented: expected null not to be null` (F2.2 test cases in Tiers 1-4).
   - Test `TC-T4-SCENARIO-05` (`tier4-real-world-scenarios.test.ts:166-188`) specifically validates multi-workflow switching with independent viewport restoration across `wfA`, `wfB`, and `wfC`.

---

## 2. Logic Chain

1. **Step 1 (State Location)**:
   From Observation 1, no `workflowStore.ts` exists and no external state libraries are installed. `App.tsx` directly controls active workflow state and view routing. Therefore, `App.tsx` is the sole authoritative state coordinator as defined in `PROJECT.md § Code Layout`.

2. **Step 2 (Viewport Contract & Storage Boundary)**:
   From Observation 4 and `PROJECT.md § Interface Contracts`, `viewportStorage.ts` provides `getWorkflowViewport(id)` and `saveWorkflowViewport(id, viewport)` with storage key format `deskmation_viewport_${id}`.
   Because `Canvas.tsx` encapsulates `ReactFlowProvider` and child `FlowCanvas` has access to `useReactFlow()`, `Canvas.tsx` is the optimal locus to execute `getWorkflowViewport` and `saveWorkflowViewport`.

3. **Step 3 (Viewport Bleed Mechanics)**:
   From Observation 3, when switching between workflows, `<Canvas>` remains mounted if the user transitions within the Editor (e.g. JSON import or workflow menu switch). ReactFlow maintains its internal camera matrix. If `fitView` is hardcoded, ReactFlow overrides saved viewports; if no reset occurs, Workflow B inherits Workflow A's camera transform (viewport bleed).

4. **Step 4 (Triple-Lock Prevention)**:
   - Passing `key={workflow.id}` in `App.tsx` forces React to unmount the previous Canvas instance and mount a fresh one upon workflow change, tearing down stale matrices and event closures.
   - Passing `defaultViewport={savedViewport || undefined}` and `fitView={!savedViewport}` in `FlowCanvas` ensures stored viewports restore instantaneously with zero jitter, while unvisited workflows execute clamped fitView (`minZoom: 0.2, maxZoom: 0.9, padding: 0.2`).
   - Wiring `saveWorkflowViewport(workflowId, viewport)` to `onMoveEnd` captures all panning, zooming, and on-demand Fit View actions without frame-by-frame disk thrashing.

---

## 3. Caveats

1. **Backend Wails Storage vs Local Storage**:
   Workflow graphs are persisted to backend SQLite (or `localStorage.getItem('wf_${id}')` dev fallback), while viewports are persisted to `localStorage` under `deskmation_viewport_${id}` per project spec. Deleting a workflow should call `clearWorkflowViewport(id)` in `handleDeleteWorkflow` to prevent orphaned localStorage entries.
2. **ReactFlow Version Constraints**:
   `@xyflow/react` v12.12.0 is used. `useReactFlow()` can only be called in child components of `<ReactFlowProvider>`. Any direct invocation in `App.tsx` without hoisting `<ReactFlowProvider>` will throw a context error (`TC-T1-F1.6-1`). Passing `workflowId` to `Canvas` avoids hoisting and preserves encapsulation.

---

## 4. Conclusion

1. **Do NOT Create `workflowStore.ts`**:
   Maintain workflow state in `App.tsx` using native React hooks. This avoids unnecessary complexity (YAGNI) and maintains 100% test compatibility.
2. **App.tsx Integration**:
   Update `App.tsx:659-671` to pass `key={workflow.id}` and `workflowId={workflow.id}` to `<Canvas>`.
3. **Canvas.tsx Integration**:
   - Extend `CanvasProps` with `workflowId?: string` and `onViewportChange?: (viewport: ViewportState) => void`.
   - Resolve `savedViewport` via `useMemo(() => (workflowId ? getWorkflowViewport(workflowId) : null), [workflowId])`.
   - Bind `<ReactFlow defaultViewport={savedViewport || undefined} fitView={!savedViewport} fitViewOptions={{ minZoom: 0.2, maxZoom: 0.9, padding: 0.2 }} onMoveEnd={handleMoveEnd} ...>`.
4. **Zero Viewport Bleed**:
   The Triple-Lock architecture (React component keying + declarative initial viewport + defensive sync ref + `onMoveEnd` persistence) completely eliminates cross-workflow viewport bleeding.

---

## 5. Verification Method

1. **Run Existing Unit Tests**:
   ```bash
   pnpm --dir deskmation/frontend test
   ```
   *Expected*: All 3 test files and 31 unit tests pass.

2. **Verify Multi-Workflow Switching & Viewport Persistence E2E Tests**:
   Once `viewportStorage.ts` is implemented by Milestone M2 worker:
   ```bash
   pnpm --dir deskmation/frontend exec vitest run src/__tests__/e2e/ -t "F2.1|F2.2|F2.3|SCENARIO-05|PAIR-07|PAIR-18"
   ```
   *Expected*: 100% pass across all viewport lifecycle, persistence, and workflow switching test cases.

3. **Check Code Diff Compliance**:
   Inspect `deskmation/frontend/src/App.tsx` and `Canvas.tsx` to verify `workflowId` and `key={workflow.id}` are present and no ReactFlow hooks are imported outside `ReactFlowProvider`.
