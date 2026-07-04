<template>
  <div class="min-h-screen theme-page pt-24 pb-16">
    <div class="container mx-auto px-4">
      <div class="mb-8 flex flex-col gap-3 md:flex-row md:items-end md:justify-between">
        <div>
          <h1 class="text-3xl font-black theme-text-primary mb-2">申请售后</h1>
          <p class="theme-text-muted text-sm">请填写订单中的问题卡密和联系方式，平台会按工单继续处理。</p>
        </div>
        <router-link
          :to="isGuestFlow ? '/guest/orders' : '/me/orders'"
          class="theme-link-muted text-sm"
        >
          返回订单
        </router-link>
      </div>

      <div
        v-if="!afterSaleFeatureEnabled"
        class="theme-panel rounded-2xl p-6 border border-amber-200 bg-amber-50/70 text-amber-800 dark:border-amber-900 dark:bg-amber-950/30 dark:text-amber-200"
      >
        售后功能当前未开启，暂时无法提交新工单。
      </div>

      <div v-else class="grid grid-cols-1 gap-6 lg:grid-cols-[1fr_360px]">
        <form class="theme-panel rounded-2xl p-6 space-y-5" @submit.prevent="handleSubmit">
          <div class="grid grid-cols-1 gap-4 md:grid-cols-[1fr_auto]">
            <div>
              <label class="mb-1 block text-xs font-semibold theme-text-muted">订单号</label>
              <input
                v-model.trim="form.order_no"
                type="text"
                class="form-input-lg"
                placeholder="请输入订单号"
                :readonly="Boolean(routeOrderNo)"
              />
            </div>
            <div class="flex items-end">
              <button
                type="button"
                class="h-11 rounded-xl border theme-btn-secondary px-4 text-sm font-semibold disabled:opacity-50"
                :disabled="orderLoading || !form.order_no"
                @click="loadOrder"
              >
                {{ orderLoading ? '加载中' : '加载订单商品' }}
              </button>
            </div>
          </div>

          <div v-if="isGuestFlow" class="grid grid-cols-1 gap-4 md:grid-cols-2">
            <div>
              <label class="mb-1 block text-xs font-semibold theme-text-muted">下单邮箱</label>
              <input
                v-model.trim="guestAuth.email"
                type="email"
                class="form-input-lg"
                placeholder="用于验证游客订单"
              />
            </div>
            <div>
              <label class="mb-1 block text-xs font-semibold theme-text-muted">订单查询密码</label>
              <input
                v-model="guestAuth.order_password"
                type="password"
                class="form-input-lg"
                placeholder="不会显示在网址中"
              />
            </div>
          </div>

          <div v-if="orderError" class="rounded-xl border border-red-500/20 bg-red-500/10 p-3 text-sm text-red-500">
            {{ orderError }}
          </div>

          <div>
            <label class="mb-1 block text-xs font-semibold theme-text-muted">售后商品</label>
            <select v-model="form.product_key" class="form-input-lg" :disabled="itemOptions.length === 0">
              <option value="">请选择订单中的自动发货商品</option>
              <option v-for="item in itemOptions" :key="item.key" :value="item.key">
                {{ item.title }}{{ item.skuText ? ` / ${item.skuText}` : '' }}
              </option>
            </select>
            <p class="mt-1 text-xs theme-text-muted">
              仅支持订单中已付款/已发货的自动发货类商品发起售后。
            </p>
          </div>

          <div>
            <label class="mb-1 block text-xs font-semibold theme-text-muted">问题卡密</label>
            <div class="flex gap-2">
              <input
                v-model="form.card_secret"
                :type="showCardSecret ? 'text' : 'password'"
                class="form-input-lg flex-1"
                autocomplete="off"
                placeholder="请输入收到的卡密，用于匹配订单"
              />
              <button
                type="button"
                class="rounded-xl border theme-btn-secondary px-4 text-sm"
                @click="showCardSecret = !showCardSecret"
              >
                {{ showCardSecret ? '隐藏' : '显示' }}
              </button>
            </div>
            <p class="mt-1 text-xs theme-text-muted">卡密只会通过请求体提交给后端，不会写入网址。</p>
          </div>

          <div class="grid grid-cols-1 gap-4 md:grid-cols-[180px_1fr]">
            <div>
              <label class="mb-1 block text-xs font-semibold theme-text-muted">联系方式类型</label>
              <select v-model="form.contact_type" class="form-input-lg">
                <option value="email">邮箱</option>
                <option value="qq">QQ</option>
                <option value="wechat">微信</option>
                <option value="phone">手机号</option>
              </select>
            </div>
            <div>
              <label class="mb-1 block text-xs font-semibold theme-text-muted">联系方式</label>
              <input
                v-model.trim="form.contact_value"
                type="text"
                class="form-input-lg"
                placeholder="至少填写一种联系方式"
              />
            </div>
          </div>

          <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
            <div>
              <label class="mb-1 block text-xs font-semibold theme-text-muted">问题类型</label>
              <select v-model="form.reason" class="form-input-lg">
                <option value="">请选择问题类型</option>
                <option v-for="item in afterSaleReasonOptions" :key="item.value" :value="item.value">
                  {{ item.label }}
                </option>
              </select>
            </div>
            <div>
              <label class="mb-1 block text-xs font-semibold theme-text-muted">期望处理</label>
              <select v-model="form.desired_resolution" class="form-input-lg">
                <option v-for="item in afterSaleResolutionOptions" :key="item.value" :value="item.value">
                  {{ item.label }}
                </option>
              </select>
            </div>
          </div>

          <div>
            <label class="mb-1 block text-xs font-semibold theme-text-muted">问题描述</label>
            <textarea
              v-model.trim="form.description"
              rows="5"
              class="form-input-lg min-h-32"
              placeholder="请描述遇到的问题，例如提示内容、发生时间、已尝试的步骤等。"
            />
          </div>

          <div v-if="submitError" class="rounded-xl border border-red-500/20 bg-red-500/10 p-3 text-sm text-red-500">
            {{ submitError }}
          </div>

          <div
            v-if="createdTicketNo"
            class="rounded-xl border border-emerald-200 bg-emerald-50/70 p-4 text-sm text-emerald-800 dark:border-emerald-900 dark:bg-emerald-950/30 dark:text-emerald-200"
          >
            <div class="font-semibold">售后工单已提交：{{ createdTicketNo }}</div>
            <div class="mt-3 flex flex-wrap gap-2">
              <button type="button" class="rounded-lg border px-3 py-2 text-xs font-semibold" @click="copyTicketNo">
                复制工单号
              </button>
              <router-link :to="ticketDetailTarget" class="rounded-lg theme-btn-primary px-3 py-2 text-xs font-bold">
                查看进度
              </router-link>
            </div>
          </div>

          <div class="flex flex-wrap items-center gap-3">
            <button
              type="submit"
              class="rounded-xl theme-btn-primary px-6 py-3 text-sm font-bold disabled:opacity-50"
              :disabled="submitting"
            >
              {{ submitting ? '提交中' : '提交售后工单' }}
            </button>
            <button
              type="button"
              class="rounded-xl border theme-btn-secondary px-6 py-3 text-sm font-semibold"
              @click="resetProblemFields"
            >
              清空问题信息
            </button>
          </div>
        </form>

        <aside class="theme-panel rounded-2xl p-6 h-fit space-y-4">
          <div>
            <h2 class="text-lg font-bold theme-text-primary">提交说明</h2>
            <p class="mt-2 text-sm theme-text-muted">
              平台会根据订单号、商品和卡密进行匹配。为保护卡密安全，页面不会在链接中携带卡密或订单密码。
            </p>
          </div>
          <div class="rounded-xl border theme-surface-soft p-4 text-xs theme-text-muted space-y-2">
            <p>1. 请输入收到的原始卡密。</p>
            <p>2. 描述越清晰，处理越快。</p>
            <p>3. 游客订单需要下单邮箱和订单查询密码。</p>
          </div>
          <section class="rounded-xl border theme-surface-soft p-4 text-xs theme-text-muted space-y-4">
            <div>
              <h3 class="text-sm font-bold theme-text-primary">售后规则说明</h3>
              <p class="mt-2">
                支持处理卡密无法使用、卡密内容与商品不符、重复发货、商品说明与实际不一致等问题。
              </p>
            </div>
            <div>
              <p class="font-semibold theme-text-primary">暂不支持的情况</p>
              <ul class="mt-2 list-disc space-y-1 pl-4">
                <li>用户自行操作错误导致失效。</li>
                <li>超出商品说明范围的使用要求。</li>
                <li>与订单无关、重复提交或恶意提交的问题。</li>
              </ul>
            </div>
            <div>
              <p class="font-semibold theme-text-primary">请准备的信息</p>
              <p class="mt-2">订单号、问题卡密、问题描述和可用联系方式。请勿在公开留言中填写额外敏感信息。</p>
            </div>
            <div>
              <p class="font-semibold theme-text-primary">处理时效</p>
              <p class="mt-2">
                管理员初步响应目标为 2 个工作小时内；需要供货商协助时，供货商应在 24 小时内处理。
                若 12 小时后仍未处理，平台可优先安排换卡，退款由管理员人工决定。
              </p>
            </div>
            <div>
              <p class="font-semibold theme-text-primary">换卡与退款</p>
              <p class="mt-2">
                经管理员核实为问题卡后可换卡，换卡由管理员最终确认。退款由管理员结合商品规则和实际支付情况处理。
              </p>
            </div>
            <div>
              <p class="font-semibold theme-text-primary">隐私与安全</p>
              <p class="mt-2">
                联系方式仅管理员可见，供货商默认看不到完整联系方式。不要把卡密发给非官方人员。
              </p>
            </div>
          </section>
          <div v-if="order" class="rounded-xl border theme-surface-soft p-4 text-xs theme-text-muted">
            <div class="font-semibold theme-text-primary">当前订单</div>
            <div class="mt-2">订单号：{{ order.order_no }}</div>
            <div>状态：{{ order.status }}</div>
            <div>可售后商品：{{ itemOptions.length }}</div>
          </div>
        </aside>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { guestAfterSaleAPI, guestOrderAPI, userAfterSaleAPI, userOrderAPI } from '../api'
