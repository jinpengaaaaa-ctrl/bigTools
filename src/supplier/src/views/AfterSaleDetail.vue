<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import SupplierLayout from '@/components/SupplierLayout.vue'
import { supplierAfterSaleApi, supplierProductApi } from '@/api'
import type {
  SupplierAfterSaleHistory,
  SupplierAfterSaleMessage,
  SupplierAfterSaleProblemCard,
  SupplierAfterSaleTicket,
  SupplierProduct,
} from '@/api'
import { afterSaleStatusLabel, featureDisabledMessage, formatDate, maskCardSecret, productName } from '@/utils/format'

const route = useRoute()
const ticketId = Number(route.params.id || 0)
const ticket = ref<SupplierAfterSaleTicket | null>(null)
const messages = ref<SupplierAfterSaleMessage[]>([])
const history = ref<SupplierAfterSaleHistory[]>([])
const product = ref<SupplierProduct | null>(null)
const problemCard = ref<SupplierAfterSaleProblemCard | null>(null)
const canHandle = ref(false)
const handleDisabledReason = ref('')
const loading = ref(false)
const actionLoading = ref(false)
const error = ref('')
const success = ref('')
const form = reactive({
  reply: '',
  resolution: '',
})

const loadDetail = async () => {
  loading.value = true
  error.value = ''
  try {
    const res = await supplierAfterSaleApi.get(ticketId)
    const detail = res.data.data
    ticket.value = detail.ticket
    messages.value = Array.isArray(detail.messages) ? detail.messages : []
    history.value = Array.isArray(detail.history) ? detail.history : []
    problemCard.value = detail.problem_card || null
    canHandle.value = detail.can_handle === true
    handleDisabledReason.value = detail.handle_disabled_reason || ''
    product.value = detail.product || null
    if (!product.value && ticket.value?.product_id) {
      try {
        const productRes = await supplierProductApi.get(ticket.value.product_id)
        product.value = productRes.data.data
      } catch {
        product.value = null
      }
    }
  } catch (err: any) {
    error.value = err?.message || featureDisabledMessage
  } finally {
    loading.value = false
  }
}

const addReply = async () => {
  if (!canHandle.value) {
    error.value = handleDisabledReasonLabel(handleDisabledReason.value)
    return
  }
  const content = form.reply.trim()
  if (!content) {
    error.value = '请填写回复内容'
    return
  }
  actionLoading.value = true
  error.value = ''
  success.value = ''
  try {
    await supplierAfterSaleApi.addMessage(ticketId, { content })
    form.reply = ''
    success.value = '回复已提交'
    await loadDetail()
  } catch (err: any) {
    error.value = err?.message || '回复失败'
  } finally {
    actionLoading.value = false
  }
}

const markResolved = async () => {
  if (!canHandle.value) {
    error.value = handleDisabledReasonLabel(handleDisabledReason.value)
    return
  }
  const content = form.resolution.trim()
  if (!content) {
    error.value = '标记已处理前必须填写处理说明'
    return
  }
  const ok = window.confirm('确认标记为已处理？管理员会看到你的处理说明。')
  if (!ok) return
  actionLoading.value = true
  error.value = ''
  success.value = ''
  try {
    await supplierAfterSaleApi.markResolved(ticketId, { content })
    form.resolution = ''
    success.value = '已标记为处理完成'
    await loadDetail()
  } catch (err: any) {
    error.value = err?.message || '操作失败'
  } finally {
    actionLoading.value = false
  }
}

const actorLabel = (message: SupplierAfterSaleMessage) => {
  const actor = message.actor_type || message.sender_type || 'system'
  const map: Record<string, string> = {
    supplier: '供应商',
    admin: '管理员',
    system: '系统',
    user: '用户',
    guest: '游客',
  }
  return map[actor] || actor
}

const historyActorLabel = (actor?: string) => {
  const map: Record<string, string> = {
    supplier: '供应商',
    admin: '管理员',
    system: '系统',
    user: '用户',
    guest: '游客',
  }
  return map[String(actor || '')] || actor || '-'
}

const handleDisabledReasonLabel = (reason?: string) => {
  const map: Record<string, string> = {
    not_assigned: '当前工单仅允许查看，尚未指派给你处理',
    missing_after_sale_permission: '当前商品未授予售后处理权限',
  }
  return map[String(reason || '')] || '当前工单暂不可处理'
}

