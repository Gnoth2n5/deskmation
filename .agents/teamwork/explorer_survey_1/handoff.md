# Handoff Report: Khảo Sát Kiến Trúc Frontend Deskmation

**Agent:** `explorer_survey_1`  
**Handoff Type:** Hard (Task complete)  
**Target:** orchestrator (conv ID: `2dfca92d-3efb-4ac0-bbb4-d944b535830c`)  
**Date:** 2026-11-03  
**Artifacts Generated:**  
- Architecture Report: `/home/v25050017/project/other/n8napp/n8n-app-desktop/.agents/teamwork/explorer_survey_1/architecture_report.md`

---

## 1. Observation

1. **`App.tsx` Serialization Bug (`getSerializedWorkflow` — line 167):**
   ```typescript
   // /home/v25050017/project/other/n8napp/n8n-app-desktop/deskmation/frontend/src/App.tsx:167
   const outputIndex = edge.sourceHandle === 'output-1' ? 1 : 0;
   ```
   Toán tử ba ngôi chỉ so khớp duy nhất `'output-1'`. Khi `edge.sourceHandle` nhận giá trị từ `'output-2'` đến `'output-4'` (từ Switch node có 5 cổng: `["0", "1", "2", "3", "fallback"]` theo `internal/nodes/switchnode/node.go:21`), `outputIndex` bị ép về `0`. Dây nối bị lưu dồn vào cổng 0 khi lưu workflow.

2. **`App.tsx` Layout Structure (lines 592–658):**
   ```tsx
   <div className="flex flex-1 w-full h-[calc(100vh-3.5rem)] relative overflow-hidden">
     <Sidebar descriptors={descriptors} onAddNode={handleAddNode} />
     <div className="flex-1 flex flex-col relative h-full">
       <Canvas ... />
       {selectedNode && <PropertyPanel ... />}
   ```
   `Sidebar` được mount cố định bên trái (`w-64 border-r border-slate-800`). `PropertyPanel` mount dạng `absolute right-0 top-0 bottom-0 w-96 ... z-30` (tại `PropertyPanel.tsx:81`) đè lên Canvas. Không hề có state `rightDockMode` (`'catalog' | 'details' | 'collapsed'`). Cả Sidebar trái và PropertyPanel phải đều mở đồng thời khi chọn node.

3. **`Canvas.tsx` (lines 40–52):**
   `<ReactFlow>` không được bọc trong `<ReactFlowProvider>`. Không thể sử dụng `useReactFlow()` (`screenToFlowPosition`, `fitView`, `getViewport`).
   Chỉ truyền `fitView` boolean không có `fitViewOptions={{ maxZoom: 0.9, minZoom: 0.2 }}`.
   Không có listener `onDragOver` và `onDrop`. Không có `onPaneClick` để bỏ chọn node.

4. **`CustomNode.tsx` (lines 48–56, 98–149):**
   Nhận biết Trigger và Logic nodes thông qua so khớp string thủ công:
   `node.nodeData?.type === 'deskmation.switch'`, `node.nodeData?.type === 'deskmation.if'`.
   Handle output của Switch bị hardcode `['0', '1', '2', '3', 'fallback']`.
   Node `data` truyền từ `App.tsx:130` không chứa `descriptor` hay `descriptor.outputs`.

5. **`Sidebar.tsx` (lines 24–60):**
   Chỉ là flat list `descriptors.map(...)`. Không có ô tìm kiếm, không gom nhóm theo category, không hỗ trợ drag (`draggable`, `onDragStart`), không có empty hay loading state.

6. **`Header.tsx` (lines 112–148):**
   Chứa 2 nút cài đặt toàn cục: `Credentials` (mở `CredentialsModal`) và `Settings` (mở `SettingsModal`), trong khi Dashboard đã có sẵn `CredentialsTab` và `SettingsTab`.
   `Import` và `Export` là hai nút bấm dàn hàng ngang độc lập, thiếu Workflow Menu dropdown (`...`).

7. **Kiểm thử tự động (`vitest`):**
   Chạy `pnpm --dir deskmation/frontend exec vitest run` trả về lỗi: `Command "vitest" not found`.
   `package.json` của `deskmation/frontend` chưa có `vitest` trong `devDependencies`.
   Trong khi đó, `pnpm --dir deskmation/frontend build` (`tsc && vite build`) chạy thành công code 0 (1.84s).

---

## 2. Logic Chain

1. Từ **Observation 1**: Biểu thức ternary tại `App.tsx:167` chỉ phân biệt `output-1` và mặc định tất cả các giá trị khác về `0`.
   - Vì Switch node có 5 outputs (index 0..4), việc lưu các cổng 2, 3, 4 sẽ lưu sai index về 0.
   - Khi `loadWorkflowToCanvas` tải lại, dây sẽ hiển thị cắm vào `output-0`.
   - **Hệ quả logic:** Cần thay thế bằng hàm `getOutputIndex(sourceHandle?: string | null): number` sử dụng regex `/^output-(\d+)$/`.

2. Từ **Observation 2 & 5**: Sidebar bên trái cố định 256px và PropertyPanel phủ 384px bên phải tạo layout 2 cột công cụ kẹp canvas ở giữa.
   - Mô hình n8n chuẩn quy định chỉ có **Một Right Dock duy nhất** quản lý chung cả Node Catalog và PropertyPanel.
   - **Hệ quả logic:** Cần tạo component `RightDock.tsx` bên phải Canvas với state machine `rightDockMode`:
     - `'catalog'`: hiển thị `NodeCreator` (nâng cấp từ `Sidebar`).
     - `'details'`: hiển thị `PropertyPanel`.
     - `'collapsed'`: thu gọn thanh dock, Canvas dãn 100%.

