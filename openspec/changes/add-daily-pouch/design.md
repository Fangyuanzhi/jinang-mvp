# Design: add-daily-pouch

## API

| Method | Path |
|---|---|
| GET  | `/api/v1/pouch/daily` | 获取当日日常锦囊（pending 状态） |
| POST | `/api/v1/pouch/:id/open` | 拆开（pending→opened） |
| POST | `/api/v1/pouch/:id/reopen` | 重复查看，需 share_token |
| POST | `/api/v1/pouch/:id/share-token` | 生成解锁 token（仅当已 open 过） |

## 内容池

- 表 `pouch_templates{ id, kind, rarity, title, content_json, tags, valid_from, valid_to }`
- 模板 `content_json` 结构：`{core:[], tips:[], egg:{}}`
- 每日 0:05 cron：遍历偏好标签 → 从模板池按标签 + 当日未用 过滤 → 随机选 1 → 写入 `pouch` 表

## 限制规则

- `pouch.status`：`pending` → `opened` →（次日）`archived`
- `opened` 之后想再"拆"（看动画）需要 `share_token`
- `share_token`：服务端校验该用户当日分享过（依赖 share-referral 的回调）后下发，TTL 到当日 24:00

## 性能

- cron 遍历所有用户可能慢，按 `user_id % 16` 分批，单批 ≤ 1000
- 模板池缓存到 Redis（key: `tpl:daily`，TTL 10 min）
