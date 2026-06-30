# Tasks: add-compliance-tracking

- [ ] 1.1 (backend) `users.privacy_agreed_at` 字段 + 同意接口
- [ ] 1.2 (backend) `pkg/sensitive` 敏感词加载与扫描
- [ ] 1.3 (backend) `service/content/audit.go` 内容审核 + 合规规则校验
- [ ] 1.4 (backend) `model.Event` + `service/event` 批量入库
- [ ] 1.5 (backend) `/events/batch` 端点（匿名允许）
- [ ] 1.6 (backend) `middleware/rate_limit.go`（Redis token bucket）
- [ ] 1.7 (backend) 接口签名中间件 `middleware/sign.go`
- [ ] 1.8 (backend) `/admin/metrics` 聚合接口（内部）
- [ ] 1.9 (backend) 单测：敏感词、限流、签名
- [ ] 2.1 (frontend) `components/PrivacyDialog.vue` + 同意记录
- [ ] 2.2 (frontend) `utils/permission.ts` 权限用途封装
- [ ] 2.3 (frontend) `utils/track.ts` 埋点 SDK + 离线缓存
- [ ] 2.4 (frontend) 关键事件埋点接入（按 PRD 8.2 清单）
- [ ] 3.1 (both) 联调：弹窗 → 同意 → 埋点上报 → 后端落库
