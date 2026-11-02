# Deskmation: Báo cáo Đánh giá & Kế hoạch Chuyển đổi các Node n8n

> **Phiên bản:** 1.0  
> **Ngày lập:** 31/10/2026  
> **Mục tiêu:** Rà soát hệ thống node hiện tại của Deskmation và lập danh mục, thông số kỹ thuật chi tiết các node từ n8n có thể chuyển đổi, tích hợp và tối ưu cho môi trường Desktop Automation (Go + Wails + React Flow).

---

## 1. Tổng quan Kiến trúc Kỹ thuật

Deskmation là nền tảng tự động hóa quy trình làm việc trên Desktop (Desktop Automation) hiệu năng cao, siêu nhẹ:
- **Core Engine:** Viết bằng Go, thực thi đồ thị có hướng không chu trình (DAG Execution Engine), hỗ trợ đa cổng ra (Multi-Output Routing), xử lý đồng thời bằng Goroutines.
- **Dung lượng & Tài nguyên:** Tệp thực thi `.exe` ~15MB, tiêu thụ RAM chỉ ~40MB (so với ~800MB–1.2GB của Electron/Node.js n8n).
- **Mô hình Dữ liệu Tương thích n8n:**
  - Phần tử dữ liệu luồng: `Item` bao gồm `json: map[string]interface{}` và `binary: map[string]BinaryData` (lưu file tạm trên đĩa).
  - Kết nối: `Connections` đồ thị 3 cấp `[SourceNodeID][OutputType][OutputIndex] -> Array of Targets`.
  - Biểu thức nội suy: `{{ $json.field }}`, `{{ $item.json... }}`, `{{ $now }}`.
  - Bảo mật: Credential Vault mã hóa chuẩn AES-256-GCM lưu trữ SQLite cục bộ.

---

## 2. Kiểm toán 8 Node Cốt Lõi Hiện Tại

Hệ thống node hiện tại của Deskmation đã vận hành ổn định và bao phủ các nhu cầu nền tảng:

| STT | Node Deskmation | Node n8n gốc | Phân loại | Tính năng đã hoàn thiện |
|:---:|:---|:---|:---:|:---|
| 1 | `deskmation.manualTrigger` | `manualTrigger` | Trigger | Kích hoạt thủ công từ giao diện canvas |
| 2 | `deskmation.scheduleTrigger` | `scheduleTrigger` | Trigger | Lên lịch chạy định kỳ (Interval giây/phút/giờ và Cron expression) |
| 3 | `deskmation.webhookTrigger` | `webhook` | Trigger | Lắng nghe Webhook HTTP cục bộ qua server tích hợp, trích xuất Header/Query/Body |
| 4 | `deskmation.httpRequest` | `httpRequest` | Action | Hỗ trợ GET/POST/PUT/DELETE/PATCH, Body JSON/Form, Query params, Pagination, Retry, Binary file upload/download |
| 5 | `deskmation.code` | `code` | Action | Chạy JavaScript với Goja VM, hỗ trợ 2 chế độ (All Items / Item Looping), sandbox timeout an toàn, `console.log` |
| 6 | `deskmation.fileSystem` | `readWriteFile` | Action | Đọc/Ghi/Nối/Xóa/Liệt kê file, hỗ trợ chế độ Text và Binary |
| 7 | `deskmation.if` | `if` | Logic | Rẽ nhánh đa cổng ra (`true`/`false`), so sánh chuỗi, số, boolean, Regex và Ngày tháng (Date) |
| 8 | `deskmation.set` | `set` | Logic | Thêm/Sửa/Xóa trường dữ liệu, hỗ trợ Key-Value builder trực quan và chế độ JSON nâng cao |

---

## 3. Danh mục Chi tiết các Node n8n Có Thể Chuyển Đổi sang Deskmation

Dựa trên lợi thế chạy trực tiếp trên hệ điều hành của ứng dụng Desktop, các node n8n được chọn lọc và chuẩn hóa theo 6 nhóm chức năng:

