# Deskmation repair and optimization plan

Date: November 7, 2026

Baseline: `384b0dffd712f6691eafb9025f0bb16bf611e8d9`

Delivery status: Stages 0 through 4 have passed source and automated checks. Stage 5 has partial platform coverage. The user authorized the plan on November 7, 2026. Verification continued on November 9, 2026.

## Goal

Make Deskmation easier to build and debug workflows with. Use English throughout the product. Give branches clear labels and usable connection controls. Use compact square nodes. Show input, configuration, and output together. Add useful features missing from the 28 registered nodes.

The user confirmed English as the first global language. [findings.md](findings.md) contains all 28 node comparisons, source references, proposed additions, and acceptance checks.

## Recommended result

| Area | Target behavior |
| --- | --- |
| Language | All built-in labels, node help, field descriptions, placeholders, errors, and examples use US English. Shared translation data controls UI text. User data keeps its original language. |
| Node body | A square with a large icon. Put the name below the square. Keep status and trigger markers outside the icon. The name helps identify several nodes with the same icon. |
| Branches | A readable label, short connector line, and add button for each unused output. Larger hit areas make dragging easier. Show item counts after execution. |
| Node editor | Input on the left, Parameters/Settings in the center, and Output on the right. Keep all three visible on wider desktop screens. |
| Node execution | Execute step tests the selected node with its current configuration and valid input. Run previous nodes supplies missing input. Downstream nodes do not run during a step test. |
| Node features | Repair features that handlers support but forms cannot configure. Add useful missing features after the shared editor works. |

Use the checked-out n8n source as a behavior reference. Keep React, React Flow, Go, and Wails. Reuse Deskmation's Button and form components. The n8n design system and i18n runtime use Vue. Share translation data without loading Vue into React.

## Scope and compatibility

- Preserve node IDs, type strings, names, credential references, unknown saved parameters, positions, connection types, and target indexes.
- Keep Set Fields registered as `deskmation.set`. Fix its icon lookup instead of renaming saved nodes.
- Keep the existing connection serializer. It already preserves output indexes and target metadata.
- Keep browser development catalog data consistent with the desktop registry.
- Keep credentials and application settings in the Dashboard. Node configuration selects or creates a credential without duplicating global settings.
- Keep the catalog dock for adding nodes. Replace its narrow details mode with the three-pane editor.
- Preserve earlier artifacts and root planning files. This plan supersedes their node-card and node-details recommendations.
- Do not infer full n8n workflow import compatibility from the similar JSON shape. Node types and parameter schemas differ.

## Research phases

### Phase 1: Inspect the current application

Status: complete

Reviewed all registered node implementations and schemas. Reviewed canvas, forms, credentials, execution, triggers, storage, and existing test coverage.

### Phase 2: Compare all nodes with n8n

Status: complete

Compared the local n8n node schemas and editor patterns. Official documentation access failed. The comparison covers this checkout, not the latest published release.

### Phase 3: Write the implementation plan

Status: complete

Defined delivery order, contracts, node additions, migration rules, and acceptance checks.

### Phase 4: Verify the documents

Status: complete

Verified all 28 audit rows, 94 local links, Markdown structure, and whitespace. Reviewed the final documents. This document-only task did not need application tests.

## Delivery order

The boxes below track implementation. Separate native platform checks from source and automated checks.

## Implementation progress

| Stage | Status |
| --- | --- |
| 0. Correctness and forms | complete |
| 1. Global English | complete |
| 2. Canvas | complete |
| 3A. Execution data and step API | complete |
| 3B. Three-pane editor | complete |
| 4. Useful node features | complete |
| 5. Performance and desktop checks | in_progress |

```mermaid
flowchart LR
    A[Stage 0: Correctness and forms] --> C[Stage 2: Canvas]
    B[Stage 1: Global English] --> C
    A --> D[Stage 3A: Execution data and step API]
    D --> E[Stage 3B: Three-pane editor]
    C --> E
    B --> E
    E --> F[Stage 4: Node features]
    F --> G[Stage 5: Performance and desktop checks]
```

Stages 0 and 1 can be separate changes. Each stage must pass its focused checks before dependent work begins. Keep engine changes, canvas redesign, and node additions in separate changes.

### Stage 0: Repair current behavior and complete forms

