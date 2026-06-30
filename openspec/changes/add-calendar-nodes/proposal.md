# Change: add-calendar-nodes

## Why

节点日历是产品的"时间轴底层"。系统内置节假日/节气/财经事件日，用户自定义生日/纪念日/出差等节点；节点驱动锦囊生成与提醒。

## What Changes

- 后端 `service/node`、`handler/node_handler`，节点 CRUD + 月/周视图查询。
- 系统内置节点：法定节假日、二十四节气、公开财经事件日（仅提醒，不预测）。
- 用户自定义节点：生日（来自 contact）、纪念日、考试、出差、出行计划，支持提前提醒天数。
- 前端 `pages/calendar/index.vue`：月视图默认 + 周视图切换，节点类型筛选，新增节点入口。
- 节点变更触发锦囊生成事件 `node.created` / `node.updated`。

## Impact

- 受影响能力：calendar-node（新建）；pouch（消费节点生成）；notification（消费节点提醒）
- 风险：节气/财经事件数据源需人工录入或对接公开数据，建议内置静态表
- 合规红线：财经节点仅公开事件提醒，禁止任何预测/买卖建议

## Non-goals

- 不实现日历与系统日历同步（V2.0）
- 不实现节气精确时刻计算（按日期即可）
- 不实现共享日历（多人协作）
