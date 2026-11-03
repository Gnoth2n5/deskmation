# Dispatch for Phase 0 Sub-Orchestrator: Workflow Data Preservation

## Mission
Orchestrate the full implementation and verification of Milestone 0 (Phase 0: Workflow Data Preservation) for Deskmation UI/UX optimization.

## Inputs
- Scope & Contracts: `/home/v25050017/project/other/n8napp/n8n-app-desktop/PROJECT.md`
- Original User Request: `/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/ORIGINAL_REQUEST.md`
- Reference Plan: `/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/artifact/ke-hoach-toi-uu-ui-ux.md`
- Survey Architecture Report: `/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/explorer_survey_1/architecture_report.md`
- Survey Infrastructure Report: `/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/explorer_survey_2/infra_report.md`

## Scope (Milestone 0: Phase 0)
- F0.1: Output Index Parser `getOutputIndex` in `src/editor/connectionUtils.ts` (extract integer index 0, 1, 2, 3, 4... default 0 for invalid/empty).
- F0.2: Accurate Edge Serialization preserving intermediate empty slots and output indices >= 2 in `App.tsx` / `connectionUtils.ts`.
- F0.3: Connection Deserialization reconstructing React Flow edges with deterministic `sourceHandle` (`output-${index}`).
- F0.4: Dynamic CustomNode Output Handles in `CustomNode.tsx` using `descriptor.outputs` instead of hardcoded IF/Switch logic.
- F0.5: Vitest setup in `deskmation/frontend` and automated round-trip unit tests verifying Switch (ports 0, 1, 2, 3, 4) and IF (ports 0, 1).

## Constraints & Acceptance Criteria
- Commands to verify:
  - `pnpm --dir deskmation/frontend build` (must pass clean)
  - `pnpm --dir deskmation/frontend exec vitest run` (all tests pass)
- No changes to Go backend execution engine or node execution schemas.
- Complete iteration loop (Explorer -> Worker -> Reviewer -> Challenger -> Auditor) with GATE_STATUS.md.