- [x] Add a failing regression test for each confirmed defect before its fix.
- [x] Index inbound and outbound connections once per execution. Use workflow node order and connection arrays to make input order deterministic.
- [x] Replace premature visited-set execution with a ready queue for the current DAG model. A shared child waits for reachable parents to finish or become inactive. Empty branches must not deadlock execution.
- [x] Pass the actual trigger node ID at execution entry. Background execution starts that trigger's reachable graph. Do not run unrelated roots with the same trigger payload.
- [x] Forward input through disabled ordinary nodes. Keep disabled triggers inactive. Reject unsupported cycles instead of starting the first node arbitrarily.
- [x] Add typed condition rows for IF and Filter, rule rows for Switch, and extraction rows for HTML Extract. Reuse the IF builder for Filter. Keep key/value collections for headers, queries, and Set Fields.
- [x] Extend property metadata only for these row shapes, secret inputs, JSON inputs, and validation. Resolve defaults before visibility checks. Honor show and hide. Apply defaults to new nodes without replacing saved values.
- [x] Add credential forms for postgresAuth, mysqlAuth, smtp, telegramApi, discordWebhook, and slackWebhook. Match existing handler keys. Verify that every supported credential type has a form. Allow credentials to replace redundant inline authentication fields.
- [x] Repair schedule presets, custom-cron selection, multiple trigger registration, and file-event burst handling.
- [x] Honor webhook responseCode and failed execution status. Make native notification results accurate.
- [x] Fix descending sort equality, spreadsheet write errors and column order, same-file copy handling, fractional date durations, and invalid-timezone handling.
- [x] Preserve binary metadata through transformations. Keep explicit source identity for reordered or filtered Code output instead of pairing files by output position.
- [x] Fail clearly on unreadable HTTP upload files. Apply pagination within each input item's worker. Preserve seekable retry bodies and result order.
- [x] Enforce SMTP cancellation and deadlines. Expose its existing BCC field.

Touch points: [engine.go](../../../deskmation/internal/core/engine.go), [manager.go](../../../deskmation/internal/trigger/manager.go), [app.go](../../../deskmation/app.go), [property.go](../../../deskmation/internal/model/property.go), [DynamicForm.tsx](../../../deskmation/frontend/src/components/DynamicForm.tsx), [FixedCollection.tsx](../../../deskmation/frontend/src/components/FixedCollection.tsx), [PropertyPanel.tsx](../../../deskmation/frontend/src/components/PropertyPanel.tsx), and the node files in the audit.

Acceptance: Long and short branches that join produce complete, ordered input. Inactive branches do not stall execution. Hidden backend features can be configured through the UI. All supported credentials can be created and selected. Saved workflows still load and run.

### Stage 1: Use English throughout the product

- [x] Set one product language policy: English. Do not add a language picker in this delivery.
- [x] Add a separate Deskmation English catalog to `packages/frontend/@n8n/i18n`. Expose a data-only entry for React. Keep n8n's existing keys unchanged.
- [x] Use a small typed lookup in React. Do not add a translation dependency for one locale.
- [x] Cover Dashboard tabs, Header, catalog, forms, row actions, editor, empty states, tooltips, accessible labels, and notifications.
- [x] Translate all 28 node descriptions, help, placeholders, option labels, and generated code examples. Use stable keys derived from node type and property name. Keep English Go descriptor fallbacks. Do not translate option values or parameter keys.
- [x] Translate backend errors and trigger notifications that reach users. Preserve user-written code, names, data, file content, responses, and provider error text.
- [x] Add a catalog coverage check. Scan product-owned copy for unintended Vietnamese. Do not scan user data as product copy.
- [x] Change Wails install/build/dev commands and development instructions to pnpm when updating tooling.

Touch points: [App.tsx](../../../deskmation/frontend/src/App.tsx), [components](../../../deskmation/frontend/src/components/), [node schemas](../../../deskmation/internal/nodes/), [app.go](../../../deskmation/app.go), [manager.go](../../../deskmation/internal/trigger/manager.go), [i18n package](../../../packages/frontend/@n8n/i18n/), [wails.json](../../../deskmation/wails.json), and [README.md](../../../deskmation/README.md).

Acceptance: Navigate every Dashboard tab and configure each node. All built-in content is English. Missing keys have a readable fallback and fail the coverage check. Vietnamese user data stays unchanged.

### Stage 2: Use square nodes and clear branch controls

