# Kế hoạch triển khai UI/UX Deskmation theo mô hình n8n

## 1. Mục tiêu

Tập trung cải thiện Editor để thao tác nhanh và dễ đoán như n8n. Ưu tiên hành vi và độ an toàn của workflow trước màu sắc và hiệu ứng.

Kế hoạch này có bốn mục tiêu:

1. Không làm thay đổi dữ liệu workflow khi người dùng thêm, nối, di chuyển hoặc lưu node.
2. Tạo một vùng công cụ bên phải có hành vi rõ ràng.
3. Giảm số nút trên Header nhưng vẫn giữ đúng phạm vi chức năng.
4. Chuẩn hóa visual sau khi luồng tương tác đã ổn định.

### Nguyên tắc đã chốt

- **Một right dock:** Sidebar node và PropertyPanel không hiển thị cùng lúc.
- **Một nguồn dữ liệu:** Danh sách node và output lấy từ NodeDescriptor.
- **Workflow menu khác global menu:** Import, Export và workflow settings ở Editor. Credentials và Application Settings ở Dashboard.
- **Bảo toàn output index:** output-0, output-1, output-2... phải được lưu và tải lại đúng.
- **Không dùng vị trí ngẫu nhiên:** Click thêm node phải tạo vị trí dễ đoán.
- **Behavior trước visual:** Hoàn tất các test round-trip trước khi đổi toàn bộ button và màu sắc.

## 2. Phạm vi

### Trong phạm vi

- Canvas Editor.
- Node Creator và PropertyPanel.
- Header của Editor.
- Button dùng chung trong các màn hình Deskmation.
- Scrollbar của các vùng có cuộn.
- Test cho serialize workflow, output handles, tìm kiếm và drag-and-drop.

### Ngoài phạm vi

- Thay đổi execution engine hoặc schema thực thi của node.
- Thêm integration mới.
- Thiết kế lại Dashboard hoàn toàn.
- Thêm hệ thống i18n mới.
- Làm giống toàn bộ n8n về tính năng cộng tác, quyền hạn hoặc lịch sử phiên bản.

## 3. Trạng thái hiện tại cần xử lý

1. Sidebar đang ở bên trái.
2. PropertyPanel đang phủ lên vùng Canvas và chưa dùng chung một dock với Sidebar.
3. CustomNode đã có handle cho IF và Switch, nhưng đang hardcode loại node.
4. NodeDescriptor đã có outputs, category và description. UI phải dùng các dữ liệu này.
5. App.tsx hiện chỉ serialize riêng output output-1. Các output lớn hơn bị lưu nhầm thành output 0.
6. Click thêm node đang dùng tọa độ ngẫu nhiên gần một vị trí cố định.
7. ReactFlow đang dùng fitView. Vì vậy defaultViewport không thể bảo đảm một zoom cố định.

## 4. Kiến trúc UI được chọn

~~~mermaid
flowchart LR
    Header["Editor Header"]
    Canvas["Canvas"]
    Dock["Right Dock"]
    Catalog["Node Creator"]
    Details["Node Details"]
    Global["Dashboard / Global Settings"]

    Header --> Canvas
    Canvas --> Dock
    Dock --> Catalog
    Dock --> Details
    Header --> Global
~~~

### Right dock

Right dock có ba trạng thái:

- catalog: hiển thị Node Creator.
- details: hiển thị PropertyPanel của node đang chọn.
- collapsed: chỉ hiển thị nút mở lại.

Quy tắc chuyển trạng thái:

| Tình huống | Trạng thái |
|---|---|
| Mở Editor | catalog |
| Chọn node | details |
| Đóng PropertyPanel | catalog |
| Bấm nút thu gọn | collapsed |
| Bấm Add Node khi đang thu gọn | catalog |

Canvas không được chứa một panel bên phải độc lập với right dock.

### Node Creator

Node Creator dùng trực tiếp descriptors từ backend:

