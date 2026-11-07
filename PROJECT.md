# Project: Deskmation UI/UX Optimization (n8n Model)

## Architecture
Deskmation is a desktop automation workflow platform built with Wails v2 (Go backend) and React + Vite + Tailwind CSS v4 (`deskmation/frontend`).
This project modernizes the Canvas Editor, Right Dock, Header, Button system, and Scrollbar to align with n8n's predictable, robust production UX:

```mermaid
flowchart TD
    subgraph Editor Layout
        Header[Editor Header - Minimal Scope]
        CanvasArea[Canvas Viewport & Interaction Area]
        RightDock[Unified Right Dock: Catalog | Details | Collapsed]
    end
    subgraph Data & Utilities
        ConnectionUtils[src/editor/connectionUtils.ts]
        NodePlacement[src/editor/nodePlacement.ts]
        ViewportStorage[src/editor/viewportStorage.ts]
        SharedButton[src/components/ui/Button.tsx]
        CustomScrollbars[Scoped .custom-scrollbar]
    end
    Header --> CanvasArea
    CanvasArea <--> RightDock
    RightDock --> ConnectionUtils
    RightDock --> NodePlacement
    CanvasArea --> ViewportStorage
    Header --> SharedButton
    RightDock --> SharedButton
```

### Key Principles
1. **Behavior Precedes Visual Styling**: Phase 0 data preservation & serialization integrity must be completed and tested before visual changes.
2. **Unified Right Dock**: Mutually exclusive display modes (`catalog`, `details`, `collapsed`). No floating independent overlays.
3. **Descriptor-Driven UI**: Dynamic output handles and catalog groupings derived strictly from `NodeDescriptor`.
4. **Scope Demarcation**: Workflow actions remain in Editor Header; global settings (Credentials, App Settings) remain in Dashboard.
5. **Deterministic Spatial Placement**: Structured coordinates for click/drag node additions via `screenToFlowPosition`; zero random jitter.
6. **Strict Phasing Sequence**: Phase 0 → Phase 1 → Phase 2 → Phase 3 → Phase 4 → Final E2E.

---

## Feature Inventory

Every feature identified in the specification survey is enumerated here and assigned to a specific milestone.

