<script setup lang="ts">
import { ref } from 'vue'
import { useUserStore } from '@/stores/user'
import { http, ApiError } from '@/utils/http'

const user = useUserStore()
const loading = ref(false)
const showCancelConfirm = ref(false)

interface Profile {
  can_cancel?: boolean
  cancel_requested_at?: string
}

const profile = ref<Profile>({})

async function loadProfile() {
  try {
    const r = await http.get<Profile>('/user/profile')
    profile.value = r
  } catch (e) {
    console.error('load profile failed', e)
  }
}

function goBack() {
  uni.navigateBack()
}

async function requestCancel() {
  loading.value = true
  try {
    await http.post('/user/cancel-account', {})
    uni.showToast({ title: '注销申请已提交', icon: 'success' })
    profile.value.can_cancel = false
    profile.value.cancel_requested_at = new Date().toISOString()
    showCancelConfirm.value = false
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : '申请失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}

async function revokeCancel() {
  loading.value = true
  try {
    await http.post('/user/cancel-account/revoke', {})
    uni.showToast({ title: '注销已撤销', icon: 'success' })
    profile.value.can_cancel = true
    profile.value.cancel_requested_at = undefined
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : '撤销失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}

loadProfile()
</script>

<template>
  <view class="page">
    <view class="header">
      <text class="back" @tap="goBack">‹</text>
      <text class="title">账号与安全</text>
      <view class="placeholder"></view>
    </view>

    <view class="card">
      <view class="item">
        <text class="label">账号状态</text>
        <text class="value" :class="{ danger: !profile.can_cancel }">
          {{ profile.can_cancel ? '正常' : '待注销' }}
        </text>
      </view>
      <view class="item" v-if="profile.cancel_requested_at">
        <text class="label">注销申请时间</text>
        <text class="value">{{ new Date(profile.cancel_requested_at).toLocaleString() }}</text>
      </view>
    </view>

    <view class="section" v-if="profile.can_cancel !== false">
      <text class="section-title">危险操作</text>
      <view class="danger-btn" @tap="showCancelConfirm = true">
        <text>注销账号</text>
      </view>
      <text class="hint">注销后7天内可撤销，超期数据将永久删除</text>
    </view>

    <view class="section" v-else>
      <text class="section-title">撤销注销</text>
      <view class="primary-btn" @tap="revokeCancel">
        <text>撤销注销申请</text>
      </view>
      <text class="hint">7天内撤销可恢复账号</text>
    </view>

    <!-- Cancel Confirm Modal -->
    <view v-if="showCancelConfirm" class="modal-overlay" @tap="showCancelConfirm = false">
      <view class="modal" @tap.stop>
        <text class="modal-title">确认注销账号？</text>
        <text class="modal-text">账号将在7天后永久删除，期间可撤销</text>
        <view class="modal-actions">
          <button class="btn-cancel" @tap="showCancelConfirm = false">取消</button>
          <button class="btn-confirm" @tap="requestCancel" :disabled="loading">确认注销</button>
        </view>
      </view>
    </view>
  </view>
</template>

<style lang="scss" scoped>
.page { min-height: 100vh; background: #f8f9fa; }
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 48rpx 32rpx 24rpx;
  background: #fff;
}
.back { font-size: 48rpx; color: #333; }
.title { font-size: 36rpx; font-weight: 600; }
.placeholder { width: 48rpx; }
.card { background: #fff; margin: 24rpx; padding: 24rpx; border-radius: 16rpx; }
.item { display: flex; justify-content: space-between; padding: 24rpx 0; border-bottom: 1px solid #f5f5f5; }
.item:last-child { border-bottom: none; }
.label { font-size: 30rpx; color: #666; }
.value { font-size: 30rpx; color: #333; }
.value.danger { color: #e54d42; }
.section { padding: 48rpx 32rpx; }
.section-title { display: block; font-size: 28rpx; color: #999; margin-bottom: 24rpx; }
.danger-btn {
  background: #fff0f0;
  color: #e54d42;
  padding: 32rpx;
  border-radius: 16rpx;
  text-align: center;
  font-size: 32rpx;
}
.primary-btn {
  background: #E6A23C;
  color: #fff;
  padding: 32rpx;
  border-radius: 16rpx;
  text-align: center;
  font-size: 32rpx;
}
.hint { display: block; margin-top: 24rpx; font-size: 26rpx; color: #999; text-align: center; }
.modal-overlay {
  position: fixed; inset: 0; background: rgba(0,0,0,0.5);
  display: flex; align-items: center; justify-content: center;
}
.modal { background: #fff; border-radius: 24rpx; padding: 48rpx; width: 80%; max-width: 560rpx; }
.modal-title { display: block; font-size: 36rpx; font-weight: 600; text-align: center; margin-bottom: 24rpx; }
.modal-text { display: block; font-size: 30rpx; color: #666; text-align: center; margin-bottom: 48rpx; }
.modal-actions { display: flex; gap: 24rpx; }
.btn-cancel, .btn-confirm { flex: 1; height: 88rpx; line-height: 88rpx; border-radius: 12rpx; font-size: 30rpx; border: none; }
.btn-cancel { background: #f5f5f5; color: #666; }
.btn-confirm { background: #e54d42; color: #fff; }
</style>
