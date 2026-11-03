# Infrastructure and Test Setup Investigation Report

**Date**: 2026-11-03  
**Investigator**: explorer_survey_2  
**Target Application**: Deskmation (`deskmation/frontend` & Wails integration)  
**Reference Specification**: `.agents/artifact/ke-hoach-toi-uu-ui-ux.md`

---

## 1. Executive Summary

This report provides the factual investigation of the build, test, descriptor, styling, and UI component infrastructure for Deskmation.

Key findings:
1. **Frontend Build**: `pnpm --dir deskmation/frontend build` works out-of-the-box (`tsc && vite build`), building cleanly in ~2.7s.
2. **Vitest / Test Runner**: Vitest is **not installed** in `deskmation/frontend`. The command `pnpm --dir deskmation/frontend exec vitest run` currently fails with `Command "vitest" not found`. Zero frontend tests exist. Setting up minimal Vitest is a required prerequisite for Phase 0 round-trip verification.
3. **Wails Build**: `pnpm build:deskmation` is defined in root `package.json` (`bash scripts/build-deskmation.sh`). Wails v2.17.0 and Go 1.23.12 are installed and functional in the environment. Cross-compilation targets `windows/amd64` to `deskmation/build/bin/deskmation.exe` and copies to `/mnt/d/App/Build/deskmation.exe`.
4. **Node Descriptors**: Defined in Go (`internal/node/base.go`), registered by 28 node implementations, exposed via Wails `App.GetAvailableNodes()`, typed in frontend `src/types/workflow.ts` (`NodeDescriptor`), and mirrored in `wailsjs/go/models.ts`. In web dev mode without Wails, `descriptors` defaults to empty array because no mock fallback exists.
5. **Styling & Components**: Uses **Tailwind CSS v4** (`@tailwindcss/vite: ^4.3.3`) imported via `@import "tailwindcss";` in `src/style.css`. There is no shared `Button` component (each button uses repeated inline Tailwind utility classes) and no custom scrollbar CSS (all scroll areas use unstyled native browser scrollbars).

---

## 2. Package Configuration & Build Infrastructure

### 2.1 File Locations & Configuration Details

| File | Path | Key Settings & Observations |
|---|---|---|
| `deskmation/frontend/package.json` | `deskmation/frontend/package.json` | `"name": "frontend"`, `"type": "module"`. Dependencies: `@xyflow/react: ^12.12.0`, `lucide-react: ^1.65.0`, `react: ^19.1.0`, `react-dom: ^19.1.0`. DevDependencies: `@tailwindcss/vite: ^4.3.3`, `tailwindcss: ^4.3.3`, `typescript: ^5.6.3`, `vite: ^7.0.0`. **No test runner installed**. |
| `deskmation/frontend/tsconfig.json` | `deskmation/frontend/tsconfig.json` | Target: `ESNext`, moduleResolution: `Bundler`, jsx: `react-jsx`, strict: `true`. Includes: `["src"]`. References: `./tsconfig.node.json`. |
| `deskmation/frontend/tsconfig.node.json` | `deskmation/frontend/tsconfig.node.json` | Module: `ESNext`, moduleResolution: `Node`. Includes: `["vite.config.ts"]`. |
| `deskmation/frontend/vite.config.ts` | `deskmation/frontend/vite.config.ts` | `defineConfig({ plugins: [react(), tailwindcss()] })`. No `test` configuration block. |
| `deskmation/wails.json` | `deskmation/wails.json` | `"name": "deskmation"`, `"frontend:install": "npm install"`, `"frontend:build": "npm run build"`, `"frontend:dev:watcher": "npm run dev"`. |
| `root package.json` | `package.json` | Line 33: `"deskmation:build": "bash scripts/build-deskmation.sh"`, Line 34: `"build:deskmation": "bash scripts/build-deskmation.sh"`. |
| `scripts/build-deskmation.sh` | `scripts/build-deskmation.sh` | Builds `windows/amd64` using `wails build -platform windows/amd64`, outputs to `deskmation/build/bin/deskmation.exe`, copies to destination (default: `/mnt/d/App/Build/deskmation.exe`). |

### 2.2 Workspace Relationship
- `deskmation/frontend` is **independent** and **not** a member of the root `pnpm-workspace.yaml` packages list.
- `deskmation/frontend` contains its own `node_modules` and `package-lock.json`.
- When running `pnpm --dir deskmation/frontend exec <binary>`, pnpm executes the binary directly from `deskmation/frontend/node_modules/.bin/<binary>`. (Verified with `pnpm --dir deskmation/frontend exec vite --version` -> `vite/7.3.7 linux-x64 node-v22.23.1`).

