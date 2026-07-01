<script setup lang="ts">
import { ref } from 'vue'
import { useUserStore } from '@/stores/user'
import { http, ApiError } from '@/utils/http'
import type { UserProfile } from '@/stores/user'
import { mergeGuestData } from '@/utils/guest-merge'

const emit = defineEmits<{ (e: 'bound', profile: UserProfile): void; (e: 'cancel'): void }>()

const user = useUserStore()
const phone = ref('')
const code = ref('')
const countdown = ref(0)
const submitting = ref(false)
const errorMsg = ref('')
let timer: ReturnType<typeof setInterval> | null = null

async function sendCode() {
  if (!/^1\d{10}$/.test(phone.value)) {
    errorMsg.value = '请输入正确的手机号'
    return
  }
  errorMsg.value = ''
  try {
    await http.post('/auth/sms/send', { phone: phone.value })
    countdown.value = 60
    timer = setInterval(() => {
      countdown.value -= 1
      if (countdown.value <= 0 && timer) { clearInterval(timer); timer = null }
    }, 1000)
  } catch (e) {
    errorMsg.value = e instanceof ApiError ? e.message : '发送失败'
  }
}

async function bind() {
  submitting.value = true
  errorMsg.value = ''
  try {
    const profile = await http.post<UserProfile>('/auth/bind/phone', {
      phone: phone.value,
      code: code.value,
    })
    user.setProfile(profile)
    // Bind success: push any guest-local contacts/nodes to the cloud.
    await mergeGuestData()
    emit('bound', profile)
  } catch (e) {
    errorMsg.value = e instanceof ApiError ? e.message : '绑定失败'
  } finally {
    submitting.value = false
  }
}

function cancel() {
  emit('cancel')
}
</script>

<template>
  <view class="mask" @tap.self="cancel">
    <view class="sheet">
      <text class="title">绑定手机号</text>
      <text class="hint">绑定后可跨端同步联系人与锦囊</text>
      <view class="row">
        <input v-model="phone" class="input" type="number" maxlength="11" placeholder="手机号" />
      </view>
      <view class="row code-row">
        <input v-model="code" class="input" type="number" maxlength="6" placeholder="验证码" />
        <button class="code-btn" :disabled="countdown > 0" @tap="sendCode">
          {{ countdown > 0 ? `${countdown}s` : '获取验证码' }}
        </button>
      </view>
      <text v-if="errorMsg" class="error">{{ errorMsg }}</text>
      <view class="actions">
        <button class="ghost" @tap="cancel">稍后</button>
        <button class="primary" :disabled="submitting" @tap="bind">
          {{ submitting ? '绑定中…' : '确认绑定' }}
        </button>
      </view>
    </view>
  </view>
</template>

<style lang="scss" scoped>
.mask { position: fixed; inset: 0; background: rgba(0,0,0,0.5); display: flex; align-items: center; justify-content: center; z-index: 998; }
.sheet { width: 620rpx; background: #fff; border-radius: 16rpx; padding: 40rpx; }
.title { display: block; font-size: 34rpx; font-weight: 700; }
.hint { display: block; color: #999; font-size: 24rpx; margin: 8rpx 0 24rpx; }
.row { margin-bottom: 24rpx; }
.input { width: 100%; height: 88rpx; padding: 0 24rpx; border: 1px solid #e6e6e6; border-radius: 12rpx; box-sizing: border-box; }
.code-row { display: flex; align-items: center; }
.code-row .input { flex: 1; }
.code-btn { width: 220rpx; margin-left: 16rpx; height: 88rpx; line-height: 88rpx; font-size: 26rpx; background: #f5f5f5; }
.error { display: block; color: #e54d42; font-size: 24rpx; margin-bottom: 16rpx; }
.actions { display: flex; gap: 24rpx; margin-top: 8rpx; }
.actions button { flex: 1; height: 80rpx; line-height: 80rpx; border-radius: 12rpx; font-size: 28rpx; }
.primary { background: #E6A23C; color: #fff; }
.ghost { background: #f5f5f5; color: #666; }
</style>
