<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { useSupplierAuthStore } from '@/stores/auth'

const auth = useSupplierAuthStore()
const route = useRoute()

const displayName = computed(() => auth.profile?.display_name || auth.profile?.username || '供应商')

const links = computed(() => {
  const items = [
    { to: '/dashboard', label: '仪表盘' },
    { to: '/products', label: '授权商品' },
  ]
  if (auth.afterSaleEnabled) {
    items.push({ to: '/after-sales', label: '售后工单' })
  }
  return items
})

onMounted(() => {
  void auth.loadPublicConfig()
})
</script>

<template>
  <div class="shell">
    <aside class="sidebar">
      <div class="brand">
        <div class="brand-mark">bT</div>
        <div>
          <div class="brand-title">bigTools</div>
          <div class="brand-subtitle">供货端</div>
        </div>
      </div>

      <nav class="nav-list">
        <RouterLink
          v-for="link in links"
          :key="link.to"
          :to="link.to"
          class="nav-link"
          :class="{ active: route.path === link.to || route.path.startsWith(`${link.to}/`) }"
        >
          {{ link.label }}
        </RouterLink>
      </nav>
    </aside>

    <main class="main">
      <header class="topbar">
        <div>
          <div class="eyebrow">Supplier Portal</div>
          <h1>{{ displayName }}</h1>
        </div>
        <button class="btn ghost" type="button" @click="auth.logout">退出登录</button>
      </header>
      <slot />
    </main>
  </div>
</template>
