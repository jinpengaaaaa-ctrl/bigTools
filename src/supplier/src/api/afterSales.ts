import { supplierApi } from './client'
import type { SupplierAfterSaleDetail, SupplierAfterSaleMessage, SupplierAfterSaleTicket } from './types'

export const supplierAfterSaleApi = {
  list: (params?: Record<string, unknown>) =>
    supplierApi.get<SupplierAfterSaleTicket[]>('/supplier/after-sales', { params }),
  get: (id: number) =>
    supplierApi.get<SupplierAfterSaleDetail>(`/supplier/after-sales/${id}`),
  addMessage: (id: number, data: { content: string }) =>
    supplierApi.post<{ message: SupplierAfterSaleMessage }>(`/supplier/after-sales/${id}/messages`, data),
  markResolved: (id: number, data: { content: string }) =>
    supplierApi.post<{ ticket: SupplierAfterSaleTicket }>(`/supplier/after-sales/${id}/mark-resolved`, data),
}