- Tìm theo name, description và type.
- Nhóm theo category.
- Hiển thị số node trong từng nhóm.
- Không hardcode danh sách node trong component.
- Hỗ trợ bàn phím: focus vào ô tìm kiếm, mũi tên để di chuyển, Enter để thêm, Escape để đóng.
- Cho phép click để thêm node.
- Cho phép kéo node vào vị trí trên Canvas.

Click và drag dùng cùng một hàm tạo node. Khác biệt duy nhất là vị trí:

- Click: đặt ở giữa viewport hoặc lệch nhẹ cạnh node đang chọn.
- Drag: đặt tại screenToFlowPosition của điểm thả.

Nếu người dùng mở Node Creator từ output handle, node mới được nối tự động với handle đó. Chức năng kéo node vào giữa một edge để tự chèn node chưa nằm trong phase đầu.

### Node Details

PropertyPanel thay thế Node Creator trong cùng right dock. Panel có nút đóng rõ ràng và không phủ lên một Sidebar khác.

## 5. Các phase triển khai

### Phase 0 — Bảo toàn dữ liệu workflow

Mục tiêu: sửa các lỗi có thể làm thay đổi workflow sau khi Save.

#### App.tsx

- Tạo helper getOutputIndex(sourceHandle):
  - output-0 trả về 0.
  - output-1 trả về 1.
  - output-4 trả về 4.
  - handle trống hoặc không hợp lệ dùng 0.
- Dùng helper khi serialize edges thành connections.
- Giữ đúng thứ tự các output rỗng ở giữa.
- Không dùng any[][] cho connections nếu có thể dùng Connections và ConnectionTarget.
- Khi load workflow, tạo sourceHandle từ output index.
- Tạo test round-trip cho IF và Switch:
  - IF: output 0 và 1.
  - Switch: output 0, 1, 2, 3, 4.

#### CustomNode.tsx

- Nhận danh sách output từ descriptor.
- Render handle theo outputs.map(...).
- Dùng tên output làm nhãn.
- Dùng màu nhấn cho output chính và màu trung tính cho các output còn lại.
- Không hardcode riêng danh sách 0..3/fallback trong UI.
- Giữ hit area đủ lớn nhưng không tăng kích thước node quá mức.

#### Tiêu chí nghiệm thu

- Nối dây từ mọi output của Switch.
- Save workflow.
- Đóng và mở lại workflow.
- Mọi dây vẫn trỏ tới đúng output ban đầu.

### Phase 1 — Right dock và Node Creator

#### App.tsx

- Thêm state rightDockMode.
- Render Canvas và right dock trong cùng một layout.
- Chuyển sang details khi chọn node.
- Chuyển về catalog khi đóng PropertyPanel.
- Truyền callback onAddNodeAtPosition.
- Dùng một hàm tạo node cho click, drag và add-from-connection.
- Tạo ID node không trùng khi thêm nhiều node nhanh liên tiếp.

#### Canvas.tsx

- Đặt ReactFlowProvider ở component cha của component dùng useReactFlow.
- Tách component con FlowCanvas để hook không chạy ngoài provider.
- Thêm onDragOver và onDrop.
- Đọc type từ một hằng số MIME dùng chung.
- Từ chối drop nếu type không có trong descriptors.
- Dùng screenToFlowPosition để đổi tọa độ màn hình sang tọa độ Canvas.
- Giữ Controls và MiniMap ở trong vùng Canvas, không để chúng che right dock.

#### Sidebar.tsx

- Đổi tên component thành NodeCreator nếu việc này làm rõ vai trò.
- Đặt component trong right dock.
- Thêm ô tìm kiếm.
- Nhóm node theo descriptor.category.
- Thêm trạng thái không có kết quả.
- Thêm trạng thái loading nếu descriptor chưa tải xong.
- Thêm draggable, onDragStart và cursor phù hợp.
- Dùng aria-label cho ô tìm kiếm và nút thu gọn.