| # | Feature ID | Feature Name | Description | Milestone | Source |
|---|------------|--------------|-------------|-----------|--------|
| 1 | F0.1 | Output Index Parser | `getOutputIndex(sourceHandle)` parses output port index (0, 1, 2, 3, 4...). Defaults invalid/empty to 0. | M0 | `ke-hoach-toi-uu-ui-ux.md` §5 |
| 2 | F0.2 | Accurate Edge Serialization | Converts React Flow edges to standard `Connections` structure preserving sparse intermediate slots and indices >= 2. | M0 | `ke-hoach-toi-uu-ui-ux.md` §5 |
| 3 | F0.3 | Connection Deserialization | Reconstructs React Flow edges from `Workflow.connections` with deterministic `sourceHandle` (`output-${index}`). | M0 | `ke-hoach-toi-uu-ui-ux.md` §5 |
| 4 | F0.4 | Dynamic Output Handles | `CustomNode.tsx` renders output handles dynamically from `descriptor.outputs` with labels and accent styling. | M0 | `ke-hoach-toi-uu-ui-ux.md` §5 |
| 5 | F0.5 | Connection Round-Trip Tests | Vitest suite validating round-trip serialize/deserialize for Switch (0-4) and IF (0-1). | M0 | `ke-hoach-toi-uu-ui-ux.md` §5,7 |
| 6 | F1.1 | Unified Right Dock Container | Container managing mutually exclusive modes (`catalog`, `details`, `collapsed`). Canvas expands to fill 100% width when collapsed. | M1 | `ke-hoach-toi-uu-ui-ux.md` §4,5 |
| 7 | F1.2 | Filterable Node Creator | Node Creator catalog with real-time search, category grouping, count badges, and empty/loading states. | M1 | `ke-hoach-toi-uu-ui-ux.md` §4,5 |
| 8 | F1.3 | Catalog Keyboard Navigation | Accessible keyboard navigation: search focus, arrow key navigation, Enter to add, Escape to close. | M1 | `ke-hoach-toi-uu-ui-ux.md` §4 |
| 9 | F1.4 | Deterministic Node Placement | Collision-free node ID generator and non-overlapping positioning (center or structured offset from selected node). | M1 | `ke-hoach-toi-uu-ui-ux.md` §4,5 |
| 10 | F1.5 | Drag-and-Drop Node Addition | Drag node card from catalog onto Canvas using `screenToFlowPosition` for exact canvas coordinates. | M1 | `ke-hoach-toi-uu-ui-ux.md` §5 |
| 11 | F1.6 | ReactFlowProvider Hierarchy | Wrap Canvas/FlowCanvas properly inside `ReactFlowProvider` so `useReactFlow` operates without errors. | M1 | `ke-hoach-toi-uu-ui-ux.md` §5 |
| 12 | F1.7 | Boundary-Constrained Controls | Keep `Controls` and `MiniMap` within canvas boundaries so they do not collide with Right Dock. | M1 | `ke-hoach-toi-uu-ui-ux.md` §5 |
| 13 | F1.8 | Connect-to-Create from Handle | Dragging edge from output handle into empty canvas space opens Node Creator and connects created node. | M1 | `ke-hoach-toi-uu-ui-ux.md` §4 |
| 14 | F2.1 | Clamped Initial fitView | Clamped automatic initial fitView (`minZoom: 0.2`, `maxZoom: 0.9`) to prevent over-magnification or extreme shrinking. | M2 | `ke-hoach-toi-uu-ui-ux.md` §5 |
| 15 | F2.2 | Viewport Storage & Restore | Persist viewport `{x, y, zoom}` in `localStorage` keyed by `workflow.id`. Restore on re-open. | M2 | `ke-hoach-toi-uu-ui-ux.md` §5 |
| 16 | F2.3 | On-Demand Fit View Action | Fit View button in canvas controls smoothly frames all workflow nodes within visible canvas area. | M2 | `ke-hoach-toi-uu-ui-ux.md` §5 |
| 17 | F2.4 | Canvas Interaction Integrity | Maintain node dragging, selection, edge connection, edge deletion, and node deletion via Delete/Backspace keys. | M2 | `ke-hoach-toi-uu-ui-ux.md` §5 |
| 18 | F3.1 | Minimalist Editor Header | Streamlined header: Back button, editable workflow name, Active toggle, Save button, Test/Stop button. | M3 | `ke-hoach-toi-uu-ui-ux.md` §5 |
| 19 | F3.2 | Dedicated Workflow Menu | Workflow dropdown menu for Import, Export, Rename, Duplicate with Escape and outside-click dismissal. | M3 | `ke-hoach-toi-uu-ui-ux.md` §5 |
| 20 | F3.3 | Global Settings Segregation | Remove Credentials and App Settings from Editor Header; preserve access exclusively in Dashboard. | M3 | `ke-hoach-toi-uu-ui-ux.md` §4,5 |
| 21 | F3.4 | Non-Destructive JSON Import | Validate imported JSON schema before replacing canvas state; show friendly error if invalid without losing work. | M3 | `ke-hoach-toi-uu-ui-ux.md` §5 |
| 22 | F3.5 | Live Canvas State Export | Export serialized workflow reflecting current live nodes and edges rather than stale initial state. | M3 | `ke-hoach-toi-uu-ui-ux.md` §5 |
| 23 | F4.1 | Standard Shared Button | Reusable `Button.tsx` supporting variants (`primary`, `secondary`, `danger`, `ghost`), sizes (`sm`, `md`, `icon`), loading, disabled. | M4 | `ke-hoach-toi-uu-ui-ux.md` §5 |
| 24 | F4.2 | Semantic Action Colors | Standardize button colors for action intent (primary, neutral, destructive) across all in-scope buttons. | M4 | `ke-hoach-toi-uu-ui-ux.md` §5 |
| 25 | F4.3 | Scoped Custom Scrollbars | Custom scrollbar class applied exclusively to scrollable panels without global `*` selector or canvas interference. | M4 | `ke-hoach-toi-uu-ui-ux.md` §5 |
| 26 | F5.1 | E2E Opaque-Box Test Suite | Comprehensive 4-tier requirement-driven test suite validating all acceptance criteria. | M_E2E | Project Pattern & ORIGINAL_REQUEST |
| 27 | F5.2 | Final Test Pass & Coverage Hardening | 100% pass of E2E tests + Tier 5 adversarial coverage hardening by Challenger. | M5 | Project Pattern |

---

## Milestones