```mermaid
mindmap
  root((Kho Node Deskmation))
    Desktop & OS Native
      ExecuteCommand (CLI/Shell)
      LocalFileTrigger (Watcher)
      Compression (Zip/Gzip)
      Crypto (MD5/SHA/AES)
      DesktopNotification
      SSH / SFTP
    Flow Control
      Switch (Multi-branch)
      Filter
      ItemLists (Split/Sort/Limit)
      Wait (Sleep delay)
      StopAndError
      Merge
    Data & File Parsers
      Spreadsheet (Excel/CSV)
      HtmlExtract (Web Scraping)
      DateTime Math
      FormatConvert (XML/Markdown)
      ReadPdf
    Databases
      SQLite
      PostgreSQL
      MySQL
      Redis
    Communication
      Telegram Bot
      Discord Webhook
      Slack
      EmailSend (SMTP)
    Desktop AI
      Ollama (Local Offline LLM)
      OpenAI / Gemini API
```

---

### Nhóm 1: Desktop, CLI & Hệ Điều Hành *(Ưu tiên Cao Nhất)*

Các node này biến Deskmation thành trợ thủ đắc lực trên máy tính người dùng mà n8n bản Cloud không làm được hoặc bị hạn chế sandbox:

#### 1.1. `ExecuteCommand` (Chạy lệnh Command Line / Terminal)
- **Node n8n:** `n8n-nodes-base.executeCommand`
- **Tên Deskmation:** `deskmation.executeCommand`
- **Cổng:** In: `main` (1) | Out: `main` (1)
- **Thư viện Go:** `os/exec`, `bytes`, `context` (Standard library)
- **Tham số (Properties):**
  - `command` (string, textarea): Câu lệnh cần thực thi (vd: `python script.py`, `git pull`, `curl ...`).
  - `shell` (options): `bash`, `sh`, `cmd.exe`, `powershell`.
  - `cwd` (string): Thư mục làm việc (Working directory).
  - `timeout` (number): Thời gian tối đa cho phép chạy (giây).
  - `continueOnError` (boolean): Tiếp tục nếu exit code != 0.
- **Dữ liệu đầu ra:** `{ exitCode, stdout, stderr, executionTime }`.
- **Độ phức tạp:** **Rất thấp** (Khoảng 80 dòng code Go).

#### 1.2. `LocalFileTrigger` (Theo dõi Thư mục Tự động)
- **Node n8n:** `n8n-nodes-base.localFileTrigger`
- **Tên Deskmation:** `deskmation.localFileTrigger`
- **Cổng:** Out: `main` (1)
- **Thư viện Go:** `github.com/fsnotify/fsnotify`
- **Tham số:**
  - `folderPath` (string): Đường dẫn thư mục cần giám sát (vd: `C:\Users\Admin\Downloads`).
  - `events` (options multi): `create`, `write`, `remove`, `rename`.
  - `fileFilter` (string): Glob pattern lọc đuôi file (vd: `*.xlsx`, `*.pdf`, `*.*`).
  - `debounceMs` (number): Thời gian chờ file ghi xong hoàn toàn (mặc định 500ms).
- **Dữ liệu đầu ra:** `{ event, filePath, fileName, fileExtension, fileSize, timestamp }`.
- **Độ phức tạp:** **Trung bình** (Cần gắn vào Trigger Manager chạy nền).

#### 1.3. `Compression` (Nén & Giải nén Tệp tin)
- **Node n8n:** `n8n-nodes-base.compression`
- **Tên Deskmation:** `deskmation.compression`
- **Cổng:** In: `main` (1) | Out: `main` (1)
- **Thư viện Go:** `archive/zip`, `archive/tar`, `compress/gzip` (Standard library, 0 dependency)
- **Tham số:**
  - `operation` (options): `zip`, `unzip`, `gzip`, `gunzip`.
  - `sourcePath` (string): Đường dẫn file hoặc thư mục nguồn.
  - `destinationPath` (string): Thư mục giải nén hoặc đường dẫn file nén đích.
