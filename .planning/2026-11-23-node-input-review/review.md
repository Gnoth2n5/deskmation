# Deskmation node input review

What this review covers: All 38 registered desktop nodes and their parameter forms. The catalog has 286 top-level parameter definitions. Conditional fields and collapsed sections reduce the number shown at one time.

The review assumes one desktop user who builds workflows with multiple items. It covers configuration usability and the execution branches connected to these fields. Product code has not changed.

## Must fix

1. **Crypto runs a hash when the user selects Base64 with binary input.**
   - What this is: The node offers hash, HMAC, Base64 encode, and Base64 decode. The binary input switch remains available for all actions.
   - Problem: The binary branch runs before the action switch. The runtime probe encoded a file containing `hello`. It returned a SHA-256 digest instead of `aGVsbG8=`. See [execute.go](../../deskmation/internal/nodes/crypto/execute.go:66) and [runtime evidence](runtime-findings.json).
   - Fix: Show binary input only for hash and HMAC with the current implementation. Reject an unsupported saved action and input combination in execution. Keep valid saved hash settings.
   - If we skip it: The node returns the wrong content without an error.

2. **Date & Time hides fields that control Round a date.**
   - What this is: Round uses the selected unit and output format.
   - Problem: The schema hides both fields in `roundDate`. The same date rounds to midnight with `days` and to 12:00 with `hours`. Users cannot select these values in the Round form. See [schema.go](../../deskmation/internal/nodes/datetime/schema.go:70), [execution](../../deskmation/internal/nodes/datetime/execute.go:244), and [runtime evidence](runtime-findings.json).
   - Fix: Show Unit and Output Format for Round. Offer only supported round units: seconds, minutes, hours, and days. Show Custom Format only when the current action uses an output format.
   - If we skip it: Hidden settings from a previous action determine the result. The form cannot explain or change that result.

3. **Merge lets users configure extra inputs for joins that require two.**
   - What this is: Append and SQL accept two to eight inputs. Field and position joins accept two.
   - Problem: Number of inputs remains editable for every mode. Canvas also creates ports from that value. A field join with three inputs fails in execution. See [node.go](../../deskmation/internal/nodes/merge/node.go:23), [execution](../../deskmation/internal/nodes/merge/node.go:48), and [canvas ports](../../deskmation/frontend/src/editor/nodePorts.ts:37).
   - Fix: Offer Number of inputs only for Append and SQL. Apply the two-input rule to the form, ports, and graph validation. Preserve existing connections until the user accepts a mode change that removes ports.
   - If we skip it: A configuration accepted by the form stops the workflow at execution.

## Should fix

4. **HTTP Request has two body switches and two upload sources without a clear choice.**
   - What this is: Send Body and Send Binary can both be enabled. An upload can use a local path or an input binary field.
   - Problem: Binary takes precedence and ignores the ordinary body. A non-empty file path takes precedence over the binary field. Both pairs remain editable. Request batch settings also remain visible when the node uses only the first item. See [body execution](../../deskmation/internal/nodes/httprequest/execute.go:161), [batch execution](../../deskmation/internal/nodes/httprequest/execute.go:30), and [body form](../../deskmation/frontend/src/components/PropertyPanel.tsx:109).
   - Fix: Use one body choice: None, JSON, Text, URL-encoded form, or File upload. For upload, show a source choice and one source field. Show batches only for Each Item. Show batch interval only when batching is enabled. Keep the existing collapsed sections.
   - If we skip it: Users can enter content or pacing settings that have no effect.

5. **HTTP Request exposes request retries and whole-node retries under similar names.**
   - What this is: Parameters has Retry on Fail. Settings also has Retry on Failure.
   - Problem: The first retries a request. The second runs the complete handler again. With multiple items or pages, this can repeat successful work. See [request retries](../../deskmation/internal/nodes/httprequest/execute.go:214), [shared settings](../../deskmation/frontend/src/components/PropertyPanel.tsx:346), and [engine retries](../../deskmation/internal/core/engine.go:675).
   - Fix: Keep one primary request retry section. Label any whole-node retry as a separate advanced action that repeats all requests. Do not map one setting onto the other without preserving its scope. Keep rate-limit retries in Slack, Discord, and Telegram separate; they use service delays.
   - If we skip it: Two switches can multiply attempts and repeat successful requests.

