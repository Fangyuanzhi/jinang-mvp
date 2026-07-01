<script setup lang="ts">
// "Quick add 3 important people" guide: suggests 父母 / 伴侣 / 挚友 slots.
// Tapping a slot opens the edit form prefilled with a relation hint.
const emit = defineEmits<{ (e: 'pick', relation: string): void }>()

const slots = [
  { relation: '父', hint: '爸爸' },
  { relation: '母', hint: '妈妈' },
  { relation: '伴侣', hint: '另一半' },
  { relation: '挚友', hint: '最懂你的朋友' },
]

function pick(s: { relation: string }) {
  emit('pick', s.relation)
}
</script>

<template>
  <view class="guide">
    <text class="title">快速添加 3 位重要的人</text>
    <text class="sub">为他们解锁生日专属锦囊，到时间提醒你拆</text>
    <view class="slots">
      <view v-for="s in slots" :key="s.relation" class="slot" @tap="pick(s)">
        <text class="rel">{{ s.relation }}</text>
        <text class="hint">{{ s.hint }}</text>
        <text class="add">+ 添加</text>
      </view>
    </view>
  </view>
</template>

<style lang="scss" scoped>
.guide { background: #FFF8E7; border-radius: 16rpx; padding: 32rpx; }
.title { display: block; font-size: 32rpx; font-weight: 700; }
.sub { display: block; color: #999; font-size: 24rpx; margin: 8rpx 0 24rpx; }
.slots { display: flex; flex-wrap: wrap; gap: 16rpx; }
.slot { width: calc(50% - 8rpx); background: #fff; border-radius: 12rpx; padding: 24rpx; box-sizing: border-box; }
.rel { font-size: 28rpx; font-weight: 600; }
.hint { display: block; color: #aaa; font-size: 22rpx; margin-top: 4rpx; }
.add { display: block; color: #E6A23C; font-size: 24rpx; margin-top: 12rpx; }
</style>