- **Độ phức tạp:** **Thấp**.

#### 1.4. `Crypto` (Mã hóa & Băm Dữ liệu)
- **Node n8n:** `n8n-nodes-base.crypto`
- **Tên Deskmation:** `deskmation.crypto`
- **Cổng:** In: `main` (1) | Out: `main` (1)
- **Thư viện Go:** `crypto/md5`, `crypto/sha256`, `crypto/hmac`, `encoding/base64`
- **Tham số:**
  - `action` (options): `hash`, `hmac`, `base64Encode`, `base64Decode`.
  - `algorithm` (options): `md5`, `sha1`, `sha256`, `sha512`.
  - `value` (string): Giá trị chuỗi cần xử lý.
  - `secretKey` (string, password): Secret key (nếu dùng HMAC).
- **Độ phức tạp:** **Rất thấp**.

#### 1.5. `DesktopNotification` (Thông báo Hệ thống Native)
- **Tên Deskmation:** `deskmation.desktopNotification`
- **Cổng:** In: `main` (1) | Out: `main` (1)
- **Thư viện Go:** Tích hợp trực tiếp qua Wails Runtime Event hoặc thư viện native `github.com/gen2brain/beeep`
- **Tham số:**
  - `title` (string): Tiêu đề thông báo (vd: "Sao lưu thành công!").
  - `message` (string): Nội dung thông báo chi tiết.
  - `sound` (boolean): Phát âm thanh cảnh báo của hệ điều hành.
- **Độ phức tạp:** **Rất thấp**.

---

### Nhóm 2: Điều hướng Luồng & Thao tác Dữ liệu (Flow Control & Data Transform)

#### 2.1. `Switch` (Phân nhánh Đa Cổng ra)
- **Node n8n:** `n8n-nodes-base.switch`
- **Tên Deskmation:** `deskmation.switch`
- **Cổng:** In: `main` (1) | Out: Mảng từ 2 đến 5 cổng (`["0", "1", "2", "3", "fallback"]`)
- **Nguyên lý:** Đánh giá từng quy tắc (rules), item nào khớp quy tắc thứ `i` sẽ được định tuyến ra cổng ra `i`. Engine Deskmation đã có sẵn kiến trúc `[][]model.Item` nên khớp hoàn toàn!
- **Độ phức tạp:** **Thấp**.

#### 2.2. `Filter` (Lọc Dữ liệu Item)
- **Node n8n:** `n8n-nodes-base.filter`
- **Tên Deskmation:** `deskmation.filter`
- **Cổng:** In: `main` (1) | Out: `main` (1) (chỉ trả về các item thỏa mãn điều kiện)
- **Độ phức tạp:** **Rất thấp** (Tái sử dụng evaluator so sánh của `ifCondition`).

#### 2.3. `ItemLists` (Thao tác Danh sách Dữ liệu)
- **Node n8n:** `n8n-nodes-base.itemLists`
- **Tên Deskmation:** `deskmation.itemLists`
- **Cổng:** In: `main` (1) | Out: `main` (1)
- **Tham số & Nghiệp vụ:**
  - `operation` (options):
    - `splitOutItems`: Trích xuất mảng JSON bên trong 1 trường thành nhiều Items độc lập.
    - `concatenateItems`: Gộp tất cả Items thành một mảng duy nhất trong 1 Item.
    - `sort`: Sắp xếp danh sách items theo trường (A-Z hoặc Z-A, số hoặc chữ).
    - `limit`: Lấy tối đa N items đầu tiên / bỏ qua N items.
    - `removeDuplicates`: Khử trùng lặp dựa trên giá trị của một trường khóa.
- **Độ phức tạp:** **Thấp**.