6. **Webhook response forms show content fields that the selected mode does not use.**
   - What this is: Webhook Trigger has a response mode and type. Respond to Webhook has a response type.
   - Problem: Respond to Webhook always shows JSON, text, and binary fields. Webhook Trigger still shows text and binary fields in Execution Results and Respond to Webhook modes. Custom responses parse the JSON body before selecting text or binary. See [Respond schema and execution](../../deskmation/internal/nodes/respondwebhook/node.go:15) and [Webhook execution](../../deskmation/internal/trigger/webhook.go:319).
   - Fix: Show one content field for the selected type. Show custom response options only in Custom mode. Keep the status code for Execution Results and Custom. Let the response node own it in Node mode. Evaluate only the selected content field.
   - If we skip it: Users fill fields that do not affect the response. A stale JSON body can also stop a text or binary response.

7. **Webhook and database forms still expose competing connection fields.**
   - What this is: Nodes can use saved credentials or inline parameters.
   - Problem: Webhook shows both credential selectors even with Authentication set to None. Header credentials do not hide inline `name` and `value`. MySQL and PostgreSQL keep the connection string and TLS fields visible after credential selection. An inline connection string overrides a saved credential. See [PropertyPanel](../../deskmation/frontend/src/components/PropertyPanel.tsx:50), [MySQL](../../deskmation/internal/nodes/mysql/execute.go:17), [PostgreSQL](../../deskmation/internal/nodes/postgres/execute.go:18), and [Webhook authentication](../../deskmation/internal/trigger/webhook.go:390).
   - Fix: Show only the credential type selected by the authentication method. For databases, choose Saved Credential, Connection String, or Individual Fields. Show only that source. Keep an explicit view for saved configurations that combine sources. Align frontend and backend credential validation.
   - If we skip it: The form can display values that execution ignores or overrides.

8. **Email Send has duplicate TLS controls and too many fields for a basic message.**
   - What this is: The default form shows 16 parameter fields plus a credential selector. The form content is 2,194 px high in a 733 px scroll area.
   - Problem: `secure` overlaps with `tlsMode`. It only affects Automatic mode, but stays visible for every mode and with a saved credential. CC, BCC, Reply To, attachment sources, and transport settings also appear together. See [schema.go](../../deskmation/internal/nodes/emailsend/schema.go:38) and [TLS selection](../../deskmation/internal/nodes/emailsend/execute.go:121).
   - Fix: Use one transport setting in the connection section. Keep To, Subject, Body Format, and Body in the main form. Put sender overrides, extra recipients, and attachments in optional sections. Put both attachment sources in one collection with a source choice per row. Preserve messages that use both sources.
   - If we skip it: Users must scan many fields to send a simple message. Two transport controls can disagree.

9. **Spreadsheet shows read options during writes and a binary field that writes ignore.**
   - What this is: The default form shows all 11 schema fields.
   - Problem: Header Row, Keep Cell Values as Strings, and Excel Range are read options. The binary field is used only to select an input for reads. Writing with `binaryProperty=report` still returns `binary.data`. CSV Encoding is used only for CSV writes. See [source handling](../../deskmation/internal/nodes/spreadsheet/execute.go:62), [output](../../deskmation/internal/nodes/spreadsheet/execute.go:138), and [runtime evidence](runtime-findings.json).
   - Fix: Show fields by operation, format, and source. Show Input Binary Field only for a binary read. For a binary write, show a read-only output field name of `data`. Keep format selection explicit when a binary output has no destination extension. Restrict CSV delimiter checks to CSV execution.
   - If we skip it: Users can edit values that do not change the output. An irrelevant CSV delimiter can also stop an Excel operation.

10. **Data Table shows and validates values during reads and deletes.**
    - What this is: All six fields are visible for every operation.
    - Problem: Values are needed for Insert, Update, and Upsert. Row Limit limits Get results, but does not limit mutations. The node resolves Values for every operation. Storage also validates it before the operation switch. See [node.go](../../deskmation/internal/nodes/datatable/node.go:19) and [storage](../../deskmation/internal/storage/data_tables.go:112).
    - Fix: Show Values only for writes. Show Row Limit only for Get. Evaluate and validate only relevant fields. Group Row ID and Filter as record selection. Keep their combined matching behavior. Insert can also use Row ID for a new ID and Filter to seed values; retain these under explicit insert options.
    - If we skip it: A read or delete can fail because of values that it does not use. The visible limit can imply that it bounds a delete when it does not.

