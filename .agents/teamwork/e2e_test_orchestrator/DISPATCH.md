# Dispatch for E2E Testing Track Orchestrator

## Mission
Design and implement a comprehensive, requirement-driven, opaque-box E2E test suite for the Deskmation UI/UX optimization (Phases 0 to 4) following the Project Pattern dual-track methodology.

## Inputs
- Scope & Requirements: `/home/v25050017/project/other/n8napp/n8n-app-desktop/PROJECT.md`
- Original User Request: `/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/ORIGINAL_REQUEST.md`
- Reference Plan: `/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/artifact/ke-hoach-toi-uu-ui-ux.md`
- Specification Report: `/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/spec_miner_survey/spec_report.md`

## Responsibilities
1. Create `TEST_INFRA.md` at project root covering test philosophy, feature inventory coverage matrix, test runner architecture, and tier thresholds.
2. Build opaque-box test cases across 4 tiers:
   - Tier 1: Feature Coverage (>=5 test cases per feature for isolated happy paths)
   - Tier 2: Boundary & Corner Cases (>=5 per feature covering empty, max, limits, malformed inputs)
   - Tier 3: Cross-Feature Interactions (pairwise combinations, e.g. Switch with 5 ports + rapid click placement + drag-and-drop)
   - Tier 4: Real-World Application Workloads (realistic multi-node automation workflows)
3. Ensure test verification commands can run via `pnpm --dir deskmation/frontend exec vitest run` or equivalent runner script.
4. Publish `TEST_READY.md` at project root when complete.
