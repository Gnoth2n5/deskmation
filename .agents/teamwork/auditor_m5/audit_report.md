# M5 integrity and completion audit

Integrity: CLEAN.
M5 decision: APPROVE for F5.2 and the final accepted UI matrix.
No unresolved M5 blocker remains. Root owns the final gate update.

What this change does: M5 fixes the reproduced placement, ID, selection, and pending connection failures. It adds production-helper, browser, real backend, and native verification evidence for the accepted scope.

## Scope and integrity

I read root AGENTS.md, PROJECT.md, the UI plan, the gate candidate, TEST_INFRA.md, TEST_READY.md, and the final worker, reviewer, and challenger reports. I reviewed the complete product diff from `ad738cc4` to the frozen working tree. This includes the partial M5 commit at `10301bd4`.

- Production changes stay in App, Canvas, and nodePlacement. No production Go source, execution engine, schema, integration, dependency, i18n system, or Wails configuration changed.
- Placement uses the current viewport and measured card rectangles. Exact integer arithmetic keeps large suffixes unique. Deletion and dock transitions clear stale selection and pending creation. Canvas rejects input-origin creation and unknown drops.
- Existing contract files remain intact. Changed coordinate fixtures require actual card separation. The new 420-by-140 card case checks the production helper. Browser regressions retain real pointer and keyboard assertions.
- The final documents distinguish simulated contracts, helper and callback tests, mocked browser checks, real backend checks, and native checks. They claim no code coverage percentage.
- The reported horizontal JSON count was corrected from four to three. The underlying browser assertions did not change.
- The final independent source review and challenge both approve. Earlier Phase 0 through Phase 4 gates remain recorded.

## Verified evidence

| Evidence | Result and meaning |
| --- | --- |
| Frontend logs | 150 unit tests, 285 historical simulated contract cases, and 18 production-helper Tier 5 cases passed. |
| Final production browser log and JSON | All 34 cases passed on `index-DC4U8pIO.js`. The results exactly match the final log. Every case has zero page errors. |
| Button fixture | One passing development DOM fixture remains separate from the production browser cases. |
| Scroll evidence | All 13 distinct regions have wheel, PageDown, and ArrowDown movement. Three JSON regions have ArrowRight movement. |
| Real Go logs | 14 storage, vault, IF, and Switch cases; 18 local core, expression, Set, and Code cases; and 8 real App cases passed. Each recorded leaf case has a passing result. |
| Builds | The frontend production build and unmodified Wails Windows build passed. The separate native verification build produced its executable. |
| Native records | Initial and process-restart phases passed in WebView2 `156.0.4314.58` with the real Wails bridge, frozen DC4 asset, zero page errors, and zero alerts. |
| Independent checks | Source and binary SHA-256 manifests match. Both executables contain the exact frozen JavaScript asset. Diff whitespace passed. |

The real App tests save and reopen every IF and Switch port before execution. They verify the selected target, persisted history, workflow deletion, encrypted credential persistence, decryption after reopen, and credential deletion.

The native script checks all nine connections, node positions, and parameters after Save and reopen. The retained private SQLite database contains only the default workflow, zero credentials, and two successful execution records. The branch record reaches only `target-2`. The fake credential value is absent from the database bytes.

The private profile is `/mnt/c/Users/V25050017/AppData/Local/Temp/deskmation-m5-3840552f-38f6-4b43-84da-43b0a679a8cf`. Its write marker, vault key, initial record, restart record, and database exist. Launch scripts set all profile and temporary paths before starting the owned process. A read-only Windows check found zero owned native processes and zero listeners on CDP port 9227. Only the final owned profile remains.

The release executable is `/tmp/deskmation-m5-build/deskmation.exe`. Its SHA-256 is `dd127700577795386ba0be1ee950ae8d547b8350b38358b30e4244cac07dc8d1`. The separate instrumented executable and both manifests are identified in the [worker handoff](../worker_m5/handoff.md).

Final reports: [source review](../reviewer_m5/review_report.md), [challenge](../challenger_m5/challenge_report.md), and [verification results](../../../TEST_READY.md). The [test infrastructure](../../../TEST_INFRA.md) maps all accepted feature groups to their evidence.

## Limits

I did not rerun suites or builds. I verified their logs, assertions, artifacts, hashes, database evidence, and cleanup. I wrote only this report.

Native verification uses temporary profile, lock, and debugging changes. It skips background trigger startup. The exact unmodified release executable was compiled and hashed; its default-profile GUI was not launched. The browser matrix uses a mocked Wails backend.

External integrations, autostart, background services, full lifecycle tests, physical devices, and OS-specific scrollbars remain unverified. Concurrent read probes during writes returned `SQLITE_BUSY`; completed UI flows passed. Broad concurrency stress did not run. Linux native UI lacked GTK and WebKit development packages. Legacy formatting and absent effective Deskmation lint remain disclosed. Full monorepo checks remain for CI.
