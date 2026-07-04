import { createRouter, createWebHistory } from 'vue-router'
import { useSupplierAuthStore } from '@/stores/auth'

const routes = [
  { path: '/', redirect: '/dashboard' },
  {
    path: '/login',
    name: 'login',
    component: () => import('@/views/Login.vue'),
    meta: { guestOnly: true },
  },
  {
    path: '/register',
    name: 'register',
    component: () => import('@/views/Register.vue'),
    meta: { guestOnly: true },
  },
  {
    path: '/pending-review',
    name: 'pending-review',
    component: () => import('@/views/PendingReview.vue'),
  },
  {
    path: '/dashboard',
    name: 'dashboard',
    component: () => import('@/views/Dashboard.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/products',
    name: 'products',
    component: () => import('@/views/Products.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/products/:id/stock',
    name: 'product-stock',
    component: () => import('@/views/ProductStock.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/after-sales',
    name: 'after-sales',
    component: () => import('@/views/AfterSales.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/after-sales/:id',
    name: 'after-sale-detail',
    component: () => import('@/views/AfterSaleDetail.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'not-found',
    component: () => import('@/views/NotFound.vue'),
  },
]

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
})

router.beforeEach(async (to) => {
  const auth = useSupplierAuthStore()
  if (to.meta.requiresAuth && !auth.token) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  if (to.meta.guestOnly && auth.token) {
    return { name: 'dashboard' }
  }
  if (to.meta.requiresAuth && auth.token && !auth.profile) {
    try {
      await auth.fetchProfile()
    } catch {
      auth.clearAuth()
      return { name: 'login' }
    }
  }
  if (to.meta.requiresAuth && auth.profile && auth.profile.status !== 'active') {
    return { name: 'pending-review' }
  }
  return true
})

export default router
