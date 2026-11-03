## 2026-11-03T07:44:11Z

You are spec_miner_survey, a teamwork_spec_miner subagent.
Your working directory is: /home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/spec_miner_survey/
Your parent is orchestrator (conv ID: 2dfca92d-3efb-4ac0-bbb4-d944b535830c).

MANDATORY FIRST STEP: Read the original user request at:
/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/ORIGINAL_REQUEST.md

Also read the reference plan specification:
/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/artifact/ke-hoach-toi-uu-ui-ux.md

Your task:
Mine and extract an exhaustive, structured specification from the plan artifact and the original request.
Specifically:
1. Enumerate all features across Phase 0 to Phase 4, with IDs (e.g. F0.1, F0.2, F1.1...), clear descriptions, assigned phase/milestone, and source section.
2. Detail all explicit constraints, architectural invariants, and out-of-scope boundaries (e.g. no changes to execution engine, no new integrations, no i18n system changes, Wails compatibility).
3. Detail acceptance criteria and verification requirements for every feature and phase.
4. Detail the required test matrix and edge cases (Switch handles 0-4, IF 0-1, empty handles, drag coordinates screenToFlowPosition, zoom boundaries minZoom 0.2 / maxZoom 0.9, restore viewport by workflow ID, etc.).
5. Produce a comprehensive report and write it to:
/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/spec_miner_survey/spec_report.md
and write a standard handoff to:
/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/spec_miner_survey/handoff.md

When complete, notify orchestrator via send_message with your key findings and report paths.
