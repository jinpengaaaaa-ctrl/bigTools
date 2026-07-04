import type { LocalizedText, SupplierProduct, SupplierSKU } from '@/api'

export const formatDate = (raw?: string) => {
  if (!raw) return '-'
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return raw
  return date.toLocaleString()
}

export const toRFC3339 = (raw?: string) => {
  if (!raw) return undefined
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return undefined
  return date.toISOString()
}

export const localizedText = (value?: LocalizedText | string) => {
  if (!value) return ''
  if (typeof value === 'string') return value
  return String(value['zh-CN'] || value.zh || value['en-US'] || Object.values(value)[0] || '')
}

export const productName = (product?: Partial<SupplierProduct> | null, fallbackId?: number) => {
  const id = Number(product?.id || fallbackId || 0)
  const title = localizedText(product?.title)
  if (id && title) return `#${id} ${title}`
  if (id) return `#${id}`
  return title || '-'
}

export const skuLabel = (sku?: Partial<SupplierSKU> | null, fallbackId?: number) => {
  const id = Number(sku?.id || fallbackId || 0)
  const code = String(sku?.sku_code || '').trim()
  const specs = sku?.spec_values && typeof sku.spec_values === 'object'
    ? Object.values(sku.spec_values)
        .map((item) => String(item || '').trim())
        .filter(Boolean)
        .join(' / ')
    : ''
  const label = [code, specs].filter(Boolean).join(' · ')
  if (label) return label
  return id ? `SKU #${id}` : '-'
}

export const supplierStatusLabel = (status?: string) => {
  const map: Record<string, string> = {
    pending_review: '待管理员审核',
    active: '已启用',
    rejected: '审核未通过',
    disabled: '已禁用',
  }
  return map[String(status || '')] || status || '-'
}

export const cardStatusLabel = (status?: string) => {
  const map: Record<string, string> = {
    available: '可售',
    reserved: '锁定',
    used: '已售出',
    deleted: '已删除',
  }
  return map[String(status || '')] || status || '-'
}

export const afterSaleStatusLabel = (status?: string) => {
  const map: Record<string, string> = {
    pending: '待处理',
    processing: '处理中',
    waiting_user: '等待用户',
    waiting_supplier: '等待供应商',
    supplier_resolved: '我方已处理',
    resolved: '已解决',
    rejected: '已拒绝',
    closed: '已关闭',
  }
  return map[String(status || '')] || status || '-'
}

export const maskCardSecret = (secret?: string) => {
  const value = String(secret || '').trim()
  if (!value) return '-'
  if (value.includes('*')) return value
  if (value.length <= 8) return '********'
  return `${value.slice(0, 4)}****${value.slice(-4)}`
}

export const maskContact = (value?: string) => {
  const text = String(value || '').trim()
  if (!text) return '-'
  if (text.includes('@')) {
    const [name, domain] = text.split('@')
    return `${String(name || '').slice(0, 2)}***@${domain || '***'}`
  }
  if (text.length <= 4) return '****'
  return `${text.slice(0, 3)}****${text.slice(-2)}`
}

export const featureDisabledMessage = '功能未启用，请联系管理员'
