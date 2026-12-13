#!/usr/bin/env bash
set -euo pipefail

ACE_REPO="${ACE_REPO:-Hong98/acepanel}"
ACE_ROOT="${ACE_ROOT:-/opt/ace}"
PANEL_DIR="${ACE_ROOT}/panel"
STORAGE_DIR="${PANEL_DIR}/storage"
SERVICE_FILE="/etc/systemd/system/acepanel.service"
CLI_BIN="/usr/local/sbin/acepanel"
REQUESTED_TAG="${1:-}"

if [[ "$(id -u)" -ne 0 ]]; then
  echo "Lỗi: Vui lòng chạy script bằng quyền root (sudo)." >&2
  exit 1
fi

if [[ "$(uname -s)" != "Linux" ]]; then
  echo "Lỗi: AcePanel chỉ hỗ trợ hệ điều hành Linux." >&2
  exit 1
fi

if ! command -v systemctl >/dev/null 2>&1; then
  echo "Lỗi: Hệ thống không có systemd." >&2
  exit 1
fi

case "$(uname -m)" in
  x86_64|amd64) ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *)
    echo "Lỗi: Không hỗ trợ kiến trúc CPU $(uname -m)." >&2
    exit 1
    ;;
esac

install_deps() {
  if command -v apt-get >/dev/null 2>&1; then
    export DEBIAN_FRONTEND=noninteractive
    apt-get update -y
    apt-get install -y curl wget git unzip zip tar xz-utils bzip2 zstd p7zip-full aria2 ufw ca-certificates
  elif command -v dnf >/dev/null 2>&1; then
    dnf install -y curl wget git unzip zip tar xz bzip2 zstd p7zip p7zip-plugins aria2 firewalld ca-certificates
  elif command -v yum >/dev/null 2>&1; then
    yum install -y curl wget git unzip zip tar xz bzip2 zstd p7zip p7zip-plugins aria2 firewalld ca-certificates
  elif command -v pacman >/dev/null 2>&1; then
    pacman -Sy --noconfirm curl wget git unzip zip tar xz bzip2 zstd 7zip aria2 ca-certificates
  elif command -v apk >/dev/null 2>&1; then
    apk add --no-cache curl wget git unzip zip tar xz bzip2 zstd 7zip aria2 ca-certificates
  else
    echo "Lỗi: Không tìm thấy trình quản lý gói hỗ trợ." >&2
    exit 1
  fi
}

echo "==> Kiểm tra và cài đặt gói phụ thuộc..."
install_deps

resolve_tag() {
  if [[ -n "${REQUESTED_TAG}" ]]; then
    echo "${REQUESTED_TAG}"
    return
  fi

  local tag
  tag="$(curl -fsSL "https://api.github.com/repos/${ACE_REPO}/releases/latest" \
    | grep -m1 '"tag_name"' \
    | sed -E 's/.*"tag_name"[[:space:]]*:[[:space:]]*"([^"]+)".*/\1/' || true)"

  if [[ -z "${tag}" ]]; then
    tag="$(curl -fsSL "https://api.github.com/repos/${ACE_REPO}/releases?per_page=1" \
      | grep -m1 '"tag_name"' \
      | sed -E 's/.*"tag_name"[[:space:]]*:[[:space:]]*"([^"]+)".*/\1/' || true)"
  fi

  if [[ -z "${tag}" ]]; then
    echo "Lỗi: Không tìm thấy bản phát hành nào tại https://github.com/${ACE_REPO}/releases" >&2
    exit 1
  fi

  echo "${tag}"
}

TAG="$(resolve_tag)"
VERSION="${TAG#v}"
ZIP_NAME="panel_${VERSION}_linux_${ARCH}.zip"
CHECKSUM_NAME="panel_${VERSION}_checksums.txt"
BASE_URL="https://github.com/${ACE_REPO}/releases/download/${TAG}"

TMP_DIR="$(mktemp -d)"
cleanup() {
  rm -rf "${TMP_DIR}"
}
trap cleanup EXIT

echo "==> Tải AcePanel ${TAG} (${ARCH})..."
curl -fL --retry 3 -o "${TMP_DIR}/${ZIP_NAME}" "${BASE_URL}/${ZIP_NAME}"
curl -fL --retry 3 -o "${TMP_DIR}/${CHECKSUM_NAME}" "${BASE_URL}/${CHECKSUM_NAME}"

echo "==> Kiểm tra mã băm SHA-256..."
(cd "${TMP_DIR}" && sha256sum -c "${CHECKSUM_NAME}" --ignore-missing)

echo "==> Giải nén và cài đặt vào ${ACE_ROOT}..."
unzip -q "${TMP_DIR}/${ZIP_NAME}" -d "${TMP_DIR}/extract"

if systemctl is-active --quiet acepanel 2>/dev/null; then
  systemctl stop acepanel
fi

mkdir -p "${STORAGE_DIR}/logs" "${ACE_ROOT}/sites" "${ACE_ROOT}/backup" "${ACE_ROOT}/projects"
chmod 700 "${PANEL_DIR}" "${STORAGE_DIR}"

if ! id -u www >/dev/null 2>&1; then
  groupadd -f www >/dev/null 2>&1 || true
  useradd -r -s /sbin/nologin -g www www >/dev/null 2>&1 || true
