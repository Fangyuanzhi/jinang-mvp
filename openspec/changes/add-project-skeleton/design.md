# Design: add-project-skeleton

## 架构

```
Browser/微信小程序  ──HTTPS──▶  Gin Router  ──▶  Middleware  ──▶  Handler  ──▶  Service  ──▶  GORM/Redis
                                                                                │
                                                                                ▼
                                                                            MySQL / Redis
```

## 后端目录约定

- `cmd/<bin>/main.go`：仅做装配，不含业务
- `internal/handler`：HTTP 入参出参
- `internal/service`：业务逻辑
- `internal/model`：GORM 实体
- `internal/store`：连接管理
- `pkg/`：可复用工具

## 响应包络

```json
{ "code": 0, "msg": "ok", "data": {} }
```

- HTTP 状态码恒为 200（除 401/429/5xx），业务错误用 `code` 区分
- 401：未登录或 token 过期
- 429：限流
- 5xx：服务端异常

## 前端约定

- `src/utils/http.ts` 统一封装 `uni.request`，自动注入 `Authorization`
- 环境变量：`VITE_API_BASE`，H5 走 vite proxy，小程序走真实域名
- 页面注册集中在 `pages.json`，TabBar 3 项（首页 / 日历 / 我的）
- 双端差异用 `#ifdef MP-WEIXIN / H5` 条件编译

## 数据库

- 默认 UTF8MB4，`parseTime=True`
- 所有表共享 `BaseModel{ID, CreatedAt, UpdatedAt}`
- 软删除按需在各表加 `DeletedAt gorm.DeletedAt`，本骨架不强制

## 启动时序

1. 读 `configs/config.yaml`
2. 初始化 zap
3. 连 MySQL / Redis
4. 注册中间件 + 路由
5. `ListenAndServe`，监听 SIGINT/SIGTERM 优雅退出
