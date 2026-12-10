This review covers the Deskmation node editor. It compares the rendered UI with the n8n source in this checkout. The main gaps affect node setup, data mapping, and error feedback.

The findings below describe the UI before the fixes. The fixes are complete. The final checks passed: 21 frontend tests, HTTP Request backend tests, the Vite build, and Chromium interaction checks. [Updated HTTP form](after/http-default.png). [Updated Code editor](after/code-editor.png). [Updated Webhook](after/webhook.png).

The browser checks used Chromium with production React components. Native calls used test responses. The checks covered HTTP Request, Webhook Trigger, Form Trigger, Set Fields, and Code. Screenshots use 1440 by 900 unless the file name gives another size. This is a local source comparison. It does not compare the latest hosted n8n release.

Fix findings 1 and 2 first. They affect the basic trigger test flow. Findings 3 through 8 affect common node setup tasks. Finding 9 affects labels and form density.

1. **[P1] Webhook and Form parameters collapse to 8 px.** [Source](/home/v25050017/project/other/n8napp/n8n-app-desktop/deskmation/frontend/src/components/editor/NodeEditor.tsx:341). [Webhook screenshot](webhook-layout.png). [Form screenshot](form-layout.png).

   What this is: The node editor has five grid columns. They hold Input, a divider, Parameters, a divider, and Output.

   Problem: When the native API returns the trigger URL, the URL label becomes a sixth grid child. Parameters moves into the 8 px divider column. Output moves to a second row. The browser reproduced this in both trigger nodes.

   Fix: Put the URL inside the Parameters column. Keep the same five direct grid children. Check both trigger nodes after the native URL response.

   If we skip it: Users cannot read or edit the trigger parameters on a desktop screen.

2. **[P1] The Webhook test action has no test URL.** [UI source](/home/v25050017/project/other/n8napp/n8n-app-desktop/deskmation/frontend/src/components/editor/NodeEditor.tsx:66). [Backend route](/home/v25050017/project/other/n8napp/n8n-app-desktop/deskmation/internal/trigger/webhook.go:125).

   What this is: The node has a Listen for test event button. It displays only a Published trigger URL.

   Problem: The displayed URL uses `/webhook/my-webhook`. The test listener receives requests at `/webhook-test/my-webhook`. A user who copies the visible URL does not send the event to the test listener. The label correctly says Published, but the UI provides no URL for the test action.

   Fix: Show separate Test URL and Production URL controls. Add a copy action. Keep each URL with its related action. [n8n reference](/home/v25050017/project/other/n8napp/n8n-app-desktop/packages/frontend/editor-ui/src/features/ndv/settings/components/NodeWebhooks.vue:39).

   If we skip it: A test listener keeps waiting when the user sends a request to the visible published URL.

3. **[P2] Six credential selectors hide the basic HTTP controls.** [Source](/home/v25050017/project/other/n8napp/n8n-app-desktop/deskmation/frontend/src/components/PropertyPanel.tsx:116). [Screenshot](http-default.png).

   What this is: HTTP Request lists all six supported credential types before URL and Method.

   Problem: A simple unauthenticated GET shows six No credential selectors. URL starts below the visible form area. Labels such as `httpBearer` expose internal type names. Users must scroll before they can change the endpoint.

   Fix: Use an Authentication selector. Show the matching credential control after the user selects a type. Use the credential display names. Put URL and Method near the top. Preserve all saved credential keys when reading existing workflows. [n8n reference](/home/v25050017/project/other/n8napp/n8n-app-desktop/packages/nodes-base/nodes/HttpRequest/V3/Description.ts:89).

   If we skip it: A common HTTP setup takes extra scrolling and forces users to read irrelevant choices.

4. **[P2] HTTP pagination fields remain visible when pagination is off.** [Source](/home/v25050017/project/other/n8napp/n8n-app-desktop/deskmation/internal/nodes/httprequest/schema.go:241). [Screenshot](http-options.png).

   What this is: The GET form has 20 visible parameter fields. Its content is 3106 px high in a 733 px scroll area.

   Problem: Pagination mode, parameter, start, step, cursor path, and interval have no display conditions. They appear when Auto-Pagination is false. The cursor and offset controls also appear together. Query, header rows, and raw header JSON all appear in the basic form.

   Fix: Use the existing displayOptions for pagination and its selected mode. Group optional HTTP controls. Make the raw JSON header editor an explicit alternative to the row editor. Preserve the values of hidden fields. Regenerate the node catalog after schema changes. [n8n reference](/home/v25050017/project/other/n8napp/n8n-app-desktop/packages/nodes-base/nodes/HttpRequest/V3/Description.ts:194).

   If we skip it: Users can edit settings that do not affect the current request. A basic setup remains longer than four visible form areas.

5. **[P2] Key-value rows bypass the expression controls.** [Row source](/home/v25050017/project/other/n8napp/n8n-app-desktop/deskmation/frontend/src/components/FixedCollection.tsx:47). [Form caller](/home/v25050017/project/other/n8napp/n8n-app-desktop/deskmation/frontend/src/components/DynamicForm.tsx:196). [Screenshot](http-key-value.png).

   What this is: HTTP query parameters, HTTP headers, and Set Fields use the same key-value row component.

   Problem: The value input is plain text. A value such as `{{ $json.user.id }}` has no Fixed/Expression switch, field picker, or result preview. Those controls exist for normal parameters. The row inputs also have no individual accessible labels.

   Fix: Reuse ParameterField for each value. Pass the existing expression context. Add labels for the name and value inputs. Keep the current saved row format.

   If we skip it: Users must type expressions by hand in the places where they most often map input data. They can check errors only after execution.