#### Tiêu chí nghiệm thu

- Mở Editor thấy Node Creator ở bên phải.
- Chọn node thì Node Details thay thế Node Creator.
- Đóng Node Details thì Node Creator quay lại.
- Kéo node vào ba vùng khác nhau trên Canvas và node xuất hiện đúng vị trí.
- Click nhiều node liên tiếp không tạo node chồng lên nhau.
- Tìm kiếm không làm mất descriptor gốc.
- Thu gọn right dock thì Canvas mở rộng toàn bộ phần còn lại.

### Phase 2 — Viewport và thao tác Canvas

#### Chính sách viewport

- Khi mở workflow lần đầu, gọi fitView một lần với giới hạn zoom hợp lý.
- Dùng maxZoom: 0.9 để workflow một node không phóng quá lớn.
- Dùng minZoom: 0.2 để workflow lớn vẫn xem được.
- Không đặt mục tiêu cứng rằng mọi workflow luôn ở zoom 0.85.
- Không dùng defaultViewport như cơ chế thay thế cho fitView.
- Lưu viewport cuối cùng theo workflow.id trong local storage UI.
- Chỉ khôi phục viewport nếu viewport đó hợp lệ. Nếu không, dùng fitView.

#### Thao tác cần giữ

- Di chuyển node.
- Chọn node.
- Nối và xoá edge.
- Xoá node bằng phím Delete/Backspace.
- Bấm Fit View để người dùng chủ động căn lại canvas.
- Mở Node Creator từ output handle để thêm node kế tiếp.

#### Tiêu chí nghiệm thu

- Workflow một node không chiếm toàn màn hình.
- Workflow nhiều node không bị zoom quá nhỏ bất thường.
- Rời Editor và mở lại vẫn khôi phục viewport gần nhất.
- Nút Fit View vẫn căn được toàn bộ workflow.

### Phase 3 — Header và phạm vi chức năng

#### Header.tsx

Giữ lại:

- Back to Workflows.
- Tên workflow.
- Active/Inactive.
- Save.
- Test Workflow hoặc Stop Workflow.
- Workflow menu.

Workflow menu chỉ chứa:

- Import workflow JSON.
- Export workflow JSON.
- Rename workflow.
- Duplicate workflow nếu đã có luồng hỗ trợ.
- Workflow settings nếu chức năng này tồn tại.

Không đưa các mục sau vào menu Editor:

- Credentials Manager.
- Auto-start.
- Background daemon.
- Desktop notification toàn ứng dụng.

Các mục này vẫn ở Dashboard hoặc global settings.

#### Tiêu chí nghiệm thu

- Header không bị tràn ở chiều rộng cửa sổ phổ biến.
- Menu đóng khi chọn mục hoặc bấm Escape.
- Import không làm mất workflow đang mở nếu file không hợp lệ.
- Export dùng workflow đã serialize hiện tại.
- Credentials và Application Settings vẫn truy cập được từ Dashboard.

### Phase 4 — Button và scrollbar

#### Button

Chỉ tạo deskmation/frontend/src/components/ui/Button.tsx nếu component được áp dụng cho toàn bộ nhóm button trong phạm vi:

- Header.
- Dashboard navigation.
- Workflow actions.
- PropertyPanel footer.
- Modal actions.

API tối thiểu:

- variant: primary, secondary, danger, ghost.
- size: sm, md, icon.
- loading.
- disabled.
- type.
- aria-label cho icon-only button.

Không tạo variant theo từng màu node. Màu button biểu thị hành động, không biểu thị loại node.

#### Scrollbar

- Áp dụng class riêng cho vùng cần cuộn.
- Không đặt scrollbar style lên mọi phần tử bằng selector *.
- Không cam kết “tự ẩn” vì hành vi này khác nhau giữa hệ điều hành.
- Kiểm tra scrollbar trong Node Creator, Dashboard list, PropertyPanel và JSON output.

