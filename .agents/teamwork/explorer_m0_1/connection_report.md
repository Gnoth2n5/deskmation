# Technical Analysis & Architectural Design Report: Workflow Connection Preservation (Milestone 0: F0.1, F0.2, F0.3)

**Author:** `explorer_m0_1` (Teamwork Explorer)  
**Date:** 2026-11-03  
**Target Module:** `deskmation/frontend/src/editor/connectionUtils.ts` & `deskmation/frontend/src/App.tsx`  
**Referenced Documents:**
- `.agents/teamwork/ORIGINAL_REQUEST.md`
- `PROJECT.md`
- `.agents/teamwork/spec_miner_survey/spec_report.md`
- `.agents/teamwork/explorer_survey_1/architecture_report.md`

---

## 1. Executive Summary

In Milestone 0 (Phase 0), the top priority is **Workflow Data Preservation**. Currently, the Deskmation Canvas Editor exhibits a severe defect during connection serialization:
In `deskmation/frontend/src/App.tsx:167`, the output port index is extracted via:
```typescript
const outputIndex = edge.sourceHandle === 'output-1' ? 1 : 0;
```
This binary ternary operator truncates all output port indices $\ge 2$ to `0`. Consequently:
- Any node with multiple branches (such as `SwitchNode` with outputs 0, 1, 2, 3, 4) loses its branch topology when saved. Wires connected to ports 2, 3, and 4 are collapsed into port 0 upon save.
- When reloaded, `deserializeConnections` creates edges attached to `output-0`.
- During backend execution in Go (`internal/core/engine.go:183-197`), downstream nodes mapped to ports 2, 3, or 4 are never triggered, causing complete workflow failure.

This report delivers:
1. A forensic code-level analysis of `App.tsx` lines 124–190 and backend execution invariants.
2. The production-ready design and complete implementation of `deskmation/frontend/src/editor/connectionUtils.ts` covering **F0.1** (`getOutputIndex`), **F0.2** (`serializeConnections`), and **F0.3** (`deserializeConnections`).
3. An exact refactoring plan for `App.tsx` to eliminate inline serialization/deserialization code.
4. Comprehensive unit test specifications for round-trip validation (**F0.5**).

---

## 2. Forensic Code Analysis of `App.tsx` (Lines 124–190)

### 2.1. Deserialization: `loadWorkflowToCanvas` (Lines 125–161)

```typescript
// App.tsx: lines 125-161
const loadWorkflowToCanvas = useCallback((wf: Workflow) => {
  const flowNodes: Node[] = (wf.nodes || []).map((n) => ({
    id: n.id,
    type: 'custom',
    position: { x: n.position.x, y: n.position.y },
    data: {
      nodeData: n,
      status: undefined,
    },
  }));

  const flowEdges: Edge[] = [];
  Object.entries(wf.connections || {}).forEach(([sourceNode, outputMap]) => {
    Object.entries(outputMap).forEach(([outputType, targetLists]) => {
      targetLists.forEach((targets, outputIndex) => {
        targets.forEach((target) => {
          flowEdges.push({
            id: `e-${sourceNode}-${outputIndex}-${target.node}`,
            source: sourceNode,
            sourceHandle: `output-${outputIndex}`,
            target: target.node,
            animated: true,
            style: {
              stroke: outputIndex === 1 ? '#f43f5e' : '#38bdf8',
              strokeWidth: 2,
            },
          });
        });
      });
    });
  });

  setNodes(flowNodes);
  setEdges(flowEdges);
  setSelectedNode(null);
  setExecutionResult(null);
}, []);
```

#### Observations & Evaluation:
1. **Handle Naming Convention:**
   `sourceHandle` is deterministically constructed as `output-${outputIndex}` (e.g. `output-0`, `output-1`, `output-4`).
2. **Handle Match in `CustomNode.tsx`:**
   In `nodes/CustomNode.tsx:268`, handle IDs are rendered dynamically:
   - For Switch: `id={'output-${idx}'}` for `idx` in `[0, 1, 2, 3, 4]`.
   - For IF: `id="output-0"` (true branch) and `id="output-1"` (false branch).
   - For generic nodes: `id="output-0"`.
   React Flow matches `edge.sourceHandle` directly to `<Handle id="...">`.