### 2.3 Build Commands Verification

1. **Frontend Build Verification**:
   - Command: `pnpm --dir deskmation/frontend build`
   - Exit Code: `0`
   - Execution duration: ~2.71 seconds
   - Output artifacts:
     - `deskmation/frontend/dist/index.html` (0.38 kB)
     - `deskmation/frontend/dist/assets/index-CaWzw99d.css` (62.53 kB)
     - `deskmation/frontend/dist/assets/index-BXrvj3G6.js` (504.40 kB)

2. **Test Command Verification**:
   - Command: `pnpm --dir deskmation/frontend exec vitest run`
   - Exit Code: `1`
   - Verbatim Output:
     ```
     Error: ERR_PNPM_RECURSIVE_EXEC_FIRST_FAIL
       × Command "vitest" not found
     ```
   - Conclusion: Vitest must be installed in `deskmation/frontend` to satisfy the acceptance criteria.

3. **Wails & Go Toolchain Verification**:
   - `which wails`: `/home/v25050017/.local/share/mise/installs/go/1.23.12/bin/wails`
   - `wails version`: `v2.17.0`
   - `go version`: `go1.23.12 linux/amd64`
   - Existing binary: `deskmation/build/bin/deskmation.exe` (30MB, executable)
   - Windows destination: `/mnt/d/App/Build/` (accessible, rwxrwxrwx)

---

## 3. Existing Tests & Test Architecture

### 3.1 Test Inventory

- **Frontend (`deskmation/frontend`)**:
  - Existing tests: **0** tests.
  - Test runner: None configured.
  - Mock descriptor fixtures: None exist.

- **Backend (`deskmation/internal`)**:
  - 32 Go test files exist across `deskmation/internal/**` (e.g., `internal/core/engine_test.go`, `internal/nodes/switchnode/node_test.go`, `internal/nodes/ifcondition/node_test.go`).
  - Example: `internal/nodes/switchnode/node_test.go` verifies that Switch execution outputs 5 buckets (`len(res) == 5`).

### 3.2 Workflow Data Structure & Connection Round-Trip Analysis

#### Backend Model (`deskmation/internal/model/workflow.go`)
```go
type ConnectionTarget struct {
    Node  string `json:"node"`
    Type  string `json:"type"`  // e.g. "main"
    Index int    `json:"index"` // output index
}

type Connections map[string]map[string][][]ConnectionTarget
```

#### Frontend Model (`deskmation/frontend/src/types/workflow.ts`)
```ts
export interface ConnectionTarget {
  node: string;
  type: string;
  index: number;
}

export type Connections = Record<string, Record<string, ConnectionTarget[][]>>;
```

#### Observed Connection Serialization Bug in `deskmation/frontend/src/App.tsx` (Lines 164-179)
```ts
const getSerializedWorkflow = useCallback((): Workflow => {
  const newConnections: Record<string, Record<string, any[][]>> = {};
  edges.forEach((edge) => {
    // BUG HERE: Coerces any handle other than output-1 to 0!
    // output-2, output-3, output-4 on Switch nodes are saved as output 0!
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
  ...
```

#### Recommended Architecture for Phase 0 Test Suite
To verify serialization/deserialization without depending on React DOM or Wails runtime:
1. Extract helper functions to `deskmation/frontend/src/editor/connectionUtils.ts`:
   - `getOutputIndex(sourceHandle?: string | null): number`
     - Matches `output-(\d+)` -> returns integer `N`.
     - Handles `null`, `undefined`, or non-matching -> returns `0`.
   - `serializeEdgesToConnections(edges: Edge[]): Connections`
     - Preserves empty arrays at intermediate indices.
   - `connectionsToFlowEdges(connections: Connections): Edge[]`
     - Converts `outputIndex` back to `sourceHandle: "output-" + outputIndex`.
2. Write unit tests in `deskmation/frontend/src/editor/__tests__/connectionUtils.test.ts`:
   - Test IF condition round-trip (outputs 0 and 1).
   - Test Switch node round-trip (outputs 0, 1, 2, 3, 4).
   - Test gaps/empty outputs in between (e.g. outputs 0 and 4 connected, 1, 2, 3 empty).
   - Test malformed or missing handles defaulting to 0.

---

## 4. Node Descriptor Infrastructure