11. **Item Lists has two sort configurations.**
    - What this is: Sort shows Sort Field, Sort Order, Sort Type, and a Sort Fields collection.
    - Problem: When the collection has rows, execution ignores Sort Field and Sort Order. The Summary Field also appears for Count, which does not use it. See [execution](../../deskmation/internal/nodes/itemlists/execute.go:87) and [count](../../deskmation/internal/nodes/itemlists/execute.go:198).
    - Fix: Use one Sort Fields collection. Keep Sort Type as an advanced option. Use the old scalar fields as a fallback when opening an old workflow. Show Summary Field only for Sum.
    - If we skip it: Editing the scalar sort fields can leave the result unchanged.

12. **Set Fields has three ways to assign the same field.**
    - What this is: Typed assignments, Fields List, and JSON Fields can all run.
    - Problem: Fields List runs first, typed assignments run second, and JSON Fields run last. JSON can replace a value set in the main form. The optional section reduces clutter but does not explain precedence. See [execution](../../deskmation/internal/nodes/setfields/execute.go:62) and [form sections](../../deskmation/frontend/src/components/PropertyPanel.tsx:301).
    - Fix: Use typed assignments as the normal editor. Offer a separate JSON editor for new configurations. Keep old combined configurations visible with their current order. Put Include and Exclude fields in one input-field selection section. Preserve their sequence before assignments.
    - If we skip it: A main-form edit can appear to work but get replaced by a field in the optional section.

13. **IF, Filter, and Switch always show comparison values for unary checks.**
    - What this is: A condition row has Field, Operation, Compare Value, Data Type, and Ignore Case.
    - Problem: Exists, Not Exists, Is Empty, and Is Not Empty do not need a comparison value. The shared schema removes its visibility condition. The evaluator still resolves the right side before checking Exists. See [shared schema](../../deskmation/internal/nodes/ifcondition/schema.go:69) and [evaluator](../../deskmation/internal/nodes/ifcondition/typed.go:25).
    - Fix: Hide Compare Value for unary checks. Skip right-side evaluation for these operations. Keep Data Type available for checks that need it. Show Ignore Case only for applicable text comparisons. Apply the change in the shared condition schema.
    - If we skip it: Each row has an unnecessary field. A stale expression in that field can still fail the condition.

## Nice to have

14. **Switch has a selector with one option.**
    - What this is: Mode offers only Rules.
    - Problem: Execution never reads Mode. See [schema.go](../../deskmation/internal/nodes/switchnode/schema.go:9) and [execution](../../deskmation/internal/nodes/switchnode/execute.go:12).
    - Fix: Remove the selector from the form. Retain saved parameters and output indexes. Keep the existing version-aware output fields.
    - If we skip it: Every Switch form has one control that cannot change behavior.

15. **Several nodes can group secondary options without removing them.**
    - What this is: Discord, Slack, Telegram, Local File Trigger, Crypto, HTML Extract, Extract PDF, and Loop expose secondary options in the main form.
    - Problem: A basic task requires a longer scan. For example, Telegram shows nine parameter fields before any optional message options are enabled. See the per-node table and [browser measurements](browser-findings.json).
    - Fix: Keep the task fields first. Put message appearance, reply controls, parsing overrides, page ranges, output naming, and loop limits in collapsed sections. Expand sections with saved values that differ from defaults.
    - If we skip it: The forms remain usable, but basic tasks take more effort to configure.

16. **Duration and schedule controls can form one visual row.**
    - What this is: Wait uses Amount and Unit. Daily and weekly schedules use Hour and Minute.
    - Problem: Related values appear as separate full-width fields. See [Wait schema](../../deskmation/internal/nodes/wait/schema.go:6) and [Schedule schema](../../deskmation/internal/nodes/scheduletrigger/schema.go:39).
    - Fix: Place Amount and Unit together. Offer a time picker for Hour and Minute. Keep the stored values separate. Move the mode selector before its dependent fields in Wait, Compression, HTML Extract, Telegram, and Stop and Error.
    - If we skip it: The form is longer, but the values still have valid and separate meanings.

## Every node

The count is expanded top-level parameter fields / declared top-level fields in the default form. It excludes Node Name, credentials, and shared Settings. A collection counts as one field. A populated condition row adds its own inputs. This is a measured current count, not a proposed target count.

