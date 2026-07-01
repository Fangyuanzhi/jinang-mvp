<script setup lang="ts">
import { onLaunch, onShow } from '@dcloudio/uni-app'
import { useUserStore } from '@/stores/user'

const user = useUserStore()

onLaunch(() => {
  // If already logged in, refresh profile in the background.
  if (user.isLoggedIn) {
    user.fetchMe().catch(() => user.clear())
  }
})
onShow(() => {})
</script>

<template>
  <view class="app-root">
    <text>锦囊 MVP</text>
  </view>
</template>

<style lang="scss">
.app-root {
  font-family: -apple-system, BlinkMacSystemFont, 'PingFang SC', 'Helvetica Neue', sans-serif;
  color: #333;
}
</style>
