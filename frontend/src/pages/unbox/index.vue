<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { http, ApiError } from '@/utils/http'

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
  kind: string
  rarity: 'normal' | 'rare' | 'limited'
  status: 'pending' | 'opened' | 'archived'
  content?: PouchContent
  opened_at?: string
}

// State
const pouch = ref<Pouch | null>(null)
const loading = ref(true)
const errorMsg = ref('')

// Animation phases: 'stage' | 'scroll' | 'reveal' | 'complete'
const phase = ref<'stage' | 'scroll' | 'reveal' | 'complete'>('stage')
const showSkip = ref(false)

// Low-end device detection
const isLowEnd = ref(false)

// Reveal animation state
const revealedLines = ref(0)
const totalLines = ref(0)

// Computed
const rarityLabel = computed(() => {
  const labels: Record<string, string> = {
    normal: '普通',
    rare: '稀有',
    limited: '限定'
  }
  return labels[pouch.value?.rarity || ''] || '普通'
})

const rarityColor = computed(() => {
  const colors: Record<string, string> = {
    normal: '#999',
    rare: '#E6A23C',
    limited: '#e54d42'
  }
  return colors[pouch.value?.rarity || ''] || '#999'
})

// Animation timing (ms)
const STAGE_DURATION = 800
const SCROLL_DURATION = 600
const LINE_REVEAL_DELAY = 100

// Detect low-end device
function detectLowEnd() {
  try {
    const info = uni.getSystemInfoSync()
    // benchmarkLevel < 5 is low-end on WeChat
    if (info.benchmarkLevel !== undefined && info.benchmarkLevel < 5) {
      return true
    }
    // Fallback: older devices, low memory
    if (info.platform === 'android' && info.system && info.system.includes('Android 8')) {
      return true
    }
    return false
  } catch {
    return false
  }
}

// Load pouch data
async function loadPouch(id: number) {
  loading.value = true
  try {
    const r = await http.get<{ pouch: Pouch }>(`/pouch/${id}`)
    pouch.value = r.pouch
    
    // Calculate total lines for reveal animation
    if (r.pouch.content) {
      totalLines.value = r.pouch.content.core.length + r.pouch.content.tips.length + (r.pouch.content.egg ? 2 : 0) + 3
    }
    
    // If already opened, skip to complete
    if (r.pouch.status === 'opened') {
      phase.value = 'complete'
    } else {
      // Start animation sequence
      startAnimation()
    }
  } catch (e) {
    errorMsg.value = e instanceof ApiError ? e.message : '加载失败'
  } finally {
    loading.value = false
  }
}

// Animation sequence
function startAnimation() {
  isLowEnd.value = detectLowEnd()
  
  if (isLowEnd.value) {
    // Low-end: skip most animations
    phase.value = 'reveal'
    setTimeout(() => {
      revealedLines.value = totalLines.value
      onAnimationComplete()
    }, 300)
    return
  }
  
  // Stage 1: Pouch with knot (800ms)
  phase.value = 'stage'
  showSkip.value = true
  
  setTimeout(() => {
    // Stage 2: Scroll unrolling (600ms)
    phase.value = 'scroll'
    
    setTimeout(() => {
      // Stage 3: Content revealing
      phase.value = 'reveal'
      startLineReveal()
    }, SCROLL_DURATION)
  }, STAGE_DURATION)
}

// Line-by-line reveal
function startLineReveal() {
  const interval = setInterval(() => {
    revealedLines.value++
    if (revealedLines.value >= totalLines.value) {
      clearInterval(interval)
      onAnimationComplete()
    }
  }, LINE_REVEAL_DELAY)
}

// Animation complete
function onAnimationComplete() {
  phase.value = 'complete'
  // Call open API if pouch is pending
  if (pouch.value?.status === 'pending') {
    openPouch()
  }
}

// Skip animation
function skipAnimation() {
  phase.value = 'complete'
  revealedLines.value = totalLines.value
  showSkip.value = false
  if (pouch.value?.status === 'pending') {
    openPouch()
  }
}

// Open pouch API
async function openPouch() {
  if (!pouch.value) return
  try {
    await http.post(`/pouch/${pouch.value.id}/open`, {})
    pouch.value.status = 'opened'
  } catch (e) {
    console.error('Open pouch failed', e)
  }
}

// Go back
function goBack() {
  uni.navigateBack()
}

// Go home
function goHome() {
  uni.switchTab({ url: '/pages/index/index' })
}

// Action buttons
function onCollect() {
  uni.showToast({ title: '已收藏', icon: 'success' })
}

function onShare() {
  uni.showShareMenu({
    withShareTicket: true,
    menus: ['shareAppMessage', 'shareTimeline']
  })
}

