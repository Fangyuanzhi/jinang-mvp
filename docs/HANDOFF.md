# 锦囊 MVP — 会话交接文档

> 最后更新：2026-07-01 15:20 (UTC+8)
> 用途：让新会话接续 OpenSpec 落地工作。读完本文即可继续，无需回看历史对话。

## 1. 项目一句话

锦囊 双端 MVP（微信小程序 + H5），Go(Gin) 后端 + uni-app(Vue3) 前端，OpenSpec 规约驱动开发。仓库 `/home/fanghaitao/jinang-mvp`，monorepo：`backend/ frontend/ openspec/ docs/ scripts/`。

## 2. OpenSpec 工作流（必读）

- 规约目录 `openspec/`，每个 change = `openspec/changes/<id>/` 下 `proposal.md / specs/<cap>/spec.md / design.md / tasks.md`。
- 落地命令（Cursor slash 或 CLI）：
  - `openspec instructions apply --change <id>` — 看 tasks 进度与上下文文件路径
  - 按 `tasks.md` 实施，逐项 `[x]`，最后跑 `openspec validate <id>`
  - 完成后 `openspec archive <id> -y` — 把 specs 合入 `openspec/specs/`，change 移到 `openspec/changes/archive/`
- 配置在 `openspec/config.yaml`（含 rules：proposal 三段+Non-goals+合规红线；spec 用 SHALL + GIVEN/WHEN/THEN；design 含 API/数据模型/双端差异；任务粒度≤4h + 归属标注）。
- 落地顺序（README 已定）：01→02→03/04→05/06→07→08→09→10。

## 3. 当前进度

| 序 | Change | 状态 | 归档 |
|---|---|---|---|
| 01 | add-project-skeleton | ✅ 19/19 | 已归档 `2026-07-01-add-project-skeleton` |
| 02 | add-account-system | ✅ 18/18 | 已归档 `2026-07-01-add-account-system` |
| 03 | add-contact-management | ✅ 12/12 | 已归档 `2026-07-01-add-contact-management` |
| 04 | add-calendar-nodes | ✅ 12/12 | 已归档 `2026-07-01-add-calendar-nodes` |
| 05 | add-daily-pouch | ✅ 11/11 | 已归档 `2026-07-01-add-daily-pouch` |
| 06 | add-special-pouch | ✅ 12/12 | 已归档 `2026-07-01-add-special-pouch` |
| 07 | add-unboxing-interaction | ✅ 11/11 | 已归档 `2026-07-01-add-unboxing-interaction` |
| 08 | add-share-referral | ✅ 14/14 | 已归档 `2026-07-01-add-share-referral` |
| 09 | add-user-center | ✅ 14/14 | 已归档 `2026-07-02-add-user-center` |
| 10 | add-compliance-tracking | ✅ 14/14 | 已归档 `2026-07-02-add-compliance-tracking` |

`openspec/specs/` 已有：`account`、`project-skeleton`、`contact`、`calendar-node`、`pouch-daily`、`pouch-special`、`unboxing`、`share-referral`、`user-center`、`compliance-tracking`。全部 10 个 change 已归档，MVP 完成！

**下一步**：MVP 已完成，可进入联调测试、部署上线或启动 V2.0 规划。

## 4. 本地环境（关键，非默认配置）

| 服务 | 地址 | 备注 |
|---|---|---|
| MySQL 8 | `127.0.0.1:13306` | **非默认端口**，仅绑本机；应用用户 `jinang` / 密码 `jinang_dev_pwd`；库 `jinang`(utf8mb4)；X 协议 13360 |
| Redis 7 | `127.0.0.1:6379` | 默认端口，默认 DB |
| 后端 | `127.0.0.1:18080` | **非 8080**（8080 被机器上另一个 `api` 进程占用，勿动） |
| 前端 dev | `127.0.0.1:5173` | vite proxy `/api` → `:18080` |

- **sudo**：本 WSL 已配置 `fanghaitao ALL=(ALL) NOPASSWD: ALL`（`/etc/sudoers.d/fanghaitao-nopasswd`），可直接 `sudo` 无密码。
- **apt**：原 `ros2.sources` 已禁用（403 失效源），重命名到 `/etc/apt/sources.list.d/ros2.sources.disabled`。
- MySQL 一键脚本：`scripts/setup-mysql.sh`（幂等，可重跑）。
- `backend/configs/config.yaml` 已指向上述端口与用户，**勿改回 3306/8080/root**。

## 5. 运行 / 重启服务（必读，有坑）

**杀后端不要用 `pkill -f /tmp/jinang-server`** — 命令行里含该字符串会把当前 shell 一起杀掉。按端口找 pid 杀：

