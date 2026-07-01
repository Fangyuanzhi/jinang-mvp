# Change: add-account-system

## Why

双端账号体系是 MVP 基石：小程序微信登录 + H5 手机号登录 + 双端绑定后数据互通。没有它，所有个性化功能（联系人、锦囊历史、权益）都无法承载。

## What Changes

- 后端新增 `internal/service/auth`、`internal/handler/auth_handler`、`internal/middleware/jwt`。
- 接入微信小程序 `jscode2session` 拿 OpenID；接入微信开放平台 `oauth2` 用于 H5 扫码登录（资质未到位时降级为"小程序内引导跳转"）。
- 接入短信验证码（阿里云/腾讯云），Redis 存验证码并做发送间隔与 IP/手机号限流。
- 用户表 `users` 同时持有 `phone`、`wx_open_id`、`wx_union_id`；任一登录路径都签发同一 JWT。
- 注册时自动发放 `free_quota`（专项锦囊配额，默认 3）并生成 `invite_code`。
- 双端绑定流程：小程序首次拉联系人/专项锦囊前引导绑定手机号；绑定后游客本地数据合并到云端（"以云端为基线，本地仅追加非冲突项"策略）。

## Impact

- 受影响能力：account（新建）；后续所有能力都依赖此账号
- 风险：H5 微信扫码需开放平台资质；短信审核有滞后
- 合规红线：首次启动隐私弹窗；手机号验证码需用户主动触发；不得静默获取手机号

## Non-goals

- 不实现会员体系/付费（MVP 仅留 `free_quota`）
- 不实现 OAuth 第三方（除微信外）
- 不实现多设备会话管理（同一账号多端登录互不踢出）