import { useAppStore } from '../stores/app'
import { useUserAuthStore } from '../stores/userAuth'
import { copyText } from '../utils/clipboard'
import { buildSkuDisplayTextFromSnapshot } from '../utils/sku'
import {
  afterSaleReasonOptions,
  afterSaleResolutionOptions,
  createAfterSaleOrderItemOption,
  isAfterSaleFeatureAvailableForUi,
  orderSupportsAfterSale,
  readGuestOrderAuth,
  saveGuestOrderAuth,
  type AfterSaleOrderItemOption,
} from '../utils/afterSale'

const route = useRoute()
const router = useRouter()
const appStore = useAppStore()
const userAuthStore = useUserAuthStore()

const routeOrderNo = computed(() => String(route.params.order_no || route.query.order_no || '').trim())
const isGuestRoute = computed(() => route.name === 'guest-order-after-sale' || route.query.guest === '1')
const isGuestFlow = computed(() => isGuestRoute.value || !userAuthStore.isAuthenticated)
const afterSaleFeatureEnabled = computed(() => isAfterSaleFeatureAvailableForUi(appStore.config))

const order = ref<any>(null)
const itemOptions = ref<AfterSaleOrderItemOption[]>([])
const orderLoading = ref(false)
const submitting = ref(false)
const showCardSecret = ref(false)
const orderError = ref('')
const submitError = ref('')
const createdTicketNo = ref('')

