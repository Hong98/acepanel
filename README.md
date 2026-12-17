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
4. **Hiệu quả:** Đầy đủ tính năng từ tạo website nhanh, quản lý cơ sở dữ liệu (`MySQL`, `PostgreSQL`, `MongoDB`, `Redis`, `ClickHouse`, `Elasticsearch`) đến triển khai ứng dụng, container và giám sát hệ thống.
5. **Hoạt động ngoại tuyến:** Hỗ trợ chế độ ngoại tuyến; có thể dừng tiến trình panel sau khi triển khai xong mà không ảnh hưởng đến các dịch vụ đang chạy.
6. **An toàn và ổn định:** Tích hợp nhiều lớp bảo mật (HTTPS mặc định TLS 1.3, chứng chỉ `P-384` / `RSA-3072` / `ML-DSA`, cổng vào bảo mật, tường lửa `ufw`/`firewalld`/`nftables`, đăng ký danh sách IP chặn/cho phép, Fail2ban, 2FA, Passkey, chống sửa đổi tệp).
7. **Mã nguồn mở hoàn toàn:** Tự do tùy biến và phát triển theo giấy phép `BSD-3-Clause`.
8. **Tích hợp sẵn tiếng Việt & Tối ưu di động:** Mặc định sử dụng tiếng Việt (`vi_VN`) trên toàn bộ giao diện, CLI và bộ kiểm tra dữ liệu; tối ưu hiển thị trên thiết bị di động và áp dụng ngôn ngữ tức thì khi chuyển đổi.

## Hệ điều hành được hỗ trợ

| Hệ điều hành | Phiên bản | Trạng thái |
| --- | --- | --- |
| AlmaLinux | 10 | Khuyên dùng |
| AlmaLinux | 9 | Hỗ trợ |
| RockyLinux | 10 | Khuyên dùng |
| RockyLinux | 9 | Hỗ trợ |
| Debian | 13 | Khuyên dùng |
| Debian | 12 | Hỗ trợ |
| Ubuntu | 26 | Khuyên dùng |
| Ubuntu | 24 | Hỗ trợ |
| Ubuntu | 22 | Hỗ trợ |
| OpenCloudOS | 9 | Hỗ trợ |
| TencentOS Server | 4 | Hỗ trợ |
| CentOS Stream | 10 | Không khuyến nghị |
| CentOS Stream | 9 | Không khuyến nghị |

> Các hệ điều hành không có trong danh sách có thể tự thử cài đặt, nhưng không được hỗ trợ kỹ thuật.

## Cài đặt nhanh

Hỗ trợ cài đặt trên các bản phân phối Linux phổ biến (`amd64` và `arm64`) có `systemd`. Bản phát hành được lưu trữ tại [Hong98/acepanel](https://github.com/Hong98/acepanel/releases) và kho ứng dụng/template tại [Hong98/acepanel-store](https://github.com/Hong98/acepanel-store).

Trình cài đặt `install.sh` tự động tạo người dùng/nhóm `www`, cài đặt các công cụ hệ thống cần thiết (`p7zip`/`7zip`, `zip`, `bzip2`, `zstd`, `wget`, `git`), kích hoạt tường lửa (`ufw` hoặc `firewalld`) và mở sẵn các cổng `22`, `80`, `443` cùng cổng ngẫu nhiên của panel.

```shell
bash <(curl -sSL https://raw.githubusercontent.com/Hong98/acepanel/main/install.sh)
```

Cài đặt theo một phiên bản phát hành cụ thể (ví dụ `v3.3.14.3`):

```shell
bash <(curl -sSL https://raw.githubusercontent.com/Hong98/acepanel/main/install.sh) v3.3.14.3
```

## Gỡ cài đặt

Gỡ cài đặt hoàn toàn AcePanel (dừng dịch vụ, xóa unit systemd, CLI và toàn bộ thư mục `/opt/ace`):

```shell
bash <(curl -sSL https://raw.githubusercontent.com/Hong98/acepanel/main/uninstall.sh)
```

Hoặc dùng trực tiếp lệnh CLI trên máy chủ (thêm `-y` để bỏ qua bước xác nhận):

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

Xem chi tiết lịch sử thay đổi qua từng phiên bản tại [CHANGELOG.md](CHANGELOG.md).
