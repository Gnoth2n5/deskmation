# Deskmation

Ứng dụng Desktop tự động hóa quy trình làm việc (Workflow Automation) siêu nhẹ, hiệu năng cao dành cho Windows, macOS và Linux.

Dự án được xây dựng với:
- **Backend:** Go (Wails v2 runtime + DAG Workflow Execution Engine).
- **Frontend:** React + TypeScript + Vite + Tailwind CSS.
- **Canvas:** React Flow (`@xyflow/react`) cho trải nghiệm kéo-thả trực quan, mượt mà.
- **Bản quyền & License:** Hoàn toàn sạch (Clean-room rewrite), không chứa bất kỳ logic kiểm tra license hay rào cản truy cập nào.

---

## Cấu trúc thư mục tối ưu

```
deskmation/
├── wails.json                    # Cấu hình Wails v2
├── main.go                       # Entry point Wails (kết nối window, events)
├── app.go                        # Controller xử lý IPC giữa Frontend và Go backend
├── go.mod                        # Go dependencies
├── internal/                     # Kiến trúc Core Backend (sạch, module hóa)
│   ├── model/                    # Mô hình dữ liệu n8n-compatible
│   │   ├── workflow.go           # Workflow, Node, Connections, Results
│   │   └── context.go            # ExecutionContext lưu data packet giữa các node
│   ├── core/                     # Bộ máy thực thi (Execution Engine)
│   │   └── engine.go             # Duyệt đồ thị DAG, xếp hàng thực thi
│   ├── nodes/                    # Hệ thống Node tích hợp
│   │   ├── base.go               # NodeHandler interface & NodeDescriptor
│   │   ├── registry.go           # Singleton Node Registry
│   │   ├── manual_trigger.go     # Node Trigger thủ công
│   │   └── http_request.go       # Node gọi REST API (GET, POST,...)
│   └── storage/                  # Module lưu trữ cấu hình & workflow
└── frontend/                     # Giao diện người dùng (React Flow)
    ├── index.html
    ├── vite.config.ts
    ├── src/
    │   ├── main.tsx              # Khởi tạo React 19
    │   ├── App.tsx               # Layout tổng hợp Header + Sidebar + Canvas
    │   ├── components/
    │   │   ├── Header.tsx        # Thanh công cụ: tên workflow, nút Run/Save
    │   │   ├── Sidebar.tsx       # Danh mục các Node có sẵn
    │   │   └── Canvas.tsx        # React Flow canvas (Controls, MiniMap, Grid)
    │   ├── nodes/
    │   │   └── CustomNode.tsx    # Card giao diện cho từng Node trên Canvas
    │   └── types/
    │       └── workflow.ts       # Định nghĩa TypeScript đồng bộ với Go
    └── wailsjs/                  # Auto-generated IPC bindings giữa Go và React
```

---

## Hướng dẫn phát triển

### 1. Chạy chế độ Wails Dev (Live Reload cả Go và React)
```bash
cd deskmation
wails dev
```

### 2. Chạy thử nghiệm Frontend độc lập (Trình duyệt Web thông thường)
Hệ thống đã có sẵn fallback dữ liệu giả lập để phát triển giao diện nhanh trên trình duyệt:
```bash
cd deskmation/frontend
npm run dev
```

### 3. Đóng gói file chạy cho Windows (.exe) và xuất ra D:\App\Build
Từ thư mục gốc dự án:
```bash
pnpm build:deskmation
```
Hoặc từ thư mục `deskmation/`:
```bash
./build.sh
```
*Tùy chọn tiện ích:*
- `./build.sh -s`: Bỏ qua biên dịch Frontend khi chỉ sửa backend Go (build trong ~3 giây).
- `./build.sh -d <path>`: Xuất ra thư mục khác nếu muốn.

File `.exe` thành phẩm sẽ tự động được biên dịch bên trong WSL và sao chép trực tiếp ra `D:\App\Build\deskmation.exe` để chạy trên Windows.
