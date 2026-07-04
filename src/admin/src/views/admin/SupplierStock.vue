<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import { adminAPI } from '@/api/admin'
import type { AdminProduct, AdminSupplier, AdminSupplierCard } from '@/api/types'
import IdCell from '@/components/IdCell.vue'
import ListPagination from '@/components/ListPagination.vue'
import TableSkeleton from '@/components/TableSkeleton.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { formatDate, toRFC3339 } from '@/utils/format'
import { notifyError } from '@/utils/notify'
import {
  ALL_VALUE,
  applyPagination,
  defaultPagination,
  errorMessage,
  extractRows,
  maskSecret,
  normalizeSelect,
  pageSizeOptions,
  parseOptionalId,
  productLabel,
  supplierLabel,
} from './supplierAdminUtils'

const suppliers = ref<AdminSupplier[]>([])
const products = ref<AdminProduct[]>([])
const cards = ref<AdminSupplierCard[]>([])
const loading = ref(false)
const supplierLoading = ref(false)
const productLoading = ref(false)
const pagination = reactive(defaultPagination())

const filters = reactive({
  supplier_id: '',
  product_id: ALL_VALUE,
  sku_id: '',
  status: ALL_VALUE,
  created_from: '',
  created_to: '',
  supplier_keyword: '',
  product_keyword: '',
})

const statusOptions = [
  { value: ALL_VALUE, label: '全部状态' },
  { value: 'available', label: '可售' },
  { value: 'reserved', label: '锁定' },
  { value: 'used', label: '已售出' },
  { value: 'deleted', label: '已删除' },
  { value: 'problem', label: '售后中/问题卡' },
]

const fetchSuppliers = async () => {
  supplierLoading.value = true
  try {
    const keyword = filters.supplier_keyword.trim()
    const params: Record<string, unknown> = { page: 1, page_size: 100 }
    if (keyword) {
      params.keyword = keyword
      params.search = keyword
    }
    const res = await adminAPI.listSuppliers(params)
    suppliers.value = extractRows<AdminSupplier>(res)
  } catch (error: any) {
    notifyError(errorMessage(error))
  } finally {
    supplierLoading.value = false
  }
}

const fetchProducts = async () => {
  productLoading.value = true
  try {
    const keyword = filters.product_keyword.trim()
    const params: Record<string, unknown> = { page: 1, page_size: 100 }
    if (keyword) {
      params.keyword = keyword
      params.search = keyword
    }
    const res = await adminAPI.getProducts(params)
    products.value = extractRows<AdminProduct>(res)
  } catch (error: any) {
    notifyError(errorMessage(error))
  } finally {
    productLoading.value = false
  }
}

const fetchCards = async (page = 1) => {
  const supplierId = parseOptionalId(filters.supplier_id)
  if (!supplierId) {
    cards.value = []
    pagination.page = 1
    pagination.total = 0
    pagination.total_page = 1
    return
  }
  loading.value = true
  try {
    const params: Record<string, unknown> = {
      page,
      page_size: pagination.page_size,
    }
    const productId = parseOptionalId(filters.product_id)
    const skuId = parseOptionalId(filters.sku_id)
    const status = normalizeSelect(filters.status)
    if (productId) params.product_id = productId
    if (skuId) params.sku_id = skuId
    if (status) params.status = status
    if (filters.created_from) params.created_from = toRFC3339(filters.created_from)
    if (filters.created_to) params.created_to = toRFC3339(filters.created_to)
    const res = await adminAPI.getSupplierCards(supplierId, params)
    cards.value = extractRows<AdminSupplierCard>(res)
    applyPagination(pagination, res.data?.pagination)
  } catch (error: any) {
    notifyError(errorMessage(error))
  } finally {
    loading.value = false
  }
}

const debouncedSuppliers = useDebounceFn(fetchSuppliers, 300)
const debouncedProducts = useDebounceFn(fetchProducts, 300)

const changePageSize = (pageSize: number) => {
  pagination.page_size = pageSize
  fetchCards(1)
}

const statusVariant = (status?: string) => {
  if (status === 'available') return 'default'
  if (status === 'used') return 'secondary'
  if (status === 'reserved' || status === 'locked') return 'outline'
  if (status === 'deleted' || status === 'problem') return 'destructive'
  return 'outline'
}

const cardSecretText = (card: AdminSupplierCard) => card.masked_secret || maskSecret(card.secret)

onMounted(() => {
  fetchSuppliers()
  fetchProducts()
})
</script>

