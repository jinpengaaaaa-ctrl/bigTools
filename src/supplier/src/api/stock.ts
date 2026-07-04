import { supplierApi } from './client'
import type { AddStockPayload, SupplierCard, SupplierStockSummary } from './types'

export const supplierStockApi = {
  summary: (productId: number, params?: Record<string, unknown>) =>
    supplierApi.get<{ summary: SupplierStockSummary }>(`/supplier/products/${productId}/stock-summary`, { params }),
  cards: (productId: number, params?: Record<string, unknown>) =>
    supplierApi.get<SupplierCard[]>(`/supplier/products/${productId}/cards`, { params }),
  add: (productId: number, data: AddStockPayload) =>
    supplierApi.post<{ created: number; cards: SupplierCard[] }>(`/supplier/products/${productId}/cards`, data),
  deleteCard: (cardId: number) => supplierApi.delete<{ deleted: boolean }>(`/supplier/cards/${cardId}`),
  dailyReset: (data: { confirm: true; remark?: string }) =>
    supplierApi.post<{ reset_at: string }>('/supplier/daily-reset', data),
}
