# calendar-node Specification

## Purpose
TBD - created by archiving change add-calendar-nodes. Update Purpose after archive.
## Requirements
### Requirement: 系统节点共享

The system SHALL provide built-in nodes (legal holidays, solar terms, public finance events) visible to all users without per-user insertion.

#### Scenario: any user sees holidays

- GIVEN a user is authenticated
- WHEN the user queries `/nodes` for the month containing National Day
- THEN the response includes the National Day node with `user_id=0`

### Requirement: 用户自定义节点

The system SHALL allow a user to create custom nodes of type `birthday`, `anniversary`, `exam`, `business`, `travel`, or `custom` with a lead-days reminder setting.

#### Scenario: create travel node with lead 14

- GIVEN a user
- WHEN the user creates node `{type:"travel", title:"国庆出行", node_date:"2026-10-01", lead_days:14}`
- THEN the node is stored with `user_id=<user>`
- AND a reminder is scheduled 14 days before 2026-10-01

### Requirement: 财经节点中立

The system SHALL NOT attach any price movement, buy/sell, or instrument recommendation to finance nodes.

#### Scenario: finance node content

- GIVEN a finance node "美联储议息会议"
- WHEN the node is returned by the API
- THEN only the title and time are present
- AND no fields contain predictions or trading suggestions

