import { supplierApi } from './client'
import type { SupplierProduct } from './types'

export const supplierProductApi = {
  list: (params?: Record<string, unknown>) =>
    supplierApi.get<SupplierProduct[]>('/supplier/products', { params }),
  get: (id: number) => supplierApi.get<SupplierProduct>(`/supplier/products/${id}`),
}
