<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { http, ApiError } from '@/utils/http'

const loading = ref(false)
const exportJobs = ref<any[]>([])

interface ExportJob {
  id: number
  status: string
  format: string
  oss_url?: string
  expires_at?: string
  created_at: string
}

function goBack() {
  uni.navigateBack()
}

async function requestExport() {
  loading.value = true
  try {
    const r = await http.post<{ job_id: number; status: string }>('/user/export', { format: 'json' })
    uni.showToast({ title: '导出任务已创建', icon: 'success' })
    loadExportStatus()
  } catch (e) {
    uni.showToast({ title: e instanceof ApiError ? e.message : '导出失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}

async function loadExportStatus() {
  try {
    const r = await http.get<{ jobs: ExportJob[] }>('/user/export/status')
    exportJobs.value = r.jobs || []
  } catch (e) {
    console.error('load export status failed', e)
  }
}

function downloadExport(url: string) {
  // #ifdef H5
  window.open(url, '_blank')
  // #endif
  // #ifdef MP-WEIXIN
  uni.downloadFile({
    url,
    success: (res) => {
      uni.saveFile({
        tempFilePath: res.tempFilePath,
        success: () => uni.showToast({ title: '下载成功', icon: 'success' })
      })
    }
  })
  // #endif
}

function formatDate(dateStr: string): string {
  return new Date(dateStr).toLocaleString()
}

function goHelp(tab: string) {
  uni.navigateTo({ url: `/pages/mine/help?tab=${tab}` })
}

onMounted(() => {
  loadExportStatus()
})
</script>

<template>
  <view class="page">
    <view class="header">
      <text class="back" @tap="goBack">‹</text>
      <text class="title">隐私管理</text>
      <view class="placeholder"></view>
    </view>

    <view class="section">
      <text class="section-title">数据导出</text>
      <text class="desc">导出您的个人数据（联系人、节点、锦囊等）</text>
      <button class="action-btn" @tap="requestExport" :disabled="loading">
        {{ loading ? '创建中...' : '申请数据导出' }}
      </button>
    </view>

    <view class="section" v-if="exportJobs.length > 0">
      <text class="section-title">导出记录</text>
      <view class="job-list">
        <view v-for="job in exportJobs" :key="job.id" class="job-item">
          <view class="job-header">
            <text class="job-id">导出 #{{ job.id }}</text>
            <text :class="['job-status', job.status]">{{ job.status }}</text>
          </view>
          <text class="job-time">{{ formatDate(job.created_at) }}</text>
          <button v-if="job.status === 'completed' && job.oss_url" class="download-btn" @tap="downloadExport(job.oss_url)">
            下载数据
          </button>
        </view>
      </view>
    </view>

    <view class="section">
      <text class="section-title">隐私政策</text>
      <view class="link-item" @tap="goHelp('privacy')">
        <text>隐私政策</text>
        <text class="arrow">›</text>
      </view>
      <view class="link-item" @tap="goHelp('terms')">
        <text>用户协议</text>
        <text class="arrow">›</text>
      </view>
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
.desc { display: block; font-size: 28rpx; color: #666; margin-bottom: 32rpx; }
.action-btn {
  width: 100%; height: 96rpx; line-height: 96rpx;
  background: #E6A23C; color: #fff;
  border-radius: 16rpx; font-size: 32rpx;
}
.action-btn[disabled] { opacity: 0.6; }
.job-list { display: flex; flex-direction: column; gap: 24rpx; }
.job-item {
  background: #fff; padding: 32rpx; border-radius: 16rpx;
}
.job-header { display: flex; justify-content: space-between; margin-bottom: 16rpx; }
.job-id { font-size: 30rpx; color: #333; }
.job-status { font-size: 26rpx; }
.job-status.pending { color: #E6A23C; }
.job-status.processing { color: #07C160; }
.job-status.completed { color: #07C160; }
.job-status.failed { color: #e54d42; }
.job-time { font-size: 26rpx; color: #999; display: block; margin-bottom: 24rpx; }
.download-btn {
  width: 100%; height: 72rpx; line-height: 72rpx;
  background: #f5f5f5; color: #333;
  border-radius: 12rpx; font-size: 28rpx;
}
.link-item {
  display: flex; align-items: center; justify-content: space-between;
  background: #fff; padding: 32rpx; border-radius: 16rpx;
  margin-bottom: 16rpx; font-size: 30rpx;
}
.arrow { color: #ccc; font-size: 36rpx; }
</style>
