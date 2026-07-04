<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import SupplierLayout from '@/components/SupplierLayout.vue'
import { supplierAfterSaleApi, supplierProductApi } from '@/api'
import type { Pagination, SupplierAfterSaleTicket, SupplierProduct } from '@/api'
import { afterSaleStatusLabel, featureDisabledMessage, formatDate, maskCardSecret, productName } from '@/utils/format'

const route = useRoute()
const products = ref<SupplierProduct[]>([])
const tickets = ref<SupplierAfterSaleTicket[]>([])
const loading = ref(false)
const error = ref('')
const pagination = reactive<Pagination>({ page: 1, page_size: 20, total: 0, total_page: 1 })
const filters = reactive({
  product_id: typeof route.query.product_id === 'string' ? route.query.product_id : '',
  status: '',
  ticket_no: '',
})

const visibleTickets = computed(() => {
  const keyword = filters.ticket_no.trim().toLowerCase()
  if (!keyword) return tickets.value
  return tickets.value.filter((ticket) => ticket.ticket_no.toLowerCase().includes(keyword))
})

const loadProducts = async () => {
  const res = await supplierProductApi.list({ page: 1, page_size: 100 })
  products.value = Array.isArray(res.data.data) ? res.data.data : []
}

const fetchTickets = async (page = 1) => {
  loading.value = true
  error.value = ''
  try {
    const params: Record<string, unknown> = {
      page,
      page_size: pagination.page_size,
      product_id: filters.product_id || undefined,
      status: filters.status || undefined,
    }
    const res = await supplierAfterSaleApi.list(params)
    tickets.value = Array.isArray(res.data.data) ? res.data.data : []
    Object.assign(pagination, res.data.pagination || { page, page_size: pagination.page_size, total: tickets.value.length, total_page: 1 })
  } catch (err: any) {
    error.value = err?.message || featureDisabledMessage
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  await loadProducts().catch(() => undefined)
  await fetchTickets()
})
</script>

<template>
  <SupplierLayout>
    <section class="panel">
      <div class="section-title">
        <div>
          <h2>售后工单</h2>
          <p class="muted small">这里只显示分配给当前供应商的售后。</p>
        </div>
      </div>

      <div class="grid three" style="margin-bottom: 16px">
        <div class="field">
          <label>商品</label>
          <select v-model="filters.product_id" class="select" @change="fetchTickets(1)">
            <option value="">全部商品</option>
            <option v-for="product in products" :key="product.id" :value="String(product.id)">
              {{ productName(product) }}
            </option>
          </select>
        </div>
        <div class="field">
          <label>状态</label>
          <select v-model="filters.status" class="select" @change="fetchTickets(1)">
            <option value="">全部状态</option>
            <option value="pending">待处理</option>
            <option value="processing">处理中</option>
            <option value="waiting_supplier">等待供应商</option>
            <option value="supplier_resolved">我方已处理</option>
            <option value="resolved">已解决</option>
            <option value="closed">已关闭</option>
          </select>
        </div>
        <div class="field">
          <label>售后单号搜索</label>
          <input v-model="filters.ticket_no" class="input" placeholder="当前页过滤" />
        </div>
      </div>

      <div v-if="error" class="alert error">{{ error }}</div>
      <div v-if="loading" class="muted" style="margin: 14px 0">正在加载售后...</div>

      <div class="table-wrap">
        <table>
          <thead>
            <tr>
              <th>售后单号</th>
              <th>商品</th>
              <th>问题卡密</th>
              <th>原因</th>
              <th>状态</th>
              <th>创建时间</th>
              <th>最后回复</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="visibleTickets.length === 0">
              <td colspan="8" class="muted">暂无售后工单，或售后功能未启用</td>
            </tr>
            <tr v-for="ticket in visibleTickets" :key="ticket.id">
              <td class="mono">{{ ticket.ticket_no }}</td>
              <td>{{ productName(products.find((item) => item.id === ticket.product_id), ticket.product_id) }}</td>
              <td class="mono muted">{{ maskCardSecret('') }}<br /><span class="small">当前接口未返回卡密</span></td>
              <td>{{ ticket.reason || '-' }}</td>
              <td><span class="badge">{{ afterSaleStatusLabel(ticket.status) }}</span></td>
              <td>{{ formatDate(ticket.created_at) }}</td>
              <td>{{ formatDate(ticket.updated_at) }}</td>
              <td>
                <RouterLink class="btn ghost" :to="`/after-sales/${ticket.id}`">查看详情</RouterLink>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="pagination">
        <span class="muted small">共 {{ pagination.total }} 条，第 {{ pagination.page }} / {{ pagination.total_page }} 页</span>
        <div class="actions">
          <button class="btn ghost" :disabled="pagination.page <= 1" @click="fetchTickets(pagination.page - 1)">上一页</button>
          <button class="btn ghost" :disabled="pagination.page >= pagination.total_page" @click="fetchTickets(pagination.page + 1)">下一页</button>
        </div>
      </div>
    </section>
  </SupplierLayout>
</template>