| # | Name | Scope | Dependencies | Status |
|---|------|-------|--------------|--------|
| M0 | Phase 0: Workflow Data Preservation | F0.1, F0.2, F0.3, F0.4, F0.5 (connectionUtils, CustomNode dynamic handles, vitest setup, round-trip tests) | None | DONE |
| M1 | Phase 1: Right Dock & Node Creator | F1.1, F1.2, F1.3, F1.4, F1.5, F1.6, F1.7, F1.8 (RightDock, NodeCreator, drag-and-drop, ReactFlowProvider, nodePlacement) | M0 | DONE |
| M2 | Phase 2: Viewport & Canvas Interactions | F2.1, F2.2, F2.3, F2.4 (viewportStorage, clamped fitView [0.2, 0.9], restore by workflow.id, canvas interactions) | M1 | DONE (Gate PASS) |
| M3 | Phase 3: Header & Functional Scope Boundary | F3.1, F3.2, F3.3, F3.4, F3.5 (Header cleanup, workflow dropdown menu, global settings segregation, non-destructive import, live export) | M2 | DONE (Gate PASS) |
| M4 | Phase 4: Button & Scrollbar Standardization | F4.1, F4.2, F4.3 (Shared Button.tsx, aria-labels, scoped custom scrollbar classes) | M3 | DONE (Gate PASS) |
| M_E2E | E2E Testing Track | F5.1 (Test infra, test runner, Tiers 1-4 test cases covering all features, publish TEST_READY.md) | None (runs in parallel) | DONE |
| M5 | Final Milestone: E2E Test Pass & Coverage Hardening | F5.2 (Phase 1: pass 100% E2E tests Tiers 1-4, Phase 2: Tier 5 adversarial coverage hardening) | M4, M_E2E | DONE (Gate PASS) |

---

## Interface Contracts

### 1. Connection Utilities (`src/editor/connectionUtils.ts`)
```typescript
import { Edge } from '@xyflow/react';
import { Connections, Workflow } from '../types/workflow';

export function getOutputIndex(sourceHandle?: string | null): number;
export function serializeConnections(edges: Edge[]): Connections;
export function deserializeConnections(connections: Connections): Edge[];
```

### 2. Node Placement Utilities (`src/editor/nodePlacement.ts`)
```typescript
import { Node } from '@xyflow/react';

export function generateUniqueNodeId(existingNodes: Node[], prefix?: string): string;
export function calculateClickPosition(
  existingNodes: Node[],
  selectedNode?: Node | null,
  viewportCenter?: { x: number; y: number }
): { x: number; y: number };
```

### 3. Viewport Storage (`src/editor/viewportStorage.ts`)
```typescript
export interface ViewportState {
  x: number;
  y: number;
  zoom: number;
}

export function saveWorkflowViewport(workflowId: string, viewport: ViewportState): void;
export function getWorkflowViewport(workflowId: string): ViewportState | null;
```

### 4. Right Dock State & Component (`src/components/editor/RightDock.tsx`)
```typescript
export type RightDockMode = 'catalog' | 'details' | 'collapsed';

export interface RightDockProps {
  mode: RightDockMode;
  selectedNode: Node | null;
  descriptors: NodeDescriptor[];
  onModeChange: (mode: RightDockMode) => void;
  onAddNode: (type: string, position?: { x: number; y: number }) => void;
  onCloseDetails: () => void;
  onUpdateNodeData?: (nodeId: string, data: any) => void;
}
```

### 5. Shared Button Component (`src/components/ui/Button.tsx`)
```typescript
import React from 'react';

export interface ButtonProps extends React.ComponentPropsWithRef<'button'> {
  variant?: 'primary' | 'secondary' | 'danger' | 'ghost';
  size?: 'sm' | 'md' | 'icon';
  loading?: boolean;
  'aria-label'?: string;
  children?: React.ReactNode;
}
```

---

## Code Layout

- `deskmation/frontend/src/App.tsx`: Top-level application coordinator, editor/dashboard routing, workflow persistence.
- `deskmation/frontend/src/components/Canvas.tsx`: Canvas container with ReactFlowProvider and FlowCanvas.
- `deskmation/frontend/src/nodes/CustomNode.tsx`: Dynamic node card rendering with descriptor-driven output handles.
- `deskmation/frontend/src/components/editor/RightDock.tsx`: Unified right dock coordinating Node Creator and PropertyPanel.
- `deskmation/frontend/src/components/Sidebar.tsx` / `NodeCreator.tsx`: Node catalog with category filtering and drag initiation.
- `deskmation/frontend/src/components/PropertyPanel.tsx`: Node configuration panel in details dock mode.
- `deskmation/frontend/src/components/Header.tsx`: Minimalist workflow editor header with dropdown menu.
- `deskmation/frontend/src/components/ui/Button.tsx`: Centralized button component.
- `deskmation/frontend/src/editor/connectionUtils.ts`: Connection serialization/deserialization helpers.
- `deskmation/frontend/src/editor/nodePlacement.ts`: Deterministic node placement helpers.
- `deskmation/frontend/src/editor/viewportStorage.ts`: Viewport persistence helpers.
- `deskmation/frontend/src/editor/workflowImport.ts`: Import validation for the Deskmation workflow schema.
- `deskmation/frontend/src/style.css`: Tailwind v4 styles and `.custom-scrollbar` class definition.
- `deskmation/frontend/src/editor/__tests__/connectionUtils.test.ts`: Round-trip unit tests for connection preservation.


