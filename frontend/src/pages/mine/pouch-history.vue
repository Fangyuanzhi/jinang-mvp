<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { http, ApiError } from '@/utils/http'

interface PouchItem {
  id: number
  kind: string
  title: string
  rarity: string
  status: string
  for_date?: string
  opened_at?: string
  is_favorite: boolean
}

const pouches = ref<PouchItem[]>([])
const loading = ref(false)
const page = ref(1)
const hasMore = ref(true)
const activeFilter = ref('')

function goBack() {
  uni.navigateBack()
}

async function loadPouches(append = false) {
  if (loading.value) return
  loading.value = true
  try {
    const r = await http.get<{ items: PouchItem[]; total: number }>(
      `/user/pouches?page=${page.value}&kind=${activeFilter.value}`
    )
    if (append) {
      pouches.value.push(...r.items)
    } else {
      pouches.value = r.items
    }
    hasMore.value = r.items.length === 20
  } catch (e) {
    uni.showToast({ title: '加载失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}

async function toggleFavorite(item: PouchItem) {
  try {
    const r = await http.post<{ is_favorite: boolean }>(`/user/pouches/${item.id}/favorite`, {})
    item.is_favorite = r.is_favorite
    uni.showToast({ title: r.is_favorite ? '已收藏' : '已取消收藏', icon: 'success' })
  } catch (e) {
    uni.showToast({ title: '操作失败', icon: 'none' })
  }
}

async function deletePouch(item: PouchItem, index: number) {
  const res = await uni.showModal({
    title: '确认删除',
    content: '删除后无法恢复，确定要删除吗？'
  })
  if (!res.confirm) return

  try {
    await http.del(`/user/pouches/${item.id}`)
    pouches.value.splice(index, 1)
    uni.showToast({ title: '已删除', icon: 'success' })
  } catch (e) {
    uni.showToast({ title: '删除失败', icon: 'none' })
  }
}

function openPouch(item: PouchItem) {
  uni.navigateTo({ url: `/pages/unbox/index?id=${item.id}` })
}

function filterPouches(kind: string) {
  activeFilter.value = kind
  page.value = 1
  loadPouches()
}

function loadMore() {
  if (!hasMore.value || loading.value) return
  page.value++
  loadPouches(true)
}

function formatDate(dateStr: string): string {
  return new Date(dateStr).toLocaleDateString()
}

onMounted(() => {
  loadPouches()
})
</script>

<template>
  <view class="page">
    <view class="header">
      <text class="back" @tap="goBack">‹</text>
      <text class="title">锦囊历史</text>
      <view class="placeholder"></view>
    </view>

    <view class="filter-bar">
      <view :class="['filter-item', { active: activeFilter === '' }]" @tap="filterPouches('')">全部</view>
      <view :class="['filter-item', { active: activeFilter === 'daily' }]" @tap="filterPouches('daily')">日常</view>
      <view :class="['filter-item', { active: activeFilter === 'special' }]" @tap="filterPouches('special')">专项</view>
      <view :class="['filter-item', { active: activeFilter === 'node' }]" @tap="filterPouches('node')">节点</view>
    </view>

    <scroll-view scroll-y class="list-container" @scrolltolower="loadMore">
      <view v-if="pouches.length === 0 && !loading" class="empty">
        <text class="empty-icon">📦</text>
        <text class="empty-text">暂无锦囊记录</text>
      </view>

      <view class="pouch-list">
        <view v-for="(item, index) in pouches" :key="item.id" class="pouch-item">
          <view class="pouch-main" @tap="openPouch(item)">
            <view class="pouch-info">
              <text class="pouch-title">{{ item.title }}</text>
              <view class="pouch-meta">
                <text :class="['kind-tag', item.kind]">{{ item.kind === 'daily' ? '日常' : item.kind === 'special' ? '专项' : '节点' }}</text>
                <text :class="['rarity-tag', item.rarity]">{{ item.rarity === 'normal' ? '普通' : item.rarity === 'rare' ? '稀有' : '限定' }}</text>
                <text v-if="item.for_date" class="date-tag">{{ formatDate(item.for_date) }}</text>
              </view>
            </view>
            <view class="pouch-status" :class="item.status">
              {{ item.status === 'pending' ? '待拆' : item.status === 'opened' ? '已拆' : '已归档' }}
            </view>
          </view>
          <view class="pouch-actions">
            <text class="action-icon" :class="{ active: item.is_favorite }" @tap="toggleFavorite(item)">
              {{ item.is_favorite ? '⭐' : '☆' }}
            </text>
            <text class="action-icon delete" @tap="deletePouch(item, index)">🗑️</text>
          </view>
        </view>
      </view>

      <view v-if="loading" class="loading">
        <text>加载中...</text>
      </view>

      <view v-if="!hasMore && pouches.length > 0" class="no-more">
        <text>没有更多了</text>
      </view>
    </scroll-view>
  </view>
</template>

<style lang="scss" scoped>
.page { min-height: 100vh; background: #f8f9fa; display: flex; flex-direction: column; }
.header {
  display: flex; align-items: center; justify-content: space-between;
  padding: 48rpx 32rpx 24rpx; background: #fff;
}
.back { font-size: 48rpx; color: #333; }
.title { font-size: 36rpx; font-weight: 600; }
.placeholder { width: 48rpx; }
.filter-bar {
  display: flex; gap: 16rpx; padding: 24rpx 32rpx; background: #fff;
}
.filter-item {
  padding: 16rpx 32rpx; background: #f5f5f5; border-radius: 32rpx;
  font-size: 28rpx; color: #666;
}
.filter-item.active { background: #E6A23C; color: #fff; }
.list-container { flex: 1; padding: 24rpx; }
.empty { text-align: center; padding: 96rpx 0; }
.empty-icon { font-size: 96rpx; display: block; margin-bottom: 24rpx; }
.empty-text { font-size: 30rpx; color: #999; }
.pouch-list { display: flex; flex-direction: column; gap: 24rpx; }
.pouch-item {
  background: #fff; border-radius: 16rpx; overflow: hidden;
}
.pouch-main {
  display: flex; align-items: center; justify-content: space-between;
  padding: 32rpx;
}
.pouch-info { flex: 1; }
.pouch-title { display: block; font-size: 32rpx; color: #333; margin-bottom: 16rpx; }
.pouch-meta { display: flex; align-items: center; gap: 16rpx; flex-wrap: wrap; }
.kind-tag {
  padding: 8rpx 16rpx; border-radius: 8rpx; font-size: 24rpx;
}
.kind-tag.daily { background: #FFF8E7; color: #E6A23C; }
.kind-tag.special { background: #e6f7ff; color: #1890ff; }
.kind-tag.node { background: #f6ffed; color: #52c41a; }
.rarity-tag { font-size: 24rpx; }
.rarity-tag.normal { color: #999; }
.rarity-tag.rare { color: #E6A23C; }
.rarity-tag.limited { color: #e54d42; }
.date-tag { font-size: 24rpx; color: #999; }
.pouch-status {
  padding: 16rpx 24rpx; border-radius: 12rpx; font-size: 26rpx;
}
.pouch-status.pending { background: #FFF8E7; color: #E6A23C; }
.pouch-status.opened { background: #f6ffed; color: #52c41a; }
.pouch-status.archived { background: #f5f5f5; color: #999; }
.pouch-actions {
  display: flex; align-items: center; gap: 32rpx;
  padding: 24rpx 32rpx; border-top: 1px solid #f5f5f5;
}
.action-icon { font-size: 40rpx; }
.action-icon.active { color: #E6A23C; }
.action-icon.delete { color: #e54d42; }
.loading, .no-more { text-align: center; padding: 48rpx; }
.loading text, .no-more text { font-size: 28rpx; color: #999; }
</style>