- [x] Replace the rectangular body with a square icon body. Put the name below it. Show the full name on focus or hover when truncated.
- [x] Keep trigger, selection, disabled, success, error, and running indicators. Add Execute step and Open node actions on focus or hover.
- [x] Use descriptor icon names through a finite Lucide map. Keep an unknown-type fallback.
- [x] Give each output a label, connector line, and add button. Reuse connect-to-create and preserve its sourceHandle.
- [x] Keep `output-{index}` handle IDs. Never use translated labels as connection identity.
- [x] Give handles usable hit areas and keyboard actions. Show focus and accessible labels. Use labels and counts as well as color. Do not style every output index 1 as IF false.
- [x] Put many-output branches on an external vertical rail with sufficient row space. Keep the icon body square. Include the rail and name in collision and fit-view bounds.
- [x] Recalculate React Flow handles when branches change. Keep the viewport when selecting a node.
- [x] Use shared geometry constants and CSS variables for size, spacing, typography, and colors. Replace the current 220-by-66 fallback bounds and update placement checks.
- [x] Preserve dragging, dropping, reconnecting, deletion, import, export, and saved viewport behavior.

Touch points: [CustomNode.tsx](../../../deskmation/frontend/src/nodes/CustomNode.tsx), [Canvas.tsx](../../../deskmation/frontend/src/components/Canvas.tsx), [App.tsx](../../../deskmation/frontend/src/App.tsx), [connectionUtils.ts](../../../deskmation/frontend/src/editor/connectionUtils.ts), [nodePlacement.ts](../../../deskmation/frontend/src/editor/nodePlacement.ts), and [style.css](../../../deskmation/frontend/src/style.css).

Acceptance: IF true/false and all five version 1 Switch branches are readable and usable. Adding a node from a branch connects to that branch. Reload keeps output 4 as fallback. Repeated node types remain identifiable. Keyboard users can open nodes and add connections.

### Stage 3A: Capture execution data and run one node

- [x] Capture actual input before a handler can mutate it. Keep source node, source output, and target input references. Deep-copy nested data with the existing serialization path.
- [x] Add optional input snapshots and source references to NodeExecutionResult. Keep `data: Item[][]` as output. Old history shows input unavailable.
- [x] Add typed single-node execution input through Wails. Include the workflow snapshot, target ID, request/revision reference, and chosen test input. Validate nodes, connections, and credential references in Go.
- [x] Execute the target once through the shared handler, credential resolver, timeout, and cancellation paths. Extract only the execution step that both callers need.
- [x] Add Run previous nodes for the target's reachable ancestors. Exclude downstream and unrelated nodes. Reuse valid current input. Do not silently rerun upstream work to populate a preview.
- [x] Mark input/output stale after workflow edits. Match results to request and workflow revision. Ignore late results from a previous workflow or execution.
- [x] Emit node start, finish, failure, waiting, and cancellation state through Wails events. Update only affected nodes. Keep the final workflow result.
- [x] Keep partial results visible on failure or cancellation. Save status accurately. Report execution-storage failures.
- [x] Keep resolved credentials in Go. Events carry state and counts. Preview data follows the same local access rules as execution history.
- [x] Update TypeScript models and regenerate Wails bindings from Go. Do not hand-edit generated bindings.

Touch points: [workflow.go](../../../deskmation/internal/model/workflow.go), [context.go](../../../deskmation/internal/model/context.go), [engine.go](../../../deskmation/internal/core/engine.go), [app.go](../../../deskmation/app.go), [storage.go](../../../deskmation/internal/storage/storage.go), [workflow.ts](../../../deskmation/frontend/src/types/workflow.ts), [App.tsx](../../../deskmation/frontend/src/App.tsx), and [Wails bindings](../../../deskmation/frontend/wailsjs/).

Acceptance: For A → B → C, Execute step on B calls B once and never C. Valid input avoids A. Run previous nodes supplies missing input from A. A nested mutation in B does not change its snapshot. Failed/cancelled executions retain inspectable results. Old history remains readable.

### Stage 3B: Build the three-pane editor

- [x] Click selects a node. Double-click or Enter opens the editor. An explicit Open node action also opens it.
- [x] Use a large overlay with focus management. Restore the viewport, selection, and catalog dock state when it closes.
- [x] Input: actual items, upstream source/output selector, count, JSON/table view, and binary metadata. Triggers show manual or listening controls. Test listeners stop on close or cancellation.
- [x] Center: reuse DynamicForm, credentials, validation, and node naming. Add Parameters and Settings tabs. Keep execution settings scoped to the node.
- [x] Output: port selector, count, JSON/table view, binary metadata, elapsed time, error, and logs. Distinguish empty, skipped, cancelled, stale, and failed states.
- [x] Execute step uses the current valid draft. Commit it to the in-memory workflow before testing. Save workflow persists it. Closing or switching nodes must not silently discard edits.
- [x] Expose disable behavior. Add retry, execute-once, and error controls only with matching engine support. Defaults stay unchanged. External writes are never retried automatically without an explicit setting.
- [x] Add Pin data and Unpin for JSON test output. Add pin data to the workflow model and storage. Use it only in manual test execution. Mark pins clearly. Keep them separate from execution history.
- [x] Use independent scroll areas and resizable data panes. At narrow desktop widths, retain configuration and show input/output as data tabs. Verify 1280 and 1024 logical-pixel layouts.
- [x] Page large previews. Render binary metadata without loading whole files. Use supported file actions for preview/download.

