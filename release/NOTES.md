# Narbe v0.1.0-beta.9

- **Linode 账号流量**在「云账号」页面新增「流量查询」入口，显示本月共享流量池的已用、总额度、剩余和官方计费量，以及独立地区流量池。
- **服务器流量**按页显示每台 Linode 的本月用量，展开明细可查询历史月份的公网入站、出站和总流量。部分查询失败时保留其余已获取的数据。

测试版支持 Linux AMD64 和 ARM64。管理端镜像为 `ghcr.io/pixingzoudaiyuexing/narbe:v0.1.0-beta.9`，独立 Probe 镜像为 `ghcr.io/pixingzoudaiyuexing/narbe:v0.1.0-beta.9-probe`。

已有 beta.8 可在原 Compose 项目中升级。先备份 SQLite 和 `master.key`，再更新镜像锁并重新启动。[安装与升级步骤](https://github.com/pixingzoudaiyuexing/Narbe/blob/v0.1.0-beta.9/release/README.md)

本次按 Owner 授权发布。Linode 流量查询使用 HTTP 测试替身和桌面、手机浏览器验证，真实账号读数以 Linode 为准。