#### 2.4. `Wait` (Tạm dừng Luồng)
- **Node n8n:** `n8n-nodes-base.wait`
- **Tên Deskmation:** `deskmation.wait`
- **Cổng:** In: `main` (1) | Out: `main` (1)
- **Tham số:** `amount` (number), `unit` (seconds/minutes).
- **Cơ chế Go:** Dùng `select` giữa `time.After(...)` và `ctx.Done()` để cho phép người dùng ấn nút "Stop Workflow" hủy dừng ngay lập tức mà không treo bộ nhớ.
- **Độ phức tạp:** **Rất thấp**.

#### 2.5. `StopAndError` (Chủ động Dừng Luồng và Báo lỗi)
- **Node n8n:** `n8n-nodes-base.stopAndError`
- **Tên Deskmation:** `deskmation.stopAndError`
- **Cổng:** In: `main` (1) | Out: Không có cổng ra
- **Tham số:** `errorMessage` (string).
- **Độ phức tạp:** **Rất thấp**.

---

### Nhóm 3: Tài liệu & Bóc tách Dữ liệu (Document & Scraping)

#### 3.1. `SpreadsheetFile` (Đọc & Ghi File Excel / CSV)
- **Node n8n:** `n8n-nodes-base.spreadsheetFile`
- **Tên Deskmation:** `deskmation.spreadsheet`
- **Cổng:** In: `main` (1) | Out: `main` (1)
- **Thư viện Go:** `github.com/xuri/excelize/v2` (Thư viện xử lý Excel hàng đầu thế giới trên Go), `encoding/csv`
- **Tham số & Chế độ:**
  - `operation`: `readFromFile` (Đọc Excel/CSV -> mảng Items JSON), `writeToFile` (Ghi mảng Items JSON -> file `.xlsx`/`.csv`).
  - `filePath`: Đường dẫn file.
  - `sheetName`: Tên bảng tính (mặc định Sheet1).
  - `headerRow`: Dòng tiêu đề (mặc định dòng 1).
- **Hiệu năng:** Đọc file Excel 100.000 dòng trong ~0.8 giây, tiết kiệm RAM gấp 10 lần so với thư viện JS `xlsx` trong n8n.
- **Độ phức tạp:** **Trung bình**.

#### 3.2. `HtmlExtract` (Web Scraping & Bóc tách HTML)
- **Node n8n:** `n8n-nodes-base.htmlExtract`
- **Tên Deskmation:** `deskmation.htmlExtract`
- **Cổng:** In: `main` (1) | Out: `main` (1)
- **Thư viện Go:** `github.com/PuerkitoBio/goquery`
- **Tham số:**
  - `source`: Chuỗi HTML lấy từ HTTP Request trước đó.
  - `extractionValues`: Danh sách ánh xạ `{ key: "title", cssSelector: "h1.entry-title", attribute: "text" | "href" | "src" }`.
- **Độ phức tạp:** **Thấp**.

#### 3.3. `DateTime` (Xử lý Ngày Tháng)
- **Node n8n:** `n8n-nodes-base.dateTime`
- **Tên Deskmation:** `deskmation.dateTime`
- **Cổng:** In: `main` (1) | Out: `main` (1)
- **Thư viện Go:** `time` (Standard library)
- **Tham số:** Định dạng chuỗi ngày tháng, cộng/trừ ngày/giờ, chuyển đổi múi giờ (Timezone UTC, Asia/Ho_Chi_Minh).
- **Độ phức tạp:** **Rất thấp**.

---

### Nhóm 4: Cơ sở Dữ liệu & Lưu trữ (Databases)

#### 4.1. `SQLite` (Truy vấn CSDL SQLite Cục bộ)
- **Tên Deskmation:** `deskmation.sqlite`
- **Cổng:** In: `main` (1) | Out: `main` (1)
- **Thư viện Go:** Tận dụng driver SQLite sẵn có trong dự án (`modernc.org/sqlite` thuần Go, không cần cài CGO).
- **Tham số:** `databasePath` (đường dẫn file `.db`), `query` (câu lệnh SQL SELECT, INSERT, UPDATE).
- **Độ phức tạp:** **Thấp**.