const form = reactive({
  order_no: '',
  product_key: '',
  card_secret: '',
  contact_type: 'email',
  contact_value: '',
  reason: '',
  description: '',
  desired_resolution: 'replace',
})

const guestAuth = reactive({
  email: '',
  order_password: '',
})

const getLocalizedText = (jsonData: any) => {
  if (!jsonData) return ''
  if (typeof jsonData === 'string') return jsonData
  const locale = appStore.locale
  return jsonData[locale] || jsonData['zh-CN'] || jsonData['en-US'] || ''
}

const buildItemOptions = (rootOrder: any) => {
  const result: AfterSaleOrderItemOption[] = []
  const appendOrderItems = (orderNode: any) => {
    if (!orderNode || !Array.isArray(orderNode.items)) return
    for (const item of orderNode.items) {
      const option = createAfterSaleOrderItemOption(
        orderNode,
        item,
        getLocalizedText(item?.title) || `商品 #${item?.product_id || '-'}`,
        buildSkuDisplayTextFromSnapshot(item?.sku_snapshot, {
          locale: appStore.locale,
          fallback: '默认规格',
        }),
      )
      if (option) result.push(option)
    }
  }
  appendOrderItems(rootOrder)
  if (Array.isArray(rootOrder?.children)) {
    rootOrder.children.forEach(appendOrderItems)
  }
  return result
}

