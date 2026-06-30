# Change: add-project-skeleton

## Why

MVP 需要一个可运行的双端骨架：Go (Gin) 后端 + uni-app (Vue 3) 前端 + 数据库/缓存基础设施。先把项目骨架与 CI/本地脚本跑通，后续 change 才能在统一约定下并行开发。

## What Changes

- 仓库采用 monorepo：`backend/` `frontend/` `openspec/` `docs/`。
- 后端：Gin + GORM + MySQL + Redis + zap + viper，提供 `/healthz` `/ready`，统一响应包络 `{code,msg,data}`，统一中间件（RequestID / Recovery / CORS / AccessLog）。
- 前端：uni-app Vue 3 + Pinia + TS，注册首页 / 日历 / 我的 / 拆锦囊 / 登录 / 联系人 / 专属 7 个空页面，封装 `http` 客户端与 `user` store。
- 数据库迁移脚本 `cmd/migrate`，运行脚本 `scripts/run.sh`、`scripts/migrate.sh`。
- README 含完整环境搭建步骤；`.gitignore` 覆盖前后端产物。

## Impact

- 受影响能力：无（新建基线）
- 风险：依赖体积较大（uni-app、GORM），首次安装耗时
- 合规红线：无

## Non-goals

- 不实现任何业务接口（账号/联系人/锦囊等在各自 change 中实现）
- 不接入真实短信/OSS/微信 SDK（仅留配置位）
- 不做 CI/CD pipeline（待 MVP 验证后再上）
