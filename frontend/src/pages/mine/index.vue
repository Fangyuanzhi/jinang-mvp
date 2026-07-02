<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useUserStore } from '@/stores/user'
import { http, ApiError } from '@/utils/http'
import BindPhonePopup from '@/components/BindPhonePopup.vue'
import type { UserProfile } from '@/stores/user'

const user = useUserStore()
const showBind = ref(false)
const showLogoutConfirm = ref(false)

// User stats
const stats = ref({
  contacts: 0,
  pouches: 0,
  nodes: 0
})

function goLogin() {
  uni.navigateTo({ url: '/pages/login/index' })
}

function goContacts() {
  uni.navigateTo({ url: '/pages/contacts/index' })
}

function goInvite() {
  uni.navigateTo({ url: '/pages/invite/index' })
}

function goCalendar() {
  uni.switchTab({ url: '/pages/calendar/index' })
}

function goPouchHistory() {
  uni.navigateTo({ url: '/pages/mine/pouch-history' })
}

function goPreferences() {
  uni.navigateTo({ url: '/pages/mine/preferences' })
}

function goAccount() {
  uni.navigateTo({ url: '/pages/mine/account' })
}

function goPrivacy() {
  uni.navigateTo({ url: '/pages/mine/privacy' })
}

function goHelp() {
  uni.navigateTo({ url: '/pages/mine/help' })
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

function confirmLogout() {
  showLogoutConfirm.value = true
}

function cancelLogout() {
  showLogoutConfirm.value = false
}

function onBound(p: UserProfile) {
  showBind.value = false
  uni.showToast({ title: '已绑定', icon: 'success' })
}

async function loadStats() {
  if (!user.isLoggedIn) return
  // These would be real API calls in production
  // For now, just placeholders
}

onMounted(() => {
  loadStats()
})
</script>

<template>
  <view class="page">
    <!-- Header Profile -->
    <view class="profile-header">
      <view class="avatar-section">
        <view class="avatar">
          <text class="avatar-text">{{ (user.profile?.nickname || 'U').charAt(0) }}</text>
        </view>
        <view class="user-info">
          <text class="nickname">{{ user.profile?.nickname || '锦囊用户' }}</text>
          <text class="user-id">ID: {{ user.profile?.id || '-' }}</text>
        </view>
      </view>
      <view class="quota-badge" v-if="user.isLoggedIn">
        <text class="quota-num">{{ user.profile?.free_quota || 0 }}</text>
        <text class="quota-label">专项配额</text>
      </view>
    </view>

    <!-- Stats Row -->
    <view class="stats-row" v-if="user.isLoggedIn">
      <view class="stat-item">
        <text class="stat-num">{{ stats.contacts }}</text>
        <text class="stat-label">联系人</text>
      </view>
      <view class="stat-divider"></view>
      <view class="stat-item">
        <text class="stat-num">{{ stats.pouches }}</text>
        <text class="stat-label">锦囊</text>
      </view>
      <view class="stat-divider"></view>
      <view class="stat-item">
        <text class="stat-num">{{ stats.nodes }}</text>
        <text class="stat-label">节点</text>
      </view>
    </view>

    <!-- Main Menu -->
    <view class="menu-card" v-if="user.isLoggedIn">
      <text class="menu-title">我的功能</text>
      
      <view class="menu-list">
        <view class="menu-item" @tap="goPouchHistory">
          <text class="menu-icon">📦</text>
          <text class="menu-text">锦囊历史</text>
          <text class="menu-arrow">›</text>
        </view>
        
        <view class="menu-item" @tap="goContacts">
          <text class="menu-icon">👥</text>
          <text class="menu-text">联系人管理</text>
          <text class="menu-arrow">›</text>
        </view>
        
        <view class="menu-item" @tap="goCalendar">
          <text class="menu-icon">📅</text>
          <text class="menu-text">日历节点</text>
          <text class="menu-arrow">›</text>
        </view>
        
        <view class="menu-item" @tap="goInvite">
          <text class="menu-icon">🎁</text>
          <text class="menu-text">邀请好友</text>
          <text class="menu-arrow">›</text>
        </view>
      </view>
    </view>

    <!-- Settings Menu -->
    <view class="menu-card" v-if="user.isLoggedIn">
      <text class="menu-title">设置</text>
      
      <view class="menu-list">
        <view class="menu-item" @tap="goPreferences">
          <text class="menu-icon">⚙️</text>
          <text class="menu-text">偏好设置</text>
          <text class="menu-arrow">›</text>
        </view>
        
        <view class="menu-item" @tap="goAccount">
          <text class="menu-icon">🔐</text>
          <text class="menu-text">账号与安全</text>
          <text class="menu-arrow">›</text>
        </view>
        
        <view class="menu-item" @tap="goPrivacy">
          <text class="menu-icon">🛡️</text>
          <text class="menu-text">隐私管理</text>
          <text class="menu-arrow">›</text>
        </view>
        
        <view class="menu-item" @tap="goHelp">
          <text class="menu-icon">❓</text>
          <text class="menu-text">帮助与反馈</text>
          <text class="menu-arrow">›</text>
        </view>
      </view>
    </view>

    <!-- Not logged in -->
    <view v-if="!user.isLoggedIn" class="login-card">
      <view class="guest-avatar">
        <text class="guest-icon">👤</text>
      </view>
      <text class="guest-text">登录后体验完整功能</text>
      <button class="login-btn" @tap="goLogin">立即登录</button>
    </view>

    <!-- Logout Button -->
    <view v-if="user.isLoggedIn" class="logout-section">
      <button class="logout-btn" @tap="confirmLogout">退出登录</button>
    </view>

    <!-- Version -->
    <view class="version">锦囊 MVP v1.0</view>

    <BindPhonePopup v-if="showBind" @bound="onBound" @cancel="showBind = false" />

    <!-- Logout Confirm Modal -->
    <view v-if="showLogoutConfirm" class="modal-overlay" @tap="cancelLogout">
      <view class="modal" @tap.stop>
        <view class="modal-header">
          <text class="modal-title">确认退出登录？</text>
        </view>
        <view class="modal-body">
          <text class="modal-text">退出后需要重新登录</text>
        </view>
        <view class="modal-actions">
          <button class="modal-btn cancel" @tap="cancelLogout">取消</button>
          <button class="modal-btn confirm" @tap="logout">确认退出</button>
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

.profile-header {
  background: linear-gradient(135deg, #E6A23C 0%, #ffd89b 100%);
  padding: 64rpx 48rpx 96rpx;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.avatar-section {
  display: flex;
  align-items: center;
  gap: 24rpx;
}

.avatar {
  width: 120rpx;
  height: 120rpx;
  background: #fff;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 4rpx 20rpx rgba(0, 0, 0, 0.1);
}

.avatar-text {
  font-size: 48rpx;
  font-weight: 600;
  color: #E6A23C;
}

.user-info {
  display: flex;
  flex-direction: column;
  gap: 8rpx;
}

.nickname {
  font-size: 40rpx;
  font-weight: 600;
  color: #fff;
}

.user-id {
  font-size: 24rpx;
  color: rgba(255, 255, 255, 0.8);
}

.quota-badge {
  background: rgba(255, 255, 255, 0.2);
  border-radius: 24rpx;
  padding: 16rpx 32rpx;
  text-align: center;
  backdrop-filter: blur(10rpx);
}

.quota-num {
  display: block;
  font-size: 48rpx;
  font-weight: 700;
  color: #fff;
}

.quota-label {
  display: block;
  font-size: 24rpx;
  color: rgba(255, 255, 255, 0.9);
  margin-top: 4rpx;
}

.stats-row {
  display: flex;
  align-items: center;
  justify-content: space-around;
  background: #fff;
  margin: -48rpx 32rpx 0;
  padding: 32rpx 0;
  border-radius: 24rpx;
  box-shadow: 0 4rpx 20rpx rgba(0, 0, 0, 0.05);
  position: relative;
  z-index: 1;
}

.stat-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  flex: 1;
}

.stat-num {
  font-size: 40rpx;
  font-weight: 600;
  color: #333;
}

.stat-label {
  font-size: 26rpx;
  color: #888;
  margin-top: 8rpx;
}

.stat-divider {
  width: 2rpx;
  height: 64rpx;
  background: #eee;
}

.menu-card {
  background: #fff;
  margin: 32rpx;
  padding: 32rpx;
  border-radius: 24rpx;
}

.menu-title {
  display: block;
  font-size: 32rpx;
  font-weight: 600;
  color: #333;
  margin-bottom: 24rpx;
}

.menu-list {
  display: flex;
  flex-direction: column;
}

.menu-item {
  display: flex;
  align-items: center;
  padding: 24rpx 0;
  border-bottom: 1px solid #f5f5f5;
}

.menu-item:last-child {
  border-bottom: none;
}

.menu-icon {
  width: 56rpx;
  font-size: 40rpx;
  margin-right: 24rpx;
}

.menu-text {
  flex: 1;
  font-size: 30rpx;
  color: #333;
}

.menu-arrow {
  font-size: 40rpx;
  color: #ccc;
}

.login-card {
  background: #fff;
  margin: 32rpx;
  padding: 96rpx 48rpx;
  border-radius: 24rpx;
  text-align: center;
}

.guest-avatar {
  width: 160rpx;
  height: 160rpx;
  background: #f8f9fa;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0 auto 32rpx;
}

.guest-icon {
  font-size: 80rpx;
}

.guest-text {
  display: block;
  font-size: 30rpx;
  color: #666;
  margin-bottom: 48rpx;
}

.login-btn {
  width: 100%;
  height: 96rpx;
  line-height: 96rpx;
  background: #E6A23C;
  color: #fff;
  border-radius: 48rpx;
  font-size: 32rpx;
  font-weight: 600;
}

.logout-section {
  padding: 0 32rpx;
  margin-top: 32rpx;
}

.logout-btn {
  width: 100%;
  height: 96rpx;
  line-height: 96rpx;
  background: #fff;
  color: #e54d42;
  border-radius: 24rpx;
  font-size: 32rpx;
}

.version {
  text-align: center;
  font-size: 24rpx;
  color: #bbb;
  margin-top: 48rpx;
}

.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal {
  width: 80%;
  max-width: 560rpx;
  background: #fff;
  border-radius: 24rpx;
  overflow: hidden;
}

.modal-header {
  padding: 48rpx 48rpx 24rpx;
  text-align: center;
}

.modal-title {
  font-size: 36rpx;
  font-weight: 600;
  color: #333;
}

.modal-body {
  padding: 0 48rpx 48rpx;
  text-align: center;
}

.modal-text {
  font-size: 30rpx;
  color: #666;
}

.modal-actions {
  display: flex;
  border-top: 1px solid #f0f0f0;
}

.modal-btn {
  flex: 1;
  height: 100rpx;
  line-height: 100rpx;
  font-size: 32rpx;
  background: transparent;
  border: none;
}

.modal-btn.cancel {
  color: #666;
  border-right: 1px solid #f0f0f0;
}

.modal-btn.confirm {
  color: #e54d42;
  font-weight: 600;
}
</style>
