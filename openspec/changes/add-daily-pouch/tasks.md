# Tasks: add-daily-pouch

- [ ] 1.1 (backend) `model.Pouch` + `model.PouchTemplate`
- [ ] 1.2 (backend) `service/pouch/daily.go`：模板池查询 + 当日生成
- [ ] 1.3 (backend) cron 任务 `@daily 00:05`，分批生成
- [ ] 1.4 (backend) `pouch_handler`：daily / open / reopen / share-token
- [ ] 1.5 (backend) 旧锦囊归档 cron `@daily 00:00`
- [ ] 1.6 (backend) 内容池初始数据脚本（人工录入 ~30 条启动）
- [ ] 1.7 (backend) 单测：模板过滤、状态机、share_token TTL
- [ ] 2.1 (frontend) 首页"今日日常锦囊"卡片
- [ ] 2.2 (frontend) 接入拆箱动画（依赖 add-unboxing-interaction）
- [ ] 2.3 (frontend) 重复查看引导分享弹层
- [ ] 3.1 (both) 联调：跨日刷新、归档、重复解锁
