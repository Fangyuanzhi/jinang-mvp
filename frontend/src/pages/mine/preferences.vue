<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { http, ApiError } from '@/utils/http'

interface Preferences {
  notify_daily?: boolean
  notify_node?: boolean
  notify_email?: boolean
  theme?: string
  language?: string
  privacy_level?: string
}

const prefs = ref<Preferences>({})
const loading = ref(false)

function goBack() {
  uni.navigateBack()
}

async function loadPreferences() {
  try {
    const r = await http.get<Preferences>('/user/preferences')
    prefs.value = r
  } catch (e) {
    // Use defaults
    prefs.value = {
      notify_daily: true,
      notify_node: true,
      notify_email: false,
      theme: 'light',
      language: 'zh',
      privacy_level: 'normal'
    }
  }
}

async function savePreferences() {
  loading.value = true
  try {
    await http.put('/user/preferences', {
      notify_daily: prefs.value.notify_daily,
      notify_node: prefs.value.notify_node,
      notify_email: prefs.value.notify_email,
      theme: prefs.value.theme,
      language: prefs.value.language,
      privacy_level: prefs.value.privacy_level
    })
    uni.showToast({ title: '已保存', icon: 'success' })
  } catch (e) {
    uni.showToast({ title: '保存失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadPreferences()
})
</script>

<template>
  <view class="page">
    <view class="header">
      <text class="back" @tap="goBack">‹</text>
      <text class="title">偏好设置</text>
      <view class="placeholder"></view>
    </view>

    <view class="section">
      <text class="section-title">通知设置</text>
      <view class="switch-item">
        <view class="switch-label">
          <text class="label-title">日常锦囊提醒</text>
          <text class="label-desc">每日锦囊更新时通知</text>
        </view>
        <switch :checked="prefs.notify_daily" @change="(e: any) => prefs.notify_daily = e.detail.value" />
      </view>
      <view class="switch-item">
        <view class="switch-label">
          <text class="label-title">节点提醒</text>
          <text class="label-desc">日历节点到期前提醒</text>
        </view>
        <switch :checked="prefs.notify_node" @change="(e: any) => prefs.notify_node = e.detail.value" />
      </view>
    </view>

    <view class="section">
      <text class="section-title">隐私级别</text>
      <view class="radio-group">
        <view :class="['radio-item', { active: prefs.privacy_level === 'normal' }]" @tap="prefs.privacy_level = 'normal'">
          <text class="radio-title">标准</text>
          <text class="radio-desc">常规数据收集以改善体验</text>
        </view>
        <view :class="['radio-item', { active: prefs.privacy_level === 'strict' }]" @tap="prefs.privacy_level = 'strict'">
          <text class="radio-title">严格</text>
          <text class="radio-desc">最小化数据收集</text>
        </view>
      </view>
    </view>

    <view class="save-section">
      <button class="save-btn" @tap="savePreferences" :disabled="loading">
        {{ loading ? '保存中...' : '保存设置' }}
      </button>
    </view>
  </view>
</template>

<style lang="scss" scoped>
.page { min-height: 100vh; background: #f8f9fa; }
.header {
  display: flex; align-items: center; justify-content: space-between;
  padding: 48rpx 32rpx 24rpx; background: #fff;
}
.back { font-size: 48rpx; color: #333; }
.title { font-size: 36rpx; font-weight: 600; }
.placeholder { width: 48rpx; }
.section { padding: 48rpx 32rpx; }
.section-title { display: block; font-size: 32rpx; font-weight: 600; margin-bottom: 24rpx; }
.switch-item {
  display: flex; align-items: center; justify-content: space-between;
  background: #fff; padding: 32rpx; border-radius: 16rpx; margin-bottom: 16rpx;
}
.switch-label { flex: 1; }
.label-title { display: block; font-size: 30rpx; color: #333; }
.label-desc { display: block; font-size: 26rpx; color: #999; margin-top: 8rpx; }
.radio-group { display: flex; flex-direction: column; gap: 16rpx; }
.radio-item {
  background: #fff; padding: 32rpx; border-radius: 16rpx;
  border: 2rpx solid transparent;
}
.radio-item.active { border-color: #E6A23C; background: #FFF8E7; }
.radio-title { display: block; font-size: 30rpx; color: #333; }
.radio-desc { display: block; font-size: 26rpx; color: #999; margin-top: 8rpx; }
.save-section { padding: 48rpx 32rpx; }
.save-btn {
  width: 100%; height: 96rpx; line-height: 96rpx;
  background: #E6A23C; color: #fff;
  border-radius: 16rpx; font-size: 32rpx;
}
.save-btn[disabled] { opacity: 0.6; }
</style>
