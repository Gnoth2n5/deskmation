# Exhaustive Specification Report: Deskmation UI/UX Optimization (Phases 0–4)

**Document Version:** 1.0.0  
**Author:** `spec_miner_survey` (Teamwork Specification Miner)  
**Date:** 2026-11-03  
**Status:** Approved Specification  
**Authoritative Sources:**
- `ORIGINAL_REQUEST.md` (`.agents/teamwork/ORIGINAL_REQUEST.md`)
- Reference Plan Artifact: `ke-hoach-toi-uu-ui-ux.md` (`.agents/artifact/ke-hoach-toi-uu-ui-ux.md`)
- Deskmation Frontend Codebase: `deskmation/frontend/src/` (`App.tsx`, `CustomNode.tsx`, `Canvas.tsx`, `Sidebar.tsx`, `Header.tsx`, `PropertyPanel.tsx`, `types/workflow.ts`)

---

## 1. Executive Summary & Architectural Overview

The objective of this specification is to optimize the Deskmation Desktop Canvas Editor, Right Dock, Header, Button system, and Scrollbars to mirror the high predictability and efficiency of n8n in a production environment.

### Core Architectural Decisions & Principles
1. **Behavior Precedes Visual Styling:** Data preservation and round-trip integrity (Phase 0) must be fully established and verified before visual standardization.
2. **Unified Right Dock:** A single right dock coordinates the Node Creator (catalog mode) and Node PropertyPanel (details mode). They never display concurrently or overlay the canvas independently.
3. **Descriptor-Driven UI:** All node definitions, categories, and outputs are dynamically derived from backend `NodeDescriptor` instances; no hardcoded lists or ports in frontend components.
4. **Context-Separated Menus:** Workflow-specific actions (Import, Export, Rename, Duplicate) reside in the Editor Header; application-global configurations (Credentials, App Settings, Background Daemon, Notifications) reside exclusively on the Dashboard.
5. **Deterministic Spatial Placement:** Nodes added via click or drag are positioned predictably (screen-to-flow projection or view center with structured offsets); random coordinate jitter is prohibited.
6. **Strict Phasing Order:** Implementation order is strictly Phase 0 → Phase 1 → Phase 2 → Phase 3 → Phase 4.

---

## 2. Explicit Constraints, Invariants, and Out-of-Scope Boundaries

| Constraint ID | Constraint Category | Description & Technical Boundary |
|---|---|---|
| **C1** | **Execution Engine Invariant** | The execution engine, backend Go execution schemas, and execution runtime are completely frozen. No changes permitted to execution semantics or backend data models. |
| **C2** | **Integration Boundary** | No new integration nodes, third-party connectors, or external service APIs are to be added. |
| **C3** | **Localization (i18n) Invariant** | No new internationalization (i18n) framework or multilingual translation system is to be introduced. |
| **C4** | **Wails Architecture Compatibility** | Full compatibility with the Wails v2 desktop framework (`window.go.main.App...`, Wails runtime bindings, and `pnpm build:deskmation`) must be preserved. |
| **C5** | **Execution Phase Dependency** | Phase dependencies are strictly sequential. Phase 4 must not commence until Phase 0 unit tests and data preservation validations pass completely. |
| **C6** | **Minimal Test Harness Requirement** | Frontend test runner (`vitest`) must be configured with minimal overhead in `deskmation/frontend` to enable automated execution of connection round-trip tests (`pnpm --dir deskmation/frontend exec vitest run`). |
| **C7** | **Workspace Integrity** | Source code modifications are restricted to `deskmation/frontend/`. The `.agents/teamwork/` directory is strictly reserved for agent metadata. |
| **C8** | **Canvas Edge Insertion Boundary** | Dragging a node directly onto an existing edge to split/insert it between two connected nodes is explicitly out of scope for these phases. |
| **C9** | **Collaboration & History Boundary** | Multi-user real-time collaboration, role-based access control (RBAC), and workflow version history diffing are out of scope. |
| **C10** | **Scrollbar Scope Boundary** | Global scrollbar resets via `*` selector are prohibited. Scrollbar customization must be scoped exclusively via dedicated classes to avoid disrupting React Flow canvas layout. |

---

## 3. Features Discovered & Enumeration (Phases 0–4)

