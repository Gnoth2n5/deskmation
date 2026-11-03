# Handoff Report: Specification Mining for Deskmation UI/UX Optimization (Phases 0–4)

**Agent:** `spec_miner_survey` (`teamwork_spec_miner`)  
**Parent:** Orchestrator (`2dfca92d-3efb-4ac0-bbb4-d944b535830c`)  
**Target:** Implementation & Architecture Planning Agents  
**Date:** 2026-11-03  
**Handoff Type:** Hard (Task complete)

---

### 1. Observation

1. **Original Request:**
   - Location: `.agents/teamwork/ORIGINAL_REQUEST.md` (lines 14–26, 32–70).
   - Specifies five sequential phases (Phase 0: Workflow Data Preservation, Phase 1: Right Dock and Node Creator, Phase 2: Viewport & Canvas Interactions, Phase 3: Header & Scope Demarcation, Phase 4: Button & Scrollbar Standardization).
   - Strict constraints: No execution engine changes, no new integrations, no i18n system changes, full Wails architecture compatibility.
   - Verification commands: `pnpm --dir deskmation/frontend build`, `pnpm --dir deskmation/frontend exec vitest run`, `pnpm build:deskmation`.

2. **Authoritative Reference Plan Artifact:**
   - Location: `.agents/artifact/ke-hoach-toi-uu-ui-ux.md` (lines 1–384).
   - Documents core principles: Single Right Dock (Sidebar and PropertyPanel never co-exist or overlay independently), descriptor-driven catalog and output handles, workflow menu vs global settings segregation, output index preservation (0..4), deterministic placement (no `Math.random()`), clamped zoom (`minZoom: 0.2`, `maxZoom: 0.9`), scoped custom scrollbar classes (no universal `*` selector).

3. **Current Codebase State (`deskmation/frontend/`):**
   - `src/App.tsx:167`:
     `const outputIndex = edge.sourceHandle === 'output-1' ? 1 : 0;`
     Directly confirms the reported bug: outputs greater than 1 (such as Switch output-2, output-3, output-4) are erroneously collapsed into output 0.
   - `src/App.tsx:460`:
     `position: { x: 300 + Math.random() * 50, y: 200 + Math.random() * 50 }`
     Directly confirms random jitter placement instead of deterministic positioning.
   - `src/App.tsx:592-615`:
     Sidebar is positioned on the left (`<Sidebar ... />`), while `PropertyPanel` is an absolute overlay on the right (`absolute right-0 top-0 bottom-0 w-96 ... z-30`). There is no coordinated RightDock container.
   - `src/nodes/CustomNode.tsx:100`:
     Hardcoded Switch ports `['0', '1', '2', '3', 'fallback']` and IF ports (`true`, `false`) instead of rendering dynamically from `descriptor.outputs`.
   - `src/components/Canvas.tsx:49`:
     Uses raw `<ReactFlow fitView ...>` without `minZoom`/`maxZoom` clamps, without `ReactFlowProvider` wrapper outside Canvas, and without drag-and-drop event handlers (`onDragOver`, `onDrop`).
   - `src/components/Header.tsx:112-129`:
     Credentials and Settings buttons exist directly on the Editor Header instead of being isolated to the Dashboard.
   - `package.json`:
     Contains React 19, `@xyflow/react` 12.12.0, `lucide-react`, `tailwindcss` v4. Does not yet include `vitest` in `devDependencies`.
   - Build verification tool run:
     Command `pnpm --dir deskmation/frontend build` completed with exit code 0 in 2.54s (`dist/assets/index-BXrvj3G6.js`, `dist/assets/index-CaWzw99d.css`).
   - Test verification tool run:
     Command `pnpm --dir deskmation/frontend exec vitest run` returned `Command "vitest" not found` (exit code 1), confirming minimal test runner setup is required before Phase 0 tests can execute.

---

### 2. Logic Chain

1. **Data Loss Vulnerability in Phase 0:**
   - Observation: `App.tsx:167` hardcodes binary logic (`edge.sourceHandle === 'output-1' ? 1 : 0`).
   - Deduction: Any node with more than 2 outputs (e.g. Switch with 5 branches: 0, 1, 2, 3, 4) will have all outputs >= 2 mapped to index 0 upon saving, corrupting workflow graphs.
   - Requirement: Helper `getOutputIndex` and dynamic serialization preserving array indexes and intermediate empty arrays (`main[index] = []`) must be implemented as the top priority before any UI visual changes (F0.1, F0.2, F0.3, F0.4, F0.5).