#### Tiêu chí nghiệm thu

- Các button trong phạm vi có cùng chiều cao, focus state và disabled state.
- Icon-only button có nhãn trợ năng.
- Scrollbar không làm thay đổi layout của React Flow.
- Scrollbar không làm mất khả năng cuộn bằng bàn phím.

## 6. Tổ chức mã đề xuất

Có thể thêm các module nhỏ sau nếu cần:

- deskmation/frontend/src/editor/connectionUtils.ts
  - Parse output index.
  - Serialize connections.
- deskmation/frontend/src/editor/nodePlacement.ts
  - Tính vị trí cho click và drag.
- deskmation/frontend/src/editor/viewportStorage.ts
  - Lưu và đọc viewport theo workflow ID.
- deskmation/frontend/src/components/editor/RightDock.tsx
  - Điều phối NodeCreator và PropertyPanel.

Chỉ tạo module khi có ít nhất hai caller. Không tạo lớp trung gian chỉ để chia nhỏ một hàm.

## 7. Kiểm thử và nghiệm thu

### Automated checks

Chạy bằng pnpm:

~~~bash
pnpm --dir deskmation/frontend build
~~~

Nếu thêm unit test cho các helper:

~~~bash
pnpm --dir deskmation/frontend exec vitest run
~~~

Nếu chưa có test runner cho frontend, thêm test runner tối thiểu trước khi viết test. Không bỏ qua test round-trip vì đây là logic bảo toàn dữ liệu.

Build toàn bộ ứng dụng khi thay đổi ảnh hưởng Wails:

~~~bash
pnpm build:deskmation
~~~

### Test matrix

| Nhóm | Case bắt buộc |
|---|---|
| Connection | IF output 0/1, Switch output 0/1/2/3/4, output rỗng ở giữa |
| Node creation | Click, drag, drop ngoài Canvas, drop type không hợp lệ |
| Placement | Canvas rỗng, một node, nhiều node, click liên tiếp |
| Right dock | Catalog → Details → Catalog → Collapsed |
| Search | Tìm theo tên, mô tả, type, không có kết quả |
| Header | Save, Test/Stop, Import lỗi, Export, Escape đóng menu |
| Viewport | Một node, nhiều node, workflow lớn, restore viewport |
| Accessibility | Keyboard focus, Escape, aria-label, disabled/loading |

### Manual smoke test

1. Tạo workflow mới.
2. Thêm một IF và một Switch.
3. Nối tất cả output của Switch.
4. Lưu workflow.
5. Quay về Dashboard và mở lại workflow.
6. Xác nhận mọi dây vẫn đúng output.
7. Kéo thêm node vào các vị trí khác nhau.
8. Chọn node và xác nhận Node Details thay thế Node Creator.
9. Thu gọn right dock.
10. Kiểm tra Credentials và Application Settings từ Dashboard.

## 8. Thứ tự triển khai

1. Phase 0: sửa serialize output và thêm test.
2. Phase 1: right dock, Node Creator và drag-and-drop.
3. Phase 2: viewport và thao tác Canvas.
4. Phase 3: Header và menu theo đúng phạm vi.
5. Phase 4: Button và scrollbar.
6. Chạy test matrix và build Wails.

Không bắt đầu Phase 4 khi Phase 0 chưa pass.

## 9. Kết quả mong đợi

Sau khi hoàn thành, Editor có trải nghiệm nhất quán và gần n8n ở các thao tác chính:

- Canvas là trung tâm.
- Node Creator chỉ chiếm không gian khi cần.
- Node Details không chồng lên Node Creator.
- Thêm node bằng click, drag hoặc từ output handle.
- Nối nhiều output không làm thay đổi dữ liệu sau khi lưu.
- Menu workflow và menu toàn ứng dụng không bị trộn.
- Visual được chuẩn hóa mà không tạo thêm abstraction không được dùng.
