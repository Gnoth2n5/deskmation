# Progress

## 2026-11-22

- Read the project instructions and review skills.
- Read the existing planning files. They describe a completed earlier task.
- Created a separate plan for this review.
- Traced NodeEditor, RightDock, PropertyPanel, DynamicForm, ExpressionField, and DataPane.
- Asked for a node example. The default review covers HTTP Request, Edit Fields, and Code.
- Rendered HTTP Request, Webhook, Set Fields, and Code with Chromium.
- Saved screenshots and measurements. Confirmed the Webhook grid issue.
- Checked the backend test route. It differs from the URL shown in the node editor.
- Traced n8n input mapping, assignment controls, HTTP parameter groups, and the code editor.
- Checked validation feedback and Form Trigger geometry in the browser.
- Ran the focused frontend tests with one worker. All 7 tests passed.
- Wrote review.md with nine findings, source links, screenshots, and limits.
- The user asked to fix the findings. The scope now includes product changes.
- Read all form and validation callers. Existing credential validation must keep its string error contract.
- Checked the shared utility packages. No existing UI field-tree helper was found.
- CodeMirror is installed in the workspace catalog. Use its existing packages for the Code editor.
- Fixed the five-child trigger grid and added separate Webhook test and production URLs.
- Added inline validation and focus for the first invalid field.
- Put HTTP Method and URL first. Added one authentication selector and optional parameter groups.
- Preserved existing credential combinations and hidden parameters during unrelated edits.
- Added shared key-value expressions, nested field paths, schema insertion, and drag mapping.
- Added a lazy CodeMirror editor with completion, line numbers, history, and expansion.
- Made typed assignments the primary Set Fields form. Kept the old fields in Additional fields.
- Kept row state with its row during deletion and reordering. Added a regression test.
- Final frontend checks passed: 7 files, 21 tests.
- HTTP Request backend tests passed.
- Browser checks passed. They include drag mapping, clipboard feedback, completion, and Code undo.
- The Vite build passed. The main chunk still has the existing size warning. The Code editor loads in a separate chunk.
- Source formatting and focused Biome checks passed. The generated catalog check passed.
- Full repository lint, type checks, and native Wails tests remain outside these focused checks.

## Frontend build fix

- The user reported TypeScript errors in both new regression test files.
- The earlier Vite-only build did not run the TypeScript step in the package build script.
- Used the production isNodeDescriptor guard for both test catalogs.
- Kept properties optional. Used an empty array when a descriptor has no properties.
- Ran pnpm --dir deskmation/frontend build. Both tsc and Vite passed.
- Ran the two regression test files. All 8 tests passed.
- Source formatting, focused lint, and git diff --check passed.
- The build retains its existing chunk size warning. Native Wails build was not run.

## Control design review

- Read n8n ParameterOptions, SegmentControl, InputLabel, and the local UI rules.
- Verified the target size criteria against official W3C pages.
- Measured Fixed/Expression in Chromium. The current targets are 32 px high.
- Reproduced a 156 px selector in an 84 px value column.
- Checked mode focus, completion scrolling, Code label focus, and Output Schema actions.
- Wrote control-review/review.md with source links, measurements, and a screenshot.
- Product code was not changed. Native Wails and screen readers were not checked.
- The user asked to fix the six control findings.
- The scope reaches ExpressionField, FixedCollection, DynamicForm labels, DataPane, CSS, schema copy, generated catalogs, and focused tests.
- Attached a two-option selector to the input border. Each option has a 24 px target height.
- Added radio group keyboard navigation and pointer focus for mode changes.
- Used a responsive grid for Name and Value. Narrow rows stack without changing their saved values or keys.
- Scrolled the active completion into view. Connected the Code label to its editor focus.
- Rendered Output Schema paths as read-only code. Input mapping actions remain available.
- Shortened the HTTP and Set Fields labels and placeholders. Regenerated the catalogs.
- Final checks passed: 7 frontend files, 24 tests, and the full tsc and Vite build.
- Chromium checks passed for wide panes, narrow Parameters panes, and a 960 by 600 window.
- Source formatting, focused lint, catalog freshness, and git diff --check passed.
- Native Wails rendering and screen readers remain unchecked. The build retains its existing chunk size warning.
