# Handoff Report — explorer_survey_2

**Subagent**: explorer_survey_2 (teamwork_explorer)  
**Parent**: orchestrator (`2dfca92d-3efb-4ac0-bbb4-d944b535830c`)  
**Mission**: Investigation of test, build, styling, and descriptor infrastructure for Deskmation  
**Reference Specification**: `.agents/artifact/ke-hoach-toi-uu-ui-ux.md`  
**Report Artifact**: `/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/explorer_survey_2/infra_report.md`

---

## 1. Observation

1. **`deskmation/frontend` Package & Build**:
   - `deskmation/frontend/package.json` contains:
     - `"scripts"`: `{"dev": "vite", "build": "tsc && vite build", "preview": "vite preview"}`.
     - `"dependencies"`: `@xyflow/react` (^12.12.0), `lucide-react` (^1.65.0), `react` (^19.1.0), `react-dom` (^19.1.0).
     - `"devDependencies"`: `@tailwindcss/vite` (^4.3.3), `@types/react` (^19.1.0), `@types/react-dom` (^19.1.0), `@vitejs/plugin-react` (^5.0.0), `tailwindcss` (^4.3.3), `typescript` (^5.6.3), `vite` (^7.0.0).
     - **Vitest is not listed** in `package.json`.
   - Running `pnpm --dir deskmation/frontend build` executed `tsc && vite build` and succeeded with exit code `0` in 2.71 seconds, producing `dist/index.html` (0.38 kB), `dist/assets/index-CaWzw99d.css` (62.53 kB), and `dist/assets/index-BXrvj3G6.js` (504.40 kB).
   - Running `pnpm --dir deskmation/frontend exec vitest run` exited with code `1`:
     `Error: ERR_PNPM_RECURSIVE_EXEC_FIRST_FAIL × Command "vitest" not found`.
   - Running `pnpm --dir deskmation/frontend exec vite --version` succeeded with exit code `0`: `vite/7.3.7 linux-x64 node-v22.23.1`, verifying `pnpm exec` resolves binaries directly from `deskmation/frontend/node_modules/.bin/`.
   - Root `package.json` contains:
     - Line 33: `"deskmation:build": "bash scripts/build-deskmation.sh"`
     - Line 34: `"build:deskmation": "bash scripts/build-deskmation.sh"`
   - `scripts/build-deskmation.sh` runs `wails build -platform windows/amd64` to `deskmation/build/bin/deskmation.exe` and copies the executable to `/mnt/d/App/Build/deskmation.exe`.
   - Environment check: `wails version` reports `v2.17.0` at `/home/v25050017/.local/share/mise/installs/go/1.23.12/bin/wails`; `go version` reports `go1.23.12 linux/amd64`. Existing binary `deskmation/build/bin/deskmation.exe` is 30MB.

2. **Existing Tests**:
   - `deskmation/frontend`: Exactly **0** test files exist. No `vitest.config.ts`, `jest.config.js`, or `*.test.*` files exist.
   - `deskmation/internal`: 32 Go test files (`*_test.go`) exist, including `internal/nodes/switchnode/node_test.go` and `internal/core/engine_test.go`.
   - No mock workflow fixtures exist in `deskmation/frontend`.

3. **Node Descriptors**:
   - Backend Go definition: `deskmation/internal/node/base.go:9` defines `type NodeDescriptor struct { Type, Name, Category, Description, Icon string, Outputs []string, SupportedCredentials []string, Properties []model.PropertyDefinition }`.
   - Wails bindings: `deskmation/frontend/wailsjs/go/main/App.d.ts:14` exposes `GetAvailableNodes():Promise<Array<node.NodeDescriptor>>`.
   - Frontend interface: `deskmation/frontend/src/types/workflow.ts:108` defines `export interface NodeDescriptor { type, name, category, description, icon, outputs?, supportedCredentials?, properties? }`.
   - Data loading in `deskmation/frontend/src/App.tsx:110-115`: Loads via `window.go.main.App.GetAvailableNodes()`. When running in standalone web browser dev mode without Wails, `descriptors` remains empty `[]`.
   - Node outputs in codebase:
     - IF node (`deskmation.if`): `outputs: ["true", "false"]`
     - Switch node (`deskmation.switch`): `outputs: ["0", "1", "2", "3", "fallback"]`
     - StopAndError (`deskmation.stopAndError`): `outputs: []`
     - All other action/trigger nodes: `outputs: ["main"]`
   - CustomNode defect (`CustomNode.tsx:98-150`): Hardcodes node types rather than dynamically rendering handles based on `descriptor.outputs`.

4. **Styling, Buttons, and Scrollbars**:
   - Styling framework: Tailwind CSS v4 via `@tailwindcss/vite` and `@import "tailwindcss";` in `src/style.css`.
   - Button implementation: No reusable `Button` component exists in `deskmation/frontend/src/components/ui/` or elsewhere. Buttons across `Header.tsx`, `PropertyPanel.tsx`, `DashboardLayout.tsx`, `WorkflowsTab.tsx`, `CredentialsModal.tsx`, and `SettingsModal.tsx` use inline utility classes with varied padding, radius, and missing `aria-label` attributes on icon-only buttons.
   - Header scope pollution: `Header.tsx` currently contains buttons for global features (`Credentials` and `Settings`), which belong on the Dashboard according to the n8n model.
   - Scrollbars: No custom scrollbar CSS exists anywhere in `deskmation/frontend`. All scroll areas (`Sidebar.tsx`, `PropertyPanel.tsx`, `WorkflowsTab.tsx`, `CredentialsModal.tsx`, `ExecutionsTab.tsx`) rely on native browser scrollbars via `overflow-y-auto`.

