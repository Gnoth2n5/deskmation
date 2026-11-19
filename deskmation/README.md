# Deskmation

Deskmation is a desktop workflow editor for Windows, macOS, and Linux. It uses React, React Flow, Go, and Wails. The product uses English. Workflow names, code, and input data keep their original language.

## Development

Use pnpm for frontend commands. The Go module requires Go 1.26. The Go toolchain can download this version when toolchain selection is enabled.

Start the desktop app from `deskmation/`:

```bash
wails dev
```

Start the frontend from the repository root:

```bash
pnpm --dir deskmation/frontend dev
```

Browser development uses the generated node catalog. Workflow execution and native file actions require the desktop app.

The webhook server listens on `127.0.0.1:5679` by default. Set `DESKMATION_WEBHOOK_ADDR=0.0.0.0:5679` before you start the app to receive requests from other machines. Set authentication on these webhook nodes.

Keep the database and its `.vault.key` file together when you make a backup. The app shows a startup error if it cannot open its storage or key. Restore the original key if it is missing or invalid. The app does not create a replacement database in the temporary directory.

After you change node or credential schemas, update the catalogs:

```bash
go -C deskmation run ./scripts/catalog
```

After you change a Go API or model, generate the Wails bindings from `deskmation/`:

```bash
wails generate module
```

## Checks

Run Go checks from the repository root:

```bash
go -C deskmation test ./...
```

Run frontend checks with one worker:

```bash
pnpm --dir deskmation/frontend test --maxWorkers=1
pnpm --dir deskmation/frontend build > /tmp/deskmation-build.log 2>&1
```

The default frontend test command includes the tests under `src/__tests__/e2e`. These tests call production workflow and viewport helpers. They use Vitest. They do not launch a browser or the Wails runtime.

Binary uploads stream the source file. Each retry reads the source file again. Keep the source file unchanged until the upload completes.

Database service checks use `DESKMATION_POSTGRES_URL` and `DESKMATION_MYSQL_DSN`. Point these variables at disposable local databases. The checks create and remove their own table. Keep passwords in environment variables.

## Workflow behavior

The engine runs directed acyclic graphs. A shared child waits for its active parents. Disabled action nodes forward input. Disabled triggers stay inactive. Cycles produce an error.

Execute step runs the selected node. Run previous nodes prepares its input. The editor reuses upstream output when its configuration and source data remain valid. JSON pins affect manual tests. Background triggers use live data.

The workflow JSON uses Deskmation node types and parameter schemas. It does not provide full n8n import compatibility. Saved parameters and numeric branch indexes retain their meaning. Switch version 1 keeps fallback at output 4. Enable dynamic outputs performs an explicit version 2 migration.

Generated HTTP downloads, binary spreadsheets, and binary archives use the application temporary directory. Their metadata marks them as temporary. Source files remain under user ownership. The app does not delete source files or expire temporary files automatically. If a file was removed, the data pane reports that it is unavailable.

## Desktop build

Build from `deskmation/`:

```bash
wails build
```

The repository also has a WSL Windows export command:

```bash
pnpm build:deskmation
```

That command copies the executable to `D:\App\Build` by default. Use `./deskmation/build.sh -d <path>` to select another destination. Use `-s` to reuse the existing frontend build.

Native build and runtime checks require the platform toolchain. Browser and unit tests do not verify notifications, file dialogs, or platform shells.