2. **Right Dock Unified State Machine in Phase 1:**
   - Observation: `App.tsx:593` puts Sidebar on the left; `PropertyPanel.tsx:81` floats on the right over the canvas.
   - Deduction: This creates visual clutter and spatial collisions.
   - Requirement: RightDock component with mutually exclusive modes (`catalog`, `details`, `collapsed`) and dynamic canvas width resizing (F1.1, F1.2, F1.3, F1.4, F1.5, F1.6, F1.7, F1.8).

3. **Spatial & Viewport Consistency in Phase 2:**
   - Observation: `Canvas.tsx` has unclamped `fitView`, and `App.tsx:460` uses `Math.random()`.
   - Deduction: Single-node workflows zoom into massive blurry nodes (>1.5 zoom), while dense workflows become microscopic. Closing and reopening resets view completely.
   - Requirement: Clamp `minZoom: 0.2`, `maxZoom: 0.9`, persist `{x, y, zoom}` in `localStorage` keyed by `workflow.id`, and translate drop coordinates via `screenToFlowPosition` (F2.1, F2.2, F2.3, F2.4).

4. **Header Scope Cleanliness in Phase 3:**
   - Observation: Header currently mixes workflow operations with application-wide system configurations (`Credentials`, `Settings`).
   - Deduction: This clutters the editor and leads to overflow on smaller displays.
   - Requirement: Streamlined Header with workflow actions only, dropdown workflow menu with `Escape`/outside-click dismissal, non-destructive import validation, and export of live canvas state (F3.1, F3.2, F3.3, F3.4, F3.5).

5. **Component Standardization in Phase 4:**
   - Observation: Ad-hoc button styles scattered with raw Tailwind classes; no scoped custom scrollbars.
   - Deduction: Inconsistent heights, focus rings, disabled states, and potential canvas layout bugs if scrollbars are styled globally.
   - Requirement: Central `Button.tsx` (primary, secondary, danger, ghost; sm, md, icon; loading, disabled, aria-label) and scoped scrollbar classes (F4.1, F4.2, F4.3).

---

### 3. Caveats

1. **Vitest Setup:**
   - `vitest` is not currently in `deskmation/frontend/package.json`. A minimal Vitest setup (`pnpm --dir deskmation/frontend add -D vitest @testing-library/react jsdom` or minimal vitest config) will need to be added by the implementation agent during Phase 0 to fulfill `pnpm --dir deskmation/frontend exec vitest run`.
2. **React Flow Version Compatibility:**
   - The project uses `@xyflow/react` v12.12.0. `screenToFlowPosition` and `useReactFlow` are standard in v12, but require wrapping with `<ReactFlowProvider>` above the canvas hook consumers.
3. **Execution Schema Freezing:**
   - The Go backend execution engine is untouched. The frontend connections data model (`Connections`: `Record<string, Record<string, ConnectionTarget[][]>>`) is already compatible with n8n schema and backend Go deserializer, provided indices are intact.

---

### 4. Conclusion

- An exhaustive, structured specification covering all 22 distinct features across Phases 0 through 4 (F0.1–F4.3), 19 edge cases (E0.1–E4.3), 10 architectural constraints (C1–C10), and complete acceptance criteria has been compiled into `spec_report.md`.
- Implementation can proceed cleanly in phased milestones:
  - Milestone 0: Data preservation & unit tests (F0.1–F0.5)
  - Milestone 1: Right Dock, Node Creator & Drag-and-drop (F1.1–F1.8)
  - Milestone 2: Viewport management & interactions (F2.1–F2.4)
  - Milestone 3: Header simplification & workflow menu (F3.1–F3.5)
  - Milestone 4: Shared Button component & scoped scrollbars (F4.1–F4.3)

---

### 5. Verification Method

To independently verify this specification report:
1. Inspect the mined specification report at:
   `/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/spec_miner_survey/spec_report.md`
2. Compare features F0.1–F4.3 against `.agents/artifact/ke-hoach-toi-uu-ui-ux.md` and `.agents/teamwork/ORIGINAL_REQUEST.md`.
3. Verify existing frontend build baseline:
   ```bash
   pnpm --dir deskmation/frontend build
   ```
4. Verify edge case conditions against `deskmation/frontend/src/App.tsx:164-180` (verifying `outputIndex` bug) and `deskmation/frontend/src/nodes/CustomNode.tsx:98-150` (verifying hardcoded Switch/IF handles).
