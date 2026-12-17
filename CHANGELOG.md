# Lịch sử thay đổi (Changelog)

### v3.3.14.3 — 2026-12-13
- Bổ sung script gỡ cài đặt `uninstall.sh` và lệnh CLI `acepanel uninstall` (`-y`/`--yes`) để dọn sạch dịch vụ và dữ liệu panel.
- Gộp bản sửa lỗi cấu hình `session.save_path` (đặt mật khẩu Redis trong `php.ini`) từ repo gốc `acepanel/panel`.

### v3.3.14.2 — 2026-12-13
- Sửa lỗi đổi ngôn ngữ bị kẹt cache (gọi `setCurrent` ngay khi lưu và chờ panel khởi động lại xong mới tải lại trang) và gộp cập nhật phụ thuộc frontend từ repo gốc `acepanel/panel` (#1967).
- Hoàn thiện `install.sh`: cài đặt `p7zip-full`/`7zip`, tạo sẵn người dùng/nhóm `www`, cài đầy đủ công cụ nén/sao lưu (`zip`, `bzip2`, `zstd`, `wget`, `git`), bật tường lửa `ufw`/`firewalld` và mở cổng `22`, `80`, `443` cùng cổng panel.
- Cập nhật workflow phát hành GitHub Release hỗ trợ đóng gói trực tiếp cho tag phiên bản 4 số (`vX.Y.Z.N`).

### v3.3.14.1 — 2026-12-13
- Chuẩn hóa quy tắc đặt tên phiên bản sang dạng `vX.Y.Z.N` (ví dụ `v3.3.14.1`) để GitHub Releases và bộ so sánh phiên bản SemVer nhận diện chính xác bản mới hơn.

### v3.3.14-vi.11 — 2026-12-13
- Khắc phục lỗi yêu cầu mã 2FA khi cài mới do `acepanel init` tạo người dùng trước khi cập nhật `app.Key` mới.

### v3.3.14-vi.10 — 2026-12-13
- Bổ sung bước tự động mở toàn bộ cổng tường lửa (`TCP/UDP 1-65535`) cho `ufw`, `firewalld` và `iptables`/`ip6tables` trong `install.sh`.

### v3.3.14-vi.9 — 2026-12-13
- Chuyển toàn bộ nội dung `README.md` sang tiếng Việt chuẩn hóa.

### v3.3.14-vi.8 — 2026-12-13
- Cập nhật `README.md` với lệnh cài đặt độc lập và các liên kết thuộc `Hong98/acepanel`.

### v3.3.14-vi.7 — 2026-12-13
- Khắc phục các cảnh báo `golangci-lint` (`intrange`, `nilerr`, `unparam`) để toàn bộ workflow GitHub Actions đạt chuẩn.

### v3.3.14-vi.6 — 2026-12-13
- Chuyển toàn bộ nguồn kho ứng dụng, môi trường, template container và script cài đặt sang `Hong98/acepanel-store`.

### v3.3.14-vi.5 — 2026-12-13
- Bổ sung script cài đặt độc lập `install.sh` cho Linux (`amd64`/`arm64`) không phụ thuộc `helper.sh` gốc.
- Chuyển nguồn kiểm tra và tải bản cập nhật panel sang GitHub Releases của `Hong98/acepanel`.

### v3.3.14-vi.4 — 2026-12-13
- Gộp cập nhật phụ thuộc mới nhất từ repo gốc `acepanel/panel` (#1966), giữ nguyên toàn bộ tùy chỉnh tiếng Việt và bản sửa lỗi trước đó.

### v3.3.14-vi.3 — 2026-12-12
- Khắc phục lỗi nhận diện trạng thái cài đặt extension PHP (kiểm tra đồng thời theo cấu hình `php.ini` và `php -m`, tránh báo chưa cài dù đã cấu hình trong `php.ini`).

### v3.3.14-vi.2 — 2026-12-12
- Đặt tiếng Việt (`vi_VN`) làm ngôn ngữ mặc định cho cả backend và giao diện frontend.

### v3.3.14-vi.1 — 2026-12-12
- Bổ sung ngôn ngữ tiếng Việt (`vi_VN`) đầy đủ cho giao diện frontend, backend, thông báo kiểm tra dữ liệu và các trang mặc định/báo lỗi.
