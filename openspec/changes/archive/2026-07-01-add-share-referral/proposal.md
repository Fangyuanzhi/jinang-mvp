# Change: add-share-referral

## Why

分享与裂变是小程序主阵地能力，也是专项锦囊解锁与配额奖励的核心来源。H5 提供链接/海报分享作为补充。

## What Changes

- 后端 `service/share`、`handler/share_handler`，记录分享事件 + 校验回调 + 发放奖励。
- 小程序：锦囊海报生成（canvas → 临时图片 → 转发）、好友/群转发、邀请奖励、双人锦囊。
- H5：海报生成（html2canvas 保存图片）、专属邀请链接、PC 端导出 PDF/图片。
- 邀请奖励：被邀请人首登，双方各 +2 配额。
- 双人锦囊：限定节日双方各 +1。

## Impact

- 受影响能力：share（新建）；pouch-special（消费奖励）；account（首登邀请关系）
- 风险：海报小程序 canvas 2d 在低端机慢，需限速；邀请作弊需防刷
- 合规红线：分享文案禁绝对化表述；不得诱导分享被微信拒

## Non-goals

- 不实现分销/多级邀请
- 不实现海报模板自定义（MVP 1 套通用模板）
- 不实现群发助手