---

## Phase 2 verification checkpoint (2026-11-06)

F2.1 through F2.4 are complete. The Phase 2 gate passed.
Final reviews m2_2 and m2_3 approved the source. Both challengers approved it.
Auditor m2_1 returned CLEAN and approved the Phase 2 completion claim.

- Viewport preferences are stored by workflow ID. Valid preferences restore without an initial fit override.
- First fit and the Controls action use zoom bounds from 0.2 to 0.9 and padding of 0.2.
- Movement ends and initialized Canvas cleanup save the current viewport.
- Canvas remounts for each workflow ID. Successful workflow deletion clears its viewport preference.
- Delete and Backspace use the existing React Flow key handler.
- Connect-to-create uses the unnamed input handle. The correction removes a mismatched target ID.

| Check | Result |
| --- | --- |
| Frontend unit tests | 55 passed |
| Phase 2 and related contract tests | 48 passed, 237 skipped |
| Existing full contract suite | 283 passed, 2 unrelated Phase 3 assertions failed |
| Real Chromium interactions | 18 passed, no page errors |
| Independent boundary probes | 19 passed |
| Frontend production build | Passed |
| Wails Windows build | Passed |
| New-file formatting | 3 files passed |
| Diff whitespace check | Passed |

The executable is at `/tmp/deskmation-phase2-build/deskmation.exe`.
The Wails check used the successful pnpm frontend output and skipped its npm frontend step.
The executable was not launched in Windows WebView2.
App and Canvas retain their existing space indentation. It differs from the root tab formatter.
Deskmation has no configured ESLint command. The root Biome linter is disabled.
Full monorepo checks remain for CI.

The two unchanged contract failures are `TC-T2-F3.1-3` and `TC-T2-F3.5-1`.
They use local debounce and JSON examples. They do not call the changed source.
Review these assertions during Phase 3.

Final evidence and report links are in [.agents/teamwork/orchestrator/GATE_STATUS.md](.agents/teamwork/orchestrator/GATE_STATUS.md).
Read [.agents/teamwork/handoff.md](.agents/teamwork/handoff.md) to start the next phase.
Earlier task records remain in Git at `78cf011a`.
Phase 4 remains planned.

## Phase 3 verification checkpoint (2026-11-06)

F3.1 through F3.5 are complete. The Phase 3 gate passed.
The independent review and browser challenge returned APPROVE. The integrity audit returned CLEAN and Phase 3 APPROVE.

- Header contains Back, name, Active, Save, Test or Stop, and one workflow menu.
- The menu contains Import, Export, Rename, and Duplicate. Dashboard owns global settings and credentials.
- Import validates nodes, positions, metadata, connections, and references before any save or canvas replacement.
- Valid imports preserve the current draft. An ID collision gets a separate workflow ID.
- Failed saves and edits during an awaited save or file read preserve the latest draft.
- Export and Duplicate use live canvas state. Imported connection types, target indices, and source output indices survive the round trip.
- Removed the unused SettingsModal. Dashboard still uses CredentialsModal.

| Check | Result |
| --- | --- |
| Frontend unit tests | 109 passed |
| Full simulated contract suite | 285 passed |
| Focused Phase 3 contracts | 57 passed |
| Real Chromium cases | 10 passed, 18 grouped checks, no page errors |
| Formatting on new or rewritten files | 4 passed |
| Frontend production build | Passed |
| Wails Windows build | Passed |
| Diff whitespace check | Passed |

The two prior Phase 3 local test fixtures were corrected. Actual handler and browser tests cover their behavior.
The Windows executable is `/tmp/deskmation-phase3-build/deskmation.exe`.
Wails reused the successful pnpm frontend build. Native Windows WebView2 was not launched.
Browser tests used an isolated Wails mock. Real database and execution integration checks were not run.
Existing formatting differences remain in legacy files. Deskmation has no effective lint configuration.
Full monorepo lint, typechecks, and tests remain for CI. Phase 4 remains planned.
Keep only final reports and reusable checks in teamwork.
Final evidence is in [.agents/teamwork/orchestrator/GATE_STATUS.md](.agents/teamwork/orchestrator/GATE_STATUS.md).

