<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { onPullDownRefresh } from '@dcloudio/uni-app'
import { http, ApiError } from '@/utils/http'
import { useUserStore } from '@/stores/user'

const user = useUserStore()
const dailyPouch = ref<any>(null)
const loading = ref(false)
const errorMsg = ref('')
const opening = ref(false)
const showShareModal = ref(false)
const shareToken = ref('')

interface PouchContent {
  core: string[]
  tips: string[]
  egg?: {
    type: string
    content: string
  }
}

interface Pouch {
  id: number
  title: string
  rarity: 'normal' | 'rare' | 'limited'
  status: 'pending' | 'opened' | 'archived'
  content?: PouchContent
  for_date: string
  opened_at?: string
}

async function loadDaily() {
  if (!user.isLoggedIn) return
  loading.value = true
  errorMsg.value = ''
  try {
    const r = await http.get<{ pouch: Pouch | null; today: string }>('/pouch/daily')
    dailyPouch.value = r.pouch
  } catch (e) {
    errorMsg.value = e instanceof ApiError ? e.message : '加载失败'
  } finally {
    loading.value = false
  }
}

async function openPouch() {
  if (!dailyPouch.value || dailyPouch.value.status !== 'pending') return
  opening.value = true
  try {
    const r = await http.post<{ pouch: Pouch }>(`/pouch/${dailyPouch.value.id}/open`, {})
    dailyPouch.value = r.pouch
    // Show unboxing animation would go here (依赖 07 add-unboxing-interaction)
    uni.showToast({ title: '拆开成功！', icon: 'success' })
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : '拆开失败', icon: 'none' })
  } finally {
    opening.value = false
  }
}

async function reopenPouch() {
  if (!dailyPouch.value || dailyPouch.value.status !== 'opened') return
  if (!shareToken.value) {
    showShareModal.value = true
    return
  }
  try {
    const r = await http.post<{ pouch: Pouch }>(`/pouch/${dailyPouch.value.id}/reopen`, {
      share_token: shareToken.value
    })
    dailyPouch.value = r.pouch
    shareToken.value = ''
    showShareModal.value = false
    uni.showToast({ title: '重新查看成功', icon: 'success' })
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : '查看失败', icon: 'none' })
  }
}

async function generateShareToken() {
  if (!dailyPouch.value) return
  try {
    const r = await http.post<{ share_token: string; share_url: string }>(
      `/pouch/${dailyPouch.value.id}/share-token`,
      {}
    )
    shareToken.value = r.share_token
    // Copy share URL to clipboard
    uni.setClipboardData({
      data: r.share_url,
      success: () => {
        uni.showToast({ title: '分享链接已复制', icon: 'success' })
      }
    })
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : '生成失败', icon: 'none' })
  }
}

function goLogin() {
  uni.navigateTo({ url: '/pages/login/index' })
}

function getRarityLabel(rarity: string): string {
  const labels: Record<string, string> = {
    normal: '普通',
    rare: '稀有',
    limited: '限定'
  }
  return labels[rarity] || rarity
}

function getRarityColor(rarity: string): string {
  const colors: Record<string, string> = {
    normal: '#999',
    rare: '#E6A23C',
    limited: '#e54d42'
  }
  return colors[rarity] || '#999'
}

onMounted(() => {
  loadDaily()
})

onPullDownRefresh(() => {
  loadDaily().finally(() => uni.stopPullDownRefresh())
})
</script>

