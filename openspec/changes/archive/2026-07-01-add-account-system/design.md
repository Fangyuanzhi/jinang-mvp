# Design: add-account-system

## API 摘要

| Method | Path | 说明 |
|---|---|---|
| POST | `/api/v1/auth/wx/mp/login` | 小程序：code → OpenID → 签发 JWT |
| POST | `/api/v1/auth/wx/h5/qrcode` | H5：获取微信扫码登录 ticket/url |
| GET  | `/api/v1/auth/wx/h5/callback` | 微信开放平台 redirect |
| POST | `/api/v1/auth/sms/send` | 发送短信验证码（限流） |
| POST | `/api/v1/auth/sms/login` | 手机号 + 验证码登录/注册 |
| POST | `/api/v1/auth/password/login` | H5 手机号 + 密码登录（可选） |
| POST | `/api/v1/auth/bind/phone` | 小程序用户绑定手机号 |
| POST | `/api/v1/auth/bind/wechat` | H5 用户绑定微信 |
| POST | `/api/v1/auth/logout` | 退出（前端清 token；服务端记黑名单至过期） |
| GET  | `/api/v1/auth/me` | 当前用户信息 |

## 数据模型

`User{ id, phone(unique), wx_open_id(idx), wx_union_id(idx), nickname, avatar, password(bcrypt), status, free_quota, invite_code(unique), invited_by(idx) }`

## JWT

- Claims：`uid`、`phone`、`wx_open_id`、`exp`
- TTL：7 天（可配置）
- 中间件 `JWT()` 校验，失败 401
- 退出时把 `jti` 写入 Redis 黑名单至 TTL

## 短信验证码

- 6 位数字，TTL 5 分钟
- 同手机号 60 秒内只发 1 次
- 同 IP 24 小时 ≤ 10 条
- 验证成功即从 Redis 删除

## 微信小程序登录时序

```
mp: wx.login() → code
 ↓
POST /auth/wx/mp/login {code}
 ↓
server: jscode2session → openid/session_key
 ↓
find or create User{wx_open_id=openid}
 ↓
sign JWT → return {token, profile}
```

## 游客数据合并

- 小程序未绑定时，前端 `uni.setStorageSync` 存本地 contact/node
- 绑定手机号成功后，前端调 `POST /api/v1/contacts/import` 上传本地数据
- 服务端去重：按 `(user_id, name, birthday)` 唯一性合并，本地数据视为"待追加"