6. **[P2] Nested input fields cannot be selected for mapping.** [Data view](/home/v25050017/project/other/n8napp/n8n-app-desktop/deskmation/frontend/src/components/editor/DataPane.tsx:100). [Suggestions](/home/v25050017/project/other/n8napp/n8n-app-desktop/deskmation/frontend/src/components/ExpressionField.tsx:87). [Screenshot](code-editor.png).

   What this is: The input pane shows Table or JSON. The field picker lists only top-level keys.

   Problem: For `{ user: { profile: { email: 'user@example.com' } } }`, the table shows the user object as one JSON string. The picker suggests `$json.user`. It does not suggest `$json.user.profile.email`. The input pane has no field insertion or drag action.

   Fix: Add a field tree with an insert action. Use that tree to supply nested paths to the existing expression picker. Connect drag mapping after the insertion flow works. [n8n reference](/home/v25050017/project/other/n8napp/n8n-app-desktop/packages/frontend/editor-ui/src/features/ndv/panel/components/InputPanel.vue:190).

   If we skip it: Users must read nested JSON and type each data path. This slows common tasks with API responses.

7. **[P2] Code uses a small plain textarea.** [Source](/home/v25050017/project/other/n8napp/n8n-app-desktop/deskmation/frontend/src/components/DynamicForm.tsx:248). [Screenshot](code-editor.png). [1280 px screenshot](code-1280.png).

   What this is: Code and JSON share the textarea branch in DynamicForm.

   Problem: Code starts in a 512 by 232 px textarea at 1440 by 900. It has no line numbers, syntax help, completion, or expanded editor. At 1280 by 720, it is 448 px wide. The user can resize its height, but the node editor provides no way to expand it across the available space.

   Fix: Use a dedicated Code editor with an expand action. Reuse the editor dependencies already available in the workspace. Keep the current jsCode parameter and execution contract. [n8n reference](/home/v25050017/project/other/n8napp/n8n-app-desktop/packages/frontend/editor-ui/src/features/shared/editors/components/CodeNodeEditor/CodeNodeEditor.vue:65).

   If we skip it: Users must debug scripts in a small text field without code editing support.

8. **[P2] Validation does not take users to the invalid field.** [Source](/home/v25050017/project/other/n8napp/n8n-app-desktop/deskmation/frontend/src/components/editor/NodeEditor.tsx:196). [Screenshot](http-validation.png).

   What this is: Execute step collects validation messages in a global alert.

   Problem: With an empty URL, the alert says URL is required. Focus stays on Execute step. The URL input remains below the visible scroll area. No field has aria-invalid or a field-specific error message.

   Fix: Keep the field path with each validation error. Show the error beside that field. Set aria-invalid and aria-describedby. Scroll to and focus the first invalid control. [n8n reference](/home/v25050017/project/other/n8napp/n8n-app-desktop/packages/frontend/editor-ui/src/features/ndv/parameters/components/ParameterInput.vue:675).

   If we skip it: Users see an error but must search the long form for the control that needs a change.

9. **[P2] Set Fields presents assignments as rules.** [Source](/home/v25050017/project/other/n8napp/n8n-app-desktop/deskmation/frontend/src/components/DynamicForm.tsx:114). [Screenshot](set-assignments.png).

   What this is: Every collection uses Rule and Add rule. Set Fields exposes key-value rows, raw JSON, and typed assignments in the same form.

   Problem: Adding a typed field shows Rule1 and Add rule. The same language appears for Form fields. A typed assignment takes separate Name, Type, and Value sections. Users must choose among three field entry mechanisms without a clear primary path.

   Fix: Use collection labels from the descriptor. Use Add field for assignments and form fields. Make typed assignments the primary Set Fields input. Keep the old parameter values and expose the existing raw JSON path as an explicit mode. [n8n reference](/home/v25050017/project/other/n8napp/n8n-app-desktop/packages/frontend/editor-ui/src/features/ndv/parameters/components/AssignmentCollection/Assignment.vue:217).

   If we skip it: Users must learn generic rule controls to perform a simple field assignment.

Verdict: Fix 1 and 2 first. Then simplify HTTP setup and complete expression support in shared value controls. Keep the existing three-pane layout, execution handlers, and workflow parameter formats.

Browser checks passed. They confirmed the grid geometry, default form contents, key-value control gap, collection labels, and validation focus. No browser page errors occurred. [Measurements](browser-findings.json). The review did not change product code.

The focused Vitest checks passed: 3 files and 7 tests. They cover form utilities, expression insertion and preview ordering, and data display. They do not check browser grid layout. Command: `pnpm --dir deskmation/frontend test src/editor/__tests__/formUtils.test.ts src/editor/__tests__/expressions.test.tsx src/editor/__tests__/dataPane.test.tsx --maxWorkers=1`.

Not checked: Native Wails execution, real webhook delivery, credential storage, or assistive technology. Full lint, type checks, and repository test suites remain for CI. Changes to form presentation must preserve saved parameters and credentials.
