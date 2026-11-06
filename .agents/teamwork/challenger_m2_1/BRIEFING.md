# Phase 2 browser challenge

## Scope
Check F2.1 through F2.4 in the browser. Keep production source unchanged.

## Method
Use the installed Python Playwright package and cached Chromium browser.
Run the Vite development server on loopback.
Use a fresh browser context and test-owned workflow data.
Use Wails mocks to supply descriptors and workflow persistence.

## Checks
- First fit uses zoom bounds from 0.2 to 0.9.
- Reopening a workflow restores its own viewport.
- Fit View persists its final transform.
- Delete and Backspace remove selected nodes and edges.
- Text input does not trigger graph deletion.
- Node drag and connection remain usable.
- Catalog drop uses the restored transform.

## Limits
This checks Chromium. It does not check the native Wails WebView.