```bash
# 杀后端
PID=$(sudo ss -tlnp | grep ':18080' | grep -oE 'pid=[0-9]+' | head -1 | cut -d= -f2)
[ -n "$PID" ] && sudo kill "$PID"; sleep 2

# 重启后端
cd /home/fanghaitao/jinang-mvp/backend
go build -o /tmp/jinang-server ./cmd/server
nohup /tmp/jinang-server > /tmp/jinang-server.log 2>&1 &
sleep 4
curl -s http://127.0.0.1:18080/healthz   # 期望 {"status":"ok"}

# 前端 dev（已在跑，pid 见 ss :5173；如需重启）
cd /home/fanghaitao/jinang-mvp/frontend
nohup npm run dev:h5 > /tmp/jinang-frontend.log 2>&1 &
```

迁移：`cd backend && go run ./cmd/migrate`（改了 model 后务必重跑）。

## 6. Git 状态（重要待办）

**所有改动（01/02/03）都未提交，当前分支 `change/add-account-system`。** 03 的代码也在这条分支上（应为单独的 `change/add-contact-management` 分支）。

建议接续会话先做的 git 整理（征得用户同意后）：
1. 在 `change/add-account-system` 上提交 01+02 的改动（含归档移动）。
2. 切回 `main` 合并 `change/add-account-system`。
3. 从 `main` 开 `change/add-contact-management` 分支，提交 03 改动。
4. 后续每个 change 一条分支，归档后合回 main（README 已述此流程）。

> 系统规则：**未得用户明确同意不要 git commit**。交接时先问用户是否要整理 git。

## 7. 关键技术决策（避免误改）

- **`model.User.Phone` 是 `*string`（可空）**：唯一索引下多个「无手机号」用户会因空字符串冲突（MySQL/SQLite 同理），NULL 不参与唯一约束。勿改回 `string`。
- **`backend/pkg/reserved/reserved.go`**：空白 import `jwt` + `cron`，只为让 `go mod tidy` 保留这两个 change 02/05 要用的依赖。后续真用上后可删。
- **in-process 事件总线 `internal/event`**：同步派发 + recover，`contact.created` → 自动建 pending `Pouch`。后期换 MQ 时只改 `Bus`，发布方不变。
- **农历库 `github.com/6tail/lunar-go/calendar`**：`NewLunarFromYmd(y,m,d).GetSolar()`；存储统一公历，`birthday_type` 记原始输入。
- **短信 dev 兜底**：`configs/config.yaml` `sms.provider: aliyun` 但凭证为空 → 走 `aliyunSMSProvider` 的 dev 分支，验证码打印到**服务端日志** `[SMS/aliyun-dev] phone=xxx code=xxxxxx (credentials missing)`。联调取码靠 grep 日志。填入真实凭证即切真实通道（阿里云 RPC 签名已实现）。
- **微信凭证为空**：`/auth/wx/mp/login` 等返回 `code=4402 微信小程序未配置`，属预期。填 `wechat.mp_app_id/secret` 后生效。
- **测试用纯 Go 依赖**：`github.com/alicebob/miniredis/v2`（内存 Redis）+ `github.com/glebarez/sqlite`（纯 Go SQLite，无 CGO）。`go test ./...` 无需外部服务。
- **logout 黑名单**：jti 写 Redis `jwt:blk:<jti>`，TTL 168h；`AuthService.IsRevoked(ctx, jti)` 在 JWT 中间件里查。中间件签名 `revoked func(context.Context, string) bool`。

## 8. 文件地图（新增/关键文件）

**后端**
- `internal/service/auth/` — 账号：`auth.go`(接口) `service.go`(实现) `jwt.go` `wechat_mp.go` `wechat_h5.go` `sms.go` `sms_provider.go` `sms_aliyun.go` `sms_tencent.go` `errors.go` + `*_test.go`
- `internal/service/contact/` — 联系人：`service.go` `lunar.go` `pouch_on_created.go` + `service_test.go`
- `internal/service/node/` — 日历节点：`service.go` `service_test.go`（含节假日/节气/财经事件 seed）
- `internal/service/pouch/` — 锦囊：`service.go`(日常锦囊状态机/分享令牌) `daily.go`(每日生成/cron) `special.go`(专项生成/场景/配额)（含模板 seed）
- `internal/event/bus.go` — 事件总线
- `internal/handler/` — `auth_handler.go` `contact_handler.go` `node_handler.go` `pouch_handler.go` `deps.go`(Deps 聚合) `response.go` `health.go`
- `internal/middleware/jwt.go` — JWT 中间件（不 import handler，避免循环）
- `internal/router/router.go` — 装配 public + protected(JWT) 组
- `cmd/server/main.go` — 装配所有 service + 事件订阅
- `cmd/migrate/main.go` — AutoMigrate 5 张表
- `pkg/reserved/reserved.go` — 依赖占位