```
## Features Discovered
| # | Category | Feature | Description | Inputs | Outputs | Error Behavior | Discovered Via |
|---|----------|---------|-------------|--------|---------|----------------|----------------|
| F0.1 | Phase 0: Data Integrity | Output Index Parser (`getOutputIndex`) | Parses handle identifier string to extract integer output port index (supports 0, 1, 2, 3, 4...). | `sourceHandle: string \| null \| undefined` | `number` (0, 1, 2, 3, 4...) | Returns default `0` for empty, null, undefined, or malformed strings | `ke-hoach-toi-uu-ui-ux.md` §5 & `App.tsx:167` |
| F0.2 | Phase 0: Data Integrity | Accurate Edge Serialization | Converts React Flow edges to standard n8n-compatible `Connections` structure (`Record<string, Record<string, ConnectionTarget[][]>>`) preserving exact output indices and sparse intermediate slots. | `edges: Edge[]` | `Connections` object conforming to n8n schema | Allocates empty arrays `[]` for intermediate unlinked outputs; defaults invalid handles to index 0 | `ke-hoach-toi-uu-ui-ux.md` §5 & `App.tsx:164-180` |
| F0.3 | Phase 0: Data Integrity | Workflow Connection Deserialization | Reconstructs React Flow edges from `Workflow.connections`, generating deterministic `sourceHandle` matching `output-${outputIndex}`. | `wf: Workflow` | `flowEdges: Edge[]` with correct `sourceHandle` | Handles empty connection maps gracefully without throwing | `ke-hoach-toi-uu-ui-ux.md` §5 & `App.tsx:136-155` |
| F0.4 | Phase 0: Data Integrity | Dynamic CustomNode Output Handles | Dynamically renders output connection handles based on `descriptor.outputs` rather than hardcoded logic. Displays output names as labels with primary accent and neutral secondary styles. | `data.nodeData`, `data.descriptor.outputs` | Rendered React Flow `<Handle type="source">` elements | Fallbacks to single `output-0` handle if descriptor outputs undefined | `ke-hoach-toi-uu-ui-ux.md` §5 & `CustomNode.tsx:98-150` |
| F0.5 | Phase 0: Data Integrity | Connection Round-Trip Unit Test Harness | Automated test suite verifying serialize and deserialize cycles for multi-port nodes (Switch 0-4, IF 0-1, sparse ports). | Workflow JSON & Edge models | Test pass/fail assertion | Fails build if index mismatch or connection drop occurs | `ke-hoach-toi-uu-ui-ux.md` §5,7 & `ORIGINAL_REQUEST.md` |
| F1.1 | Phase 1: Right Dock | Unified RightDock Container & State Machine | Single right-side dock managing mutually exclusive display modes (`catalog`, `details`, `collapsed`). Canvas expands to fill 100% remaining width when collapsed. | State: `catalog \| details \| collapsed` | Rendered RightDock DOM and adjusted Canvas bounds | Reverts to `catalog` if invalid state or closed details | `ke-hoach-toi-uu-ui-ux.md` §4,5 & `ORIGINAL_REQUEST.md` |
| F1.2 | Phase 1: Node Creator | Node Creator Catalog with Live Search & Filtering | Filterable node catalog grouped by category (`trigger`, `action`, `logic`) showing count badges, empty state, and loading state without mutating source descriptors. | Search query string, `descriptors: NodeDescriptor[]` | Grouped list of filtered descriptors | Shows "No nodes found" when query matches nothing | `ke-hoach-toi-uu-ui-ux.md` §4,5 & `Sidebar.tsx` |
| F1.3 | Phase 1: Node Creator | Accessible Keyboard Navigation for Catalog | Keyboard navigation within Node Creator: focus search input, arrow keys to select, Enter to add node, Escape to dismiss/blur. | Keyboard events (`ArrowUp`, `ArrowDown`, `Enter`, `Escape`) | Focused node element, node addition, or panel close | Ignores invalid key combinations | `ke-hoach-toi-uu-ui-ux.md` §4 |
| F1.4 | Phase 1: Node Creator | Deterministic Node Placement Factory | Unified node creation factory ensuring collision-free node IDs and non-overlapping positioning (center of viewport or structured offset from selected node). | `nodeType: string`, optional position `{x, y}` | Newly instantiated `WorkflowNode` & React Flow `Node` | Fallbacks to center if anchor node absent; avoids random coordinates | `ke-hoach-toi-uu-ui-ux.md` §4,5 & `App.tsx:452-478` |
| F1.5 | Phase 1: Drag & Drop | Drag-and-Drop Node Addition (`screenToFlowPosition`) | Dragging node card from catalog and dropping onto canvas translates client coordinates via `screenToFlowPosition` to exact canvas canvas coordinates. | DragEvent (`clientX`, `clientY`, MIME type) | Node positioned exactly under drop pointer | Drop rejected if MIME type unknown or node type absent in descriptors | `ke-hoach-toi-uu-ui-ux.md` §5 & `Canvas.tsx` |
| F1.6 | Phase 1: Architecture | ReactFlowProvider Structural Hierarchy | Places `ReactFlowProvider` at parent level outside `Canvas`/`FlowCanvas` to ensure hooks (`useReactFlow`) operate without context errors. | Provider wrapping component tree | Stable React Flow hook context | Prevents runtime crash "useReactFlow must be used within ReactFlowProvider" | `ke-hoach-toi-uu-ui-ux.md` §5 & `Canvas.tsx` |
| F1.7 | Phase 1: Canvas Controls | Boundary-Constrained Canvas Controls & MiniMap | Constrains `Controls` and `MiniMap` within canvas boundaries so they never overlap or collide with the Right Dock. | Canvas viewport dimensions | Positioned UI widgets | Clamped within canvas view area | `ke-hoach-toi-uu-ui-ux.md` §5 |
| F1.8 | Phase 1: Interaction | Connect-to-Create from Output Handle | Dragging an edge from an output handle into empty space opens Node Creator and automatically connects the created node. | Handle drag connection event | New connected node on canvas | Cancels connection if user dismisses catalog | `ke-hoach-toi-uu-ui-ux.md` §4 |
| F2.1 | Phase 2: Viewport | Clamped Initial `fitView` (`minZoom: 0.2`, `maxZoom: 0.9`) | Constrains initial automatic `fitView` to prevent single-node over-magnification (>0.9) and large graph under-minimization (<0.2). | Workflow node bounds | Zoom level clamped within [0.2, 0.9] | Default view if no valid node coordinates exist | `ke-hoach-toi-uu-ui-ux.md` §5 & `Canvas.tsx` |
| F2.2 | Phase 2: Viewport | Workflow-Scoped Viewport Persistence & Restoration | Persists viewport (`{x, y, zoom}`) in `localStorage` keyed by `workflow.id`. Restores last saved viewport upon re-opening workflow if valid. | `workflow.id`, current viewport | Restored canvas transform | Falls back to clamped `fitView` if stored data corrupted or absent | `ke-hoach-toi-uu-ui-ux.md` §5 & `App.tsx` |
| F2.3 | Phase 2: Viewport | On-Demand Fit View Control | User-triggered Fit View action in canvas controls smoothly fits the entire workflow within viewable canvas area. | Button click | Fitted canvas viewport | Maintains [0.2, 0.9] constraints | `ke-hoach-toi-uu-ui-ux.md` §5 |
| F2.4 | Phase 2: Interaction | Canvas Interaction Integrity | Preserves node dragging, selection, edge connection, edge deletion, and node deletion via Delete/Backspace keys with edge cleanup. | User mouse & keyboard input | Mutated canvas state | Silently ignores deletion if no item selected | `ke-hoach-toi-uu-ui-ux.md` §5 & `ORIGINAL_REQUEST.md` |
| F3.1 | Phase 3: Header | Minimalist Editor Header | Compact editor header displaying: Back button, editable workflow name, Active toggle badge, Save button, and Test/Stop button. | Header component props | Rendered header toolbar | Truncates name with ellipsis on ultra-narrow viewports; no line wrap | `ke-hoach-toi-uu-ui-ux.md` §5 & `Header.tsx` |
| F3.2 | Phase 3: Header | Dedicated Workflow Scope Dropdown Menu | Dedicated dropdown menu containing workflow-specific items: Import JSON, Export JSON, Rename, Duplicate. Closed via Escape, selection, or outside click. | Click trigger, menu item click, `Escape` key | Rendered dropdown or trigger action | Closes gracefully without losing focus | `ke-hoach-toi-uu-ui-ux.md` §5 & `Header.tsx` |
| F3.3 | Phase 3: Header | Global Settings Segregation | Removes Credentials and App Settings from Editor Header, isolating them in the Dashboard tabs. | Navigation events | Cleaned Editor Header | Throws no errors; redirects to Dashboard routes | `ke-hoach-toi-uu-ui-ux.md` §4,5 & `Header.tsx` |
| F3.4 | Phase 3: Header | Non-Destructive Workflow JSON Import | Validates imported JSON string before canvas update. Prevents canvas loss if file is invalid or lacks `nodes` array. | File input string | Canvas state updated with imported workflow | Emits user-friendly error alert without wiping active workflow | `ke-hoach-toi-uu-ui-ux.md` §5 & `App.tsx:363-388` |
| F3.5 | Phase 3: Header | Live Canvas State Export | Exports serialized JSON reflecting current live nodes and edges rather than stale initial workflow data. | Trigger click | Downloaded JSON file | Validated workflow JSON schema | `ke-hoach-toi-uu-ui-ux.md` §5 & `App.tsx:351-360` |
| F4.1 | Phase 4: UI Standard | Standardized Shared Button Component | Reusable `Button.tsx` with variants (`primary`, `secondary`, `danger`, `ghost`), sizes (`sm`, `md`, `icon`), `loading`, `disabled`, and `aria-label`. | Component props | Consistent styled button | Applies aria-disabled and prevents event firing when disabled/loading | `ke-hoach-toi-uu-ui-ux.md` §5 & `ORIGINAL_REQUEST.md` |
| F4.2 | Phase 4: UI Standard | Semantically Neutral Button Colors | Button variants express action intent (commit, cancel, destructive, neutral) rather than node-specific category colors. | Button variant prop | Standard color styling | Prevents color divergence across components | `ke-hoach-toi-uu-ui-ux.md` §5 |
| F4.3 | Phase 4: UI Standard | Scoped Custom Scrollbars | Dedicated scrollbar utility class applied exclusively to scrollable zones (Catalog, PropertyPanel, Dashboard tables, JSON viewer). | CSS utility class | Styled slim scrollbars | Does not alter React Flow layout or break keyboard scrolling | `ke-hoach-toi-uu-ui-ux.md` §5 & `style.css` |
```

