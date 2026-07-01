<script setup lang="ts">
import { ref, computed } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { useUserStore } from '@/stores/user'
import { http, ApiError } from '@/utils/http'
import { addGuestContact } from '@/utils/guest-contacts'
import type { GuestContact } from '@/utils/guest-contacts'

const user = useUserStore()

const id = ref<number | null>(null)
const name = ref('')
const relation = ref('')
const birthdayType = ref<'solar' | 'lunar'>('solar')
const birthday = ref('')
const anniversary = ref('')
const tags = ref('')
const budgetMin = ref<number | undefined>(undefined)
const budgetMax = ref<number | undefined>(undefined)
const notifyEnabled = ref(true)
const submitting = ref(false)
const errorMsg = ref('')
const hint = ref('')

const isEdit = computed(() => id.value != null)

interface ContactDetail {
  id: number
  name: string
  relation?: string
  birthday_type?: string
  birthday?: string
  anniversary?: string
  tags?: string
  budget_min?: number
  budget_max?: number
  notify_enabled?: boolean
}

onLoad((q: Record<string, string> = {}) => {
  if (q.id) {
    id.value = Number(q.id)
    load()
  } else if (q.relation) {
    relation.value = decodeURIComponent(q.relation)
  }
})

async function load() {
  if (id.value == null) return
  try {
    const r = await http.get<{ item: ContactDetail }>(`/contacts/${id.value}`)
    apply(r.item)
  } catch (e) {
    errorMsg.value = e instanceof ApiError ? e.message : '加载失败'
  }
}

function apply(c: ContactDetail) {
  name.value = c.name || ''
  relation.value = c.relation || ''
  birthdayType.value = (c.birthday_type as 'solar' | 'lunar') || 'solar'
  birthday.value = c.birthday || ''
  anniversary.value = c.anniversary || ''
  tags.value = c.tags || ''
  budgetMin.value = c.budget_min || undefined
  budgetMax.value = c.budget_max || undefined
  notifyEnabled.value = c.notify_enabled !== false
}

function payload() {
  return {
    name: name.value,
    relation: relation.value,
    birthday_type: birthdayType.value,
    birthday: birthday.value,
    anniversary: anniversary.value,
    tags: tags.value,
    budget_min: budgetMin.value || 0,
    budget_max: budgetMax.value || 0,
    notify_enabled: notifyEnabled.value,
  }
}

async function save() {
  if (!name.value) {
    errorMsg.value = '姓名不能为空'
    return
  }
  errorMsg.value = ''
  submitting.value = true

  // Guest: store locally; merged on phone bind.
  if (!user.isLoggedIn) {
    addGuestContact(payload() as GuestContact)
    submitting.value = false
    uni.showToast({ title: '已暂存，绑定后同步', icon: 'success' })
    setTimeout(() => uni.navigateBack(), 600)
    return
  }

  try {
    if (isEdit.value) {
      await http.put(`/contacts/${id.value}`, payload())
    } else {
      const r = await http.post<{ hint?: string }>(`/contacts`, payload())
      hint.value = r.hint || ''
    }
    submitting.value = false
    uni.showToast({ title: isEdit.value ? '已更新' : '已保存', icon: 'success' })
    if (hint.value) {
      setTimeout(() => uni.showToast({ title: hint.value, icon: 'none', duration: 3000 }), 800)
    }
    setTimeout(() => uni.navigateBack(), 700)
  } catch (e) {
    submitting.value = false
    errorMsg.value = e instanceof ApiError ? e.message : '保存失败'
  }
}
</script>

<template>
  <view class="page">
    <view class="card">
      <view class="field">
        <text class="label">姓名</text>
        <input v-model="name" class="input" placeholder="如：妈妈" maxlength="32" />
      </view>

      <view class="field">
        <text class="label">关系</text>
        <input v-model="relation" class="input" placeholder="如：父 / 母 / 伴侣 / 挚友" maxlength="16" />
      </view>

      <view class="field">
        <text class="label">生日类型</text>
        <view class="seg">
          <text :class="['seg-item', birthdayType === 'solar' ? 'on' : '']" @tap="birthdayType = 'solar'">公历</text>
          <text :class="['seg-item', birthdayType === 'lunar' ? 'on' : '']" @tap="birthdayType = 'lunar'">农历</text>
        </view>
      </view>

      <view class="field">
        <text class="label">生日</text>
        <picker mode="date" :value="birthday" @change="(e: any) => (birthday = e.detail.value)">
          <view class="picker">{{ birthday || '选择日期' }}</view>
        </picker>
      </view>

      <view class="field">
        <text class="label">纪念日</text>
        <picker mode="date" :value="anniversary" @change="(e: any) => (anniversary = e.detail.value)">
          <view class="picker">{{ anniversary || '可选' }}</view>
        </picker>
      </view>

      <view class="field">
        <text class="label">标签</text>
        <input v-model="tags" class="input" placeholder="逗号分隔，如：家人,重要" maxlength="256" />
      </view>

      <view class="field row2">
        <view class="half">
          <text class="label">预算下限</text>
          <input v-model="budgetMin" class="input" type="number" placeholder="0" />
        </view>
        <view class="half">
          <text class="label">预算上限</text>
          <input v-model="budgetMax" class="input" type="number" placeholder="0" />
        </view>
      </view>

      <view class="field switch-field">
        <text class="label">提醒开关</text>
        <switch :checked="notifyEnabled" @change="(e: any) => (notifyEnabled = e.detail.value)" />
      </view>
    </view>

    <button class="primary" :disabled="submitting" @tap="save">
      {{ submitting ? '保存中…' : isEdit ? '保存修改' : '添加联系人' }}
    </button>
    <text v-if="errorMsg" class="error">{{ errorMsg }}</text>
  </view>
</template>

<style lang="scss" scoped>
.page { padding: 32rpx; min-height: 100vh; box-sizing: border-box; }
.card { background: #fff; border-radius: 16rpx; padding: 16rpx 24rpx; }
.field { padding: 20rpx 0; border-bottom: 1px solid #f5f5f5; }
.field:last-child { border-bottom: none; }
.label { display: block; font-size: 24rpx; color: #999; margin-bottom: 12rpx; }
.input { width: 100%; height: 72rpx; padding: 0 16rpx; border: 1px solid #eee; border-radius: 10rpx; box-sizing: border-box; font-size: 28rpx; }
.picker { height: 72rpx; line-height: 72rpx; padding: 0 16rpx; border: 1px solid #eee; border-radius: 10rpx; color: #555; font-size: 28rpx; }
.seg { display: flex; border: 1px solid #eee; border-radius: 10rpx; overflow: hidden; }
.seg-item { flex: 1; text-align: center; height: 72rpx; line-height: 72rpx; font-size: 26rpx; color: #666; }
.seg-item.on { background: #E6A23C; color: #fff; }
.row2 { display: flex; gap: 24rpx; }
.half { flex: 1; }
.switch-field { display: flex; align-items: center; justify-content: space-between; }
.switch-field .label { margin-bottom: 0; }
.primary { width: 100%; margin-top: 32rpx; height: 96rpx; line-height: 96rpx; background: #E6A23C; color: #fff; border-radius: 12rpx; font-size: 32rpx; }
.error { display: block; margin-top: 24rpx; color: #e54d42; text-align: center; }
</style>
