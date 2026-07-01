# Design: add-special-pouch

## API

| Method | Path |
|---|---|
| GET  | `/api/v1/pouch/special/scenes` | 列出场景及参数 schema |
| POST | `/api/v1/pouch/special/generate` | 生成（消耗 1 配额） |
| POST | `/api/v1/pouch/special/quota/ad` | 小程序：广告回调，奖励 1 次 |
| GET  | `/api/v1/pouch/special/quota` | 查询剩余配额与获取明细 |

## 场景参数 schema

```json
{
  "scene": "gift",
  "params": {
    "budget_min": 200,
    "budget_max": 500,
    "recipient_relation": "parent",
    "occasion": "mid_autumn",
    "preferences": ["health","food"]
  }
}
```

## 生成流程

1. 参数 schema 校验（每个 scene 定义必填项）
2. 配额检查（`SELECT ... FOR UPDATE`）
3. 模板匹配：scene + tags → 候选模板集 → 按预算区间过滤
4. 组装：从候选集挑 3 套方案 + 配套贴士 + 彩蛋
5. （可选）调用 AI 润色：把组装结果送 LLM 改写，标注"仅供参考"
6. 写 `pouch{kind:"special", rarity:稀有度, content_json}`，扣 `free_quota`，提交事务
7. 返回完整内容（无需"拆"动画？PRD 规定专项锦囊也走拆箱流程以保持仪式感）

## 配额奖励

- 看广告：小程序端 `wx.createRewardedVideoAd`，回调带 `ad_unit_id` 与 `trans_id`，服务端校验 trans_id 唯一性后 +1
- 分享解锁：依赖 share-referral 回调 +1
- 邀请奖励：被邀请人首登，双方各 +2

## 性能

- 生成响应 ≤ 5 秒（PRD 要求）
- AI 润色超时 3 秒降级到纯模板
