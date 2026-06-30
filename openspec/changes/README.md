# OpenSpec Changes 总览

锦囊 MVP 拆解为 10 个 change，按依赖顺序落地。每个 change 包含 `proposal.md` / `design.md` / `tasks.md` / `specs/<capability>/spec.md`。

| # | Change | Capability | 依赖 | 状态 |
|---|---|---|---|---|
| 01 | `add-project-skeleton` | project-skeleton | — | proposed |
| 02 | `add-account-system` | account | 01 | proposed |
| 03 | `add-contact-management` | contact | 02 | proposed |
| 04 | `add-calendar-nodes` | calendar-node | 02 | proposed |
| 05 | `add-daily-pouch` | pouch-daily | 02, 04 | proposed |
| 06 | `add-special-pouch` | pouch-special | 02 | proposed |
| 07 | `add-unboxing-interaction` | unboxing | 05, 06 | proposed |
| 08 | `add-share-referral` | share-referral | 02, 06 | proposed |
| 09 | `add-user-center` | user-center | 02, 03, 04, 05, 06 | proposed |
| 10 | `add-compliance-tracking` | compliance-tracking | 02 | proposed |

## 落地顺序

```
01 项目骨架
   └─▶ 02 账号体系
         ├─▶ 03 联系人 ──┐
         ├─▶ 04 节点日历 ┤
         │              ├─▶ 05 日常锦囊 ┐
         │              │              ├─▶ 07 拆箱交互
         │              │              │
         │              ├─▶ 06 专项锦囊 ┘
         │              │
         │              ├─▶ 08 分享裂变
         │              ├─▶ 09 个人中心
         │              └─▶ 10 合规与埋点
```

## 工作流（Cursor 中）

1. `/opsx:propose <name>` —— 创建新 change（已批量预置 10 个）
2. 切到 `change/<id>` 分支，按 `tasks.md` 实施
3. `/opsx:apply` —— 按 tasks 推进实施
4. `/opsx:archive` —— 实施完成后归档到 `openspec/changes/archive/`
5. PR 合回 `main`

## 校验

```bash
openspec validate --all        # 校验所有 change
openspec list                  # 列出 change
openspec change show <id>      # 查看 change 详情
```
