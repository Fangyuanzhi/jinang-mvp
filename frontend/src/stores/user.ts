import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { http } from '@/utils/http'

export interface UserProfile {
  id: number
  phone: string
  wx_open_id?: string
  nickname: string
  avatar: string
  status: number
  free_quota: number
  invite_code: string
  invited_by?: string
  phone_bound: boolean
  wx_bound: boolean
}

const TOKEN_KEY = 'token'
const PROFILE_KEY = 'profile'

export const useUserStore = defineStore('user', () => {
  const token = ref<string>(uni.getStorageSync(TOKEN_KEY) || '')
  const profile = ref<UserProfile | null>(uni.getStorageSync(PROFILE_KEY) || null)

  const isLoggedIn = computed(() => !!token.value)
  const isPhoneBound = computed(() => !!profile.value?.phone_bound)

  function setToken(t: string) {
    token.value = t
    uni.setStorageSync(TOKEN_KEY, t)
  }

  function setProfile(p: UserProfile) {
    profile.value = p
    uni.setStorageSync(PROFILE_KEY, p)
  }

  async function fetchMe() {
    if (!token.value) return null
    const me = await http.get<UserProfile>('/auth/me')
    setProfile(me)
    return me
  }

  function clear() {
    token.value = ''
    profile.value = null
    uni.removeStorageSync(TOKEN_KEY)
    uni.removeStorageSync(PROFILE_KEY)
  }

  return { token, profile, isLoggedIn, isPhoneBound, setToken, setProfile, fetchMe, clear }
})
