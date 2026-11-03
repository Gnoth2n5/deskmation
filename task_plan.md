# Sửa kế hoạch UI/UX Deskmation

## Goal

Viết lại `.agents/artifact/ke-hoach-toi-uu-ui-ux.md` thành kế hoạch có thể triển khai an toàn, ưu tiên hành vi giống n8n và không làm mất dữ liệu workflow.

## Phases

- [x] Phase 1: Đọc kế hoạch hiện tại và kiểm tra code liên quan.
- [x] Phase 2: Xác định các quyết định kiến trúc cần chốt.
- [x] Phase 3: Viết lại kế hoạch theo thứ tự triển khai và tiêu chí nghiệm thu.
- [x] Phase 4: Đọc lại tài liệu, kiểm tra cấu trúc và diff.

## Decisions

- Dùng một right dock duy nhất với hai chế độ `Node Creator` và `Node Details`.
- Giữ Credentials và Application Settings ở phạm vi Dashboard/global.
- Lưu output bằng `sourceHandle`/output index động.
- Không hardcode danh sách node trong Sidebar.
- Tách thay đổi chức năng thành các phase nhỏ trước khi làm visual polish.

## Next Step

Kế hoạch đã được viết lại và diff đã pass kiểm tra whitespace.

## Errors Encountered

| Error | Attempt | Resolution |
|---|---:|---|
| Không có | 0 | Không áp dụng |
