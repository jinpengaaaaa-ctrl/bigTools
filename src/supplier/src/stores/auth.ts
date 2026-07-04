import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { supplierAuthApi, supplierAuthStorage } from '@/api'
import type { PublicFeatureFlags, SupplierLoginPayload, SupplierProfile, SupplierRegisterPayload } from '@/api'

const readProfile = () => {
  const raw = localStorage.getItem(supplierAuthStorage.profileKey)
  if (!raw || raw === 'undefined') return null
  try {
    return JSON.parse(raw) as SupplierProfile
  } catch {
    localStorage.removeItem(supplierAuthStorage.profileKey)
    return null
  }
}

const readFlag = (features: PublicFeatureFlags | undefined, snakeKey: keyof PublicFeatureFlags, camelKey: keyof PublicFeatureFlags, fallback: boolean) => {
  const value = features?.[snakeKey]
  if (typeof value === 'boolean') return value
  const camelValue = features?.[camelKey]
  if (typeof camelValue === 'boolean') return camelValue
  return fallback
}

export const useSupplierAuthStore = defineStore('supplier-auth', () => {
  const token = ref(localStorage.getItem(supplierAuthStorage.tokenKey) || '')
  const profile = ref<SupplierProfile | null>(readProfile())
  const expiresAt = ref(localStorage.getItem(supplierAuthStorage.expiresKey) || '')
  const loading = ref(false)
  const publicConfigLoaded = ref(false)
  const publicConfigError = ref('')
  const featureFlags = ref({
    supplier_portal_enabled: true,
    supplier_registration_enabled: false,
    after_sale_enabled: false,
  })

  const isAuthenticated = computed(() => Boolean(token.value))
  const isActive = computed(() => profile.value?.status === 'active')
  const supplierPortalEnabled = computed(() => featureFlags.value.supplier_portal_enabled !== false)
  const supplierRegistrationEnabled = computed(() => featureFlags.value.supplier_registration_enabled === true)
  const afterSaleEnabled = computed(() => featureFlags.value.after_sale_enabled === true)

  const setSession = (nextToken: string, nextProfile: SupplierProfile, nextExpiresAt?: string) => {
    token.value = nextToken
    profile.value = nextProfile
    expiresAt.value = nextExpiresAt || ''
    localStorage.setItem(supplierAuthStorage.tokenKey, nextToken)
    localStorage.setItem(supplierAuthStorage.profileKey, JSON.stringify(nextProfile))
    if (nextExpiresAt) {
      localStorage.setItem(supplierAuthStorage.expiresKey, nextExpiresAt)
    } else {
      localStorage.removeItem(supplierAuthStorage.expiresKey)
    }
  }

  const setProfile = (nextProfile: SupplierProfile) => {
    profile.value = nextProfile
    localStorage.setItem(supplierAuthStorage.profileKey, JSON.stringify(nextProfile))
  }

  const clearAuth = () => {
    token.value = ''
    profile.value = null
    expiresAt.value = ''
    supplierAuthStorage.clear()
  }

  const loadPublicConfig = async () => {
    try {
      const res = await supplierAuthApi.getPublicConfig()
      const features = res.data.data?.features
      featureFlags.value = {
        supplier_portal_enabled: readFlag(features, 'supplier_portal_enabled', 'supplierPortalEnabled', true),
        supplier_registration_enabled: readFlag(features, 'supplier_registration_enabled', 'supplierRegistrationEnabled', false),
        after_sale_enabled: readFlag(features, 'after_sale_enabled', 'afterSaleEnabled', false),
      }
      publicConfigError.value = ''
    } catch (err: any) {
      publicConfigError.value = err?.message || 'public config unavailable'
    } finally {
      publicConfigLoaded.value = true
    }
    return featureFlags.value
  }

  const register = async (payload: SupplierRegisterPayload) => {
    loading.value = true
    try {
      const res = await supplierAuthApi.register(payload)
      return res.data.data.supplier
    } finally {
      loading.value = false
    }
  }

  const login = async (payload: SupplierLoginPayload) => {
    loading.value = true
    try {
      const res = await supplierAuthApi.login(payload)
      const data = res.data.data
      setSession(data.token, data.supplier, data.expires_at)
      return data.supplier
    } finally {
      loading.value = false
    }
  }

  const fetchProfile = async () => {
    if (!token.value) return null
    const res = await supplierAuthApi.me()
    const nextProfile = res.data.data.supplier
    setProfile(nextProfile)
    return nextProfile
  }

  const logout = () => {
    clearAuth()
    window.location.href = '/login'
  }

  return {
    token,
    profile,
    expiresAt,
    loading,
    publicConfigLoaded,
    publicConfigError,
    featureFlags,
    isAuthenticated,
    isActive,
    supplierPortalEnabled,
    supplierRegistrationEnabled,
    afterSaleEnabled,
    loadPublicConfig,
    register,
    login,
    fetchProfile,
    clearAuth,
    logout,
  }
})
