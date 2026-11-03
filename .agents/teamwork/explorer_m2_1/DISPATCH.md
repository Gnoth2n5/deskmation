# Task Assignment: explorer_m2_1 (Viewport Storage & Interface Contract Explorer)

- **Role**: Viewport Storage Explorer
- **Target Files**:
  - `deskmation/frontend/src/editor/viewportStorage.ts` (to be created)
  - `deskmation/frontend/src/editor/__tests__/viewportStorage.test.ts` (to be created)
  - `deskmation/frontend/src/__tests__/e2e/tier1-feature-coverage.test.ts` (section F2.2)
  - `deskmation/frontend/src/__tests__/e2e/tier2-boundary-corner.test.ts` (section F2.2)
- **Reference**:
  - `/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/ORIGINAL_REQUEST.md`
  - `/home/v25050017/project/other/n8napp/n8n-app-desktop/PROJECT.md`
- **Objective**:
  1. Inspect the contract in `PROJECT.md § Interface Contracts`:
     `saveViewport(workflowId: string, viewport: Viewport): void`,
     `loadViewport(workflowId: string): Viewport | null`,
     `clearViewport(workflowId: string): void`.
  2. Analyze test cases in `tier1-feature-coverage.test.ts` (F2.2) and `tier2-boundary-corner.test.ts` (F2.2) to discover all expectations: storage key format (e.g. `deskmation_viewport_${workflowId}`), schema validation for `{ x, y, zoom }`, clamping zoom boundaries, corrupted/null storage recovery, empty/invalid workflow ID handling.
  3. Produce detailed design and implementation blueprint in `.agents/teamwork/explorer_m2_1/viewport_storage_report.md`.


## 2026-11-03T09:16:30Z
[Message] timestamp=2026-11-03T09:16:30Z sender=2dfca92d-3efb-4ac0-bbb4-d944b535830c priority=MESSAGE_PRIORITY_HIGH content=You are explorer_m2_1 (Viewport Storage Explorer).
Your working directory is: /home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/explorer_m2_1/
Read your task assignment in: /home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/explorer_m2_1/DISPATCH.md
Read the authoritative user request in: /home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/ORIGINAL_REQUEST.md
Read the master project specification in: /home/v25050017/project/other/n8napp/n8n-app-desktop/PROJECT.md

Investigate requirements for `src/editor/viewportStorage.ts`:
- Functions: `saveViewport`, `loadViewport`, `clearViewport`.
- Storage key format (e.g., `deskmation_viewport_${workflowId}`).
- Zoom clamping [0.2, 0.9], coordinate sanitization, corrupted JSON recovery, null/undefined safety.
- Read test assertions in `src/__tests__/e2e/tier1-feature-coverage.test.ts` (section F2.2) and `tier2-boundary-corner.test.ts` (section F2.2).
Write your complete report to: `/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/explorer_m2_1/viewport_storage_report.md`.
Send a completion message when done. Do NOT write production source code.
