<script setup lang="ts">
import { ref } from 'vue'

const emit = defineEmits<{ (e: 'agree'): void; (e: 'decline'): void }>()

const AGREED_KEY = 'privacy_agreed'
// Show only when no prior agreement is recorded.
const visible = ref(!uni.getStorageSync(AGREED_KEY))

function agree() {
  uni.setStorageSync(AGREED_KEY, 1)
  visible.value = false
  emit('agree')
}

function decline() {
  visible.value = false
  emit('decline')
  // Per spec: no network calls; return to home screen.
  uni.switchTab({ url: '/pages/index/index' })
}
</script>

<template>
  <view v-if="visible" class="mask">
    <view class="sheet">
      <text class="title">隐私政策</text>
      <view class="body">
        <text>锦囊遵循「最小必要 + 用户主动」原则，不读取通讯录、好友列表或后台行为。</text>
        <text>首次使用需同意隐私政策后才能使用登录、联系人与锦囊功能。</text>
      </view>
      <view class="actions">
        <button class="ghost" @tap="decline">拒绝并退出</button>
        <button class="primary" @tap="agree">同意并继续</button>
      </view>
    </view>
  </view>
</template>

<style lang="scss" scoped>
.mask { position: fixed; inset: 0; background: rgba(0,0,0,0.5); display: flex; align-items: center; justify-content: center; z-index: 999; }
.sheet { width: 600rpx; background: #fff; border-radius: 16rpx; padding: 40rpx; }
.title { display: block; font-size: 36rpx; font-weight: 700; text-align: center; margin-bottom: 24rpx; }
.body { display: flex; flex-direction: column; gap: 16rpx; color: #555; font-size: 28rpx; line-height: 1.6; }
.actions { display: flex; gap: 24rpx; margin-top: 40rpx; }
.actions button { flex: 1; height: 80rpx; line-height: 80rpx; border-radius: 12rpx; font-size: 28rpx; }
.primary { background: #E6A23C; color: #fff; }
.ghost { background: #f5f5f5; color: #666; }
</style>
