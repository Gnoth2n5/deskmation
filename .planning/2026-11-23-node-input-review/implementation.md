# Node input fixes

All 16 review findings are addressed. Nodes with no unnecessary fields keep their original forms.

| Review finding | Result |
| --- | --- |
| 1. Crypto binary and Base64 | Unsupported saved combinations return a clear error. The form offers binary input for Hash and HMAC. |
| 2. Round fields | Unit and Format are available. Round offers only supported units. |
| 3. Merge inputs | Form and graph ports follow the selected mode. Connected inputs block a mode change. Joins report data from additional configured inputs. |
| 4. HTTP body and upload | One body choice and one upload source replace competing controls. Saved dynamic body settings remain editable. |
| 5. Retry scopes | Request retries and whole-node retries have separate labels and sections. Rate-limit retries keep their original scope. |
| 6. Webhook responses | JSON, text, and binary forms show only their content field. Execution skips inactive JSON content. |
| 7. Credentials and connection sources | Credential selectors follow authentication. Database sources are explicit. Saved mixed sources remain visible. |
| 8. Email fields | One TLS control and one attachment collection replace duplicate controls. Recipients, sender overrides, and connection settings use optional sections. |
| 9. Spreadsheet options | Read, write, CSV, XLSX, and binary modes show relevant fields. Binary writes show output field data and an explicit format. |
| 10. Data Table fields | Values appear only for writes. Limit appears only for Get. Row ID and Filter keep their combined behavior. |
| 11. Sort fields | One sort collection keeps the old scalar fallback. Count hides its unused field. |
| 12. Field editors | Fields and JSON have separate modes. Saved combined fields keep their order and show an explanation. |
| 13. Condition inputs | Unary checks hide and skip comparison values. Text options appear only when relevant. |
| 14. Switch Mode | The single-option selector is removed from the form. Saved branch indexes remain unchanged. |
| 15. Optional settings | Secondary message, file, output, query, and loop settings use collapsed sections. Custom false values also open their section. |
| 16. Compact controls | Duration and page ranges use responsive rows. Schedules use a time picker and weekday names. Expression-based times keep their original fields. |

Saved parameter keys and credential IDs remain present during unrelated edits. Explicit mode changes select the active values. The new attachment collection does not infer rows from unrelated file paths.

The frontend owns form layout. Runtime schemas own visibility and validation.

## Verification

- All node packages, parameter preparation, core, storage, and trigger tests passed.
- All 84 focused frontend tests passed in 10 files with one worker. They cover forms, validation, expressions, credentials, connections, and workflow editing.
- Chromium checks cover 38 default forms, 21 additional states, source changes, field editor changes, time changes, and narrow layouts.
- The frontend build runs TypeScript and Vite. It passed.
- Generated catalogs, source formatting, focused lint, and whitespace checks passed.

The browser harness replaces native calls. Native Wails rendering and live external services are not covered. Full repository lint and type checks remain for CI. The build retains its existing large-chunk warning.
