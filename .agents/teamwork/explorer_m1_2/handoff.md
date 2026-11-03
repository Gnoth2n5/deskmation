# Milestone 1 (Phase 1) Handoff Report: Canvas Drag-and-Drop, Provider Hierarchy, Controls & Connect-to-Create (F1.5, F1.6, F1.7, F1.8)

## 1. Observation

1. **`deskmation/frontend/src/components/Canvas.tsx` (Lines 1–69)**:
   - `Canvas.tsx` defines a single component `Canvas` rendering `<div ...><ReactFlow ...>...</ReactFlow></div>`.
   - `<ReactFlowProvider>` is completely absent.
   - `useReactFlow()` hook is not imported and cannot be invoked within `Canvas.tsx` without wrapping.
   - No `onDragOver` or `onDrop` handlers are present on the container `div` or `<ReactFlow />`.
   - Neither `onConnectStart` nor `onConnectEnd` handlers are registered on `<ReactFlow />`.
   - `<Controls />` and `<MiniMap />` (Lines 59–64) omit explicit `position` props, defaulting to generic container corners.
2. **`deskmation/frontend/src/App.tsx` (Lines 442–470, 583–606)**:
   - `handleAddNode` (Lines 442–469) accepts only `nodeType: string`, without `position?: { x: number; y: number }`.
   - It assigns positions via `position: { x: 300 + Math.random() * 50, y: 200 + Math.random() * 50 }`, using `Math.random()`.
   - `Sidebar` is positioned on the left (Line 584) and `PropertyPanel` is an overlay on the right (Lines 598–605), rather than unified with Right Dock.
   - Canvas is invoked at Line 587 without `descriptors`, `onAddNode`, or connect-to-create callbacks.
3. **`deskmation/frontend/src/__tests__/e2e/tier1-feature-coverage.test.ts` (Lines 487–614)**:
   - `TC-T1-F1.5-1`: Drag MIME type explicitly asserts `MIME_TYPE === 'application/deskmation-node'`.
   - `TC-T1-F1.5-3`: Coordinate translation asserts `screenToFlowPosition` maps client `{ x, y }` to canvas coordinates.
   - `TC-T1-F1.6-1..5`: Asserts `ReactFlowProvider` wraps `FlowCanvas` and `useReactFlow` hook API is accessible safely.
   - `TC-T1-F1.7-1`: Asserts `Controls` component position is constrained to `bottom-left`.
   - `TC-T1-F1.7-2`: Asserts `MiniMap` position does not collide with Right Dock.
   - `TC-T1-F1.8-1..5`: Asserts edge dragged from handle to empty canvas area triggers connect-to-create with source handle reference attached, defaulting target to `input-0`.
4. **`deskmation/frontend/src/__tests__/e2e/tier2-boundary-corner.test.ts` (Lines 453–588)**:
   - `TC-T2-F1.5-1`: Drop event with unrecognized MIME type (such as `text/plain`) is rejected.
   - `TC-T2-F1.5-2`: Drop payload containing unknown `nodeType` not in descriptors is rejected.
   - `TC-T2-F1.5-4`: Negative client coordinates are mapped safely without NaN.
   - `TC-T2-F1.7-2`: Right Dock expanded to 450px does not overlap MiniMap.
   - `TC-T2-F1.7-4`: Zoom slider clamped to `minZoom: 0.2` and `maxZoom: 0.9`.
   - `TC-T2-F1.8-1`: Pressing Escape during connect-to-create cancels edge creation cleanly.
   - `TC-T2-F1.8-2`: Releasing edge directly over valid target node handle connects normally without opening catalog.
   - `TC-T2-F1.8-3`: Dropping edge outside canvas viewport cancels pending connection.
   - `TC-T2-F1.8-4`: Node with 0 output handles (`stopAndError`) cannot initiate connect-to-create.
5. **`@xyflow/react` v12.12.0 Exports & Contracts (`node_modules/@xyflow/react`)**:
   - `ReactFlowProvider` and `useReactFlow` are exported from `@xyflow/react`.
   - `useReactFlow()` returns `screenToFlowPosition: (clientPosition: { x: number; y: number }) => { x: number; y: number }`.
   - `onConnectStart: (event, { nodeId, handleId, handleType }) => void`.
   - `onConnectEnd: (event, connectionState) => void`, where `connectionState.isValid` is `false` when dropped on empty canvas.

---

## 2. Logic Chain

1. **Hierarchy Isolation (F1.6)**:
   - Observation 1 shows `Canvas.tsx` has no provider and cannot invoke `useReactFlow()`.
   - Observation 5 shows `useReactFlow()` requires a provider ancestor.
   - Therefore, splitting `Canvas.tsx` into outer `Canvas` (rendering `<ReactFlowProvider>`) and inner `FlowCanvas` (calling `useReactFlow()` and rendering `<ReactFlow>`) resolves the context lifecycle requirement while preventing hook initialization exceptions.
