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

## Mode selector review

- The user asked whether Fixed/Expression should attach to the input and whether other design rules are still missed.
- The current small button uses a 32 px height and 12 px text. The icon button is 32 by 32 px.
- The mode selector uses absolute positioning in the label row. The label reserves 160 px for it.
- n8n uses ParameterOptions within the field wrapper. It supports several positions and shows controls with field hover or focus.
- The current expression mode change does not focus the new input.
- The completion list changes its selected item without scrolling that item into view.
- Output Schema renders insertion buttons even when it has no insertion callback.
- These source findings need browser checks before they become review findings.

### Verified controls

- n8n ParameterOptions sets its Fixed/Expression segment height to 24 px.
- W3C WCAG 2.2 SC 2.5.8 requires 24 by 24 CSS px targets or a listed exception. SC 2.5.5 uses 44 by 44 CSS px at Level AAA.
- The web tool was unavailable. Fetched the official W3C Understanding pages with urllib instead.
- The browser reproduced selector overflow when both data panes were widened. The value column became smaller than the selector.
- Clicking Expression leaves focus on its button. It does not focus the new textarea.
- After 14 ArrowDown presses, the selected completion was below the visible list. scrollTop stayed at zero.
- The Output Schema field action is enabled and shows a grab cursor. It has no insertion callback.
- Clicking the Code label does not focus the editor. The label has no native control association.
- The HTTP placeholder still uses vd. Query Parameters and Headers still expose Key-Value Builder in their labels.
- The check produced no page errors. Saved measurements and narrow-row.png under control-review/.

### Control fixes

- Each mode option measures 24 px high. The segment is attached to the input border.
- The narrow row stacks Name and Value. The selector stays inside the value field width.
- Pointer mode changes focus the input. Arrow keys keep focus within the radio group.
- Keyboard selection scrolls the active completion into view.
- The Code label focuses the contenteditable editor.
- Output Schema paths are read-only code. Input paths keep their mapping buttons.
- Updated screenshots and measurements are in control-review/after/.
