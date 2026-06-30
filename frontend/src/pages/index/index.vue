<script setup lang="ts">
// Home — 锦囊袋 entry. TODO(home): stack cards, priority sort, refresh.
</script>

<template>
  <view class="page">
    <view class="hero">
      <text class="title">锦囊袋</text>
      <text class="sub">遇事不决，拆个锦囊</text>
    </view>
    <view class="empty">
      <text>暂无待拆锦囊，下拉刷新试试</text>
    </view>
  </view>
</template>

<style lang="scss" scoped>
.page { padding: 32rpx; }
.hero { padding: 48rpx 0; text-align: center; }
.title { font-size: 48rpx; font-weight: 700; }
.sub { display: block; margin-top: 12rpx; color: #888; }
.empty { margin-top: 96rpx; text-align: center; color: #bbb; }
</style>
