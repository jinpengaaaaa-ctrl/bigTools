export interface Pagination {
  page: number
  page_size: number
  total: number
  total_page: number
}

export interface ApiResponse<T = unknown> {
  status_code: number
  msg: string
  data: T
  pagination?: Pagination
}

export interface SupplierProfile {
  id: number
  username: string
  email: string
  phone: string
  display_name: string
  qq?: string
  wechat?: string
  status: string
  remark?: string
  rejected_reason?: string
  reviewed_at?: string
  last_login_at?: string
  created_at: string
  updated_at: string
}

export interface SupplierPermission {
  can_view_total_stock: boolean
  can_add_stock: boolean
  can_delete_own_stock: boolean
  can_view_own_stock_detail: boolean
  can_handle_after_sale: boolean
  can_view_full_card: boolean
}

export type LocalizedText = Record<string, string>

export interface SupplierSKU {
  id: number
  sku_code: string
  spec_values: Record<string, unknown>
  price_amount?: string | number
  manual_stock_total?: number
  manual_stock_locked?: number
  manual_stock_sold?: number
  auto_stock_available?: number
  auto_stock_total?: number
  auto_stock_locked?: number
  auto_stock_sold?: number
  is_active: boolean
  sort_order: number
}

export interface SupplierProduct {
  id: number
  category_id: number
  slug: string
  title: LocalizedText
  fulfillment_type: string
  stock_display_mode: string
  manual_stock_total?: number
  manual_stock_locked?: number
  manual_stock_sold?: number
  auto_stock_available?: number
  auto_stock_total?: number
  auto_stock_locked?: number
  auto_stock_sold?: number
  is_active: boolean
  sort_order: number
  permission: SupplierPermission
  skus?: SupplierSKU[]
  created_at: string
  updated_at: string
}

export interface SupplierStockSummary {
  product_id: number
  sku_id: number
  total_available?: number
  my_available: number
  today_added: number
  today_deleted: number
  cumulative_added: number
  cumulative_sold: number
  after_sale_count: number
  today_stats_started_at: string
}

export interface SupplierCard {
  id: number
  product_id: number
  sku_id: number
  secret: string
  secret_masked: boolean
  status: string
  problem_status: string
  after_sale_status: string
  source_type: string
  added_by_type: string
  created_at: string
  updated_at: string
  deleted_at?: string
}

export interface SupplierAfterSaleTicket {
  id: number
  ticket_no: string
  product_id: number
  sku_id: number
  status: string
  reason: string
  description: string
  desired_resolution: string
  created_at: string
  updated_at: string
}

export interface SupplierAfterSaleProblemCard {
  id: number
  product_id: number
  sku_id: number
  secret: string
  secret_masked: boolean
  status: string
  problem_status: string
  after_sale_status: string
  source_type: string
}

export interface SupplierAfterSaleMessage {
  id: number
  ticket_id: number
  actor_type?: string
  sender_type?: string
  actor_id?: number
  sender_id?: number
  message_type?: string
  visibility?: string
  content: string
  created_at: string
}

export interface SupplierAfterSaleHistory {
  id: number
  ticket_id: number
  from_status: string
  to_status: string
  actor_type: string
  remark?: string
  created_at: string
}

export interface SupplierAfterSaleDetail {
  ticket: SupplierAfterSaleTicket
  product?: SupplierProduct
  problem_card?: SupplierAfterSaleProblemCard
  messages: SupplierAfterSaleMessage[]
  history: SupplierAfterSaleHistory[]
  can_handle: boolean
  handle_disabled_reason?: string
}

export interface SupplierLoginResponse {
  supplier: SupplierProfile
  token: string
  expires_at: string
}

export interface SupplierRegisterPayload {
  username: string
  email: string
  phone: string
  password: string
  display_name?: string
  qq?: string
  wechat?: string
  remark?: string
}

export interface SupplierLoginPayload {
  login: string
  password: string
}

export interface PublicFeatureFlags {
  supplier_portal_enabled?: boolean
  supplier_registration_enabled?: boolean
  after_sale_enabled?: boolean
  supplierPortalEnabled?: boolean
  supplierRegistrationEnabled?: boolean
  afterSaleEnabled?: boolean
}

export interface PublicConfig {
  features?: PublicFeatureFlags
}

export interface AddStockPayload {
  sku_id?: number
  secret?: string
  secrets?: string[]
  text?: string
}
