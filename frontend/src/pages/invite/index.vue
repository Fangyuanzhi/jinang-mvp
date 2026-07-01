<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { http, ApiError } from '@/utils/http'
import { useUserStore } from '@/stores/user'

const user = useUserStore()
const loading = ref(false)
const invitees = ref<any[]>([])
const inviteLink = ref('')
const copying = ref(false)

const stats = ref({
  total: 0,
  rewarded: 0,
  pending: 0
})

async function loadInvitees() {
  if (!user.isLoggedIn) return
  loading.value = true
  try {
    const r = await http.get<{ invitees: any[]; total: number }>('/share/invitees')
    invitees.value = r.invitees || []
    stats.value.total = r.total || 0
    stats.value.rewarded = invitees.value.filter(i => i.rewarded).length
    stats.value.pending = stats.value.total - stats.value.rewarded
  } catch (e) {
    console.error('load invitees failed', e)
  } finally {
    loading.value = false
  }
}

async function generateInviteLink() {
  if (!user.profile?.invite_code) return
  try {
    const r = await http.post<{ invite_link: string }>('/share/invite/link', {
      invite_code: user.profile.invite_code
    })
    inviteLink.value = r.invite_link
  } catch (e) {
    console.error('generate link failed', e)
  }
}

function copyInviteLink() {
  if (!inviteLink.value) return
  uni.setClipboardData({
    data: inviteLink.value,
    success: () => {
      uni.showToast({ title: '邀请链接已复制', icon: 'success' })
      copying.value = true
      setTimeout(() => copying.value = false, 2000)
    }
  })
}

function shareToWeChat() {
  // #ifdef MP-WEIXIN
  ;(uni as any).showShareMenu({
    withShareTicket: true,
    menus: ['shareAppMessage', 'shareTimeline']
  })
  // #endif
  // #ifdef H5
  copyInviteLink()
  // #endif
}

function goBack() {
  uni.navigateBack()
}

function maskPhone(phone: string): string {
  if (!phone || phone.length < 8) return phone
  return phone.substring(0, 3) + '****' + phone.substring(phone.length - 4)
}

onMounted(() => {
  loadInvitees()
  generateInviteLink()
})

onShow(() => {
  loadInvitees()
})

// #ifdef MP-WEIXIN
// Define share behavior
;(uni as any).onShareAppMessage(() => {
  // Report share callback
  http.post('/share/callback', {
    kind: 'invite',
    channel: 'mp',
    target_id: user.profile?.invite_code
  }).catch(() => {})
  
  return {
    title: '邀请你使用锦囊 - 遇事不决，拆个锦囊',
    path: `/pages/login/index?invite_code=${user.profile?.invite_code}`,
    imageUrl: '/static/logo.png'
  }
})

;(uni as any).onShareTimeline(() => {
  http.post('/share/callback', {
    kind: 'invite',
    channel: 'mp',
    target_id: user.profile?.invite_code
  }).catch(() => {})
  
  return {
    title: '邀请你使用锦囊 - 遇事不决，拆个锦囊',
    query: `invite_code=${user.profile?.invite_code}`,
    imageUrl: '/static/logo.png'
  }
})
// #endif
</script>

