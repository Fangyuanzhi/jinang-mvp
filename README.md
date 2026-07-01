# 锦囊 双端 MVP

> 时间驱动的专属生活决策助手 — 微信小程序 + H5 双端，后端 Go (Gin)。

本仓库是「锦囊」MVP 的 monorepo，包含：
- `backend/`  — Go (Gin) 后端服务
- `frontend/` — uni-app (Vue 3) 前端，编译到微信小程序 + H5
- `openspec/` — OpenSpec 规约目录，按 change 拆分需求与落地计划
- `docs/`     — PRD、合规、API 等文档

## 技术栈

| 层 | 技术 | 版本 |
|---|---|---|
| 前端 | uni-app + Vue 3 + Pinia + TypeScript | uni-app 3.0 / Vue 3.4 |
| 后端 | Go + Gin + GORM + zap + viper | Go 1.23 / Gin 1.10 |
| 数据库 | MySQL 8 + Redis 7 | — |
| 定时任务 | robfig/cron v3 | — |
| 短信 | 阿里云短信（可切换腾讯云） | — |
| 对象存储 | 阿里云 OSS（海报 / 配图） | — |
| 规约 | OpenSpec（spec-driven development） | 最新 |

## 目录结构

```
jinang-mvp/
├── backend/
│   ├── cmd/
│   │   ├── server/         # 主服务入口
│   │   └── migrate/        # 数据库迁移
│   ├── configs/            # 配置文件
│   ├── internal/
│   │   ├── config/         # 配置加载
│   │   ├── handler/        # HTTP handler
│   │   ├── middleware/      # 中间件
│   │   ├── model/          # GORM 模型
│   │   ├── router/         # 路由注册
│   │   ├── service/        # 业务逻辑
│   │   └── store/          # MySQL/Redis 连接
│   ├── pkg/logger/         # 通用日志
│   └── scripts/            # run/migrate 脚本
├── frontend/
│   ├── src/
│   │   ├── pages/          # 页面（首页/日历/我的/拆锦囊/登录/联系人/专属）
│   │   ├── stores/         # Pinia store
│   │   ├── utils/          # http 客户端等
│   │   ├── App.vue
│   │   ├── main.ts
│   │   ├── manifest.json   # uni-app 配置
│   │   └── pages.json      # 页面/TabBar 注册
│   ├── vite.config.ts
│   └── package.json
├── openspec/
│   ├── config.yaml
│   └── changes/            # 各 change 的 proposal/specs/design/tasks
└── docs/
    └── PRD.md
```

## 环境搭建

### 1. 前置依赖

| 工具 | 版本要求 | 说明 |
|---|---|---|
| Node.js | ≥ 20.19 | 前端 + OpenSpec |
| npm / pnpm | npm ≥ 10 / pnpm ≥ 9 | 包管理 |
| Go | ≥ 1.23 | 后端 |
| MySQL | ≥ 8.0 | 主库 |
| Redis | ≥ 7.0 | 缓存 / 验证码 / 任务队列 |
| Git | ≥ 2.4 | 版本管理 |
| 微信开发者工具 | 最新稳定版 | 调试 / 上传小程序 |
| HBuilderX (可选) | 最新 | uni-app 图形化开发（也可纯 CLI） |

WSL2 / Linux / macOS 任一即可。本项目在 WSL2 Ubuntu 上验证。

### 2. 克隆与初始化

```bash
git clone <repo-url> jinang-mvp
cd jinang-mvp
```

### 3. 后端启动

```bash
cd backend

# 1) 配置（修改 configs/config.yaml 中的 mysql/redis/wechat/sms 等字段；
#    生产环境请用环境变量或配置中心覆盖敏感字段）

# 2) 拉依赖
go mod tidy

# 3) 建库（MySQL 中执行）
#    CREATE DATABASE jinang DEFAULT CHARSET utf8mb4;

# 4) 跑迁移（建表）
./scripts/migrate.sh
# 或：go run ./cmd/migrate

# 5) 启动服务
./scripts/run.sh
# 或：go run ./cmd/server
# 默认监听 :18080，健康检查 http://localhost:18080/healthz
```

> 本地 MySQL 由根目录 `scripts/setup-mysql.sh` 一键部署：仅绑 127.0.0.1、SQL 端口 13306、X 端口 13360、应用用户 `jinang`、库 `jinang`（utf8mb4）。`configs/config.yaml` 已指向该端口。

### 4. 前端启动

```bash
cd frontend

# 1) 装依赖（uni-app 依赖体积较大，建议用 pnpm 加速）
npm install        # 或 pnpm install

# 2) 拷贝环境变量
cp .env.example .env     # 按需修改 VITE_API_BASE

# 3a) H5 开发
npm run dev:h5           # 浏览器访问 http://localhost:5173（vite proxy /api → :18080）

# 3b) 微信小程序开发
npm run dev:mp-weixin    # 产物在 dist/dev/mp-weixin
# 打开"微信开发者工具" → 导入项目 → 指向 dist/dev/mp-weixin
```

> 微信小程序需要在 `src/manifest.json` 的 `mp-weixin.appid` 中填入真实 AppID。
> H5 微信扫码登录需要在后端 `wechat.op_app_id` 填入微信开放平台 AppID（企业资质）。

### 5. OpenSpec 命令（在 Cursor 中）

OpenSpec 已为 Cursor 注册 slash 命令，重启 IDE 后可用：

- `/opsx:explore`         — 探索某个想法，不写文件
- `/opsx:propose <name>`  — 创建一个新 change（proposal + specs + design + tasks）
- `/opsx:apply`           — 按 tasks.md 实施
- `/opsx:archive`         — 实施完成后归档 change 到 `openspec/changes/archive/`

CLI 也支持：`openspec list`、`openspec validate`、`openspec archive <id>`。

## OpenSpec changes 总览

本项目的 MVP 拆解为 10 个 change，详见 `openspec/changes/`：

| ID | Change | 状态 |
|---|---|---|
| 01 | `add-project-skeleton` | ✅ archived |
| 02 | `add-account-system` | ✅ archived |
| 03 | `add-contact-management` | ✅ archived |
| 04 | `add-calendar-nodes` | ✅ archived |
| 05 | `add-daily-pouch` | ✅ archived |
| 06 | `add-special-pouch` | ✅ archived |
| 07 | `add-unboxing-interaction` | proposed |
| 08 | `add-share-referral` | proposed |
| 09 | `add-user-center` | proposed |
| 10 | `add-compliance-tracking` | proposed |

落地顺序：01 → 02 → 03/04 → 05/06 → 07 → 08 → 09 → 10。当前 06 已完成，下一步 07 (add-unboxing-interaction)。交接信息见 `docs/HANDOFF.md`。

## Git 流程

- `main`：稳定分支，change 归档后合并
- `change/<id>`：每个 change 一个分支，实施完成后 PR 合回 `main`
- Conventional Commits：`feat(account): add phone login`、`fix(pouch): daily refresh tz`
