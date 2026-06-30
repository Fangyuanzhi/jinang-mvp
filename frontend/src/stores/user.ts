import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useUserStore = defineStore('user', () => {
  const token = ref<string>(uni.getStorageSync('token') || '')
  const profile = ref<any>(uni.getStorageSync('profile') || null)

  function setToken(t: string) {
    token.value = t
    uni.setStorageSync('token', t)
  }
  function setProfile(p: any) {
    profile.value = p
    uni.setStorageSync('profile', p)
  }
  function clear() {
    token.value = ''
    profile.value = null
    uni.removeStorageSync('token')
    uni.removeStorageSync('profile')
  }
  return { token, profile, setToken, setProfile, clear }
})
