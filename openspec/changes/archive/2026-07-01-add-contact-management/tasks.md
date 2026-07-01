# Tasks: add-contact-management

- [x] 1.1 (backend) `model.Contact` 完善唯一索引
- [x] 1.2 (backend) `service/contact` CRUD + 批量导入（合并语义）
- [x] 1.3 (backend) 农历↔公历转换工具
- [x] 1.4 (backend) `contact_handler` 全部端点 + JWT 保护
- [x] 1.5 (backend) 发 `contact.created` 事件（可用 in-process channel，后期换 MQ）
- [x] 1.6 (backend) 单测：CRUD、去重合并、农历转换
- [x] 2.1 (frontend) `pages/contacts/edit.vue` 表单（必填校验 + 公历/农历切换）
- [x] 2.2 (frontend) 联系人列表页（在"我的"入口下）
- [x] 2.3 (frontend) "快速添加 3 位重要的人"引导组件
- [x] 2.4 (frontend) 录入成功 toast + 跳转该节点锦囊预览
- [x] 2.5 (frontend) 游客态本地存储 + 绑定后调 `/contacts/import`
- [x] 3.1 (both) 联调：双端增删改同步