---

## 2. Logic Chain

1. **Test Runner Gap & Solution**:
   - Observation: Acceptance criteria require `pnpm --dir deskmation/frontend exec vitest run` to pass. Currently, `vitest` is not installed, causing `pnpm exec` to fail.
   - Deduction: Phase 0 implementation must install `vitest` in `deskmation/frontend` devDependencies and configure `vite.config.ts` so `vitest run` executes unit tests.
   - Safety: Since `deskmation/frontend` is not in the root `pnpm-workspace.yaml`, configuring `vitest` in `deskmation/frontend` will not impact other monorepo packages.

2. **Data Preservation Bug Mechanism**:
   - Observation: `deskmation/frontend/src/App.tsx:167` executes:
     `const outputIndex = edge.sourceHandle === 'output-1' ? 1 : 0;`
   - Deduction: When a Switch node has connections on `output-2`, `output-3`, or `output-4` (fallback), `outputIndex` becomes `0`. On reload, all downstream connections collapse onto output 0.
   - Solution: Extract connection serialization/deserialization into `deskmation/frontend/src/editor/connectionUtils.ts` with helper `getOutputIndex(sourceHandle: string | undefined): number` parsing `output-(\d+)`, and back it with round-trip unit tests.

3. **Dock Architecture Transition**:
   - Observation: Currently, `Sidebar.tsx` sits on the left (`w-64 border-r`), while `PropertyPanel.tsx` is an overlay positioned `absolute right-0 top-0 bottom-0 w-96 z-30` floating over the canvas.
   - Deduction: This violates the "One right dock" principle. Phase 1 must implement a unified `RightDock.tsx` on the right side of the editor that toggles between `catalog`, `details`, and `collapsed`.
   - Dependency: Canvas drop interaction requires `useReactFlow().screenToFlowPosition`, which mandates wrapping `Canvas` with `ReactFlowProvider`.

4. **Button & Scrollbar Strategy**:
   - Observation: No shared `Button.tsx` exists, leading to inconsistent heights, paddings, and missing `aria-label` on icon buttons. Scrollbars are unstyled native controls.
   - Deduction: Phase 4 can standardize buttons via `deskmation/frontend/src/components/ui/Button.tsx` with variants (`primary`, `secondary`, `danger`, `ghost`), sizes (`sm`, `md`, `icon`), and enforced accessibility.
   - Scrollbar constraint: Adding a scoped `.custom-scrollbar` class in `src/style.css` ensures scrollable panels look modern while avoiding global `*` selectors that could break React Flow canvas interactions.

---

## 3. Caveats

1. **Wails Full Build in CI vs Local WSL**:
   - `pnpm build:deskmation` cross-compiles for `windows/amd64` using WSL Go and Wails tools. It copies output to `/mnt/d/App/Build/deskmation.exe`. If the executable is running on Windows during the copy, the file write will be locked and fail as documented in `scripts/build-deskmation.sh`.
2. **React Flow Provider Boundary**:
   - `screenToFlowPosition` in React Flow v12 (`@xyflow/react`) requires `ReactFlowProvider` to be mounted above the component calling `useReactFlow()`. `App.tsx` or `Canvas.tsx` must be split or wrapped accordingly.
3. **Browser Dev Mode vs Wails Runtime**:
   - When running Vite dev server in a standard browser (`pnpm --dir deskmation/frontend dev`), `window.go` is undefined. Having mock fallback data for descriptors ensures the frontend can be developed and visually inspected without requiring the live Wails Go backend.

---

## 4. Conclusion

- The build infrastructure for `deskmation/frontend` (`tsc && vite build`) and Wails (`wails build -platform windows/amd64`) is fully functional.
- The only infrastructure gap is the lack of a configured test runner (`vitest`) in `deskmation/frontend`, which is directly required by the user prompt and acceptance criteria for Phase 0.
- All technical foundations (Tailwind v4, React Flow v12, TypeScript 5.6, Go Wails bindings, NodeDescriptor data models) are clearly mapped with exact file paths and line numbers.
- Implementation can proceed systematically through Phases 0 to 4 according to `.agents/artifact/ke-hoach-toi-uu-ui-ux.md`.

---

## 5. Verification Method

1. **Frontend Build Verification**:
   ```bash
   pnpm --dir deskmation/frontend build
   ```
   *Expected*: Zero errors, generates `deskmation/frontend/dist/`.

2. **Frontend Vitest Execution Verification (Post-Phase 0)**:
   ```bash
   pnpm --dir deskmation/frontend exec vitest run
   ```
   *Expected*: Passes all connection round-trip test cases.

3. **Wails Application Build Verification**:
   ```bash
   pnpm build:deskmation
   ```
   *Expected*: Produces `deskmation/build/bin/deskmation.exe` and copies to `/mnt/d/App/Build/deskmation.exe`.
