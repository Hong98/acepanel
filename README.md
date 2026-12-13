<p align="right">
[Tiếng Việt] | [<a href="README_ZH.md">简体中文</a>]
</p>

<p align="center"><a href="https://github.com/Hong98/acepanel"><img src=".github/assets/logo-full.png" alt="AcePanel" width="300" /></a></p>

<p align="center">Bảng điều khiển quản trị máy chủ Linux thế hệ mới<br>Đơn giản, nhẹ và hiệu quả</p>

<div align="center">

Mã nguồn: [Hong98/acepanel](https://github.com/Hong98/acepanel) | Kho ứng dụng: [Hong98/acepanel-store](https://github.com/Hong98/acepanel-store) | Phát hành: [Releases](https://github.com/Hong98/acepanel/releases)

</div>

<div align="center">

[![Go](https://img.shields.io/github/go-mod/go-version/Hong98/acepanel)](https://go.dev/)
[![Release](https://img.shields.io/github/release/Hong98/acepanel.svg)](https://github.com/Hong98/acepanel/releases)
[![Test](https://github.com/Hong98/acepanel/actions/workflows/test.yml/badge.svg)](https://github.com/Hong98/acepanel/actions)
[![Stars](https://img.shields.io/github/stars/Hong98/acepanel?style=flat)](https://github.com/Hong98/acepanel)
[![License](https://img.shields.io/github/license/Hong98/acepanel)](https://opensource.org/license/bsd-3-clause)

</div>

## Ưu điểm nổi bật

1. **Nhẹ:** Viết bằng Go và đóng gói thành một tệp nhị phân duy nhất, tiêu tốn rất ít tài nguyên, không ảnh hưởng đến hiệu năng hệ thống.
2. **Ít can thiệp hệ thống:** Thiết kế hạn chế tối đa thay đổi lên cấu trúc hệ điều hành, đảm bảo tính tương thích cao.
3. **Hiện đại:** Kiến trúc mới hỗ trợ tốt các phiên bản hệ điều hành Linux hiện hành (`amd64` và `arm64`).
4. **Hiệu quả:** Đầy đủ tính năng từ tạo website nhanh đến triển khai ứng dụng, container và giám sát hệ thống.
5. **Hoạt động ngoại tuyến:** Hỗ trợ chế độ ngoại tuyến; có thể dừng tiến trình panel sau khi triển khai xong mà không ảnh hưởng đến các dịch vụ đang chạy.
6. **An toàn và ổn định:** Tích hợp nhiều lớp bảo mật (cổng vào bảo mật, tường lửa, Fail2ban, 2FA, Passkey, chống sửa đổi tệp).
7. **Mã nguồn mở hoàn toàn:** Tự do tùy biến và phát triển theo giấy phép `BSD-3-Clause`.
8. **Tích hợp sẵn tiếng Việt:** Mặc định sử dụng tiếng Việt (`vi_VN`) trên toàn bộ giao diện, CLI và bộ kiểm tra dữ liệu.

## Cài đặt nhanh

Hỗ trợ cài đặt trên các bản phân phối Linux phổ biến (`amd64` và `arm64`) có `systemd`. Bản phát hành được lưu trữ tại [Hong98/acepanel](https://github.com/Hong98/acepanel/releases) và kho ứng dụng/template tại [Hong98/acepanel-store](https://github.com/Hong98/acepanel-store).

```shell
bash <(curl -sSL https://raw.githubusercontent.com/Hong98/acepanel/main/install.sh)
```

Cài đặt theo một phiên bản phát hành cụ thể (ví dụ `v3.3.14.1`):

```shell
bash <(curl -sSL https://raw.githubusercontent.com/Hong98/acepanel/main/install.sh) v3.3.14.1
```

## Gỡ cài đặt

Gỡ cài đặt hoàn toàn AcePanel (dừng dịch vụ, xóa unit systemd, CLI và toàn bộ thư mục `/opt/ace`):

```shell
bash <(curl -sSL https://raw.githubusercontent.com/Hong98/acepanel/main/uninstall.sh)
```

Hoặc dùng trực tiếp lệnh CLI trên máy chủ:

```shell
acepanel uninstall
```

## Giao diện

![AcePanel UI](.github/assets/ui.png)

## Lịch sử sao (Star History)

<a href="https://www.star-history.com/#Hong98/acepanel&Date">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=Hong98/acepanel&type=Date&theme=dark" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=Hong98/acepanel&type=Date" />
   <img alt="Star History Chart" src="https://api.star-history.com/svg?repos=Hong98/acepanel&type=Date" />
 </picture>
</a>

## Changelog

### v3.3.14.12 — 2026-12-13
- Bổ sung script gỡ cài đặt `uninstall.sh` và lệnh CLI `acepanel uninstall` (`-y`/`--yes`) để dọn sạch dịch vụ và dữ liệu panel.

### v3.3.14.11 — 2026-12-13
- Gộp bản sửa lỗi cấu hình `session.save_path` (đặt mật khẩu Redis trong `php.ini`) từ repo gốc `acepanel/panel`.

### v3.3.14.10 — 2026-12-13
- Sửa lỗi đổi ngôn ngữ bị kẹt cache: gọi `setCurrent` ngay khi lưu và chờ tiến trình panel khởi động lại xong mới tự động tải lại trang.

### v3.3.14.9 — 2026-12-13
- Gộp cập nhật phụ thuộc frontend mới nhất từ repo gốc `acepanel/panel` (#1967), giữ nguyên toàn bộ tùy chỉnh hiện có.

### v3.3.14.8 — 2026-12-13
- Cấu hình tường lửa trong `install.sh` theo chuẩn bản gốc: bật `ufw` / `firewalld` và chỉ mở các cổng `22`, `80`, `443` cùng cổng ngẫu nhiên của panel.

### v3.3.14.7 — 2026-12-13
- Tự động kích hoạt tường lửa (`ufw` / `firewalld`) và mở sẵn các cổng thiết yếu (`22`, `80`, `443`, cổng panel) cùng toàn bộ cổng incoming trong `install.sh`.

### v3.3.14.6 — 2026-12-13
- Bổ sung cài đặt `ufw` (Debian/Ubuntu) và `firewalld` (RHEL/CentOS/Alma/Rocky) trong `install.sh` để tính năng tường lửa trong panel hoạt động trên các bản Linux tối giản.

### v3.3.14.5 — 2026-12-13
- Thay bước GoReleaser trong workflow phát hành bằng quy trình build và đóng gói trực tiếp để hỗ trợ tag phiên bản 4 số (`v3.3.14.1`, `v3.3.14.2`, ...).

### v3.3.14.4 — 2026-12-13
- Bổ sung đầy đủ các công cụ hệ thống (`zip`, `bzip2`, `zstd`, `wget`, `git`) vào `install.sh` để đảm bảo toàn bộ tính năng nén/giải nén và sao lưu hoạt động ổn định.

### v3.3.14.3 — 2026-12-13
- Tạo sẵn người dùng và nhóm hệ thống `www` trong `install.sh` để dịch vụ web (`nginx`, `openresty`, `php`, `apache`) khởi chạy ngay sau khi cài đặt.

### v3.3.14.2 — 2026-12-13
- Bổ sung cài đặt `p7zip-full` / `7zip` vào `install.sh` để giải nén các gói `.7z` khi cài ứng dụng (`nginx`, `openresty`, `postgresql`, `clickhouse`, `minio`, `frp`, `mongodb`, `podman`).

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
