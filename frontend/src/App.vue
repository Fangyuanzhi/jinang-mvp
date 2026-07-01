<script setup lang="ts">
import { onLaunch, onShow } from '@dcloudio/uni-app'
import { useUserStore } from '@/stores/user'
import PrivacyPopup from '@/components/PrivacyPopup.vue'

const user = useUserStore()

onLaunch(() => {
  // Privacy gate is rendered below; no network calls happen before agreement.
  // If already logged in, refresh profile in the background.
  if (user.isLoggedIn) {
    user.fetchMe().catch(() => user.clear())
  }
})
onShow(() => {})
</script>

<template>
  <view class="app-root">
    <PrivacyPopup />
  </view>
</template>

<style lang="scss">
.app-root {
  font-family: -apple-system, BlinkMacSystemFont, 'PingFang SC', 'Helvetica Neue', sans-serif;
  color: #333;
}
</style>
