#!/usr/bin/env bash
# ==============================================================================
# Script: build-deskmation.sh
# Mô tả: Tự động đóng gói ứng dụng Deskmation (Go + Wails v2) trong WSL
#        và copy file thực thi (.exe) ra thư mục Windows (mặc định D:\App\Build)
# ==============================================================================

set -euo pipefail

# ANSI Color codes
BOLD="\033[1m"
GREEN="\033[0;32m"
BLUE="\033[0;34m"
YELLOW="\033[1;33m"
RED="\033[0;31m"
RESET="\033[0m"

# Tự động định vị thư mục gốc của repository
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
DESKMATION_DIR="$ROOT_DIR/deskmation"

# Thư mục đích mặc định (Windows D:\App\Build tương ứng /mnt/d/App/Build trong WSL)
DEFAULT_DEST_DIR="/mnt/d/App/Build"
DEST_DIR="$DEFAULT_DEST_DIR"

SKIP_FRONTEND=""
CLEAN_BUILD=""
VERBOSE_FLAG=""
EXTRA_ARGS=()

# Trợ giúp
show_help() {
  echo -e "${BOLD}SỬ DỤNG:${RESET}"
  echo -e "  bash scripts/build-deskmation.sh [TÙY CHỌN] [THƯ_MỤC_ĐÍCH]"
  echo -e "  pnpm build:deskmation"
  echo ""
  echo -e "${BOLD}MÔ TẢ:${RESET}"
  echo -e "  Build Deskmation thành file .exe trong môi trường WSL và copy ra thư mục Windows (mặc định: D:\\App\\Build)."
  echo ""
  echo -e "${BOLD}TÙY CHỌN:${RESET}"
  echo -e "  -s, --skip-fe       Bỏ qua bước build Frontend (dùng khi chỉ sửa đổi Go backend, build cực nhanh)"
  echo -e "  -c, --clean         Clean thư mục bin trước khi build"
  echo -e "  -v, --verbose       Hiển thị log chi tiết của Wails"
  echo -e "  -d, --dest <path>   Chỉ định thư mục đích (VD: /mnt/d/App/Build hoặc D:\\App\\Build)"
  echo -e "  -h, --help          Hiển thị hướng dẫn này"
  echo ""
  echo -e "${BOLD}VÍ DỤ:${RESET}"
  echo -e "  pnpm build:deskmation"
  echo -e "  bash scripts/build-deskmation.sh"
  echo -e "  bash scripts/build-deskmation.sh -s"
  echo -e "  bash scripts/build-deskmation.sh -d /mnt/d/App/Build"
}

# Phân tích tham số dòng lệnh
while [[ $# -gt 0 ]]; do
  case "$1" in
    -h|--help)
      show_help
      exit 0
      ;;
    -s|--skip-fe)
      SKIP_FRONTEND="-s"
      shift
      ;;
    -c|--clean)
      CLEAN_BUILD="-clean"
      shift
      ;;
    -v|--verbose)
      VERBOSE_FLAG="-v 2"
      shift
      ;;
    -d|--dest)
      DEST_DIR="$2"
      shift 2
      ;;
    *)
      # Nếu đối số là đường dẫn thư mục
      if [[ -z "${DEST_DIR:-}" || "$DEST_DIR" == "$DEFAULT_DEST_DIR" ]]; then
        DEST_DIR="$1"
      else
        EXTRA_ARGS+=("$1")
      fi
      shift
      ;;
  esac
done

# Chuyển đổi định dạng đường dẫn Windows (D:\... hoặc D:/...) sang đường dẫn WSL (/mnt/d/...)
if [[ "$DEST_DIR" =~ ^[A-Za-z]: ]]; then
  DRIVE_LETTER=$(echo "${DEST_DIR:0:1}" | tr '[:upper:]' '[:lower:]')
  REST_PATH="${DEST_DIR:2}"
  REST_PATH="${REST_PATH//\\//}"
  DEST_DIR="/mnt/${DRIVE_LETTER}${REST_PATH}"
fi

# Chuyển đổi đường dẫn WSL sang dạng hiển thị Windows cho người dùng
get_windows_path() {
  local wsl_path="$1"
  if [[ "$wsl_path" =~ ^/mnt/([a-zA-Z])/(.*) ]]; then
    local drive="${BASH_REMATCH[1]}"
    local rest="${BASH_REMATCH[2]}"
    drive=$(echo "$drive" | tr '[:lower:]' '[:upper:]')
    rest="${rest////\\}"
    echo "${drive}:\\${rest}"
  else
    echo "$wsl_path"
  fi
}

WIN_DEST_DIR=$(get_windows_path "$DEST_DIR")

