<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { RouterLink } from 'vue-router'
import SupplierLayout from '@/components/SupplierLayout.vue'
import { supplierProductApi, supplierStockApi } from '@/api'
import type { Pagination, SupplierProduct, SupplierStockSummary } from '@/api'
import { featureDisabledMessage, productName } from '@/utils/format'
import { useSupplierAuthStore } from '@/stores/auth'

const auth = useSupplierAuthStore()
const products = ref<SupplierProduct[]>([])
const summaries = ref<Record<number, SupplierStockSummary>>({})
const loading = ref(false)
const error = ref('')
const pagination = reactive<Pagination>({ page: 1, page_size: 20, total: 0, total_page: 1 })

const fetchProducts = async (page = 1) => {
  loading.value = true
  error.value = ''
  try {
    const res = await supplierProductApi.list({ page, page_size: pagination.page_size })
    products.value = Array.isArray(res.data.data) ? res.data.data : []
    Object.assign(pagination, res.data.pagination || { page, page_size: pagination.page_size, total: products.value.length, total_page: 1 })

    const summaryResults = await Promise.allSettled(products.value.map((product) => supplierStockApi.summary(product.id)))
    const next: Record<number, SupplierStockSummary> = {}
    summaryResults.forEach((result, index) => {
      if (result.status === 'fulfilled') {
        next[products.value[index]!.id] = result.value.data.data.summary
      }
    })
    summaries.value = next
  } catch (err: any) {
    error.value = err?.message || featureDisabledMessage
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  void auth.loadPublicConfig()
  void fetchProducts()
})
</script>

<template>
  <SupplierLayout>
    <section class="panel">
      <div class="section-title">
        <div>
          <h2>授权商品</h2>
          <p class="muted small">这里只显示管理员授权给你的商品。</p>
        </div>
      </div>

      <div v-if="error" class="alert error">{{ error }}</div>
      <div v-if="loading" class="muted" style="margin: 14px 0">正在加载商品...</div>

      <div class="table-wrap">
        <table>
          <thead>
            <tr>
              <th>商品</th>
              <th>状态</th>
              <th>总可售</th>
              <th>我的库存</th>
              <th>今日添加</th>
              <th>今日删除</th>
              <th>权限</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="products.length === 0">
              <td colspan="8" class="muted">暂无授权商品，或供货端功能未启用</td>
            </tr>
            <tr v-for="product in products" :key="product.id">
              <td>
                <div style="font-weight: 800">{{ productName(product) }}</div>
                <div class="small muted">SKU：{{ product.skus?.length || 0 }}</div>
              </td>
              <td>
                <span class="badge" :class="product.is_active ? 'success' : 'danger'">
                  {{ product.is_active ? '启用' : '停用' }}
                </span>
              </td>
              <td>{{ product.permission.can_view_total_stock ? (summaries[product.id]?.total_available ?? '-') : '无权限' }}</td>
              <td>{{ summaries[product.id]?.my_available ?? '-' }}</td>
              <td>{{ summaries[product.id]?.today_added ?? '-' }}</td>
              <td>{{ summaries[product.id]?.today_deleted ?? '-' }}</td>
              <td>
                <div class="actions">
                  <span class="badge" :class="product.permission.can_add_stock ? 'success' : 'neutral'">
                    {{ product.permission.can_add_stock ? '可加库存' : '不可加库存' }}
                  </span>
                  <span class="badge" :class="product.permission.can_delete_own_stock ? 'success' : 'neutral'">
                    {{ product.permission.can_delete_own_stock ? '可删库存' : '不可删库存' }}
                  </span>
                  <span v-if="auth.afterSaleEnabled" class="badge" :class="product.permission.can_handle_after_sale ? 'success' : 'neutral'">
                    {{ product.permission.can_handle_after_sale ? '可处理售后' : '不可处理售后' }}
                  </span>
                </div>
              </td>
              <td>
                <div class="actions">
                  <RouterLink
                    v-if="product.permission.can_view_own_stock_detail"
                    class="btn ghost"
                    :to="`/products/${product.id}/stock`"
                  >
                    查看库存
                  </RouterLink>
                  <RouterLink
                    v-if="auth.afterSaleEnabled && product.permission.can_handle_after_sale"
                    class="btn ghost"
                    :to="{ path: '/after-sales', query: { product_id: product.id } }"
                  >
                    查看售后
                  </RouterLink>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="pagination">
        <span class="muted small">共 {{ pagination.total }} 条，第 {{ pagination.page }} / {{ pagination.total_page }} 页</span>
        <div class="actions">
          <button class="btn ghost" :disabled="pagination.page <= 1" @click="fetchProducts(pagination.page - 1)">上一页</button>
          <button class="btn ghost" :disabled="pagination.page >= pagination.total_page" @click="fetchProducts(pagination.page + 1)">下一页</button>
        </div>
      </div>
    </section>
  </SupplierLayout>
</template>
