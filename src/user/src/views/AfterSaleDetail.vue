<template>
  <div class="min-h-screen theme-page pt-24 pb-16">
    <div class="container mx-auto px-4">
      <div class="mb-8 flex flex-col gap-3 md:flex-row md:items-end md:justify-between">
        <div>
          <h1 class="text-3xl font-black theme-text-primary mb-2">售后进度</h1>
          <p class="theme-text-muted text-sm">查看工单状态、平台回复和处理记录。</p>
        </div>
        <router-link
          :to="isGuestFlow ? '/guest/orders' : '/me/orders'"
          class="theme-link-muted text-sm"
        >
          返回订单
        </router-link>
      </div>

      <div
        v-if="isGuestFlow && showGuestCredentialForm"
        class="theme-panel rounded-2xl p-6 mb-6 space-y-4"
      >
        <div>
          <h2 class="text-lg font-bold theme-text-primary">验证游客订单</h2>
          <p class="mt-1 text-xs theme-text-muted">查看游客售后进度需要订单号、下单邮箱和订单查询密码。</p>
        </div>
        <div class="grid grid-cols-1 gap-4 md:grid-cols-3">
          <input
            v-model.trim="guestCredentials.order_no"
            type="text"
            class="form-input-lg"
            placeholder="订单号"
          />
          <input
            v-model.trim="guestCredentials.email"
            type="email"
            class="form-input-lg"
            placeholder="下单邮箱"
          />
          <input
            v-model="guestCredentials.order_password"
            type="password"
            class="form-input-lg"
            placeholder="订单查询密码"
          />
        </div>
        <button
          type="button"
          class="rounded-xl theme-btn-primary px-5 py-2.5 text-sm font-bold disabled:opacity-50"
          :disabled="loading"
          @click="loadDetail"
        >
          {{ loading ? '验证中' : '查看进度' }}
        </button>
      </div>

      <div v-if="error" class="mb-6 rounded-xl border border-red-500/20 bg-red-500/10 p-4 text-sm text-red-500">
        {{ error }}
      </div>

      <div v-if="loading && !detail" class="theme-panel rounded-2xl p-8">
        <div class="h-24 animate-pulse rounded-xl theme-surface-muted"></div>
      </div>

      <div v-else-if="detail" class="grid grid-cols-1 gap-6 lg:grid-cols-[1fr_360px]">
        <main class="space-y-6">
          <section class="theme-panel rounded-2xl p-6">
            <div class="flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
              <div>
                <div class="text-xs uppercase tracking-wider theme-text-muted">工单号</div>
                <div class="mt-1 text-xl font-black theme-text-primary">{{ detail.ticket.ticket_no }}</div>
                <button
                  type="button"
                  class="mt-2 text-xs theme-link-muted underline decoration-gray-300 dark:decoration-white/20"
                  @click="copyTicketNo"
                >
                  复制工单号
                </button>
              </div>
              <span class="theme-badge px-3 py-1 text-xs font-medium" :class="afterSaleStatusClass(detail.ticket.status)">
                {{ afterSaleStatusText(detail.ticket.status) }}
              </span>
            </div>

            <div class="mt-6 grid grid-cols-1 gap-4 md:grid-cols-2">
              <div class="rounded-xl border theme-surface-soft p-4 text-sm">
                <div class="text-xs theme-text-muted">商品 ID</div>
                <div class="mt-1 theme-text-primary">#{{ detail.ticket.product_id }}</div>
              </div>
              <div class="rounded-xl border theme-surface-soft p-4 text-sm">
                <div class="text-xs theme-text-muted">SKU ID</div>
                <div class="mt-1 theme-text-primary">{{ detail.ticket.sku_id || '-' }}</div>
              </div>
              <div class="rounded-xl border theme-surface-soft p-4 text-sm">
                <div class="text-xs theme-text-muted">问题类型</div>
                <div class="mt-1 theme-text-primary">{{ afterSaleReasonText(detail.ticket.reason) }}</div>
              </div>
              <div class="rounded-xl border theme-surface-soft p-4 text-sm">
                <div class="text-xs theme-text-muted">期望处理</div>
                <div class="mt-1 theme-text-primary">{{ afterSaleResolutionText(detail.ticket.desired_resolution) }}</div>
              </div>
              <div class="rounded-xl border theme-surface-soft p-4 text-sm">
                <div class="text-xs theme-text-muted">创建时间</div>
                <div class="mt-1 theme-text-primary">{{ formatDate(detail.ticket.created_at) }}</div>
              </div>
              <div class="rounded-xl border theme-surface-soft p-4 text-sm">
                <div class="text-xs theme-text-muted">更新时间</div>
                <div class="mt-1 theme-text-primary">{{ formatDate(detail.ticket.updated_at) }}</div>
              </div>
            </div>

            <div class="mt-4 rounded-xl border theme-surface-soft p-4 text-sm">
              <div class="text-xs theme-text-muted mb-2">问题描述</div>
              <div class="theme-text-primary whitespace-pre-wrap break-words">{{ detail.ticket.description }}</div>
            </div>

            <div v-if="contactRows.length" class="mt-4 rounded-xl border theme-surface-soft p-4 text-sm">
              <div class="text-xs theme-text-muted mb-2">联系方式</div>
              <div class="space-y-1">
                <div v-for="row in contactRows" :key="row.key" class="theme-text-primary">
                  {{ row.label }}：{{ row.value }}
                </div>
              </div>
            </div>
          </section>

          <section class="theme-panel rounded-2xl p-6">
            <h2 class="text-lg font-bold theme-text-primary mb-4">消息记录</h2>
            <div v-if="detail.messages.length === 0" class="text-sm theme-text-muted">暂无公开消息。</div>
            <div v-else class="space-y-4">
              <div
                v-for="message in detail.messages"
                :key="message.id"
                class="rounded-xl border theme-surface-soft p-4"
              >
                <div class="mb-2 flex flex-wrap items-center justify-between gap-2 text-xs theme-text-muted">
                  <span>{{ publicActorText(message.actor_type) }}</span>
                  <span>{{ formatDate(message.created_at) }}</span>
                </div>
                <div class="text-sm theme-text-primary whitespace-pre-wrap break-words">{{ message.content }}</div>
              </div>
            </div>

            <form class="mt-6 space-y-3" @submit.prevent="appendMessage">
              <label class="block text-xs font-semibold theme-text-muted">追加说明</label>
              <textarea
                v-model.trim="messageContent"
                rows="4"
                class="form-input-lg min-h-24"
                placeholder="补充新的情况或回复平台客服。"
              />
              <button
                type="submit"
                class="rounded-xl theme-btn-primary px-5 py-2.5 text-sm font-bold disabled:opacity-50"
                :disabled="messageSubmitting"
              >
                {{ messageSubmitting ? '提交中' : '追加消息' }}
              </button>
            </form>
          </section>
        </main>

        <aside class="theme-panel rounded-2xl p-6 h-fit space-y-4">
          <div>
            <h2 class="text-lg font-bold theme-text-primary">状态历史</h2>
            <p class="mt-1 text-xs theme-text-muted">这里只展示对用户可见的处理进度。</p>
          </div>
          <div v-if="detail.history.length === 0" class="text-sm theme-text-muted">暂无状态记录。</div>
          <div v-else class="space-y-3">
            <div
              v-for="(item, index) in detail.history"
              :key="`${item.ticket_id || 'history'}-${index}`"
              class="rounded-xl border theme-surface-soft p-3 text-xs"
            >
              <div class="font-semibold theme-text-primary">
                {{ afterSaleStatusText(item.from_status) }} → {{ afterSaleStatusText(item.to_status) }}
              </div>
              <div class="mt-1 theme-text-muted">{{ formatDate(item.created_at) }}</div>
              <div v-if="item.remark" class="mt-2 theme-text-muted whitespace-pre-wrap break-words">{{ item.remark }}</div>
            </div>
          </div>
        </aside>
      </div>

      <div v-else-if="!loading" class="theme-panel rounded-2xl p-12 text-center">
        <p class="theme-text-muted">请输入工单号并完成验证后查看售后进度。</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import { guestAfterSaleAPI, userAfterSaleAPI, type AfterSaleDetail } from '../api'
