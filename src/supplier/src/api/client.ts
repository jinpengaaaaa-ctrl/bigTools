import type { ApiResponse } from './types'

export class SupplierApiError extends Error {
  status?: number
  code?: number

  constructor(message: string, status?: number, code?: number) {
    super(message)
    this.name = 'SupplierApiError'
    this.status = status
    this.code = code
  }
}

interface RequestOptions {
  params?: Record<string, unknown>
  headers?: Record<string, string>
}

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || ''
const API_PREFIX = '/api/v1'
const SUPPLIER_TOKEN_KEY = 'supplier_token'
const SUPPLIER_PROFILE_KEY = 'supplier_profile'
const SUPPLIER_EXPIRES_KEY = 'supplier_token_expires_at'

export const supplierAuthStorage = {
  tokenKey: SUPPLIER_TOKEN_KEY,
  profileKey: SUPPLIER_PROFILE_KEY,
  expiresKey: SUPPLIER_EXPIRES_KEY,
  clear() {
    localStorage.removeItem(SUPPLIER_TOKEN_KEY)
    localStorage.removeItem(SUPPLIER_PROFILE_KEY)
    localStorage.removeItem(SUPPLIER_EXPIRES_KEY)
  },
}

function buildUrl(path: string, params?: Record<string, unknown>) {
  const url = `${API_BASE_URL}${API_PREFIX}${path}`
  if (!params) return url
  const search = new URLSearchParams()
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== null && value !== '') {
      search.set(key, String(value))
    }
  })
  const query = search.toString()
  return query ? `${url}?${query}` : url
}

function supplierStatusMessage(status?: string) {
  const map: Record<string, string> = {
    pending_review: '账号正在等待管理员审核，通过后才能登录',
    rejected: '账号审核未通过，请联系管理员确认原因',
    disabled: '账号已被禁用，请联系管理员',
  }
  return map[String(status || '')] || ''
}

function friendlyMessage(raw: string, status?: number, data?: unknown) {
  const message = String(raw || '').trim()
  const lower = message.toLowerCase()
  const payload = data && typeof data === 'object' ? data as Record<string, unknown> : {}
  const errorCode = String(payload.error || '').trim()
  const supplierStatus = String(payload.supplier_status || '').trim()
  if (errorCode === 'supplier_not_active') {
    return supplierStatusMessage(supplierStatus) || String(payload.message || '').trim() || '账号暂不可登录，请联系管理员'
  }
  if (status === 401) return '登录已失效，请重新登录'
  if (lower.includes('supplier registration is disabled')) {
    return '暂不开放自助注册，请联系管理员'
  }
  if (lower.includes('supplier portal is disabled') || lower.includes('after-sale is disabled')) {
    return '功能未启用，请联系管理员'
  }
  if (lower.includes('supplier is not active')) {
    return '账号未审核通过或已禁用，请联系管理员'
  }
  if (lower.includes('duplicate card secret')) {
    return '存在重复卡密，本批次未写入'
  }
  if (lower.includes('permission denied') || lower.includes('forbidden')) {
    return '没有权限执行该操作'
  }
  if (lower.includes('password_weak')) {
    return '密码强度不足，请使用更复杂的密码'
  }
  if (lower.includes('login_invalid')) {
    return '账号或密码错误'
  }
  if (lower.includes('username already exists')) {
    return '登录账号已存在'
  }
  if (lower.includes('email already exists')) {
    return '邮箱已存在'
  }
  if (lower.includes('phone already exists')) {
    return '手机号已存在'
  }
  if (lower.includes('not found')) {
    return '资源不存在或无权访问'
  }
  if (message) return message
  return status ? `请求失败（${status}）` : '请求失败'
}

async function request<T>(
  method: string,
  path: string,
  bodyOrOptions?: unknown,
  options?: RequestOptions,
): Promise<{ data: ApiResponse<T> }> {
  let body: unknown
  let opts: RequestOptions = {}
  if (method === 'GET' || method === 'DELETE') {
    opts = (bodyOrOptions || {}) as RequestOptions
  } else {
    body = bodyOrOptions
    opts = options || {}
  }

  const headers: Record<string, string> = { ...(opts.headers || {}) }
  const token = localStorage.getItem(SUPPLIER_TOKEN_KEY)
  if (token) {
    headers.Authorization = `Bearer ${token}`
  }
  if (body !== undefined) {
    headers['Content-Type'] = 'application/json'
  }

  let response: Response
  try {
    response = await fetch(buildUrl(path, opts.params), {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
    })
  } catch {
    throw new SupplierApiError('网络连接失败，请稍后重试')
  }

  let payload: ApiResponse<T> | null = null
  try {
    payload = await response.json()
  } catch {
    payload = null
  }

  if (!response.ok) {
    if (response.status === 401) {
      supplierAuthStorage.clear()
      if (!path.includes('/supplier/auth/')) {
        window.location.href = '/login'
      }
    }
    throw new SupplierApiError(friendlyMessage(payload?.msg || '', response.status, payload?.data), response.status, payload?.status_code)
  }

  if (!payload) {
    throw new SupplierApiError('接口响应为空')
  }

  if (typeof payload.status_code === 'number' && payload.status_code !== 0) {
    if (payload.status_code === 401) {
      supplierAuthStorage.clear()
      if (!path.includes('/supplier/auth/')) {
        window.location.href = '/login'
      }
    }
    throw new SupplierApiError(friendlyMessage(payload.msg, response.status, payload.data), response.status, payload.status_code)
  }

  return { data: payload }
}

export const supplierApi = {
  get: <T>(path: string, options?: RequestOptions) => request<T>('GET', path, options),
  post: <T>(path: string, body?: unknown, options?: RequestOptions) => request<T>('POST', path, body, options),
  delete: <T>(path: string, options?: RequestOptions) => request<T>('DELETE', path, options),
}
