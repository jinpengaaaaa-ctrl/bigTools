<script setup lang="ts">
import { nextTick, onMounted, reactive, ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { useSupplierAuthStore } from '@/stores/auth'

const auth = useSupplierAuthStore()
const route = useRoute()
const router = useRouter()

const form = reactive({
  login: '',
  password: '',
})
const error = ref('')
const portalClosedMessage = '供货端暂未启用，请联系管理员'

onMounted(() => {
  void auth.loadPublicConfig()
})

const safeRedirect = () => {
  const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/dashboard'
  if (!redirect.startsWith('/') || redirect.startsWith('//')) return '/dashboard'
  if (redirect === '/login' || redirect.startsWith('/login?')) return '/dashboard'
  if (redirect === '/register' || redirect.startsWith('/register?')) return '/dashboard'
  return redirect
}

const goAfterLogin = async () => {
  const redirect = safeRedirect()
  try {
    await router.replace(redirect)
    await nextTick()
  } catch {
    // Fall back to a full SPA reload below if vue-router refuses navigation.
  }
  if (router.currentRoute.value.path === '/login') {
    window.location.assign(redirect)
  }
}

const submit = async () => {
  if (auth.loading) return
  error.value = ''
  if (auth.token && auth.profile?.status === 'active') {
    await goAfterLogin()
    return
  }
  if (!auth.supplierPortalEnabled) {
    error.value = portalClosedMessage
    return
  }
  if (!form.login.trim() || !form.password) {
    error.value = '请输入账号和密码'
    return
  }
  try {
    await auth.login({
      login: form.login.trim(),
      password: form.password,
    })
    await goAfterLogin()
  } catch (err: any) {
    error.value = err?.message || '登录失败'
  }
}
</script>

<template>
  <div class="auth-page">
    <div class="auth-card">
      <div class="auth-logo">
        <div class="auth-mark">bT</div>
        <div>
          <div class="auth-title">bigTools 供货端</div>
          <div class="muted">供应商登录</div>
        </div>
      </div>

      <div v-if="!auth.supplierPortalEnabled" class="alert error" style="margin-top: 28px">
        {{ portalClosedMessage }}
      </div>

      <form v-else class="form-grid" style="margin-top: 28px" @submit.prevent="submit">
        <div v-if="error" class="alert error">{{ error }}</div>
        <div class="field">
          <label>登录账号 / 邮箱 / 手机号</label>
          <input v-model="form.login" class="input" autocomplete="username" />
        </div>
        <div class="field">
          <label>密码</label>
          <input v-model="form.password" class="input" type="password" autocomplete="current-password" />
        </div>
        <button class="btn" type="submit" :disabled="auth.loading">
          {{ auth.loading ? '登录中...' : '登录' }}
        </button>
        <p class="muted small">
          还没有供货账号？
          <RouterLink v-if="auth.supplierRegistrationEnabled" to="/register" style="color: #1262ff; font-weight: 700">申请注册</RouterLink>
          <span v-else>暂不开放自助注册</span>
        </p>
      </form>
    </div>
  </div>
</template>
