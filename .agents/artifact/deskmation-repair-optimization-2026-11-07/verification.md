# Deskmation verification

Date: November 9, 2026

Stages 0 through 4 passed source and automated checks. Stage 5 has partial native platform coverage.

## Checks

| Check | Result |
| --- | --- |
| Deskmation Go suite | Passed. Included disposable PostgreSQL and MySQL services. |
| Frontend unit suite | Passed: 160 tests, one worker. |
| Frontend build | Passed. Includes the Deskmation TypeScript check. |
| Go vet, catalog coverage, formatting, whitespace | Passed. |
| Chromium at 1280 and 1024 | Passed. Real rendering and input with a mock Wails bridge. |
| Saved branch and node configuration | Passed. Kept version 1 fallback at output 4 and unknown parameters after save/reload. |
| Credentials | Passed. All handler credential declarations have forms. Saved database credentials ran real queries. Clearing a selection keeps the node valid. |
| Binary pipeline | Passed. Spreadsheet output flowed through Compression to HTTP upload. |
| Messaging and SMTP | Passed with loopback fixtures. Checked files, embeds, blocks, MIME alternatives, attachments, and cancellation. |
| Windows build | Passed. |
| Real Windows Wails window | Startup passed with isolated app data. |
| Native Windows Go checks | Passed for the default shell, process cancellation, files, webhook, and file watchers. |

## Renderer measurements

Hardware: Intel(R) Core(TM) Ultra 5 238V. OS: linux (6.6.114.1-microsoft-standard-WSL2). Memory: 15.4 GiB.

These are single development samples. They include Playwright input and two frame waits. They do not define a regression limit. The workload uses 50, 200, and 500 nodes. The comparison starts at commit `95f14abe`.

| Nodes | Selection, baseline/current (ms) | Editor open, baseline/current (ms) | Drag, baseline/current (ms) | Branch catalog, baseline/current (ms) |
| --- | --- | --- | --- | --- |
| 50 | 98.4 / 91.7 | 82.5 / 132.9 | 122.4 / 184.4 | 99.0 / 100.5 |
| 200 | 121.9 / 131.0 | 148.8 / 199.8 | 142.8 / 122.5 | 101.2 / 84.1 |
| 500 | 156.4 / 142.5 | 182.4 / 300.5 | 222.3 / 177.7 | 202.9 / 112.5 |

The 10,000-item preview action took 156.7 ms in this sample. It includes binary metadata. The view renders 50 rows. It does not load file bytes.

Raw records: [current](performance.json), [baseline](baseline-performance.json), and [Windows startup](windows-native.json).

Screenshots: [1280](editor-1280.png) and [1024](editor-1024.png).

## Remaining checks

- Native notification delivery and sound on all three platforms.
- Native file dialog interaction on all three platforms.
- Wails runtime on macOS and Linux. This host has no macOS runtime. Linux lacks GTK/WebKit development packages.
- Other Windows shell modes.
- Full n8n lint, typecheck, and repository suites in CI. Deskmation has no configured ESLint policy.

Temporary binary files retain ownership metadata. The app does not expire them automatically. The app does not delete user source files.

No live messaging account or user database was used. The database containers and native app data were test-owned.
