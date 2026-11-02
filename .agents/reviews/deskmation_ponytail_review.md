# Ponytail Review: `deskmation`

**Target**: `deskmation/`  
**Tool**: `ponytail:ponytail-review`  
**Date**: 2026-11-02  

---

## Findings

deskmation/internal/nodes/desktopnotification/execute.go:L11-21: native: external "beeep" library with 6 transitive dependencies. Wails runtime.SendNotification, 0 deps.
deskmation/internal/nodes/init.go:L36-49: yagni: type aliases and pass-through functions wrapping internal/node. Import deskmation/internal/node directly.
deskmation/internal/nodes/htmlextract/execute.go:L24-40: delete: speculative extractionValues array parsing absent from node schema. Nothing replaces it.
deskmation/internal/nodes/ifcondition/evaluator.go:L25-37: delete: speculative conditions slice extraction when schema only defines a single condition rule. Nothing replaces it.
deskmation/internal/nodes/code/runner.go:L50-61: native: 12-line $now object manually populating 9 date properties into Goja VM. Native JS new Date().
deskmation/internal/nodes/code/runner.go:L34-47: shrink: duplicate console.warn and console.error handler boilerplate. Single loop over ["warn", "error"].
deskmation/internal/nodes/datetime/execute.go:L64-85: stdlib: 7 chained strings.ReplaceAll calls in convertFormatPattern. strings.NewReplacer, 1 pass.
deskmation/internal/nodes/executecommand/execute.go:L16-27: yagni: 12-line toInt helper copy-pasted across itemlists, executecommand, and spreadsheet. Shared helper or inline type assertion.
deskmation/internal/nodes/mysql/execute.go:L35-53: yagni: 19-line getVal closure duplicated identically in postgres/execute.go. Shared helper in sqlutil.
deskmation/internal/nodes/slack/execute.go:L17-19: delete: defaultHTTPClient variable duplicated across slack, discord, and telegram. http.DefaultClient with request context.
deskmation/internal/nodes/stopanderror/execute.go:L29: stdlib: fmt.Errorf("%s", rawMsg). errors.New(rawMsg).
deskmation/internal/model/context.go:L51-56: stdlib: 4-line manual slice allocation and copy in GetNodeLogs. slices.Clone(c.NodeLogs[nodeID]).
deskmation/internal/nodes/itemlists/execute.go:L82-84: stdlib: 3-line slice allocation and copy in sort. slices.Clone(inputItems).
deskmation/internal/nodes/switchnode/execute.go:L21-25: shrink: 5-line loop pre-populating outputs with empty slices. make([][]model.Item, 5), nil slices append identically.
deskmation/internal/trigger/manager.go:L148-151: shrink: 4-line loop calling delete(m.watchers, id) after canceling. clear(m.watchers).
deskmation/internal/nodes/httprequest/execute.go:L49-110: yagni: 62-line worker pool with channels and concurrency throttling for local desktop app. Sequential loop or sync.WaitGroup.
deskmation/internal/nodes/httprequest/execute.go:L449-477: shrink: 29-line duplicated unpacking loops for dataArray and dataMap. Single helper function.
deskmation/internal/expr/evaluator.go:L30-37: shrink: redundant separate cases for map and slice doing identical json.Marshal. case map[string]interface{}, []interface{}:.
deskmation/internal/nodes/emailsend/execute.go:L61-68: shrink: 8-line manual loop chunking base64 string with bounds checking. base64.NewEncoder writing directly to buffer.
deskmation/frontend/src/components/FixedCollection.tsx:L35-43: shrink: 8-line array map updating a single index. Shallow copy and direct index assignment, 2 lines.

---

## Detailed Breakdown

