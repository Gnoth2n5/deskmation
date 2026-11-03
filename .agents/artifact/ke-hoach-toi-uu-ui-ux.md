# Kế hoạch Tối ưu, Nâng cấp & Sửa chữa Giao diện Deskmation (UI/UX)

Tài liệu thiết kế kỹ thuật và kế hoạch triển khai chi tiết cho 6 hạng mục tối ưu hóa UI/UX trên ứng dụng **Deskmation (Desktop Automation)** theo chuẩn giao diện hiện đại của n8n.

---

## 1. Goal Description (Mô tả mục tiêu)

Hiện tại, giao diện ứng dụng Deskmation (đặc biệt là trang Canvas Editor và Dashboard) đã vận hành đầy đủ tính năng nhưng tồn tại một số điểm yếu về mặt trải nghiệm người dùng (UX) và tính đồng bộ thẩm mỹ (UI):

1. **Nút bấm (Buttons) không đồng nhất**: Kích thước (padding, height), bán kính bo góc (radius), màu sắc (indigo, sky, emerald, amber, slate) và hiệu ứng hover/active nằm rải rác ở nhiều component mà chưa có quy chuẩn Design System.
2. **Thanh cuộn (Scrollbar) chưa có CSS**: Các danh sách dài (node catalog, executions table, property panel form, modal, JSON pre) đang dùng thanh cuộn mặc định của hệ điều hành / trình duyệt (to, màu sáng, thô kệch), làm vỡ tone màu Dark Theme (`slate-950`).
3. **Hiện tượng Zoom giật mình khi mới vào trang Editor**: Khi mở workflow (đặc biệt là workflow mới chỉ có 1-2 node), `fitView` của `@xyflow/react` tự động phóng to tối đa (lên tới 200%), khiến node bị phóng khổng lồ tràn màn hình gây giật mình.
4. **Các node nhiều nhánh chưa trực quan (chỉ là các chấm nhỏ)**: Node điều kiện như `deskmation.if` và `deskmation.switch` chỉ có các handle tròn nhỏ xíu đặt tại mép `-right-1.5`, chữ nhãn `true`/`false` đè lên nội dung node, rất khó nhìn và khó kéo dây kết nối so với thiết kế dạng lane/badge rõ ràng của n8n.
5. **Sidebar node đang nằm bên trái và thiếu tính năng Drag & Drop**: Sidebar cố định ở bên trái trong khi n8n đặt catalog bên phải; thiếu thanh tìm kiếm/lọc chuyên nghiệp; chưa hỗ trợ nhấn giữ kéo node trực tiếp thả vào tọa độ canvas mong muốn.
6. **Header trang Editor quá nhiều nút rườm rà**: Header đang chứa tới 9 nút bấm cùng lúc (Back, Name, Active, Credentials, Settings, Import, Export, Save, Run/Stop), làm chật chội thanh điều hướng. Cần gom các nút phụ (Credentials, Import, Export, App Settings) vào Menu Dropdown hoặc Settings Hub gọn gàng giống n8n.

Kế hoạch này giải quyết dứt điểm toàn bộ 6 vấn đề trên một cách bài bản, đảm bảo tính thẩm mỹ, hiệu năng và chuẩn mực kiến trúc React 19 + Tailwind CSS + `@xyflow/react`.

---

## 2. User Review Required (Nội dung cần người dùng duyệt)

> [!IMPORTANT]
> **Vị trí và tương tác của Sidebar Node bên phải:**
> - Thanh Sidebar Node sẽ được chuyển sang cạnh **phải** của Canvas (chuẩn n8n).
> - Khi người dùng click chọn 1 node trên canvas để mở bảng cấu hình thuộc tính (`PropertyPanel`), `PropertyPanel` sẽ ưu tiên hiển thị đè lên hoặc thay thế tạm thời vị trí Sidebar bên phải, kèm nút đóng `✕` để quay lại danh sách node dễ dàng.

