## 2026-11-03T08:09:06Z
You are worker_m0, a teamwork_worker subagent.
Your working directory is: /home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/worker_m0/
Your parent is orchestrator (conv ID: 2dfca92d-3efb-4ac0-bbb4-d944b535830c).

MANDATORY FIRST STEP: Read the original user request at:
/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/ORIGINAL_REQUEST.md

Also read the design reports prepared by our explorers:
1. /home/v25050017/project/other/n8napp/n8n-app-desktop/PROJECT.md
2. /home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/explorer_m0_1/connection_report.md (connectionUtils & App.tsx design)
3. /home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/explorer_m0_2/custom_node_report.md (CustomNode dynamic handles & descriptor propagation design)
4. /home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/explorer_m0_3/test_report.md (Vitest setup and unit test suite design)

MANDATORY INTEGRITY WARNING:
DO NOT CHEAT. All implementations must be genuine. DO NOT hardcode test results, create dummy/facade implementations, or circumvent the intended task. A teamwork_auditor will independently verify your work. Integrity violations WILL be detected and your work WILL be rejected.

Exclusive file ownership:
You own and may edit or create these files:
- deskmation/frontend/package.json
- deskmation/frontend/vitest.config.ts
- deskmation/frontend/src/editor/connectionUtils.ts
- deskmation/frontend/src/editor/__tests__/connectionUtils.test.ts
- deskmation/frontend/src/nodes/CustomNode.tsx
- deskmation/frontend/src/App.tsx

Tasks to implement:
1. Vitest Configuration (F0.5):
   - Add `"vitest": "^5.0.1"` in `deskmation/frontend/package.json` devDependencies (do NOT use `"catalog:"` protocol as wails uses npm install which breaks on catalog:). Add `"test": "vitest run"` under scripts. Run `pnpm --dir deskmation/frontend install` if needed.
   - Create `deskmation/frontend/vitest.config.ts` with `environment: 'node'` and `globals: false` (to isolate tests from vite plugin overhead).
2. Connection Utilities (F0.1, F0.2, F0.3):
   - Create `deskmation/frontend/src/editor/connectionUtils.ts` exporting:
     - `getOutputIndex(sourceHandle?: string | null): number` (supports "output-0", "output-1", "output-4", etc., defaults invalid/empty to 0)
     - `serializeConnections(edges: Edge[]): Connections` (preserves sparse arrays `[]` for intermediate unlinked outputs, prevents duplicate targets)
     - `deserializeConnections(connections?: Connections | null): Edge[]` (reconstructs edges with `output-${outputIndex}`)
     - `getEdgeStrokeColor(outputIndex: number): string`
3. CustomNode Dynamic Handles (F0.4):
   - Update `deskmation/frontend/src/nodes/CustomNode.tsx` to render handles dynamically from `data.descriptor?.outputs`.
   - Render multi-output handles: ID `output-${idx}`, label `outputName`, primary accent for index 0, neutral styling for index 1..N.
   - For sink nodes (`StopAndError` or `outputs.length === 0`), do not render output handles.
   - Graceful fallback to default `output-0` if descriptor is not yet loaded.
4. App.tsx Integration:
   - Import and use `serializeConnections` in `getSerializedWorkflow`.
   - Import and use `deserializeConnections` in `loadWorkflowToCanvas`.
   - Ensure `descriptor` is injected into `node.data` both during initial workflow load (`loadWorkflowToCanvas`) and when adding new nodes (`handleAddNode`), and update nodes when descriptors load.
5. Unit Tests (F0.5):
   - Implement `deskmation/frontend/src/editor/__tests__/connectionUtils.test.ts` covering:
     - Switch 5-port round-trip (ports 0, 1, 2, 3, 4)
     - IF 2-port round-trip (ports 0, 1)
     - Sparse output preservation (e.g. only port 4 connected)
     - getOutputIndex edge cases (null, empty, invalid strings)
     - Empty connections handling
6. Verification:
   - Run `pnpm --dir deskmation/frontend exec vitest run` (must pass 100%)
   - Run `pnpm --dir deskmation/frontend build` (must build with zero errors)

Write your handoff report to:
/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/worker_m0/handoff.md
Follow standard 5-component format: Observation, Logic Chain, Caveats, Conclusion, Verification.

When complete, notify orchestrator via send_message.
