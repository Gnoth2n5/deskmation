# Task Assignment: explorer_m2_3 (App Workflow Lifecycle & Viewport Integration Explorer)

- **Role**: App Lifecycle & Viewport Integration Explorer
- **Target Files**:
  - `deskmation/frontend/src/App.tsx`
  - `deskmation/frontend/src/stores/workflowStore.ts`
  - `deskmation/frontend/src/types/workflow.ts`
- **Reference**:
  - `/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/ORIGINAL_REQUEST.md`
  - `/home/v25050017/project/other/n8napp/n8n-app-desktop/PROJECT.md`
- **Objective**:
  1. Inspect `App.tsx` and `workflowStore.ts` to examine how workflows are loaded, switched, and initialized:
     - Where `activeWorkflow` / `currentWorkflow` is set or loaded.
     - How `workflow.id` is identified and tracked.
     - Where `loadViewport(workflow.id)` should be invoked and passed to `Canvas.tsx`.
     - Where viewport updates from `Canvas.tsx` should trigger `saveViewport(workflow.id, viewport)`.
     - Ensure clean transition when switching between workflows (e.g. restoring workflow A's viewport, then switching to workflow B and restoring workflow B's viewport, with fallback to initial clamped fitView when no viewport was saved).
  2. Produce detailed integration blueprint in `.agents/teamwork/explorer_m2_3/app_lifecycle_report.md`.

## 2026-11-03T09:16:41Z
You are explorer_m2_3 (App Workflow Lifecycle & Viewport Integration Explorer).
Your working directory is: /home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/explorer_m2_3/
Read your task assignment in: /home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/explorer_m2_3/DISPATCH.md
Read the authoritative user request in: /home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/ORIGINAL_REQUEST.md
Read the master project specification in: /home/v25050017/project/other/n8napp/n8n-app-desktop/PROJECT.md

Investigate `App.tsx` and `workflowStore.ts`:
- How workflow ID is assigned/tracked when workflows are created, opened, or loaded.
- Connecting `loadViewport(workflow.id)` on workflow switch/open, passing initial viewport or fallback to Canvas.
- Connecting `saveViewport(workflow.id, viewport)` on canvas viewport movements.
- Ensuring switching between workflows cleanly restores each workflow's respective saved viewport, without viewport bleed across workflows.
Write your complete report to: `/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/explorer_m2_3/app_lifecycle_report.md`.
Send a completion message when done. Do NOT write production source code.
