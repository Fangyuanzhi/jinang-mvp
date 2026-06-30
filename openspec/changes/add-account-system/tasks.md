# Tasks: add-account-system

- [ ] 1.1 (backend) 定义 `model.User` 与 `service/auth` 接口
- [ ] 1.2 (backend) 实现微信小程序 `jscode2session` 客户端
- [ ] 1.3 (backend) 实现微信开放平台 OAuth2 客户端（H5 扫码）
- [ ] 1.4 (backend) 实现短信验证码服务（Redis 存储 + 限流）
- [ ] 1.5 (backend) 实现阿里云/腾讯云短信适配器（接口隔离）
- [ ] 1.6 (backend) 实现 JWT 签发/校验 + 中间件
- [ ] 1.7 (backend) 实现 `/auth/wx/mp/login`、`/auth/wx/h5/qrcode`、`/auth/wx/h5/callback`
- [ ] 1.8 (backend) 实现 `/auth/sms/send`、`/auth/sms/login`、`/auth/password/login`
- [ ] 1.9 (backend) 实现 `/auth/bind/phone`、`/auth/bind/wechat`、`/auth/logout`、`/auth/me`
- [ ] 1.10 (backend) 注册路由到 `router.Register`，加 JWT 保护组
- [ ] 1.11 (backend) 单测：JWT、验证码限流、绑定去重
- [ ] 2.1 (frontend) `pages/login/index.vue`：小程序 wx.login + 调用 `/auth/wx/mp/login`
- [ ] 2.2 (frontend) H5 登录页：手机号验证码 + 微信扫码（条件编译）
- [ ] 2.3 (frontend) `stores/user.ts` 完整实现 setToken/clear/profile 持久化
- [ ] 2.4 (frontend) 隐私政策弹窗组件（首次启动）
- [ ] 2.5 (frontend) 绑定手机号引导弹窗（接触核心功能前触发）
- [ ] 2.6 (frontend) 游客本地数据合并：绑定成功后批量上传 contact/node
- [ ] 3.1 (both) 联调：双端登录 → 同一手机号 → 数据互通