<template>
  <view class="page">
    <!-- Header -->
    <view class="header">
      <view class="back-btn" @tap="goBack">
        <text class="back-icon">‹</text>
      </view>
      <text class="title">我的邀请</text>
      <view class="placeholder"></view>
    </view>

    <!-- Stats Card -->
    <view class="stats-card">
      <view class="stats-item">
        <text class="stats-num">{{ stats.total }}</text>
        <text class="stats-label">已邀请</text>
      </view>
      <view class="stats-divider"></view>
      <view class="stats-item">
        <text class="stats-num" style="color: #E6A23C;">{{ stats.rewarded }}</text>
        <text class="stats-label">已奖励</text>
      </view>
      <view class="stats-divider"></view>
      <view class="stats-item">
        <text class="stats-num" style="color: #07C160;">{{ stats.pending }}</text>
        <text class="stats-label">待完成</text>
      </view>
    </view>

    <!-- Invite Action -->
    <view class="invite-card">
      <text class="invite-title">邀请好友得奖励</text>
      <text class="invite-desc">每邀请1位好友，双方各获得 +2 专项锦囊生成配额</text>
      
      <view v-if="inviteLink" class="link-box">
        <text class="link-text">{{ inviteLink }}</text>
        <button class="copy-btn" :class="{ copied: copying }" @tap="copyInviteLink">
          {{ copying ? '已复制' : '复制' }}
        </button>
      </view>
      
      <button class="share-btn" @tap="shareToWeChat">
        <text class="share-icon">↗</text>
        <text>分享邀请</text>
      </button>
    </view>

    <!-- Rules -->
    <view class="rules-card">
      <text class="rules-title">奖励规则</text>
      <view class="rule-item">
        <text class="rule-num">1</text>
        <text class="rule-text">被邀请人通过你的链接注册并绑定手机号</text>
      </view>
      <view class="rule-item">
        <text class="rule-num">2</text>
        <text class="rule-text">双方各获得 +2 专项锦囊生成配额</text>
      </view>
      <view class="rule-item">
        <text class="rule-num">3</text>
        <text class="rule-text">每人每天最多邀请5位有效好友</text>
      </view>
    </view>

    <!-- Invitee List -->
    <view class="list-card">
      <text class="list-title">邀请记录</text>
      
      <view v-if="loading" class="loading">
        <text>加载中...</text>
      </view>
      
      <view v-else-if="invitees.length === 0" class="empty">
        <text class="empty-icon">📭</text>
        <text class="empty-text">暂无邀请记录</text>
        <text class="empty-hint">分享邀请链接，好友注册后双方都得奖励</text>
      </view>
      
      <view v-else class="invitee-list">
        <view v-for="item in invitees" :key="item.invitee_id" class="invitee-item">
          <view class="invitee-avatar">
            <text>{{ (item.nickname || 'U').charAt(0) }}</text>
          </view>
          <view class="invitee-info">
            <text class="invitee-name">{{ item.nickname || '锦囊用户' }}</text>
            <text v-if="item.phone_masked" class="invitee-phone">{{ item.phone_masked }}</text>
            <text class="invitee-time">{{ new Date(item.invited_at).toLocaleDateString() }}</text>
          </view>
          <view class="invitee-status" :class="{ rewarded: item.rewarded }">
            <text>{{ item.rewarded ? '已奖励' : '待完成' }}</text>
          </view>
        </view>
      </view>
    </view>
  </view>
</template>

<style lang="scss" scoped>
.page {
  min-height: 100vh;
  background: #f8f9fa;
  padding-bottom: 48rpx;
}

.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 48rpx 32rpx 24rpx;
  background: #fff;
}

.back-btn {
  width: 64rpx;
  height: 64rpx;
  display: flex;
  align-items: center;
  justify-content: center;
}

.back-icon {
  font-size: 48rpx;
  color: #333;
}

.title {
  font-size: 36rpx;
  font-weight: 600;
}

.placeholder {
  width: 64rpx;
}

.stats-card {
  display: flex;
  align-items: center;
  justify-content: space-around;
  background: #fff;
  margin: 24rpx 32rpx;
  padding: 48rpx 32rpx;
  border-radius: 24rpx;
}

