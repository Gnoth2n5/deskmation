# Phase 4 source review

Decision: APPROVE. No unresolved Phase 4 blocker remains.

Scope: `PROJECT.md` F4.1–F4.3 and Phase 4 of the UI plan. This review does not complete M5.

## Source evidence

- All 12 caller files use the shared Button. This includes Header actions, menu items, and the Active switch; Dashboard navigation and workflow actions; PropertyPanel tabs and footer; both modal action groups; FixedCollection; RightDock; catalog actions; and the execution output close control. The execution modal lives in `dashboard/ExecutionsTab.tsx`.
- A source search found no remaining native action buttons outside `ui/Button.tsx`. Draggable catalog cards and React Flow library Controls remain intentional exceptions.
- The Button has four variants and three sizes. It passes native events, roles, attributes, and the React 19 ref to the HTML button. It defaults to `type="button"`. Loading sets native disabled and `aria-busy`. The loading icon replaces the existing icon within the fixed hit area.
- Callers no longer override shared action height, padding, focus, or disabled colors. Save and Apply use primary. Close and Cancel use neutral variants. Stop, Delete, Clear, and Quit use danger. No node category variant was added.
- Header save guards, revision checks, timer cleanup, menu refs, and keyboard handlers remain intact. The credential Save change adds one saving flag, a guard, and a `finally` reset. The same flag disables dismissal and editing controls. Payload, persistence calls, and success and error callbacks remain unchanged.
- Scrollbar selectors only target `.custom-scrollbar`. They do not change overflow, layout, or opacity. Scroll regions have labels and keyboard focus. The workflow and execution wrappers use `shrink-0` so later rows remain reachable. Canvas layout, zoom, dock dimensions, and library controls are unchanged.
- The production diff adds no dependencies, backend changes, schema changes, Wails configuration, new `any` types, or type casts.

## Verification evidence

I read the final source diff and focused checks. I ran `git diff --check`, which passed. The worker reports 149 unit tests, 285 simulated contract cases, and 40 focused Phase 4 checks passed.

The [final browser report](../challenger_m4/challenge_report.md) and results show all eight real Chromium cases passed with zero page errors. Actual controls have 32 px small and icon heights and 36 px medium heights. All variants use the settled indigo focus color. Native ref, events, form type, loading, and disabled behavior pass.

Twelve distinct scroll regions pass wheel, PageDown, and arrow checks. Final workflow, execution, and catalog rows are reachable. Nested JSON scrolls horizontally. Scroll actions do not change Canvas transforms or dock geometry. The final credential retest confirms disabled inputs and dismissal controls during Save, one pending backend call, payload retention on failure, control recovery, and retry.

## Limits

I did not edit source or tests. I did not repeat the worker's suites or the independent browser run. Builds remain with the worker. Full monorepo checks remain for CI.

Browser evidence uses test-owned Wails mocks. Native Windows WebView2, real database and execution integration, physical devices, and OS-specific scrollbar rendering were not checked. No scrollbar auto-hide behavior is claimed. The Application settings region was reviewed in source; it was not part of the dense scroll browser fixture.
