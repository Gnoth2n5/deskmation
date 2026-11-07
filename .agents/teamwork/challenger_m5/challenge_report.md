# M5 Tier 5 challenge

Decision: **APPROVE**. All 34 production Chromium cases and 18 production-helper Tier 5 checks pass. No challenge blocker remains. The separate Button DOM fixture also passes.

Scope: `PROJECT.md` F5.2 and the full accepted UI plan. This approves the challenger scope. Root owns the final M5 gate. The worker owns real Go, SQLite, and native Windows evidence.

## Final checks

| Check | Result | Evidence |
| --- | --- | --- |
| Production Chromium matrix | 34/34 pass; zero page errors | [Results](browser_results.json); `/tmp/deskmation-m5-browser-final.log` |
| Previously blocked pointer and live workflow cases | 9/9 pass | `/tmp/deskmation-m5-overlap-retest.log` |
| Production-helper Tier 5 checks | 18/18 pass | `src/__tests__/e2e/tier5-adversarial.test.ts`; `/tmp/deskmation-m5-tier5.log` |
| Button DOM fixture | 1/1 pass | `/tmp/deskmation-m5-button-fixture.log` |
| Owning-package unit checks | 150/150 pass | Worker log `/tmp/deskmation-m5-unit.log` |
| Existing simulated contracts | 285/285 pass | Worker log `/tmp/deskmation-m5-contract.log` |
| Changed test formatting | Pass | `/tmp/deskmation-m5-tier5-format.log` |
| Python syntax and diff whitespace | Pass | `python3 -m py_compile`; `git diff --check` |

All 34 production cases used `/assets/index-DC4U8pIO.js`. Each case mounted a fresh isolated Chromium context. The checks use real React, React Flow, pointer and keyboard events, computed styles, native DataTransfer, and JSON downloads. Wails methods use test-owned fixtures. They do not prove real backend behavior.

The helper suite calls the production parser, serializer, ID generator, placement helper, and viewport store. It does not assert local copies of these functions. The 285 existing cases use simulated contracts. They are not browser E2E evidence.

The Button fixture imports the real component through Vite development. It checks all variants and sizes. It also checks native form events, props, refs, focus, disabled controls, and loading controls. Its evidence remains separate from the production preview. The component did not change during the final placement fix.

## Accepted feature coverage

| Features | Actual evidence | Result |
| --- | --- | --- |
| F0.1–F0.3, F0.5 | Production import/serialize pipelines; four identity sets; sparse typed outputs; distinct target indices; edge ID collisions; repeated JSON cycles | Pass |
| F0.4 | Mounted IF and Switch handles, output IDs, and labels in `catalog_handles_and_arrows`; live output round trips in `diverse_roundtrips` | Pass |
| F1.1, F1.6, F1.7 | Real dock layout, collapse width, Details cleanup, Controls and MiniMap bounds; no provider or page errors | Pass |
| F1.2, F1.3 | Name/description/type search, counts, loading/empty views, initial focus, arrows, Enter, two-stage Escape | Pass |
| F1.4 | Pan/reopen click placement; rendered card separation; repeated IDs above MAX_SAFE_INTEGER; finite large-coordinate fallback; 101 occupied positions | Pass |
| F1.5 | Three projected drop points after zoom/pan; invalid/outside/loading drops; real catalog mouse drag and native DataTransfer | Pass |
| F1.8 | Pending source deletion, Escape/collapse cancellation, input-handle boundary, output connect-to-create | Pass |
| F2.1–F2.3 | Clamped fit; viewport pan/reopen; workflow isolation; denied/quota preference fallback; Fit View after multi-delete | Pass |
| F2.4 | Pointer edge selection/Delete/reconnect; node Delete; Ctrl multi-selection/Backspace; incident edge cleanup; Details cleanup | Pass |
| F3.1–F3.3 | Header layouts and menu keys; Dashboard credentials/settings; workflow/global scope; global pending autostart actions | Pass |
| F3.4, F3.5 | Invalid imports preserve live work; diverse repeated round trips; live Export/Duplicate; pending Save and file reads preserve later edits and workflows | Pass |
| F4.1, F4.2 | Real Button DOM fixture; production caller dimensions, focus, labels, pending saves, credential failure/retry, and semantic variants | Pass |
| F4.3 | Wheel, PageDown, ArrowDown in all 13 distinct scoped regions; ArrowRight in three JSON regions; final rows and unchanged canvas/dock geometry | Pass |
| F5.1 | Existing Tiers 1–4 retained and labeled as simulated contracts; production runtime evidence supplements them | Pass |
| F5.2 | Actual Tier 5 helper checks and the final production browser matrix pass | Pass in challenger scope |

## Confirmed fixes

Root fixed the large-pan click position, selected-node Details cleanup, deleted pending source, collapsed pending catalog, unloaded descriptor drop, numeric ID boundary, and placement beyond 100 occupied positions. The input-handle boundary and large-coordinate fallback also pass.

The final placement fix checks measured card bounds and keeps a gap. Four successive catalog clicks no longer cover existing or newly added cards. The real pointer interaction with the existing node `b` succeeds. All eight live workflow fixtures that were blocked by overlap now pass. No forced clicks or weaker assertions were used.

The final full matrix ran after the focused retest. Its results contain no stale failed cases from the earlier candidate.

## Harness corrections

The reusable scroll helper waits for observed native keyboard movement. It resets scroll animations between checks. It retains movement, focus, scope, and geometry assertions. The final run measures all 13 scroll regions and three horizontal JSON regions.

The old Phase 2 fixture expected a Cancel button after it deleted the selected node. The current fixture requires Catalog after deletion. This matches the accepted Details cleanup behavior.

Playwright object transport dropped the `__proto__` key in a special-ID payload comparison. JSON strings and `Object.hasOwn` confirmed that production retained the key. The corrected fixture reads serialized JSON. No production fix was needed. Evidence: `/tmp/deskmation-m5-serialization-debug.log`.

## Reuse and limits

Start the preview with `pnpm --config.verifyDepsBeforeRun=false --dir deskmation/frontend exec vite preview --host 127.0.0.1 --port 5195 --strictPort`. Run `python3 .agents/teamwork/challenger_m5/browser_smoke.py`. Select cases with `DESKMATION_TEST_CASE`. Run the Button fixture on a Vite development server with `DESKMATION_BUTTON_FIXTURE=1`.

Run Tier 5 helpers with `pnpm --config.verifyDepsBeforeRun=false --dir deskmation/frontend exec vitest run src/__tests__/e2e/tier5-adversarial.test.ts --maxWorkers=1`.

This challenge did not change production source, install dependencies, install system packages, spawn agents, or commit. Screenshots and complete logs remain under `/tmp`. Its test server is stopped. Real backend and native Windows checks are documented in the [worker handoff](../worker_m5/handoff.md). OS-specific scrollbar rendering and full monorepo lint, typechecks, and suites remain outside this challenge.
