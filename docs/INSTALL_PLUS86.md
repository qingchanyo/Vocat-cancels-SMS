# VoCat +86 短信开关定制版安装教程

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