fi

install -m 700 "${TMP_DIR}/extract/ace" "${PANEL_DIR}/ace"
install -m 700 "${TMP_DIR}/extract/cli" "${CLI_BIN}"

if [[ ! -f "${STORAGE_DIR}/config.yml" ]]; then
  cp "${TMP_DIR}/extract/config.example.yml" "${STORAGE_DIR}/config.yml"
  sed -i -E "s|^([[:space:]]*root:[[:space:]]*).*|\1${ACE_ROOT}|" "${STORAGE_DIR}/config.yml"
  sed -i -E "s|^([[:space:]]*locale:[[:space:]]*).*|\1vi_VN|" "${STORAGE_DIR}/config.yml"
  sed -i -E "s|^([[:space:]]*timezone:[[:space:]]*).*|\1Asia/Ho_Chi_Minh|" "${STORAGE_DIR}/config.yml"
  chmod 600 "${STORAGE_DIR}/config.yml"
fi

cat > "${SERVICE_FILE}" <<EOF
[Unit]
Description=AcePanel
After=network.target

[Service]
Type=simple
WorkingDirectory=${PANEL_DIR}
ExecStart=${PANEL_DIR}/ace
Restart=always
RestartSec=5
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
EOF
chmod 644 "${SERVICE_FILE}"
systemctl daemon-reload

open_all_ports() {
  local panel_port=""
  if [[ -f "${STORAGE_DIR}/config.yml" ]]; then
    panel_port="$(grep -E '^[[:space:]]*port:[[:space:]]*' "${STORAGE_DIR}/config.yml" | head -n1 | awk '{print $2}' || true)"
  fi

  echo "==> Bật tường lửa hệ thống và mở các cổng cần thiết + toàn bộ cổng..."
  if command -v ufw >/dev/null 2>&1; then
    ufw default allow incoming >/dev/null 2>&1 || true
    ufw allow 22/tcp >/dev/null 2>&1 || true
    ufw allow 80/tcp >/dev/null 2>&1 || true
    ufw allow 443/tcp >/dev/null 2>&1 || true
    ufw allow 443/udp >/dev/null 2>&1 || true
    if [[ -n "${panel_port}" ]]; then
      ufw allow "${panel_port}/tcp" >/dev/null 2>&1 || true
      ufw allow "${panel_port}/udp" >/dev/null 2>&1 || true
    fi
    ufw --force enable >/dev/null 2>&1 || true
    ufw reload >/dev/null 2>&1 || true
  fi

  if command -v firewall-cmd >/dev/null 2>&1; then
    systemctl enable --now firewalld >/dev/null 2>&1 || true
    if systemctl is-active --quiet firewalld 2>/dev/null; then
      firewall-cmd --permanent --add-port=22/tcp >/dev/null 2>&1 || true
      firewall-cmd --permanent --add-port=80/tcp >/dev/null 2>&1 || true
      firewall-cmd --permanent --add-port=443/tcp >/dev/null 2>&1 || true
      firewall-cmd --permanent --add-port=443/udp >/dev/null 2>&1 || true
      if [[ -n "${panel_port}" ]]; then
        firewall-cmd --permanent --add-port="${panel_port}/tcp" >/dev/null 2>&1 || true
        firewall-cmd --permanent --add-port="${panel_port}/udp" >/dev/null 2>&1 || true
      fi
      firewall-cmd --permanent --add-port=1-65535/tcp >/dev/null 2>&1 || true
      firewall-cmd --permanent --add-port=1-65535/udp >/dev/null 2>&1 || true
      firewall-cmd --reload >/dev/null 2>&1 || true
    fi
  fi

  if command -v iptables >/dev/null 2>&1; then
    iptables -P INPUT ACCEPT 2>/dev/null || true
    iptables -P FORWARD ACCEPT 2>/dev/null || true
    iptables -P OUTPUT ACCEPT 2>/dev/null || true
    if iptables -S INPUT 2>/dev/null | grep -qE "DROP|REJECT"; then
      iptables -I INPUT 1 -j ACCEPT 2>/dev/null || true
    fi
  fi

  if command -v ip6tables >/dev/null 2>&1; then
    ip6tables -P INPUT ACCEPT 2>/dev/null || true
    ip6tables -P FORWARD ACCEPT 2>/dev/null || true
    ip6tables -P OUTPUT ACCEPT 2>/dev/null || true
    if ip6tables -S INPUT 2>/dev/null | grep -qE "DROP|REJECT"; then
      ip6tables -I INPUT 1 -j ACCEPT 2>/dev/null || true
    fi
  fi
}

if [[ ! -f "${STORAGE_DIR}/panel.db" ]]; then
  echo "==> Khởi tạo cấu hình và cơ sở dữ liệu lần đầu..."
  "${CLI_BIN}" init
  open_all_ports
  "${CLI_BIN}" sync || true
  systemctl enable --now acepanel
  echo "==> Cài đặt hoàn tất! Thông tin đăng nhập:"
  "${CLI_BIN}" info
else
  open_all_ports
  systemctl enable --now acepanel
  systemctl restart acepanel
  echo "==> Cập nhật AcePanel ${TAG} hoàn tất!"
fi
