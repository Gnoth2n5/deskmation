# Báo Cáo Khảo Sát Kiến Trúc Codebase Frontend Deskmation
**Target System:** `deskmation/frontend`  
**Author:** `explorer_survey_1` (Teamwork Explorer)  
**Date:** 2026-11-03  
**Status:** Completed  
**Reference Specs:** `.agents/teamwork/ORIGINAL_REQUEST.md`, `.agents/artifact/ke-hoach-toi-uu-ui-ux.md`

---

## 1. Tổng quan kiến trúc hiện tại của `deskmation/frontend`

`deskmation/frontend` là ứng dụng Single Page Application (SPA) viết bằng **React 19 + TypeScript + Vite + Tailwind CSS v4** và thư viện biểu đồ workflow **`@xyflow/react` v12.12.0** (React Flow). Ứng dụng giao tiếp với backend Go thông qua Wails v2 bridge runtime (`window.go.main.App.*`).

### Cấu trúc thư mục nguồn:
```
deskmation/frontend/src/
├── App.tsx                     # Component điều phối chính, quản lý state workflow & view
├── main.tsx                    # Entry point render DOM
├── style.css                   # Global styles (@import "tailwindcss";)
├── App.css                     # Legacy styles
├── vite-env.d.ts               # Vite type definitions
├── types/
│   └── workflow.ts             # Định nghĩa schema Workflow, NodeDescriptor, Connections
├── components/
│   ├── Canvas.tsx              # Component React Flow canvas
│   ├── Header.tsx              # Top bar trong Editor
│   ├── Sidebar.tsx             # Danh mục node (hiện nằm bên trái)
│   ├── PropertyPanel.tsx       # Slide-over chỉnh sửa node parameters & xem kết quả
│   ├── DynamicForm.tsx         # Render form động dựa trên PropertyDefinition
│   ├── FixedCollection.tsx     # Quản lý danh sách key-value động
│   ├── CredentialsModal.tsx    # Modal quản lý credentials trong Editor
│   ├── SettingsModal.tsx       # Modal cấu hình hệ thống / auto-start trong Editor
│   └── dashboard/
│       ├── DashboardLayout.tsx # Layout chính của Dashboard (Workflows, Executions, Creds, Settings)
│       ├── WorkflowsTab.tsx    # Danh sách workflows, search, import/export
│       ├── ExecutionsTab.tsx   # Lịch sử thực thi
│       ├── CredentialsTab.tsx  # Quản lý credentials bảo mật
│       └── SettingsTab.tsx     # Cài đặt ứng dụng
└── nodes/
    └── CustomNode.tsx          # Node renderer tùy biến cho React Flow
```

---

## 2. Chi tiết khảo sát theo từng khu vực trọng điểm

---

### PHẦN 1: `App.tsx` — Serialization, Deserialization & Bố cục Layout

#### 1.1. Hiện trạng Serialization & Deserialization kết nối (Connections)

##### A. Deserialization (`loadWorkflowToCanvas` — lines 125–161)
- **Signature:** `const loadWorkflowToCanvas = useCallback((wf: Workflow) => void, []);`
- **Cơ chế:**
  - Nhận đối tượng `wf: Workflow`.
  - Biến đổi `wf.nodes` thành `Node[]` của `@xyflow/react`.
  - Lặp qua `wf.connections` (`Record<string, Record<string, ConnectionTarget[][]>>`):
    ```typescript
    // App.tsx: lines 137–155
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
    ```
- **Nhận xét:**
  - Khi load, `sourceHandle` được gán chính xác theo cú pháp `output-${outputIndex}`.
  - Tuy nhiên, màu stroke đang bị hardcode: chỉ xét `outputIndex === 1` gán `#f43f5e` (màu đỏ - nhánh false của IF), còn lại là `#38bdf8` (màu xanh).