3. **Sparse Array Handling:**
   `targetLists.forEach((targets, outputIndex) => ...)` skips empty slots (`[]`) naturally. If `targetLists` has `[[], [], [], [], [{ node: "node_2", ... }]]`, only `outputIndex = 4` invokes the inner loop and pushes an edge with `sourceHandle: "output-4"`.
4. **Deficiencies:**
   - Coupling: Connection deserialization is embedded directly inside `App.tsx` instead of a standalone testable utility.
   - Type Safety: Does not enforce type checking against the `Connections` interface.

---

### 2.2. Serialization: `getSerializedWorkflow` (Lines 164–190)

```typescript
// App.tsx: lines 164-180
const getSerializedWorkflow = useCallback((): Workflow => {
  const newConnections: Record<string, Record<string, any[][]>> = {};
  edges.forEach((edge) => {
    const outputIndex = edge.sourceHandle === 'output-1' ? 1 : 0; // <-- ROOT CAUSE DEFECT!
    if (!newConnections[edge.source]) {
      newConnections[edge.source] = { main: [] };
    }
    while (newConnections[edge.source].main.length <= outputIndex) {
      newConnections[edge.source].main.push([]);
    }
    newConnections[edge.source].main[outputIndex].push({
      node: edge.target,
      type: 'main',
      index: 0,
    });
  });

  return {
    ...workflow,
    nodes: nodes.map((n) => ({
      ...((n.data as any)?.nodeData || {}),
      position: n.position,
    })),
    connections: newConnections,
    updatedAt: new Date().toISOString(),
  };
}, [edges, nodes, workflow]);
```

#### Root Cause Breakdown:
1. **The Defect at Line 167:**
   ```typescript
   const outputIndex = edge.sourceHandle === 'output-1' ? 1 : 0;
   ```
   When `edge.sourceHandle` is:
   - `"output-0"` $\rightarrow$ `outputIndex = 0` (correct)
   - `"output-1"` $\rightarrow$ `outputIndex = 1` (correct)
   - `"output-2"` $\rightarrow$ `outputIndex = 0` (**BUG!**)
   - `"output-3"` $\rightarrow$ `outputIndex = 0` (**BUG!**)
   - `"output-4"` $\rightarrow$ `outputIndex = 0` (**BUG!**)
   - `null` / `undefined` $\rightarrow$ `outputIndex = 0` (correct fallback)

2. **Impact on Multi-Port Nodes (Switch, Multi-Condition Logic):**
   - In Switch nodes, users wire outputs:
     - Case 0 (`output-0`)
     - Case 1 (`output-1`)
     - Case 2 (`output-2`)
     - Case 3 (`output-3`)
     - Fallback / Default (`output-4`)
   - Upon save (`handleSaveWorkflow:318`), export (`handleExportWorkflow:352`), or test execution (`handleRunWorkflow:496`), `getSerializedWorkflow()` runs.
   - All connections on ports 2, 3, and 4 are forced to `outputIndex = 0`.
   - The saved JSON connections for the Switch node become:
     ```json
     {
       "switch_1": {
         "main": [
           [
             {"node": "target_case_0", "type": "main", "index": 0},
             {"node": "target_case_2", "type": "main", "index": 0},
             {"node": "target_case_3", "type": "main", "index": 0},
             {"node": "target_fallback", "type": "main", "index": 0}
           ],
           [
             {"node": "target_case_1", "type": "main", "index": 0}
           ]
         ]
       }
     }
     ```
   - When this workflow is reopened, lines 136-155 deserialize all 4 targets from `main[0]` into `output-0`! All wires now originate from the top port.

