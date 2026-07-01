<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { http, ApiError } from '@/utils/http'
import { useUserStore } from '@/stores/user'

const user = useUserStore()
const scenes = ref<any[]>([])
const selectedScene = ref('')
const loading = ref(false)
const generating = ref(false)
const errorMsg = ref('')
const quota = ref(0)
const showQuotaModal = ref(false)
const generatedPouch = ref<any>(null)

// Ad reward
const adLoading = ref(false)

interface ParamDef {
  key: string
  label: string
  type: string
  required: boolean
  options?: string[]
  min?: number
  max?: number
}

const currentScene = computed(() => {
  return scenes.value.find(s => s.key === selectedScene.value)
})

const paramDefs = computed<ParamDef[]>(() => {
  return currentScene.value?.params || []
})

// Form state
const formValues = ref<Record<string, any>>({})

function initForm() {
  formValues.value = {}
  paramDefs.value.forEach(p => {
    if (p.type === 'number') {
      formValues.value[p.key] = p.min || 0
    } else if (p.type === 'array') {
      formValues.value[p.key] = []
    } else {
      formValues.value[p.key] = ''
    }
  })
}

async function loadScenes() {
  loading.value = true
  try {
    const r = await http.get<{ scenes: any[] }>('/pouch/special/scenes')
    scenes.value = r.scenes || []
    if (scenes.value.length > 0) {
      selectScene(scenes.value[0].key)
    }
  } catch (e) {
    errorMsg.value = e instanceof ApiError ? e.message : '加载失败'
  } finally {
    loading.value = false
  }
}

async function loadQuota() {
  try {
    const r = await http.get<{ quota: number }>('/pouch/special/quota')
    quota.value = r.quota || 0
  } catch (e) {
    console.error('load quota failed', e)
  }
}

function selectScene(key: string) {
  selectedScene.value = key
  initForm()
}

function toggleArrayValue(key: string, value: string) {
  const arr = formValues.value[key] as string[] || []
  const idx = arr.indexOf(value)
  if (idx >= 0) {
    arr.splice(idx, 1)
  } else {
    arr.push(value)
  }
  formValues.value[key] = [...arr]
}

function isArrayValueSelected(key: string, value: string): boolean {
  const arr = formValues.value[key] as string[] || []
  return arr.includes(value)
}

async function generate() {
  // Validate
  for (const p of paramDefs.value) {
    if (p.required && !formValues.value[p.key]) {
      uni.showToast({ title: `请填写${p.label}`, icon: 'none' })
      return
    }
  }

  if (quota.value <= 0) {
    showQuotaModal.value = true
    return
  }

  generating.value = true
  try {
    const r = await http.post<{ pouch: any }>('/pouch/special/generate', {
      scene: selectedScene.value,
      params: formValues.value
    })
    generatedPouch.value = r.pouch
    quota.value--
    uni.showToast({ title: '生成成功！', icon: 'success' })
  } catch (e) {
    if (e instanceof ApiError && e.code === 4032) {
      showQuotaModal.value = true
    } else {
      uni.showToast({ title: e instanceof ApiError ? e.message : '生成失败', icon: 'none' })
    }
  } finally {
    generating.value = false
  }
}

async function watchAd() {
  adLoading.value = true
  // #ifdef MP-WEIXIN
  // In real implementation, would call wx.createRewardedVideoAd
  // For MVP, simulate success after delay
  setTimeout(async () => {
    try {
      await http.post('/pouch/special/quota/ad', {
        ad_unit_id: 'adunit_mvp_placeholder',
        trans_id: `trans_${Date.now()}_${Math.random().toString(36).slice(2)}`
      })
      quota.value++
      showQuotaModal.value = false
      uni.showToast({ title: '获得1次生成机会', icon: 'success' })
    } catch (e) {
      uni.showToast({ title: '奖励失败', icon: 'none' })
    }
    adLoading.value = false
  }, 2000)
  // #endif

  // #ifdef H5
  // H5 doesn't support rewarded video ads
  uni.showToast({ title: 'H5暂不支持广告，请使用分享', icon: 'none' })
  adLoading.value = false
  // #endif
}

function shareToUnlock() {
  // Copy share URL to clipboard
  const shareUrl = `https://jinang.example.com/invite?user=${user.profile?.id}`
  uni.setClipboardData({
    data: shareUrl,
    success: () => {
      uni.showToast({ title: '邀请链接已复制', icon: 'success' })
    }
  })
}

function closeQuotaModal() {
  showQuotaModal.value = false
}

