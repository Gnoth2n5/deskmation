# Handoff Report: Milestone 0 Workflow Connection Preservation (F0.1, F0.2, F0.3)

**Agent:** `explorer_m0_1`  
**Working Directory:** `/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/explorer_m0_1/`  
**Handoff Type:** Hard (Task complete)  
**Recipient:** Orchestrator (`2dfca92d-3efb-4ac0-bbb4-d944b535830c`)

---

## 1. Observation

1. **`deskmation/frontend/src/App.tsx` (Lines 164–180):**
   ```typescript
   164:   const getSerializedWorkflow = useCallback((): Workflow => {
   165:     const newConnections: Record<string, Record<string, any[][]>> = {};
   166:     edges.forEach((edge) => {
   167:       const outputIndex = edge.sourceHandle === 'output-1' ? 1 : 0;
   168:       if (!newConnections[edge.source]) {
   169:         newConnections[edge.source] = { main: [] };
   170:       }
   171:       while (newConnections[edge.source].main.length <= outputIndex) {
   172:         newConnections[edge.source].main.push([]);
   173:       }
   174:       newConnections[edge.source].main[outputIndex].push({
   175:         node: edge.target,
   176:         type: 'main',
   177:         index: 0,
   178:       });
   179:     });
   ```
   At line 167, the output port index is evaluated with `edge.sourceHandle === 'output-1' ? 1 : 0`.

2. **`deskmation/frontend/src/App.tsx` (Lines 136–155):**
   ```typescript
   136:     const flowEdges: Edge[] = [];
   137:     Object.entries(wf.connections || {}).forEach(([sourceNode, outputMap]) => {
   138:       Object.entries(outputMap).forEach(([outputType, targetLists]) => {
   139:         targetLists.forEach((targets, outputIndex) => {
   140:           targets.forEach((target) => {
   141:             flowEdges.push({
   142:               id: `e-${sourceNode}-${outputIndex}-${target.node}`,
   143:               source: sourceNode,
   144:               sourceHandle: `output-${outputIndex}`,
   145:               target: target.node,
   146:               animated: true,
   147:               style: {
   148:                 stroke: outputIndex === 1 ? '#f43f5e' : '#38bdf8',
   149:                 strokeWidth: 2,
   150:               },
   151:             });
   152:           });
   153:         });
   154:       });
   155:     });
   ```
   Deserialization iterates over `targetLists` and generates `sourceHandle: "output-${outputIndex}"`.

3. **`deskmation/frontend/src/nodes/CustomNode.tsx` (Lines 263–275):**
   ```typescript
   263:     {['0', '1', '2', '3', 'fallback'].map((port, idx) => (
   264:       <div key={port} className="relative flex items-center">
   265:         <Handle
   266:           type="source"
   267:           position={Position.Right}
   268:           id={`output-${idx}`}
   269:           className="!w-2.5 !h-2.5 !bg-amber-500 !border-2 !border-slate-900 transition-transform hover:scale-125"
   270:         />
   ```
   Switch node renders 5 output handles with IDs `output-0`, `output-1`, `output-2`, `output-3`, `output-4`.

4. **`deskmation/internal/model/workflow.go` (Lines 59–61):**
   ```go
   59: // Connections đại diện cho đồ thị liên kết giữa các node (SourceNodeID -> OutputType -> TargetList)
   60: type Connections map[string]map[string][][]ConnectionTarget
   ```
   Backend Go data model expects a map of source ID to category map, containing slices of slices of `ConnectionTarget`.

5. **`deskmation/internal/core/engine.go` (Lines 184–197):**
   ```go
   184: 		if typeConnections, ok := wf.Connections[currNodeID]; ok {
   185: 			for _, targetLists := range typeConnections {
   186: 				for outputIdx, targets := range targetLists {
   187: 					// Chỉ kích hoạt nhánh này nếu cổng ra đó có dữ liệu (theo chuẩn n8n)
   188: 					if outputIdx < len(outputData) && len(outputData[outputIdx]) > 0 {
   189: 						for _, t := range targets {
   190: 							if !visited[t.Node] {
   191: 								queue = append(queue, t.Node)
   192: 							}
   193: 						}
   194: 					}
   195: 				}
   196: 			}
   197: 		}
   ```
   Downstream node queuing relies on matching `outputIdx` in `targetLists` with `outputData[outputIdx]`.

---

## 2. Logic Chain

1. **Step 1 (Root Cause Identification):**
   Observation 1 shows that in `App.tsx:167`, any `sourceHandle` other than `'output-1'` evaluates to `0`.
   Therefore, when a user connects wires from `output-2`, `output-3`, or `output-4` on a Switch node (Observation 3), `outputIndex` is set to `0`.