const selectPreferredItem = () => {
  const queryProductID = Number(route.query.product_id || 0)
  const querySKUId = Number(route.query.sku_id || 0)
  const queryOrderItemID = Number(route.query.order_item_id || 0)
  const preferred = itemOptions.value.find((item) => {
    if (queryOrderItemID && item.orderItemId !== queryOrderItemID) return false
    if (queryProductID && item.productId !== queryProductID) return false
    if (querySKUId && item.skuId !== querySKUId) return false
    return true
  })
  form.product_key = preferred?.key || (itemOptions.value.length === 1 ? (itemOptions.value[0]?.key || '') : '')
}

const loadOrder = async () => {
  orderError.value = ''
  submitError.value = ''
  const orderNo = String(form.order_no || '').trim()
  if (!orderNo) {
    orderError.value = '请先填写订单号。'
    return false
  }
  if (isGuestFlow.value) {
    if (!guestAuth.email || !guestAuth.order_password) {
      orderError.value = '游客订单需要填写下单邮箱和订单查询密码。'
      return false
    }
    saveGuestOrderAuth(guestAuth)
  }
  orderLoading.value = true
  try {
    const response = isGuestFlow.value
      ? await guestOrderAPI.detail(orderNo, {
          email: guestAuth.email,
          order_password: guestAuth.order_password,
        })
      : await userOrderAPI.detail(orderNo)
    order.value = response.data.data
    itemOptions.value = buildItemOptions(order.value)
    if (!orderSupportsAfterSale(order.value) || itemOptions.value.length === 0) {
      orderError.value = '这个订单暂时没有可发起售后的自动发货商品。'
    }
    selectPreferredItem()
    return true
  } catch (err: any) {
    order.value = null
    itemOptions.value = []
    orderError.value = friendlyAfterSaleError(err?.message || '订单加载失败，请检查订单信息。')
    return false
  } finally {
    orderLoading.value = false
  }
}

const selectedItem = computed(() =>
  itemOptions.value.find((item) => item.key === form.product_key) || null,
)

const buildContactPayload = () => {
  const value = String(form.contact_value || '').trim()
  const type = String(form.contact_type || '').trim()
  return {
    contact_qq: type === 'qq' ? value : undefined,
    contact_wechat: type === 'wechat' ? value : undefined,
    contact_phone: type === 'phone' ? value : undefined,
    contact_email: type === 'email' ? value : undefined,
  }
}

