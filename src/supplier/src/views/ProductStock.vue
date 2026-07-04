<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import SupplierLayout from '@/components/SupplierLayout.vue'
import { supplierProductApi, supplierStockApi } from '@/api'
import type { Pagination, SupplierCard, SupplierProduct, SupplierStockSummary } from '@/api'
import { cardStatusLabel, featureDisabledMessage, formatDate, maskCardSecret, productName, skuLabel, toRFC3339 } from '@/utils/format'

const route = useRoute()
const productId = computed(() => Number(route.params.id || 0))

const product = ref<SupplierProduct | null>(null)
const summary = ref<SupplierStockSummary | null>(null)
const cards = ref<SupplierCard[]>([])
const loading = ref(false)
const actionLoading = ref(false)
const error = ref('')
const success = ref('')
const addResult = ref('')

const pagination = reactive<Pagination>({ page: 1, page_size: 20, total: 0, total_page: 1 })
const filters = reactive({
  sku_id: '',
  status: '',
  created_from: '',
  created_to: '',
})
const addForm = reactive({
  sku_id: '',
  secret: '',
  bulk_text: '',
})

const permission = computed(() => product.value?.permission)
const activeSkus = computed(() => product.value?.skus?.filter((sku) => sku.is_active) || [])

const parseSkuId = (raw?: string) => {
  const value = Number(raw || 0)
  return Number.isFinite(value) && value > 0 ? Math.floor(value) : undefined
}

const loadProduct = async () => {
  const res = await supplierProductApi.get(productId.value)
  product.value = res.data.data
  if (activeSkus.value.length === 1) {
    addForm.sku_id = String(activeSkus.value[0]!.id)
  }
}

const loadSummary = async () => {
  const res = await supplierStockApi.summary(productId.value, { sku_id: parseSkuId(filters.sku_id) })
  summary.value = res.data.data.summary
}

const loadCards = async (page = 1) => {
  if (!permission.value?.can_view_own_stock_detail) {
    cards.value = []
    return
  }
  const params: Record<string, unknown> = {
    page,
    page_size: pagination.page_size,
    sku_id: parseSkuId(filters.sku_id),
    status: filters.status || undefined,
    created_from: toRFC3339(filters.created_from),
    created_to: toRFC3339(filters.created_to),
  }
  const res = await supplierStockApi.cards(productId.value, params)
  cards.value = Array.isArray(res.data.data) ? res.data.data : []
  Object.assign(pagination, res.data.pagination || { page, page_size: pagination.page_size, total: cards.value.length, total_page: 1 })
}

const refresh = async (page = 1) => {
  loading.value = true
  error.value = ''
  success.value = ''
  try {
    if (!product.value) await loadProduct()
    await loadSummary()
    await loadCards(page)
  } catch (err: any) {
    error.value = err?.message || featureDisabledMessage
  } finally {
    loading.value = false
  }
}

const submitStock = async () => {
  error.value = ''
  success.value = ''
  addResult.value = ''
  if (!permission.value?.can_add_stock) {
    error.value = '你没有添加库存权限'
    return
  }
  const single = addForm.secret.trim()
  const rows = addForm.bulk_text
    .split(/\r?\n/)
    .map((item) => item.trim())
    .filter(Boolean)
  if (!single && rows.length === 0) {
    error.value = '请输入单条卡密或多行卡密'
    return
  }
  actionLoading.value = true
  try {
    const res = await supplierStockApi.add(productId.value, {
      sku_id: parseSkuId(addForm.sku_id),
      secret: single || undefined,
      secrets: rows.length ? rows : undefined,
    })
    const created = Number(res.data.data.created || 0)
    addResult.value = `添加成功：${created} 条；失败：0 条；重复：0 条`
    addForm.secret = ''
    addForm.bulk_text = ''
    await refresh(1)
  } catch (err: any) {
    const inputCount = (single ? 1 : 0) + rows.length
    addResult.value = `添加成功：0 条；失败：${inputCount} 条；重复：${String(err?.message || '').includes('重复') ? inputCount : 0} 条；原因：${err?.message || '提交失败'}`
  } finally {
    actionLoading.value = false
  }
}

const canDeleteCard = (card: SupplierCard) => {
  return permission.value?.can_delete_own_stock &&
    card.status === 'available' &&
    (!card.problem_status || card.problem_status === 'none') &&
    (!card.after_sale_status || card.after_sale_status === 'none')
}

const deleteCard = async (card: SupplierCard) => {
  if (!canDeleteCard(card)) return
  const ok = window.confirm(`确认删除库存 #${card.id}？只能删除自己添加且未售出的库存。`)
  if (!ok) return
  actionLoading.value = true
  error.value = ''
  success.value = ''
  try {
    await supplierStockApi.deleteCard(card.id)
    success.value = '库存已删除'
    await refresh(pagination.page)
  } catch (err: any) {
    error.value = err?.message || '删除失败'
  } finally {
    actionLoading.value = false
  }
}

const resetDaily = async () => {
  const ok = window.confirm('确认清零今日统计？这只会移动今日统计起点，不会删除库存或历史流水。')
  if (!ok) return
  actionLoading.value = true
  error.value = ''
  success.value = ''
  try {
    await supplierStockApi.dailyReset({ confirm: true, remark: `supplier portal reset product ${productId.value}` })
    success.value = '今日统计已清零'
    await refresh(pagination.page)
  } catch (err: any) {
    error.value = err?.message || '清零失败'
  } finally {
    actionLoading.value = false
  }
}

