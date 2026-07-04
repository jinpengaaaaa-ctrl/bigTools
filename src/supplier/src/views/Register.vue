<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { useSupplierAuthStore } from '@/stores/auth'

const auth = useSupplierAuthStore()
const router = useRouter()

const form = reactive({
  display_name: '',
  username: '',
  password: '',
  confirm_password: '',
  qq: '',
  wechat: '',
  phone: '',
  email: '',
  remark: '',
})
const error = ref('')
const portalClosedMessage = '供货端暂未启用，请联系管理员'
const registrationClosedMessage = '暂不开放自助注册，请联系管理员'

onMounted(() => {
  void auth.loadPublicConfig()
})

const submit = async () => {
  error.value = ''
  if (!auth.supplierPortalEnabled) {
    error.value = portalClosedMessage
    return
  }
  if (!auth.supplierRegistrationEnabled) {
    error.value = registrationClosedMessage
    return
  }
  if (!form.display_name.trim() || !form.username.trim()) {
    error.value = '请填写供货端名称和登录账号'
    return
  }
  if (!form.email.trim() || !form.phone.trim()) {
    error.value = '当前后端要求邮箱和手机号必填'
    return
  }
  if (!form.password || form.password.length < 8) {
    error.value = '密码至少 8 位'
    return
  }
  if (form.password !== form.confirm_password) {
    error.value = '两次输入的密码不一致'
    return
  }
  if (![form.qq, form.wechat, form.phone, form.email].some((item) => item.trim())) {
    error.value = '联系方式至少填写一种'
    return
  }

  try {
    await auth.register({
      display_name: form.display_name.trim(),
      username: form.username.trim(),
      password: form.password,
      qq: form.qq.trim(),
      wechat: form.wechat.trim(),
      phone: form.phone.trim(),
      email: form.email.trim(),
      remark: form.remark.trim(),
    })
    router.push({ name: 'pending-review', query: { registered: '1' } })
  } catch (err: any) {
    error.value = err?.message || '注册失败'
  }
}
</script>

<template>
  <div class="auth-page">
    <div class="auth-card wide">
      <div class="auth-logo">
        <div class="auth-mark">bT</div>
        <div>
          <div class="auth-title">申请成为 bigTools 供应商</div>
          <div class="muted">注册后账号默认为待审核状态</div>
        </div>
      </div>

      <div v-if="!auth.supplierPortalEnabled" class="alert error" style="margin-top: 28px">
        {{ portalClosedMessage }}
      </div>
      <div v-else-if="!auth.supplierRegistrationEnabled" class="alert" style="margin-top: 28px">
        {{ registrationClosedMessage }}
        <div class="actions" style="margin-top: 14px">
          <RouterLink to="/login" class="btn ghost">返回登录</RouterLink>
        </div>
      </div>

      <form v-else class="form-grid" style="margin-top: 28px" @submit.prevent="submit">
        <div v-if="error" class="alert error">{{ error }}</div>
        <div class="form-grid two">
          <div class="field">
            <label>供货端名称 / 昵称</label>
            <input v-model="form.display_name" class="input" />
          </div>
          <div class="field">
            <label>登录账号</label>
            <input v-model="form.username" class="input" autocomplete="username" />
          </div>
          <div class="field">
            <label>密码</label>
            <input v-model="form.password" class="input" type="password" autocomplete="new-password" />
          </div>
          <div class="field">
            <label>确认密码</label>
            <input v-model="form.confirm_password" class="input" type="password" autocomplete="new-password" />
          </div>
          <div class="field">
            <label>QQ</label>
            <input v-model="form.qq" class="input" />
          </div>
          <div class="field">
            <label>微信</label>
            <input v-model="form.wechat" class="input" />
          </div>
          <div class="field">
            <label>手机号</label>
            <input v-model="form.phone" class="input" />
          </div>
          <div class="field">
            <label>邮箱</label>
            <input v-model="form.email" class="input" type="email" />
          </div>
        </div>
        <div class="field">
          <label>备注说明</label>
          <textarea v-model="form.remark" class="textarea" placeholder="可填写供货品类、合作说明等" />
        </div>
        <div class="actions">
          <button class="btn" type="submit" :disabled="auth.loading">
            {{ auth.loading ? '提交中...' : '提交注册申请' }}
          </button>
          <RouterLink to="/login" class="btn ghost">返回登录</RouterLink>
        </div>
      </form>
    </div>
  </div>
</template>
