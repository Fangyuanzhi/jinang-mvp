# Change: add-contact-management

## Why

联系人是节点锦囊生成的数据底座。PRD 强约束"双端禁止读取通讯录/好友列表，100% 手动录入"，因此需要一套低门槛、有引导、带价值反馈的联系人管理能力。

## What Changes

- 后端 `service/contact`、`handler/contact_handler`，CRUD + 批量导入。
- 字段：姓名、关系、生日（公历/农历）、纪念日、偏好标签、预算区间、提醒开关。
- 前端 `pages/contacts/edit.vue` 录入表单 + "快速添加 3 位重要的人"引导。
- 录入完成后即时触发该日期的专属锦囊生成（依赖 `add-calendar-nodes` 与 `add-special-pouch`，本 change 仅打事件）。
- 双端同步：所有 CRUD 走云端，游客态写本地、绑定时合并。

## Impact

- 受影响能力：contact（新建）；calendar-nodes（消费联系人生日）；pouch（消费联系人偏好）
- 风险：农历转换需要日历库（前端可用 `lunar-javascript`，后端可用 `github.com/Lofanmi/lunar` 或自维护）
- 合规红线：禁止任何形式自动读取通讯录；录入字段最小必要

## Non-goals

- 不实现联系人去重提醒（按 `(user_id, name, birthday)` 静默去重）
- 不实现联系人分组/标签管理（仅标签字段）
- 不实现联系人导入通讯录（合规禁止）
