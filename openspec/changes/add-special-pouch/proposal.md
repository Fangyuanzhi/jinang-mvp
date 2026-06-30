# Change: add-special-pouch

## Why

专项锦囊是产品"真有用"的核心交付：用户主动选择场景 + 填写参数 → 系统生成可执行方案。配额机制（免费 3 + 分享/广告解锁）兼顾体验与拉新。

## What Changes

- 后端 `service/pouch/special.go`：场景模板（送礼/出行/凑单/备考/出差）+ 参数校验 + 生成。
- 生成模式：参数 → 模板匹配 → 内容片段组装 → （可选）AI 扩写润色 → 标准化输出。
- 配额管理：`users.free_quota`，扣减与奖励原子操作（DB 事务 + 行锁）。
- 前端 `pages/special/create.vue`：场景选择 → 参数表单 → 生成结果 → 配额耗尽引导。
- 配额耗尽路径：小程序看激励广告（依赖流量主资格，否则降级到分享）、H5 分享解锁、邀请奖励。

## Impact

- 受影响能力：pouch-special（新建）；account（消费 free_quota）；share-referral（解锁）
- 风险：AI 扩写需外部 API（建议留接口，MVP 先用纯模板）；激励广告需流量主资格
- 合规红线：所有推荐标注"仅供参考"，禁用"最优/必买"

## Non-goals

- 不接入真实电商比价/库存
- 不实现付费会员（预留 `free_quota` 字段与扣减接口即可）
- 不实现 AI 多轮对话生成