2. **Deterministic Drag-and-Drop Placement (F1.5)**:
   - Observation 2 shows `App.tsx` uses `Math.random()` jitter and lacks coordinate passing.
   - Observations 3 & 4 require `application/deskmation-node` MIME type, validation against `descriptors`, and rejection of unrecognized MIME types or unknown node types.
   - Observation 5 confirms `screenToFlowPosition` accurately converts `clientX, clientY` to flow graph coordinates.
   - Therefore, adding `onDragOver` (`preventDefault`, `dropEffect = 'move'`) and `onDrop` in `FlowCanvas` that parses the MIME payload, checks `descriptors`, computes `screenToFlowPosition`, and calls `onAddNode(nodeType, flowPos)` fulfills F1.5 with deterministic placement.
3. **Boundary Constraints & Dock Isolation (F1.7)**:
   - Observations 3 & 4 mandate `Controls` at `bottom-left` and `MiniMap` at `bottom-right` without colliding with Right Dock (even when expanded to 450px).
   - Placing `Canvas` in a flex container (`flex-1 min-w-0`) next to `RightDock` ensures the canvas viewport dynamically resizes to fill exactly the remaining width.
   - Adding explicit `position="bottom-left"` to `<Controls />` and `position="bottom-right"` to `<MiniMap />` guarantees that canvas controls remain within canvas bounds and never collide with Right Dock.
   - Adding `minZoom={0.2}` and `maxZoom={0.9}` ensures viewport limits are respected.
4. **Connect-to-Create Integration (F1.8)**:
   - Observations 3 & 4 specify that dragging an edge to empty canvas opens Node Creator and connects the created node.
   - Observation 5 provides `onConnectStart` (captures source `nodeId` and `handleId`) and `onConnectEnd` (detects `!connectionState.isValid`).
   - When dropped on empty canvas, `FlowCanvas` converts coordinates via `screenToFlowPosition` and calls `onConnectToCreate({ sourceNodeId, sourceHandleId, position })`.
   - In `App.tsx`, storing `pendingConnection` and setting `rightDockMode = 'catalog'` ensures that subsequent node creation auto-connects to the source port at `input-0`.

---

## 3. Caveats

1. **RightDock Integration Dependency**: Connect-to-Create (`F1.8`) requires `App.tsx` and `RightDock.tsx` to handle the transition to `'catalog'` mode and auto-wire the edge upon node selection. The canvas side provides the trigger and coordinates; the state machine in `App.tsx` coordinates dock opening and edge creation.
2. **MIME Type Compatibility**: While the canonical MIME type tested in Vitest is `'application/deskmation-node'`, `NodeCreator` and `Canvas` also accept `'application/reactflow-node'` as a fallback to ensure maximum developer and ecosystem compatibility.
3. **Empty Output Handles**: Nodes with 0 outputs (such as `deskmation.stopAndError`) render 0 handles in `CustomNode.tsx` (Line 66), naturally preventing users from initiating connect-to-create from them.

---

## 4. Conclusion

- `Canvas.tsx` must be restructured into `<Canvas>` (providing `<ReactFlowProvider>`) and `<FlowCanvas>` (consuming `useReactFlow()`).
- `FlowCanvas` must implement:
  - `NODE_DRAG_MIME_TYPE = 'application/deskmation-node'`
  - `onDragOver` with `preventDefault()` and `dropEffect = 'move'`
  - `onDrop` with MIME check, descriptor validation, `screenToFlowPosition`, and `onAddNode(nodeType, position)`
  - Explicit `<Controls position="bottom-left" />` and `<MiniMap position="bottom-right" />` with `minZoom={0.2}` and `maxZoom={0.9}`
  - `onConnectStart` and `onConnectEnd` with `onConnectToCreate` callback invocation
- Full implementation code and architecture details are documented in:
  `/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/explorer_m1_2/canvas_dragdrop_report.md`

---

## 5. Verification Method

1. **Run Unit Tests**:
   ```bash
   pnpm --dir deskmation/frontend test
   ```
2. **Run E2E Test Suites**:
   ```bash
   pnpm --dir deskmation/frontend exec vitest run -c /dev/null src/__tests__/e2e/tier1-feature-coverage.test.ts -t "F1.5|F1.6|F1.7|F1.8"
   pnpm --dir deskmation/frontend exec vitest run -c /dev/null src/__tests__/e2e/tier2-boundary-corner.test.ts -t "F1.5|F1.6|F1.7|F1.8"
   pnpm --dir deskmation/frontend exec vitest run -c /dev/null src/__tests__/e2e/tier3-pairwise-combinations.test.ts -t "PAIR-05|PAIR-06|PAIR-14|PAIR-17|PAIR-22"
   ```
3. **Verify Frontend Build**:
   ```bash
   pnpm --dir deskmation/frontend build
   ```
4. **Invalidation Conditions**:
   - `useReactFlow()` throws context error (indicates `FlowCanvas` was not mounted inside `<ReactFlowProvider>`).
   - Dragging a node drops at `{0, 0}` or random offset instead of drop position (indicates `screenToFlowPosition` was bypassed).
   - Dropping an unrecognized MIME type creates a node (violates `TC-T2-F1.5-1`).
   - Controls or MiniMap are clipped or overlap Right Dock (violates `TC-T1-F1.7-1` / `TC-T1-F1.7-2`).