<template>
  <div class="space-y-4 p-4 md:p-6">
    <div>
      <h1 class="text-2xl font-bold">供应商库存</h1>
      <p class="mt-1 text-sm text-muted-foreground">
        查看供应商添加的卡密库存。页面默认脱敏，不展示完整卡密。
      </p>
    </div>

    <div class="rounded-md border p-4">
      <div class="grid gap-4 md:grid-cols-3 xl:grid-cols-6">
        <div class="space-y-2 md:col-span-2">
          <Label>供应商</Label>
          <div class="flex gap-2">
            <Input
              v-model="filters.supplier_keyword"
              placeholder="搜索供应商"
              @update:model-value="debouncedSuppliers"
            />
            <Button variant="outline" :disabled="supplierLoading" @click="fetchSuppliers">
              {{ supplierLoading ? '加载中' : '刷新' }}
            </Button>
          </div>
          <Select v-model="filters.supplier_id" @update:model-value="fetchCards(1)">
            <SelectTrigger>
              <SelectValue placeholder="选择供应商" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="supplier in suppliers" :key="supplier.id" :value="String(supplier.id)">
                {{ supplierLabel(supplier) }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>

        <div class="space-y-2 md:col-span-2">
          <Label>商品</Label>
          <div class="flex gap-2">
            <Input
              v-model="filters.product_keyword"
              placeholder="搜索商品"
              @update:model-value="debouncedProducts"
            />
            <Button variant="outline" :disabled="productLoading" @click="fetchProducts">
              {{ productLoading ? '加载中' : '刷新' }}
            </Button>
          </div>
          <Select v-model="filters.product_id" @update:model-value="fetchCards(1)">
            <SelectTrigger>
              <SelectValue placeholder="全部商品" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem :value="ALL_VALUE">全部商品</SelectItem>
              <SelectItem v-for="product in products" :key="product.id" :value="String(product.id)">
                {{ productLabel(product) }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>

        <div class="space-y-2">
          <Label>SKU ID</Label>
          <Input v-model="filters.sku_id" type="number" placeholder="可选" @keyup.enter="fetchCards(1)" />
        </div>

        <div class="space-y-2">
          <Label>状态</Label>
          <Select v-model="filters.status" @update:model-value="fetchCards(1)">
            <SelectTrigger>
              <SelectValue placeholder="状态" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="option in statusOptions" :key="option.value" :value="option.value">
                {{ option.label }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>

        <div class="space-y-2 md:col-span-2">
          <Label>添加时间开始</Label>
          <Input v-model="filters.created_from" type="datetime-local" />
        </div>
        <div class="space-y-2 md:col-span-2">
          <Label>添加时间结束</Label>
          <Input v-model="filters.created_to" type="datetime-local" />
        </div>
        <div class="flex items-end gap-2 md:col-span-2">
          <Button @click="fetchCards(1)">查询库存</Button>
          <Button
            variant="outline"
            @click="filters.product_id = ALL_VALUE; filters.sku_id = ''; filters.status = ALL_VALUE; filters.created_from = ''; filters.created_to = ''; fetchCards(1)"
          >
            重置筛选
          </Button>
        </div>
      </div>
    </div>

    <div class="overflow-x-auto rounded-md border">
      <Table class="min-w-[1180px]">
        <TableHeader>
          <TableRow>
            <TableHead>ID</TableHead>
            <TableHead>供应商</TableHead>
            <TableHead>商品</TableHead>
            <TableHead>SKU</TableHead>
            <TableHead>卡密</TableHead>
            <TableHead>状态</TableHead>
            <TableHead>来源</TableHead>
            <TableHead>订单</TableHead>
            <TableHead>售后状态</TableHead>
            <TableHead>添加时间</TableHead>
            <TableHead>更新时间</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-if="loading">
            <TableCell :colspan="11" class="p-0">
              <TableSkeleton :columns="11" :rows="5" />
            </TableCell>
          </TableRow>
          <TableRow v-else-if="!filters.supplier_id">
            <TableCell :colspan="11" class="py-8 text-center text-muted-foreground">
              请选择供应商后查询库存
            </TableCell>
          </TableRow>
          <TableRow v-else-if="cards.length === 0">
            <TableCell :colspan="11" class="py-8 text-center text-muted-foreground">
              暂无库存记录
            </TableCell>
          </TableRow>
          <TableRow v-for="card in cards" v-else :key="card.id">
            <TableCell><IdCell :value="card.id" /></TableCell>
            <TableCell>{{ supplierLabel(card.supplier || suppliers.find((item) => item.id === card.supplier_id)) }}</TableCell>
            <TableCell>{{ productLabel(card.product, card.product_id) }}</TableCell>
            <TableCell>{{ card.sku_id || '-' }}</TableCell>
            <TableCell class="font-mono text-xs">{{ cardSecretText(card) }}</TableCell>
            <TableCell>
              <Badge :variant="statusVariant(card.status)">{{ card.status || '-' }}</Badge>
            </TableCell>
            <TableCell>{{ card.source_type || '-' }}</TableCell>
            <TableCell>{{ card.order_id ? `#${card.order_id}` : '-' }}</TableCell>
            <TableCell>
              <div class="space-y-1 text-xs">
                <div>问题：{{ card.problem_status || '-' }}</div>
                <div>售后：{{ card.after_sale_status || '-' }}</div>
              </div>
            </TableCell>
            <TableCell class="text-xs">{{ formatDate(card.created_at) || '-' }}</TableCell>
            <TableCell class="text-xs">{{ formatDate(card.updated_at) || '-' }}</TableCell>
          </TableRow>
        </TableBody>
      </Table>
      <ListPagination
        :page="pagination.page"
        :total-page="pagination.total_page"
        :total="pagination.total"
        :page-size="pagination.page_size"
        :page-size-options="pageSizeOptions"
        @change-page="fetchCards"
        @change-page-size="changePageSize"
      />
    </div>
  </div>
</template>