> [!NOTE]
> **Cơ chế Gom nút trên Header:**
> - Các nút: **Credentials**, **Import**, **Export**, và **Cài đặt hệ thống (Auto-start / Background)** sẽ được gom vào menu xổ xuống **"Settings / More"** (icon bánh răng `Settings` hoặc menu `⋯`).
> - Header sẽ chỉ giữ lại 3 thành phần chính:
>   1. Bên trái: `← Workflows` (Quay về Dashboard) + `Tên Workflow` + Switch `Active/Inactive`.
>   2. Bên phải: Nút `Save` + Nút `Test Workflow` (chính) + Nút menu `Settings ▾` (phụ).

---

## 3. Open Questions (Câu hỏi làm rõ)

> [!NOTE]
> 1. **Sidebar Node:** Bạn có muốn thanh Sidebar bên phải có nút thu gọn (Collapse / Expand toggle dạng nút `+` hoặc `›`) để mở rộng 100% diện tích canvas khi không cần kéo node không? *(Kế hoạch đề xuất: Có, mặc định mở nhưng có nút thu gọn nhanh)*.
> 2. **Kích thước mặc định của Node IF / Switch:** Khi hiển thị rõ các nhánh `true` (xanh) / `false` (đỏ) dạng badge/tab bên phải, chiều rộng thẻ node sẽ tăng từ `220px` lên khoảng `240px - 260px` để đảm bảo chữ không bị che khuất.

---

## 4. Kiến trúc Tổng thể & Dòng tương tác (Architecture Flow)

```mermaid
flowchart TD
    subgraph Header ["Header Đã Tinh Gọn"]
        H_Left["← Workflows | Tên Workflow | Active Switch"]
        H_Right["Nút Save | Nút Test Workflow | Menu Settings ▾"]
        Menu["Dropdown Menu:<br/>• Credentials Manager<br/>• Import JSON<br/>• Export JSON<br/>• System Settings"]
        H_Right -->|Click| Menu
    end

    subgraph Canvas_Layout ["Trang Canvas Editor (Mới)"]
        direction LR
        CanvasView["ReactFlow Canvas<br/>• Zoom mượt maxZoom: 0.9<br/>• onDrop / onDragOver đón node<br/>• MiniMap & Controls chuẩn Dark"]
        RightArea["Cạnh Phải"]
        
        subgraph RightArea
            SidebarNode["Sidebar Catalog (n8n Style)<br/>• Search box<br/>• Danh mục Triggers/Actions/Logic<br/>• draggable={true} kéo thả node"]
            PropertyPanel["PropertyPanel (Khi chọn Node)<br/>• Cấu hình Parameters & Output<br/>• Unified Buttons"]
        end
        
        SidebarNode -.->|Drag & Drop vào vị trí chuột| CanvasView
    end

    subgraph Design_System ["Design System Nhất Quán"]
        ButtonDS["Component Button Chuẩn<br/>(Variants: primary, secondary, success, danger, ghost<br/>Sizes: sm, md, lg, icon)"]
        ScrollbarDS["CSS Scrollbars Chuẩn Dark Theme<br/>(Slim 6px, bo tròn, tự ẩn khi không cuộn)"]
    end
```

---

## 5. Proposed Changes (Chi tiết các thay đổi mã nguồn)

### 5.1. Thành phần Nút bấm (Button Design System) & Scrollbar CSS

#### [NEW] `deskmation/frontend/src/components/ui/Button.tsx`
Tạo component `Button` tái sử dụng, chuẩn hóa toàn bộ kích thước, màu sắc, bóng đổ và hiệu ứng:
- **Sizes**:
  - `sm`: Cao 32px (`h-8 px-3 text-xs gap-1.5 rounded-lg font-medium`) - Dùng cho Header, toolbar, card actions.
  - `md`: Cao 36px (`h-9 px-3.5 text-xs gap-2 rounded-lg font-medium`) - Dùng cho form action, modal footer.
  - `lg`: Cao 40px (`h-10 px-4 text-sm gap-2 rounded-lg font-semibold`) - Dùng cho primary CTA.
  - `icon-sm`: 32x32px (`w-8 h-8 rounded-lg`) - Cho icon buttons.
