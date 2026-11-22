# Findings

- The working tree was clean at review start.
- The browser frontend uses the generated node catalog. Native execution requires Wails.
- NodeEditor uses a three-column grid. It inserts a trigger URL label as another grid child before PropertyPanel.
- PropertyPanel also runs inside RightDock. RightDock does not pass expressionContext to it.
- DataPane supports Table and JSON. It has no field mapping actions.
- FixedCollection uses plain text inputs. It does not use ParameterField.
- DynamicForm uses a plain textarea for Code and JSON.
- These are candidates. Check them before reporting them as findings.

## Browser checks

- Rendered production components with the installed Chromium and Playwright packages. The harness mocks native calls. It does not execute workflows.
- Webhook has six grid children in five columns. Parameters gets an 8 px column. Output moves to a second row.
- Webhook displays a production /webhook/ URL next to the test listener action. The backend test route uses /webhook-test/.
- HTTP Request shows six credential selectors and 20 parameter fields by default. The scroll area is 733 px high. Its content is 3106 px high.
- Pagination mode, parameter, start, step, and cursor fields appear when Auto-Pagination is false.
- Key-value fields have no expression controls or input labels. At 1440 px they do not overflow.
- Typed assignments show Rule and Add rule.
- Code renders a textarea. Its size is 512 by 232 px at 1440 by 900. It is 448 px wide at 1280 by 720.
- Browser checks reported no page errors.
- RightDock details is not reached by the current production selection handlers. Do not report its missing expression context as a user-facing issue.
- Validation shows URL is required in a global alert. Focus stays on Execute step. The URL input is below the visible scroll area. No control has aria-invalid.
- Form Trigger has the same 8 px Parameters issue.
- The focused form, expression, and data display tests passed: 3 files, 7 tests.

## Fix verification

- The trigger grid has five children. Parameters is 546 px wide at 1440 by 900.
- The Webhook test URL uses /webhook-test/. The copy action uses that URL.
- HTTP Request displays Method, URL, Authentication, and collapsed optional groups in the first visible form area.
- The form keeps unknown parameters and old credential combinations during an unrelated edit.
- Schema fields include nested object paths. Buttons insert fields into the selected parameter. Drag mapping works in Chromium.
- Key-value expressions show previews. Adding or deleting another row keeps the current row data.
- Code supports line numbers, syntax colors, completion, undo, and expansion.
- The final browser run produced no page errors.
- The array schema uses the first array item as its sample. Users can still enter other paths manually.