onLoad((query: Record<string, string> = {}) => {
  const id = parseInt(query.id || '0')
  if (id) {
    loadPouch(id)
  } else {
    errorMsg.value = '无效的锦囊ID'
    loading.value = false
  }
})
</script>

<template>
  <view class="unbox-page">
    <!-- Loading -->
    <view v-if="loading" class="loading-overlay">
      <text class="loading-text">锦囊加载中...</text>
    </view>

    <!-- Error -->
    <view v-else-if="errorMsg" class="error-overlay">
      <text class="error-text">{{ errorMsg }}</text>
      <button class="btn-back" @tap="goBack">返回</button>
    </view>

    <!-- Unboxing animation -->
    <view v-else-if="pouch" class="unbox-container">
      <!-- Phase 1: Stage with pouch and knot -->
      <view v-if="phase === 'stage'" class="phase stage">
        <view class="pouch-container">
          <view class="pouch-bag" :style="{ background: rarityColor }">
            <view class="pouch-shine"></view>
          </view>
          <view class="pouch-knot">
            <view class="knot-thread"></view>
            <view class="knot-thread"></view>
            <view class="knot-bow"></view>
          </view>
          <view class="pouch-label">
            <text class="label-text">{{ rarityLabel }}</text>
          </view>
        </view>
        <text class="stage-text">点击屏幕拆开</text>
      </view>

      <!-- Phase 2: Scroll expanding -->
      <view v-else-if="phase === 'scroll'" class="phase scroll">
        <view class="scroll-container">
          <view class="scroll-pole left"></view>
          <view class="scroll-paper" :style="{ width: phase === 'scroll' ? '100%' : '0%' }">
            <view class="scroll-content"></view>
          </view>
          <view class="scroll-pole right"></view>
        </view>
      </view>

      <!-- Phase 3 & 4: Content reveal and complete -->
      <view v-else class="phase content-phase" :class="{ complete: phase === 'complete' }">
        <!-- Header -->
        <view class="content-header">
          <text class="rarity-badge" :style="{ background: rarityColor }">
            {{ rarityLabel }}
          </text>
          <text class="pouch-title">{{ pouch.title }}</text>
          <text v-if="pouch.kind === 'daily'" class="pouch-meta">今日锦囊</text>
          <text v-else-if="pouch.kind === 'special'" class="pouch-meta">专属锦囊</text>
          <text v-else class="pouch-meta">节点锦囊</text>
        </view>

        <!-- Core content -->
        <view class="content-body" v-if="pouch.content">
          <view class="section" v-show="revealedLines > 1">
            <text class="section-title">核心建议</text>
            <view class="section-list">
              <view
                v-for="(item, i) in pouch.content.core"
                :key="i"
                class="list-item"
                :class="{ revealed: revealedLines > 2 + i }"
                :style="{ transitionDelay: `${i * 100}ms` }"
              >
                <text class="item-num">{{ i + 1 }}</text>
                <text class="item-text">{{ item }}</text>
              </view>
            </view>
          </view>

          <!-- Tips -->
          <view class="section tips-section" v-show="revealedLines > 2 + (pouch.content.core?.length || 0)">
            <text class="section-title">贴心贴士</text>
            <view class="section-list">
              <view
                v-for="(item, i) in pouch.content.tips"
                :key="i"
                class="list-item tip-item"
                :class="{ revealed: revealedLines > 3 + (pouch.content.core?.length || 0) + i }"
                :style="{ transitionDelay: `${i * 100}ms` }"
              >
                <text class="tip-icon">✦</text>
                <text class="item-text">{{ item }}</text>
              </view>
            </view>
          </view>

          <!-- Egg -->
          <view
            v-if="pouch.content.egg"
            class="egg-section"
            :class="{ revealed: revealedLines >= totalLines - 1 }"
          >
            <view class="egg-container">
              <text class="egg-icon">🎁</text>
              <text class="egg-title">彩蛋</text>
              <text class="egg-content">{{ pouch.content.egg.content }}</text>
            </view>
          </view>
        </view>

        <!-- Actions -->
        <view v-if="phase === 'complete'" class="actions">
          <button class="action-btn" @tap="onCollect">
            <text class="btn-icon">⭐</text>
            <text class="btn-text">收藏</text>
          </button>
          <button class="action-btn share" @tap="onShare">
            <text class="btn-icon">↗</text>
            <text class="btn-text">分享</text>
          </button>
          <button class="action-btn primary" @tap="goHome">
            <text class="btn-text">完成</text>
          </button>
        </view>
      </view>

      <!-- Skip button -->
      <view v-if="showSkip && phase !== 'complete'" class="skip-container" @tap="skipAnimation">
        <text class="skip-text">跳过动画</text>
      </view>

      <!-- Click to open (stage phase) -->
      <view v-if="phase === 'stage'" class="click-overlay" @tap="skipAnimation"></view>
    </view>
  </view>