### 4.1 Backend Source & Wails Bridge
- **Go definition**: `deskmation/internal/node/base.go`:
  ```go
  type NodeDescriptor struct {
      Type                 string                     `json:"type"`
      Name                 string                     `json:"name"`
      Category             string                     `json:"category"` // "trigger", "action", "logic"
      Description          string                     `json:"description"`
      Icon                 string                     `json:"icon"`
      Outputs              []string                   `json:"outputs"`              // e.g. ["main"], ["true", "false"], ["0","1","2","3","fallback"]
      SupportedCredentials []string                   `json:"supportedCredentials"`
      Properties           []model.PropertyDefinition `json:"properties"`
  }
  ```
- **Backend registry**: Registered in `deskmation/internal/nodes/init.go` and exposed via `deskmation/app.go`:
  ```go
  func (a *App) GetAvailableNodes() []nodes.NodeDescriptor {
      return nodes.DefaultRegistry().ListDescriptors()
  }
  ```
- **Wails Bindings**:
  - `deskmation/frontend/wailsjs/go/main/App.d.ts` line 14:
    `export function GetAvailableNodes():Promise<Array<node.NodeDescriptor>>;`
  - `deskmation/frontend/wailsjs/go/models.ts` line 512:
    `export namespace node { export class NodeDescriptor { ... } }`

### 4.2 Frontend Typing & Usage
- **Frontend interface**: `deskmation/frontend/src/types/workflow.ts` lines 108-117:
  ```ts
  export interface NodeDescriptor {
    type: string;
    name: string;
    category: 'trigger' | 'action' | 'logic';
    description: string;
    icon: string;
    outputs?: string[];
    supportedCredentials?: string[];
    properties?: PropertyDefinition[];
  }
  ```
- **Current Node Outputs in Codebase**:
  - Triggers (`manualTrigger`, `scheduleTrigger`, `webhookTrigger`, `localFileTrigger`): `outputs: ["main"]`
  - Actions (`httpRequest`, `fileSystem`, `code`, `executeCommand`, etc.): `outputs: ["main"]`
  - Control (`stopAndError`): `outputs: []`
  - Logic - IF (`deskmation.if`): `outputs: ["true", "false"]`
  - Logic - Switch (`deskmation.switch`): `outputs: ["0", "1", "2", "3", "fallback"]`
- **Issue in `CustomNode.tsx`**:
  `CustomNode.tsx` does not receive or use `descriptor.outputs`. Instead, it checks `node.nodeData?.type === 'deskmation.switch'` and hardcodes `['0', '1', '2', '3', 'fallback']`.
  For Phase 0 and Phase 1, `CustomNode` should either accept `descriptor` or use the descriptor outputs dynamically.

---

## 5. Styling, Buttons, and Scrollbars Infrastructure

### 5.1 CSS Framework: Tailwind CSS v4
- Configured in `deskmation/frontend/package.json`:
  - `"tailwindcss": "^4.3.3"`
  - `"@tailwindcss/vite": "^4.3.3"`
- Configured in `deskmation/frontend/vite.config.ts`:
  - `import tailwindcss from '@tailwindcss/vite';`
- Imported in `deskmation/frontend/src/style.css`:
  - Line 1: `@import "tailwindcss";`
  - No `tailwind.config.js` exists (standard Tailwind v4 design).
  - Background: `#020617` (slate-950), text: `#f8fafc` (slate-50), font: system-ui.

### 5.2 Button Implementations Across Screens
Currently, **no shared Button component exists**. Every button is an ad-hoc `<button>` element with duplicated Tailwind class strings:

| Component | Button | Current Classes | Missing Features |
|---|---|---|---|
| `Header.tsx:63` | Back to Dashboard | `flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold text-slate-300 hover:text-white bg-slate-900 hover:bg-slate-800 border border-slate-800 transition-all cursor-pointer` | No shared sizing, no aria-label |
| `Header.tsx:86` | Active Toggle | `flex items-center gap-1.5 ml-2 px-2.5 py-0.5 rounded-full text-xs font-medium border transition-all ...` | Toggle pill styling |
| `Header.tsx:112` | Credentials | `flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium text-amber-300 hover:text-amber-200 hover:bg-amber-500/10 border border-amber-500/30 transition-all` | Belongs in Dashboard (Phase 3) |
| `Header.tsx:122` | Settings | `flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium text-slate-300 hover:text-white hover:bg-slate-900 border border-slate-800 transition-all` | Belongs in Dashboard (Phase 3) |
| `Header.tsx:131` | Import | `flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium text-slate-300 hover:text-white hover:bg-slate-900 border border-slate-800 transition-all` | Should be in Workflow menu |
| `Header.tsx:140` | Export | `flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium text-slate-300 hover:text-white hover:bg-slate-900 border border-slate-800 transition-all` | Should be in Workflow menu |
| `Header.tsx:149` | Save | `flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium transition-all border ...` | No disabled state handling |
| `Header.tsx:165` | Stop Workflow | `flex items-center gap-1.5 px-3.5 py-1.5 rounded-lg text-xs font-semibold bg-rose-600 hover:bg-rose-500 text-white shadow-sm shadow-rose-600/20 transition-all animate-pulse` | Inconsistent padding |
| `Header.tsx:174` | Test Workflow | `flex items-center gap-2 px-4 py-1.5 rounded-lg text-xs font-semibold shadow-sm transition-all bg-emerald-600 hover:bg-emerald-500 text-white hover:shadow-emerald-500/20 active:scale-95` | Primary action button |
| `PropertyPanel.tsx:88` | Close | `p-1 rounded-md text-slate-400 hover:text-white hover:bg-slate-800 transition-colors` | Icon button **missing aria-label** |
| `PropertyPanel.tsx:265` | Cancel | `px-3 py-1.5 rounded-lg text-slate-400 hover:text-white hover:bg-slate-800 transition-colors` | Secondary/ghost button |
| `PropertyPanel.tsx:271` | Apply Changes | `flex items-center gap-1.5 px-3.5 py-1.5 rounded-lg bg-sky-600 hover:bg-sky-500 text-white font-medium shadow-md shadow-sky-600/20 active:scale-95 transition-all` | Primary button |
| `WorkflowsTab.tsx:106` | Create Workflow | `flex items-center gap-2 px-4 py-2.5 rounded-xl bg-indigo-600 hover:bg-indigo-500 text-white font-semibold text-xs shadow-md shadow-indigo-600/20 active:scale-95 transition-all` | Inconsistent height & radius |
| `WorkflowsTab.tsx:327` | Delete Workflow | `p-2 rounded-lg text-slate-400 hover:text-rose-400 hover:bg-rose-500/10 transition-all` | Icon button **missing aria-label** |

### 5.3 Shared Button Specification for Phase 4
Create `deskmation/frontend/src/components/ui/Button.tsx`:
```ts
interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary' | 'danger' | 'ghost';
  size?: 'sm' | 'md' | 'icon';
  loading?: boolean;
  icon?: React.ComponentType<{ className?: string }>;
}
```
- Consistent focus states: `focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500/50`
- Consistent disabled states: `disabled:opacity-50 disabled:cursor-not-allowed disabled:pointer-events-none`
- Enforce `aria-label` when `size === 'icon'`.

### 5.4 Scrollbar Infrastructure
- **Current status**: No custom scrollbar CSS rules exist in `deskmation/frontend`.
- Native browser scrollbars appear whenever `overflow-y-auto` is triggered:
  - Catalog sidebar: `Sidebar.tsx:32`
  - PropertyPanel form & logs: `PropertyPanel.tsx:132, 195, 226, 248`
  - Workflows tab list: `WorkflowsTab.tsx:87`
  - Modal contents: `CredentialsModal.tsx:136`, `SettingsModal.tsx`
  - Executions logs & details: `ExecutionsTab.tsx:112, 297, 328`
  - JSON output pre: `App.tsx:652`
- **Tailwind v4 Custom Scrollbar Class**:
  Add a targeted utility class in `deskmation/frontend/src/style.css`:
  ```css
  @layer utilities {
    .custom-scrollbar::-webkit-scrollbar {
      width: 6px;
      height: 6px;
    }
    .custom-scrollbar::-webkit-scrollbar-track {
      background: transparent;
    }
    .custom-scrollbar::-webkit-scrollbar-thumb {
      background: rgba(148, 163, 184, 0.2);
      border-radius: 9999px;
    }
    .custom-scrollbar::-webkit-scrollbar-thumb:hover {
      background: rgba(148, 163, 184, 0.4);
    }
    .custom-scrollbar {
      scrollbar-width: thin;
      scrollbar-color: rgba(148, 163, 184, 0.2) transparent;
    }
  }
  ```
  **Crucial Constraint**: Must NOT apply global `* { scrollbar-... }` to avoid interfering with React Flow canvas rendering, drag interactions, or minimap sizing.

