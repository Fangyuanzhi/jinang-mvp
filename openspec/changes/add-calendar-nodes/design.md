# Design: add-calendar-nodes

## API

| Method | Path |
|---|---|
| GET    | `/api/v1/nodes?start=YYYY-MM-DD&end=YYYY-MM-DD&view=month\|week` |
| GET    | `/api/v1/nodes/types` |
| POST   | `/api/v1/nodes` |
| PUT    | `/api/v1/nodes/:id` |
| DELETE | `/api/v1/nodes/:id` |

## 模型

`CalendarNode{ user_id(0=system), type(holiday|solar_term|finance|birthday|custom), title, node_date(YYYY-MM-DD), lunar, lead_days }`

## 系统内置数据

- `cmd/migrate` 后追加 `seed.go`，写入当年节假日/节气/财经事件日（来源：国务院节假日公告 + 公历节气表 + 公开财经日历）
- 系统节点 `user_id=0`，所有用户可见
- 节气按公历日期存储，不计算精确时刻

## 查询

- `view=month`：返回 `[start, end]` 区间内所有节点（系统 + 用户）
- `view=week`：同上但区间为 7 天
- 支持按 `type` 过滤

## 财经合规

- 财经节点 `title` 限定为"事件名 + 时间"，例如"美联储议息会议（北京时间次日 02:00）"
- 不附加任何涨跌、买卖、品种描述