3. Từ **Observation 3**: Drag & Drop từ catalog lên canvas đòi hỏi chuyển đổi tọa độ màn hình (`clientX, clientY`) sang tọa độ canvas React Flow (`x, y`).
   - Hàm `screenToFlowPosition` chỉ khả dụng khi component nằm bên trong `ReactFlowProvider`.
   - **Hệ quả logic:** Cần bọc `ReactFlowProvider` ở ngoài `Canvas` hoặc tách `FlowCanvas` bên trong provider, đồng thời gắn `onDragOver` và `onDrop`.

4. Từ **Observation 4**: Backend Go (`internal/node/base.go`) đã cung cấp đầy đủ `Outputs []string` và `Category string`.
   - Tuy nhiên `App.tsx` không truyền `descriptor` vào `data` của Node.
   - **Hệ quả logic:** Cần truyền `descriptor` (hoặc `outputs` và `category`) vào `node.data`, cho phép `CustomNode` render động các output handle bằng `outputs.map(...)` mà không cần hardcode bất kỳ tên node nào.

5. Từ **Observation 6**: Cài đặt toàn cục (Credentials, Auto-start, Daemon) trên Header làm thanh công cụ Editor quá tải và vi phạm phân định phạm vi chức năng.
   - DashboardLayout đã có sẵn `CredentialsTab` và `SettingsTab`.
   - **Hệ quả logic:** Bỏ nút Credentials/Settings khỏi Header Editor; gom Import/Export/Rename vào dropdown workflow menu có hỗ trợ phím Escape.

6. Từ **Observation 7**: Lệnh nghiệm thu `pnpm --dir deskmation/frontend exec vitest run` yêu cầu có vitest.
   - **Hệ quả logic:** Cần thêm `vitest` vào `devDependencies` của `deskmation/frontend` và tạo cấu hình test runner tối thiểu trước khi viết test round-trip cho Phase 0.

---

## 3. Caveats

1. **Kiến trúc Wails runtime:** Các API Go (`window.go.main.App.*`) chỉ tồn tại khi chạy trong Wails binary hoặc Wails dev server. Khi chạy unit test Vitest trong Node.js/jsdom, môi trường `window.go` là `undefined`, nên các helper serialization/deserialization cần được tách thành hàm thuần túy (pure functions) độc lập trong `src/editor/connectionUtils.ts` để kiểm thử dễ dàng mà không cần mock Wails runtime.
2. **Phiên bản Tailwind CSS:** `deskmation/frontend` dùng `@tailwindcss/vite` v4.3.3 (`@import "tailwindcss";`), khác với Tailwind v3 cấu hình bằng `tailwind.config.js`. Việc thêm class tùy biến (scrollbar) cần được viết trong `src/style.css`.
3. **Phạm vi Phase:** Explorer là vai trò Read-only survey. Toàn bộ mã nguồn sản phẩm chưa bị thay đổi trong turn này.

---

## 4. Conclusion

Hiện trạng codebase `deskmation/frontend` hoàn toàn khớp với những phát hiện và mục tiêu đặt ra trong `ke-hoach-toi-uu-ui-ux.md`. Các lỗi và điểm nghẽn kiến trúc đã được định vị chính xác tới từng dòng mã và hàm xử lý.

Lộ trình triển khai đề xuất:
- **Phase 0:** Cài đặt vitest tối thiểu; tách và chuẩn hóa `connectionUtils.ts` với `getOutputIndex`; sửa serialization trong `App.tsx`; viết unit test round-trip cho IF (output 0, 1) và Switch (output 0..4); truyền descriptors vào `CustomNode` để render output handles động.
- **Phase 1:** Tạo `RightDock.tsx` với state `catalog | details | collapsed`; nâng cấp `Sidebar` thành `NodeCreator` (thêm search, grouping, drag start); bọc `ReactFlowProvider` và thêm `onDragOver/onDrop` trong `Canvas.tsx`.
- **Phase 2:** Cấu hình `fitViewOptions` (`maxZoom: 0.9, minZoom: 0.2`); thêm `viewportStorage.ts` lưu theo `workflow.id`; bổ sung `onPaneClick`.
- **Phase 3:** Tinh giản `Header.tsx`, loại bỏ các nút toàn cục, xây dựng workflow dropdown menu.
- **Phase 4:** Tạo `Button.tsx` dùng chung và lớp `.custom-scrollbar` trong `style.css`.

---

## 5. Verification Method

1. **Xác minh lỗi `output-1` trong code:**
   - Xem file: `/home/v25050017/project/other/n8napp/n8n-app-desktop/deskmation/frontend/src/App.tsx` tại dòng 167:
     `const outputIndex = edge.sourceHandle === 'output-1' ? 1 : 0;`
2. **Xác minh layout Sidebar & PropertyPanel:**
   - Xem file `deskmation/frontend/src/App.tsx` dòng 592–615 và `deskmation/frontend/src/components/PropertyPanel.tsx` dòng 81.
3. **Xác minh build hiện tại:**
   - Chạy lệnh: `pnpm --dir deskmation/frontend build` (kết quả: build thành công không lỗi).
4. **Xác minh trạng thái vitest:**
   - Chạy lệnh: `pnpm --dir deskmation/frontend exec vitest run` (kết quả: xác nhận `Command "vitest" not found`).
