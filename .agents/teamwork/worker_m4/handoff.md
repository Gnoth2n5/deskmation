# Phase 4 implementation handoff

F4.1 through F4.3 are implemented. The production source is frozen.
Root owns the project status and gate decision. This report does not complete M5.

## Final behavior

- One shared React Button provides primary, secondary, danger, and ghost variants.
- Small and icon buttons use a 32 px height. Medium buttons use a 36 px height. Tailwind tokens provide height, padding, color, focus, and disabled styles.
- The Button defaults to the native button type. It forwards native attributes, events, and React 19 refs. Header menu focus and keyboard behavior remain intact.
- Loading disables the native button. It adds aria-busy and an accessible status. An icon loading state replaces the icon to keep the spinner inside the control.
- All 67 standard actions across 12 callers use the shared Button. These include Header, Dashboard navigation, workflow actions, PropertyPanel footer, and modal actions. Dashboard tabs, dock actions, catalog search actions, FixedCollection, and the App output close action also use it.
- Save and create actions use primary. Cancel and Close use secondary or ghost. Delete, Stop, Clear History, and Quit use danger. Active and filter state remain visible. All icon actions have accessible labels.
- Credential Save uses one local saving flag. It blocks repeat saves and pauses edits and dismissal during persistence. Success and failure release the flag. Credential data, save calls, and existing error handling stay intact.
- The custom-scrollbar class styles only selected scroll regions. It uses Tailwind CSS variables. It has no universal selector or auto-hide promise.
- Thirteen scroll regions have labels and keyboard focus. These cover the catalog, all Dashboard content roots, credential and execution modal bodies, node parameters, node output, logs, and JSON output.
- The workflow list and execution table cannot shrink inside their outer scroll regions. Dense lists remain reachable with wheel and keyboard input.

Draggable catalog entries keep their card layout. React Flow Controls remain library controls.
The Canvas overflow rules and dock dimensions stay intact. Wails, backend schemas, integrations, and the i18n system are unchanged.
Legacy Vietnamese text remains. New accessible labels use short English text.
No dependencies, theme framework, class merge library, or extra variants were added.

## Source and tests

New shared source:

- deskmation/frontend/src/components/ui/Button.tsx

Changed callers:

- deskmation/frontend/src/App.tsx
- deskmation/frontend/src/components/Header.tsx
- deskmation/frontend/src/components/PropertyPanel.tsx
- deskmation/frontend/src/components/CredentialsModal.tsx
- deskmation/frontend/src/components/FixedCollection.tsx
- deskmation/frontend/src/components/Sidebar.tsx
- deskmation/frontend/src/components/editor/RightDock.tsx
- deskmation/frontend/src/components/dashboard/DashboardLayout.tsx
- deskmation/frontend/src/components/dashboard/WorkflowsTab.tsx
- deskmation/frontend/src/components/dashboard/ExecutionsTab.tsx
- deskmation/frontend/src/components/dashboard/CredentialsTab.tsx
- deskmation/frontend/src/components/dashboard/SettingsTab.tsx

Scroll styles are in deskmation/frontend/src/style.css.
NodeCreator remains the Sidebar export.

New tests:

- deskmation/frontend/src/editor/__tests__/button.test.tsx
- deskmation/frontend/src/editor/__tests__/buttonAndScrollbarScope.test.ts
- deskmation/frontend/src/editor/__tests__/credentialSave.test.tsx

Button tests call the shared component and inspect its native element and SSR output.
Scope tests check migrated actions, icon labels, scoped CSS, and keyboard focus targets.
Credential tests call the actual Save handler. They check pending state, repeat guards, failure recovery, name validation, and disabled editing controls.
The browser challenger tests rendered controls and application flows with fake Wails storage.

## Final checks

| Check | Result |
| --- | --- |
| Focused Phase 4 tests | 40 passed in 3 files |
| Full frontend unit tests | 149 passed in 10 files |
| Full existing simulated contract suite | 285 passed in 4 files |
| Independent Chromium challenge | 8 cases passed, zero page errors |
| Frontend production build | Passed |
| Wails Windows build | Passed |
| Six new or rewritten file format checks | Passed |
| Diff whitespace check | Passed |

The six format checks cover Button, Header, CSS, and the three new tests.
The first frontend build found a React 19 return type mismatch in the test helper.
The helper now asserts that the modal returned a React element. Full unit tests and the production build then passed.

Commands used pnpm with --config.verifyDepsBeforeRun=false.
Tests used --maxWorkers=1. Checks and builds ran sequentially.

- Focused tests: pnpm --config.verifyDepsBeforeRun=false --dir deskmation/frontend test src/editor/__tests__/button.test.tsx src/editor/__tests__/buttonAndScrollbarScope.test.ts src/editor/__tests__/credentialSave.test.tsx --maxWorkers=1
- Full units: pnpm --config.verifyDepsBeforeRun=false --dir deskmation/frontend test --maxWorkers=1
- Full contracts: E2E=1 pnpm --config.verifyDepsBeforeRun=false --dir deskmation/frontend test src/__tests__/e2e --maxWorkers=1
- Frontend build: pnpm --config.verifyDepsBeforeRun=false --dir deskmation/frontend build
- Wails build: pnpm --config.verifyDepsBeforeRun=false build:deskmation --skip-fe --dest /tmp/deskmation-phase4-build

Unit and contract logs are /tmp/deskmation-phase4-unit.log and /tmp/deskmation-phase4-contract.log.
Focused output is /tmp/deskmation-phase4-focused.log.
Build logs are /tmp/deskmation-phase4-build.log and /tmp/deskmation-phase4-wails.log.
The executable is /tmp/deskmation-phase4-build/deskmation.exe.
Wails reused the successful pnpm frontend output. It skipped its npm frontend step.
Browser evidence is in [challenge_report.md](../challenger_m4/challenge_report.md).

## Limits

The 285 contract cases use simulated fixtures and assertions. They do not prove application integration.
The independent browser run checked 12 requested scroll targets. Application settings also has scoped styling and keyboard focus, but its scroll movement was not measured.
Browser checks used Chromium and fake Wails persistence. They did not use real credentials, databases, or integrations.
The Windows executable was not launched in native WebView2. OS-specific scrollbar rendering was not checked.
The frontend build retains its existing chunk size warning. Wails retains its time.Time binding notices.
Legacy caller files keep their existing space indentation. Only the changed Button regions were formatted. Other root formatter differences remain.
Deskmation has no configured ESLint command. The root Biome linter is disabled.
Full monorepo lint, typechecks, and tests remain for CI. A full accessibility audit was not run.
No commit, dependency install, system install, or M5 hardening was performed.