Touch points: [RightDock.tsx](../../../deskmation/frontend/src/components/editor/RightDock.tsx), [PropertyPanel.tsx](../../../deskmation/frontend/src/components/PropertyPanel.tsx), [App.tsx](../../../deskmation/frontend/src/App.tsx), [DynamicForm.tsx](../../../deskmation/frontend/src/components/DynamicForm.tsx), and Stage 3A contracts. Add only the shell and shared data panes needed for Input and Output.

Acceptance: Input, configuration, and output are visible together at the wider size. Tests use the values shown in the center. IF/Switch port selection shows the correct data. Reopening retains edits. Pins affect only manual tests. Focus, Escape, and keyboard navigation work.

### Stage 4: Add useful node features in small groups

Use the per-node acceptance checks in [findings.md](findings.md). Finish P0 repairs before expanding the feature set.

| Group | Planned additions | Dependency |
| --- | --- | --- |
| Conditions and transformation | Typed conditions, Switch version 2, typed/nested Set Fields, Item Lists field retention/sort keys/duplicate keys/summary, and HTML sources. | Shared row forms, dynamic ports, and item provenance. |
| Files and dates | Binary Compression/Spreadsheet, per-item File System paths, native file selection, CSV options, and Date & Time input format/extraction/rounding. | Binary viewer and clear file ownership. |
| HTTP and databases | Body/status/timeout controls, bound SQL values, transactional batches, and basic CRUD. | Credentials and validation. Implement bound values before a broad CRUD builder. |
| Messaging | Telegram files/photos/replies, Discord embeds/files, Slack blocks, and Email binary attachments/reply-to/TLS modes. | Binary metadata, credentials, local service fixtures, and explicit retry policy. |
| Triggers and control | Schedule timezone/rules, recursive/stable file watching, webhook authentication/response controls, wait-until time, and structured errors. | Correct trigger targeting and lifecycle handling. |

Keep existing HTTP retries, pagination, concurrency, Code modes/logs, file operations, database credential lookup, and cancellable Wait. Improve them instead of creating duplicates.

### Stage 5: Measure performance and check desktop behavior

- [x] Measure drag, selection, branch creation, and editor open time with 50, 200, and 500 nodes. Record OS, hardware, workflows, and baseline before setting a regression limit.
- [x] Keep node components memoized. Remove whole-canvas status updates. Use Stage 0 connection indexes. Animate connections only during useful execution states.
- [x] Measure previews with 10,000 items and binary metadata. Page the view. Avoid serializing every output during each render.
- [x] Define temporary binary-file ownership. Never delete a user-selected source during cleanup. Expired temporary files show unavailable in old history.
- [ ] Run real Wails checks on Windows, macOS, and Linux for shells, notifications, file selection, paths, watcher lifecycle, and cancellation.
- [x] Test successful PostgreSQL/MySQL queries and SMTP delivery with disposable local services and test-owned data.
- [x] Verify save/reload/export after the full change. Check credentials, positions, unknown fields, branch indexes, and old history.

Acceptance: Report measurements from tested hardware. Do not reuse the earlier roadmap's unmeasured memory/binary-size claims. Save/reload preserves workflow semantics. State exactly which platforms passed.

## Switch migration rule

Version 1 keeps outputs 0, 1, 2, 3, and fallback at index 4. Stage 0 edits that shape without changing saved connections.

New dynamic Switch nodes use typeVersion 2. Each rule has a stable editor identity. Saved connections still use numeric indexes. An explicit upgrade remaps all rules and fallback connections in one operation. Preserve order, names, target indexes, and unknown parameters.

Removing or reordering connected rules must remap connections. Show affected connections before a destructive change. Do not silently drop them. Keep undo and a migration fixture. No automatic database-wide rewrite is needed.

## Larger gaps that need separate work

| Addition | Reason |
| --- | --- |
| Merge | No Deskmation Merge node exists. Distinct input channels and join semantics are needed. Repair current shared-child execution first. Then design a small Append/Combine feature. |
| Loops | Repeated node executions need iteration state, repeated results, and cancellation rules. An icon/form alone is insufficient. |
| Durable Wait and resume webhooks | Need persisted state and restart recovery. The current in-memory delay and 120-second manual limit are insufficient. |
| Python, Node.js modules, broad OAuth, full n8n import | Need separate runtime, credential, or compatibility contracts. |
| Every operation in messaging, Crypto, or conversion nodes | The audit selects useful additions. Full parity would greatly expand the project. |
| Vietnamese locale | The user chose English first. Add another locale after the English catalog is complete. |