<template>
  <view class="page">
    <view class="hero">
      <text class="title">锦囊袋</text>
      <text class="sub">遇事不决，拆个锦囊</text>
    </view>

    <!-- Daily Pouch Card -->
    <view v-if="user.isLoggedIn" class="daily-section">
      <view class="section-title">
        <text>今日锦囊</text>
        <text class="date">{{ new Date().toLocaleDateString() }}</text>
      </view>

      <!-- Loading -->
      <view v-if="loading" class="card loading">
        <text>加载中...</text>
      </view>

      <!-- No Daily -->
      <view v-else-if="!dailyPouch" class="card empty">
        <text class="empty-text">今日锦囊准备中</text>
        <text class="empty-sub">每日 0:05 自动刷新</text>
      </view>

      <!-- Pending Pouch -->
      <view v-else-if="dailyPouch.status === 'pending'" class="card pouch-card pending" @tap="openPouch">
        <view class="pouch-header">
          <text class="pouch-title">{{ dailyPouch.title }}</text>
          <text class="rarity-badge" :style="{ background: getRarityColor(dailyPouch.rarity) }">
            {{ getRarityLabel(dailyPouch.rarity) }}
          </text>
        </view>
        <view class="pouch-body">
          <view class="seal">
            <text class="seal-text">{{ opening ? '拆开中...' : '点击拆开' }}</text>
          </view>
        </view>
        <view class="pouch-footer">
          <text>有效期至今日 24:00</text>
        </view>
      </view>

      <!-- Opened Pouch -->
      <view v-else class="card pouch-card opened">
        <view class="pouch-header">
          <text class="pouch-title">{{ dailyPouch.title }}</text>
          <text class="rarity-badge" :style="{ background: getRarityColor(dailyPouch.rarity) }">
            {{ getRarityLabel(dailyPouch.rarity) }}
          </text>
        </view>

        <view v-if="dailyPouch.content" class="pouch-content">
          <view class="content-section">
            <text class="section-label">核心建议</text>
            <text v-for="(item, i) in dailyPouch.content.core" :key="i" class="content-item">• {{ item }}</text>
          </view>

          <view class="content-section">
            <text class="section-label">贴心提示</text>
            <text v-for="(item, i) in dailyPouch.content.tips" :key="i" class="content-item">• {{ item }}</text>
          </view>

          <view v-if="dailyPouch.content.egg" class="egg-section">
            <text class="egg-label">🎁 彩蛋</text>
            <text class="egg-content">{{ dailyPouch.content.egg.content }}</text>
          </view>
        </view>

        <view class="pouch-actions">
          <button class="btn-ghost" @tap="showShareModal = true">分享后可重复查看</button>
        </view>
      </view>
    </view>

    <!-- Not logged in -->
    <view v-else class="login-tip">
      <text>登录后查看今日锦囊</text>
      <button class="btn-primary" @tap="goLogin">去登录</button>
    </view>

    <!-- Other pouches placeholder -->
    <view v-if="user.isLoggedIn" class="other-section">
      <text class="section-title">待拆锦囊</text>
      <view class="card empty">
        <text class="empty-text">暂无其他锦囊</text>
        <text class="empty-sub">添加日历节点或生成专项锦囊</text>
      </view>
    </view>

    <text v-if="errorMsg" class="error">{{ errorMsg }}</text>

    <!-- Share Modal -->
    <view v-if="showShareModal" class="modal-overlay" @tap="showShareModal = false">
      <view class="modal" @tap.stop>
        <view class="modal-header">
          <text class="modal-title">分享解锁重复查看</text>
          <text class="close" @tap="showShareModal = false">×</text>
        </view>
        <view class="modal-body">
          <text class="modal-text">分享后可在今日内多次查看锦囊内容</text>
          <button class="btn-primary" @tap="generateShareToken">生成分享链接</button>
          <view v-if="shareToken" class="token-section">
            <text class="token-label">或输入已有的分享令牌：</text>
            <input v-model="shareToken" class="token-input" placeholder="输入 share_token" />
            <button class="btn-ghost" @tap="reopenPouch">确认查看</button>
          </view>
        </view>
      </view>
    </view>
  </view>
</template>

<style lang="scss" scoped>
.page {
  padding: 32rpx;
  min-height: 100vh;
  background: #f8f9fa;
}

.hero {
  padding: 48rpx 0;
  text-align: center;
}

.title {
  font-size: 48rpx;
  font-weight: 700;
}

.sub {
  display: block;
  margin-top: 12rpx;
  color: #888;
}

.daily-section,
.other-section {
  margin-top: 32rpx;
}

.section-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 24rpx;
  font-size: 32rpx;
  font-weight: 600;
}

