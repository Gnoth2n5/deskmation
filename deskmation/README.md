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

Open Database connections from the dashboard or Settings. Create a PostgreSQL, MySQL, or SQLite connection. Enter its details and use Test connection to check them. Save the connection and select it in a database node. The local credential vault encrypts its data. Existing PostgreSQL and MySQL credentials appear on this page.

Database nodes keep their older inline settings until you select a shared connection. Use Save as database connection to convert a node. The form shows the effective connection before saving. Conversion keeps the connection data in the vault and removes the inline fields from the node. Replace workflow expressions with fixed values before conversion. SQLite connection tests open existing files in read-only mode. They do not create a database file.

Node forms show fields for the selected operation. Expand the optional sections to change additional settings. Sections with custom saved values open automatically. Body, upload, and field editor choices keep their inactive saved values. Old combined configurations keep their original execution order until you select a different mode. Merge keeps connected inputs when a mode change would remove them. Disconnect those inputs before you change the mode. Select XLSX or CSV when you write binary spreadsheet data.

The engine runs directed acyclic graphs. A shared child waits for its active parents. Disabled action nodes forward input. Disabled triggers stay inactive. Cycles produce an error.

Execute step runs the selected node. Run previous nodes prepares its input. The editor reuses upstream output when its configuration and source data remain valid. JSON pins affect manual tests. Background triggers use live data.

The workflow JSON uses Deskmation node types and parameter schemas. It does not provide full n8n import compatibility. Saved parameters and numeric branch indexes retain their meaning. Switch version 1 keeps fallback at output 4. Enable dynamic outputs performs an explicit version 2 migration.

Generated HTTP downloads, binary spreadsheets, and binary archives use the application temporary directory. Their metadata marks them as temporary. Source files remain under user ownership. The app keeps source files. It removes eligible unused temporary files after seven days. If a file was removed, the data pane reports that it is unavailable.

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

## Expressions and linked items

Each input item keeps references to its source node, output, item index, and run index. Sort, Filter, Split, Merge, Loop, and workflow calls keep these references. Use `$('Node').item.json` or `$node['Node'].json` to read the matching source item. Use `.first()`, `.last()`, `.all(outputIndex, runIndex)`, or `.itemMatching(inputIndex)` when you need an explicit selection. An ambiguous link produces an error.

Code can return the original items to keep their links. Code can also return `pairedItem: { item: inputIndex }` or an array of input references when it creates new items. Aggregates can link to more than one source item.

Expressions accept `{{ ... }}` and `={{ ... }}`. Expressions and Code share `$json`, `$binary`, `$input`, `$itemIndex`, `$workflow`, `$execution`, `$vars`, `$now`, and `$today`. Store workflow variables in `settings.variables`. Date helpers use JavaScript Date. They provide `toISO()` and `toMillis()`. They do not provide the complete Luxon API.

Use Fixed or Expression in the node form. Insert field lists data fields and node references. Preview uses the selected input item. Numeric and boolean node options use the first input item. Assignment fields keep their item-level evaluation.

## Saved drafts and published versions

Save stores a draft. Publish saves and validates the current graph before it enables automatic runs. Automatic triggers, child calls, and error workflows use published snapshots. Manual tests use drafts. Publish child and error workflows before you use them in an automatic workflow.

Open Versions to inspect a saved snapshot or restore it as a new draft. The editor saves the current draft before it restores another version. Restore does not change the published snapshot. Publish the restored draft when it is ready. The database migration publishes the existing snapshot of each active workflow.

## Execution history and resume

Execution history stores the workflow snapshot and trigger input. Retry original version uses the saved snapshot. Retry current version uses the latest draft for manual runs or the published version for automatic runs. Load in editor restores the snapshot and its captured data for debugging. Older execution records have no snapshot. Use Retry current version for these records.

Wait stores its execution state in SQLite. It keeps completed nodes, loop batches, item links, and child calls. Timers resume while the app runs. A timer that expires while the app is closed resumes after startup. A forced stop during an action marks that execution as interrupted. Retry it explicitly.

