# Design: add-unboxing-interaction

## 组件树

```
<Unbox :pouch="...">
  ├─ <UnboxStage>       全屏锦囊 + 绳结
  ├─ <ScrollExpand>     卷轴展开
  ├─ <ContentReveal>    逐行呈现
  │   ├─ <PouchHeader>  标题 + 稀有度
  │   ├─ <CoreList>     核心方案
  │   ├─ <TipsList>     配套贴士
  │   ├─ <Egg>          彩蛋
  │   └─ <Actions>      收藏/分享/跳转
  └─ <SkipButton>
```

## 时序

1. 进入页面：拉 `/pouch/:id` 获取内容（不展示）
2. Stage 动画 800ms（绳结解开）
3. ScrollExpand 600ms（卷轴展开）
4. ContentReveal 逐行 100ms/行，最长 600ms
5. 总时长 1.5–2s，期间显示跳过按钮
6. 跳过：直接到 ContentReveal 完成态 + 调 `/pouch/:id/open`

## 性能

- 使用 CSS transform/opacity（GPU 合成）
- 低端机检测：`uni.getSystemInfoSync().benchmarkLevel < 5` 时关闭粒子
- 帧率监控：开发期用 `performance.now()` 测量，目标 ≥ 30fps

## 双端差异

- 小程序：`<canvas>` 绘制绳结/卷轴（type="2d"）
- H5：CSS 动画 + SVG 为主，PC 端点击事件兼容