</template>

<style lang="scss" scoped>
.unbox-page {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: linear-gradient(135deg, #1a1a2e 0%, #16213e 50%, #0f3460 100%);
  overflow: hidden;
}

// Loading & Error overlays
.loading-overlay,
.error-overlay {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.loading-text {
  font-size: 32rpx;
  color: rgba(255, 255, 255, 0.6);
}

.error-text {
  font-size: 32rpx;
  color: #e54d42;
  margin-bottom: 48rpx;
}

.btn-back {
  width: 240rpx;
  height: 88rpx;
  line-height: 88rpx;
  background: rgba(255, 255, 255, 0.1);
  color: #fff;
  border-radius: 44rpx;
  font-size: 30rpx;
}

// Container
.unbox-container {
  position: relative;
  width: 100%;
  height: 100%;
}

// Phase styling
.phase {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

// Stage phase - Pouch with knot
.stage {
  .pouch-container {
    position: relative;
    width: 400rpx;
    height: 400rpx;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .pouch-bag {
    width: 300rpx;
    height: 300rpx;
    border-radius: 50% 50% 40% 40%;
    position: relative;
    box-shadow: 0 20rpx 60rpx rgba(0, 0, 0, 0.4);
    animation: pouchPulse 2s ease-in-out infinite;

    &::before {
      content: '';
      position: absolute;
      top: -20rpx;
      left: 50%;
      transform: translateX(-50%);
      width: 120rpx;
      height: 60rpx;
      background: rgba(0, 0, 0, 0.3);
      border-radius: 50%;
    }
  }

  .pouch-shine {
    position: absolute;
    top: 20%;
    left: 20%;
    width: 60rpx;
    height: 40rpx;
    background: rgba(255, 255, 255, 0.3);
    border-radius: 50%;
    transform: rotate(-30deg);
  }

  .pouch-knot {
    position: absolute;
    top: -30rpx;
    left: 50%;
    transform: translateX(-50%);
    width: 100rpx;
    height: 100rpx;

    .knot-thread {
      position: absolute;
      width: 80rpx;
      height: 8rpx;
      background: linear-gradient(90deg, #d4af37, #ffd700, #d4af37);
      border-radius: 4rpx;
      top: 50%;
      left: 50%;
      transform-origin: center;

      &:first-child {
        transform: translate(-50%, -50%) rotate(45deg);
      }

      &:nth-child(2) {
        transform: translate(-50%, -50%) rotate(-45deg);
      }
    }

    .knot-bow {
      position: absolute;
      top: 10rpx;
      left: 50%;
      transform: translateX(-50%);
      width: 60rpx;
      height: 30rpx;
      background: linear-gradient(180deg, #ffd700, #d4af37);
      border-radius: 50%;
      animation: bowWiggle 1s ease-in-out infinite;
    }
  }

  .pouch-label {
    position: absolute;
    bottom: 40rpx;
    left: 50%;
    transform: translateX(-50%);
    padding: 16rpx 32rpx;
    background: rgba(0, 0, 0, 0.5);
    border-radius: 32rpx;

    .label-text {
      color: #fff;
      font-size: 28rpx;
      font-weight: 600;
    }
  }

  .stage-text {
    position: absolute;
    bottom: 20%;
    color: rgba(255, 255, 255, 0.6);
    font-size: 28rpx;
    animation: textPulse 1.5s ease-in-out infinite;
  }
}

@keyframes pouchPulse {
  0%, 100% { transform: scale(1); }
  50% { transform: scale(1.05); }
}

@keyframes bowWiggle {
  0%, 100% { transform: translateX(-50%) rotate(-5deg); }
  50% { transform: translateX(-50%) rotate(5deg); }
}

@keyframes textPulse {
  0%, 100% { opacity: 0.4; }
  50% { opacity: 1; }
}

// Scroll phase
.scroll {
  .scroll-container {
    display: flex;
    align-items: center;
    width: 80%;
    max-width: 600rpx;
    height: 200rpx;
    position: relative;
  }

  .scroll-pole {
    width: 20rpx;
    height: 200rpx;
    background: linear-gradient(90deg, #8b4513, #d2691e, #8b4513);
    border-radius: 10rpx;
    z-index: 2;

    &.left {
      border-radius: 10rpx 0 0 10rpx;
    }

    &.right {
      border-radius: 0 10rpx 10rpx 0;
    }
  }

  .scroll-paper {
    flex: 1;
    height: 180rpx;
    background: #fff8e7;
    animation: scrollExpand 600ms ease-out forwards;
  }

  .scroll-content {
    width: 100%;
    height: 100%;
    border-top: 4rpx solid #d4af37;
    border-bottom: 4rpx solid #d4af37;
  }
}

@keyframes scrollExpand {
  from { width: 0; }
  to { width: 100%; }
}

// Content phase
.content-phase {
  padding: 60rpx 40rpx;
  align-items: stretch;
  justify-content: flex-start;

  &.complete {
    padding-bottom: 160rpx;
  }
}

.content-header {
  text-align: center;
  margin-bottom: 48rpx;
  animation: fadeInDown 400ms ease-out;
}

.rarity-badge {
  display: inline-block;
  padding: 12rpx 32rpx;
  border-radius: 32rpx;
  color: #fff;
  font-size: 24rpx;
  font-weight: 600;
  margin-bottom: 24rpx;
}

.pouch-title {
  display: block;
  font-size: 48rpx;
  font-weight: 700;
  color: #fff;
  margin-bottom: 16rpx;
}

.pouch-meta {
  font-size: 26rpx;
  color: rgba(255, 255, 255, 0.5);
}

.content-body {
  flex: 1;
  overflow-y: auto;
}

.section {
  background: rgba(255, 255, 255, 0.95);
  border-radius: 24rpx;
  padding: 32rpx;
  margin-bottom: 32rpx;
  animation: fadeInUp 400ms ease-out;
}

.section-title {
  display: block;
  font-size: 32rpx;
  font-weight: 600;
  color: #333;
  margin-bottom: 24rpx;
}

.section-list {
  display: flex;
  flex-direction: column;
  gap: 20rpx;
}

.list-item {
  display: flex;
  align-items: flex-start;
  gap: 16rpx;
  opacity: 0;
  transform: translateY(20rpx);
  transition: all 300ms ease-out;

  &.revealed {
    opacity: 1;
    transform: translateY(0);
  }

  .item-num {
    width: 48rpx;
    height: 48rpx;
    line-height: 48rpx;
    text-align: center;
    background: #E6A23C;
    color: #fff;
    border-radius: 50%;
    font-size: 24rpx;
    font-weight: 600;
    flex-shrink: 0;
  }

  .tip-icon {
    width: 48rpx;
    height: 48rpx;
    line-height: 48rpx;
    text-align: center;
    color: #E6A23C;
    font-size: 28rpx;
    flex-shrink: 0;
  }

  .item-text {
    flex: 1;
    font-size: 28rpx;
    color: #555;
    line-height: 1.6;
    padding-top: 8rpx;
  }
}

.tips-section {
  background: #f8f9fa;
}

.egg-section {
  opacity: 0;
  transform: scale(0.9);
  transition: all 500ms ease-out;

  &.revealed {
    opacity: 1;
    transform: scale(1);
  }
}

.egg-container {
  background: linear-gradient(135deg, #FFF8E7 0%, #ffe4a1 100%);
  border-radius: 24rpx;
  padding: 48rpx;
  text-align: center;
  border: 2rpx solid #E6A23C;
}

.egg-icon {
  font-size: 64rpx;
  display: block;
  margin-bottom: 16rpx;
}

.egg-title {
  display: block;
  font-size: 28rpx;
  color: #E6A23C;
  font-weight: 600;
  margin-bottom: 16rpx;
}

.egg-content {
  font-size: 28rpx;
  color: #666;
  font-style: italic;
  line-height: 1.6;
}

// Actions
.actions {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(10px);
  padding: 24rpx 40rpx 48rpx;
  display: flex;
  gap: 24rpx;
  animation: slideUp 300ms ease-out;
}

.action-btn {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 120rpx;
  background: #f5f5f5;
  border-radius: 16rpx;
  gap: 8rpx;

  &.share {
    background: #e6f7ff;
  }

  &.primary {
    background: #E6A23C;
    flex: 1.5;

    .btn-text {
      color: #fff;
      font-weight: 600;
    }
  }
}

.btn-icon {
  font-size: 40rpx;
}

.btn-text {
  font-size: 26rpx;
  color: #666;
}

// Skip button
.skip-container {
  position: absolute;
  top: 60rpx;
  right: 40rpx;
  padding: 16rpx 32rpx;
  background: rgba(255, 255, 255, 0.2);
  border-radius: 32rpx;
  z-index: 100;
}

.skip-text {
  font-size: 24rpx;
  color: rgba(255, 255, 255, 0.8);
}

// Click overlay for stage
.click-overlay {
  position: absolute;
  inset: 0;
  z-index: 50;
}

// Animations
@keyframes fadeInDown {
  from {
    opacity: 0;
    transform: translateY(-20rpx);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@keyframes fadeInUp {
  from {
    opacity: 0;
    transform: translateY(20rpx);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@keyframes slideUp {
  from {
    transform: translateY(100%);
  }
  to {
    transform: translateY(0);
  }
}
</style>