---

## 4. Edge Cases & Boundary Conditions

```
## Edge Cases
| # | Feature | Input | Observed Behavior |
|---|---------|-------|-------------------|
| E0.1 | Output Index Parser (`getOutputIndex`) | Standard inputs: `"output-0"`, `"output-1"`, `"output-2"`, `"output-3"`, `"output-4"` | Correctly extracts integer values: 0, 1, 2, 3, 4. |
| E0.2 | Output Index Parser (`getOutputIndex`) | Irregular/Malformed inputs: `""`, `null`, `undefined`, `"output-invalid"`, `"main-0"`, `"input-1"` | Gracefully falls back to default output index `0` without throwing runtime exception. |
| E0.3 | Edge Serialization | Sparse output connections: Node has 5 outputs, but only `output-4` is connected to a target node. | Produces `main` array containing 4 empty arrays `[[], [], [], []]` followed by `[[{ node: 'target', type: 'main', index: 0 }]]` at index 4, preserving array indexing. |
| E0.4 | Workflow Round-Trip | Switch node with connections on outputs 0, 1, 2, 3, and 4 saved, closed, and reloaded. | All 5 connections are restored to their exact output handles (`output-0` through `output-4`) without being collapsed to index 0. |
| E0.5 | Workflow Round-Trip | IF node with connections on output 0 (`true`) and output 1 (`false`) saved, closed, and reloaded. | Both branches are restored to their exact output handles (`output-0` and `output-1`) without connection swapping. |
| E0.6 | CustomNode Rendering | Node descriptor has empty or undefined `outputs` array (e.g. Trigger node or generic action). | Renders single default output handle (`output-0`) on the right boundary, or none if node is StopAndError. |
| E1.1 | Right Dock State Transition | Editor loads initially without node selection. | Right Dock opens in `catalog` mode displaying Node Creator. |
| E1.2 | Right Dock State Transition | User selects a node on Canvas while in `catalog` mode. | Right Dock seamlessly transitions to `details` mode (PropertyPanel) without layout jumping or duplicate panels. |
| E1.3 | Right Dock State Transition | User closes PropertyPanel via close button or deselection. | Right Dock automatically transitions back to `catalog` mode. |
| E1.4 | Right Dock State Transition | User clicks collapse toggle button while in `catalog` or `details`. | Right Dock collapses into minimal expand tab; Canvas expands to fill 100% of remaining horizontal width. |
| E1.5 | Right Dock State Transition | User clicks "Add Node" button while Right Dock is collapsed. | Right Dock expands immediately into `catalog` mode. |
| E1.6 | Node Creation (Click) | User clicks "Add Node" multiple times in rapid succession. | Creates unique node IDs (`node_${timestamp}_${counter}`) and positions nodes with incremental offsets (e.g. +30px X/Y), avoiding identical overlapping. |
| E1.7 | Node Creation (Drag & Drop) | User drags node card and drops onto Canvas at arbitrary coordinate. | `screenToFlowPosition` calculates exact canvas coordinates; node appears precisely under cursor regardless of zoom/pan level. |
| E1.8 | Node Creation (Drag & Drop) | User drags node card and drops outside Canvas (e.g. onto Header or Right Dock). | Drop event ignored; no node created; cursor resets to default. |
| E1.9 | Node Creation (Drag & Drop) | Drag event carries unrecognized MIME type or node type not in descriptors. | Drop rejected silently; no invalid node inserted into workflow state. |
| E1.10 | Node Catalog Search | User inputs search query matching no descriptors (e.g. `"xyz123"`). | Displays friendly empty state message ("No nodes match your search"); categories collapse cleanly. |
| E1.11 | Node Catalog Search | User clears search query. | Catalog immediately restores complete list of descriptors without re-fetching from backend. |
| E2.1 | Viewport Clamping | Opening workflow containing exactly one isolated node. | Initial `fitView` clamps zoom to maximum `0.9`, preventing extreme magnification. |
| E2.2 | Viewport Clamping | Opening workflow containing 50+ widely dispersed nodes. | Initial `fitView` clamps zoom to minimum `0.2`, keeping graph within visible and navigable bounds. |
| E2.3 | Viewport Persistence | User pans/zooms workflow `wf_123`, navigates back to Dashboard, then re-opens `wf_123`. | Canvas restores exact saved `{x, y, zoom}` viewport from `localStorage` without executing default `fitView`. |
| E2.4 | Viewport Persistence | Stored viewport in `localStorage` contains invalid data (`NaN`, missing fields, or out-of-bounds zoom). | Falls back cleanly to clamped `fitView` without crashing React Flow. |
| E2.5 | Canvas Deletion | User selects multiple nodes/edges and presses `Delete` or `Backspace`. | Selected nodes and connected edges are cleanly removed; workflow state remains consistent. |
| E3.1 | Header Responsiveness | Editor rendered in 1024x768 or compact window. | Workflow name truncates with ellipsis; buttons maintain touch targets without overflowing or wrapping. |
| E3.2 | Workflow Menu Dismissal | Workflow menu open; user presses `Escape` key or clicks canvas outside. | Menu closes immediately; keyboard focus returns smoothly to trigger button. |
| E3.3 | Import Workflow Validation | User imports corrupt file or JSON without `nodes` array. | Alerts user ("Invalid JSON: missing nodes array"); active open workflow remains completely untouched. |
| E3.4 | Export Workflow Freshness | User adds 3 nodes, connects them, and immediately triggers Export from menu without manual Save. | Exported JSON captures all newly added nodes and connections from live canvas state. |
| E4.1 | Button Accessibility | Icon-only button rendered without text label (e.g. close, collapse, mini actions). | Enforces presence of `aria-label`; Screen readers announce functional intent. |
| E4.2 | Button Loading State | Button clicked with asynchronous handler; `loading={true}` applied. | Displays spinning indicator; disables button interaction (`aria-disabled="true"`); suppresses duplicate clicks. |
| E4.3 | Scoped Scrollbar Behavior | User scrolls rapidly inside Node Creator or PropertyPanel. | Scroll event stays scoped to container; canvas underneath does not zoom or pan unexpectedly. |
```

