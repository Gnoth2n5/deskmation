# Handoff Report: Dynamic CustomNode Output Handles (Feature F0.4)

**Subagent:** `explorer_m0_2`  
**Parent:** `orchestrator` (`2dfca92d-3efb-4ac0-bbb4-d944b535830c`)  
**Date:** 2026-11-03  
**Status:** Hard Handoff (Investigation Complete)  

---

## 1. Observation

1. **Hardcoded Ports in `CustomNode.tsx` (lines 48–56, 98–150):**
   - Direct quote from lines 48–55:
     ```tsx
     const isTrigger =
       node.nodeData?.type === 'deskmation.manualTrigger' ||
       node.nodeData?.type === 'deskmation.scheduleTrigger' ||
       node.nodeData?.type === 'deskmation.webhookTrigger' ||
       node.nodeData?.type === 'deskmation.localFileTrigger';
     const isIf = node.nodeData?.type === 'deskmation.if';
     const isSwitch = node.nodeData?.type === 'deskmation.switch';
     const isStopAndError = node.nodeData?.type === 'deskmation.stopAndError';
     ```
   - Direct quote from lines 98–114 (Switch):
     ```tsx
     {isStopAndError ? null : isSwitch ? (
       <div className="absolute -right-1.5 top-0 bottom-0 flex flex-col justify-around py-0.5">
         {['0', '1', '2', '3', 'fallback'].map((port, idx) => (
           <div key={port} className="relative flex items-center">
             <Handle
               type="source"
               position={Position.Right}
               id={`output-${idx}`}
               className="!w-2.5 !h-2.5 !bg-amber-500 !border-2 !border-slate-900 transition-transform hover:scale-125"
             />
             <span className="absolute right-2.5 text-[8px] font-semibold text-amber-400 pointer-events-none select-none">
               {port}
             </span>
           </div>
         ))}
       </div>
     ```
   - Direct quote from lines 114–141 (IF):
     Hardcodes two output ports (`output-0` True, `output-1` False) with `!bg-emerald-500` and `!bg-rose-500`.

2. **Missing `descriptor` in `App.tsx` (lines 125–135, 452–478):**
   - Direct quote from lines 126–134 (`loadWorkflowToCanvas`):
     ```tsx
     const flowNodes: Node[] = (wf.nodes || []).map((n) => ({
       id: n.id,
       type: 'custom',
       position: { x: n.position.x, y: n.position.y },
       data: {
         nodeData: n,
         status: undefined,
       },
     }));
     ```
     `data.descriptor` is entirely omitted.
   - Direct quote from lines 452–472 (`handleAddNode`):
     ```tsx
     const desc = descriptors.find((d) => d.type === nodeType);
     ...
     const newFlowNode: Node = {
       id: newId,
       type: 'custom',
       position: newNodeData.position,
       data: {
         nodeData: newNodeData,
       },
     };
     ```
     `desc` is looked up but discarded; not passed into `newFlowNode.data`.

3. **Backend Node Descriptors in `deskmation/internal/nodes/**/node.go`:**
   - Ripgrep search across `deskmation/internal/nodes` for `Outputs:` revealed:
     - 25 standard action and trigger nodes: `Outputs: []string{"main"}`
     - IF node (`deskmation/internal/nodes/ifcondition/node.go:21`): `Outputs: []string{"true", "false"}`
     - Switch node (`deskmation/internal/nodes/switchnode/node.go:21`): `Outputs: []string{"0", "1", "2", "3", "fallback"}`
     - StopAndError node (`deskmation/internal/nodes/stopanderror/node.go:21`): `Outputs: []string{}` (empty array)

4. **Frontend Build Tool Command & Result:**
   - Command: `pnpm --dir deskmation/frontend build`
   - Exit code: `0`
   - Output: `✓ 2233 modules transformed. dist/assets/index-BXrvj3G6.js 504.40 kB. ✓ built in 2.98s`.

---

## 2. Logic Chain

1. **Step 1 (Root Cause of Port Hardcoding):**
   Observation 1 shows `CustomNode.tsx` explicitly inspects `node.nodeData?.type === 'deskmation.switch'` and `node.nodeData?.type === 'deskmation.if'`. It uses literal arrays `['0', '1', '2', '3', 'fallback']` and `['true', 'false']` because `node.data` did not supply a `descriptor` object.

2. **Step 2 (Root Cause of Missing Data):**
   Observation 2 demonstrates that both `loadWorkflowToCanvas` and `handleAddNode` in `App.tsx` construct React Flow nodes without attaching `descriptor` to `node.data`. Therefore, even if `CustomNode.tsx` were modified to look for `data.descriptor`, it would receive `undefined`.

