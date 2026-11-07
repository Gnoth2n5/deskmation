# Deskmation verification infrastructure

The accepted scope is [PROJECT.md](PROJECT.md) and the [UI plan](.agents/artifact/ke-hoach-toi-uu-ui-ux.md).
Keep test data separate from user workflows, credentials, and operating system settings.

## Verification layers

| Layer | Location | What it proves |
| --- | --- | --- |
| Focused frontend tests | `deskmation/frontend/src/editor/__tests__/` | Production helpers, component props, and actual callbacks with isolated hook state. |
| Historical Tiers 1 through 4 | `deskmation/frontend/src/__tests__/e2e/tier1*` through `tier4*` | 285 simulated contract cases. Some check fixture-local state or constants. |
| Tier 5 | `deskmation/frontend/src/__tests__/e2e/tier5-adversarial.test.ts` | Production helpers under diverse IDs, dense placement, metadata, sparse connections, and storage failures. |
| Production browser matrix | `.agents/teamwork/challenger_m5/` | Rendered production assets, real browser interactions, and an isolated mock Wails backend. |
| Real backend | `.agents/teamwork/worker_m5/` | Real App, SQLite, vault, registry, and execution using owned temporary data. |
| Native verification | `.agents/teamwork/worker_m5/` | Windows WebView2 with the real Wails bridge and isolated persistence. |

Historical contract cases are not browser E2E tests.
Test counts do not establish a code coverage percentage.
Use the browser and backend evidence to assess the accepted behavior.

## Commands

Run each command separately. Use one test worker.
Avoid pnpm dependency verification before these scripts because it can refresh the local installation.

```sh
pnpm --config.verifyDepsBeforeRun=false --dir deskmation/frontend test --maxWorkers=1
```

Run all five contract and adversarial tiers:

```sh
E2E=1 pnpm --config.verifyDepsBeforeRun=false --dir deskmation/frontend test src/__tests__/e2e --maxWorkers=1
```

Run Tier 5 only:

```sh
pnpm --config.verifyDepsBeforeRun=false --dir deskmation/frontend test src/__tests__/e2e/tier5-adversarial.test.ts --maxWorkers=1
```

Run the production browser matrix with a test-owned preview server:

```sh
pnpm --config.verifyDepsBeforeRun=false --dir deskmation/frontend build > /tmp/deskmation-m5-build.log 2>&1
pnpm --config.verifyDepsBeforeRun=false --dir deskmation/frontend exec vite preview --host 127.0.0.1 --port 5195 --strictPort
python3 .agents/teamwork/challenger_m5/browser_smoke.py
```

Stop that server after verification.
The native Button DOM fixture uses the development server because it imports source modules.
The browser report labels it separately from production cases.

Run the owned real App check:

```sh
python3 .agents/teamwork/worker_m5/run_backend.py
```

Read the [worker handoff](.agents/teamwork/worker_m5/handoff.md) before native verification.
It contains the build and launch commands, private profile paths, hashes, and cleanup evidence.
Do not launch a verification app against the default user data directory.
Do not run lifecycle or autostart tests against the user's real home.

## Accepted matrix traceability

| Feature group | Evidence |
| --- | --- |
| F0.1 through F0.5 | Connection parser and round-trip tests, typed and sparse Tier 5 graphs, rendered IF and Switch handles, native persisted graph. |
| F1.1 through F1.3 | Dock mode, catalog category and search, keyboard selection, and descriptor immutability browser checks. |
| F1.4 | Exact ID arithmetic, measured-card placement tests, large-coordinate fallback, and visible non-overlapping creation after pan. |
| F1.5 through F1.8 | Zoomed drag and drop, rejected unknown drops, provider and control geometry, valid source creation, cancellation and deletion checks. |
| F2.1 through F2.4 | Initial fit bounds, saved viewport isolation, Fit View, node and edge selection, deletion, reconnect, and restart checks. |
| F3.1 through F3.3 | Header bounds, menu dismissal and focus, workflow actions, and Dashboard settings checks. |
| F3.4 and F3.5 | Invalid import and failed-write preservation, live export and duplicate, pending edits, and native Save and reopen. |
| F4.1 through F4.3 | Shared Button props and native events, semantic colors, loading and disabled controls, and 13 scoped scroll regions. |

## Completion gate

All existing Tiers 1 through 4 must pass. Tier 5 must pass.
Reproduced accepted-scope failures must have a production fix and a passing regression.
The final browser matrix must use one frozen production asset set.
Builds, independent review, and the integrity audit must pass.
Record actual evidence and untested limits in [TEST_READY.md](TEST_READY.md).

Native verification uses compiler-only overlays for private profile, lock, and debugging options.
It skips background trigger startup. It is distinct from the unmodified release executable.
External integrations, OS-specific behavior, and full monorepo checks need separate validation.
