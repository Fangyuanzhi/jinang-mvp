# Design: add-contact-management

## API

| Method | Path |
|---|---|
| GET    | `/api/v1/contacts` |
| GET    | `/api/v1/contacts/:id` |
| POST   | `/api/v1/contacts` |
| PUT    | `/api/v1/contacts/:id` |
| DELETE | `/api/v1/contacts/:id` |
| POST   | `/api/v1/contacts/import` | 批量导入（绑定合并用） |
| PUT    | `/api/v1/contacts/:id/notify` | 切换提醒开关 |

## 模型

`Contact{ user_id, name, relation, birthday_type(solar|lunar), birthday(YYYY-MM-DD), anniversary, tags(csv), budget_min, budget_max, notify_enabled }`

## 农历处理

- 存储统一用公历 `YYYY-MM-DD`，`birthday_type` 仅记录原始输入
- 公历↔农历转换在服务端做，避免双端转换不一致
- 节点生成时按公历计算 `lead_days`

## 去重

- 唯一索引 `uniq(user_id, name, birthday)`（软删除需用 `deleted_at IS NULL` 条件）
- `import` 接口按该唯一键 `ON DUPLICATE` 合并

## 价值反馈

- 创建成功后异步事件 `contact.created` → 触发该生日的专属锦囊预生成（pending）
- 前端 toast："已为 {name} 解锁生日专属锦囊，到时间会提醒你拆"