3. **Backend Execution Breakdown (`deskmation/internal/core/engine.go`):**
   Let us inspect lines 183–197 of the Go execution engine:
   ```go
   // Kích hoạt các node tiếp theo DỰA TRÊN CỔNG RA CÓ DỮ LIỆU
   if typeConnections, ok := wf.Connections[currNodeID]; ok {
       for _, targetLists := range typeConnections {
           for outputIdx, targets := range targetLists {
               // Chỉ kích hoạt nhánh này nếu cổng ra đó có dữ liệu (theo chuẩn n8n)
               if outputIdx < len(outputData) && len(outputData[outputIdx]) > 0 {
                   for _, t := range targets {
                       if !visited[t.Node] {
                           queue = append(queue, t.Node)
                       }
                   }
               }
           }
       }
   }
   ```
   - When a Switch node executes and condition matches Case 2, its handler produces `outputData` where `outputData[2]` contains data items, while `outputData[0]` is empty.
   - The Go engine inspects `targetLists`:
     - At `outputIdx = 0`: `len(outputData[0]) == 0` $\rightarrow$ does NOT trigger.
     - At `outputIdx = 2`: `outputIdx >= len(targetLists)` or `targetLists[2]` is empty $\rightarrow$ NO target nodes exist!
   - Result: Execution halts unexpectedly. Downstream workflows for Case 2, 3, and Fallback never execute!

4. **Sparse Array Allocation Mechanism:**
   The `while (length <= outputIndex) push([])` pattern in lines 171–173 was designed precisely to support sparse output indices. Because `outputIndex` was clamped to 0 or 1, the while loop never expanded beyond length 2.

---

## 3. Technical Requirements & Contract Specifications

From `PROJECT.md` §Interface Contracts and `spec_report.md` §3:

### 3.1. Interface Contract
```typescript
import { Edge } from '@xyflow/react';
import { Connections } from '../types/workflow';

export function getOutputIndex(sourceHandle?: string | null): number;
export function serializeConnections(edges: Edge[]): Connections;
export function deserializeConnections(connections?: Connections | null): Edge[];
export function getEdgeStrokeColor(outputIndex: number): string;
```

### 3.2. Behavioral Requirements
1. **`getOutputIndex(sourceHandle?: string | null): number` (Feature F0.1):**
   - Must match pattern `/^output-(\d+)$/`.
   - Must parse integer and verify `Number.isSafeInteger(index) && index >= 0`.
   - Must return default `0` for `null`, `undefined`, empty string `""`, non-matching strings (e.g. `"output-"`, `"output-abc"`, `"input-1"`, `"random"`).
   - Must never throw an exception or return `NaN`.

2. **`serializeConnections(edges: Edge[]): Connections` (Feature F0.2):**
   - Must produce standard n8n-compatible `Connections` structure: `Record<string, Record<string, ConnectionTarget[][]>>`.
   - Output category must default to `'main'`.
   - Must preserve sparse array indexing: if only `output-4` is connected, indices 0, 1, 2, 3 must be empty arrays `[]`, and index 4 contains `[{ node: target, type: 'main', index: 0 }]`.
   - Must prevent duplicate connection targets for the same output index (`targetList.some(...)`).
   - Must handle empty or invalid edge arrays gracefully by returning `{}`.

3. **`deserializeConnections(connections?: Connections | null): Edge[]` (Feature F0.3):**
   - Must iterate across `sourceNode`, `outputType`, `targetLists`, `outputIndex`, and `targets`.
   - Must generate edge ID with format: `e-${sourceNode}-${outputIndex}-${target.node}`.
   - Must set `sourceHandle` to `output-${outputIndex}`.
   - Must set `animated: true`.
   - Must assign edge styling: `stroke: outputIndex === 1 ? '#f43f5e' : '#38bdf8'`, `strokeWidth: 2`.
   - Must return `[]` when `connections` is `null`, `undefined`, empty, or malformed.

---

## 4. Complete Implementation: `src/editor/connectionUtils.ts`

The complete implementation ready for placement in `deskmation/frontend/src/editor/connectionUtils.ts`:

```typescript
/**
 * deskmation/frontend/src/editor/connectionUtils.ts
 *
 * Tiện ích chuẩn hóa Serialization và Deserialization kết nối giữa React Flow và Workflow Model.
 * Tuân thủ cấu trúc chuẩn n8n và bảo toàn toàn vẹn output index cho Switch (0-4), IF (0-1) và các node đa luồng.
 */

import { Edge } from '@xyflow/react';
import { Connections, ConnectionTarget } from '../types/workflow';

/**
 * Trả về màu stroke chuẩn cho edge dựa vào outputIndex.
 * - outputIndex === 1: màu đỏ (#f43f5e) - đại diện cho nhánh False của IF.
 * - outputIndex !== 1: màu xanh neon (#38bdf8) - mặc định cho True / Main / Switch ports.
 */
export function getEdgeStrokeColor(outputIndex: number): string {
  return outputIndex === 1 ? '#f43f5e' : '#38bdf8';
}

/**
 * F0.1: Trích xuất chỉ số output port (outputIndex) từ sourceHandle.
 *
 * Định dạng chuẩn: `output-${index}` (ví dụ: "output-0", "output-1", "output-4").
 * Trả về default 0 nếu handle là null, undefined, rỗng hoặc không khớp định dạng.
 *
 * @param sourceHandle Chuỗi handle đầu ra từ React Flow edge (ví dụ "output-0", "output-4")
 * @returns Chỉ số integer >= 0 của output port
 */
export function getOutputIndex(sourceHandle?: string | null): number {
  if (!sourceHandle || typeof sourceHandle !== 'string') {
    return 0;
  }

  const match = sourceHandle.match(/^output-(\d+)$/);
  if (!match) {
    return 0;
  }

  const index = parseInt(match[1], 10);
  return Number.isSafeInteger(index) && index >= 0 ? index : 0;
}

/**
 * F0.2: Chuyển đổi danh sách React Flow Edges thành cấu trúc Connections chuẩn n8n.
 *
 * Cấu trúc n8n:
 * Connections = Record<sourceNodeId, Record<category, ConnectionTarget[][]>>
 * Trong đó category mặc định là "main".
 * Mảng ngoài là danh sách các output ports (theo outputIndex).
 * Mảng trong là danh sách các target nodes nối tới output port đó.
 *
 * Đảm bảo bảo toàn sparse array: Nếu chỉ có output 4 được nối, các vị trí 0, 1, 2, 3
 * sẽ là các mảng rỗng [] để giữ nguyên vị trí index trong Go engine và n8n schema.
 *
 * @param edges Danh sách edges từ React Flow canvas
 * @returns Đối tượng Connections hoàn chỉnh
 */
export function serializeConnections(edges: Edge[]): Connections {
  const connections: Connections = {};

  if (!Array.isArray(edges) || edges.length === 0) {
    return connections;
  }

  for (const edge of edges) {
    if (!edge.source || !edge.target) {
      continue;
    }

    const outputIndex = getOutputIndex(edge.sourceHandle);
    const sourceId = edge.source;

    if (!connections[sourceId]) {
      connections[sourceId] = { main: [] };
    }

    const sourceMain = connections[sourceId].main;

    // Mở rộng mảng bằng các mảng rỗng [] cho các slot trung gian chưa kết nối
    while (sourceMain.length <= outputIndex) {
      sourceMain.push([]);
    }

    const targetList = sourceMain[outputIndex];

    // Phòng ngừa trùng lặp kết nối giữa cùng source port và target node
    const exists = targetList.some(
      (target) =>
        target.node === edge.target &&
        target.type === 'main' &&
        target.index === 0
    );

    if (!exists) {
      targetList.push({
        node: edge.target,
        type: 'main',
        index: 0,
      });
    }
  }

  return connections;
}

/**
 * F0.3: Tái tạo danh sách React Flow Edges từ đối tượng Connections của Workflow.
 *
 * Duyệt qua từng source node, category ("main"), và từng outputIndex trong targetLists,
 * sinh ra các edge với `sourceHandle: "output-${outputIndex}"` và gán style màu sắc thích hợp.
 *
 * @param connections Đối tượng Connections từ Workflow nạp vào
 * @returns Mảng Edge[] sẵn sàng đưa vào React Flow state
 */
export function deserializeConnections(connections?: Connections | null): Edge[] {
  const edges: Edge[] = [];

  if (!connections || typeof connections !== 'object') {
    return edges;
  }

  for (const [sourceNode, outputMap] of Object.entries(connections)) {
    if (!outputMap || typeof outputMap !== 'object') {
      continue;
    }

    for (const [outputType, targetLists] of Object.entries(outputMap)) {
      if (!Array.isArray(targetLists)) {
        continue;
      }

      targetLists.forEach((targets, outputIndex) => {
        if (!Array.isArray(targets)) {
          return;
        }

        targets.forEach((target) => {
          if (!target || !target.node) {
            return;
          }

          edges.push({
            id: `e-${sourceNode}-${outputIndex}-${target.node}`,
            source: sourceNode,
            sourceHandle: `output-${outputIndex}`,
            target: target.node,
            animated: true,
            style: {
              stroke: getEdgeStrokeColor(outputIndex),
              strokeWidth: 2,
            },
          });
        });
      });
    }
  }

  return edges;
}
```