onMounted(loadDetail)
</script>

<template>
  <SupplierLayout>
    <div class="grid">
      <div class="actions">
        <RouterLink to="/after-sales" class="btn ghost">返回售后列表</RouterLink>
      </div>

      <div v-if="error" class="alert error">{{ error }}</div>
      <div v-if="success" class="alert success">{{ success }}</div>
      <div v-if="loading" class="panel muted">正在加载售后详情...</div>

      <section v-if="ticket" class="panel">
        <div class="section-title">
          <div>
            <h2>{{ ticket.ticket_no }}</h2>
            <p v-if="canHandle" class="muted small">供应商不可关闭工单，只能回复和标记已处理。</p>
            <p v-else class="muted small">{{ handleDisabledReasonLabel(handleDisabledReason) }}</p>
          </div>
          <span class="badge">{{ afterSaleStatusLabel(ticket.status) }}</span>
        </div>

        <div class="grid three">
          <div class="card stat">
            <span class="muted">商品</span>
            <strong>{{ productName(product, ticket.product_id) }}</strong>
          </div>
          <div class="card stat">
            <span class="muted">问题卡密</span>
            <strong class="mono">{{ problemCard?.secret || maskCardSecret('') }}</strong>
            <span class="small muted">
              {{ problemCard ? (problemCard.secret_masked ? '已脱敏展示' : '已授权查看完整卡密') : '未关联问题卡密' }}
            </span>
          </div>
          <div class="card stat">
            <span class="muted">期望处理</span>
            <strong>{{ ticket.desired_resolution || '-' }}</strong>
          </div>
        </div>

        <div class="panel" style="box-shadow: none; margin-top: 16px">
          <h3>用户问题描述</h3>
          <p>{{ ticket.description || '-' }}</p>
          <p class="muted small">供应商端不展示用户完整联系方式。</p>
        </div>

        <div v-if="!canHandle" class="alert" style="margin-top: 16px">
          {{ handleDisabledReasonLabel(handleDisabledReason) }}，页面仅开放查看。
        </div>
      </section>

      <section class="grid two">
        <div class="panel">
          <h2>回复售后</h2>
          <div class="field">
            <label>回复内容</label>
            <textarea v-model="form.reply" class="textarea" placeholder="不要填写完整卡密或用户联系方式" />
          </div>
          <button class="btn" :disabled="actionLoading || !canHandle" @click="addReply">
            {{ actionLoading ? '提交中...' : '提交回复' }}
          </button>
        </div>

        <div class="panel">
          <h2>标记已处理</h2>
          <div class="field">
            <label>处理说明</label>
            <textarea v-model="form.resolution" class="textarea" placeholder="必须填写处理结果" />
          </div>
          <button class="btn secondary" :disabled="actionLoading || !canHandle" @click="markResolved">
            标记已处理
          </button>
        </div>
      </section>

      <section class="panel">
        <div class="section-title">
          <h2>回复记录</h2>
          <span class="muted small">供应商只会看到后端允许供应商可见的消息。</span>
        </div>
        <div class="message-list">
          <div v-if="messages.length === 0" class="muted">暂无消息</div>
          <div v-for="message in messages" :key="message.id" class="message">
            <div class="actions small muted" style="justify-content: space-between">
              <span>{{ actorLabel(message) }}</span>
              <span>{{ formatDate(message.created_at) }}</span>
            </div>
            <p style="white-space: pre-wrap">{{ message.content }}</p>
          </div>
        </div>
      </section>

      <section class="panel">
        <div class="section-title">
          <h2>状态历史</h2>
          <span class="muted small">管理端内部备注不会展示给供应商。</span>
        </div>
        <div class="message-list">
          <div v-if="history.length === 0" class="muted">暂无状态历史</div>
          <div v-for="item in history" :key="item.id" class="message">
            <div class="actions small muted" style="justify-content: space-between">
              <span>{{ historyActorLabel(item.actor_type) }}</span>
              <span>{{ formatDate(item.created_at) }}</span>
            </div>
            <p>
              {{ item.from_status ? afterSaleStatusLabel(item.from_status) : '创建工单' }}
              →
              {{ afterSaleStatusLabel(item.to_status) }}
            </p>
            <p v-if="item.remark" class="muted small" style="white-space: pre-wrap">{{ item.remark }}</p>
          </div>
        </div>
      </section>
    </div>
  </SupplierLayout>
</template>