import { useUserAuthStore } from '../stores/userAuth'
import { copyText } from '../utils/clipboard'
import {
  afterSaleReasonText,
  afterSaleResolutionText,
  afterSaleStatusClass,
  afterSaleStatusText,
  readGuestOrderAuth,
  saveGuestOrderAuth,
} from '../utils/afterSale'

const route = useRoute()
const userAuthStore = useUserAuthStore()

const ticketNo = computed(() => String(route.params.ticket_no || '').trim())
const isGuestFlow = computed(() => route.query.guest === '1' || !userAuthStore.isAuthenticated)

const detail = ref<AfterSaleDetail | null>(null)
const loading = ref(false)
const error = ref('')
const messageContent = ref('')
const messageSubmitting = ref(false)

const guestCredentials = reactive({
  order_no: String(route.query.order_no || '').trim(),
  email: '',
  order_password: '',
})

const showGuestCredentialForm = computed(() => {
  if (!isGuestFlow.value) return false
  return !guestCredentials.order_no || !guestCredentials.email || !guestCredentials.order_password || !detail.value
})

const friendlyError = (message: string) => {
  const raw = String(message || '').toLowerCase()
  if (raw.includes('after-sale is disabled') || raw.includes('disabled')) return '售后功能当前未开启。'
  if (raw.includes('not_found') || raw.includes('not found')) return '未找到工单，或订单凭证不匹配。'
  if (raw.includes('forbidden')) return '没有权限查看该工单。'
  if (raw.includes('invalid')) return '输入信息不完整或格式不正确。'
  return message || '操作失败，请稍后重试。'
}