---

## 5. Modifications Required in `App.tsx`

To integrate `connectionUtils.ts`, four precise modifications are required in `deskmation/frontend/src/App.tsx`:

### Modification 1: Add Imports (Top of File)

```diff
--- a/deskmation/frontend/src/App.tsx
+++ b/deskmation/frontend/src/App.tsx
@@ -27,6 +27,11 @@ import {
   AppView,
 } from './types/workflow';
+import {
+  serializeConnections,
+  deserializeConnections,
+  getEdgeStrokeColor,
+  getOutputIndex,
+} from './editor/connectionUtils';
```

### Modification 2: Refactor `loadWorkflowToCanvas` (Lines 125–161)

Eliminate inline edge generation loops; delegate entirely to `deserializeConnections`:

```diff
--- a/deskmation/frontend/src/App.tsx
+++ b/deskmation/frontend/src/App.tsx
@@ -124,37 +124,19 @@
   // Convert Workflow Model to React Flow Nodes & Edges
   const loadWorkflowToCanvas = useCallback((wf: Workflow) => {
     const flowNodes: Node[] = (wf.nodes || []).map((n) => ({
       id: n.id,
       type: 'custom',
       position: { x: n.position.x, y: n.position.y },
       data: {
         nodeData: n,
         status: undefined,
       },
     }));

-    const flowEdges: Edge[] = [];
-    Object.entries(wf.connections || {}).forEach(([sourceNode, outputMap]) => {
-      Object.entries(outputMap).forEach(([outputType, targetLists]) => {
-        targetLists.forEach((targets, outputIndex) => {
-          targets.forEach((target) => {
-            flowEdges.push({
-              id: `e-${sourceNode}-${outputIndex}-${target.node}`,
-              source: sourceNode,
-              sourceHandle: `output-${outputIndex}`,
-              target: target.node,
-              animated: true,
-              style: {
-                stroke: outputIndex === 1 ? '#f43f5e' : '#38bdf8',
-                strokeWidth: 2,
-              },
-            });
-          });
-        });
-      });
-    });
+    const flowEdges: Edge[] = deserializeConnections(wf.connections);

     setNodes(flowNodes);
     setEdges(flowEdges);
     setSelectedNode(null);
     setExecutionResult(null);
   }, []);
```

### Modification 3: Refactor `getSerializedWorkflow` (Lines 164–190)

Replace buggy manual loop and `edge.sourceHandle === 'output-1' ? 1 : 0` with `serializeConnections(edges)`:

```diff
--- a/deskmation/frontend/src/App.tsx
+++ b/deskmation/frontend/src/App.tsx
@@ -163,30 +145,17 @@
   // Serialize current canvas state to Workflow object
   const getSerializedWorkflow = useCallback((): Workflow => {
-    const newConnections: Record<string, Record<string, any[][]>> = {};
-    edges.forEach((edge) => {
-      const outputIndex = edge.sourceHandle === 'output-1' ? 1 : 0;
-      if (!newConnections[edge.source]) {
-        newConnections[edge.source] = { main: [] };
-      }
-      while (newConnections[edge.source].main.length <= outputIndex) {
-        newConnections[edge.source].main.push([]);
-      }
-      newConnections[edge.source].main[outputIndex].push({
-        node: edge.target,
-        type: 'main',
-        index: 0,
-      });
-    });
-
     return {
       ...workflow,
       nodes: nodes.map((n) => ({
         ...((n.data as any)?.nodeData || {}),
         position: n.position,
       })),
-      connections: newConnections,
+      connections: serializeConnections(edges),
       updatedAt: new Date().toISOString(),
     };
   }, [edges, nodes, workflow]);
```

### Modification 4: Harmonize `onConnect` (Lines 401–419)

