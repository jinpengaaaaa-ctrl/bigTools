<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import SupplierLayout from '@/components/SupplierLayout.vue'
import { supplierAfterSaleApi, supplierProductApi, supplierStockApi } from '@/api'
import type { SupplierAfterSaleTicket, SupplierProduct, SupplierStockSummary } from '@/api'
import { afterSaleStatusLabel, featureDisabledMessage, formatDate, productName, supplierStatusLabel } from '@/utils/format'
import { useSupplierAuthStore } from '@/stores/auth'

const auth = useSupplierAuthStore()
const products = ref<SupplierProduct[]>([])
const summaries = ref<Record<number, SupplierStockSummary>>({})
const afterSales = ref<SupplierAfterSaleTicket[]>([])
const loading = ref(false)
const error = ref('')

const pendingAfterSales = computed(() =>
  afterSales.value.filter((item) => !['supplier_resolved', 'resolved', 'rejected', 'closed'].includes(item.status)).length,
)
const handledAfterSales = computed(() =>
  afterSales.value.filter((item) => ['supplier_resolved', 'resolved', 'closed'].includes(item.status)).length,
)
const todayAdded = computed(() =>
  Object.values(summaries.value).reduce((sum, item) => sum + Number(item.today_added || 0), 0),
)
const todayDeleted = computed(() =>
  Object.values(summaries.value).reduce((sum, item) => sum + Number(item.today_deleted || 0), 0),
)
const myAvailable = computed(() =>
  Object.values(summaries.value).reduce((sum, item) => sum + Number(item.my_available || 0), 0),
)

const loadDashboard = async () => {
  loading.value = true
  error.value = ''
  try {
    await auth.loadPublicConfig()
    await auth.fetchProfile()
    const productRes = await supplierProductApi.list({ page: 1, page_size: 100 })
    products.value = Array.isArray(productRes.data.data) ? productRes.data.data : []

    const summaryResults = await Promise.allSettled(
      products.value.map((product) => supplierStockApi.summary(product.id)),
    )
    const nextSummaries: Record<number, SupplierStockSummary> = {}
    summaryResults.forEach((result, index) => {
      if (result.status === 'fulfilled') {
        const summary = result.value.data.data.summary
        if (summary) nextSummaries[products.value[index]!.id] = summary
      }
    })
    summaries.value = nextSummaries

    if (auth.afterSaleEnabled) {
      try {
        const afterSaleRes = await supplierAfterSaleApi.list({ page: 1, page_size: 100 })
        afterSales.value = Array.isArray(afterSaleRes.data.data) ? afterSaleRes.data.data : []
      } catch (err: any) {
        if (String(err?.message || '').includes('功能未启用')) {
          afterSales.value = []
        } else {
          throw err
        }
      }
    } else {
      afterSales.value = []
    }
  } catch (err: any) {
    error.value = err?.message || featureDisabledMessage
  } finally {
    loading.value = false
  }
}

onMounted(loadDashboard)
</script>

<template>
  <SupplierLayout>
    <div class="grid">
      <div v-if="error" class="alert error">{{ error }}</div>
      <div v-if="loading" class="panel muted">正在加载仪表盘...</div>

      <section class="grid four">
        <div class="card stat">
          <span class="muted">账号状态</span>
          <span class="stat-value">{{ supplierStatusLabel(auth.profile?.status) }}</span>
          <span class="small muted">最近登录：{{ formatDate(auth.profile?.last_login_at) }}</span>
        </div>
        <div class="card stat">
          <span class="muted">授权商品</span>
          <span class="stat-value">{{ products.length }}</span>
          <RouterLink to="/products" class="small" style="color: #1262ff">查看商品</RouterLink>
        </div>
        <div class="card stat">
          <span class="muted">我的可售库存</span>
          <span class="stat-value">{{ myAvailable }}</span>
          <span class="small muted">来自已加载授权商品统计</span>
        </div>
        <div v-if="auth.afterSaleEnabled" class="card stat">
          <span class="muted">待处理售后</span>
          <span class="stat-value">{{ pendingAfterSales }}</span>
          <RouterLink to="/after-sales" class="small" style="color: #1262ff">处理售后</RouterLink>
        </div>
      </section>

      <section class="grid four">
        <div class="card stat">
          <span class="muted">今日添加</span>
          <span class="stat-value">{{ todayAdded }}</span>
        </div>
        <div class="card stat">
          <span class="muted">今日删除</span>
          <span class="stat-value">{{ todayDeleted }}</span>
        </div>
        <div v-if="auth.afterSaleEnabled" class="card stat">
          <span class="muted">已处理售后</span>
          <span class="stat-value">{{ handledAfterSales }}</span>
        </div>
        <div class="card stat">
          <span class="muted">统计说明</span>
          <span class="small">当前阶段没有独立 dashboard API，本页用商品、库存统计、售后列表接口组合计算。</span>
        </div>
      </section>

      <section class="panel">
        <div class="section-title">
          <h2>最近授权商品</h2>
          <RouterLink to="/products" class="btn ghost">全部商品</RouterLink>
        </div>
        <div class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>商品</th>
                <th>我的库存</th>
                <th>今日添加</th>
                <th>今日删除</th>
                <th>权限</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="products.length === 0">
                <td colspan="5" class="muted">暂无授权商品</td>
              </tr>
              <tr v-for="product in products.slice(0, 6)" :key="product.id">
                <td>{{ productName(product) }}</td>
                <td>{{ summaries[product.id]?.my_available ?? '-' }}</td>
                <td>{{ summaries[product.id]?.today_added ?? '-' }}</td>
                <td>{{ summaries[product.id]?.today_deleted ?? '-' }}</td>
                <td>
                  <span v-if="product.permission.can_add_stock" class="badge success">可加库存</span>
                  <span v-if="auth.afterSaleEnabled && product.permission.can_handle_after_sale" class="badge">可处理售后</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <section v-if="auth.afterSaleEnabled" class="panel">
        <div class="section-title">
          <h2>最近售后</h2>
          <RouterLink to="/after-sales" class="btn ghost">全部售后</RouterLink>
        </div>
        <div class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>售后单</th>
                <th>商品</th>
                <th>状态</th>
                <th>更新时间</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="afterSales.length === 0">
                <td colspan="4" class="muted">暂无售后，或售后功能未启用</td>
              </tr>
              <tr v-for="ticket in afterSales.slice(0, 6)" :key="ticket.id">
                <td class="mono">{{ ticket.ticket_no }}</td>
                <td>{{ productName(products.find((item) => item.id === ticket.product_id), ticket.product_id) }}</td>
                <td><span class="badge">{{ afterSaleStatusLabel(ticket.status) }}</span></td>
                <td>{{ formatDate(ticket.updated_at) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </div>
  </SupplierLayout>
</template>
