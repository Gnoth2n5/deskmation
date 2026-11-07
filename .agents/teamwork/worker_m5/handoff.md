# M5 final verification

Verification passed on frozen asset `index-DC4U8pIO.js`.
This worker changed test artifacts only. Root owns production fixes and project documents.

## Final checks

| Check | Result | Log |
| --- | --- | --- |
| Frontend unit tests | 150 passed | `/tmp/deskmation-m5-unit.log` |
| Legacy simulated contracts | 285 passed | `/tmp/deskmation-m5-contract.log` |
| Tier 5 production helper checks | 18 passed | `/tmp/deskmation-m5-tier5.log` |
| Real Go backend cases | 40 passed | `/tmp/deskmation-m5-go-local.log`, `/tmp/deskmation-m5-go-core.log`, `/tmp/deskmation-m5-go-app.log` |
| Frontend production build | Passed | `/tmp/deskmation-m5-build.log` |
| Unmodified Wails Windows build | Passed | `/tmp/deskmation-m5-wails.log` |
| Native WebView2 initial and restart phases | Both passed | `/tmp/deskmation-m5-native.log` |
| Native verification build | Passed | `/tmp/deskmation-m5-native-build.log` |

The frontend build log copies Root's successful final build log. It names the frozen asset.
The Go results contain 14 storage/vault/IF/Switch cases, 18 local core/expression/Set/Code cases, and 8 added real App cases.
The added App cases save and reopen every IF and Switch port. They verify real execution history, workflow deletion, encrypted credential persistence, and credential deletion.
No Go check was repeated after the unchanged backend passed.

## Native evidence

WebView2 version `156.0.4314.58` loaded `/assets/index-DC4U8pIO.js` in both phases.
Both phases had zero page errors and alerts.
The real initial backend workflow opened, saved, and reopened. Its Manual Trigger parameters were `{}`.
The sample's external HTTP node was not run.
UI create, rename, Save, reopen, local Run, dock transitions, duplicate, and delete passed.
Both IF handles and all five Switch handles survived Save and reopen. All nine connections, positions, and parameters matched the real database.
The local branch execution reached only the expected target. Its execution history survived persistence.
Credential UI Save and decryption passed after the entire native process restarted.
Final deletion left no test credentials. Both local executions had persisted success records.
The final database did not contain the fake credential value as plaintext.

The retained profile is `/mnt/c/Users/V25050017/AppData/Local/Temp/deskmation-m5-3840552f-38f6-4b43-84da-43b0a679a8cf`.
It contains `native-editor.png`, `initial.json`, `reopen.json`, the private database, and the private vault key.
The profile has a verified write marker. Child APPDATA, LOCALAPPDATA, TEMP, TMP, and WebView2 paths point inside it.
All owned native processes and the loopback CDP listener stopped. No existing process was stopped.
Failed test profiles and the older candidate profile were removed after process checks.

## Build identity

The release executable is `/tmp/deskmation-m5-build/deskmation.exe`.
Its SHA-256 is `dd127700577795386ba0be1ee950ae8d547b8350b38358b30e4244cac07dc8d1`.
The native test executable is `/tmp/deskmation-m5-native-build/deskmation-m5-native.exe`.
Its SHA-256 is `c42f4522ac4079b4624d1ead2cecb44c7906481766c815dcd9939084cd5c180d`.
Full manifests are `/tmp/deskmation-m5-final-source.sha256` and `/tmp/deskmation-m5-final-binaries.sha256`.
The source and asset hashes matched after both builds and the native run.

The release build uses unmodified production launch code.
The native test uses temporary launch changes for an explicit private profile, a separate test lock, and loopback CDP.
It sets App context but skips background trigger startup.
Go rejects dependency-cache overlays. The build runner copies installed Wails into an owned directory and uses a temporary modfile.
It changes one CDP line in that copy. It does not change tracked dependencies or the installed module cache.
The real App, engine, storage, vault, and frontend assets remain unchanged.
The unmodified release executable was built. It was not launched against a user profile.

## Reusable checks

Run `python3 .agents/teamwork/worker_m5/run_backend.py` from the repository root.
It copies current `app.go` and the test into an owned Go module directory. It sets private paths before Go starts and removes only its own directories.
Run `python3 .agents/teamwork/worker_m5/build_native_probe.py` to build the isolated native executable.
Run `run_native.ps1` in Windows PowerShell with `-ExePath`, `-NodePath`, and `-SmokePath` for that executable, the installed Windows Node, and `native_smoke.cjs`.
Use a process-only execution policy when Windows treats the WSL script path as remote. Global policy is unchanged.
The native script uses installed `playwright-core` and checks that its asset matches the current production build.

## Limits

Full monorepo checks remain for CI. Whole-Go-suite, real autostart, tray, notifications, external integrations, webhook, and cron tests did not run.
The existing core DAG test calls an external HTTP endpoint. The existing autostart test writes to the real home directory. Both were excluded.
Linux Wails could not run because GTK and WebKit pkg-config files are absent.
Native assertions wait for visible save and execution completion. Earlier concurrent read probes during writes returned SQLite `SQLITE_BUSY`.
No concurrent backend load test ran. No engine or schema change was made.