3. **Step 3 (Feasibility of Dynamic Descriptors):**
   Observation 3 confirms that the backend Go implementation of every single node in the registry already exports an `Outputs: []string{...}` array matching the exact ports needed by Switch, IF, standard nodes, and sink nodes.

4. **Step 4 (Descriptor Attachment Strategy):**
   By modifying `loadWorkflowToCanvas` in `App.tsx` to set `descriptor: descriptors.find((d) => d.type === n.type)` and `handleAddNode` to set `descriptor: desc`, `CustomNode.tsx` receives the complete `NodeDescriptor` on every render.
   To prevent asynchronous race conditions where `GetAvailableNodes()` finishes after the canvas has mounted, a reactive `useEffect([descriptors])` in `App.tsx` re-hydrates any existing nodes on the canvas.

5. **Step 5 (Dynamic Handle Architecture):**
   In `CustomNode.tsx`, inspecting `data.descriptor?.outputs`:
   - If `outputs` has length > 1: renders `<Handle>` per entry with `id: output-${index}`, label `outputName`, primary accent (`!bg-emerald-500`, `text-emerald-400`) on `output-0`, and neutral (`!bg-slate-400`, `text-slate-400`) on `output-1..N`.
   - If `outputs` has length 1 (standard nodes with `['main']`): renders a single default `output-0` handle on the right without cluttering the card with the text "main".
   - If `outputs` is an empty array or node is `StopAndError`: renders `null` (no handles).
   - If `outputs` is undefined (descriptor pending): falls back safely to a single default `output-0` handle with `!bg-emerald-500`.

6. **Step 6 (Contract Preservation):**
   All rendered handles use IDs matching `output-${index}` (0, 1, 2, 3, 4). This matches the contract with `connectionUtils.ts` (F0.1 `getOutputIndex` and F0.3 `deserializeConnections`) and preserves backend workflow execution without touching backend schemas.

---

## 3. Caveats

1. **Edge Stroke Color Synchronization:**
   Currently, `App.tsx` (lines 148, 410) hardcodes edge stroke styling based on `outputIndex === 1 ? '#f43f5e' : '#38bdf8'`. When multiple ports (0 to 4) are connected, edges on outputs 2, 3, 4 will default to `#38bdf8`. This is an edge visual styling concern and does not affect handle positioning or data preservation.
2. **Card Height for Large Number of Ports:**
   If a future custom node has 8+ outputs, stacking 8 handles in a 64px card may require dynamic height expansion. For the current 5-port Switch and 2-port IF nodes, the current layout with `py-1 justify-around` fits cleanly.
3. **Trigger Input Handle:**
   In `CustomNode.tsx`, trigger detection was enhanced from hardcoded types to `descriptor?.category === 'trigger'`, with the original 4 trigger types retained as fallback for safety.

---

## 4. Conclusion

1. `App.tsx` must be updated to pass `descriptor` into `node.data` across:
   - `loadWorkflowToCanvas` (line 132)
   - `handleAddNode` (line 470)
   - A reactive `useEffect` on `descriptors` to hydrate nodes loaded before backend initialization completes.
2. `CustomNode.tsx` must be refactored to eliminate hardcoded switch/if strings:
   - Read `data.descriptor?.outputs`.
   - Render multi-port handles dynamically with `id: output-${index}`, label `outputName`, primary accent for index 0, and neutral styling for index 1..N.
   - Suppress handles completely for sink nodes (`StopAndError` and empty outputs).
   - Fallback safely to single `output-0` handle when descriptors are absent.
3. Full design and code snippets are documented in:
   `/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/explorer_m0_2/custom_node_report.md`.

---

## 5. Verification Method

1. **TypeScript & Bundler Verification:**
   Execute:
   ```bash
   pnpm --dir deskmation/frontend build
   ```
   *Expected result:* Exit code `0`, clean production bundle built with no type or compilation errors.

2. **Source Code Inspection:**
   - In `deskmation/frontend/src/nodes/CustomNode.tsx`: Verify lines 48–56 no longer contain `node.nodeData?.type === 'deskmation.switch'` or `isIf` / `isSwitch` branches.
   - In `deskmation/frontend/src/App.tsx`: Verify `loadWorkflowToCanvas` and `handleAddNode` include `descriptor: ...` in `node.data`.

3. **Invalidation Conditions:**
   - Any failure in `pnpm --dir deskmation/frontend build`.
   - Any edge serialization mismatch where `output-${index}` is not generated or parsed correctly.
   - Any runtime regression where Switch nodes do not display all 5 ports or IF does not display 2 ports.
