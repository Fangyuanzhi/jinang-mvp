<script setup lang="ts">
import { onLaunch, onShow } from '@dcloudio/uni-app'

onLaunch(() => {
  // TODO(app): show privacy popup on first launch; init analytics.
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
