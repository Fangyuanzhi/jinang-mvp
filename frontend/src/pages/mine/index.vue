<script setup lang="ts">
import { ref } from 'vue'
import { useUserStore } from '@/stores/user'
import { http, ApiError } from '@/utils/http'
import BindPhonePopup from '@/components/BindPhonePopup.vue'
import type { UserProfile } from '@/stores/user'

const user = useUserStore()
const showBind = ref(false)

function goLogin() {
  uni.navigateTo({ url: '/pages/login/index' })
}

function goContacts() {
  uni.navigateTo({ url: '/pages/contacts/index' })
}

function goInvite() {
  uni.navigateTo({ url: '/pages/invite/index' })
}

async function logout() {
  try {
    await http.post('/auth/logout', {})
  } catch {
    // ignore network errors on logout
  }
  user.clear()
  uni.reLaunch({ url: '/pages/login/index' })
}

function onBound(p: UserProfile) {
  showBind.value = false
  uni.showToast({ title: '已绑定', icon: 'success' })
}
</script>

<template>
  <view class="page">
    <!-- Not logged in -->
    <view v-if="!user.isLoggedIn" class="card">
      <text>未登录</text>
      <button class="primary" @tap="goLogin">去登录</button>
      <button class="ghost" @tap="goContacts">先添加联系人（绑定后同步）</button>
    </view>

    <!-- Logged in -->
    <view v-else class="card">
      <view class="row"><text>昵称</text><text>{{ user.profile?.nickname || '锦囊用户' }}</text></view>
      <view class="row"><text>手机号</text><text>{{ user.profile?.phone || '未绑定' }}</text></view>
      <view class="row"><text>微信</text><text>{{ user.profile?.wx_bound ? '已绑定' : '未绑定' }}</text></view>
      <view class="row"><text>邀请码</text><text>{{ user.profile?.invite_code }}</text></view>
      <view class="row"><text>专项配额</text><text>{{ user.profile?.free_quota }}</text></view>

      <button class="ghost" @tap="goContacts">联系人管理</button>
      <button class="ghost" @tap="goInvite">邀请好友得奖励</button>
      <button v-if="!user.isPhoneBound" class="primary" @tap="showBind = true">绑定手机号</button>
      <button class="ghost" @tap="logout">退出登录</button>
    </view>

    <BindPhonePopup v-if="showBind" @bound="onBound" @cancel="showBind = false" />
  </view>
</template>

<style lang="scss" scoped>
.page { padding: 32rpx; }
.card { background: #fff; border-radius: 16rpx; padding: 32rpx; }
.row { display: flex; justify-content: space-between; padding: 24rpx 0; border-bottom: 1px solid #f0f0f0; }
.primary { width: 100%; margin-top: 32rpx; height: 88rpx; line-height: 88rpx; background: #E6A23C; color: #fff; border-radius: 12rpx; }
.ghost { width: 100%; margin-top: 24rpx; height: 88rpx; line-height: 88rpx; background: #f5f5f5; color: #666; border-radius: 12rpx; }
</style>
