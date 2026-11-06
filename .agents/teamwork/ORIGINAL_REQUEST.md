# Original User Request

## Resumption request — 2026-11-06

The user asked to continue Phase 2 after the teamwork team completed Phase 1.
The current scope is F2.1 through F2.4.
Keep Phase 3 and Phase 4 planned for the next request.

## Initial Request — 2026-11-03T07:41:00Z

Triển khai hoàn thiện kế hoạch tối ưu hóa UI/UX Deskmation theo mô hình n8n cho môi trường production, cải thiện Canvas Editor, Right Dock, Header và chuẩn hóa button/scrollbar qua các Phase từ 0 đến 4 theo đúng thứ tự.

Integrity mode: development

Reference material:
- Plan specification: .agents/artifact/ke-hoach-toi-uu-ui-ux.md

## Requirements

### R1. Triển khai 5 phase tối ưu hóa UI/UX Deskmation theo đúng thứ tự
Thực hiện các phase triển khai theo đúng thứ tự từ Phase 0 đến Phase 4:
- Phase 0 (Bảo toàn dữ liệu workflow): Đảm bảo các kết nối giữa các node (đặc biệt là Switch và IF) bảo toàn đúng output index (output-0, output-1, output-4...) khi lưu và tải lại workflow, không làm mất hoặc sai lệch kết nối.
- Phase 1 (Right Dock và Node Creator): Tạo dock bên phải hợp nhất quản lý Node Creator (catalog) và Node Details / PropertyPanel (details), chỉ hiển thị một chế độ tại một thời điểm hoặc thu gọn; hỗ trợ thêm node qua click (vị trí dễ đoán) và drag-and-drop từ danh mục lên Canvas tại đúng tọa độ thả; hỗ trợ mở Node Creator từ output handle.
- Phase 2 (Quản lý viewport và tương tác Canvas): Thiết lập giới hạn phóng to/thu nhỏ hợp lý khi fitView lần đầu (maxZoom 0.9, minZoom 0.2), lưu và khôi phục viewport gần nhất theo workflow ID; duy trì đầy đủ các tương tác di chuyển, chọn, nối, xóa edge/node và căn chỉnh fit view.
- Phase 3 (Header và phân định phạm vi chức năng): Tối giản thanh Header của Editor, chỉ giữ các thao tác thuộc phạm vi workflow (Back, tên workflow, Active, Save, Test/Stop, menu workflow); tách biệt menu workflow (Import, Export, Rename...) khỏi các cài đặt toàn cục (Credentials, Application Settings nằm tại Dashboard).
- Phase 4 (Chuẩn hóa Button và Scrollbar): Chuẩn hóa hệ thống button dùng chung với đầy đủ các biến thể (primary, secondary, danger, ghost), kích thước và trạng thái trợ năng; áp dụng class scrollbar riêng biệt cho các vùng có cuộn mà không can thiệp toàn cục hoặc ảnh hưởng bố cục canvas.

### R2. Bảo toàn kiến trúc hệ thống và tính toàn vẹn
- Không thay đổi execution engine hoặc schema thực thi của node.
- Không thêm integration mới hoặc thay đổi hệ thống i18n.
- Đảm bảo tương thích hoàn toàn với kiến trúc Wails hiện tại của ứng dụng Deskmation.

## Verification Resources
- Lệnh kiểm tra build frontend: `pnpm --dir deskmation/frontend build`
- Lệnh chạy unit test frontend: `pnpm --dir deskmation/frontend exec vitest run` (thiết lập cấu hình test runner tối thiểu nếu chưa có)
- Lệnh build ứng dụng Deskmation (Wails): `pnpm build:deskmation`

## Acceptance Criteria

### Bảo toàn dữ liệu workflow (Phase 0)
- [ ] Nối dây từ mọi output của node Switch (output 0, 1, 2, 3, 4), lưu workflow, đóng và mở lại: tất cả các kết nối vẫn giữ nguyên đúng output index ban đầu.
- [ ] Nối dây từ output của node IF (output 0 và 1), lưu workflow, đóng và mở lại: các kết nối giữ nguyên đúng output index.
- [ ] Bộ unit test round-trip cho serialize/deserialize connections vượt qua kiểm tra tự động (`pnpm --dir deskmation/frontend exec vitest run`).

