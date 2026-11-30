# VoCat v0.4.3 +86 短信开关 / Red Pocket E911

基于官方 v0.4.3，保留该版本全部功能与 MTU 兼容性修复。

- 移植旧定制版的「允许向 +86 发送短信」开关，默认关闭，保存后即时生效。
- 沿用 `sms.allow_china_destinations`，读取旧定制版已保存的偏好。
- 网页、Telegram、自动任务和新版 MCP 的短信入口共用这个开关。
- 保留并回归验证已有 Red Pocket GSMA/AT&T E911 的 SIM 鉴权、地址校验、提交与运营商状态回读流程，包括 geni reseller 和门户令牌转义处理。
- 继续使用官方 v0.4.3 的数据库结构版本 30；无需卸载官方 v0.4.3。
- 提供 ARM64 单架构安装包和四架构通用安装包，含 SHA-256 校验，安装时不编译。
- 默认更新源改为本仓库，离线安装时也会更新已有环境文件中的仓库设置。

## 410 安装

登录 GitHub 下载 Assets 中的 `vocat-v0.4.3-plus86-e911.1-linux-arm64.tar.gz`，传到 410 的 `/root`，执行：

```bash
cd /root
tar -xzf vocat-v0.4.3-plus86-e911.1-linux-arm64.tar.gz
cd vocat-install
bash install.sh
vocat version
```

已有账号、配置和短信继续使用。到「设置 → 允许向 +86 发送短信」开启开关。
E911 在对应设备详情里的「E911地址设置」操作。

[完整安装说明](https://github.com/qingchanyo/Vocat-cancels-SMS/blob/v0.4.3-plus86-e911.1/docs/INSTALL_PLUS86.md)

## 验证范围

发布流程运行前端测试与构建、完整 Go 测试、安装包准备测试、+86 开关浏览器交互测试，
并检查 ARM64 与 amd64 程序的版本输出。E911 测试使用模拟运营商协议响应；
没有在开发环境操作真实 SIM、发送真实短信或验证紧急呼叫。