- **Variants**:
  - `primary`: Nền `bg-indigo-600 hover:bg-indigo-500 text-white shadow-sm shadow-indigo-600/30`.
  - `success`: Nền `bg-emerald-600 hover:bg-emerald-500 text-white shadow-sm shadow-emerald-600/30`.
  - `danger`: Nền `bg-rose-600 hover:bg-rose-500 text-white shadow-sm shadow-rose-600/30`.
  - `secondary` / `outline`: Nền `bg-slate-900 hover:bg-slate-800 text-slate-200 border border-slate-700/80`.
  - `ghost`: Trong suốt `hover:bg-slate-800/70 text-slate-400 hover:text-white`.

#### [MODIFY] `deskmation/frontend/src/style.css`
Bổ sung CSS tùy biến thanh cuộn cross-browser (WebKit + chuẩn Firefox):
```css
/* Custom Scrollbars */
::-webkit-scrollbar {
  width: 6px;
  height: 6px;
}

::-webkit-scrollbar-track {
  background: transparent;
}

::-webkit-scrollbar-thumb {
  background: rgba(148, 163, 184, 0.25);
  border-radius: 9999px;
  transition: background 0.2s ease;
}

::-webkit-scrollbar-thumb:hover {
  background: rgba(148, 163, 184, 0.45);
}

::-webkit-scrollbar-corner {
  background: transparent;
}

* {
  scrollbar-width: thin;
  scrollbar-color: rgba(148, 163, 184, 0.25) transparent;
}
```

---

### 5.2. Canvas Editor & Khắc phục lỗi Zoom giật mình

#### [MODIFY] `deskmation/frontend/src/components/Canvas.tsx`
- **Khắc phục lỗi Zoom**:
  - Bổ sung `fitViewOptions={{ maxZoom: 0.9, minZoom: 0.4, padding: 0.25 }}` vào `ReactFlow`.
  - Cấu hình `minZoom={0.2}`, `maxZoom={1.5}`.
  - Thiết lập `defaultViewport={{ x: 0, y: 0, zoom: 0.85 }}`.
  - Đảm bảo ngay cả khi workflow chỉ có 1 node trigger thì tỷ lệ hiển thị vẫn cân đối, dễ chịu, không bao giờ bị phóng đại 200%.
- **Hỗ trợ Drag & Drop từ Sidebar**:
  - Tích hợp hook `useReactFlow()` và `ReactFlowProvider`.
  - Bổ sung sự kiện `onDragOver` (`event.preventDefault()`, `dropEffect = 'move'`).
  - Bổ sung sự kiện `onDrop`: Lấy `nodeType` từ `event.dataTransfer`, tính toán tọa độ chính xác bằng `screenToFlowPosition({ x: event.clientX, y: event.clientY })`, sau đó gọi callback `onAddNodeAtPosition(type, position)`.

---

### 5.3. Thiết kế Node Nhiều Nhánh (IF / Switch) theo Chuẩn n8n