#### 4.2. `PostgreSQL` & `MySQL`
- **Node n8n:** `n8n-nodes-base.postgres`, `n8n-nodes-base.mySql`
- **Tên Deskmation:** `deskmation.postgres`, `deskmation.mysql`
- **Thư viện Go:** `github.com/jackc/pgx/v5`, `github.com/go-sql-driver/mysql`
- **Credential:** Đăng ký type `postgresAuth` / `mysqlAuth` vào Credential Vault của Deskmation.
- **Độ phức tạp:** **Trung bình**.

---

### Nhóm 5: Giao tiếp & Thông báo (Communication & Notifications)

#### 5.1. `Telegram`
- **Node n8n:** `n8n-nodes-base.telegram`
- **Tên Deskmation:** `deskmation.telegram`
- **Cổng:** In: `main` (1) | Out: `main` (1)
- **Thực thi:** Gọi REST API Telegram Bot (`https://api.telegram.org/bot<token>/sendMessage` hoặc `sendDocument`).
- **Credential:** `telegramApi` (Bot Token).
- **Độ phức tạp:** **Rất thấp**.

#### 5.2. `Discord` & `Slack`
- **Node n8n:** `n8n-nodes-base.discord`, `n8n-nodes-base.slack`
- **Tên Deskmation:** `deskmation.discord`, `deskmation.slack`
- **Thực thi:** Gửi Webhook message với JSON payload định dạng sẵn.
- **Độ phức tạp:** **Rất thấp**.

#### 5.3. `EmailSend` (Gửi Email Báo cáo qua SMTP)
- **Node n8n:** `n8n-nodes-base.emailSend`
- **Tên Deskmation:** `deskmation.emailSend`
- **Thư viện Go:** `net/smtp`, hỗ trợ HTML body và file đính kèm từ Binary Data.
- **Credential:** `smtp` (Host, Port, User, Password, SSL/TLS).
- **Độ phức tạp:** **Thấp**.

---

### Nhóm 6: AI & Trí tuệ Nhân tạo Cục bộ (Local & Cloud AI) *(Trạng thái: ⏸️ Pending)*

> **Ghi chú:** Nhóm 6 hiện tại chưa cần dùng đến nên tạm thời để trạng thái **Pending (Tạm hoãn)**, sẽ triển khai sau khi có nhu cầu sử dụng thực tế.

#### 6.1. `Ollama` *(Node Độc Bản cho Desktop Automation)* - ⏸️ Pending
- **Tên Deskmation:** `deskmation.ollama`
- **Mô tả:** Kết nối trực tiếp tới Ollama đang chạy trên máy tính (`http://localhost:11434`) để xử lý AI hoàn toàn Offline, miễn phí và bảo mật tuyệt đối.
- **Tham số:**
  - `model` (string): `llama3`, `qwen2.5`, `deepseek-r1`, `mistral`.
  - `prompt` (textarea): Câu lệnh prompt (hỗ trợ biểu thức `{{ $json.content }}`).
  - `systemMessage` (textarea): Hướng dẫn vai trò cho AI.
  - `temperature` (number): 0.1 đến 1.0.
  - `jsonOutput` (boolean): Bắt buộc model trả về JSON hợp lệ.
- **Độ phức tạp:** **Rất thấp** (Client HTTP JSON chuẩn).

#### 6.2. `OpenAI` & `Gemini` (Cloud LLM) - ⏸️ Pending
- **Tên Deskmation:** `deskmation.openai`, `deskmation.gemini`
- **Credential:** `openAiApi`, `geminiApi`.
- **Độ phức tạp:** **Thấp**.

---

## 4. Ma trận So sánh & Trạng thái Tiến độ Triển khai