Use `getOutputIndex` and `getEdgeStrokeColor` in `onConnect` for styling consistency:

```diff
--- a/deskmation/frontend/src/App.tsx
+++ b/deskmation/frontend/src/App.tsx
@@ -401,17 +370,17 @@
   const onConnect: OnConnect = useCallback(
     (connection) => {
-      const isFalseBranch = connection.sourceHandle === 'output-1';
+      const outputIndex = getOutputIndex(connection.sourceHandle);
       setEdges((eds) =>
         addEdge(
           {
             ...connection,
             animated: true,
             style: {
-              stroke: isFalseBranch ? '#f43f5e' : '#38bdf8',
+              stroke: getEdgeStrokeColor(outputIndex),
               strokeWidth: 2,
             },
           },
           eds
         )
       );
     },
     []
   );
```

---

## 6. Complete Unit Test Specification (`connectionUtils.test.ts`)

To satisfy **F0.5** and ensure round-trip test verification (`pnpm --dir deskmation/frontend exec vitest run`), the test suite `deskmation/frontend/src/editor/__tests__/connectionUtils.test.ts` should be structured as follows:

```typescript
import { describe, it, expect } from 'vitest';
import { Edge } from '@xyflow/react';
import {
  getOutputIndex,
  serializeConnections,
  deserializeConnections,
  getEdgeStrokeColor,
} from '../connectionUtils';
import { Connections } from '../../types/workflow';

describe('connectionUtils', () => {
  describe('getOutputIndex (F0.1)', () => {
    it('correctly parses valid output handles', () => {
      expect(getOutputIndex('output-0')).toBe(0);
      expect(getOutputIndex('output-1')).toBe(1);
      expect(getOutputIndex('output-2')).toBe(2);
      expect(getOutputIndex('output-3')).toBe(3);
      expect(getOutputIndex('output-4')).toBe(4);
      expect(getOutputIndex('output-10')).toBe(10);
    });

    it('falls back to 0 for null, undefined, or empty values', () => {
      expect(getOutputIndex(null)).toBe(0);
      expect(getOutputIndex(undefined)).toBe(0);
      expect(getOutputIndex('')).toBe(0);
    });

    it('falls back to 0 for invalid, non-matching, or malformed strings', () => {
      expect(getOutputIndex('output-')).toBe(0);
      expect(getOutputIndex('output-abc')).toBe(0);
      expect(getOutputIndex('input-1')).toBe(0);
      expect(getOutputIndex('main-0')).toBe(0);
      expect(getOutputIndex('output--5')).toBe(0);
    });
  });

  describe('serializeConnections (F0.2)', () => {
    it('returns empty object when edges array is empty or invalid', () => {
      expect(serializeConnections([])).toEqual({});
      expect(serializeConnections(null as any)).toEqual({});
    });

    it('serializes single edge with output-0', () => {
      const edges: Edge[] = [
        {
          id: 'e1',
          source: 'nodeA',
          sourceHandle: 'output-0',
          target: 'nodeB',
        },
      ];

      const expected: Connections = {
        nodeA: {
          main: [[{ node: 'nodeB', type: 'main', index: 0 }]],
        },
      };

      expect(serializeConnections(edges)).toEqual(expected);
    });

    it('serializes IF node with output-0 and output-1 branches', () => {
      const edges: Edge[] = [
        {
          id: 'e1',
          source: 'ifNode',
          sourceHandle: 'output-0',
          target: 'trueTarget',
        },
        {
          id: 'e2',
          source: 'ifNode',
          sourceHandle: 'output-1',
          target: 'falseTarget',
        },
      ];

      const expected: Connections = {
        ifNode: {
          main: [
            [{ node: 'trueTarget', type: 'main', index: 0 }],
            [{ node: 'falseTarget', type: 'main', index: 0 }],
          ],
        },
      };

      expect(serializeConnections(edges)).toEqual(expected);
    });

    it('serializes Switch node with all 5 outputs (0, 1, 2, 3, 4)', () => {
      const edges: Edge[] = [
        { id: 'e0', source: 'switch1', sourceHandle: 'output-0', target: 't0' },
        { id: 'e1', source: 'switch1', sourceHandle: 'output-1', target: 't1' },
        { id: 'e2', source: 'switch1', sourceHandle: 'output-2', target: 't2' },
        { id: 'e3', source: 'switch1', sourceHandle: 'output-3', target: 't3' },
        { id: 'e4', source: 'switch1', sourceHandle: 'output-4', target: 't4' },
      ];

      const expected: Connections = {
        switch1: {
          main: [
            [{ node: 't0', type: 'main', index: 0 }],
            [{ node: 't1', type: 'main', index: 0 }],
            [{ node: 't2', type: 'main', index: 0 }],
            [{ node: 't3', type: 'main', index: 0 }],
            [{ node: 't4', type: 'main', index: 0 }],
          ],
        },
      };

      expect(serializeConnections(edges)).toEqual(expected);
    });

    it('preserves sparse arrays when intermediate outputs are unconnected', () => {
      const edges: Edge[] = [
        {
          id: 'e4',
          source: 'switch1',
          sourceHandle: 'output-4',
          target: 'fallbackTarget',
        },
      ];

      const expected: Connections = {
        switch1: {
          main: [
            [], // index 0 empty
            [], // index 1 empty
            [], // index 2 empty
            [], // index 3 empty
            [{ node: 'fallbackTarget', type: 'main', index: 0 }], // index 4
          ],
        },
      };

      expect(serializeConnections(edges)).toEqual(expected);
    });

    it('supports multiple targets connected to the same output handle (fan-out)', () => {
      const edges: Edge[] = [
        { id: 'e1', source: 'src', sourceHandle: 'output-0', target: 'dst1' },
        { id: 'e2', source: 'src', sourceHandle: 'output-0', target: 'dst2' },
      ];

      const result = serializeConnections(edges);
      expect(result.src.main[0]).toHaveLength(2);
      expect(result.src.main[0][0].node).toBe('dst1');
      expect(result.src.main[0][1].node).toBe('dst2');
    });

    it('prevents duplicate connections on the same port and target', () => {
      const edges: Edge[] = [
        { id: 'e1', source: 'src', sourceHandle: 'output-0', target: 'dst' },
        { id: 'e2', source: 'src', sourceHandle: 'output-0', target: 'dst' },
      ];

      const result = serializeConnections(edges);
      expect(result.src.main[0]).toHaveLength(1);
    });
  });

  describe('deserializeConnections (F0.3)', () => {
    it('returns empty array when connections is empty or null', () => {
      expect(deserializeConnections({})).toEqual([]);
      expect(deserializeConnections(null)).toEqual([]);
      expect(deserializeConnections(undefined)).toEqual([]);
    });

    it('reconstructs React Flow edges with exact output handles', () => {
      const connections: Connections = {
        switch1: {
          main: [
            [{ node: 't0', type: 'main', index: 0 }],
            [{ node: 't1', type: 'main', index: 0 }],
            [],
            [],
            [{ node: 't4', type: 'main', index: 0 }],
          ],
        },
      };

      const edges = deserializeConnections(connections);
      expect(edges).toHaveLength(3);

      expect(edges[0]).toMatchObject({
        id: 'e-switch1-0-t0',
        source: 'switch1',
        sourceHandle: 'output-0',
        target: 't0',
        style: { stroke: '#38bdf8' },
      });

      expect(edges[1]).toMatchObject({
        id: 'e-switch1-1-t1',
        source: 'switch1',
        sourceHandle: 'output-1',
        target: 't1',
        style: { stroke: '#f43f5e' },
      });

      expect(edges[2]).toMatchObject({
        id: 'e-switch1-4-t4',
        source: 'switch1',
        sourceHandle: 'output-4',
        target: 't4',
        style: { stroke: '#38bdf8' },
      });
    });
  });

  describe('Round-Trip Connection Preservation (F0.5)', () => {
    it('preserves Switch 0-4 connections through full serialize -> deserialize cycle', () => {
      const initialEdges: Edge[] = [
        { id: 'e-sw-0-t0', source: 'sw', sourceHandle: 'output-0', target: 't0' },
        { id: 'e-sw-1-t1', source: 'sw', sourceHandle: 'output-1', target: 't1' },
        { id: 'e-sw-2-t2', source: 'sw', sourceHandle: 'output-2', target: 't2' },
        { id: 'e-sw-3-t3', source: 'sw', sourceHandle: 'output-3', target: 't3' },
        { id: 'e-sw-4-t4', source: 'sw', sourceHandle: 'output-4', target: 't4' },
      ];

      const serialized = serializeConnections(initialEdges);
      const deserialized = deserializeConnections(serialized);

      expect(deserialized).toHaveLength(5);
      for (let i = 0; i <= 4; i++) {
        const edge = deserialized.find((e) => e.target === `t${i}`);
        expect(edge).toBeDefined();
        expect(edge?.sourceHandle).toBe(`output-${i}`);
      }
    });

    it('preserves IF 0-1 connections through round-trip', () => {
      const initialEdges: Edge[] = [
        { id: 'e-if-0-true', source: 'ifNode', sourceHandle: 'output-0', target: 'trueNode' },
        { id: 'e-if-1-false', source: 'ifNode', sourceHandle: 'output-1', target: 'falseNode' },
      ];

      const serialized = serializeConnections(initialEdges);
      const deserialized = deserializeConnections(serialized);

      expect(deserialized).toHaveLength(2);
      expect(deserialized.find((e) => e.target === 'trueNode')?.sourceHandle).toBe('output-0');
      expect(deserialized.find((e) => e.target === 'falseNode')?.sourceHandle).toBe('output-1');
    });

    it('preserves isolated sparse output-4 through round-trip', () => {
      const initialEdges: Edge[] = [
        { id: 'e-sw-4-isolated', source: 'sw', sourceHandle: 'output-4', target: 'targetFallback' },
      ];

      const serialized = serializeConnections(initialEdges);
      const deserialized = deserializeConnections(serialized);

      expect(deserialized).toHaveLength(1);
      expect(deserialized[0].sourceHandle).toBe('output-4');
      expect(deserialized[0].target).toBe('targetFallback');
    });
  });
});
```