.stats-item {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.stats-num {
  font-size: 56rpx;
  font-weight: 700;
  color: #333;
}

.stats-label {
  font-size: 26rpx;
  color: #888;
  margin-top: 12rpx;
}

.stats-divider {
  width: 2rpx;
  height: 80rpx;
  background: #eee;
}

.invite-card {
  background: linear-gradient(135deg, #E6A23C 0%, #ffd89b 100%);
  margin: 24rpx 32rpx;
  padding: 48rpx 40rpx;
  border-radius: 24rpx;
  color: #fff;
}

.invite-title {
  display: block;
  font-size: 36rpx;
  font-weight: 600;
  margin-bottom: 16rpx;
}

.invite-desc {
  display: block;
  font-size: 26rpx;
  opacity: 0.9;
  margin-bottom: 32rpx;
}

.link-box {
  display: flex;
  align-items: center;
  background: rgba(255, 255, 255, 0.2);
  border-radius: 16rpx;
  padding: 16rpx 24rpx;
  margin-bottom: 32rpx;
}

.link-text {
  flex: 1;
  font-size: 24rpx;
  opacity: 0.8;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.copy-btn {
  padding: 12rpx 24rpx;
  background: #fff;
  color: #E6A23C;
  border-radius: 12rpx;
  font-size: 24rpx;
  margin-left: 16rpx;
}

.copy-btn.copied {
  background: #07C160;
  color: #fff;
}

.share-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12rpx;
  width: 100%;
  height: 88rpx;
  background: #fff;
  color: #E6A23C;
  border-radius: 16rpx;
  font-size: 30rpx;
  font-weight: 600;
}

.share-icon {
  font-size: 32rpx;
}

.rules-card {
  background: #fff;
  margin: 24rpx 32rpx;
  padding: 40rpx;
  border-radius: 24rpx;
}

.rules-title {
  display: block;
  font-size: 32rpx;
  font-weight: 600;
  margin-bottom: 32rpx;
}

.rule-item {
  display: flex;
  align-items: flex-start;
  gap: 20rpx;
  margin-bottom: 24rpx;
}

.rule-item:last-child {
  margin-bottom: 0;
}

.rule-num {
  width: 40rpx;
  height: 40rpx;
  line-height: 40rpx;
  text-align: center;
  background: #FFF8E7;
  color: #E6A23C;
  border-radius: 50%;
  font-size: 24rpx;
  font-weight: 600;
  flex-shrink: 0;
}

.rule-text {
  flex: 1;
  font-size: 28rpx;
  color: #555;
  line-height: 1.6;
  padding-top: 4rpx;
}

.list-card {
  background: #fff;
  margin: 24rpx 32rpx;
  padding: 40rpx;
  border-radius: 24rpx;
}

.list-title {
  display: block;
  font-size: 32rpx;
  font-weight: 600;
  margin-bottom: 32rpx;
}

.loading,
.empty {
  text-align: center;
  padding: 64rpx 0;
}

.empty-icon {
  font-size: 64rpx;
  display: block;
  margin-bottom: 16rpx;
}

.empty-text {
  display: block;
  font-size: 30rpx;
  color: #666;
  margin-bottom: 12rpx;
}

.empty-hint {
  display: block;
  font-size: 26rpx;
  color: #999;
}

.invitee-list {
  display: flex;
  flex-direction: column;
  gap: 24rpx;
}

.invitee-item {
  display: flex;
  align-items: center;
  padding: 24rpx;
  background: #f8f9fa;
  border-radius: 16rpx;
}

.invitee-avatar {
  width: 80rpx;
  height: 80rpx;
  background: #E6A23C;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  font-size: 32rpx;
  font-weight: 600;
  margin-right: 24rpx;
  flex-shrink: 0;
}

.invitee-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 8rpx;
}

.invitee-name {
  font-size: 30rpx;
  color: #333;
  font-weight: 500;
}

.invitee-phone {
  font-size: 24rpx;
  color: #888;
}

.invitee-time {
  font-size: 22rpx;
  color: #bbb;
}

.invitee-status {
  padding: 12rpx 24rpx;
  background: #f5f5f5;
  border-radius: 12rpx;
  font-size: 24rpx;
  color: #888;
}

.invitee-status.rewarded {
  background: #e6f7ff;
  color: #07C160;
}
</style>
