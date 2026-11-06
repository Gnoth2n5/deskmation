# Findings

- Canvas.tsx already sets first-fit bounds to 0.2 and 0.9.
- Controls does not receive the same fit options.
- Canvas has no viewport storage or workflow ID prop.
- App.tsx owns workflow state. It renders one Canvas in the editor.
- The viewportStorage.ts contract has two published function names.
- The exploration reports propose extra aliases and fallback effects. No current caller needs them.
- The existing Vitest suite uses a Node environment. Tests named e2e include simulated interactions.
- No nested AGENTS.md was found under deskmation.
- The requested teamwork workflow includes an independent review and integrity gate.
- Python Playwright and cached Chromium are available. Challenger m2_1 will test the real editor in a browser.
- The desktop build script copies its output to a Windows app folder by default. Verification will use a test-owned /tmp destination.
- Go and Wails are available on PATH.
- Worker checked React Flow 12.12 source and plans to flush the final viewport on editor unmount.
- Wails config invokes npm for its frontend step. The worker will use the verified pnpm frontend output and skip that repeated step.
- The Vite command refreshed installed dependencies to React Flow 12.12.1 and React 19.3.1. Worker and reviewer were told to check this exact runtime.
- Browser checks found a retained connect-to-create issue. App uses targetHandle input-0, but CustomNode has an unnamed input handle. Worker will fix the mismatched handle.
- Browser checks passed exact viewport restore after first-fit exit and an interrupted pan.