## Phase 4 verification checkpoint (2026-11-06)

F4.1 through F4.3 are complete. The Phase 4 gate passed.
The review and browser challenge returned APPROVE. The integrity audit returned CLEAN and Phase 4 APPROVE.

- One shared Button provides four variants, three sizes, native props and refs, loading, disabled state, and keyboard focus styles.
- All 67 standard action controls across 12 caller files use it. Icon actions have accessible labels.
- Save and create actions use primary. Neutral actions use secondary or ghost. Destructive actions use danger.
- Credential Save uses one local busy flag. It pauses edits and dismissal during persistence and releases controls after success or failure.
- Scoped scrollbar styles use CSS variables. Thirteen selected scroll regions have labels and keyboard focus.
- Long workflow and execution lists keep their rows reachable. Wheel and keyboard checks cover 12 distinct regions.
- Draggable catalog cards and React Flow library controls retain their existing layouts.

| Check | Result |
| --- | --- |
| Focused Phase 4 tests | 40 passed |
| Full frontend unit tests | 149 passed |
| Full simulated contract suite | 285 passed |
| Real Chromium cases | 8 passed, no page errors |
| New or rewritten file formatting | 6 passed |
| Frontend production build | Passed |
| Wails Windows build | Passed |
| Diff whitespace check | Passed |

The binary is `/tmp/deskmation-phase4-build/deskmation.exe`.
Wails reused the successful pnpm frontend build.
The Application settings scroll region was reviewed in source. Its scroll movement was not measured in the browser fixture.
Native Windows WebView2, real database and execution integration, and OS-specific scrollbar rendering were not checked.
Existing formatter differences and the lack of effective lint configuration remain disclosed.
Full monorepo checks remain for CI. M5 final project verification remains planned.
Final evidence is in [.agents/teamwork/orchestrator/GATE_STATUS.md](.agents/teamwork/orchestrator/GATE_STATUS.md).

## M5 final verification checkpoint (2026-11-07)

All verification runs passed on the frozen `index-DC4U8pIO.js` asset.
The final independent review and challenge returned APPROVE. The integrity audit returned CLEAN and M5 APPROVE.
Phase 0 through Phase 4 and M5 are complete for the accepted UI/UX scope.

| Check | Result |
| --- | --- |
| Frontend unit tests | 150 passed |
| Historical contract Tiers 1 through 4 | 285 passed |
| Tier 5 production helper tests | 18 passed |
| Production Chromium matrix | 34 passed, no page errors |
| Separate development Button DOM fixture | 1 passed |
| Real Go backend cases | 40 passed |
| Frontend and unmodified Wails Windows builds | Passed |
| Native Windows verification initial and restart phases | Passed |

The final review covers the complete accepted UI matrix.
Historical contract cases include fixture-local assertions. They are not a code or E2E coverage percentage.
[TEST_INFRA.md](TEST_INFRA.md) maps the accepted feature groups to meaningful evidence.
[TEST_READY.md](TEST_READY.md) records exact results, artifact identity, and limits.

M5 closed reproduced viewport placement, rendered overlap, large ID, dense placement, stale selection, pending connection, and invalid drop defects.
The fixes stay in App, Canvas, and nodePlacement. They do not change the execution engine or backend schema.
Native verification uses the real Wails bridge, SQLite, vault, and local execution in a private profile.
Its temporary launch options isolate data and enable debugging. Background startup is excluded.
It is distinct from the unmodified release executable. Both binaries contain the same frozen frontend asset.
All owned native processes and debugging listeners stopped.

The release binary is `/tmp/deskmation-m5-build/deskmation.exe`.
Its SHA-256 is `dd127700577795386ba0be1ee950ae8d547b8350b38358b30e4244cac07dc8d1`.
External integrations, default-profile release launch, background services, full concurrency stress, and OS-specific validation were not run.
Concurrent read probes during writes returned `SQLITE_BUSY`; completed UI flows passed.
Legacy formatting and absent lint configuration remain disclosed. Comprehensive monorepo checks remain for CI.
Final evidence is in [.agents/teamwork/orchestrator/GATE_STATUS.md](.agents/teamwork/orchestrator/GATE_STATUS.md).