function openPouch() {
  if (!generatedPouch.value) return
  // Navigate to unboxing page (dependency 07)
  uni.navigateTo({
    url: `/pages/unbox/index?id=${generatedPouch.value.id}&kind=special`
  })
}

function reset() {
  generatedPouch.value = null
  initForm()
}

onMounted(() => {
  loadScenes()
  loadQuota()
})
</script>

<template>
  <view class="page">
    <view class="header">
      <text class="title">专属锦囊</text>
      <text class="subtitle">选择场景，获取个性化方案</text>
    </view>

    <!-- Quota display -->
    <view class="quota-bar">
      <text class="quota-text">剩余生成次数: {{ quota }}</text>
      <text v-if="quota <= 0" class="quota-warning">配额不足</text>
    </view>

    <!-- Scene selection -->
    <view class="section">
      <text class="section-title">选择场景</text>
      <scroll-view class="scene-list" scroll-x>
        <view
          v-for="s in scenes"
          :key="s.key"
          :class="['scene-item', selectedScene === s.key ? 'active' : '']"
          @tap="selectScene(s.key)"
        >
          <text class="scene-label">{{ s.label }}</text>
          <text class="scene-desc">{{ s.description }}</text>
        </view>
      </scroll-view>
    </view>

    <!-- Params form -->
    <view v-if="currentScene" class="section">
      <text class="section-title">填写参数</text>
      <view class="form">
        <view v-for="p in paramDefs" :key="p.key" class="form-field">
          <text class="field-label">
            {{ p.label }}
            <text v-if="p.required" class="required">*</text>
          </text>

          <!-- Number input -->
          <view v-if="p.type === 'number'" class="number-input">
            <input
              v-model.number="formValues[p.key]"
              type="number"
              class="input"
              :placeholder="`请输入${p.label}`"
            />
          </view>

          <!-- Enum select -->
          <view v-else-if="p.type === 'enum'" class="options">
            <text
              v-for="opt in p.options"
              :key="opt"
              :class="['option', formValues[p.key] === opt ? 'selected' : '']"
              @tap="formValues[p.key] = opt"
            >
              {{ opt }}
            </text>
          </view>

          <!-- Array multi-select -->
          <view v-else-if="p.type === 'array'" class="options">
            <text
              v-for="opt in p.options"
              :key="opt"
              :class="['option', isArrayValueSelected(p.key, opt) ? 'selected' : '']"
              @tap="toggleArrayValue(p.key, opt)"
            >
              {{ opt }}
            </text>
          </view>

          <!-- String input -->
          <input
            v-else
            v-model="formValues[p.key]"
            class="input"
            :placeholder="`请输入${p.label}`"
          />
        </view>
      </view>
    </view>

    <!-- Generate button -->
    <button
      v-if="!generatedPouch"
      class="btn-primary"
      :disabled="generating"
      @tap="generate"
    >
      {{ generating ? '生成中...' : '生成锦囊' }}
    </button>

    <!-- Generated result preview -->
    <view v-if="generatedPouch" class="result-card">
      <view class="result-header">
        <text class="result-title">{{ generatedPouch.title }}</text>
        <text :class="['rarity-tag', generatedPouch.rarity]">{{ generatedPouch.rarity }}</text>
      </view>
      <view class="result-actions">
        <button class="btn-primary" @tap="openPouch">立即拆开</button>
        <button class="btn-ghost" @tap="reset">再生成一个</button>
      </view>
    </view>

    <text v-if="errorMsg" class="error">{{ errorMsg }}</text>

    <!-- Quota modal -->
    <view v-if="showQuotaModal" class="modal-overlay" @tap="closeQuotaModal">
      <view class="modal" @tap.stop>
        <view class="modal-header">
          <text class="modal-title">配额不足</text>
          <text class="close" @tap="closeQuotaModal">×</text>
        </view>
        <view class="modal-body">
          <text class="modal-text">您的免费生成次数已用完，可通过以下方式获取：</text>
          <view class="unlock-options">
            <!-- #ifdef MP-WEIXIN -->
            <view class="unlock-option" @tap="watchAd">
              <text class="option-icon">📺</text>
              <text class="option-title">观看广告</text>
              <text class="option-desc">看完15秒视频获得1次</text>
              <text v-if="adLoading" class="option-loading">加载中...</text>
            </view>
            <!-- #endif -->
            <view class="unlock-option" @tap="shareToUnlock">
              <text class="option-icon">🔗</text>
              <text class="option-title">邀请好友</text>
              <text class="option-desc">每邀请1位好友获得2次</text>
            </view>
            <view class="unlock-option">
              <text class="option-icon">📤</text>
              <text class="option-title">分享解锁</text>
              <text class="option-desc">分享本页面获得1次（开发中）</text>
            </view>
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