### 1. `native` (Replace dependencies with native platform features)
- **`desktopnotification/execute.go:L11-21`**: Thư viện ngoài `github.com/gen2brain/beeep` kéo theo 6 transitive packages (toast, notify, godbus, ole...). Wails runtime đã có sẵn hàm `runtime.SendNotification(ctx, ...)` đang được dùng tại `app.go:114`.
- **`code/runner.go:L50-61`**: Thủ công build `$now` object với 9 thuộc tính (`iso`, `unix`, `unixMs`, `year`, `month`, `day`, `hour`, `minute`, `second`). JavaScript runtime (Goja) đã hỗ trợ native `new Date()`.

### 2. `stdlib` (Use Go standard library)
- **`datetime/execute.go:L64-85`**: 7 lần gọi `strings.ReplaceAll` nối tiếp nhau trong `convertFormatPattern`. Dùng `strings.NewReplacer(...)` giải quyết trong 1 lần duyệt.
- **`stopanderror/execute.go:L29`**: `fmt.Errorf("%s", rawMsg)` thay bằng `errors.New(rawMsg)`.
- **`model/context.go:L51-56`**: Cấp phát `make([]string, len(logs))` rồi `copy(res, logs)`. Thay bằng `slices.Clone(logs)`.
- **`itemlists/execute.go:L82-84`**: Tương tự, dùng `slices.Clone(inputItems)`.

### 3. `delete` (Dead code & Speculative features)
- **`htmlextract/execute.go:L24-40`**: Code bóc tách `extractionValues` array nhưng trong `schema.go` của node chỉ định nghĩa các trường đơn lẻ (`key`, `cssSelector`, `attribute`, `returnAll`).
- **`ifcondition/evaluator.go:L25-37`**: Code trích xuất mảng `conditions` trong khi schema chỉ hỗ trợ 1 rule đơn lẻ (`field`, `operation`, `value`).
- **`slack/execute.go:L17-19`**: Khai báo biến `defaultHTTPClient` trùng lặp ở `slack`, `discord`, `telegram`. Dùng `http.DefaultClient` kèm context timeout.

### 4. `yagni` (Premature abstractions / Duplications)
- **`init.go:L36-49`**: Lớp wrap `NodeDescriptor`, `NodeHandler`, `Registry` và các hàm trung gian `DefaultRegistry()`, `Register()`. Có thể import trực tiếp `internal/node`.
- **`executecommand/execute.go:L16-27`**: Hàm `toInt` 12 dòng bị copy-paste giống hệt nhau ở 3 package (`itemlists`, `executecommand`, `spreadsheet`).
- **`mysql/execute.go:L35-53`**: Hàm `getVal` 19 dòng giống hệt nhau giữa `mysql` và `postgres`. Nên gom vào `sqlutil`.
- **`httprequest/execute.go:L49-110`**: Worker pool 62 dòng dùng channels (`workTask`, `workResult`), waitgroup để giới hạn concurrency cho ứng dụng desktop chạy local.

### 5. `shrink` (Same logic, fewer lines)
- **`code/runner.go:L34-47`**: Lặp lại boilerplate append log cho `console.warn` và `console.error`.
- **`switchnode/execute.go:L21-25`**: Vòng lặp khởi tạo mảng con `outputs[i] = []model.Item{}` dư thừa vì Go append vào `nil` slice bình thường.
- **`trigger/manager.go:L148-151`**: Vòng lặp `delete(m.watchers, id)`. Thay bằng `clear(m.watchers)`.
- **`httprequest/execute.go:L449-477`**: 2 vòng lặp unpack mảng 10 dòng trùng lặp ở 2 nhánh `dataArray` và `dataMap`.
- **`expr/evaluator.go:L30-37`**: Gộp 2 nhánh type switch map và slice chạy chung `json.Marshal`.
- **`emailsend/execute.go:L61-68`**: Vòng lặp chunk 76 ký tự base64 thủ công.
- **`frontend/src/components/FixedCollection.tsx:L35-43`**: Dùng `.map()` duyệt toàn mảng để update 1 phần tử theo index.

---

**Score**: `net: -238 lines possible.`