---

## 5. Acceptance Criteria by Phase

### Phase 0: Workflow Data Preservation
- [ ] AC0.1: Connecting edges from all outputs of a Switch node (indices 0, 1, 2, 3, 4), saving workflow, closing and re-opening restores all edges to their original output handles.
- [ ] AC0.2: Connecting edges from both outputs of an IF node (indices 0 and 1), saving workflow, closing and re-opening restores both edges to their original output handles.
- [ ] AC0.3: Unit test suite for round-trip serialization/deserialization passes 100% via `pnpm --dir deskmation/frontend exec vitest run`.
- [ ] AC0.4: CustomNode renders output handles dynamically based on descriptor output configuration without hardcoded type lists.

### Phase 1: Right Dock and Node Creator
- [ ] AC1.1: Editor launch displays Node Creator in the Right Dock on the right side of the screen.
- [ ] AC1.2: Selecting a node on the canvas transitions Right Dock to PropertyPanel (`details` mode); closing PropertyPanel returns Right Dock to `catalog` mode.
- [ ] AC1.3: Collapsing Right Dock expands Canvas to 100% of remaining viewport width.
- [ ] AC1.4: Dragging a node from Node Creator onto Canvas places the new node exactly at the drop pointer location using `screenToFlowPosition`.
- [ ] AC1.5: Adding multiple nodes via rapid clicks offsets subsequent nodes predictably without identical coordinate overlap.
- [ ] AC1.6: Real-time search in Node Creator filters descriptors accurately without mutating or losing source descriptors.
- [ ] AC1.7: Canvas Controls and MiniMap remain strictly inside canvas boundaries without overlapping the Right Dock.

