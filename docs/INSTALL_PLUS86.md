# VoCat v0.4.3 +86 / Red Pocket E911 定制版

基于官方 `v0.4.3`，上游提交 `6cfc2fc0d8299924a63a185b6ec666eb53e1c0b2`。
保留官方改进和 Red Pocket GSMA/AT&T 的 E911 地址登记实现，加入可随时切换的 +86 短信目的地设置。

## 从已经安装的官方 v0.4.3 覆盖升级

本仓库目前是私有仓库。先在浏览器登录有仓库权限的 GitHub 账号，打开
[这个版本的 Release](https://github.com/qingchanyo/Vocat-cancels-SMS/releases/tag/v0.4.3-plus86-e911.1)。
在 **Assets** 下载 `vocat-v0.4.3-plus86-e911.1-linux-arm64.tar.gz`，传到 410 的 `/root`。
不要下载 `Source code`，那是源码，不是安装包。

在 410 终端以 root 执行：

```bash
cd /root
tar -xzf vocat-v0.4.3-plus86-e911.1-linux-arm64.tar.gz
cd vocat-install
bash install.sh
```

无需卸载当前程序。安装包已含网页、ARM64 程序和脚本，不在 410 上编译，
也不需要再下载安装官方原版。脚本使用包内文件进行 SHA-256 校验，检查程序能否运行，
替换 `/opt/vocat/bin/vocat` 并重启服务；已有管理员、设备配置、短信和数据库继续使用。
与官方 v0.4.3 使用同一数据库结构版本 30，不额外迁移数据库。
安装脚本检查或补齐系统依赖时仍可能需要联网。

检查安装结果：

```bash
vocat version
systemctl status vocat --no-pager
```

版本应为 `0.4.3-plus86-e911.1`。浏览器刷新原来的 VoCat 页面。
如果网页仍显示旧界面，刷新缓存后重新登录。

## +86 短信开关

打开 **设置 → 允许向 +86 发送短信**。

- 新安装默认关闭；若之前的定制版已经保存过设置，继续使用旧值。
- 保存后立即生效，无需重启；关闭后恢复原版目的地拦截。
- 网页的 VoWiFi IMS/蜂窝短信、Telegram、自动任务和 MCP 使用同一设置。
- 已排队的任务和 Telegram 确认消息在实际执行时重新检查开关。
- 使用 `+86...` 国际号码；发送成功、费用和送达仍由 SIM、套餐和运营商决定。

## Red Pocket（红包卡）E911 地址

在对应设备详情中打开 **E911地址设置**。保留的流程包括：

1. 按 SIM 的归属网络识别 Red Pocket GSMA / AT&T，不按漫游网络选择接口。
2. 使用当前 SIM 做 AKA 鉴权，读取运营商登记状态及条款。
3. 校验用户填写的地址，选择运营商返回的匹配地址。
4. 用户确认条款后提交，并重新读取运营商状态及地址进行确认。

保留 AT&T NSDS、`geni` reseller 接口及 SoftPhoneToken 转义处理。
HTTP 请求成功不直接等同于 E911 登记完成；页面以运营商回读结果为准。
本次使用协议回归测试验证，不在开发环境提交真实地址或拨打紧急电话。

## 其他平台与后续更新

`vocat-v0.4.3-plus86-e911.1-linux-all.tar.gz` 包含 amd64、386、arm64 和 armv7。
其他 Linux 平台下载这个通用包，解压后同样运行 `bash install.sh`。
OpenWrt 使用 `/etc/init.d/vocat status` 查看状态。

安装包会把 `/etc/vocat/env` 的 `VOCAT_REPO` 设置为 `qingchanyo/Vocat-cancels-SMS`。
私有仓库的匿名下载和未配置认证的内置联网更新无法读取资产；后续可继续登录下载新安装包覆盖升级。
如从官方 `0.4.3` 使用内置 updater 安装此带版本后缀的定制包，需要 `--force`，且需有效的仓库读取认证。
安装官方原版会替换定制开关；升级时应选择本仓库的定制发行版。

不要将以前的 `v0.3.31-plus86.1` 程序直接覆盖到新版数据库上。
从旧数据库结构升级后回退，需要匹配的升级前数据备份。