#### [MODIFY] `deskmation/frontend/src/nodes/CustomNode.tsx`
- Thay thế các chấm tròn nhỏ mép phải bằng thiết kế **Output Port Lanes / Badges** trực quan:
  - **Node IF (`deskmation.if`)**:
    - Nhánh **True**: Hiển thị nhãn nổi bật dạng pill `true` với viền `border-emerald-500/30`, nền `bg-emerald-500/10`, chữ `text-emerald-400 font-semibold text-[11px]`, kèm Handle tròn nổi bật có hiệu ứng glow xanh ngọc khi hover.
    - Nhánh **False**: Hiển thị nhãn nổi bật dạng pill `false` với viền `border-rose-500/30`, nền `bg-rose-500/10`, chữ `text-rose-400 font-semibold text-[11px]`, kèm Handle tròn nổi bật có hiệu ứng glow đỏ khi hover.
  - **Node Switch (`deskmation.switch`)**:
    - Hiển thị danh sách các cổng ra `0`, `1`, `2`, `3`, `fallback` dạng các hàng kết nối riêng biệt được đánh số và màu sắc phân biệt rõ ràng.
  - Mở rộng chiều rộng node (`min-w-[240px]`), phân chia bố cục giữa icon tiêu đề node và khu vực các cổng ra (output ports) để không bao giờ bị đè chữ.
  - Cải tiến Input Handle bên trái với vòng tròn viền sắc nét, kích thước hit-box lớn hơn giúp người dùng dễ dàng bắt điểm kết nối dây.

---

### 5.4. Sidebar Node bên Phải với Danh mục n8n & Kéo thả (Drag & Drop)

#### [MODIFY] `deskmation/frontend/src/components/Sidebar.tsx`
- **Chuyển đổi vị trí**: Đặt tại cạnh phải (`border-l border-slate-800`), chiều rộng tối ưu `w-72` hoặc `w-80`.
- **Cấu trúc n8n**:
  - Thanh tìm kiếm thông minh (`Search nodes...`) ở trên cùng, hỗ trợ lọc tức thì theo tên node hoặc mô tả.
  - Phân nhóm danh mục rõ ràng bằng các tabs hoặc Accordion:
    - ⚡ **Triggers**: Manual Trigger, Schedule (Cron), Webhook, Local File Watcher.
    - 🌐 **Actions & Integrations**: HTTP Request, File System, Code (JS), Command, Compression, Crypto, SQLite, Postgres, MySQL, Telegram, Discord, Slack, Email.
    - 🔀 **Flow & Logic**: IF (Condition), Switch, Filter, Item Lists, Wait, Stop and Error.
- **Tính năng Kéo thả (Drag & Drop)**:
  - Thẻ node có thuộc tính `draggable={true}`.
  - Bổ sung sự kiện `onDragStart`: Gán dữ liệu `event.dataTransfer.setData('application/reactflow/type', desc.type)`.
  - Icon cầm kéo `GripVertical` xuất hiện khi hover, con trỏ chuột chuyển `cursor-grab` và `cursor-grabbing`.
  - Vẫn hỗ trợ click chuột thông thường để thêm node nhanh nếu người dùng không muốn kéo thả.

---

### 5.5. Tinh gọn Header & Menu Cài đặt Tập trung

#### [MODIFY] `deskmation/frontend/src/components/Header.tsx`
- **Loại bỏ sự rườm rà trên thanh Header**:
  - Không còn 4 nút riêng biệt chiếm chỗ: `Credentials`, `Import`, `Export`, `Settings`.
  - Gom toàn bộ vào một nút menu duy nhất: `<Button variant="secondary" size="sm"><Settings className="w-4 h-4 text-slate-300" /> <span>Settings</span> <ChevronDown className="w-3 h-3" /></Button>`.
- **Nội dung Menu Dropdown / Modal**:
  - 🔑 **Credentials Manager**: Mở modal quản lý khóa bảo mật API/DB.
  - 📥 **Import Workflow JSON**: Tải tệp workflow từ máy tính vào.
  - 📤 **Export Workflow JSON**: Xuất workflow hiện tại ra tệp JSON.
  - ⚙️ **Application Settings**: Cấu hình khởi động cùng máy tính, thông báo desktop, chạy ngầm daemon.
- **Bố cục Header chuẩn**:
  - **Trái**: Nút `← Workflows` (về Dashboard), Tên workflow (inline edit), Switch `Active/Inactive`.
  - **Phải**: Nút `Save` (lưu nhanh), Nút `Test Workflow` (chạy thử nghiệm), Nút menu `Settings ▾`.

