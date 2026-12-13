<p align="right">
[English] | [<a href="README_ZH.md">简体中文</a>]
</p>

<p align="center"><a href="https://acepanel.net"><img src=".github/assets/logo-full.png" alt="AcePanel" width="300" /></a></p>

<p align="center">A next-generation, all-in-one server management panel<br>Simple, lightweight, and efficient</p>

<div align="center">

Website: [acepanel.net](https://acepanel.net) | QQ Group: [12370907](https://jq.qq.com/?_wv=1027&k=I1oJKSTH) | WeChat Group: [copy this link](https://work.weixin.qq.com/gm/d8ebf618553398d454e3378695c858b6)

</div>

<div align="center">

[![Go](https://img.shields.io/github/go-mod/go-version/Hong98/acepanel)](https://go.dev/)
[![Release](https://img.shields.io/github/release/Hong98/acepanel.svg)](https://github.com/Hong98/acepanel/releases)
[![Test](https://github.com/Hong98/acepanel/actions/workflows/test.yml/badge.svg)](https://github.com/Hong98/acepanel/actions)
[![Stars](https://img.shields.io/github/stars/Hong98/acepanel?style=flat)](https://github.com/Hong98/acepanel)
[![License](https://img.shields.io/github/license/Hong98/acepanel)](https://opensource.org/license/bsd-3-clause)

</div>

## Why AcePanel

1. **Lightweight:** Written in Go and shipped as a single small binary, with a footprint low enough that it won't affect system performance.
2. **Non-intrusive:** Designed to make as few changes to your system as possible, with good forward and backward compatibility.
3. **Modern:** A forward-looking design with strong support for the latest operating systems, ahead of comparable panels.
4. **Efficient:** Full-featured and highly customizable. Spin up a small website in minutes, or deploy complex applications tailored to your needs.
5. **Works offline:** Supports an offline mode. You can even stop the panel process once deployment is done without affecting any running services.
6. **Secure and stable:** Hardened with multiple industry-standard techniques, and proven by long-term stable operation in several of our own production environments.
7. **Fully open source:** One of the few panels that is entirely open source. You are free to modify it and build on it under the terms of the license.
8. **Free to use:** We promise the panel itself will never introduce paid or license-gated features.

## Quick Install

AcePanel runs on clean installs of mainstream Linux distributions (`amd64` and `arm64`) with `systemd`. Releases are hosted at [Hong98/acepanel](https://github.com/Hong98/acepanel/releases) and the app/template store at [Hong98/acepanel-store](https://github.com/Hong98/acepanel-store).

```shell
bash <(curl -sSL https://raw.githubusercontent.com/Hong98/acepanel/main/install.sh)
```

To install a specific release tag (for example `v3.3.14-vi.7`):

```shell
bash <(curl -sSL https://raw.githubusercontent.com/Hong98/acepanel/main/install.sh) v3.3.14-vi.7
```

## Screenshot

![AcePanel UI](.github/assets/ui.png)

## Partners

If AcePanel is useful to you, please consider [sponsoring us](https://github.com/acepanel/panel/issues/90). Our thanks go to the following supporters and sponsors:

<p align="center">
  <a href="https://www.weixiaoduo.com/">
    <img height="60" src=".github/assets/wxd.png" alt="微晓朵">
  </a>
  <a href="https://www.dkdun.cn/aff/MQZZNVHQ">
    <img height="60" src=".github/assets/dk.png" alt="林枫云">
  </a>
  <a href="https://waf.pro/">
    <img height="60" src=".github/assets/wafpro.png" alt="WAFPRO">
  </a>
  <a href="https://1ms.run/">
    <img height="60" src=".github/assets/1ms.svg" alt="毫秒镜像">
  </a>
</p>

## Star History

<a href="https://www.star-history.com/#Hong98/acepanel&Date">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=Hong98/acepanel&type=Date&theme=dark" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=Hong98/acepanel&type=Date" />
   <img alt="Star History Chart" src="https://api.star-history.com/svg?repos=Hong98/acepanel&type=Date" />
 </picture>
</a>

## Changelog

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

