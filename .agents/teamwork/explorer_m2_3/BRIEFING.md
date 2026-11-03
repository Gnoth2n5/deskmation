# BRIEFING — 2026-11-03T09:23:45Z

## Mission
Investigate App.tsx and workflowStore.ts for workflow lifecycle, workflow ID tracking, and viewport persistence integration.

## 🔒 My Identity
- Archetype: explorer
- Roles: App Lifecycle & Viewport Integration Explorer
- Working directory: /home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/explorer_m2_3
- Original parent: 2dfca92d-3efb-4ac0-bbb4-d944b535830c
- Milestone: M2 - Viewport Persistence & Lifecycle Integration

## 🔒 Key Constraints
- Read-only investigation — do NOT implement
- Do NOT write production source code
- Follow ASD-STE100 Simplified Technical English
- All findings must have exact file paths and line numbers
- Output report in .agents/teamwork/explorer_m2_3/app_lifecycle_report.md
- Produce handoff.md following 5-Component Handoff Protocol

## Current Parent
- Conversation ID: 2dfca92d-3efb-4ac0-bbb4-d944b535830c
- Updated: 2026-11-03T09:16:41Z

## Investigation State
- **Explored paths**:
  - `deskmation/frontend/src/App.tsx` (lines 1-730)
  - `deskmation/frontend/src/types/workflow.ts` (lines 1-142)
  - `deskmation/frontend/src/components/Canvas.tsx` (lines 1-249)
  - `deskmation/frontend/src/components/dashboard/WorkflowsTab.tsx` (lines 1-378)
  - `deskmation/frontend/src/components/Header.tsx` (lines 1-186)
  - `deskmation/frontend/src/__tests__/e2e/test-helpers.ts` (lines 1-150)
  - `deskmation/frontend/src/__tests__/e2e/tier1-feature-coverage.test.ts` (lines 615-770)
  - `deskmation/frontend/src/__tests__/e2e/tier2-boundary-corner.test.ts` (lines 590-755)
  - `deskmation/frontend/src/__tests__/e2e/tier3-pairwise-combinations.test.ts` (lines 125-330)
  - `deskmation/frontend/src/__tests__/e2e/tier4-real-world-scenarios.test.ts` (lines 155-210)
  - `PROJECT.md` & `ORIGINAL_REQUEST.md` & `ke-hoach-toi-uu-ui-ux.md`
- **Key findings**:
  - `workflowStore.ts` does NOT exist on disk; state is managed natively in `App.tsx` via React hooks.
  - `workflow.id` lifecycle: generated on creation (`wf_${Date.now()}`), duplication, and import; tracked in `workflow` state; preserved through serialization and save.
  - Viewport loading: `loadViewport(workflow.id)` / `getWorkflowViewport(workflowId)` reads from `localStorage`.
  - Viewport saving: `saveWorkflowViewport(workflowId, viewport)` must be wired to `onMoveEnd` (not `onViewportChange` to avoid frame-by-frame I/O thrashing).
  - Viewport bleed prevention: Triple-lock mechanism with `<Canvas key={workflow.id} workflowId={workflow.id} />`, `defaultViewport={saved || undefined}`, `fitView={!saved}`, and defensive sync ref in `FlowCanvas`.
- **Unexplored areas**: None for M2 lifecycle. All integration surfaces mapped.

## Key Decisions Made
- Confirmed that keeping state in `App.tsx` and passing `workflowId` to `Canvas` avoids architectural disruption.
- Verified that `key={workflow.id}` on `<Canvas>` provides 100% isolation across workflow switches.

## Artifact Index
- DISPATCH.md — Task assignment and incoming messages
- BRIEFING.md — Persistent working memory and state
- progress.md — Liveness heartbeat
- app_lifecycle_report.md — Comprehensive lifecycle & integration blueprint
- handoff.md — 5-component formal handoff report
