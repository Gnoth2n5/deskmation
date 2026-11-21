# Findings

- `App.tsx` chỉ serialize `output-1` riêng; `output-2`, `output-3` và `output-4` bị lưu thành output `0`.
- `Sidebar` hiện lấy dữ liệu từ `NodeDescriptor`; kế hoạch không nên tạo danh sách node tĩnh.
- `PropertyPanel` hiện là overlay bên phải của vùng Canvas. Chỉ đổi thứ tự flex sẽ không làm nó thay thế Sidebar.
- n8n tách Node Creator, Node Details và menu workflow theo phạm vi chức năng.
- `fitView` tính lại viewport; `defaultViewport` không đủ để đảm bảo một zoom cố định.
- Build frontend hiện tại pass bằng `pnpm --dir deskmation/frontend build`.