.header {
  text-align: center;
  padding: 32rpx 0;
}

.title {
  font-size: 48rpx;
  font-weight: 700;
  display: block;
}

.subtitle {
  font-size: 28rpx;
  color: #888;
  margin-top: 12rpx;
  display: block;
}

.quota-bar {
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx 32rpx;
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 32rpx;
}

.quota-text {
  font-size: 30rpx;
  color: #333;
}

.quota-warning {
  font-size: 26rpx;
  color: #e54d42;
}

.section {
  margin-bottom: 32rpx;
}

.section-title {
  font-size: 32rpx;
  font-weight: 600;
  margin-bottom: 24rpx;
  display: block;
}

.scene-list {
  white-space: nowrap;
}

.scene-item {
  display: inline-block;
  width: 280rpx;
  background: #fff;
  border-radius: 16rpx;
  padding: 32rpx;
  margin-right: 24rpx;
  border: 2rpx solid transparent;
}

.scene-item.active {
  border-color: #E6A23C;
  background: #FFF8E7;
}

.scene-label {
  font-size: 32rpx;
  font-weight: 600;
  display: block;
}

.scene-desc {
  font-size: 24rpx;
  color: #888;
  margin-top: 12rpx;
  display: block;
  white-space: normal;
}

.form {
  background: #fff;
  border-radius: 16rpx;
  padding: 32rpx;
}

.form-field {
  margin-bottom: 32rpx;
}

.form-field:last-child {
  margin-bottom: 0;
}

.field-label {
  font-size: 28rpx;
  color: #333;
  margin-bottom: 16rpx;
  display: block;
}

.required {
  color: #e54d42;
}

.input {
  width: 100%;
  height: 80rpx;
  padding: 0 24rpx;
  border: 1px solid #eee;
  border-radius: 12rpx;
  font-size: 28rpx;
  box-sizing: border-box;
}

.number-input .input {
  text-align: right;
}

.options {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
}

.option {
  padding: 16rpx 32rpx;
  background: #f5f5f5;
  border-radius: 32rpx;
  font-size: 26rpx;
  color: #666;
}

.option.selected {
  background: #E6A23C;
  color: #fff;
}

.btn-primary {
  width: 100%;
  height: 96rpx;
  line-height: 96rpx;
  background: #E6A23C;
  color: #fff;
  border-radius: 16rpx;
  font-size: 32rpx;
  margin-top: 48rpx;
}

.btn-primary[disabled] {
  opacity: 0.6;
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

.result-card {
  background: #fff;
  border-radius: 20rpx;
  padding: 48rpx 32rpx;
  margin-top: 48rpx;
  text-align: center;
  border: 2rpx solid #E6A23C;
}

.result-header {
  margin-bottom: 32rpx;
}

.result-title {
  font-size: 36rpx;
  font-weight: 600;
  display: block;
}

.rarity-tag {
  display: inline-block;
  padding: 8rpx 24rpx;
  border-radius: 24rpx;
  font-size: 22rpx;
  color: #fff;
  margin-top: 16rpx;
}

.rarity-tag.normal {
  background: #999;
}

.rarity-tag.rare {
  background: #E6A23C;
}

.rarity-tag.limited {
  background: #e54d42;
}

.result-actions {
  display: flex;
  gap: 24rpx;
}

.result-actions .btn-primary {
  flex: 2;
  margin-top: 0;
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
  width: 86%;
  max-width: 600rpx;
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
  font-size: 28rpx;
  color: #666;
  margin-bottom: 32rpx;
  display: block;
  text-align: center;
}

.unlock-options {
  display: flex;
  flex-direction: column;
  gap: 24rpx;
}

.unlock-option {
  background: #f8f9fa;
  border-radius: 16rpx;
  padding: 32rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
}

.option-icon {
  font-size: 48rpx;
  margin-bottom: 16rpx;
}

.option-title {
  font-size: 30rpx;
  font-weight: 600;
  color: #333;
}

.option-desc {
  font-size: 24rpx;
  color: #888;
  margin-top: 8rpx;
}

.option-loading {
  font-size: 24rpx;
  color: #E6A23C;
  margin-top: 8rpx;
}
</style>
