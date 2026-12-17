# Narbe v0.1.0-beta.8

- **批量创建服务器**可在同一表单提交 1–10 台，默认 1 台，每台有独立的操作任务。
- **自动命名**会预填随机名称，仍可手动修改。创建多台时，后续实例使用编号后缀。
- **记住上次创建配置**按云账号保存地区、规格、镜像和登录设置等。勾选保存后，服务端加密保管实例密码，下次创建可直接沿用。保存的配置可在创建表单中清除。

测试版支持 Linux AMD64 和 ARM64。管理端镜像为 `ghcr.io/pixingzoudaiyuexing/narbe:v0.1.0-beta.8`，独立 Probe 镜像为 `ghcr.io/pixingzoudaiyuexing/narbe:v0.1.0-beta.8-probe`。

已有 beta.7 可在原 Compose 项目中升级。先备份 SQLite 和 `master.key`，再更新镜像锁并重新启动。[安装与升级步骤](https://github.com/pixingzoudaiyuexing/Narbe/blob/v0.1.0-beta.8/release/README.md)

本次按 Owner 授权发布。批量创建、配置恢复和密码沿用经测试替身验证，真实付费云创建仍需现场验证。