### Phase 2: Viewport & Canvas Interactions
- [ ] AC2.1: Opening a single-node workflow does not scale beyond `maxZoom: 0.9`.
- [ ] AC2.2: Opening a large workflow does not shrink below `minZoom: 0.2`.
- [ ] AC2.3: Re-opening a workflow previously navigated away from restores its exact saved viewport by workflow ID.
- [ ] AC2.4: Fit View button accurately frames all workflow nodes within the visible canvas.
- [ ] AC2.5: Canvas interactions (drag, select, connect edge, delete edge, delete node via Delete/Backspace) function reliably without regressions.

### Phase 3: Header and Functional Scope Demarcation
- [ ] AC3.1: Header does not wrap or overflow at standard desktop resolutions (>= 1024px width).
- [ ] AC3.2: Workflow dropdown menu closes automatically upon selecting an action or pressing the `Escape` key.
- [ ] AC3.3: Importing invalid or corrupt JSON displays an alert and preserves the currently open workflow intact.
- [ ] AC3.4: Exporting workflow produces valid JSON reflecting live canvas state.
- [ ] AC3.5: Credentials Manager and Application Settings are completely removed from Editor Header and confirmed operational in Dashboard.

### Phase 4: Button and Scrollbar Standardization
- [ ] AC4.1: Shared `Button.tsx` component handles all buttons in scope with consistent height, focus styles, and disabled states.
- [ ] AC4.2: All icon-only buttons include descriptive `aria-label` attributes.
- [ ] AC4.3: Custom scrollbar styles are applied via dedicated class only to designated scroll areas (Node Creator, PropertyPanel, Dashboard list, JSON viewer) and do not interfere with React Flow canvas layout.