**前端**
- `pages/login/index.vue` — `#ifdef MP-WEIXIN/H5` 条件编译双端登录
- `pages/contacts/{index,edit}.vue` — 列表 + 编辑表单
- `pages/mine/index.vue` — 用户中心 + 绑定/退出/联系人入口
- `pages/index/index.vue` — 首页日常锦囊卡片（pending/opened/分享解锁）
- `pages/special/create.vue` — 专项锦囊生成（场景选择/参数表单/配额弹层）
- `pages/unbox/index.vue` — 拆锦囊动画页（绳结/卷轴/内容逐行呈现，1.5-2s，跳过按钮，低端机降级）
- `pages/invite/index.vue` — 邀请好友页（邀请统计/链接复制/分享/邀请记录）
- `components/{PrivacyPopup,BindPhonePopup,QuickAddGuide}.vue`
- `stores/user.ts` — token/profile 持久化 + fetchMe
- `utils/http.ts` — 封装 + 401 自动登出 + ApiError
- `utils/guest-contacts.ts` / `utils/guest-merge.ts` — 游客本地存储 + 绑定合并
- `index.html` — H5 入口（缺失会导致 `/` 404）
- `src/vite-env.d.ts` — vite/client + ImportMetaEnv 类型
- `tsconfig.json` — `@/*` 路径别名 + types

## 9. 验证命令清单

```bash
# 后端
cd /home/fanghaitao/jinang-mvp/backend
go build ./... && go vet ./... && go test ./...

# 前端
cd /home/fanghaitao/jinang-mvp/frontend
npx vue-tsc --noEmit

# OpenSpec
cd /home/fanghaitao/jinang-mvp
openspec list
openspec validate <change-id>

# 端到端烟测（需服务在跑）
curl -s http://127.0.0.1:18080/healthz
# SMS 登录闭环：
PHONE="137xxxx xxxx"; curl -s -X POST http://127.0.0.1:18080/api/v1/auth/sms/send -H 'Content-Type: application/json' -d "{\"phone\":\"$PHONE\"}"
CODE=$(grep "phone=$PHONE" /tmp/jinang-server.log | tail -1 | grep -oE 'code=[0-9]{6}' | cut -d= -f2)
TOKEN=$(curl -s -X POST http://127.0.0.1:18080/api/v1/auth/sms/login -H 'Content-Type: application/json' -d "{\"phone\":\"$PHONE\",\"code\":\"$CODE\"}" | grep -oE '"token":"[^"]*"' | cut -d'"' -f4)
curl -s -H "Authorization: Bearer $TOKEN" http://127.0.0.1:18080/api/v1/auth/me
```

## 10. 踩坑备忘

- **8080 被占**：机器上另有 `api` 进程占 8080，后端用 18080，别改回 8080。
- **SMS 限流**：同手机号 60s 1 条、同 IP 24h 10 条。**每次登录闭环测试用一个新手机号**（1370000xxxx 轮换），否则取不到新 code。
- **取验证码**：grep `[SMS/aliyun-dev] phone=<号>`，不是 `[SMS/dev]`（因 config provider=aliyun）。
- **vite proxy**：前端通过 `:5173/api/v1/...` 访问后端，别直接打 18080 调前端联调。
- **model 改动后**：必须 `go run ./cmd/migrate` 同步表结构（AutoMigrate 不会改已存在列的 nullability，必要时手动 ALTER）。
- **uni-app App.vue**：模板里不要放 `<router-view>`，页面由 pages.json 注入；全局弹窗用 fixed overlay 即可。
- **type-check 报 `$event.detail`**：uni 事件在模板内联表达式里类型推断为通用 Event，改用方法处理（如 `@change="onX"`）。

## 11. 接续动作清单

1. （可选，问用户）整理 git：提交 01/02，合并到 main，再开 03 分支提交 03。
2. `openspec archive add-contact-management -y` 归档 03。
3. 读 `openspec/changes/add-calendar-nodes/{proposal,design,tasks,specs/...}`，开 `change/add-calendar-nodes` 分支，按 tasks 实施。
4. 04 完成后归档，依序 05/06（可并行）→ 07 → 08 → 09 → 10。
5. 每个 change 完成后：`go build/vet/test` + `vue-tsc` + `openspec validate` + 端到端烟测，再 archive。