const validateForm = () => {
  if (!String(form.order_no || '').trim()) return '请填写订单号。'
  if (!selectedItem.value) return '请选择售后商品。'
  if (!String(form.card_secret || '').trim()) return '请填写问题卡密。'
  if (!String(form.contact_value || '').trim()) return '请填写联系方式。'
  if (!String(form.reason || '').trim()) return '请选择问题类型。'
  if (!String(form.description || '').trim()) return '请填写问题描述。'
  if (isGuestFlow.value && (!guestAuth.email || !guestAuth.order_password)) {
    return '游客订单需要填写下单邮箱和订单查询密码。'
  }
  return ''
}

const friendlyAfterSaleError = (message: string) => {
  const raw = String(message || '').toLowerCase()
  if (raw.includes('after-sale is disabled') || raw.includes('disabled')) return '售后功能当前未开启。'
  if (raw.includes('ticket already exists')) return '该卡密已有未完成的售后工单，请查看售后进度。'
  if (raw.includes('does not match')) return '订单、商品或卡密信息不匹配，请检查后再提交。'
  if (raw.includes('invalid')) return '提交信息不完整或格式不正确，请检查联系方式和描述。'
  if (raw.includes('not_found') || raw.includes('not found')) return '未找到对应订单或工单。'
  return message || '操作失败，请稍后重试。'
}

const handleSubmit = async () => {
  submitError.value = ''
  createdTicketNo.value = ''
  const validationError = validateForm()
  if (validationError) {
    submitError.value = validationError
    return
  }
  if (!order.value) {
    const loaded = await loadOrder()
    if (!loaded) return
  }
  const item = selectedItem.value
  if (!item) {
    submitError.value = '请选择售后商品。'
    return
  }
  submitting.value = true
  try {
    const payload = {
      order_no: item.orderNo || form.order_no,
      product_id: item.productId,
      sku_id: item.skuId,
      order_item_id: item.orderItemId,
      card_secret: String(form.card_secret || '').trim(),
      reason: form.reason,
      description: form.description,
      desired_resolution: form.desired_resolution,
      ...buildContactPayload(),
    }
    const response = isGuestFlow.value
      ? await guestAfterSaleAPI.create({
          ...payload,
          email: guestAuth.email,
          order_password: guestAuth.order_password,
        })
      : await userAfterSaleAPI.create(payload)
    createdTicketNo.value = response.data.data?.ticket?.ticket_no || ''
    form.card_secret = ''
    if (!createdTicketNo.value) {
      submitError.value = '工单已提交，但未返回工单号，请稍后从售后进度查询。'
    }
  } catch (err: any) {
    submitError.value = friendlyAfterSaleError(err?.message || '提交失败，请稍后重试。')
  } finally {
    submitting.value = false
  }
}

const ticketDetailTarget = computed(() => {
  const ticketNo = createdTicketNo.value
  if (!ticketNo) return '/after-sales/new'
  if (isGuestFlow.value) {
    return {
      name: 'after-sale-detail',
      params: { ticket_no: ticketNo },
      query: { guest: '1', order_no: selectedItem.value?.orderNo || form.order_no },
    }
  }
  return { name: 'after-sale-detail', params: { ticket_no: ticketNo } }
})

const copyTicketNo = async () => {
  if (!createdTicketNo.value) return
  try {
    await copyText(createdTicketNo.value)
  } catch {}
}

const resetProblemFields = () => {
  form.card_secret = ''
  form.contact_value = ''
  form.reason = ''
  form.description = ''
  form.desired_resolution = 'replace'
  submitError.value = ''
  createdTicketNo.value = ''
}

onMounted(() => {
  form.order_no = routeOrderNo.value
  if (isGuestFlow.value) {
    const saved = readGuestOrderAuth()
    guestAuth.email = saved.email
    guestAuth.order_password = saved.order_password
  }
  if (form.order_no && afterSaleFeatureEnabled.value) {
    void loadOrder()
  }
  if (!isGuestFlow.value && !userAuthStore.isAuthenticated && route.name === 'after-sale-new') {
    router.replace({ name: 'user-login', query: { redirect: route.fullPath } })
  }
})
</script>
