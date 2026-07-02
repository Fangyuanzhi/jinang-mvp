# Design: add-compliance-tracking

## 隐私

- `users.privacy_agreed_at` 字段（首次同意时间）
- 前端 `components/PrivacyDialog.vue`：首次启动弹窗，拒绝则退出
- 权限封装 `utils/permission.ts`：调用 `uni.authorize`/`uni.getSetting` 前显示用途说明 modal

## 内容审核

- `pkg/sensitive/words.txt` 敏感词表
- `service/content/audit.go`：扫描内容 → 命中敏感词则拒绝入库 + 告警
- 财经/票务规则：标题/内容出现"买入/抄底/必涨/最优/最便宜/必买/代买/抢票"直接拒绝

## 埋点

### 前端

- `utils/track.ts`：`track(event, props)`，本地队列，每 10 条或 5 秒 flush
- 上报 `POST /api/v1/events/batch`（需 JWT，匿名事件 page_view 允许无 JWT 但带匿名 id）
- 离线缓存到 `uni.setStorageSync`，下次启动补报

### 后端

- 表 `events{ id, user_id, anon_id, name, props_json, ts, ip, ua }`
- `service/event`：批量 insert，按日分表或按月分区（MVP 单表 + 索引 `(user_id, ts)`）
- 简单聚合 API：`/api/v1/admin/metrics?metric=&from=&to=`（MVP 仅内部用）

## 防刷

- `middleware/rate_limit.go`：基于 Redis token bucket，按 `user_id` 或 `IP`
- 关键接口限流：`/auth/sms/send`（已限）、`/pouch/special/generate`（10/min/user）、`/share/callback`（30/min/user）
- 接口签名：HMAC-SHA256，`sign=hex(hmac(secret, method+path+ts+body))`，`ts` 5 分钟有效
