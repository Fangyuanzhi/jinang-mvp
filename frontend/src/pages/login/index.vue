<script setup lang="ts">
import { ref } from 'vue'
import { useUserStore } from '@/stores/user'
import { http, ApiError } from '@/utils/http'
import type { UserProfile } from '@/stores/user'

const user = useUserStore()
const emitting = ref(false)
const errorMsg = ref('')

interface AuthResult { token: string; profile: UserProfile }

function fail(e: unknown) {
  errorMsg.value = e instanceof ApiError ? e.message : '登录失败，请重试'
  emitting.value = false
}

function onLoggedIn(res: AuthResult) {
  user.setToken(res.token)
  user.setProfile(res.profile)
  emitting.value = false
  uni.switchTab({ url: '/pages/index/index' })
}

// ---- WeChat mini-program: wx.login -> code -> /auth/wx/mp/login ----
// #ifdef MP-WEIXIN
async function mpLogin() {
  emitting.value = true
  errorMsg.value = ''
  try {
    const { code } = await uni.login({ provider: 'weixin' })
    if (!code) throw new ApiError(0, '未获取到 code')
    const res = await http.post<AuthResult>('/auth/wx/mp/login', { code })
    onLoggedIn(res)
  } catch (e) {
    fail(e)
  }
}
// #endif

// ---- H5: phone + SMS code, or WeChat scan ----
// #ifdef H5
const phone = ref('')
const code = ref('')
const countdown = ref(0)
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
      if (countdown.value <= 0 && timer) {
        clearInterval(timer)
        timer = null
      }
    }, 1000)
  } catch (e) {
    fail(e)
  }
}

async function smsLogin() {
  emitting.value = true
  errorMsg.value = ''
  try {
    const res = await http.post<AuthResult>('/auth/sms/login', {
      phone: phone.value,
      code: code.value,
    })
    onLoggedIn(res)
  } catch (e) {
    fail(e)
  }
}

async function wxScan() {
  errorMsg.value = ''
  try {
    const r = await http.post<{ url: string }>('/auth/wx/h5/qrcode', {})
    if (r.url) window.location.href = r.url
  } catch (e) {
    fail(e)
  }
}
// #endif
</script>

<template>
  <view class="page">
    <view class="hero">
      <text class="title">锦囊</text>
      <text class="sub">遇事不决，拆个锦囊</text>
    </view>

    <!-- WeChat mini-program: one-tap login -->
    <!-- #ifdef MP-WEIXIN -->
    <view class="block">
      <button class="primary" :disabled="emitting" @tap="mpLogin">
        {{ emitting ? '登录中…' : '微信一键登录' }}
      </button>
    </view>
    <!-- #endif -->

    <!-- H5: phone + SMS code -->
    <!-- #ifdef H5 -->
    <view class="block">
      <view class="row">
        <input v-model="phone" class="input" type="number" maxlength="11" placeholder="手机号" />
      </view>
      <view class="row code-row">
        <input v-model="code" class="input" type="number" maxlength="6" placeholder="验证码" />
        <button class="code-btn" :disabled="countdown > 0" @tap="sendCode">
          {{ countdown > 0 ? `${countdown}s` : '获取验证码' }}
        </button>
      </view>
      <button class="primary" :disabled="emitting" @tap="smsLogin">
        {{ emitting ? '登录中…' : '登录 / 注册' }}
      </button>
      <view class="divider"><text>或</text></view>
      <button class="ghost" @tap="wxScan">微信扫码登录</button>
    </view>
    <!-- #endif -->

    <text v-if="errorMsg" class="error">{{ errorMsg }}</text>
  </view>
</template>

<style lang="scss" scoped>
.page { padding: 64rpx 48rpx; min-height: 100vh; box-sizing: border-box; }
.hero { text-align: center; margin: 96rpx 0 64rpx; }
.title { font-size: 64rpx; font-weight: 700; }
.sub { display: block; margin-top: 16rpx; color: #888; }
.block { margin-top: 32rpx; }
.row { margin-bottom: 24rpx; }
.input { width: 100%; height: 88rpx; padding: 0 24rpx; border: 1px solid #e6e6e6; border-radius: 12rpx; box-sizing: border-box; }
.code-row { display: flex; align-items: center; }
.code-row .input { flex: 1; }
.code-btn { width: 220rpx; margin-left: 16rpx; height: 88rpx; line-height: 88rpx; font-size: 26rpx; background: #f5f5f5; }
.primary { width: 100%; height: 96rpx; line-height: 96rpx; background: #E6A23C; color: #fff; border-radius: 12rpx; font-size: 32rpx; }
.ghost { width: 100%; height: 88rpx; line-height: 88rpx; background: #fff; color: #07C160; border: 1px solid #07C160; border-radius: 12rpx; }
.divider { text-align: center; color: #bbb; margin: 32rpx 0; }
.error { display: block; margin-top: 24rpx; color: #e54d42; text-align: center; }
</style>