2. **Step 2 (Topological Collapse upon Serialization):**
   In `App.tsx:174`, all connection targets with `outputIndex = 0` are appended to `newConnections[edge.source].main[0]`.
   Outputs 2, 3, and 4 are not serialized into their respective index slots in `main`. Instead, they are collapsed into `main[0]`.

3. **Step 3 (Engine Execution Failure):**
   When the workflow is saved and executed in the Go backend, Observation 5 shows the engine checks `outputIdx < len(outputData) && len(outputData[outputIdx]) > 0`.
   If a Switch node emits items to Case 2 (`outputData[2]`), the engine looks for targets in `targetLists[2]`. Because the targets were saved in `targetLists[0]`, `targetLists[2]` is empty or non-existent, and the downstream branch never executes.

4. **Step 4 (Restoration Mismatch upon Deserialization):**
   When the workflow is reloaded into Canvas, Observation 2 shows that `App.tsx:144` creates edges with `sourceHandle: "output-${outputIndex}"`.
   Because all targets were saved in `main[0]`, all edges are reconstructed with `sourceHandle: "output-0"`. Wires connected to ports 2, 3, and 4 physically move to port 0 on the UI.

5. **Step 5 (Sparse Array Invariant):**
   Observation 4 and Observation 5 require that if only `output-4` is connected, slots 0, 1, 2, and 3 must exist as empty arrays `[]` in `main`. If sparse arrays were not preserved, `outputIdx` in Go would shift (e.g. index 4 would become index 0), breaking execution.

6. **Step 6 (Solution & Refactoring Design):**
   Replacing line 167 with a dedicated parser `getOutputIndex` (`/^output-(\d+)$/`) and encapsulating serialization/deserialization in `connectionUtils.ts` guarantees exact index preservation for all multi-port nodes (Switch 0-4, IF 0-1) and restores full round-trip integrity.

---

## 3. Caveats

1. **CustomNode Dynamic Handles (F0.4):**
   While `connectionUtils.ts` handles any arbitrary numeric index $\ge 0$, `CustomNode.tsx` currently hardcodes Switch to ports `[0, 1, 2, 3, 'fallback']` (Observation 3). Full dynamic output rendering from `descriptor.outputs` will be completed under companion feature F0.4.
2. **Vitest Setup (C6):**
   `deskmation/frontend/package.json` does not yet have `vitest` in `devDependencies`. The developer implementing Milestone 0 will add minimal vitest configuration to run the round-trip test suite.

---

## 4. Conclusion

1. The data loss bug in Milestone 0 is completely localized to `App.tsx:167`.
2. The complete architecture and implementation for `deskmation/frontend/src/editor/connectionUtils.ts` has been designed and specified in `connection_report.md`:
   - `getOutputIndex(sourceHandle?: string | null): number`: Robust regex extraction, defaults invalid/empty to 0.
   - `serializeConnections(edges: Edge[]): Connections`: Preserves sparse intermediate arrays `[]`, prevents duplicate targets.
   - `deserializeConnections(connections?: Connections | null): Edge[]`: Deterministic `output-${outputIndex}` reconstruction, standard edge styling.
   - `getEdgeStrokeColor(outputIndex: number): string`: Shared styling logic.
3. The refactoring plan for `App.tsx` replaces inline logic in `loadWorkflowToCanvas` and `getSerializedWorkflow`, making the code clean, modular, and 100% testable.
4. Comprehensive Vitest test suite is authored in `connection_report.md` covering all acceptance criteria for F0.1, F0.2, F0.3, and F0.5.

---

## 5. Verification Method

1. **Codebase Inspection:**
   - Review `deskmation/frontend/src/App.tsx:167` to verify the root cause defect.
   - Review `deskmation/internal/core/engine.go:183-197` to verify the backend indexing invariant.
2. **Automated Unit Testing (Once Implemented):**
   - Command:
     ```bash
     pnpm --dir deskmation/frontend exec vitest run src/editor/__tests__/connectionUtils.test.ts
     ```
   - Verifies 100% pass of round-trip tests for Switch (0-4), IF (0-1), and sparse ports.
3. **Frontend Build Verification:**
   - Command:
     ```bash
     pnpm --dir deskmation/frontend build
     ```
   - Must compile with 0 TypeScript/Vite errors.
4. **Invalidation Conditions:**
   - Any modification to `sourceHandle` format away from `output-${index}` in `CustomNode.tsx`.
   - Any breaking modification to `model.Connections` in backend Go.
