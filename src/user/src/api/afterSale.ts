import { api, userApi } from './client'

export interface AfterSaleTicket {
  id: number
  ticket_no: string
  reporter_type: string
  order_id?: number
  order_item_id?: number
  product_id: number
  sku_id?: number
  status: string
  reason: string
  description: string
  desired_resolution?: string
  contact?: Record<string, string>
  created_at: string
  updated_at: string
}

export interface AfterSaleMessage {
  id: number
  ticket_id: number
  actor_type: string
  message_type: string
  visibility: string
  content: string
  attachments?: unknown
  created_at: string
}

export interface AfterSaleStatusHistory {
  id?: number
  ticket_id?: number
  from_status?: string
  to_status?: string
  actor_type?: string
  actor_id?: number
  remark?: string
  created_at?: string
}

export interface AfterSaleDetail {
  ticket: AfterSaleTicket
  messages: AfterSaleMessage[]
  history: AfterSaleStatusHistory[]
}

export interface CreateAfterSalePayload {
  order_no: string
  product_id: number
  sku_id?: number
  order_item_id?: number
  card_secret: string
  contact_qq?: string
  contact_wechat?: string
  contact_phone?: string
  contact_email?: string
  reason: string
  description: string
  desired_resolution?: string
}

export interface GuestCreateAfterSalePayload extends CreateAfterSalePayload {
  email: string
  order_password: string
}

export interface GuestAfterSaleCredentials {
  order_no: string
  email: string
  order_password: string
}

export const userAfterSaleAPI = {
  create: (data: CreateAfterSalePayload) => userApi.post('/after-sales', data),
  detail: (ticketNo: string) => userApi.get(`/after-sales/${encodeURIComponent(ticketNo)}`),
  appendMessage: (ticketNo: string, data: { content: string }) =>
    userApi.post(`/after-sales/${encodeURIComponent(ticketNo)}/messages`, data),
}

export const guestAfterSaleAPI = {
  create: (data: GuestCreateAfterSalePayload) => api.post('/guest/after-sales', data),
  detail: (ticketNo: string, credentials: GuestAfterSaleCredentials) =>
    api.get(`/guest/after-sales/${encodeURIComponent(ticketNo)}`, { params: credentials }),
  appendMessage: (ticketNo: string, data: GuestAfterSaleCredentials & { content: string }) =>
    api.post(`/guest/after-sales/${encodeURIComponent(ticketNo)}/messages`, data),
}