---

## 6. Verification Protocol & Test Execution

### Automated Commands
1. **Frontend Production Build:**
   ```bash
   pnpm --dir deskmation/frontend build
   ```
   *Requirement:* Zero TypeScript errors (`tsc`), zero Vite bundler errors, chunk generation successful.

2. **Frontend Unit Test Runner:**
   ```bash
   pnpm --dir deskmation/frontend exec vitest run
   ```
   *Requirement:* All unit tests (connection utilities, serialization, node placement, viewport storage) pass completely.

3. **Full Desktop Application Build (Wails):**
   ```bash
   pnpm build:deskmation
   ```
   *Requirement:* Wails packaging script compiles backend Go code and frontend bundle into `deskmation.exe` without errors.

---

## 7. Recommended Code Structure & Module Layout

To ensure high cohesion, low coupling, and maintainability, the following modular decomposition is specified:

1. `deskmation/frontend/src/editor/connectionUtils.ts`
   - `getOutputIndex(sourceHandle?: string | null): number`
   - `serializeConnections(edges: Edge[]): Connections`
   - `deserializeConnections(connections: Connections): Edge[]`
2. `deskmation/frontend/src/editor/nodePlacement.ts`
   - `calculateClickPosition(nodes: Node[], selectedNode?: Node | null, viewportCenter?: {x: number, y: number}): {x: number, y: number}`
   - `generateUniqueNodeId(existingNodes: Node[]): string`
3. `deskmation/frontend/src/editor/viewportStorage.ts`
   - `saveWorkflowViewport(workflowId: string, viewport: {x: number, y: number, zoom: number}): void`
   - `getWorkflowViewport(workflowId: string): {x: number, y: number, zoom: number} | null`
4. `deskmation/frontend/src/components/editor/RightDock.tsx`
   - Orchestrates `catalog`, `details`, and `collapsed` modes.
5. `deskmation/frontend/src/components/ui/Button.tsx`
   - Unified button component with standard variants, sizes, and states.

---
*Report compiled and certified by `spec_miner_survey`.*
