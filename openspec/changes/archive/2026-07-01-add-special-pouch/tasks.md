# Tasks: add-special-pouch

- [x] 1.1 (backend) 定义场景 schema（送礼/出行/凑单/备考/出差）
- [x] 1.2 (backend) `service/pouch/special.go` 生成逻辑 + 模板匹配
- [x] 1.3 (backend) 配额扣减原子操作（事务 + 行锁）
- [x] 1.4 (backend) AI 润色接口抽象（MVP 可空实现 + 3s 超时降级）
- [x] 1.5 (backend) `pouch_handler`：scenes / generate / quota / ad
- [x] 1.6 (backend) 内容模板初始数据（每场景 ≥ 10 条）
- [x] 1.7 (backend) 单测：schema 校验、配额并发扣减、降级
- [x] 2.1 (frontend) `pages/special/create.vue` 场景选择 + 参数表单
- [x] 2.2 (frontend) 生成结果展示 + 拆箱动画衔接
- [x] 2.3 (frontend) 配额耗尽弹层（广告 / 分享 / 邀请三选项）
- [x] 2.4 (frontend) 小程序激励广告接入 + 防刷（trans_id 上报）
- [x] 3.1 (both) 联调：生成 → 拆 → 配额扣减 → 解锁闭环
