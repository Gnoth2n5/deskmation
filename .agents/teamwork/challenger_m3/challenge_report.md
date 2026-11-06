# Phase 3 browser challenge

Verdict: **APPROVE**. The final results contain 10 passed cases and 18 grouped checks. Chromium reported no page errors. All tests used the actual React UI.

The test used headless Chromium at `/home/v25050017/.cache/ms-playwright/chromium-1232/chrome-linux64/chrome`. Python Playwright opened a fresh browser context for each case. A Wails mock supplied test-owned workflows and descriptors. Each context had isolated local storage. The test did not access real workflow data, credentials, or the application database.

| Scope | Result |
| --- | --- |
| F3.1 Header | Back, name, Active, Save, Test/Stop, and the workflow menu remained available. A 300-character name caused no Header overflow at widths of 800, 1024, and 1440 pixels. |
| F3.2 Menu | Import, Export, Rename, and Duplicate worked. Selection, Escape, and outside click closed the menu. Arrow keys, Home, and End moved focus. Escape returned focus to the trigger. Rename focused and selected the name. |
| F3.3 Global settings | Dashboard Credentials and Settings opened. The Header and workflow menu had no global settings actions. |
| F3.4 Invalid import | Twenty malformed files produced feedback. They covered empty text, invalid JSON, invalid nodes, positions, parameters, versions, active state, nested connection slots, indices, missing node references, and duplicate node IDs. All preserved the dirty canvas and backend data. They made no save calls. |
| F3.4 Valid import | New-ID imports saved the current live draft and opened the imported workflow. ID collisions received a fresh ID. Existing workflows remained available. An empty workflow received metadata defaults and rendered correctly. |
| F3.4 Failure and delayed read | Save, Duplicate, and same-ID Import failures preserved work. Save did not show Saved after failure. Edits made during a pending Save remained live and did not show Saved. Edits made during delayed File.text were saved as the latest draft before import opened. |
| F3.5 Live export | Actual JSON downloads included the current name, added nodes, dragged positions, applied parameters, settings, and connections. Export made no save calls. Switch outputs 0–4 and IF outputs 0–1 matched the input graph exactly. |
| Connection boundaries | `__proto__`, `constructor`, and `toString` node IDs survived import, export, Save, and reopen. Sparse output 4, source connection types, target connection types, and target indices also survived. |
| Execution and pending writes | Active saved the live workflow. A delayed Active save disabled overlapping Save, Import, and Duplicate actions. Test sent the live workflow. Stop called cancellation. Success and execution failure restored Test. |
| File boundaries | File chooser cancellation preserved state. File.text read failure produced feedback and preserved work. |
| Phase 2 regression | Initial fit stayed within 0.2–0.9. Pan restored after reopening. Dock collapse changed the canvas width. Delete removed a node and incident edges. Connect-to-create added a node and edge. |

One full candidate run passed nine cases. A later stable-source run passed all Phase 3 cases. Its immediate connect-to-create assertion ran before React rendered the node and edge. The failure screenshot showed the expected result. The harness now waits for that DOM update. The focused Phase 2 rerun passed. After the worker fixed the delayed-read callback, the focused delayed-read case also passed.

Evidence:

- [Reusable browser script](browser_smoke.py).
- [Final per-case results](browser_results.json).
- Screenshots: `/tmp/deskmation-phase3-browser/header-800.png`, `header-1024.png`, and `header-1440.png`. The 800-pixel screenshot was also inspected visually.
- Full run: `python3 .agents/teamwork/challenger_m3/browser_smoke.py`.
- Focused reruns: set `DESKMATION_TEST_CASE` to `phase2_regression` or `delayed_file_read` before running the same script.
- Test server: `pnpm --config.verifyDepsBeforeRun=false --dir deskmation/frontend exec vite --host 127.0.0.1 --port 5193 --strictPort`. The test server was stopped after verification.

No product source files or dependencies were changed by this challenge. Native Windows WebView2, real SQLite persistence, real execution integrations, and a full accessibility audit were not tested. The browser results cover the UI with a fake Wails backend. Build and unit-test results belong to the worker report.