---

## 7. Verification Method

To verify these findings and ensure complete compliance:
1. **Source Inspection:**
   - Verify `App.tsx:167`: Confirm line `const outputIndex = edge.sourceHandle === 'output-1' ? 1 : 0;` exists and causes the defect.
   - Verify `internal/core/engine.go:183-197`: Confirm Go engine requires exact array index matching between `outputData` and `targetLists`.
2. **Implementation Verification:**
   - Implement `deskmation/frontend/src/editor/connectionUtils.ts`.
   - Implement `deskmation/frontend/src/editor/__tests__/connectionUtils.test.ts`.
   - Run tests:
     ```bash
     pnpm --dir deskmation/frontend exec vitest run
     ```
3. **Build Integrity Verification:**
   - Verify frontend compiles cleanly:
     ```bash
     pnpm --dir deskmation/frontend build
     ```
4. **Invalidation Conditions:**
   - If `sourceHandle` format changes from `output-${index}` in `CustomNode.tsx` without updating `getOutputIndex`.
   - If backend Go model modifies `Connections map[string]map[string][][]ConnectionTarget`.

---

## 8. Summary Table of Milestone 0 Connection Features

| Feature ID | Scope | Input | Output | Invariant / Key Rule |
|---|---|---|---|---|
| **F0.1** | `getOutputIndex` | `sourceHandle: string \| null \| undefined` | `number` (0, 1, 2, 3, 4...) | Regex `/^output-(\d+)$/`, defaults invalid/empty to 0, never throws. |
| **F0.2** | `serializeConnections` | `edges: Edge[]` | `Connections` | Pads intermediate slots with `[]` for sparse connections, avoids duplicate targets. |
| **F0.3** | `deserializeConnections` | `connections: Connections` | `Edge[]` | Deterministic `sourceHandle: output-${outputIndex}`, stroke `#f43f5e` for index 1, `#38bdf8` otherwise. |
| **F0.4** | Dynamic Handles | `NodeDescriptor.outputs` | `<Handle />` in `CustomNode.tsx` | Driven by descriptor outputs array (handled in companion task). |
| **F0.5** | Round-Trip Suite | Unit test suite | Pass/Fail report | Validates Switch (0-4), IF (0-1), sparse ports via Vitest. |
