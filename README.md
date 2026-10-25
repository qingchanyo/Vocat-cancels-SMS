> **+86 短信开关定制版：** [下载安装包](https://github.com/qingchanyo/Vocat-cancels-SMS/releases/latest) · [中文安装教程](docs/INSTALL_PLUS86.md) · [中文 README](docs/README.zh-CN.md)
>
> 支持通用安装包、单架构脚本安装和手动运行。以下安装和更新说明已适配本私有仓库。

<p align="center">
  <img src="web/public/favicon.svg" width="96" alt="Vocat">
</p>

<h1 align="center">VoCat</h1>

<p align="center">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.25-00ADD8?style=flat-square&logo=go&logoColor=white">
  <img alt="React" src="https://img.shields.io/badge/React-19-61DAFB?style=flat-square&logo=react&logoColor=111111">
  <img alt="TypeScript" src="https://img.shields.io/badge/TypeScript-5.8-3178C6?style=flat-square&logo=typescript&logoColor=white">
  <img alt="Vite" src="https://img.shields.io/badge/Vite-7-646CFF?style=flat-square&logo=vite&logoColor=white">
  <img alt="Tailwind CSS" src="https://img.shields.io/badge/Tailwind_CSS-3-06B6D4?style=flat-square&logo=tailwindcss&logoColor=white">
  <img alt="SQLite" src="https://img.shields.io/badge/SQLite-Embedded-003B57?style=flat-square&logo=sqlite&logoColor=white">
</p>

<p align="center">
  <img alt="Linux" src="https://img.shields.io/badge/Linux-amd64_%7C_386_%7C_arm64_%7C_aarch64_%7C_armv7-FCC624?style=flat-square&logo=linux&logoColor=111111">
  <img alt="Docker" src="https://img.shields.io/badge/Docker-Multi--Arch-2496ED?style=flat-square&logo=docker&logoColor=white">
  <img alt="WiFi Calling" src="https://img.shields.io/badge/WiFi_Calling-IMS_SMS-7B1FA2?style=flat-square">
  <img alt="eSIM" src="https://img.shields.io/badge/eSIM-LPA_%2F_eUICC-009688?style=flat-square">
  <img alt="Telegram" src="https://img.shields.io/badge/Telegram-Bot-26A5E4?style=flat-square&logo=telegram&logoColor=white">
  <img alt="GitHub Actions" src="https://img.shields.io/badge/GitHub_Actions-Release-2088FF?style=flat-square&logo=githubactions&logoColor=white">
</p>

**English** | [العربية](docs/README.ar.md) | [简体中文](docs/README.zh-CN.md) | [繁體中文](docs/README.zh-TW.md) | [Français](docs/README.fr.md) | [Русский](docs/README.ru.md) | [Español](docs/README.es.md) | [日本語](docs/README.ja.md)

Vocat is an open-source web control panel and engineering toolkit for Quectel EC20/EC25-class and China Mobile ML307 series cellular modems. It combines modem discovery, live radio status, AT and USSD terminals, SMS, WiFi Calling, eSIM management, network selection, proxy routing, notifications, audit logs, and release automation in one self-contained service.

The backend is written in Go, the interface is built with React and TypeScript, and the production frontend is embedded into the Go binary. A single executable contains the web application and uses SQLite for persistent state.

<p align="center">
  <img src="img\image.png">
  <img src="img\image-1.png">
</p>

## Features

| Area | What Vocat provides |
| --- | --- |
| Device management | Automatic serial/USB discovery, multiple modem support, friendly device names, live overview updates, module restart, flight mode, and USB networking mode controls. |
| Radio and network | Registration status, operator, signal metrics, RSRP/RSRQ/SINR, network mode, band, channel, operator scanning, automatic or manual network selection, and LTE cell querying and single-cell lock/unlock (EARFCN/PCI). |
| AT and USSD | Interactive AT terminal, command history, raw modem responses, USSD start/continue/cancel flows, and clear modem error reporting. |
| SMS | Direct cellular and IMS SMS transmission, inbound synchronization, multipart handling, delivery reports, conversation history, unread state, timestamps, and per-message delivery status. |
| WiFi Calling | IKEv2/ePDG tunnel setup, EAP-AKA authentication, IMS registration, IMS SMS, reconnect controls, status diagnostics, and per-device routing. |
| eSIM and eUICC | eUICC discovery, EID and production information, certificate metadata, multi-eUICC inventory, installed profile listing, enable/disable/switch operations, download, rename, and delete operations when supported by the card. |
| Card policy | ICCID-based WiFi Calling and flight-mode behavior with immediate policy application. |
| Proxy routing | Upstream SOCKS routing, device bindings, country rules, TCP reachability checks, and UDP Associate checks for WiFi Calling data paths. |
| Notifications | New inbound SMS forwarding through Telegram, Bark, email, Pushplus, and signed webhooks. Each SMS is delivered as an individual notification. |
| Telegram bot | Device status, installed-profile listing and switching, WiFi Calling controls, and SMS sending. Sensitive actions require administrator confirmation. |
| Operations | Authentication, CSRF protection, access policies, audit events, live logs, log retention, health checks, responsive layout, dark mode, and English/Chinese application UI. |
| Distribution | Static Linux binaries, systemd installation script, self-update with SHA-256 verification, Docker image, GHCR publishing, and GitHub Actions release builds. |

## Supported hardware

Vocat targets Qualcomm-based Quectel and China Mobile ML307 series modules that expose compatible AT, QMI, serial, and USB networking interfaces, including:

- Quectel EC20
- Quectel EC25
- Quectel EG25 family
- Compatible EG600 and related modules
- China Mobile ML307 series (e.g. ML307A-E5, various OEMs)

Available features depend on the module firmware, USB composition, SIM/eSIM capabilities, host drivers, radio network, and carrier configuration.

## Installation

This private fork adds a persistent **Allow SMS to +86** switch to VoCat v0.3.31. See the [complete Chinese installation guide](docs/INSTALL_PLUS86.md) for step-by-step instructions, including single-architecture installation.

### Linux script installation

Sign in to GitHub, open [this repository's Releases](https://github.com/qingchanyo/Vocat-cancels-SMS/releases/latest), and download `vocat-v0.3.31-plus86.1-linux-all.tar.gz` from **Assets**. Transfer it to the Linux host. Anonymous `curl`/`wget` cannot download private assets; the local installation below requires no GitHub token. Do not download `Source code` for a prebuilt installation.

```bash
tar -xzf vocat-v0.3.31-plus86.1-linux-all.tar.gz
cd vocat-install
```

As root (including OpenWrt/Kwrt):

```bash
bash install.sh
```

As a normal user on a distribution with sudo:

```bash
sudo bash install.sh
```

Check host prerequisites without installing the VoCat executable (this can still install dependencies and start PC/SC):

```bash
bash install.sh --check-env
```

Install a specific version by downloading its matching bundle first:

```bash
bash install.sh 0.3.31-plus86.1
```

For non-VoWiFi use only, skip the XFRM/IPsec check:

```bash
bash install.sh --skip-vowifi-check
```

These option examples assume root; prepend `sudo` as needed. Use the actual filename and version of future releases. The host needs Bash, tar and sha256sum; dependency installation may require Internet access. VoWiFi requires Linux XFRM/IPsec and matching kernel modules on OpenWrt.

The installer:

- selects the local binary for `amd64`, `386`, `arm64/aarch64` or `armv7`;
- verifies SHA-256 checksums and executable compatibility;
- checks/installs QMI, PC/SC and VoWiFi dependencies;
- installs the executable under `/opt/vocat/bin` and data under `/opt/vocat/data`;
- creates a systemd or OpenWrt/procd service and the `vocat` command;
- saves runtime configuration in `/etc/vocat/env`, with this fork as the update source;
- initializes `admin` on first installation and prints its random password once.

Open `http://<server-address>:7575`, sign in, and enable **Allow SMS to +86** in Settings when needed. The switch is off by default.

### Manual binary installation

Download one matching binary and `SHA256SUMS` from the same Release:

| Platform | Release file |
| --- | --- |
| Linux x86-64 | `vocat-linux-amd64` |
| Linux x86 32-bit | `vocat-linux-386` |
| Linux ARM64 / AArch64 | `vocat-linux-arm64` |
| Linux ARMv7 | `vocat-linux-armv7` |

AArch64 uses the ARM64 file in this release. Keep the original filename.

For a complete single-architecture installation, also download [scripts/install.sh](https://github.com/qingchanyo/Vocat-cancels-SMS/blob/v0.3.31-plus86.1/scripts/install.sh) using **Download raw file**. Put all three files in one directory, then run from that directory:

```bash
printf '%s\n' 'v0.3.31-plus86.1' > VERSION
```

As root:

```bash
VOCAT_LOCAL_DIR="$PWD" \
VOCAT_REPO="qingchanyo/Vocat-cancels-SMS" \
bash install.sh
```

As a normal user:

```bash
sudo env VOCAT_LOCAL_DIR="$PWD" \
VOCAT_REPO="qingchanyo/Vocat-cancels-SMS" \
bash install.sh
```

This validates only the selected architecture and installs the same managed service as the full bundle. Do not use the full bundle's wrapper `install.sh` for this three-file method. Match `VERSION` to the downloaded release.

For foreground-only deployment without service installation, follow the [manual executable instructions](docs/INSTALL_PLUS86.md#只运行二进制前台运行不设置开机启动). They cover checksum validation, administrator initialization, and `vocat serve`. Running `vocat` without arguments as root on a TTY opens the management menu.

### Docker

Use this fork's Linux binaries or installation bundle for the release documented here. The upstream `ghcr.io/mengmengcode/vocat` image does not contain this fork's +86 switch and must not be used to install or update this customized version.

### USB SIM readers and QMI utilities

The installer checks these dependencies. For fully manual Debian/Ubuntu deployment, install `pcscd`, `libccid` and `libqmi-utils` and ensure the PC/SC service is running. Other distributions require their corresponding packages; VoWiFi also requires XFRM/IPsec support.

## Configuration

Vocat reads an optional JSON configuration file from `VOCAT_CONFIG`, then applies `VOCAT_*` environment variables. Environment variables take precedence.

| Environment variable | Default | Description |
| --- | --- | --- |
| `VOCAT_ADDR` | `0.0.0.0:7575` | HTTP listen address. |
| `VOCAT_DATABASE_PATH` | `./data/vocat.db` | SQLite database path. |
| `VOCAT_SESSION_TTL` | `24h` | Authentication session lifetime. |
| `VOCAT_SECURE_COOKIES` | `false` | Marks session cookies as secure when HTTPS is used. |
| `VOCAT_SHUTDOWN_TIMEOUT` | `10s` | Graceful shutdown timeout. |
| `VOCAT_MAX_REQUEST_BODY_BYTES` | `1048576` | Maximum API request body size. |
| `VOCAT_REPO` | `MengMengCode/VoCat` | Trusted GitHub repository used by the self-updater, in `owner/name` form. |
| `GITHUB_TOKEN` | empty | Optional GitHub token for private repositories or higher API limits. |

User-supplied Apple carrier bundles can be converted into reviewable,
allow-listed carrier profiles with `vocat carrier import-ipcc`; see
[docs/CARRIER_IPCC_IMPORT.md](docs/CARRIER_IPCC_IMPORT.md).

Administrator credentials are stored only in SQLite. Initialize an empty
database once with `vocat bootstrap-admin`; environment variables and JSON
configuration cannot set or overwrite the administrator username or password.

Do not store Telegram tokens, SMTP passwords, webhook secrets, SIM credentials, or other private data in the repository. Configure them through the application settings or protected environment files.

## Telegram bot

When Telegram notifications are enabled and both Chat ID and Admin ID are configured, the bot supports:

```text
/status [device]
/esim <device>
/switch <device> <iccid>
/wfc <device> <status|on|off|reconnect>
/sms <device> <number> <message>
/ussd <device> <code>
/ussd_reply <session> <input>
/ussd_cancel <session>
```

Profile switching and SMS submission use one-time confirmation buttons. The bot does not expose eSIM download, delete, or rename commands.

The web terminal and Telegram share USSD routing. With WiFi Calling enabled, requests use IMS/USSI and return a readiness error until IMS registers, without falling back to cellular AT+CUSD. With WiFi Calling disabled, requests use cellular USSD. Menu replies and cancellation stay bound to the original device and dialog. Cancellation errors are reported and retain the session for retry; an uncertain submission is never automatically resubmitted over another channel.

USSI dialog handling follows [3GPP TS 24.390](https://www.etsi.org/deliver/etsi_ts/124300_124399/124390/18.00.00_60/ts_124390v180000p.pdf). A failed BYE retains a cancellation record, but further menu input is blocked once cancellation has started ([RFC 3261, section 15.1.1](https://www.rfc-editor.org/rfc/rfc3261.html#section-15.1.1)).

## Updating

Download a new release from **this private repository**, extract it, and rerun `bash install.sh` (or `sudo bash install.sh`). For single-architecture installations, replace the binary, checksums, installer and `VERSION` together, then rerun the local installation command above. Existing credentials and data are retained; back up important data before updating. Use `--force` if reinstalling the same version is required.

The installer sets `VOCAT_REPO=qingchanyo/Vocat-cancels-SMS` but does not store a GitHub token. Built-in online updates against private repositories require separate authentication; this guide uses local installation files. Do not run upstream update commands or pull the upstream Docker image, which would replace this customized build.

After script installation, check `vocat version` and `systemctl status vocat --no-pager` (OpenWrt: `/etc/init.d/vocat status`). See the [Chinese guide](docs/INSTALL_PLUS86.md) for logs and service management. Actual modem/carrier SMS delivery has not been tested on your device.

## Development

Requirements:

- Go 1.25 or newer
- Node.js 20 or newer
- npm

Run the frontend development server:

```bash
cd web
npm install
npm run dev
```

Build the embedded frontend and start the backend:

```bash
cd web
npm run build
cd ..
go run ./cmd/vocat
```

Run all tests:

```bash
go test ./...
```

Build a production binary:

```bash
go build -trimpath -ldflags "-s -w" -o vocat ./cmd/vocat
```

## Release automation

This fork uses **Installable private release** in Actions to test, build and publish installation bundles. Run it manually with a new `v0.3.31-plus86.N` version. The following describes the retained upstream workflows, not a confirmed Docker image release for this fork.


Pushing a version tag starts two GitHub Actions workflows:

- `release-binaries` builds and publishes `amd64`, `386`, `arm64`, `aarch64`, and `armv7` binaries plus `SHA256SUMS`.
- `docker` builds and publishes a multi-architecture image to GitHub Container Registry.

```bash
git tag v0.2.0
git push origin v0.2.0
```

## Project layout

```text
cmd/vocat/                  Application entry point and CLI
internal/device/            Modem discovery and device control
internal/modem/             AT session and response handling
internal/server/            HTTP API, notifications, and embedded web server
internal/store/             SQLite persistence
internal/update/            GitHub Release self-updater
internal/vowifi/            IKE, EAP-AKA, IMS, and WiFi Calling runtime
scripts/install.sh          Linux installer and updater
web/src/                    React and TypeScript frontend
.github/workflows/          Binary and Docker release automation
```

## Responsible use

Cellular modem and eSIM operations can affect subscriber service, stored profiles, network registration, and hardware state. Keep backups, review destructive actions carefully, and use the software only in lawful environments where you are permitted to operate the connected hardware and network resources.

Vocat does not bypass carrier authentication, network policy, hardware security, or eSIM trust requirements. Support for an operation means that Vocat can request it from the modem or eUICC; the device, profile, network, or carrier may still reject it.

## Contributing

Issues and pull requests are welcome. Keep changes focused, include tests where practical, avoid committing credentials or subscriber data, and document hardware-specific behavior clearly.

Before submitting a change:

```bash
go test ./...
cd web && npm run build
```

## Thanks
- [Nodeseek.com](https://www.nodeseek.com) — A community dedicated to servers
- [Linux.do](https://linux.do) — An inspiring tech community
- [iniwex5](https://github.com/iniwex5) — Style and Functionality Guidelines

## Buy me a coffee

| Network | Address |
| ------- | ------- |
| USDT-TRON (TRC20) | `TWSAkvzVsFc7KqncDLmUfRxpPQbpV5CgTB` |
| USDT-BSC (BEP20) | `0xb43031387342ebb1ff536fb9ad6440b9e6377139` |
| USDT-Polygon | `0xb43031387342ebb1ff536fb9ad6440b9e6377139` |

## License

See [LICENSE](LICENSE).

## Star History

<a href="https://www.star-history.com/?repos=mengmengcode%2Fvocat&type=date&legend=top-left">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=mengmengcode/vocat&type=date&theme=dark&legend=top-left" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/chart?repos=mengmengcode/vocat&type=date&legend=top-left" />
   <img alt="Star History Chart" src="https://api.star-history.com/chart?repos=mengmengcode/vocat&type=date&legend=top-left" />
 </picture>
</a>