##### B. Serialization (`getSerializedWorkflow` — lines 164–190)
- **Signature:** `const getSerializedWorkflow = useCallback((): Workflow => { ... }, [edges, nodes, workflow]);`
- **Code hiện tại (Line 164–180):**
  ```typescript
  const getSerializedWorkflow = useCallback((): Workflow => {
    const newConnections: Record<string, Record<string, any[][]>> = {};
    edges.forEach((edge) => {
      const outputIndex = edge.sourceHandle === 'output-1' ? 1 : 0; // <-- LỖI NGHIÊM TRỌNG TẠI ĐÂY!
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

##### C. Phân tích lỗi bug `output-1`:
1. **Dòng lỗi cốt lõi:** `const outputIndex = edge.sourceHandle === 'output-1' ? 1 : 0;` (Line 167).
2. **Hậu quả trực tiếp:**
   - Nếu `sourceHandle` là `output-0` -> `outputIndex = 0` (đúng).
   - Nếu `sourceHandle` là `output-1` -> `outputIndex = 1` (đúng).
   - Nếu node là `SwitchNode` với các output: `output-2`, `output-3`, `output-4` (hoặc bất kỳ node nào có >2 output):
     - `output-2` -> `outputIndex` bị ép thành `0`!
     - `output-3` -> `outputIndex` bị ép thành `0`!
     - `output-4` -> `outputIndex` bị ép thành `0`!
3. **Hiện tượng khi lưu và tải lại:**
   - Dây nối từ cổng 2, cổng 3, cổng fallback của node Switch sau khi Save và Load lại sẽ bị gộp toàn bộ vào cổng 0 (`output-0`).
   - Workflow bị sai lệch cấu trúc luồng rẽ nhánh, gây hỏng logic thực thi hoàn toàn.
4. **Cơ chế mảng rỗng (sparse outputs):**
   Vòng lặp `while (newConnections[edge.source].main.length <= outputIndex)` đã có cơ chế push mảng rỗng `[]` để giữ index, nhưng vì giá trị `outputIndex` bị ép về 0 nên cơ chế này không bao giờ chạy cho các index >= 2.
5. **Type hygiene:**
   Đang dùng kiểu `any[][]` thay vì `ConnectionTarget[][]` và `Connections` chuẩn n8n đã được định nghĩa trong `src/types/workflow.ts`.

#### 1.2. Cấu trúc Layout hiện tại (`App.tsx` — lines 592–658)

```tsx
<div className="flex flex-1 w-full h-[calc(100vh-3.5rem)] relative overflow-hidden">
  <Sidebar descriptors={descriptors} onAddNode={handleAddNode} />

  <div className="flex-1 flex flex-col relative h-full">
    <Canvas
      nodes={nodes}
      edges={edges}
      onNodesChange={onNodesChange}
      onEdgesChange={onEdgesChange}
      onConnect={onConnect}
      onNodeClick={onNodeClick}
    />

    {/* Slide-over Property Panel */}
    {selectedNode && (
      <PropertyPanel
        node={selectedNode}
        descriptor={descriptors.find((d) => d.type === selectedNode.type)}
        nodeResult={executionResult?.nodeResults?.[selectedNode.id]}
        onClose={() => setSelectedNode(null)}
        onUpdate={handleUpdateNode}
      />
    )}