| Nhóm | Tên Node | Độ Phức Tạp | Tương Thích n8n | Thư Viện Go | Ưu Tiên | Trạng Thái |
|:---|:---|:---:|:---:|:---|:---:|:---:|
| **OS** | `deskmation.executeCommand` | ⭐ Rất thấp | 100% | `os/exec` (Standard) | P1 | ✅ **Hoàn thành** |
| **Trigger** | `deskmation.localFileTrigger` | ⭐⭐ Trung bình | 95% | `fsnotify/fsnotify` | P1 | ✅ **Hoàn thành** |
| **OS** | `deskmation.compression` | ⭐ Thấp | 100% | `archive/zip` (Standard) | P1 | ✅ **Hoàn thành** |
| **OS** | `deskmation.crypto` | ⭐ Rất thấp | 100% | `crypto/*` (Standard) | P1 | ✅ **Hoàn thành** |
| **OS** | `deskmation.desktopNotification` | ⭐ Rất thấp | Mới | `gen2brain/beeep` | P1 | ✅ **Hoàn thành** |
| **Logic** | `deskmation.switch` | ⭐ Rất thấp | 100% | Native Go | P1 | ✅ **Hoàn thành** |
| **Logic** | `deskmation.filter` | ⭐ Rất thấp | 100% | Native Go | P1 | ✅ **Hoàn thành** |
| **Logic** | `deskmation.itemLists` | ⭐ Thấp | 95% | Native Go | P1 | ✅ **Hoàn thành** |
| **Logic** | `deskmation.wait` | ⭐ Rất thấp | 100% | `time` (Standard) | P1 | ✅ **Hoàn thành** |
| **Logic** | `deskmation.stopAndError` | ⭐ Rất thấp | 100% | Native Go | P1 | ✅ **Hoàn thành** |
| **Doc** | `deskmation.spreadsheet` | ⭐⭐ Trung bình | 95% | `xuri/excelize/v2` | P2 | ✅ **Hoàn thành** |
| **Doc** | `deskmation.htmlExtract` | ⭐ Thấp | 100% | `PuerkitoBio/goquery` | P2 | ✅ **Hoàn thành** |
| **Doc** | `deskmation.dateTime` | ⭐ Rất thấp | 100% | `time` (Standard) | P2 | ✅ **Hoàn thành** |
| **DB** | `deskmation.sqlite` | ⭐ Thấp | 90% | `modernc.org/sqlite` | P2 | ✅ **Hoàn thành** |
| **DB** | `deskmation.postgres` | ⭐⭐ Trung bình | 95% | `jackc/pgx/v5` | P2 | ✅ **Hoàn thành** |
| **DB** | `deskmation.mysql` | ⭐⭐ Trung bình | 95% | `go-sql-driver/mysql` | P2 | ✅ **Hoàn thành** |
| **Alert** | `deskmation.telegram` | ⭐ Rất thấp | 100% | `net/http` (Standard) | P2 | ✅ **Hoàn thành** |
| **Alert** | `deskmation.discord` | ⭐ Rất thấp | 100% | `net/http` (Standard) | P2 | ✅ **Hoàn thành** |
| **Alert** | `deskmation.slack` | ⭐ Rất thấp | 100% | `net/http` (Standard) | P2 | ✅ **Hoàn thành** |
| **Alert** | `deskmation.emailSend` | ⭐ Thấp | 95% | `net/smtp` (Standard) | P2 | ✅ **Hoàn thành** |
| **AI** | `deskmation.ollama` (Local AI) | ⭐ Rất thấp | Mới | `net/http` (Standard) | P3 | ⏸️ **Pending (Tạm hoãn)** |
| **AI** | `deskmation.openai` / `gemini` | ⭐ Thấp | 95% | `net/http` (Standard) | P3 | ⏸️ **Pending (Tạm hoãn)** |
| **OS** | `deskmation.ssh` | ⭐⭐ Trung bình | 90% | `golang.org/x/crypto/ssh` | P3 | ⏸️ **Pending (Tạm hoãn)** |

---

## 5. Lộ trình Triển khai (Implementation Status)