### Right Dock và Node Creator (Phase 1)
- [ ] Khi mở Editor, Right Dock hiển thị Node Creator ở bên phải màn hình.
- [ ] Khi chọn một node trên Canvas, PropertyPanel thay thế Node Creator trong Right Dock; khi đóng PropertyPanel, Node Creator tự động hiển thị lại.
- [ ] Khi thu gọn Right Dock, Canvas tự động mở rộng chiếm toàn bộ chiều rộng còn lại.
- [ ] Kéo thả node từ Node Creator vào Canvas đặt node chính xác tại vị trí con trỏ thả (`screenToFlowPosition`).
- [ ] Bấm thêm nhiều node liên tiếp không tạo các node chồng khít lên cùng một vị trí.
- [ ] Tìm kiếm trong Node Creator lọc đúng danh sách mà không làm mất dữ liệu descriptor gốc.

### Viewport và tương tác Canvas (Phase 2)
- [ ] Khi mở workflow có một node lần đầu, canvas không bị phóng to vượt quá `maxZoom: 0.9`.
- [ ] Khi mở workflow có nhiều node lần đầu, canvas không bị thu nhỏ dưới `minZoom: 0.2`.
- [ ] Rời khỏi Editor và mở lại cùng một workflow khôi phục chính xác viewport gần nhất đã lưu theo workflow ID.
- [ ] Nút Fit View căn chỉnh toàn bộ các node trong workflow vừa vặn trong khung nhìn Canvas.
- [ ] Các thao tác di chuyển node, chọn node, nối edge, xóa edge và xóa node bằng phím Delete/Backspace hoạt động bình thường.

### Header và Menu (Phase 3)
- [ ] Header không bị tràn nội dung ở các kích thước cửa sổ thông thường.
- [ ] Menu workflow đóng khi chọn một mục hoặc khi nhấn phím Escape.
- [ ] Thao tác Import workflow JSON không làm mất workflow đang mở nếu file nhập vào không hợp lệ.
- [ ] Thao tác Export tạo tệp JSON chứa đúng cấu trúc dữ liệu workflow hiện tại.
- [ ] Menu Editor không chứa các mục Credentials Manager hoặc Application Settings (các mục này được duy trì tại Dashboard).

### Button và Scrollbar (Phase 4)
- [ ] Các button trong phạm vi sử dụng component dùng chung với chiều cao, focus state, disabled state nhất quán.
- [ ] Tất cả icon-only button có thuộc tính `aria-label` cho trợ năng.
- [ ] Scrollbar hoạt động bình thường trên các vùng chỉ định (Node Creator, PropertyPanel, Dashboard list, JSON output) mà không ảnh hưởng đến layout của React Flow.

### Kiểm tra tự động (Automated Verification)
- [ ] Lệnh `pnpm --dir deskmation/frontend build` thực thi thành công không có lỗi.
- [ ] Lệnh `pnpm --dir deskmation/frontend exec vitest run` thực thi thành công tất cả các test case.
- [ ] Lệnh `pnpm build:deskmation` hoàn thành thành công khi có thay đổi ảnh hưởng đến phần Wails.


## Follow-up — 2026-11-03T09:22:34Z

User update & deadline notice:
Thời gian hiện tại là 16:22, người dùng sẽ tan ca vào lúc 17:00 (còn khoảng ~35 phút).
Yêu cầu của người dùng: "5h là thời gian tan ca của tôi, cần hoàn thành nốt các công việc dang dở và lưu lại tiến độ để team làm tiếp vào ngày mai".

Vui lòng:
1. Đánh giá trạng thái các tác vụ đang chạy (in-flight tasks).
2. Hoàn thiện nốt phần việc dang dở hiện tại hoặc đưa về trạng thái ổn định (clean compile, tests passing, checkpoint an toàn).
3. Cập nhật đầy đủ tài liệu tiến độ (PROJECT.md, nhật ký trạng thái) để có thể tiếp tục liền mạch vào ngày mai.
4. Báo cáo lại tóm tắt tiến độ hiện tại và kế hoạch bàn giao để tôi thông báo cho người dùng.