```

##### Đánh giá Layout & Trạng thái Right Dock:
1. **Sidebar nằm cố định bên trái:**
   - `<Sidebar />` là phần tử đầu tiên trong flex container, render với `w-64 border-r border-slate-800`.
   - Chiếm 256px cố định bên trái Canvas ngay cả khi người dùng không cần thêm node.
2. **PropertyPanel phủ lên Canvas (Absolute Overlay):**
   - Được render điều kiện bên trong vùng Canvas: `{selectedNode && <PropertyPanel ... />}`.
   - Bên trong `PropertyPanel.tsx` (Line 81): `className="absolute right-0 top-0 bottom-0 w-96 bg-slate-900/95 border-l border-slate-800 shadow-2xl backdrop-blur-md flex flex-col z-30 select-none transition-all duration-300"`.
   - Kết quả: Khi chọn 1 node, PropertyPanel mở ra đè lên 384px phía bên phải Canvas, che khuất các node nằm ở khu vực này. Cùng lúc đó, Sidebar bên trái vẫn mở. Người dùng bị kẹp giữa 2 thanh công cụ.
3. **Right Dock State Machine hoàn toàn vắng bóng:**
   - Không có state nào tên là `rightDockMode` hoặc quản lý các trạng thái:
     - `'catalog'` (hiển thị Node Creator)
     - `'details'` (hiển thị PropertyPanel khi chọn node)
     - `'collapsed'` (thu gọn dock để Canvas chiếm 100% diện tích)
   - Canvas không tự động mở rộng (fill width) khi đóng panel, vì Sidebar luôn chiếm chỗ bên trái.

#### 1.3. Cơ chế tạo node (`handleAddNode` — lines 452–478)
```typescript
const handleAddNode = (nodeType: string) => {
  const desc = descriptors.find((d) => d.type === nodeType);
  const newId = `node_${Date.now()}`;
  const newNodeData: WorkflowNode = {
    id: newId,
    name: desc?.name || 'New Node',
    type: nodeType,
    typeVersion: 1,
    position: { x: 300 + Math.random() * 50, y: 200 + Math.random() * 50 },
    parameters: {},
  };
  ...
```
- **Vấn đề tọa độ ngẫu nhiên:** Đang dùng `x: 300 + Math.random() * 50, y: 200 + Math.random() * 50`. Nếu người dùng click thêm nhiều node, các node sẽ rải rác lộn xộn trong vùng hẹp 50px quanh tọa độ (300, 200), không thể đoán trước được vị trí và dễ xếp đè lên nhau.
- **Nguy cơ trùng ID:** `node_${Date.now()}` có thể sinh ID trùng lặp nếu người dùng nhấp đúp nhanh hoặc thực hiện thao tác batch trong cùng 1 millisecond.
- **Không hỗ trợ vị trí từ drag-and-drop:** Hàm này chỉ nhận `nodeType: string`, không nhận tham số vị trí `{ x, y }`.

---

### PHẦN 2: Canvas & Nodes

#### 2.1. Hiện trạng `Canvas.tsx` (69 lines)

```typescript
// Canvas.tsx: lines 31–68
export const Canvas: React.FC<CanvasProps> = ({
  nodes,
  edges,
  onNodesChange,
  onEdgesChange,
  onConnect,
  onNodeClick,
}) => {
  return (
    <div className="flex-1 w-full h-full bg-slate-950 relative overflow-hidden">
      <ReactFlow
        nodes={nodes}
        edges={edges}
        onNodesChange={onNodesChange}
        onEdgesChange={onEdgesChange}
        onConnect={onConnect}
        onNodeClick={onNodeClick}
        nodeTypes={nodeTypes}
        fitView
        colorMode="dark"
        proOptions={{ hideAttribution: true }}
      >
        <Background variant={BackgroundVariant.Dots} gap={20} size={1.5} color="#334155" />
        <Controls className="!bg-slate-900 !border-slate-800 !shadow-lg ..." />
        <MiniMap className="!bg-slate-900/90 !border-slate-800 !rounded-lg !shadow-lg" ... />
      </ReactFlow>
    </div>
  );
};
```

##### Các thiếu sót kỹ thuật tại `Canvas.tsx`:
1. **Thiếu `ReactFlowProvider`:**
   - `<ReactFlow>` được render trực tiếp mà không bọc trong `<ReactFlowProvider>`.
   - `@xyflow/react` yêu cầu hook `useReactFlow()` phải được gọi bên trong cây component con của `ReactFlowProvider`.
   - Vì không có Provider, hiện tại không component nào có thể gọi `screenToFlowPosition`, `getViewport`, `setViewport` hay gọi lệnh `fitView` theo ý muốn.
2. **Thiếu xử lý Drag and Drop (`onDragOver`, `onDrop`):**
   - Vùng Canvas không có thuộc tính `onDragOver` (`e.preventDefault()`) hay `onDrop`.
   - Không thể kéo thả node từ danh mục vào Canvas.
3. **Chính sách Viewport & FitView chưa tối ưu:**
   - Chỉ truyền `fitView` dạng boolean đơn thuần (Line 49).
   - Không có `fitViewOptions={{ maxZoom: 0.9, minZoom: 0.2, padding: 0.2 }}`.
   - Hậu quả: Khi mở workflow chỉ có 1 node duy nhất, React Flow tự động phóng to tối đa (zoom 1.5 - 2.0x), làm node trở nên khổng lồ, vỡ nét. Khi workflow rất lớn, zoom có thể tụt sâu không kiểm soát.
4. **Không có cơ chế lưu & khôi phục Viewport:**
   - Không theo dõi sự kiện pan/zoom (`onMoveEnd`).
   - Khi người dùng điều chỉnh góc nhìn canvas rồi chuyển sang tab Dashboard và quay lại, viewport bị reset hoàn toàn.
5. **Xung đột vị trí Controls & MiniMap:**
   - MiniMap đặt ở góc dưới bên phải (`bottom-right`). Khi mở Execution Output Panel hoặc PropertyPanel, MiniMap bị che khuất hoặc gây cản trở tương tác.
6. **Không có callback bỏ chọn (`onPaneClick`):**
   - Không truyền `onPaneClick` vào `<ReactFlow>`. Khi người dùng click vào khoảng trống canvas, `selectedNode` không được reset về `null`, khiến PropertyPanel không tự đóng.

#### 2.2. Hiện trạng `CustomNode.tsx` (155 lines)

##### A. Logic render Handle đầu ra (Lines 98–149)
```typescript
{/* Source handles (Output) */}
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
) : isIf ? (
  <div className="absolute -right-1.5 top-0 bottom-0 flex flex-col justify-around py-1">
    {/* Output 0: True */}
    <div className="relative flex items-center">
      <Handle type="source" position={Position.Right} id="output-0" className="!w-3 !h-3 !bg-emerald-500 ..." />
      <span className="absolute right-3 text-[10px] font-semibold text-emerald-400 ...">true</span>
    </div>
    {/* Output 1: False */}
    <div className="relative flex items-center">
      <Handle type="source" position={Position.Right} id="output-1" className="!w-3 !h-3 !bg-rose-500 ..." />
      <span className="absolute right-3 text-[10px] font-semibold text-rose-400 ...">false</span>
    </div>
  </div>
) : (
  <Handle
    type="source"
    position={Position.Right}
    id="output-0"
    className="!w-3 !h-3 !bg-emerald-500 !border-2 !border-slate-900 !-right-1.5 transition-transform hover:scale-125"
  />
)}
```

##### B. Đánh giá CustomNode:
1. **Hardcode danh sách node và handle:**
   - Nhận biết Trigger bằng chuỗi string cố định (Lines 48–52):
     ```typescript
     const isTrigger =
       node.nodeData?.type === 'deskmation.manualTrigger' ||
       node.nodeData?.type === 'deskmation.scheduleTrigger' ||
       node.nodeData?.type === 'deskmation.webhookTrigger' ||
       node.nodeData?.type === 'deskmation.localFileTrigger';
     ```
   - Nhận biết If, Switch, StopAndError bằng chuỗi string cố định (Lines 53–55):
     ```typescript
     const isIf = node.nodeData?.type === 'deskmation.if';
     const isSwitch = node.nodeData?.type === 'deskmation.switch';
     const isStopAndError = node.nodeData?.type === 'deskmation.stopAndError';
     ```
   - Hardcode danh sách output ports của Switch thành `['0', '1', '2', '3', 'fallback']`.
2. **Không kết nối với dữ liệu `NodeDescriptor`:**
   - Trong backend Go (`internal/node/base.go` Line 15), mỗi node đều có metadata `Outputs: []string`:
     - If: `["true", "false"]`
     - Switch: `["0", "1", "2", "3", "fallback"]`
     - StopAndError: `[]`
     - Action thông thường: `["main"]`
     - Trigger có `Category: "trigger"`
   - Tuy nhiên, trong `App.tsx` (Line 130), node `data` truyền vào React Flow chỉ gồm:
     ```typescript
     data: {
       nodeData: n,
       status: undefined,
     }
     ```
   - `descriptor` hoàn toàn không được truyền vào node `data`. Vì vậy `CustomNode` không thể render dynamic theo `outputs.map(...)`.

---

### PHẦN 3: Node Creator & PropertyPanel

#### 3.1. Hiện trạng `Sidebar.tsx` (61 lines)

```typescript
// Sidebar.tsx: lines 24–60
export const Sidebar: React.FC<SidebarProps> = ({ descriptors, onAddNode }) => {
  return (
    <aside className="w-64 border-r border-slate-800 bg-slate-950/60 backdrop-blur-md p-4 flex flex-col gap-4 select-none">
      <div className="flex items-center justify-between">
        <h2 className="text-xs font-bold uppercase tracking-wider text-slate-400">Nodes Catalog</h2>
        <span className="text-xs text-slate-500">{descriptors.length} available</span>
      </div>

      <div className="flex flex-col gap-2 overflow-y-auto">
        {descriptors.map((desc) => (
          <div
            key={desc.type}
            onClick={() => onAddNode(desc.type)}
            className="group flex flex-col gap-1 p-3 rounded-lg border border-slate-800/80 bg-slate-900/60 hover:bg-slate-900 ..."
          >
            ...
          </div>
        ))}
      </div>
    </aside>
  );
};
```

##### Các thiếu sót tại `Sidebar.tsx`:
1. **Không có thanh tìm kiếm (Search Bar):** Hoàn toàn không có input filter, người dùng phải cuộn qua toàn bộ danh sách 28+ node.
2. **Không gom nhóm theo Category:** Toàn bộ descriptors được hiển thị dạng danh sách phẳng (flat list), không phân tách Trigger / Action / Logic.
3. **Không hỗ trợ kéo thả (Drag and Drop):**
   - Thẻ node không có thuộc tính `draggable`.
   - Không có event `onDragStart`.
   - Con trỏ chuột chỉ là `cursor-pointer`, không có `cursor-grab`.
4. **Thiếu Empty state & Loading state:** Khi danh sách rỗng hoặc đang tải, chỉ hiển thị màn hình trống.
5. **Thiếu phím tắt trợ năng (Keyboard Navigation):** Không hỗ trợ Escape để đóng, phím mũi tên để chọn node.

#### 3.2. Hiện trạng `PropertyPanel.tsx` (283 lines)

##### A. Overlay & Định vị (Line 81):
- `className="absolute right-0 top-0 bottom-0 w-96 bg-slate-900/95 border-l border-slate-800 shadow-2xl backdrop-blur-md flex flex-col z-30 select-none transition-all duration-300"`
- Panel luôn nổi trên canvas với `z-30`, chiều rộng cố định 384px.
- Cùng lúc đó, `Sidebar` bên trái vẫn mở -> lãng phí diện tích hiển thị của Canvas.

##### B. Triggers đóng mở & Quản lý Selection:
- **Đóng:** Nút X (header - line 88) và nút Cancel (footer - line 265) gọi `onClose()` -> trong `App.tsx` đặt `setSelectedNode(null)`.
- **Thiếu sót:**
  - Không có event listener bắt phím `Escape` để đóng panel.
  - Không tự đóng khi click ra ngoài canvas background (do Canvas thiếu `onPaneClick`).
  - Khi đóng PropertyPanel, trạng thái không tự động chuyển về hiển thị Node Creator mà biến mất hoàn toàn.

---

### PHẦN 4: Header & Phân Định Phạm Vi Chức Năng

#### 4.1. Hiện trạng `Header.tsx` (186 lines)

Các phần tử trên Header hiện tại:
- **Khối bên trái (Lines 61–99):**
  - Nút Back (`<ArrowLeft /> Workflows`)
  - Tên Workflow (`<input type="text" value={workflowName} />`)
  - Switch Active / Inactive
- **Khối bên phải (Lines 101–182):**
  - Nút **Credentials** (Line 113) -> Mở `CredentialsModal`
  - Nút **Settings** (Line 123) -> Mở `SettingsModal`
  - Nút **Import** (Line 132) -> Kích hoạt `fileInputRef.current?.click()`
  - Nút **Export** (Line 140) -> Gọi `onExport()`
  - Nút **Save** (Line 149) -> Gọi `onSave()`
  - Nút **Test Workflow / Stop Workflow** (Lines 164–181)

##### Đánh giá xung đột phạm vi & Rủi ro:
1. **Vi phạm nguyên tắc phân định phạm vi chức năng (Scope Pollution):**
   - `Credentials` và `Settings` là cài đặt toàn cục cấp hệ điều hành (chạy ngầm daemon, tự khởi động cùng OS, token API toàn cục).
   - Trên Dashboard, ứng dụng **đã có sẵn** hai tab độc lập là `CredentialsTab` và `SettingsTab` rất chi tiết và đầy đủ.
   - Việc đặt 2 nút Credentials và Settings lên thanh Header của Editor vừa gây trùng lặp, vừa làm loãng không gian làm việc của Canvas.
2. **Thiếu Workflow Dropdown Menu:**
   - Các nút `Import` và `Export` đang bị dàn trải thành từng nút riêng lẻ trên Header.
   - Khi chiều rộng màn hình thu nhỏ (dưới 1366px), thanh Header có tới 7-8 nút bấm dàn ngang, dễ gây tràn nội dung hoặc vỡ layout.
   - Cần gom các tác vụ của workflow (Import JSON, Export JSON, Rename, Duplicate) vào một menu dropdown duy nhất (`MoreHorizontal` hoặc `...`).

---

### PHẦN 5: Button System, Scrollbar & Hạ Tầng Kiểm Thử

#### 5.1. Hệ thống Button
- Hiện tại dự án **hoàn toàn chưa có component Button dùng chung** (`src/components/ui/Button.tsx`).
- Các component (`Header`, `Sidebar`, `PropertyPanel`, `DashboardLayout`, `WorkflowsTab`) đều tự khai báo thẻ `<button>` với các chuỗi Tailwind dài và không đồng nhất:
  - Chiều cao không đồng nhất (nơi dùng `py-1.5`, nơi dùng `py-2.5`, nơi `h-8`).
  - Nút icon-only thiếu thuộc tính `aria-label` cho người dùng khiếm thị / screen reader.
  - Trạng thái `:focus-visible` không đồng bộ giữa các màn hình.

#### 5.2. Hệ thống Scrollbar
- File `src/style.css` hiện chỉ có 13 dòng:
  ```css
  @import "tailwindcss";
  html, body, #root { ... }
  ```
- Chưa có class tiện ích chuyên dụng cho scrollbar (ví dụ `.custom-scrollbar`).
- Các danh sách cuộn (`overflow-y-auto` trong Node Creator, PropertyPanel, Dashboard list, JSON viewer) hiện đang dùng scrollbar mặc định của trình duyệt, màu sắc sáng/tối không ăn khớp với theme slate dark của ứng dụng.

#### 5.3. Hạ tầng kiểm thử Frontend
- File `deskmation/frontend/package.json` hiện chỉ có:
  ```json
  "scripts": {
    "dev": "vite",
    "build": "tsc && vite build",
    "preview": "vite preview"
  }
  ```
- Lệnh kiểm tra theo yêu cầu nghiệm thu: `pnpm --dir deskmation/frontend exec vitest run`.
- **Thực tế:** Gói `vitest` chưa được khai báo trong `devDependencies` của `deskmation/frontend/package.json`, và chưa có file cấu hình `vitest.config.ts`.
- Khi chạy lệnh: báo lỗi `Command "vitest" not found`.
- **Yêu cầu triển khai:** Cần bổ sung `vitest` vào `deskmation/frontend` để hỗ trợ chạy tự động các bài test round-trip connections cho Phase 0.

---

## 3. Ma trận đối chiếu: Hiện trạng vs Kế hoạch chuẩn n8n

| Tiêu chí khảo sát | Hiện trạng trong Codebase (`deskmation/frontend`) | Kế hoạch mục tiêu (n8n Model) | Mức độ cấp thiết |
|---|---|---|---|
| **Output Serialization** | Hardcode `output-1 ? 1 : 0` (`App.tsx:167`). Các output >= 2 bị lưu thành 0. | Hàm `getOutputIndex` trích xuất chính xác index từ `output-N` (0, 1, 2, 3, 4...). | **P0 (Khẩn cấp)** |
| **CustomNode Handles** | Hardcode theo từng chuỗi tên node (`isIf`, `isSwitch`). | Render động theo `outputs.map(...)` từ `NodeDescriptor`. | **P0 (Khẩn cấp)** |
| **Vị trí Danh mục Node** | Nằm cố định bên trái (`Sidebar.tsx`, `w-64 border-r`). | Nằm trong Right Dock bên phải màn hình. | **P1 (Cao)** |
| **PropertyPanel** | Absolute overlay `w-96` đè lên Canvas (`z-30`). | Nằm trong Right Dock, hoán đổi với Node Creator. | **P1 (Cao)** |
| **Right Dock State** | Không tồn tại state quản lý dock. | State machine: `catalog` ⟷ `details` ⟷ `collapsed`. | **P1 (Cao)** |
| **Kéo thả node (DnD)** | Không hỗ trợ, chỉ có click với tọa độ ngẫu nhiên `Math.random()`. | Kéo thả với `screenToFlowPosition`, click đặt vị trí dự đoán được. | **P1 (Cao)** |
| **Tìm kiếm trong Catalog** | Không có ô tìm kiếm, không gom nhóm category. | Ô tìm kiếm, gom nhóm Trigger / Action / Logic + đếm số node. | **P1 (Cao)** |
| **FitView & Viewport** | `fitView` boolean đơn thuần; không có giới hạn zoom; không lưu viewport. | `maxZoom: 0.9`, `minZoom: 0.2`; lưu viewport theo `workflow.id`. | **P2 (Trung bình)** |
| **Header Editor** | Chứa cả nút Credentials và Settings (toàn cục); Import/Export dàn trải. | Bỏ Credentials/Settings; thêm Workflow Menu dropdown (`...`). | **P3 (Trung bình)** |
| **Button & Scrollbar** | Dùng class ad-hoc rời rạc; chưa có component Button dùng chung; scrollbar mặc định. | `Button.tsx` dùng chung với variants/sizes/a11y; custom scrollbar class. | **P4 (Hoàn thiện)** |
| **Unit Test Suite** | Chưa có test runner và 0 test file trong frontend. | Cài đặt `vitest`, viết test suite round-trip cho IF & Switch connections. | **P0 (Khẩn cấp)** |

---

## 4. Đề xuất kế hoạch module hóa & kiến trúc triển khai

Để các subagent triển khai các Phase tiếp theo thuận lợi, chuẩn xác và không chồng chéo, đề xuất tách nhỏ các tiện ích vào thư mục `src/editor/` và `src/components/ui/`:

### 4.1. `src/editor/connectionUtils.ts` (Phase 0)
- `getOutputIndex(sourceHandle?: string | null): number`:
  ```typescript
  export function getOutputIndex(sourceHandle?: string | null): number {
    if (!sourceHandle) return 0;
    const match = sourceHandle.match(/^output-(\d+)$/);
    if (!match) return 0;
    const index = parseInt(match[1], 10);
    return isNaN(index) || index < 0 ? 0 : index;
  }
  ```
- `serializeEdgesToConnections(edges: Edge[]): Connections`:
  - Khởi tạo `Connections` đúng schema.
  - Sử dụng `getOutputIndex`.
  - Duy trì mảng rỗng `[]` ở các index trung gian khi có sparse connection.
- `deserializeConnectionsToEdges(connections: Connections): Edge[]`:
  - Biến đổi đúng `output-${outputIndex}` cho từng edge.

### 4.2. `src/editor/nodePlacement.ts` (Phase 1)
- Tính toán tọa độ thêm node khi click:
  - Nếu đang có node được chọn: đặt lệch sang phải `(selectedNode.position.x + 280, selectedNode.position.y)`.
  - Nếu không có node được chọn: đặt ở giữa viewport hoặc offset theo số lượng node hiện có để không bị đè khít lên nhau.
- Sinh ID an toàn không trùng lặp: `node_${Date.now()}_${Math.random().toString(36).substring(2, 7)}`.

### 4.3. `src/components/editor/RightDock.tsx` (Phase 1)
- Đóng vai trò container điều phối bên phải Canvas:
  - Mode `catalog`: render `NodeCreator` (được nâng cấp từ `Sidebar.tsx`).
  - Mode `details`: render `PropertyPanel`.
  - Mode `collapsed`: thanh nhỏ thu gọn với nút mở rộng (Expand).
- Khi dock thu gọn hoặc mở rộng, Canvas tự động chiếm toàn bộ diện tích còn lại thông qua CSS Flexbox (`flex-1 w-full`).

### 4.4. `src/editor/viewportStorage.ts` (Phase 2)
- Hàm `saveViewport(workflowId: string, viewport: Viewport): void`.
- Hàm `getSavedViewport(workflowId: string): Viewport | null`.

### 4.5. `src/components/ui/Button.tsx` (Phase 4)
- Standard Button component hỗ trợ:
  - `variant`: `'primary' | 'secondary' | 'danger' | 'ghost'`
  - `size`: `'sm' | 'md' | 'icon'`
  - `loading?: boolean`, `disabled?: boolean`, `aria-label?: string`

---

## 5. Kết luận khảo sát

Toàn bộ các yêu cầu trong bản đặc tả `ke-hoach-toi-uu-ui-ux.md` hoàn toàn khớp với hiện trạng của codebase `deskmation/frontend`:
1. **Lỗi `output-1` tại `App.tsx:167` là có thật và cần được xử lý ngay tại Phase 0.**
2. **`CustomNode.tsx` đang hardcode và thiếu descriptor metadata.**
3. **Sidebar đang ở bên trái và PropertyPanel là overlay `z-30` che Canvas.**
4. **Header đang bị loãng bởi các nút toàn cục (Credentials/Settings) và thiếu menu dropdown.**
5. **Hạ tầng vitest cần được bổ sung tối thiểu để phục vụ kiểm thử tự động.**

Báo cáo này cung cấp đầy đủ định vị dòng mã và phương án kỹ thuật để các agent triển khai Phase 0 -> Phase 4 một cách mạch lạc và an toàn.
