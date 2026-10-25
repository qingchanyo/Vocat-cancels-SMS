# 全新安装 / 升级这个私有定制版

这是基于 VoCat v0.3.31 的 +86 短信开关版本。安装包已包含网页和
Linux amd64、386、arm64/aarch64、armv7 程序，安装时自动选择，不需要编译。

## 下载和安装

1. 登录有仓库权限的 GitHub 账号，打开：
   https://github.com/qingchanyo/Vocat-cancels-SMS/releases/latest
2. 在 **Assets** 下载 `vocat-v0.3.31-plus86.1-linux-all.tar.gz`。
   不要选择 GitHub 自动生成的 `Source code`，那只是源码。
3. 将这个压缩包传到 Linux 设备，例如 `/root`，然后在该目录运行：

```bash
tar -xzf vocat-v0.3.31-plus86.1-linux-all.tar.gz
cd vocat-install
bash install.sh
```

以上为 root 用户命令；普通用户最后一步改为 `sudo bash install.sh`。
后续版本请将命令里的压缩包名称换成实际下载的名称。

脚本校验安装包，检测架构，检查/安装系统依赖，初始化管理员，安装服务并启动。
支持 systemd Linux 与具备 Bash 的 OpenWrt/procd。需有足够磁盘空间和
Linux XFRM/IPsec 支持；这是 Linux 安装包，不能直接装到 Windows 或 Android App 中。
如果没有 Bash、tar、sha256sum，请先通过系统包管理器安装这些工具。
依赖包安装可能需要联网，但安装 VoCat 程序本身不需要 GitHub Token。
私有仓库的匿名 wget/curl 下载链接不会生效，因此采用登录下载后安装的方式。

首次安装完成后：

- 浏览器打开 `http://设备IP:7575`（如果已有自定义端口，以原配置为准）。
- 用户名 `admin`，初始随机密码在终端只显示一次，请记录。
- 在设备页面配置模组和 WiFi Calling。
- 在 **设置 → 允许向 +86 发送短信** 开启开关，默认关闭。

## 更新已有安装

同样运行安装包中的 `install.sh`。程序位置为 `/opt/vocat/bin/vocat`，
数据位于 `/opt/vocat/data/vocat.db`；已有管理员密码不会重新生成。
脚本沿用原版的数据库兼容性检查和程序启动失败回退逻辑。
重要设备更新前仍应自行备份配置和数据。

安装包将 Web 更新源设为 `qingchanyo/Vocat-cancels-SMS`，不保存任何 GitHub Token。
私有仓库的内置联网更新需要另外配置认证；最简单的更新方式是下载新安装包再运行。
不要执行指向 `MengMengCode/VoCat` 的官方一键安装/更新命令，它会换回原版。

## 验证

```bash
vocat version
systemctl status vocat --no-pager
```

OpenWrt 使用 `/etc/init.d/vocat status`。短信开关只解除本地目的地拦截，
实际发送、费用及送达取决于运营商。发布构建会运行前端、Go 和安装准备测试；
没有真实模组和运营商送达测试。
