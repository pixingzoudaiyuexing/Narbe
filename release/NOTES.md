# Narbe v0.1.0-beta.7

- **Linode 活动赠金**在「云账号 → Linode → 账单」逐笔显示总剩余、本月可抵扣金额和到期时间。数据来自已有的账户只读接口。发票列表读取失败时，已取得的赠金信息仍可查看。
- **Go 安全更新**。管理端和 Probe 的编译工具链更新到 Go 1.26.12，修复发行检查发现的三项 Go 标准库漏洞。[Go 发布说明](https://go.dev/doc/devel/release#go1.26.12)
- **Docker 测试版**支持 Linux AMD64 和 ARM64。管理端使用 `ghcr.io/pixingzoudaiyuexing/narbe:v0.1.0-beta.7`，独立 Probe 使用 `ghcr.io/pixingzoudaiyuexing/narbe:v0.1.0-beta.7-probe`。

已有 beta.6 可按安装说明在原 Compose 项目中升级。先备份 SQLite 和 `master.key`，然后更新镜像锁并重新启动。[beta.6 → beta.7 升级步骤](https://github.com/pixingzoudaiyuexing/Narbe/blob/v0.1.0-beta.7/release/README.md#beta6--beta7正式发行后)

本次按 Owner 的发布授权发行。赠金展示使用 Linode HTTP 合同替身与桌面、手机浏览器验证。真实 Linode 账户余额、收费云操作及境内受阻目标仍需现场验证。