---

### 5.6. Điều phối Luồng Giao diện tại `App.tsx`

#### [MODIFY] `deskmation/frontend/src/App.tsx`
- Cập nhật layout flex: Đưa `Sidebar` sang sau `Canvas` (bên phải).
- Xử lý thêm hàm `handleAddNodeAtPosition(type: string, position: { x: number; y: number })` để đặt node đúng vị trí người dùng thả chuột.
- Quản lý đóng/mở giữa `Sidebar` và `PropertyPanel` mượt mà.

---

## 6. Verification Plan (Kế hoạch kiểm thử & nghiệm thu)

### 6.1. Automated Build & Typecheck
Chạy lệnh biên dịch TypeScript và đóng gói Vite để đảm bảo không có lỗi cú pháp, kiểu dữ liệu hay import hỏng:
```bash
npm --prefix deskmation/frontend run build
```

### 6.2. Manual Verification Checklist (Kiểm thử thực tế)
1. **Kiểm tra Kích thước & Màu sắc Nút bấm**:
   - Mở Dashboard, quan sát các nút Add workflow, Import, Delete, Run, Minimize, Quit.
   - Mở Canvas Editor, quan sát nút Workflows, Save, Test Workflow, nút trong menu Settings.
   - Mở PropertyPanel, quan sát nút Cancel, Apply Changes, Copy JSON.
   - *Kỳ vọng*: Chiều cao, padding, màu sắc, bóng đổ và độ bo tròn hoàn toàn đồng nhất theo chuẩn thiết kế.
2. **Kiểm tra Thanh cuộn (Scrollbar)**:
   - Cuộn danh sách node trong Sidebar, cuộn danh sách workflows ở Dashboard, cuộn phần Output JSON và Form parameters trong PropertyPanel.
   - *Kỳ vọng*: Thanh cuộn mỏng (6px), bo tròn, màu xám mờ tinh tế trên nền tối, không xuất hiện thanh cuộn trắng to mặc định.
3. **Kiểm tra Độ phóng to (Zoom) khi vào trang Edit**:
   - Tạo workflow mới hoặc mở workflow có 1 node duy nhất.
   - *Kỳ vọng*: Node hiển thị ở trung tâm với kích thước vừa phải (tỷ lệ 0.85 - 0.9), không bị phóng to choán ngợp toàn màn hình.
4. **Kiểm tra Node Nhiều Nhánh (IF / Switch)**:
   - Thêm node `IF`: Kiểm tra cổng `true` (xanh) và cổng `false` (đỏ) hiển thị rõ ràng dạng badge có nhãn và handle tròn tách biệt.
   - Kéo dây kết nối từ từng cổng sang node khác, đảm bảo màu dây tương ứng và khớp vị trí.
   - Thêm node `Switch`: Kiểm tra các cổng `0, 1, 2, 3, fallback` xếp ngay ngắn và dễ kéo.
5. **Kiểm tra Sidebar bên phải & Kéo thả (Drag & Drop)**:
   - Xác nhận Sidebar nằm ở cạnh phải màn hình.
   - Nhập từ khóa tìm kiếm trong ô Search để lọc node.
   - Nhấn giữ chuột vào 1 node trong sidebar, kéo vào canvas và thả ra. Kiểm tra node xuất hiện đúng vị trí chuột vừa thả.
   - Click đúp hoặc chọn node trên canvas, xác nhận `PropertyPanel` hiển thị hợp lý.
6. **Kiểm tra Header đã tinh gọn**:
   - Quan sát thanh Header: Chỉ còn các nút thiết yếu (Back, Tên, Active, Save, Test, Settings Menu).
   - Bấm vào menu `Settings ▾`, kiểm tra các mục Credentials, Import, Export, App Settings hoạt động chính xác.

