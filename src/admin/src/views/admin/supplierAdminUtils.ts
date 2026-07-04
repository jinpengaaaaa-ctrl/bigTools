import type { AdminProduct, AdminSupplier } from '@/api/types'
import { getLocalizedText } from '@/utils/format'

export const ALL_VALUE = '__all__'
export const pageSizeOptions = [10, 20, 50, 100]

export interface PaginationState {
  page: number
  page_size: number
  total: number
  total_page: number
}

export const defaultPagination = (): PaginationState => ({
  page: 1,
  page_size: 20,
  total: 0,
  total_page: 1,
})

export const applyPagination = (target: PaginationState, pg?: Partial<PaginationState>) => {
  if (!pg) return
  target.page = Number(pg.page || 1)
  target.page_size = Number(pg.page_size || target.page_size || 20)
  target.total = Number(pg.total || 0)
  target.total_page = Math.max(Number(pg.total_page || 1), 1)
}

export const extractRows = <T>(response: any): T[] => {
  const data = response?.data?.data
  if (Array.isArray(data)) return data as T[]
  if (Array.isArray(data?.items)) return data.items as T[]
  if (Array.isArray(data?.suppliers)) return data.suppliers as T[]
  if (Array.isArray(data?.permissions)) return data.permissions as T[]
  if (Array.isArray(data?.cards)) return data.cards as T[]
  if (Array.isArray(data?.events)) return data.events as T[]
  if (Array.isArray(data?.tickets)) return data.tickets as T[]
  return []
}

export const errorMessage = (error: any) => {
  const raw = String(
    error?.response?.data?.msg ||
    error?.response?.data?.message ||
    error?.message ||
    ''
  ).trim()
  if (!raw) return '请求失败'
  if (raw.includes('feature') || raw.includes('disabled') || raw.includes('not enabled') || raw.includes('功能')) {
    return '功能未启用或当前账号没有访问权限'
  }
  return raw
}

export const parseOptionalId = (value: string | number | null | undefined) => {
  if (value === null || value === undefined || value === '' || value === ALL_VALUE) return undefined
  const parsed = Number(value)
  if (!Number.isFinite(parsed) || parsed <= 0) return undefined
  return Math.floor(parsed)
}

export const normalizeSelect = (value: string) => (value === ALL_VALUE ? undefined : value)

export const supplierLabel = (supplier?: Partial<AdminSupplier> | null) => {
  if (!supplier) return '-'
  const name = String(supplier.display_name || supplier.username || '').trim()
  if (supplier.id && name) return `#${supplier.id} ${name}`
  if (supplier.id) return `#${supplier.id}`
  return name || '-'
}

export const productLabel = (product?: Partial<AdminProduct> | null, fallbackId?: number) => {
  const id = Number(product?.id || fallbackId || 0)
  const name = getLocalizedText(product?.title || {})
  if (id > 0 && name) return `#${id} ${name}`
  if (id > 0) return `#${id}`
  return name || '-'
}

export const maskSecret = (secret?: string) => {
  const value = String(secret || '').trim()
  if (!value) return '-'
  if (value.length <= 8) return `${value.slice(0, 2)}***${value.slice(-2)}`
  return `${value.slice(0, 4)}****${value.slice(-4)}`
}

export const supplierStatusLabel = (status?: string) => {
  const map: Record<string, string> = {
    pending_review: '待审核',
    active: '已启用',
    rejected: '已拒绝',
    disabled: '已禁用',
  }
  return map[String(status || '')] || status || '-'
}

export const supplierStatusVariant = (status?: string) => {
  if (status === 'active') return 'default'
  if (status === 'pending_review') return 'secondary'
  if (status === 'rejected' || status === 'disabled') return 'destructive'
  return 'outline'
}

export const afterSaleStatusLabel = (status?: string) => {
  const map: Record<string, string> = {
    pending: '待处理',
    processing: '处理中',
    waiting_user: '等待用户',
    waiting_supplier: '等待供应商',
    supplier_resolved: '供应商已处理',
    resolved: '已解决',
    rejected: '已拒绝',
    closed: '已关闭',
  }
  return map[String(status || '')] || status || '-'
}

export const stockEventLabel = (type?: string) => {
  const map: Record<string, string> = {
    import: '添加库存',
    delete: '删除库存',
    reserve: '锁定库存',
    release: '释放库存',
    use: '售出库存',
    mark_problem: '标记售后',
    replace: '换卡',
    daily_reset: '今日统计清零',
  }
  return map[String(type || '')] || type || '-'
}
