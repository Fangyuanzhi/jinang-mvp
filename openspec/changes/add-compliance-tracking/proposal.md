# Change: add-compliance-tracking

## Why

合规是产品红线，埋点是 MVP 考核指标的数据来源。需要把隐私合规（首次弹窗、权限说明、数据采集边界）与关键埋点（页面/行为/转化）统一落地。

## What Changes

- 隐私：首次启动隐私弹窗组件 + 同意记录 `privacy_agreed_at`；权限申请统一封装带用途说明。
- 内容审核：所有锦囊内容入库前过敏感词表 + "仅供参考"标注校验；财经/票务合规规则静态校验。
- 埋点 SDK：前端 `utils/track.ts`，事件批量上报；后端 `service/event` 落库 + 简单看板。
- 关键事件：page_view、pouch_click、pouch_open、favorite、share、contact_add、bind_phone、subscribe、special_generate、ad_watch、invite_success。
- 防爬/防刷：限流中间件（IP + 用户）、UA 黑名单、关键接口签名。

## Impact

- 受影响能力：compliance（新建）；tracking（新建）；所有 handler（限流中间件）
- 风险：埋点量大需异步上报 + 采样；敏感词表需持续维护
- 合规红线：本 change 即合规红线本身

## Non-goals

- 不实现 BI 大屏（导出 CSV 即可）
- 不实现 A/B 测试框架
- 不实现实时风控（MVP 仅静态规则 + 限流）
