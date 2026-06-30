# Design: add-share-referral

## API

| Method | Path |
|---|---|
| POST | `/api/v1/share/pouch/:id/poster` | 生成海报，返回 OSS URL |
| POST | `/api/v1/share/invite/link` | 生成 H5 邀请链接 |
| POST | `/api/v1/share/callback` | 分享成功回调（小程序 onShareAppMessage） |
| GET  | `/api/v1/share/invitees` | 我的邀请记录 |
| POST | `/api/v1/share/duo/:id/join` | 双人锦囊对方加入 |

## 邀请关系

- 注册时携带 `invite_code`（query 或 body），写入 `users.invited_by`
- 被邀请人首登后异步事件 `user.invited`：双方各 +2 `free_quota`，写 `share_logs`

## 海报

- 小程序：`<canvas type="2d">` 绘制 → `canvas.toTempFilePath` → 上传 OSS → 返回 URL
- H5：`html2canvas` → base64 → 上传 OSS → 返回 URL
- 海报含：悬念文案 + 小程序码 / H5 二维码 + 锦囊稀有度

## 防刷

- 同 IP + 同设备 24h 内邀请最多 5 个有效（被邀请人需完成手机号绑定才计为有效）
- 邀请奖励发放幂等：`share_logs(target_id=invitee, kind=invite_reward)` 唯一

## 双人锦囊

- 限定节日由运营后台配置（节日 + 双人锦囊模板 id）
- A 分享给 B，B 加入后双方 +1，锦囊对双方可见