```
┌────────────────────────────────────────────────────────────────────────┐
│ Nhóm 1: Desktop, CLI & Hệ điều hành                                    │ [✅ ĐÃ HOÀN THÀNH]
│ ────────────────────────────────────────────────────────────────────── │
│ • deskmation.executeCommand   • deskmation.localFileTrigger            │
│ • deskmation.compression      • deskmation.crypto                      │
│ • deskmation.desktopNotification                                       │
└────────────────────────────────────┬───────────────────────────────────┘
                                     │
                                     ▼
┌────────────────────────────────────────────────────────────────────────┐
│ Nhóm 2: Điều hướng Luồng & Thao tác Dữ liệu                            │ [✅ ĐÃ HOÀN THÀNH]
│ ────────────────────────────────────────────────────────────────────── │
│ • deskmation.switch           • deskmation.filter                      │
│ • deskmation.itemLists        • deskmation.wait                        │
│ • deskmation.stopAndError                                              │
└────────────────────────────────────┬───────────────────────────────────┘
                                     │
                                     ▼
┌────────────────────────────────────────────────────────────────────────┐
│ Nhóm 3: Tài liệu & Bóc tách Dữ liệu                                    │ [✅ ĐÃ HOÀN THÀNH]
│ ────────────────────────────────────────────────────────────────────── │
│ • deskmation.spreadsheet (Excel & CSV)                                 │
│ • deskmation.htmlExtract (Web Scraping CSS Selector)                   │
│ • deskmation.dateTime (Format / Math / Timezone)                       │
└────────────────────────────────────┬───────────────────────────────────┘
                                     │
                                     ▼
┌────────────────────────────────────────────────────────────────────────┐
│ Nhóm 4: Cơ sở Dữ liệu & Lưu trữ (Shared sqlutil Engine)                │ [✅ ĐÃ HOÀN THÀNH]
│ ────────────────────────────────────────────────────────────────────── │
│ • deskmation.sqlite           • deskmation.postgres                    │
│ • deskmation.mysql                                                     │
└────────────────────────────────────┬───────────────────────────────────┘
                                     │
                                     ▼
┌────────────────────────────────────────────────────────────────────────┐
│ Nhóm 5: Giao tiếp & Thông báo                                          │ [✅ ĐÃ HOÀN THÀNH]
│ ────────────────────────────────────────────────────────────────────── │
│ • deskmation.telegram         • deskmation.discord                     │
│ • deskmation.slack            • deskmation.emailSend (MIME + SMTP)     │
└────────────────────────────────────┬───────────────────────────────────┘
                                     │
                                     ▼
┌────────────────────────────────────────────────────────────────────────┐
│ Nhóm 6: AI & Trí tuệ Nhân tạo Cục bộ                                   │ [⏸️ PENDING]
│ ────────────────────────────────────────────────────────────────────── │
│ • deskmation.ollama (Chưa cần dùng đến, tạm thời hoãn)                │
│ • deskmation.openai / gemini (Chưa cần dùng đến, tạm thời hoãn)        │
└────────────────────────────────────────────────────────────────────────┘
```

---

## 6. Mẫu Kiến trúc Chuẩn để Thêm Node Mới vào Deskmation

Mỗi node mới chỉ cần tạo một thư mục con trong `deskmation/internal/nodes/<nodename>/` gồm 4 file chuẩn:

```
deskmation/internal/nodes/<nodename>/
├── schema.go      # Khai báo Properties động để Frontend tự render form
├── node.go        # Khai báo NodeDescriptor (Type, Name, Icon, Category, Outputs)
├── execute.go     # Triển khai hàm Execute(ctx, execCtx, node, inputItems)
└── node_test.go   # Unit test độc lập kiểm thử các case thành công/thất bại
```

Đăng ký node vào hệ thống chỉ tốn **1 dòng duy nhất** trong `deskmation/internal/nodes/init.go`:
```go
import _ "deskmation/internal/nodes/<nodename>"
```
Frontend React Flow sẽ tự động nhận diện node qua IPC `GetNodeDescriptors()` mà không cần viết lại form cấu hình thủ công!