| Node | Count | Recommendation |
| --- | ---: | --- |
| [Code (JavaScript)](../../deskmation/internal/nodes/code/schema.go) | 2 / 2 | Keep Mode and Code. They have different jobs. |
| [Compression](../../deskmation/internal/nodes/compression/schema.go) | 4 / 5 | Put Input Source before its fields. Keep source and destination separate. Binary mode already hides paths. |
| [Crypto](../../deskmation/internal/nodes/crypto/schema.go) | 7 / 9 | Fix the Base64 and binary combination. Group Output Field and Keep Input. |
| [Data Table](../../deskmation/internal/nodes/datatable/node.go) | 6 / 6 | Show Values for writes and Limit for Get. Keep Row ID and Filter semantics. |
| [Date & Time](../../deskmation/internal/nodes/datetime/schema.go) | 6 / 13 | Expose Round Unit and Format. Put Input Format and output options in an optional section. |
| [Desktop Notification](../../deskmation/internal/nodes/desktopnotification/schema.go) | 3 / 3 | Keep Title, Message, and Sound. No duplicate input was found. |
| [Discord](../../deskmation/internal/nodes/discord/schema.go) | 9 / 10 | Keep credential and content first. Group appearance, mentions, attachments, and retries. Keep content and embeds compatible. |
| [Email Send](../../deskmation/internal/nodes/emailsend/schema.go) | 16 / 17 | Combine TLS controls. Group connection, extra recipients, and attachments. |
| [Email Trigger (IMAP)](../../deskmation/internal/nodes/emailtrigger/node.go) | 3 / 3 | Keep Mailbox, Poll Interval, and Mark as Read. They control separate behavior. |
| [Error Trigger](../../deskmation/internal/nodes/errortrigger/node.go) | 0 / 0 | Keep the form minimal. |
| [Execute Command](../../deskmation/internal/nodes/executecommand/schema.go) | 5 / 5 | Keep Command first. Group Shell, Folder, and Timeout. Clarify Allow Non-zero Exit separately from shared On Error. |
| [Execute Workflow](../../deskmation/internal/nodes/executeworkflow/node.go) | 1 / 1 | Keep workflow selection. |
| [Extract PDF](../../deskmation/internal/nodes/extractpdf/node.go) | 4 / 5 | Keep the source selector. Put First and Last Page together in an optional page range. |
| [File System](../../deskmation/internal/nodes/filesystem/schema.go) | 3 / 6 | Keep conditional operation fields. Put execution mode in an advanced section. Keep copy paths separate. |
| [Filter](../../deskmation/internal/nodes/filter/schema.go) | 2 / 2 | Hide Compare Value for unary operations. Group applicable text options per row. |
| [Form Trigger](../../deskmation/internal/nodes/formtrigger/node.go) | 3 / 3 | Keep Path, Title, and Fields. A field name and its label may differ. |
| [HTML Extract](../../deskmation/internal/nodes/htmlextract/schema.go) | 5 / 7 | Put Source before its input field. Group Trim and Missing Match. Keep custom attributes conditional. |
| [HTTP Request](../../deskmation/internal/nodes/httprequest/schema.go) | 2 / 34 | Keep existing collapsed sections. Use one body choice, one upload source, and clearer retry scopes. |
| [If Condition](../../deskmation/internal/nodes/ifcondition/schema.go) | 2 / 2 | Apply the shared unary condition fix. Keep AND/OR available for multiple conditions. |
| [Item Lists](../../deskmation/internal/nodes/itemlists/schema.go) | 3 / 15 | Use one sort collection. Hide Summary Field for Count. Keep operation-specific fields. |
| [Local File Trigger](../../deskmation/internal/nodes/localfiletrigger/schema.go) | 6 / 7 | Keep Folder and Events first. Group include/exclude patterns, recursive settings, and debounce. Do not merge inclusion and exclusion rules. |
| [Loop Over Items](../../deskmation/internal/nodes/loop/node.go) | 3 / 3 | Keep Batch Size first. Group Maximum Iterations and Reset. Retain both behaviors. |
| [Manual Trigger](../../deskmation/internal/nodes/manualtrigger/schema.go) | 0 / 0 | Keep the form minimal. |
| [Merge](../../deskmation/internal/nodes/merge/node.go) | 4 / 7 | Restrict input count by mode. Replace the old unmatched switch with one Join choice for new configurations. Keep two match-key fields. |
| [MySQL](../../deskmation/internal/nodes/mysql/schema.go) | 12 / 18 | Show one connection source. Group Query Parameters, Batching, and Large Number Format. Keep CRUD fields conditional. |
| [PostgreSQL](../../deskmation/internal/nodes/postgres/schema.go) | 12 / 18 | Use the same connection layout as MySQL. Keep SSL with the selected source. |
| [Respond to Webhook](../../deskmation/internal/nodes/respondwebhook/node.go) | 6 / 6 | Show one content field by response type. Put status and headers in response options. |
| [Schedule Trigger](../../deskmation/internal/nodes/scheduletrigger/schema.go) | 2 / 6 | Keep rule-based visibility. Combine Hour and Minute visually. Show weekday names. Keep Timezone available. |
| [Set Fields](../../deskmation/internal/nodes/setfields/schema.go) | 2 / 6 | Use typed assignments as the main editor. Preserve and explain old combined editors. Group input-field selection. |
| [Slack](../../deskmation/internal/nodes/slack/schema.go) | 7 / 7 | Keep credential and Text first. Group Blocks and legacy appearance overrides. Keep Text with Blocks and rate-limit retries. |
| [Spreadsheet File](../../deskmation/internal/nodes/spreadsheet/schema.go) | 11 / 11 | Filter fields by read/write, format, and source. Remove the ignored input binary field from writes. |
| [SQLite](../../deskmation/internal/nodes/sqlite/schema.go) | 6 / 12 | Keep Database Path, Operation, and task fields. Group Query Parameters, Batching, and Large Number Format. |
| [Stop and Error](../../deskmation/internal/nodes/stopanderror/schema.go) | 2 / 3 | Put Error Type first. Keep one conditional message or object field. |
| [Switch](../../deskmation/internal/nodes/switchnode/schema.go) | 3 / 3 | Remove the single-option Mode. Apply the shared condition fix. Retain branch migration behavior. |
| [Telegram](../../deskmation/internal/nodes/telegram/schema.go) | 9 / 10 | Put Operation before Text. Label Text as Caption for files. Group parse mode, replies, keyboard, and silent sending. |
| [Wait](../../deskmation/internal/nodes/wait/schema.go) | 3 / 6 | Put Wait For first. Combine duration controls visually. Keep each wait mode separate. |
| [Webhook Trigger](../../deskmation/internal/nodes/webhooktrigger/schema.go) | 9 / 15 | Show credentials by authentication method. Show content by response mode and type. Group response options. |
| [Workflow Input Trigger](../../deskmation/internal/nodes/workflowinput/node.go) | 0 / 0 | Keep the form minimal. |

