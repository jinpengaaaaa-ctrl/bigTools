<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { useSupplierAuthStore } from '@/stores/auth'
import { supplierStatusLabel } from '@/utils/format'

const auth = useSupplierAuthStore()
const route = useRoute()

const title = computed(() => {
  if (auth.profile?.status === 'rejected') return '账号审核未通过'
  if (auth.profile?.status === 'disabled') return '账号已禁用'
  return '等待管理员审核'
})

const body = computed(() => {
  if (auth.profile?.status === 'rejected') return auth.profile.rejected_reason || '请联系管理员了解原因。'
  if (auth.profile?.status === 'disabled') return '请联系管理员重新启用账号。'
  if (route.query.registered === '1') return '注册申请已提交，管理员审核通过后即可登录供货端。'
  return `当前账号状态：${supplierStatusLabel(auth.profile?.status || 'pending_review')}`
})
</script>

<template>
  <div class="auth-page">
    <div class="auth-card">
      <div class="auth-logo">
        <div class="auth-mark">bT</div>
        <div>
          <div class="auth-title">{{ title }}</div>
          <div class="muted">bigTools 供货端</div>
        </div>
      </div>
      <div class="alert" style="margin-top: 24px">{{ body }}</div>
      <div class="actions" style="margin-top: 20px">
        <RouterLink class="btn" to="/login">去登录</RouterLink>
        <RouterLink class="btn ghost" to="/register">重新申请</RouterLink>
      </div>
    </div>
  </div>
</template>