const loadDetail = async () => {
  error.value = ''
  if (!ticketNo.value) {
    error.value = '缺少工单号。'
    return
  }
  if (isGuestFlow.value) {
    if (!guestCredentials.order_no || !guestCredentials.email || !guestCredentials.order_password) {
      error.value = '请填写订单号、下单邮箱和订单查询密码。'
      return
    }
    saveGuestOrderAuth({
      email: guestCredentials.email,
      order_password: guestCredentials.order_password,
    })
  }
  loading.value = true
  try {
    const response = isGuestFlow.value
      ? await guestAfterSaleAPI.detail(ticketNo.value, {
          order_no: guestCredentials.order_no,
          email: guestCredentials.email,
          order_password: guestCredentials.order_password,
        })
      : await userAfterSaleAPI.detail(ticketNo.value)
    detail.value = response.data.data
  } catch (err: any) {
    detail.value = null
    error.value = friendlyError(err?.message || '工单加载失败。')
  } finally {
    loading.value = false
  }
}

const appendMessage = async () => {
  error.value = ''
  const content = String(messageContent.value || '').trim()
  if (!content) {
    error.value = '请先填写追加内容。'
    return
  }
  messageSubmitting.value = true
  try {
    if (isGuestFlow.value) {
      await guestAfterSaleAPI.appendMessage(ticketNo.value, {
        order_no: guestCredentials.order_no,
        email: guestCredentials.email,
        order_password: guestCredentials.order_password,
        content,
      })
    } else {
      await userAfterSaleAPI.appendMessage(ticketNo.value, { content })
    }
    messageContent.value = ''
    await loadDetail()
  } catch (err: any) {
    error.value = friendlyError(err?.message || '追加消息失败。')
  } finally {
    messageSubmitting.value = false
  }
}

const contactRows = computed(() => {
  const contact = detail.value?.ticket?.contact
  if (!contact || typeof contact !== 'object') return []
  const labels: Record<string, string> = {
    qq: 'QQ',
    wechat: '微信',
    phone: '手机号',
    email: '邮箱',
  }
  return Object.entries(contact)
    .filter(([, value]) => String(value || '').trim())
    .map(([key, value]) => ({
      key,
      label: labels[key] || key,
      value: String(value),
    }))
})

const publicActorText = (actorType?: string) => {
  const normalized = String(actorType || '').trim()
  if (normalized === 'user') return '用户'
  if (normalized === 'guest') return '游客'
  if (normalized === 'system') return '系统'
  return '平台客服'
}

const formatDate = (raw?: string) => {
  if (!raw) return '-'
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return raw
  return date.toLocaleString()
}

const copyTicketNo = async () => {
  if (!detail.value?.ticket?.ticket_no) return
  try {
    await copyText(detail.value.ticket.ticket_no)
  } catch {}
}

onMounted(() => {
  if (isGuestFlow.value) {
    const saved = readGuestOrderAuth()
    guestCredentials.email = saved.email
    guestCredentials.order_password = saved.order_password
  }
  if (!isGuestFlow.value || (guestCredentials.order_no && guestCredentials.email && guestCredentials.order_password)) {
    void loadDetail()
  }
})
</script>
