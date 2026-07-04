const eligibleOrderStatuses = new Set([
  'paid',
  'fulfilling',
  'partially_delivered',
  'delivered',
  'completed',
  'partially_refunded',
])

const cardFulfillmentTypes = new Set(['auto'])

export interface AfterSaleOrderItemOption {
  key: string
  orderNo: string
  orderItemId?: number
  productId: number
  skuId?: number
  title: string
  skuText?: string
  fulfillmentType?: string
}

export interface GuestOrderAuth {
  email: string
  order_password: string
}

export const isAfterSaleFeatureKnownDisabled = (config: any) => {
  const features = config?.features
  return features?.after_sale_enabled !== true && features?.afterSaleEnabled !== true
}

export const isAfterSaleFeatureAvailableForUi = (config: any) => {
  const features = config?.features
  return features?.after_sale_enabled === true || features?.afterSaleEnabled === true
}

export const isAfterSaleOrderStatusEligible = (status?: string) =>
  eligibleOrderStatuses.has(String(status || '').trim())

export const isAfterSaleCardItem = (item: any) => {
  const fulfillmentType = String(item?.fulfillment_type || '').trim()
  return cardFulfillmentTypes.has(fulfillmentType) && Number(item?.product_id || 0) > 0
}

export const createAfterSaleOrderItemOption = (
  order: any,
  item: any,
  title: string,
  skuText?: string,
): AfterSaleOrderItemOption | null => {
  if (!isAfterSaleCardItem(item)) return null
  const productId = Number(item.product_id || 0)
  if (!productId) return null
  const orderItemId = Number(item.order_item_id || item.id || 0) || undefined
  const skuId = Number(item.sku_id || 0) || undefined
  return {
    key: `${order?.order_no || ''}:${orderItemId || productId}:${skuId || 0}`,
    orderNo: String(order?.order_no || ''),
    orderItemId,
    productId,
    skuId,
    title,
    skuText,
    fulfillmentType: String(item.fulfillment_type || ''),
  }
}

export const orderSupportsAfterSale = (order: any) => {
  if (!order || !isAfterSaleOrderStatusEligible(order.status)) return false
  const items = Array.isArray(order.items) ? order.items : []
  const children = Array.isArray(order.children) ? order.children : []
  if (items.some(isAfterSaleCardItem)) return true
  return children.some((child: any) => Array.isArray(child?.items) && child.items.some(isAfterSaleCardItem))
}

export const afterSaleStatusText = (status?: string) => {
  const normalized = String(status || '').trim()
  const map: Record<string, string> = {
    pending: '待受理',
    waiting_supplier: '等待供应商处理',
    supplier_processing: '供应商处理中',
    supplier_resolved: '供应商已处理',
    admin_processing: '平台处理中',
    user_replied: '用户已回复',
    resolved: '已解决',
    closed: '已关闭',
    rejected: '已拒绝',
  }
  return map[normalized] || normalized || '-'
}

export const afterSaleStatusClass = (status?: string) => {
  const normalized = String(status || '').trim()
  if (['resolved', 'closed', 'supplier_resolved'].includes(normalized)) return 'theme-badge-success'
  if (['rejected'].includes(normalized)) return 'theme-badge-danger'
  if (['waiting_supplier', 'supplier_processing', 'admin_processing', 'user_replied'].includes(normalized)) {
    return 'theme-badge-info'
  }
  return 'theme-badge-warning'
}

export const afterSaleReasonOptions = [
  { value: 'invalid_card', label: '卡密无效' },
  { value: 'used_card', label: '卡密已被使用' },
  { value: 'wrong_product', label: '商品不符' },
  { value: 'delivery_missing', label: '未收到或缺少内容' },
  { value: 'other', label: '其他问题' },
]

export const afterSaleResolutionOptions = [
  { value: 'replace', label: '补发/更换' },
  { value: 'refund', label: '退款' },
  { value: 'manual', label: '人工协助' },
  { value: 'other', label: '其他处理' },
]

export const afterSaleReasonText = (reason?: string) =>
  afterSaleReasonOptions.find((item) => item.value === reason)?.label || reason || '-'

export const afterSaleResolutionText = (resolution?: string) =>
  afterSaleResolutionOptions.find((item) => item.value === resolution)?.label || resolution || '-'

export const afterSaleActorText = (actorType?: string) => {
  const map: Record<string, string> = {
    user: '用户',
    guest: '游客',
    admin: '平台客服',
    supplier: '供应商',
    system: '系统',
  }
  return map[String(actorType || '').trim()] || '系统'
}

export const readGuestOrderAuth = (): GuestOrderAuth => {
  try {
    const saved = localStorage.getItem('guest_order_auth')
    const parsed = saved ? JSON.parse(saved) : {}
    return {
      email: String(parsed.email || ''),
      order_password: String(parsed.order_password || ''),
    }
  } catch {
    return { email: '', order_password: '' }
  }
}

export const saveGuestOrderAuth = (auth: GuestOrderAuth) => {
  localStorage.setItem('guest_order_auth', JSON.stringify({
    email: auth.email,
    order_password: auth.order_password,
  }))
}
