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

## Workflow control nodes

Merge has two inputs. Use Append to join lists, Match fields to join records by a key, or Match positions to join records in order. Input 2 replaces fields with the same name. Enable Include unmatched items to keep records without a match.

Loop Over Items uses output 0 for done and output 1 for loop. Connect loop to the body. Connect the final body output back to the Loop node. Connect done to the next step. The engine runs the body for each batch and collects its returned items. Set a positive batch size and a maximum of 1 to 10,000 iterations. Other cycles remain invalid. Run the full workflow to prepare input for a node inside a loop.

Add Workflow Input Trigger to a saved child workflow. Select that workflow in Execute Workflow. The child receives the input items. Its terminal nodes return their output. Calls wait for completion, share cancellation, and keep parent execution links in history. Repeated workflow calls and nesting beyond 16 levels stop with an error.

Add Error Trigger to a saved error workflow. Select it in the main workflow header. Automatic failures send workflow, execution, and error details to it. Manual tests and user cancellation do not start an error workflow. An error workflow does not start another error workflow when it fails.

## Email input and PDF extraction

Create an IMAP credential. Use TLS on port 993 or STARTTLS on port 143. Unencrypted connections are limited to loopback servers. Activate an Email Trigger workflow to poll unread mail. A test listener receives one unread message without changing its read flag or saved cursor.

Each poll handles at most 10 messages. Messages are limited to 50 MiB. Attachments use application-owned temporary files. The saved mailbox identity, UID validity, and UID prevent repeat delivery after restart. The cursor advances only after the workflow succeeds. A failed workflow can repeat earlier side effects when the message is retried.

Extract PDF accepts a file path or binary input. It reads the PDF text layer and returns text, page data, page count, and a hasText flag. It does not perform OCR. Use First page and Last page to select a range. Last page 0 includes all remaining pages. Extraction runs in a separate process with a 30-second limit. Limits are 100 MiB per file, 1,000 pages, and 2 MiB of extracted text.

## Code structure

The frontend uses `useWorkflowEditor` for graph state, selection, history, and node changes. React Flow nodes and edges are the canonical graph. Workflow metadata does not store another graph. `useExecution` owns requests, progress events, cancellation, and result signatures. `useWorkflows` owns saved workflows, persistence, import, export, and navigation. `App.tsx` composes these owners and renders the UI.

The Wails `App` initializes the application and exposes native and storage actions. `execution.Service` owns manual execution, cached input checks, child workflow calls, history, and automatic error routing. The engine owns graph validation and scheduling. It calls the workflow runner through an interface.

The trigger manager owns cron and watcher lifecycle. Its webhook server owns HTTP startup, request parsing, authentication, response data, and manual webhook listeners. All automatic triggers use the execution service.
