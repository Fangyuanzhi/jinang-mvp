<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { useUserStore } from '@/stores/user'
import { http, ApiError } from '@/utils/http'
import { getGuestContacts } from '@/utils/guest-contacts'
import QuickAddGuide from '@/components/QuickAddGuide.vue'

const user = useUserStore()
const items = ref<any[]>([])
const loading = ref(false)
const errorMsg = ref('')

async function load() {
  loading.value = true
  errorMsg.value = ''
  // Guest: show local cache only.
  if (!user.isLoggedIn) {
    items.value = getGuestContacts().map((c, i) => ({ id: -(i + 1), ...c }))
    loading.value = false
    return
  }
  try {
    const r = await http.get<{ items: any[] }>('/contacts')
    items.value = r.items || []
  } catch (e) {
    errorMsg.value = e instanceof ApiError ? e.message : '加载失败'
  } finally {
    loading.value = false
  }
}

onMounted(load)
onShow(load)

function goEdit(id?: number, relation?: string) {
  const q = id ? `?id=${id}` : relation ? `?relation=${encodeURIComponent(relation)}` : ''
  uni.navigateTo({ url: `/pages/contacts/edit${q}` })
}

async function remove(id: number) {
  if (id < 0) return // guest-local; handled by bind merge, skip here
  const res = await uni.showModal({ title: '确认删除？', content: '删除后不可恢复' })
  if (!res.confirm) return
  try {
    await http.del(`/contacts/${id}`)
    await load()
  } catch (e) {
    uni.showToast({ title: '删除失败', icon: 'none' })
  }
}
</script>

<template>
  <view class="page">
    <view v-if="!items.length && !loading" class="empty-wrap">
      <QuickAddGuide @pick="(r) => goEdit(undefined, r)" />
    </view>

    <view v-else class="list">
      <view v-for="c in items" :key="c.id" class="item" @tap="goEdit(c.id > 0 ? c.id : undefined)">
        <view class="info">
          <text class="name">{{ c.name }}</text>
          <text class="meta">
            {{ c.relation ? c.relation + ' · ' : '' }}{{ c.birthday_type === 'lunar' ? '农历' : '公历' }} {{ c.birthday || '未填生日' }}
          </text>
          <text v-if="c.tags" class="tags">{{ c.tags }}</text>
        </view>
        <text v-if="c.id > 0" class="del" @tap.stop="remove(c.id)">删除</text>
      </view>
    </view>

    <button class="primary" @tap="goEdit()">+ 添加联系人</button>
    <text v-if="errorMsg" class="error">{{ errorMsg }}</text>
  </view>
</template>

<style lang="scss" scoped>
.page { padding: 32rpx; min-height: 100vh; box-sizing: border-box; }
.empty-wrap { margin-bottom: 32rpx; }
.list { margin-bottom: 32rpx; }
.item { display: flex; align-items: center; justify-content: space-between; background: #fff; border-radius: 12rpx; padding: 24rpx; margin-bottom: 16rpx; }
.info { display: flex; flex-direction: column; }
.name { font-size: 32rpx; font-weight: 600; }
.meta { color: #999; font-size: 24rpx; margin-top: 6rpx; }
.tags { color: #E6A23C; font-size: 22rpx; margin-top: 6rpx; }
.del { color: #e54d42; font-size: 24rpx; }
.primary { width: 100%; height: 96rpx; line-height: 96rpx; background: #E6A23C; color: #fff; border-radius: 12rpx; }
.error { display: block; text-align: center; color: #e54d42; margin-top: 16rpx; }
</style>
