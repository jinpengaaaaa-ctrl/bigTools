import { supplierApi } from './client'
import type { PublicConfig, SupplierLoginPayload, SupplierLoginResponse, SupplierProfile, SupplierRegisterPayload } from './types'

export const supplierAuthApi = {
  getPublicConfig: () => supplierApi.get<PublicConfig>('/public/config'),
  register: (data: SupplierRegisterPayload) =>
    supplierApi.post<{ supplier: SupplierProfile }>('/supplier/auth/register', data),
  login: (data: SupplierLoginPayload) =>
    supplierApi.post<SupplierLoginResponse>('/supplier/auth/login', data),
  me: () => supplierApi.get<{ supplier: SupplierProfile }>('/supplier/me'),
}
