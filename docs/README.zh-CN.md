> **+86 短信开关定制版：** [下载安装包](https://github.com/qingchanyo/Vocat-cancels-SMS/releases/latest) · [独立安装教程](INSTALL_PLUS86.md)。以下安装和更新说明已适配本私有仓库。

<p align="center">
  <img src="../web/public/favicon.svg" width="96" alt="Vocat">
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

[English](../README.md) | [العربية](README.ar.md) | **简体中文** | [繁體中文](README.zh-TW.md) | [Français](README.fr.md) | [Русский](README.ru.md) | [Español](README.es.md) | [日本語](README.ja.md)

Vocat 是一款面向 Quectel EC20/EC25 系列蜂窝模组的开源 Web 控制面板与工程工具套件。它在一个自包含的服务中整合了模组发现、实时射频状态、AT 与 USSD 终端、短信、WiFi Calling（WiFi 通话）、eSIM 管理、网络选择、代理路由、通知、审计日志以及发布自动化。

后端使用 Go 编写，界面采用 React 与 TypeScript 构建，生产环境前端被嵌入进 Go 二进制中。单个可执行文件即包含完整的 Web 应用，并使用 SQLite 进行持久化存储。

<p align="center">
  <img src="../img/image.png">
  <img src="../img/image-1.png">
</p>

## 功能

| 领域 | Vocat 提供的能力 |
| --- | --- |
| 设备管理 | 自动串口/USB 发现、多模组支持、设备友好名称、概览实时刷新、模组重启、飞行模式以及 USB 网卡模式控制。 |
| 射频与网络 | 注册状态、运营商、信号指标、RSRP/RSRQ/SINR、网络模式、频段、信道、运营商扫描以及自动/手动选网。 |
| AT 与 USSD | 交互式 AT 终端、命令历史、原始模组响应、USSD 发起/继续/取消流程以及清晰的模组错误上报。 |
| 短信 | 蜂窝与 IMS 短信直接发送、入站同步、分段短信处理、送达报告、会话历史、未读状态、时间戳以及逐条消息的送达状态。 |
| WiFi Calling | IKEv2/ePDG 隧道建立、EAP-AKA 鉴权、IMS 注册、IMS 短信、重连控制、状态诊断以及按设备路由。 |
| eSIM 与 eUICC | eUICC 发现、EID 与生产信息、证书元数据、多 eUICC 清单、已安装配置文件列表、启用/禁用/切换操作，以及在卡片支持时进行下载、重命名和删除。 |
| 卡策略 | 基于 ICCID 的 WiFi Calling 与飞行模式行为，策略即时应用。 |
| 代理路由 | 上游 SOCKS 路由、设备绑定、国家规则、TCP 可达性检查以及面向 WiFi Calling 数据路径的 UDP Associate 检查。 |
| 通知 | 通过 Telegram、Bark、邮件、Pushplus 以及签名 Webhook 转发新入站短信，每条短信单独推送。 |
| Telegram 机器人 | 设备状态、已安装配置文件列表与切换、WiFi Calling 控制以及短信发送。敏感操作需要管理员确认。 |
| 运维 | 鉴权、CSRF 防护、访问策略、审计事件、实时日志、日志留存、健康检查、响应式布局、深色模式以及中英文应用界面。 |
| 分发 | 静态 Linux 二进制、systemd 安装脚本、带 SHA-256 校验的自更新、Docker 镜像、GHCR 发布以及 GitHub Actions 发布构建。 |

## 支持的硬件

Vocat 面向基于高通芯片、并暴露兼容 AT、QMI、串口与 USB 网络接口的 Quectel 模组，包括：

- Quectel EC20
- Quectel EC25
- Quectel EG25 系列
- 兼容的 EG600 及相关模组

可用功能取决于模组固件、USB 复合设备配置、SIM/eSIM 能力、主机驱动、无线网络以及运营商配置。

## 安装

本仓库是基于 VoCat v0.3.31 的 **+86 短信开关定制版**。下面沿用原作者的“脚本安装 / 手动二进制安装”格式，下载源均为本仓库。

**私有仓库下载准备：**先在浏览器登录有权限的 GitHub 账号，再打开 [Releases](https://github.com/qingchanyo/Vocat-cancels-SMS/releases/latest)。展开 **Assets** 下载文件并传到 Linux 设备。匿名 `curl` / `wget` 无法下载私有资产；本教程使用登录下载后的本地文件，不需要在设备上填写 GitHub Token。`Source code` 是源码，不是安装包。

### Linux 脚本安装

下载 `vocat-v0.3.31-plus86.1-linux-all.tar.gz`。安装包包含所有受支持架构的程序、网页和安装脚本，不需要编译。

在压缩包所在目录解压：

```bash
tar -xzf vocat-v0.3.31-plus86.1-linux-all.tar.gz
cd vocat-install
```

已是 root（包括通常没有 `sudo` 的 OpenWrt/Kwrt）：

```bash
bash install.sh
```

普通 Linux 用户且系统装有 sudo：

```bash
sudo bash install.sh
```

检查 VoWiFi/XFRM 环境，不安装 VoCat 程序（仍可能安装系统依赖、启动 PC/SC 服务）：

```bash
bash install.sh --check-env
```

安装指定版本：先下载该版本的安装包并解压，再执行与包内版本一致的版本号：

```bash
bash install.sh 0.3.31-plus86.1
```

指定版本不会把当前安装包转换为其他版本。后续版本的文件名、版本号以相应 Release 为准。

VoWiFi IMS 需要 Linux XFRM/IPsec。OpenWrt/Kwrt 上脚本会尝试从当前固件的软件源安装匹配的内核组件；缺少匹配组件时，应使用包含所需组件的固件。若只使用蜂窝短信、数据等非 VoWiFi 功能，可跳过该检查：

```bash
bash install.sh --skip-vowifi-check
```

以上检查和指定版本命令均以 root 为例；普通用户在 `bash` 前加 `sudo`。
Linux 设备需要 Bash、tar、sha256sum；系统依赖安装可能需要联网。这不是 Android APK 或 Windows 安装程序。

安装程序会：

- 检测 `amd64`、`386`、`arm64/aarch64` 或 `armv7`，选择本地对应程序；
- 对照 `SHA256SUMS` 校验文件，并检查程序能否运行；
- 检查/安装 QMI、PC/SC 与 VoWiFi 所需的系统依赖；
- 将程序安装到 `/opt/vocat/bin/vocat`，数据保存到 `/opt/vocat/data/vocat.db`；
- 设置 systemd 或 OpenWrt/procd 服务、开机启动及 `/usr/local/bin/vocat` 命令；
- 将运行配置保存到 `/etc/vocat/env`，更新源设为本仓库；
- 首次安装时初始化 `admin`，在终端显示一次随机初始密码；已有账号不会重置。

安装完成后打开：

```text
http://<设备IP>:7575
```

使用 `admin` 和终端显示的初始密码登录，在设备页面配置模组及 WiFi Calling，然后到 **设置 → 允许向 +86 发送短信** 打开开关。开关默认关闭，保存后生效，之后可随时关闭。

### 手动二进制安装

只下载所需架构的程序和同一个 Release 中的 `SHA256SUMS`：

| 平台 | 发布文件 |
| --- | --- |
| Linux x86-64 | `vocat-linux-amd64` |
| Linux x86 32 位 | `vocat-linux-386` |
| Linux ARM64 / AArch64 | `vocat-linux-arm64` |
| Linux ARMv7 | `vocat-linux-armv7` |

本 Release 的 AArch64 与 ARM64 共用 `vocat-linux-arm64`，没有单独的 `vocat-linux-aarch64` 文件。可用 `uname -m` 查看内核架构，用 `getconf LONG_BIT` 查看用户空间位数；64 位内核上的 32 位用户空间由脚本选择相应的 32 位程序。保留下载文件的原始名称。

#### 单架构程序 + 安装脚本（包含开机启动）

再下载同版本的 [scripts/install.sh](https://github.com/qingchanyo/Vocat-cancels-SMS/blob/v0.3.31-plus86.1/scripts/install.sh)：在 GitHub 文件页面点击 **Download raw file**，保存为 `install.sh`。不要保存网页 HTML，也不要使用通用压缩包里的同名包装脚本。

把 `install.sh`、`SHA256SUMS` 和一个对应架构的 `vocat-linux-*` 文件放到同一个目录，在该目录执行：

```bash
printf '%s\n' 'v0.3.31-plus86.1' > VERSION
```

root 用户：

```bash
VOCAT_LOCAL_DIR="$PWD" \
VOCAT_REPO="qingchanyo/Vocat-cancels-SMS" \
bash install.sh
```

普通用户：

```bash
sudo env VOCAT_LOCAL_DIR="$PWD" \
VOCAT_REPO="qingchanyo/Vocat-cancels-SMS" \
bash install.sh
```

该方式与通用安装包使用同一个底层安装流程：校验程序、初始化账号、安装服务并启动。只需一个架构的文件；`SHA256SUMS` 里列出的其他架构无需下载。此处生成的 `VERSION` 必须与下载的 Release 相同。

#### 只运行二进制（前台运行，不设置开机启动）

与原作者的手动方式相同，以下示例用于全新安装，要求系统依赖已就绪。已有服务请使用上面的脚本升级，不要同时启动第二个进程。

以 root 在 Bash 中执行以下代码；普通用户先用 `sudo -i` 切换为 root，再进入下载文件所在目录。示例为 ARM64，其他架构修改 `VOCAT_ASSET`：

```bash
(
  set -e
  VOCAT_ASSET=vocat-linux-arm64
  awk -v asset="$VOCAT_ASSET" '$2 == asset || $2 == ("*" asset)' SHA256SUMS > selected.sha256
  test -s selected.sha256
  sha256sum -c selected.sha256
  chmod 0755 "$VOCAT_ASSET"
  "./$VOCAT_ASSET" version
  install -d -m 0755 /opt/vocat/bin /opt/vocat/data
  install -m 0755 "$VOCAT_ASSET" /opt/vocat/bin/vocat
  cd /opt/vocat
  read -rsp "设置 admin 密码: " VOCAT_BOOTSTRAP_PASSWORD
  printf '\n'
  printf '%s\n' "$VOCAT_BOOTSTRAP_PASSWORD" | /opt/vocat/bin/vocat bootstrap-admin
  unset VOCAT_BOOTSTRAP_PASSWORD
  env VOCAT_DATABASE_PATH=/opt/vocat/data/vocat.db \
    VOCAT_REPO=qingchanyo/Vocat-cancels-SMS \
    /opt/vocat/bin/vocat serve
)
```

此方式的密码是你输入的密码。程序在当前终端前台运行，`Ctrl+C` 会停止，SSH 断开也可能停止；没有开机启动和自动重启。请用 `vocat serve` 启动服务：root 在交互终端直接运行无参数的 `vocat` 会进入管理菜单。

### Docker

本教程对应的定制版 Release 提供 Linux 二进制和安装包，请使用上面的方式部署。上游 `ghcr.io/mengmengcode/vocat` 镜像属于原版，不包含本仓库新增的 +86 开关；不要将它作为此定制版的安装或更新来源。

### USB SIM 读卡器与 QMI 工具

脚本会检查并在支持的系统上安装相关依赖。完全手动部署时，Debian/Ubuntu 可用 `apt install pcscd libccid libqmi-utils`，并确保 PC/SC 服务正常运行。其他发行版使用其对应软件源中的 PC/SC、CCID、QMI 工具；VoWiFi 还需要内核具备 XFRM/IPsec 支持。

## 配置

Vocat 先从 `VOCAT_CONFIG` 读取可选的 JSON 配置文件，再应用 `VOCAT_*` 环境变量。环境变量优先级更高。

| 环境变量 | 默认值 | 说明 |
| --- | --- | --- |
| `VOCAT_ADDR` | `0.0.0.0:7575` | HTTP 监听地址。 |
| `VOCAT_DATABASE_PATH` | `./data/vocat.db` | SQLite 数据库路径。 |
| `VOCAT_SESSION_TTL` | `24h` | 鉴权会话有效期。 |
| `VOCAT_SECURE_COOKIES` | `false` | 在使用 HTTPS 时将会话 Cookie 标记为安全。 |
| `VOCAT_SHUTDOWN_TIMEOUT` | `10s` | 优雅关闭超时时间。 |
| `VOCAT_MAX_REQUEST_BODY_BYTES` | `1048576` | API 请求体最大字节数。 |
| `VOCAT_REPO` | `MengMengCode/VoCat` | 自更新器使用的受信任 GitHub 仓库，格式为 `owner/name`。 |
| `GITHUB_TOKEN` | 空 | 可选的 GitHub token，用于私有仓库或更高的 API 限额。 |

用户提供的 Apple 运营商配置包可通过 `vocat carrier import-ipcc` 转换为可审查、符合允许列表的运营商配置文件；参见 [docs/CARRIER_IPCC_IMPORT.md](CARRIER_IPCC_IMPORT.md)。

管理员凭据仅存储在 SQLite 中。使用 `vocat bootstrap-admin` 对空数据库执行一次初始化；环境变量和 JSON 配置不能设置或覆盖管理员用户名或密码。

请勿将 Telegram token、SMTP 密码、Webhook 密钥、SIM 凭据或其他私密数据存放在仓库中。请通过应用设置或受保护的环境文件来配置它们。

## Telegram 机器人

启用 Telegram 通知并配置好 Chat ID 与 Admin ID 后，机器人支持：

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

配置文件切换与短信提交使用一次性确认按钮。机器人不暴露 eSIM 下载、删除或重命名命令。

网页终端与 Telegram 共用 USSD 路由。启用 WiFi Calling 时，请求使用 IMS/USSI；IMS 未就绪时会明确报错并提示等待注册，不会回退到蜂窝 AT+CUSD。关闭 WiFi Calling 时使用蜂窝 USSD。菜单回复与取消始终绑定原设备和会话。取消失败会返回错误并保留会话供重试；发送结果不确定时不会自动换通道重新提交。

USSI 会话处理遵循 [3GPP TS 24.390](https://www.etsi.org/deliver/etsi_ts/124300_124399/124390/18.00.00_60/ts_124390v180000p.pdf)。BYE 失败时保留取消记录，但开始取消后禁止继续提交菜单输入（[RFC 3261 第 15.1.1 节](https://www.rfc-editor.org/rfc/rfc3261.html#section-15.1.1)）。

## 更新

下载本仓库新版本的通用安装包，解压后运行 `bash install.sh`；普通用户使用 `sudo bash install.sh`。使用单架构方式时，同时更新该版本的程序、`SHA256SUMS`、安装脚本和 `VERSION`，再执行上面的单架构安装命令。

脚本保留现有账号和数据，并在替换程序前检查数据库兼容性。更新重要设备前应备份配置和数据。已安装相同版本会跳过；需要重新执行安装时，在相同安装命令末尾加 `--force`。

安装脚本会将 `/etc/vocat/env` 中的 `VOCAT_REPO` 设置为 `qingchanyo/Vocat-cancels-SMS`，但不会保存 GitHub Token。私有仓库的内置联网更新需要另外配置认证；本教程使用下载后运行安装脚本的方式，不依赖内置更新。不要使用指向 `MengMengCode/VoCat` 的官方更新命令，以免换回原版。

### 验证与服务管理

脚本安装后检查版本：

```bash
vocat version
```

systemd Linux（root）：

```bash
systemctl status vocat --no-pager
systemctl restart vocat
journalctl -u vocat -n 100 --no-pager
```

OpenWrt/Kwrt（root）：

```bash
/etc/init.d/vocat status
/etc/init.d/vocat restart
logread -e vocat
```

状态或日志命令用于查看运行情况；`restart` 用于需要时重启服务，不必每次查看状态都执行。完全手动前台运行时，没有上述服务，版本请用 `/opt/vocat/bin/vocat version` 查看。

短信开关只控制本地对目的地的拦截。实际发送与送达取决于模组、SIM 和运营商；已通过构建及自动化测试，尚未在你的设备上验证实际短信送达。

## 开发

依赖要求：

- Go 1.25 或更新版本
- Node.js 20 或更新版本
- npm

运行前端开发服务器：

```bash
cd web
npm install
npm run dev
```

构建嵌入的前端并启动后端：

```bash
cd web
npm run build
cd ..
go run ./cmd/vocat
```

运行全部测试：

```bash
go test ./...
```

构建生产二进制：

```bash
go build -trimpath -ldflags "-s -w" -o vocat ./cmd/vocat
```

## 发布自动化

此定制版使用 Actions 中的 **Installable private release** 工作流，手动运行时填写新的 `v0.3.31-plus86.N` 版本号即可构建、测试并发布安装包。下面是保留的上游工作流说明，不代表已发布本定制版 Docker 镜像。


推送版本标签会触发两个 GitHub Actions 工作流：

- `release-binaries` 构建并发布 `amd64`、`386`、`arm64`、`aarch64` 与 `armv7` 二进制及 `SHA256SUMS`。
- `docker` 构建并向 GitHub Container Registry 发布多架构镜像。

```bash
git tag v0.2.0
git push origin v0.2.0
```

## 项目结构

```text
cmd/vocat/                  应用入口与 CLI
internal/device/            模组发现与设备控制
internal/modem/             AT 会话与响应处理
internal/server/            HTTP API、通知与内嵌 Web 服务器
internal/store/             SQLite 持久化
internal/update/            GitHub Release 自更新器
internal/vowifi/            IKE、EAP-AKA、IMS 与 WiFi Calling 运行时
scripts/install.sh          Linux 安装与更新脚本
web/src/                    React 与 TypeScript 前端
.github/workflows/          二进制与 Docker 发布自动化
```

## 负责任地使用

蜂窝模组与 eSIM 操作可能影响用户服务、已存储的配置文件、网络注册以及硬件状态。请做好备份，谨慎审视破坏性操作，并仅在您被允许操作所连接的硬件与网络资源的合法环境中使用本软件。

Vocat 不会绕过运营商鉴权、网络策略、硬件安全或 eSIM 信任要求。支持某项操作意味着 Vocat 能够向模组或 eUICC 发起该请求；但设备、配置文件、网络或运营商仍可能拒绝。

## 贡献

欢迎提交 Issue 与 Pull Request。请保持改动聚焦，在可行处附带测试，避免提交凭据或用户数据，并清晰地说明硬件相关行为。

提交改动前：

```bash
go test ./...
cd web && npm run build
```

## 致谢
- [Nodeseek.com](https://www.nodeseek.com) — 专注服务器的社群
- [Linux.do](https://linux.do) — 富有启发的技术社群
- [iniwex5](https://github.com/iniwex5) — 风格与功能指南

## 请我喝杯咖啡

| 网络 | 地址 |
| ------- | ------- |
| USDT-TRON (TRC20) | `TWSAkvzVsFc7KqncDLmUfRxpPQbpV5CgTB` |
| USDT-BSC (BEP20) | `0xb43031387342ebb1ff536fb9ad6440b9e6377139` |
| USDT-Polygon | `0xb43031387342ebb1ff536fb9ad6440b9e6377139` |

## 许可证

参见 [LICENSE](../LICENSE)。

<a href="https://star-history.dera.page/#MengMengCode/VoCat">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://star-history.dera.page/svg?repos=MengMengCode/VoCat&theme=dark" />
   <source media="(prefers-color-scheme: light)" srcset="https://star-history.dera.page/svg?repos=MengMengCode/VoCat" />
   <img alt="Star History Chart" src="https://star-history.dera.page/svg?repos=MengMengCode/VoCat" />
 </picture>
</a>
