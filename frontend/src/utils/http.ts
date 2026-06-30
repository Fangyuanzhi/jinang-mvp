// Shared HTTP client wrapping uni.request. Auto-attaches JWT.
import { useUserStore } from '@/stores/user'

const BASE_URL = import.meta.env.VITE_API_BASE || '/api/v1'

export interface ApiResult<T> {
  code: number
  msg: string
  data: T
}

export async function request<T = any>(opts: UniApp.RequestOptions): Promise<T> {
  const user = useUserStore()
  const header: Record<string, string> = { 'Content-Type': 'application/json', ...(opts.header as any) }
  if (user.token) header.Authorization = `Bearer ${user.token}`
  const res = await uni.request({ ...opts, url: BASE_URL + opts.url, header }) as UniApp.RequestSuccessCallbackResult
  const body = res.data as ApiResult<T>
  if (body.code !== 0) {
    throw new Error(body.msg || 'request failed')
  }
  return body.data
}

export const http = {
  get: <T = any>(url: string, data?: any) => request<T>({ url, method: 'GET', data }),
  post: <T = any>(url: string, data?: any) => request<T>({ url, method: 'POST', data }),
  put: <T = any>(url: string, data?: any) => request<T>({ url, method: 'PUT', data }),
  del: <T = any>(url: string, data?: any) => request<T>({ url, method: 'DELETE', data }),
}