echo -e "${BLUE}${BOLD}======================================================${RESET}"
echo -e "${BLUE}${BOLD}       DESKMATION WINDOWS BUILD & EXPORT (WSL)        ${RESET}"
echo -e "${BLUE}${BOLD}======================================================${RESET}"
echo -e "${BOLD}Thư mục nguồn:${RESET}    $DESKMATION_DIR"
echo -e "${BOLD}Thư mục đích (WSL):${RESET} $DEST_DIR"
echo -e "${BOLD}Thư mục đích (Win):${RESET} $WIN_DEST_DIR"
echo -e "${BLUE}------------------------------------------------------${RESET}"

# Đảm bảo PATH có đầy đủ các công cụ (Go, Node, Wails) từ mise hoặc hệ thống
export PATH="$HOME/.local/share/mise/installs/go/1.23.12/bin:$HOME/.local/share/mise/installs/node/22.23.1/bin:$HOME/go/bin:$HOME/.local/bin:$PATH"

# 1. Kiểm tra môi trường & công cụ
if ! command -v wails &>/dev/null; then
  echo -e "${RED}[ERROR] Không tìm thấy lệnh 'wails'. Vui lòng kiểm tra cài đặt Wails v2 trong WSL.${RESET}"
  exit 1
fi

if ! command -v go &>/dev/null; then
  echo -e "${RED}[ERROR] Không tìm thấy lệnh 'go'.${RESET}"
  exit 1
fi

if [ ! -d "$DESKMATION_DIR" ]; then
  echo -e "${RED}[ERROR] Không tìm thấy thư mục dự án deskmation tại: $DESKMATION_DIR${RESET}"
  exit 1
fi

# 2. Tạo thư mục đích nếu chưa tồn tại
mkdir -p "$DEST_DIR"

TARGET_EXE="$DEST_DIR/deskmation.exe"

# 3. Tiến hành build Wails cho nền tảng Windows
cd "$DESKMATION_DIR"

BUILD_CMD=(wails build -platform windows/amd64)

if [ -n "$SKIP_FRONTEND" ]; then
  BUILD_CMD+=("$SKIP_FRONTEND")
fi

if [ -n "$CLEAN_BUILD" ]; then
  BUILD_CMD+=("$CLEAN_BUILD")
fi

if [ -n "$VERBOSE_FLAG" ]; then
  BUILD_CMD+=($VERBOSE_FLAG)
fi

if [ ${#EXTRA_ARGS[@]} -gt 0 ]; then
  BUILD_CMD+=("${EXTRA_ARGS[@]}")
fi

echo -e "${YELLOW}>> Đang biên dịch Deskmation cho Windows (amd64)...${RESET}"
echo -e "${BLUE}>> Lệnh:${RESET} ${BUILD_CMD[*]}"

START_TIME=$(date +%s)
"${BUILD_CMD[@]}"
END_TIME=$(date +%s)
DURATION=$((END_TIME - START_TIME))

BUILT_EXE="$DESKMATION_DIR/build/bin/deskmation.exe"

if [ ! -f "$BUILT_EXE" ]; then
  echo -e "${RED}[ERROR] Quá trình build thất bại: không tìm thấy file thành phẩm tại $BUILT_EXE${RESET}"
  exit 1
fi

# 4. Copy file thành phẩm ra thư mục Windows
echo -e "${YELLOW}>> Đang sao chép file ra Windows: $WIN_DEST_DIR\\deskmation.exe...${RESET}"

if ! cp -f "$BUILT_EXE" "$TARGET_EXE" 2>/dev/null; then
  echo -e "${RED}[CẢNH BÁO] Không thể ghi đè file $WIN_DEST_DIR\\deskmation.exe!${RESET}"
  echo -e "${YELLOW}>> Nguyên nhân thường gặp: Ứng dụng deskmation.exe đang được mở trên Windows.${RESET}"
  echo -e "${YELLOW}>> Vui lòng tắt cửa sổ Deskmation trên Windows rồi chạy lại lệnh.${RESET}"
  exit 1
fi

# 5. Thông báo kết quả hoàn thành
FILE_SIZE=$(ls -lh "$TARGET_EXE" | awk '{print $5}')

echo -e "${GREEN}${BOLD}======================================================${RESET}"
echo -e "${GREEN}${BOLD}              BUILD HOÀN TẤT THÀNH CÔNG!              ${RESET}"
echo -e "${GREEN}${BOLD}======================================================${RESET}"
echo -e " ${BOLD}Tên file:${RESET}     deskmation.exe"
echo -e " ${BOLD}Dung lượng:${RESET}   $FILE_SIZE"
echo -e " ${BOLD}Thời gian:${RESET}    ${DURATION}s"
echo -e " ${BOLD}Vị trí (Win):${RESET} ${GREEN}${BOLD}$WIN_DEST_DIR\\deskmation.exe${RESET}"
echo -e " ${BOLD}Vị trí (WSL):${RESET} $TARGET_EXE"
echo -e "${GREEN}======================================================${RESET}"
echo -e "${BLUE}Bây giờ bạn có thể mở và sử dụng trực tiếp trên Windows từ:${RESET}"
echo -e "${BOLD}$WIN_DEST_DIR\\deskmation.exe${RESET}\n"