Webhook mode resumes from a JSON POST to the one-use resume URL. Form mode accepts text, numbers, email addresses, and checkboxes. Use the resume link in execution details or `$execution.resumeUrl`. The request body limit is 16 MiB. Source and binary files must remain available until the execution finishes.

Cancel stops a waiting execution and its waiting child. Clear history keeps running and waiting executions. It also keeps child results that a waiting parent needs. IMAP waits keep the receipt pending until the workflow succeeds.

The app saves a start record before a node can perform an action. A storage error stops execution if that start record cannot be saved.

## Core input, control, and storage nodes

Webhook accepts JSON, text, URL-encoded fields, and multipart files. Route paths can use named segments such as `orders/:id`. Uploaded files enter binary properties under their form field names. Duplicate file names use numbered properties. The total request limit is 16 MiB. Form Trigger exposes `/form/<path>` after publication. Forms support text, number, email, and checkbox fields.

Set Webhook response mode to Respond to Webhook node to send a response from a branch. The response node supports JSON, text, files, status codes, and headers. Custom webhook responses also support these response types. The server sends each response once.

Merge supports inner, left, right, and full field joins. Append and SQL Query support from two to eight inputs. SQL uses in-memory tables named `input1` to `input8`. Each table has an `__item_index` column. SQL input tables are read-only. SQL results retain references to their input records. Use explicit item selection when a result combines multiple records.

Enable Reset with returned items on Loop to use feedback as the next dataset. The value can be an expression on the returned data. Empty feedback ends a reset loop. Maximum iterations limits the complete loop, including resets. Existing fixed batch loops keep their behavior.

Select Continue using error output in node settings to route failures through the final error port. Normal output ports stay empty on failure. Existing Continue with error data keeps its original behavior.

HTTP Request supports OAuth2, OAuth1, and Digest credentials. OAuth2 credentials accept an initial access token or refresh token. Set the token URL, client ID, and client authentication method. Refresh saves new tokens through the credential vault. Token URLs require HTTPS, except for loopback test servers. OAuth1 uses HMAC-SHA1. Digest supports the algorithms provided by its transport.

Pagination supports a next URL, offset, page number, or cursor. Set the request parameter name and cursor response path. Set page interval or request batch size and interval to pace requests. Pagination stays on the original API origin. Cancellation stops the intervals.

Create Data Tables in Settings. Columns use string, number, boolean, or JSON types. The Data Table node can get, insert, update, upsert, and delete rows. Updates, upserts, and deletes need a row ID or filter. Store workflow state with `$getWorkflowStaticData('global')` or `$getWorkflowStaticData('node')`. Successful runs save changed state. Concurrent state changes produce an error instead of overwriting another run. Item Lists can remove duplicates across successful executions.

New temporary files have ownership markers. The app checks unused files at startup and once each day. Clear history also checks files. The default retention period is seven days. Settings can run the same check. Saved workflows, versions, executions, state, and table rows keep referenced files. Source files, unmarked files, symlinks, and modified files are not removed. A file check waits for a later pass when execution is active.

## Code structure

The frontend uses `useWorkflowEditor` for graph state, selection, history, and node changes. React Flow nodes and edges are the canonical graph. Workflow metadata does not store another graph. `useExecution` owns requests, progress events, cancellation, and result signatures. `useWorkflows` owns saved workflows, persistence, import, export, and navigation. `App.tsx` composes these owners and renders the UI.

The Wails `App` initializes the application and exposes native and storage actions. `execution.Service` owns manual execution, cached input checks, child workflow calls, history, and automatic error routing. The engine owns graph validation and scheduling. It calls the workflow runner through an interface.

The trigger manager owns cron and watcher lifecycle. Its webhook server owns HTTP startup, request parsing, authentication, response data, and manual webhook listeners. All automatic triggers use the execution service.
