#!/usr/bin/env bash
set -euo pipefail

ACE_ROOT="${ACE_ROOT:-/opt/ace}"
if [[ -f /opt/ace/panel/storage/config.yml ]]; then
  CFG_ROOT="$(grep -E '^[[:space:]]*root:[[:space:]]*' /opt/ace/panel/storage/config.yml | head -n1 | awk '{gsub(/["'\'']/, "", $2); print $2}' || true)"
  if [[ -n "${CFG_ROOT}" ]]; then
    ACE_ROOT="${CFG_ROOT}"
  fi
fi

SERVICE_FILE="/etc/systemd/system/acepanel.service"
CLI_BIN="/usr/local/sbin/acepanel"
AUTO_YES="false"

for arg in "$@"; do
  case "${arg}" in
    -y|--yes) AUTO_YES="true" ;;
  esac
done

if [[ "$(id -u)" -ne 0 ]]; then
  echo "Lỗi: Vui lòng chạy script bằng quyền root (sudo)." >&2
  exit 1
fi

if [[ "${AUTO_YES}" != "true" ]]; then
  echo "Cảnh báo: Thao tác này sẽ gỡ bỏ hoàn toàn AcePanel và xóa toàn bộ dữ liệu tại ${ACE_ROOT} (bao gồm website, cơ sở dữ liệu và bản sao lưu)."
  read -r -p "Bạn có chắc chắn muốn tiếp tục? [y/N]: " CONFIRM </dev/tty
  if [[ ! "${CONFIRM}" =~ ^[Yy]$ ]]; then
    echo "Đã hủy thao tác gỡ cài đặt."
    exit 0
  fi
fi

echo "==> Dừng và vô hiệu hóa dịch vụ AcePanel..."
if command -v systemctl >/dev/null 2>&1; then
  systemctl stop acepanel 2>/dev/null || true
  systemctl disable acepanel 2>/dev/null || true

  for unit in /etc/systemd/system/*.service; do
    [[ -f "${unit}" ]] || continue
    if grep -q "${ACE_ROOT}/server" "${unit}" 2>/dev/null; then
      unit_name="$(basename "${unit}")"
      systemctl stop "${unit_name}" 2>/dev/null || true
      systemctl disable "${unit_name}" 2>/dev/null || true
      rm -f "${unit}"
    fi
  done

  rm -f "${SERVICE_FILE}"
  systemctl daemon-reload 2>/dev/null || true
fi

if [[ -L /usr/local/bin/nginx ]] && [[ "$(readlink -f /usr/local/bin/nginx 2>/dev/null || true)" == "${ACE_ROOT}/"* ]]; then
  rm -f /usr/local/bin/nginx
fi

rm -f "${CLI_BIN}"
rm -rf "${ACE_ROOT}"

echo "==> Đã gỡ cài đặt AcePanel hoàn tất."