## Verification plan for implementation

| Behavior | Focused verification |
| --- | --- |
| Saved branches/import | Extend connectionUtils.test.ts and workflowImport.test.ts. Cover version 1 fallback, version 2 migration, sparse ports, reconnect, unknown fields, and target indexes. |
| Canvas | Extend nodePlacement.test.ts, canvasViewport.test.tsx, and dragDropAndDock.stress.test.tsx. Add real-browser checks for hit areas, labels, resizing, and focus. |
| English/forms | Add catalog/descriptor coverage and form tests for defaults, show/hide, secrets, JSON, rule rows, and missing keys. |
| Step execution | Extend engine_test.go with counting handlers. Cover target-only runs, ancestors, joins, inactive branches, trigger identity, snapshots, late results, cancellation, and credentials. |
| Node repairs | Extend the owning node tests and shared sqlutil tests. Keep existing useful checks. |
| Triggers | Extend manager_test.go for presets, multiple triggers, status codes, test-session cleanup, and write bursts. Use loopback and test-owned paths. |
| Database/SMTP/Wails | Use disposable services and real Wails execution. Existing mock/Vitest tests cannot prove native behavior. |

Use pnpm and one worker for frontend tests. Example:

```bash
pnpm --dir deskmation/frontend test src/editor/__tests__/connectionUtils.test.ts --maxWorkers=1
```

Run the owning Go package first. Example from the repository root:

```bash
go -C deskmation test ./internal/core -run TestEngine -count=1
```

Run formatting/lint through the owning package's configured pnpm tools with explicit paths. Run one check at a time. Leave broad frontend typechecks and full suites to CI. Redirect required build output to a log file.

## Completion criteria

Implementation is complete when P0 and P1 pass their focused checks, all nodes have English content, branches are usable, and node tests show actual input/configuration/output. Each P2 addition needs its own acceptance check. Track P3 separately. See [verification.md](verification.md) for the checks that passed and the remaining native checks.

## Decisions

- Use English first, as confirmed by the user.
- Put an icon inside a square and the name below it.
- Keep the catalog dock and open a large node editor.
- Add optional input data to the current output-by-port result contract.
- Use node typeVersion for changed Switch semantics. Do not rewrite connections automatically.
- Keep the DAG scope for this repair. Merge, loops, and durable Wait need further design. An engineer may revisit this execution decision as the product grows.

## Next step

Complete the remaining native platform checks in progress.md. Source changes and automated checks are complete.

## Errors encountered

| Error | Resolution |
| --- | --- |
| `.agents/specs` does not exist | Use artifacts and repository source. |
| Web tool returned HTTP 404 | Try direct official documentation access. |
| Official documentation returned HTTP 403 | Use n8n source at the recorded commit. Do not claim latest-release coverage. |
| Combined delete/add patch rejected | Replace the plan with one file-write operation. |
| Whitespace checks found line-break spaces and a final blank line | Remove trailing spaces and normalize the final newline. |
| Document checker misread the no-index status | Accept the new-file difference status only when the check has no error output. |
| Messaging packages do not compile because of unused imports | Complete their shared HTTP integration and run the owning tests. |
| Frontend build found two Switch test type errors | Give the migration result an explicit workflow-node type. Check optional edge metadata. |
| Old tests assumed absent skipped results and the old details pane | Assert skipped status and the current accessible configuration pane. |
| New messaging append statements omitted struct type names | Use explicit PropertyDefinition literals. Owning packages compile after correction. |

## Verified delivery on November 9, 2026

- Go tests and Go vet passed for Deskmation. Disposable PostgreSQL and MySQL services passed query, parameter, saved-credential, and rollback checks.
- All 160 frontend tests passed. The frontend build passed.
- Chromium checks passed at 1280 and 1024. The checks cover branch creation, credential selection and clearing, nested dialog focus, paging, names, bounds, and save/reload.
- The Windows build passed. Real Wails startup and native Windows command, file, webhook, and watcher tests passed.
- Performance records cover 50, 200, and 500 nodes. The preview check uses 10,000 items. See performance.json and baseline-performance.json.
- Native notifications and file dialogs remain unchecked. Real Wails checks on macOS and Linux remain unchecked. Linux lacks GTK/WebKit development packages on this host.
- Temporary binary files have ownership metadata. They do not expire automatically. The app does not delete user source files.
