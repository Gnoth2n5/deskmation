# Phase 4 independent browser challenge

Gate: PASS. All 8 browser cases pass. No unresolved Phase 4 blocker remains. Each case used a fresh Chromium context and fake Wails storage. No case used real workflows or credentials.

Scope: `PROJECT.md` F4.1–F4.3 and Phase 4 of `.agents/artifact/ke-hoach-toi-uu-ui-ux.md`. This report does not complete M5.

## Browser evidence

| Case | Result | Evidence |
| --- | --- | --- |
| `button_contract` | PASS | All 4 variants and 3 sizes render from the actual Button source. Small and icon controls are 32 px high. Medium controls are 36 px high. Horizontal padding is 12, 0, and 16 px respectively. All variants use the computed indigo focus color. Disabled and loading controls have 0.5 opacity. Loading exposes `aria-busy` and prevents clicks and form submission. Native type, name, value, title, and HTML button ref work. A loading icon stays within its 32 px control. |
| `header_layout_menu` | PASS | Header, menu, and all dock modes retain shared height, padding, and focus styles. A 300-character name stays within 800, 1024, and 1440 px windows. Menu selection, Escape, outside click, Home, End, arrows, native Tab, and focus return work. Rename focuses and selects the name. Canvas controls and minimap stay outside the dock. |
| `dashboard_actions` | PASS | Navigation works for Workflows, Executions, Credentials, and Settings. Workflow export, duplicate, activation, delete, and create use the fake backend. All 376 controls in the dense Dashboard fixture use shared heights and padding. Icon controls have labels. Primary and destructive actions use the expected semantic variants. |
| `credentials_actions` | PASS | Modal create, cancel, edit, save, delete, and close work. Pending Save is disabled and busy. Name, type, property inputs, Back, Cancel, and Close are disabled during persistence. Native clicks cannot dismiss the pending editor. A second Save click does not add a backend call. Success retains the token. Failure retains the payload, restores inputs and dismissal controls, shows no false success, and permits retry. |
| `dense_scrolling` | PASS | All 12 requested scroll regions support wheel, PageDown, and arrows. JSON also supports horizontal keyboard scrolling. The final workflow, execution, and catalog rows are reachable. Scoped styles leave the canvas and body scrollbar width at `auto`. Scrolling does not change canvas transforms or dock dimensions. Both credential list and form states pass. Both execution modal close controls work. |
| `save_and_live_data` | PASS | The actual Header blocks pending Save clicks and exposes busy state. Save, duplicate, and import failure preserve the live draft and never show Saved. Applied parameters remain in the live export. Edits made during pending persistence remain in the editor. |
| `execution_toggle` | PASS | Active persists live data and blocks overlapping Save, Import, and Duplicate. Test sends the live workflow. Stop cancels it. Success and failure restore Test. |
| `phase2_regression` | PASS | Fit, pan, viewport restore, dock collapse, Delete cleanup, and connect-to-create still work. |

Every case reports zero page errors. Expected confirmation dialogs and mocked storage errors are recorded in `browser_results.json`.

## Scroll measurements

The fixture has 73 workflows, 84 catalog entries, 31 executions, tall parameters, 80 log lines, and large JSON packets. The outer Node output check uses a 450 px window height to force overflow. Other checks use 900 px.

| Region | Visible / total height | Wheel / PageDown / arrow movement |
| --- | --- | --- |
| Workflow list | 900 / 6237 | 400 / 787 / 40 |
| Node catalog list | 720 / 7757 | 400 / 630 / 1075 |
| Node parameters | 689 / 2226 | 400 / 602 / 40 |
| Execution output JSON | 190 / 80952 | 400 / 166 / 40 |
| Node output | 300 / 468 | 168 / 168 / 40 |
| Node execution logs | 142 / 1509 | 400 / 124 / 40 |
| Node output JSON | 158 / 7997 | 400 / 138 / 40 |
| Credential list | 900 / 1857 | 400 / 787 / 40 |
| Credential details, list | 692 / 1660 | 400 / 605 / 40 |
| Credential details, form | 692 / 1983 | 400 / 605 / 37 |
| Execution list | 900 / 2024 | 400 / 787 / 40 |
| Execution details | 641 / 1860 | 400 / 560 / 40 |
| Execution node output JSON | 158 / 8996 | 400 / 138 / 40 |

Catalog arrows move the active catalog item and scroll it into view. The test uses 18 ArrowDown presses for this region. Other regions use one press. Wheel checks target panel padding so a nested scroller cannot consume the outer panel event.

## Findings resolved during this challenge

1. The dense workflow wrapper shrank and clipped later rows. The outer region had equal visible and total height. The worker added `shrink-0` to the workflow and execution wrappers. Both final rows are now reachable.
2. Credential Save remained enabled during pending persistence. The root authorized the worker to add the saving flag, guard, and `finally` reset. The same flag disables editing and dismissal controls. A final single-case retest confirms one pending call, busy state, retained payload, and full control recovery after failure.
3. The reviewer identified loading icon overflow. The worker replaced the icon child while loading. The browser contract confirms fixed dimensions and contained icon bounds.

Early harness failures came from the React module export shape, the existing new-workflow default, dense fixture comparisons, and the Output Data label. These were corrected in the harness. An immediate focus sample read the transition's starting color. The final check waits for the transition and compares the CSS token. Native Tab correctly closed the menu before one focus sample. The helper now uses a harmless arrow key to set keyboard focus mode.

## Reuse and limits

The reusable script imports the Phase 3 helpers. It uses Python Playwright and cached Chromium 1232. It mounts the actual Button module for the native contract. It tests the actual application screens for migrated callers. It does not use the old simulated E2E constants as evidence.

Start a test-owned server with:

```sh
pnpm --config.verifyDepsBeforeRun=false --dir deskmation/frontend exec vite --host 127.0.0.1 --port 5194 --strictPort
```

Run all cases, or select affected cases:

```sh
python3 .agents/teamwork/challenger_m4/browser_smoke.py
DESKMATION_TEST_CASE=credentials_actions python3 .agents/teamwork/challenger_m4/browser_smoke.py
```

Results are in `browser_results.json`. Screenshots are only in `/tmp/deskmation-phase4-browser`. The test-owned server was stopped before handoff. `git diff --check` passed.

Unit checks and frontend/Wails builds belong to the worker. This challenge did not repeat them. It did not check a native Wails window, physical devices, or OS-specific scrollbar rendering. No auto-hide behavior is claimed. M5 hardening remains outside this gate.
