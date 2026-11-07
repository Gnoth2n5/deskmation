# M5 verification

Verification is in progress. Production source is unchanged by this worker.

## Completed checks

- The frontend production build passed. Log: `/tmp/deskmation-m5-build.log`.
- The real storage, vault, IF, and Switch suites passed. Log: `/tmp/deskmation-m5-go-local.log`.
- The local core cancellation and credential checks passed. The expression, Set, and Code suites passed. Log: `/tmp/deskmation-m5-go-core.log`.
- Eight added real App cases passed. They cover both IF ports, five Switch ports, execution history, workflow deletion, and encrypted credential restart. Log: `/tmp/deskmation-m5-go-app.log`.
- The candidate frontend passed 149 unit tests, 285 legacy contract cases, and 18 Tier 5 helper checks. Logs: `/tmp/deskmation-m5-unit.log`, `/tmp/deskmation-m5-contract.log`, and `/tmp/deskmation-m5-tier5.log`.
- Windows has WebView2 156. No Deskmation process was present during the initial probe. Ports 5679 and 9227 were free.
- Linux has no GTK or WebKit pkg-config files. A Linux Wails UI run cannot start with the installed system tools.

## Reusable backend check

Run `python3 .agents/teamwork/worker_m5/run_backend.py` from the repository root.
The runner copies current `app.go` and the test into an owned directory inside the Go module.
It sets private configuration and temporary paths before Go starts.
It removes only the directories that it creates.
The test calls the real App, SQLite, vault, registry, and engine.
It does not call App startup, autostart, tray, notification, HTTP, mail, or trigger methods.

## Native feasibility

Wails clears `WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS` and `WEBVIEW2_USER_DATA_FOLDER`.
The production executable cannot enable CDP with those child variables alone.
The WebView2 default profile uses child `APPDATA`, so an isolated copied executable can still run safely.
Windows `node.exe` is outside PATH in the installed Codex runtime. It loaded the installed `playwright-core` through the WSL UNC path.
The native harness and build overlay passed syntax checks.
The overlay changes only temporary copies. It sets a private profile, a separate test lock, and loopback CDP.
It skips background trigger startup. The App, engine, storage, and embedded frontend assets stay unchanged.
The release executable and the native verification executable remain separate.
Native execution waits for the final frontend source freeze. The challenger found one further pointer-selection overlap after the candidate build.

Official setup references: [Playwright WebView2](https://playwright.dev/docs/webview2) and [Microsoft user data folders](https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/user-data-folder).

## Excluded checks

The existing core DAG test calls an external HTTP endpoint. It is excluded.
The existing autostart test writes to the real home directory. It is excluded.
Full monorepo checks remain for CI.
