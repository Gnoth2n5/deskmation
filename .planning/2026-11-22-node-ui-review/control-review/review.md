The current action buttons have suitable desktop target sizes. Fixed and Expression measure 57 by 32 px and 91 by 32 px. Their text is 12 px. The input is 36 px high. Their placement needs another pass.

The findings below describe the controls before the fixes. All six fixes are complete. The final frontend build and 24 tests passed. Chromium verified the compact control, narrow rows, keyboard selection, focus, and read-only output. [New control](after/normal-row.png). [New narrow row](after/narrow-row.png).

The n8n ParameterOptions component sets this selector to 24 px high. It uses a mini segment control in the field wrapper. The wrapper supports label, top, and bottom positions. [n8n source](/home/v25050017/project/other/n8napp/n8n-app-desktop/packages/frontend/editor-ui/src/features/ndv/parameters/components/ParameterOptions.vue:270).

The W3C minimum target criterion uses 24 by 24 CSS px or a listed exception. The enhanced criterion uses 44 by 44 CSS px at Level AAA. The current Fixed/Expression targets meet the minimum size requirement. This does not certify the rest of the UI. [Minimum target size](https://www.w3.org/WAI/WCAG22/Understanding/target-size-minimum.html). [Enhanced target size](https://www.w3.org/WAI/WCAG22/Understanding/target-size-enhanced.html).

Use a compact two-option control with the input wrapper. A 24 to 28 px target height is suitable for this desktop form. Keep the text readable. Keep the selector outside the area used to enter the value. Use layout rules to stack the row when the Parameters pane is narrow. Keep keyboard focus and the selected mode visible. This is a design recommendation. The verified defects follow.

1. The selector overflows a narrow value field. It is 156 px wide. After both data panes are widened, the value field is 84 px wide. The selector then overlaps the Name label. The label reserves 160 px with padding, which cannot solve this case. Move the selector into the input wrapper. Stack Name and Value when the row is narrow. [Source](/home/v25050017/project/other/n8napp/n8n-app-desktop/deskmation/frontend/src/style.css:15). [Screenshot](narrow-row.png).

2. Changing to Expression leaves focus on the Expression button. The user needs another action before typing into the new textarea. Focus the new editor after a pointer activation. Preserve normal keyboard navigation within the selector. [Source](/home/v25050017/project/other/n8napp/n8n-app-desktop/deskmation/frontend/src/components/ExpressionField.tsx:85).

3. The completion list does not scroll with keyboard selection. After 14 ArrowDown presses, the selected option is below the visible list. Its scrollTop remains zero. Scroll the active option into view. [Source](/home/v25050017/project/other/n8napp/n8n-app-desktop/deskmation/frontend/src/components/ExpressionField.tsx:254).

4. Clicking the Code label does not focus the Code editor. The label targets a contenteditable div, which is not a native labelable control. Connect the label action to the editor focus method. Keep the editor's accessible name. [Source](/home/v25050017/project/other/n8napp/n8n-app-desktop/deskmation/frontend/src/components/DynamicForm.tsx:130).

5. Output Schema shows enabled insertion buttons with a grab cursor. It has no insertion callback. Clicking a field does nothing. Render output paths as read-only text. Keep insertion buttons for input mapping. [Source](/home/v25050017/project/other/n8napp/n8n-app-desktop/deskmation/frontend/src/components/editor/DataPane.tsx:112).

6. Some labels and placeholders still describe the implementation. Query Parameters (Key-Value Builder) can become Query parameters. Parameter Name (vd: limit, page) can become limit. Keep these messages in the i18n catalog. Update their schema source before regenerating the catalog. [Source](/home/v25050017/project/other/n8napp/n8n-app-desktop/packages/frontend/@n8n/i18n/src/locales/deskmation.en.json:749).

The browser checks used production React components with mock native responses. They produced no page errors. [Measurements](findings.json). Product code was not changed for this review.

Not checked: Native Wails rendering, screen readers, or full WCAG conformance. The overlap and keyboard issues still need fixes.