## Fields to keep separate

- Source Path and Destination Path identify different files.
- Merge Input 1 Field and Input 2 Field can use different keys, such as `customerId` and `id`.
- A form field name is the data key. Its label is the text shown to the person who fills the form.
- Data Table Row ID and Filter currently match together. Insert also uses them to construct a row.
- Plain Text and HTML can form one email. Text can also accompany Slack blocks and Discord embeds.
- A request retry, a whole-node retry, and a rate-limit retry have different scopes.

## Implementation order

1. Fix findings 1, 2, and 3 with focused behavior tests.
2. Add operation-based visibility to response, spreadsheet, table, and condition fields. Skip evaluation of unused fields too.
3. Consolidate body, connection, TLS, sort, and assignment editors. Preserve old saved combinations until an explicit conversion.
4. Apply optional sections and compact rows to the remaining forms. Keep sections with custom saved values easy to find.

## Checks and evidence

- Chromium rendered all 38 default forms and 21 extra states at 1440 by 900. All assertions passed. No page errors occurred. See [browser measurements](browser-findings.json).
- The Go probe ran Crypto, Spreadsheet, and Date & Time. It used temporary source and configuration directories. It removed only those directories. See [runtime evidence](runtime-findings.json).
- Seven existing frontend tests passed in three files: formUtils, nodeFormRegression, and nodeInputs. One worker was used.
- The source schema, form renderer, shared settings, and connected execution branches were read. Database connection precedence and Data Table storage behavior were checked in source.
- Six screenshots are stored beside this report. Examples: [sort inputs](item-lists-sort.png), [spreadsheet write](spreadsheet-write-binary.png), and [binary Base64 form](crypto-base64-binary.png).

Verdict: Fix 1, 2, and 3 first. Then reduce fields by their operation and selected source.

Lean: Remove the unused Switch selector and duplicate editors. Most field reductions can use the existing displayOptions and form sections. No line savings were measured.

Not checked: Native Wails rendering, live external services, a full workflow run for every node, and full repository lint, build, or type checks. No product code changed, so comprehensive checks remain for implementation and CI.
