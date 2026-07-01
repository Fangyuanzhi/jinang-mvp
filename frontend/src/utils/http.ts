// Shared HTTP client wrapping uni.request. Auto-attaches JWT, unwraps the
// {code,msg,data} envelope, and redirects to login on 401.
import { useUserStore } from '@/stores/user'

const BASE_URL = import.meta.env.VITE_API_BASE || '/api/v1'

export interface ApiResult<T> {
  code: number
  msg: string
  data: T
}

export class ApiError extends Error {
  code: number
  status: number
  constructor(code: number, msg: string, status = 200) {
    super(msg)
    this.code = code
    this.status = status
  }
}

function onUnauthorized() {
  const user = useUserStore()
  user.clear()
  // Avoid redirect loop if already on login page.
  const pages = getCurrentPages()
  const cur = pages[pages.length - 1]
  if (cur && cur.route !== 'pages/login/index') {
    uni.reLaunch({ url: '/pages/login/index' })
  }
}

export async function request<T = any>(opts: UniApp.RequestOptions): Promise<T> {
  const user = useUserStore()
  const header: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(opts.header as any),
  }
  if (user.token) header.Authorization = `Bearer ${user.token}`

  const res = await uni.request({ ...opts, url: BASE_URL + opts.url, header }) as UniApp.RequestSuccessCallbackResult

  // 401: token missing/invalid/revoked — clear and bounce to login.
  if (res.statusCode === 401) {
    const body = (res.data || {}) as ApiResult<unknown>
    onUnauthorized()
    throw new ApiError(body.code || 4010, body.msg || '未登录', 401)
  }

  // 429 / 5xx: surface as errors with the envelope code/msg.
  if (res.statusCode >= 400) {
    const body = (res.data || {}) as ApiResult<unknown>
    throw new ApiError(body.code, body.msg || '请求失败', res.statusCode)
  }

  const body = res.data as ApiResult<T>
  if (body.code !== 0) {
    throw new ApiError(body.code, body.msg || '请求失败')
  }
  return body.data
}

export const http = {
  get: <T = any>(url: string, data?: any) => request<T>({ url, method: 'GET', data }),
  post: <T = any>(url: string, data?: any) => request<T>({ url, method: 'POST', data }),
  put: <T = any>(url: string, data?: any) => request<T>({ url, method: 'PUT', data }),
  del: <T = any>(url: string, data?: any) => request<T>({ url, method: 'DELETE', data }),
}