.date {
  font-size: 24rpx;
  color: #999;
  font-weight: 400;
}

.card {
  background: #fff;
  border-radius: 20rpx;
  padding: 32rpx;
}

.loading,
.empty {
  text-align: center;
  color: #999;
}

.empty-text {
  font-size: 28rpx;
  color: #666;
}

.empty-sub {
  display: block;
  font-size: 24rpx;
  color: #bbb;
  margin-top: 12rpx;
}

.pouch-card {
  border: 2rpx solid transparent;
}

.pouch-card.pending {
  background: linear-gradient(135deg, #FFF8E7 0%, #fff 100%);
  border-color: #E6A23C;
}

.pouch-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 32rpx;
}

.pouch-title {
  font-size: 36rpx;
  font-weight: 600;
}

.rarity-badge {
  padding: 8rpx 20rpx;
  border-radius: 24rpx;
  font-size: 22rpx;
  color: #fff;
}

.pouch-body {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 200rpx;
}

.seal {
  width: 160rpx;
  height: 160rpx;
  border-radius: 50%;
  background: #E6A23C;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 4rpx 20rpx rgba(230, 162, 60, 0.3);
}

.seal-text {
  color: #fff;
  font-size: 28rpx;
  font-weight: 600;
}

.pouch-footer {
  margin-top: 24rpx;
  text-align: center;
  font-size: 24rpx;
  color: #999;
}

.pouch-content {
  margin-top: 24rpx;
}

.content-section {
  margin-bottom: 32rpx;
}

.section-label {
  display: block;
  font-size: 28rpx;
  font-weight: 600;
  color: #333;
  margin-bottom: 16rpx;
}

.content-item {
  display: block;
  font-size: 28rpx;
  color: #555;
  line-height: 1.8;
  margin-bottom: 8rpx;
}

.egg-section {
  background: #FFF8E7;
  border-radius: 16rpx;
  padding: 24rpx;
  margin-top: 32rpx;
}

.egg-label {
  display: block;
  font-size: 28rpx;
  font-weight: 600;
  color: #E6A23C;
  margin-bottom: 12rpx;
}

.egg-content {
  font-size: 28rpx;
  color: #666;
  font-style: italic;
}

.pouch-actions {
  margin-top: 32rpx;
  display: flex;
  gap: 16rpx;
}

.btn-primary {
  flex: 1;
  height: 88rpx;
  line-height: 88rpx;
  background: #E6A23C;
  color: #fff;
  border-radius: 12rpx;
  font-size: 30rpx;
}

.btn-ghost {
  flex: 1;
  height: 88rpx;
  line-height: 88rpx;
  background: #f5f5f5;
  color: #666;
  border-radius: 12rpx;
  font-size: 28rpx;
}

.login-tip {
  margin-top: 96rpx;
  text-align: center;
}

.login-tip text {
  display: block;
  color: #999;
  margin-bottom: 32rpx;
}

.error {
  display: block;
  text-align: center;
  color: #e54d42;
  margin-top: 32rpx;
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
  z-index: 100;
}

.modal {
  width: 80%;
  max-width: 560rpx;
  background: #fff;
  border-radius: 24rpx;
  overflow: hidden;
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 32rpx;
  border-bottom: 1px solid #f5f5f5;
}

.modal-title {
  font-size: 32rpx;
  font-weight: 600;
}

.close {
  font-size: 40rpx;
  color: #999;
}

.modal-body {
  padding: 32rpx;
}

.modal-text {
  display: block;
  font-size: 28rpx;
  color: #666;
  margin-bottom: 32rpx;
  text-align: center;
}

.token-section {
  margin-top: 32rpx;
}

.token-label {
  display: block;
  font-size: 24rpx;
  color: #999;
  margin-bottom: 16rpx;
}

.token-input {
  width: 100%;
  height: 80rpx;
  padding: 0 24rpx;
  border: 1px solid #eee;
  border-radius: 12rpx;
  font-size: 28rpx;
  box-sizing: border-box;
  margin-bottom: 24rpx;
}
</style>
