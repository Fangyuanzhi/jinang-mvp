# Design: add-user-center

## API

| Method | Path |
|---|---|
| GET  | `/api/v1/user/profile` |
| PUT  | `/api/v1/user/profile` | 修改昵称/头像/偏好 |
| GET  | `/api/v1/user/pouches?kind=&status=&page=` | 锦囊历史 |
| POST | `/api/v1/user/pouches/:id/favorite` | 收藏/取消 |
| DELETE | `/api/v1/user/pouches/:id` | 删除历史记录 |
| GET  | `/api/v1/user/quota` | 配额与奖励明细 |
| GET  | `/api/v1/user/preferences` |
| PUT  | `/api/v1/user/preferences` |
| POST | `/api/v1/user/export` | 触发导出任务 |
| GET  | `/api/v1/user/export/status` |
| POST | `/api/v1/user/cancel-account` | 注销申请 |
| POST | `/api/v1/user/cancel-account/revoke` | 撤销注销 |

## 注销流程

1. 用户提交注销 → `users.status=9`（待注销），写 `cancel_request_at`
2. 7 天内可撤销
3. 7 天后 cron 物理删除：user + contacts + nodes + pouches + share_logs
4. 已结算的邀请奖励保留聚合统计（去标识化）

## 数据导出

- 任务表 `export_jobs{ user_id, status, oss_url, expires_at }`
- 异步 worker 生成 JSON（profile + contacts + nodes + pouches），上传 OSS
- 下载链接 7 天有效