---

## 6. Layout & Dock Architecture Analysis

### Current Layout Structure (`App.tsx:592-615`)
```tsx
<div className="flex flex-1 w-full h-[calc(100vh-3.5rem)] relative overflow-hidden">
  {/* Left Sidebar (w-64 border-r) */}
  <Sidebar descriptors={descriptors} onAddNode={handleAddNode} />

  {/* Center Canvas */}
  <div className="flex-1 flex flex-col relative h-full">
    <Canvas ... />

    {/* Floating overlay on top of Canvas! */}
    {selectedNode && (
      <PropertyPanel
        node={selectedNode}
        ...
        // PropertyPanel has "absolute right-0 top-0 bottom-0 w-96 ... z-30"
      />
    )}
  </div>
</div>
```

### Required Layout Structure for Phase 1 (`RightDock`)
```tsx
<div className="flex flex-1 w-full h-[calc(100vh-3.5rem)] relative overflow-hidden">
  {/* Canvas takes flex-1 */}
  <div className="flex-1 flex flex-col relative h-full">
    <Canvas ... />
  </div>

  {/* Unified Right Dock */}
  <RightDock
    mode={rightDockMode} // 'catalog' | 'details' | 'collapsed'
    descriptors={descriptors}
    selectedNode={selectedNode}
    nodeResult={executionResult?.nodeResults?.[selectedNode?.id]}
    onCloseDetails={() => setRightDockMode('catalog')}
    onCollapse={() => setRightDockMode('collapsed')}
    onExpand={() => setRightDockMode('catalog')}
    onAddNode={handleAddNode}
    onUpdateNode={handleUpdateNode}
  />
</div>
```
- In `Canvas.tsx`: Wrap `ReactFlow` with `ReactFlowProvider` at the parent level so `useReactFlow()` can be used to call `screenToFlowPosition` on drop.

---

## 7. Actionable Implementation Checklist for Phases 0 - 4

1. **Phase 0 (Data Preservation & Tests)**:
   - Install `vitest` in `deskmation/frontend` devDependencies.
   - Configure `vite.config.ts` (or `vitest.config.ts`) for test execution.
   - Create `deskmation/frontend/src/editor/connectionUtils.ts` with `getOutputIndex` matching `output-(\d+)`.
   - Update `App.tsx` serialize/deserialize to use `connectionUtils`.
   - Update `CustomNode.tsx` to handle outputs dynamically.
   - Write test suite `deskmation/frontend/src/editor/__tests__/connectionUtils.test.ts` covering IF (0, 1), Switch (0, 1, 2, 3, 4), and empty outputs.
   - Verify `pnpm --dir deskmation/frontend exec vitest run` passes.

2. **Phase 1 (Right Dock & Node Creator)**:
   - Create `RightDock.tsx` managing `catalog`, `details`, `collapsed`.
   - Move Node Creator to right dock.
   - Add search and category accordion to Node Creator.
   - Wrap Canvas in `ReactFlowProvider` and implement `onDragOver` / `onDrop` using `screenToFlowPosition`.
   - Implement predictable node placement for click add (`nodePlacement.ts`).

3. **Phase 2 (Viewport Management)**:
   - Configure `fitViewOptions`: `{ maxZoom: 0.9, minZoom: 0.2 }`.
   - Implement `viewportStorage.ts` using `localStorage` keyed by `workflowId`.
   - Restore stored viewport on workflow load; fallback to bounded `fitView`.

4. **Phase 3 (Header Simplification & Scope Separation)**:
   - Strip `Credentials` and `Settings` buttons from `Header.tsx` (accessible in Dashboard).
   - Implement dropdown `WorkflowMenu` for Import, Export, Rename.
   - Add `Escape` key and outside-click handler to close menu.

5. **Phase 4 (Button & Scrollbar Standardization)**:
   - Create `src/components/ui/Button.tsx` with variants `primary`, `secondary`, `danger`, `ghost`, sizes `sm`, `md`, `icon`, and accessible `aria-label`.
   - Replace ad-hoc buttons across Header, Dashboard, PropertyPanel, Modal.
   - Add `.custom-scrollbar` to `src/style.css` and apply to scroll containers without touching global `*`.
   - Run full verification: `pnpm --dir deskmation/frontend build`, `pnpm --dir deskmation/frontend exec vitest run`, and `pnpm build:deskmation`.
