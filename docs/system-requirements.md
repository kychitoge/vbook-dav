# Yêu Cầu Hệ Thống & Kết Quả Đo Kiểm / System Requirements & Benchmark

[Tiếng Việt](#-tiếng-việt) • [English](#-english)

---

<a id="-tiếng-việt"></a>
## 🇻🇳 Tiếng Việt

Tài liệu này quy định thông số phần mềm và phần cứng tối thiểu / đề xuất để vận hành `vbook-dav` v1.0.0. Mỗi thông số đều ghi rõ căn cứ:

- **[Đo]** — Đo thực tế trên bản build hiện tại (xem mục 5).
- **[Mã]** — Suy ra trực tiếp từ mã nguồn hoặc tệp cấu hình trong repository.
- **[Go]** — Yêu cầu nền tảng của trình biên dịch Go đã dùng để build (theo release notes chính thức của Go).
- **[Ước tính]** — Suy luận từ số liệu trên, chưa kiểm chứng trên thiết bị thật.

---

### 1. Phần mềm — Máy chủ chạy file nhị phân (Binary)

| Hạng mục | Tối thiểu | Đề xuất | Căn cứ |
|---|---|---|---|
| Linux | Kernel 3.2+, x86_64 hoặc ARM64 | Ubuntu 22.04+ / Debian 12+, chạy qua systemd | [Go] Go 1.24+ yêu cầu kernel 3.2. Binary build `CGO_ENABLED=0` nên không phụ thuộc glibc. |
| Windows | Windows 10 / Server 2016 (x64) | Windows 10 22H2 / Windows 11 | [Go] Go 1.21+ yêu cầu Windows 10. [Mã] `console_windows.go` bật Virtual Terminal để hiển thị màu ANSI. |
| macOS (Apple Silicon) | macOS 11 Big Sur nếu build bằng Go 1.24 (CI); **macOS 13 Ventura** nếu dùng gói trong `dist/` hiện tại | macOS 13 Ventura trở lên | [Go] Gói `dist/` v1.0.0 được build bằng `go1.27.0` (đã kiểm tra bằng `go version <binary>`); Go 1.27 yêu cầu macOS 13. |
| Cơ sở dữ liệu | Không cần | Không cần | [Mã] Kiến trúc không dùng database (ADR-005). |
| Chứng chỉ CA hệ thống | Không cần (chế độ local-only) | Có, khi bật Cloudflare R2 hoặc Discord | [Mã] Kết nối HTTPS tới R2/Discord. Docker image đã sao chép sẵn `ca-certificates.crt`. |
| Cổng mạng | 1 cổng TCP inbound (mặc định `8080`) | Mở cổng trong tường lửa chỉ cho mạng LAN / Tailscale | [Mã] `PORT` mặc định `:8080`. |

### 2. Phần mềm — Máy chủ chạy Docker

| Hạng mục | Tối thiểu | Đề xuất | Căn cứ |
|---|---|---|---|
| Docker Compose | **v2.24.0** | Bản v2 mới nhất | [Mã] `docker-compose.yml` dùng cú pháp `env_file: - path: ... required: false`, chỉ hỗ trợ từ Compose 2.24.0. |
| Docker Engine | Bản hỗ trợ multi-stage build và `HEALTHCHECK` | Docker Engine 24+ / Docker Desktop mới nhất | [Mã] `Dockerfile` multi-stage (`golang:1.24-alpine` → `alpine:3.21`). |
| Kiến trúc host | linux/amd64 hoặc linux/arm64 | linux/amd64 hoặc linux/arm64 | [Mã] Image được biên dịch theo kiến trúc của host khi `docker compose build`. |
| Quyền thư mục dữ liệu | `./data` thuộc UID:GID `1000:1000` | Như tối thiểu | [Mã] Container chạy non-root `appuser` (UID 1000), `cap_drop: ALL`. |

### 3. Phần mềm — Biên dịch từ mã nguồn (dành cho người đóng góp)

| Hạng mục | Tối thiểu | Đề xuất | Căn cứ |
|---|---|---|---|
| Go toolchain | Go 1.24 | Go 1.24.x (trùng với CI và `Dockerfile`) | [Mã] `go.mod` khai báo `go 1.24`; CI dùng `go-version: '1.24'`. Build bằng Go mới hơn sẽ nâng yêu cầu macOS (xem mục 1). |
| Git | Bản bất kỳ | Bản mới nhất | Clone repository. |
| Script release cục bộ | PowerShell 5.1 + `tar.exe` (có sẵn từ Windows 10 1803) | PowerShell 7 | [Mã] `scripts/build-release.ps1` gọi `tar.exe`. |
| Chạy test trên Windows | `go test -p 1` | `go test -count=1 -p 1 ./...` | [Mã] Chạy song song có thể cạn paging file trên Windows (context-handoff.md mục 5). |

### 4. Phần cứng

| Hạng mục | Tối thiểu | Đề xuất | Căn cứ |
|---|---|---|---|
| Kiến trúc CPU | x86_64 bất kỳ hoặc ARMv8 64-bit (ví dụ Raspberry Pi 3/4/5, Pi Zero 2 W chạy **OS 64-bit**) | x86_64 hoặc ARM64 lõi đơn trở lên | [Mã] Release chỉ có `linux_amd64`, `linux_arm64`, `windows_amd64`, `darwin_arm64`. **Không có bản cho ARM 32-bit** (Pi Zero/Zero W đời đầu, Pi 1/2). |
| Tải CPU | ~125 ms CPU cho mỗi bản sao lưu 83.5 MB | Không cần CPU riêng | [Đo] Mục 5. Ở tốc độ Wi-Fi 13.7 MB/s, tải này tương đương một phần nhỏ của 1 lõi. |
| RAM cho tiến trình | 64 MB trống | 128 MB trống | [Đo] Working set 10.7 MB khi rảnh, đỉnh 12.7 MB khi nhận 5 bản 83.5 MB đồng thời. Bộ nhớ commit (Private) trên Windows 45.8–48.8 MB. |
| RAM toàn hệ thống | 512 MB (Linux, binary + systemd, không Docker) | 1 GB nếu chạy Docker | [Ước tính] Con số 512 MB lấy từ `self-hosting.md`, chưa đo trên thiết bị thật. |
| Dung lượng đĩa cho dữ liệu | 6 × kích thước bản sao lưu lớn nhất (thực tế ≈ 530 MB) | ≥ 2 GB trống | [Mã] vBook tự giữ 5 bản (ADR-005); mỗi lần ghi cần thêm 1 tệp `.tmp` cùng kích thước (Atomic Write). Bản lớn nhất quan sát được: 87.5 MB. |
| Dung lượng đĩa cho phần mềm | ~10 MB (binary) | +30 MB cho log Docker | [Đo] Binary 8.4–9.3 MB. [Mã] Log Docker giới hạn `10m × 3`. |
| Loại ổ đĩa | Bất kỳ (HDD, thẻ SD, USB) | SSD | [Mã] Mỗi lần ghi gọi `fsync()`. Thẻ SD vẫn chạy nhưng chậm hơn khi `fsync`. |
| Mạng LAN | Đủ ≥ 0.4 Mbps duy trì | Wi-Fi 5 GHz cùng mạng LAN với điện thoại | [Mã] `ReadTimeout` = 30 phút ⇒ 87.5 MB cần ≥ 0.05 MB/s. [Đo – ADR-005] Wi-Fi 5 GHz đạt 13.7 MB/s (87 MB trong 6.4 giây). |
| Internet upload (khi bật R2) | Không bắt buộc | ≥ 1 MB/s (~90 giây cho 1 bản 87.5 MB) | [Ước tính] Worker R2 chạy tuần tự, không chặn điện thoại. |
| Thiết bị khách | Điện thoại Android có ứng dụng vBook hỗ trợ sao lưu WebDAV | Như tối thiểu | Đã dùng thực tế với OPPO CPH2113 (theo tên tệp sao lưu trong `data/`). Phiên bản vBook tối thiểu **chưa xác định**. |

> [!WARNING]
> **Cloudflare Tunnel / proxy Cloudflare gói Free** giới hạn kích thước request body ở 100 MB. Bản sao lưu thực tế đã đạt 87.5 MB, nên có nguy cơ bị chặn khi thư viện lớn lên. Ưu tiên Tailscale khi truy cập từ xa.

> [!NOTE]
> **Cloudflare R2 gói Free** có 10 GB lưu trữ. Với 5 bản × ~88 MB ≈ 440 MB, dung lượng sử dụng thấp hơn nhiều so với giới hạn.

---

### 5. Kết Quả Đo Kiểm (Benchmark)

**Môi trường:** Windows x64, máy phát triển, ổ local; binary build ngày 2026-11-07 bằng `go1.27.0`, cờ `-ldflags="-s -w" -trimpath`, `CGO_ENABLED=0`. R2 và Discord **tắt**. Client là `curl.exe` qua loopback `127.0.0.1` (không có giới hạn mạng thật — số liệu phản ánh trần xử lý của máy chủ, không phải tốc độ Wi-Fi). Tệp thử: bản sao lưu thật `vbook_OPPO-CPH2113_20261030_154545.tar.zst` (83.49 MiB).

#### 5.1. Kích thước file nhị phân

| Nền tảng | Binary (giải nén) | Gói phát hành trong `dist/` |
|---|---|---|
| `windows_amd64` | 9.32 MB | 3.89 MB (`.zip`) |
| `linux_amd64` | 9.07 MB | 3.81 MB (`.tar.gz`) |
| `darwin_arm64` | 8.64 MB | 3.55 MB (`.tar.gz`) |
| `linux_arm64` | 8.44 MB | 3.41 MB (`.tar.gz`) |

#### 5.2. Bộ nhớ và CPU

| Kịch bản | Thời gian | CPU máy chủ | Working set đỉnh | Private (commit) đỉnh | Kết quả |
|---|---|---|---|---|---|
| Rảnh (sau khởi động 3 giây) | — | — | 10.7 MB | 45.8 MB | — |
| `PUT` 1 bản 83.5 MB | 399 ms | 125 ms | 11.3 MB | 46.1 MB | `201`, 243 MB/s |
| `GET` 1 bản 83.5 MB | 166 ms | 125 ms | 11.6 MB | 46.3 MB | `200`, 728 MB/s |
| `PUT` 5 bản đồng thời (417 MB) | 1113 ms | 1531 ms | 12.7 MB | 48.5 MB | 5 × `201` |
| `PROPFIND` Depth 1 (6 tệp) | 39 ms | ~0 ms | 12.7 MB | 48.5 MB | `207` |

**Nhận xét:**
1. Bộ nhớ gần như không tăng theo kích thước tệp, khớp với thiết kế stream qua buffer 8 KB (`internal/storage/local/local.go`).
2. Trần xử lý (~243 MB/s ghi) cao hơn ~18 lần tốc độ Wi-Fi thực tế (13.7 MB/s) ⇒ nút thắt nằm ở mạng, không ở máy chủ.
3. "Private" là bộ nhớ Go runtime đã commit trên Windows; RSS trên Linux **chưa đo**.

#### 5.3. Phạm vi chưa đo

- RSS trên Linux / Raspberry Pi và thời gian ghi trên thẻ SD.
- Bộ nhớ khi bật đồng bộ Cloudflare R2 (AWS SDK `PutObject`).
- Kích thước Docker image (`docker` không khả dụng trong môi trường đo).

---

<a id="-english"></a>
## 🇬🇧 English

This document defines the minimum and recommended software and hardware for running `vbook-dav` v1.0.0. Every value states its source:

- **[Measured]** — Measured on the current build (see section 5).
- **[Code]** — Derived directly from source code or configuration files in this repository.
- **[Go]** — Platform requirement of the Go toolchain used for the build (per official Go release notes).
- **[Estimate]** — Inferred from the data above; not yet verified on real hardware.

---

### 1. Software — Running the binary

| Item | Minimum | Recommended | Source |
|---|---|---|---|
| Linux | Kernel 3.2+, x86_64 or ARM64 | Ubuntu 22.04+ / Debian 12+ with systemd | [Go] Go 1.24+ requires kernel 3.2. Built with `CGO_ENABLED=0`, so no glibc dependency. |
| Windows | Windows 10 / Server 2016 (x64) | Windows 10 22H2 / Windows 11 | [Go] Go 1.21+ requires Windows 10. [Code] `console_windows.go` enables Virtual Terminal for ANSI colors. |
| macOS (Apple Silicon) | macOS 11 Big Sur when built with Go 1.24 (CI); **macOS 13 Ventura** for the current `dist/` archive | macOS 13 Ventura or later | [Go] The v1.0.0 `dist/` archive was built with `go1.27.0` (checked with `go version <binary>`); Go 1.27 requires macOS 13. |
| Database | Not required | Not required | [Code] Database-free architecture (ADR-005). |
| System CA certificates | Not required (local-only mode) | Required when R2 or Discord is enabled | [Code] HTTPS to R2/Discord. The Docker image already bundles `ca-certificates.crt`. |
| Network port | 1 inbound TCP port (default `8080`) | Allow the port only for LAN / Tailscale | [Code] `PORT` defaults to `:8080`. |

### 2. Software — Running with Docker

| Item | Minimum | Recommended | Source |
|---|---|---|---|
| Docker Compose | **v2.24.0** | Latest v2 | [Code] `docker-compose.yml` uses `env_file: - path: ... required: false`, supported only from Compose 2.24.0. |
| Docker Engine | Supports multi-stage builds and `HEALTHCHECK` | Docker Engine 24+ / latest Docker Desktop | [Code] Multi-stage `Dockerfile` (`golang:1.24-alpine` → `alpine:3.21`). |
| Host architecture | linux/amd64 or linux/arm64 | linux/amd64 or linux/arm64 | [Code] The image compiles for the host architecture during `docker compose build`. |
| Data directory ownership | `./data` owned by UID:GID `1000:1000` | Same as minimum | [Code] Container runs as non-root `appuser` (UID 1000) with `cap_drop: ALL`. |

### 3. Software — Building from source (contributors)

| Item | Minimum | Recommended | Source |
|---|---|---|---|
| Go toolchain | Go 1.24 | Go 1.24.x (matches CI and `Dockerfile`) | [Code] `go.mod` declares `go 1.24`; CI uses `go-version: '1.24'`. Newer Go raises the macOS floor (see section 1). |
| Git | Any version | Latest | Clone the repository. |
| Local release script | PowerShell 5.1 + `tar.exe` (built into Windows 10 1803+) | PowerShell 7 | [Code] `scripts/build-release.ps1` calls `tar.exe`. |
| Tests on Windows | `go test -p 1` | `go test -count=1 -p 1 ./...` | [Code] Parallel packages can exhaust the Windows paging file (context-handoff.md section 5). |

### 4. Hardware

| Item | Minimum | Recommended | Source |
|---|---|---|---|
| CPU architecture | Any x86_64 or 64-bit ARMv8 (for example Raspberry Pi 3/4/5, Pi Zero 2 W on a **64-bit OS**) | x86_64 or ARM64, single core or better | [Code] Releases ship only `linux_amd64`, `linux_arm64`, `windows_amd64`, `darwin_arm64`. **No 32-bit ARM build** (original Pi Zero/Zero W, Pi 1/2). |
| CPU load | ~125 ms of CPU time per 83.5 MB backup | No dedicated core needed | [Measured] Section 5. At 13.7 MB/s Wi-Fi this is a small fraction of one core. |
| Process RAM | 64 MB free | 128 MB free | [Measured] Working set 10.7 MB idle, 12.7 MB peak while receiving five 83.5 MB uploads concurrently. Windows committed (Private) memory 45.8–48.8 MB. |
| Total system RAM | 512 MB (Linux, binary + systemd, no Docker) | 1 GB when running Docker | [Estimate] The 512 MB figure comes from `self-hosting.md`; not measured on real hardware. |
| Data disk space | 6 × largest backup size (≈ 530 MB in practice) | ≥ 2 GB free | [Code] vBook keeps 5 backups (ADR-005); each write needs one extra `.tmp` file of equal size (atomic write). Largest observed backup: 87.5 MB. |
| Software disk space | ~10 MB (binary) | +30 MB for Docker logs | [Measured] Binary 8.4–9.3 MB. [Code] Docker logs capped at `10m × 3`. |
| Disk type | Any (HDD, SD card, USB) | SSD | [Code] Every write calls `fsync()`. SD cards work but are slower on `fsync`. |
| LAN | ≥ 0.4 Mbps sustained | 5 GHz Wi-Fi on the same LAN as the phone | [Code] `ReadTimeout` = 30 min ⇒ 87.5 MB needs ≥ 0.05 MB/s. [Measured – ADR-005] 5 GHz Wi-Fi reached 13.7 MB/s (87 MB in 6.4 s). |
| Internet upload (R2 enabled) | Not required | ≥ 1 MB/s (~90 s per 87.5 MB backup) | [Estimate] The R2 worker runs sequentially and never blocks the phone. |
| Client device | Android phone with a vBook build that supports WebDAV backup | Same as minimum | Used in practice with an OPPO CPH2113 (per backup file names in `data/`). Minimum vBook version is **not determined**. |

> [!WARNING]
> **Cloudflare Tunnel / Cloudflare Free proxy** limits request bodies to 100 MB. Real backups already reach 87.5 MB, so uploads may be rejected as the library grows. Prefer Tailscale for remote access.

> [!NOTE]
> **Cloudflare R2 Free tier** includes 10 GB of storage. Five backups × ~88 MB ≈ 440 MB, well below the limit.

---

### 5. Benchmark Results

**Environment:** Windows x64 development machine, local disk; binary built on 2026-11-07 with `go1.27.0`, `-ldflags="-s -w" -trimpath`, `CGO_ENABLED=0`. R2 and Discord **disabled**. Client: `curl.exe` over loopback `127.0.0.1` (no real network limit — figures reflect the server's processing ceiling, not Wi-Fi speed). Test file: real backup `vbook_OPPO-CPH2113_20261030_154545.tar.zst` (83.49 MiB).

#### 5.1. Binary size

| Platform | Binary (uncompressed) | Release archive in `dist/` |
|---|---|---|
| `windows_amd64` | 9.32 MB | 3.89 MB (`.zip`) |
| `linux_amd64` | 9.07 MB | 3.81 MB (`.tar.gz`) |
| `darwin_arm64` | 8.64 MB | 3.55 MB (`.tar.gz`) |
| `linux_arm64` | 8.44 MB | 3.41 MB (`.tar.gz`) |

#### 5.2. Memory and CPU

| Scenario | Duration | Server CPU | Peak working set | Peak private (commit) | Result |
|---|---|---|---|---|---|
| Idle (3 s after startup) | — | — | 10.7 MB | 45.8 MB | — |
| `PUT` one 83.5 MB backup | 399 ms | 125 ms | 11.3 MB | 46.1 MB | `201`, 243 MB/s |
| `GET` one 83.5 MB backup | 166 ms | 125 ms | 11.6 MB | 46.3 MB | `200`, 728 MB/s |
| `PUT` 5 concurrent (417 MB) | 1113 ms | 1531 ms | 12.7 MB | 48.5 MB | 5 × `201` |
| `PROPFIND` Depth 1 (6 files) | 39 ms | ~0 ms | 12.7 MB | 48.5 MB | `207` |

**Observations:**
1. Memory barely grows with file size, consistent with 8 KB buffered streaming (`internal/storage/local/local.go`).
2. The processing ceiling (~243 MB/s write) is ~18× real Wi-Fi throughput (13.7 MB/s) ⇒ the bottleneck is the network, not the server.
3. "Private" is Go runtime committed memory on Windows; Linux RSS is **not yet measured**.

#### 5.3. Not yet measured

- RSS on Linux / Raspberry Pi and write time on SD cards.
- Memory with Cloudflare R2 replication enabled (AWS SDK `PutObject`).
- Docker image size (`docker` was unavailable in the benchmark environment).