const displaySecret = (card: SupplierCard) => {
  if (card.secret_masked) return maskCardSecret(card.secret)
  return card.secret || '-'
}

onMounted(refresh)
</script>

<template>
  <SupplierLayout>
    <div class="grid">
      <div class="actions">
        <RouterLink to="/products" class="btn ghost">返回商品列表</RouterLink>
      </div>

      <div v-if="error" class="alert error">{{ error }}</div>
      <div v-if="success" class="alert success">{{ success }}</div>
      <div v-if="loading" class="panel muted">正在加载库存...</div>

      <section class="panel">
        <div class="section-title">
          <div>
            <h2>{{ productName(product, productId) }}</h2>
            <p class="muted small">卡密默认脱敏；只有后端返回完整卡密时才展示完整值。</p>
          </div>
          <button class="btn secondary" :disabled="actionLoading" @click="resetDaily">今日统计清零</button>
        </div>

        <div class="grid four">
          <div class="card stat" v-if="summary?.total_available !== undefined">
            <span class="muted">商品总可售</span>
            <span class="stat-value">{{ summary.total_available }}</span>
          </div>
          <div class="card stat">
            <span class="muted">我的可售</span>
            <span class="stat-value">{{ summary?.my_available ?? '-' }}</span>
          </div>
          <div class="card stat">
            <span class="muted">今日添加</span>
            <span class="stat-value">{{ summary?.today_added ?? '-' }}</span>
          </div>
          <div class="card stat">
            <span class="muted">今日删除</span>
            <span class="stat-value">{{ summary?.today_deleted ?? '-' }}</span>
          </div>
        </div>
      </section>

      <section v-if="permission?.can_add_stock" class="panel">
        <div class="section-title">
          <h2>添加库存</h2>
        </div>
        <div class="form-grid">
          <div class="field">
            <label>SKU</label>
            <select v-model="addForm.sku_id" class="select">
              <option value="">默认 / 无 SKU</option>
              <option v-for="sku in activeSkus" :key="sku.id" :value="String(sku.id)">
                {{ skuLabel(sku) }}
              </option>
            </select>
          </div>
          <div class="form-grid two">
            <div class="field">
              <label>单条卡密</label>
              <input v-model="addForm.secret" class="input" type="password" placeholder="提交后不会在页面回显完整值" />
            </div>
            <div class="field">
              <label>多行批量卡密</label>
              <textarea v-model="addForm.bulk_text" class="textarea" placeholder="每行一条；空行自动忽略" />
            </div>
          </div>
          <div class="actions">
            <button class="btn" :disabled="actionLoading" @click="submitStock">
              {{ actionLoading ? '提交中...' : '添加库存' }}
            </button>
            <span v-if="addResult" class="alert">{{ addResult }}</span>
          </div>
        </div>
      </section>

      <section v-else class="alert">你当前没有添加库存权限。</section>

      <section class="panel">
        <div class="section-title">
          <h2>我的库存</h2>
          <div class="actions">
            <select v-model="filters.sku_id" class="select" style="width: 180px" @change="refresh(1)">
              <option value="">全部 SKU</option>
              <option v-for="sku in activeSkus" :key="sku.id" :value="String(sku.id)">
                {{ skuLabel(sku) }}
              </option>
            </select>
            <select v-model="filters.status" class="select" style="width: 150px" @change="refresh(1)">
              <option value="">全部状态</option>
              <option value="available">可售</option>
              <option value="reserved">锁定</option>
              <option value="used">已售出</option>
            </select>
          </div>
        </div>

        <div v-if="!permission?.can_view_own_stock_detail" class="alert">
          你当前没有查看库存明细权限。
        </div>

        <div v-else class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>ID</th>
                <th>SKU</th>
                <th>卡密</th>
                <th>状态</th>
                <th>售后状态</th>
                <th>添加时间</th>
                <th>操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="cards.length === 0">
                <td colspan="7" class="muted">暂无库存</td>
              </tr>
              <tr v-for="card in cards" :key="card.id">
                <td>#{{ card.id }}</td>
                <td>{{ skuLabel(activeSkus.find((sku) => sku.id === card.sku_id), card.sku_id) }}</td>
                <td class="mono">
                  {{ displaySecret(card) }}
                  <span v-if="card.secret_masked" class="badge neutral">已脱敏</span>
                </td>
                <td><span class="badge">{{ cardStatusLabel(card.status) }}</span></td>
                <td class="small">
                  问题：{{ card.problem_status || 'none' }}<br />
                  售后：{{ card.after_sale_status || 'none' }}
                </td>
                <td>{{ formatDate(card.created_at) }}</td>
                <td>
                  <button
                    v-if="canDeleteCard(card)"
                    class="btn danger"
                    :disabled="actionLoading"
                    @click="deleteCard(card)"
                  >
                    删除
                  </button>
                  <span v-else class="muted small">不可删除</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="pagination">
          <span class="muted small">共 {{ pagination.total }} 条，第 {{ pagination.page }} / {{ pagination.total_page }} 页</span>
          <div class="actions">
            <button class="btn ghost" :disabled="pagination.page <= 1" @click="refresh(pagination.page - 1)">上一页</button>
            <button class="btn ghost" :disabled="pagination.page >= pagination.total_page" @click="refresh(pagination.page + 1)">下一页</button>
          </div>
        </div>
      </section>
    </div>
  </SupplierLayout>
</template>
