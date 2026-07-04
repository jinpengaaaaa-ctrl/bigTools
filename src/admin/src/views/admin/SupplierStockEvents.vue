<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import { adminAPI } from '@/api/admin'
import type { AdminProduct, AdminStockEvent, AdminSupplier } from '@/api/types'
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
  normalizeSelect,
  pageSizeOptions,
  parseOptionalId,
  productLabel,
  stockEventLabel,
  supplierLabel,
} from './supplierAdminUtils'

const suppliers = ref<AdminSupplier[]>([])
const products = ref<AdminProduct[]>([])
const events = ref<AdminStockEvent[]>([])
const loading = ref(false)
const supplierLoading = ref(false)
const productLoading = ref(false)
const pagination = reactive(defaultPagination())

const filters = reactive({
  supplier_id: '',
  product_id: ALL_VALUE,
  sku_id: '',
  event_type: ALL_VALUE,
  created_from: '',
  created_to: '',
  supplier_keyword: '',
  product_keyword: '',
})

const eventTypeOptions = [
  { value: ALL_VALUE, label: '全部事件' },
  { value: 'import', label: '添加库存' },
  { value: 'delete', label: '删除库存' },
  { value: 'reserve', label: '锁定库存' },
  { value: 'release', label: '释放库存' },
  { value: 'use', label: '售出库存' },
  { value: 'mark_problem', label: '标记售后' },
  { value: 'replace', label: '换卡' },
  { value: 'daily_reset', label: '今日统计清零' },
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

const fetchEvents = async (page = 1) => {
  const supplierId = parseOptionalId(filters.supplier_id)
  if (!supplierId) {
    events.value = []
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
    const eventType = normalizeSelect(filters.event_type)
    if (productId) params.product_id = productId
    if (skuId) params.sku_id = skuId
    if (eventType) params.event_type = eventType
    if (filters.created_from) params.created_from = toRFC3339(filters.created_from)
    if (filters.created_to) params.created_to = toRFC3339(filters.created_to)
    const res = await adminAPI.getSupplierStockEvents(supplierId, params)
    events.value = extractRows<AdminStockEvent>(res)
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
  fetchEvents(1)
}

const eventVariant = (eventType?: string) => {
  if (eventType === 'import') return 'default'
  if (eventType === 'delete' || eventType === 'mark_problem') return 'destructive'
  if (eventType === 'replace' || eventType === 'daily_reset') return 'secondary'
  return 'outline'
}

const actorText = (event: AdminStockEvent) => {
  const type = event.actor_type || '-'
  if (!event.actor_id) return type
  return `${type} #${event.actor_id}`
}

onMounted(() => {
  fetchSuppliers()
  fetchProducts()
})
</script>

<template>
  <div class="space-y-4 p-4 md:p-6">
    <div>
      <h1 class="text-2xl font-bold">供应商库存流水</h1>
      <p class="mt-1 text-sm text-muted-foreground">
        按供应商、商品、事件类型和时间范围追踪库存变更。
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
          <Select v-model="filters.supplier_id" @update:model-value="fetchEvents(1)">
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
          <Select v-model="filters.product_id" @update:model-value="fetchEvents(1)">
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
          <Input v-model="filters.sku_id" type="number" placeholder="可选" @keyup.enter="fetchEvents(1)" />
        </div>

        <div class="space-y-2">
          <Label>事件类型</Label>
          <Select v-model="filters.event_type" @update:model-value="fetchEvents(1)">
            <SelectTrigger>
              <SelectValue placeholder="事件类型" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="option in eventTypeOptions" :key="option.value" :value="option.value">
                {{ option.label }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>

        <div class="space-y-2 md:col-span-2">
          <Label>开始时间</Label>
          <Input v-model="filters.created_from" type="datetime-local" />
        </div>
        <div class="space-y-2 md:col-span-2">
          <Label>结束时间</Label>
          <Input v-model="filters.created_to" type="datetime-local" />
        </div>
        <div class="flex items-end gap-2 md:col-span-2">
          <Button @click="fetchEvents(1)">查询流水</Button>
          <Button
            variant="outline"
            @click="filters.product_id = ALL_VALUE; filters.sku_id = ''; filters.event_type = ALL_VALUE; filters.created_from = ''; filters.created_to = ''; fetchEvents(1)"
          >
            重置筛选
          </Button>
        </div>
      </div>
    </div>

    <div class="overflow-x-auto rounded-md border">
      <Table class="min-w-[1120px]">
        <TableHeader>
          <TableRow>
            <TableHead>ID</TableHead>
            <TableHead>供应商</TableHead>
            <TableHead>商品</TableHead>
            <TableHead>卡密标记</TableHead>
            <TableHead>事件</TableHead>
            <TableHead>数量</TableHead>
            <TableHead>操作人</TableHead>
            <TableHead>备注</TableHead>
            <TableHead>时间</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-if="loading">
            <TableCell :colspan="9" class="p-0">
              <TableSkeleton :columns="9" :rows="5" />
            </TableCell>
          </TableRow>
          <TableRow v-else-if="!filters.supplier_id">
            <TableCell :colspan="9" class="py-8 text-center text-muted-foreground">
              请选择供应商后查询库存流水
            </TableCell>
          </TableRow>
          <TableRow v-else-if="events.length === 0">
            <TableCell :colspan="9" class="py-8 text-center text-muted-foreground">
              暂无库存流水
            </TableCell>
          </TableRow>
          <TableRow v-for="event in events" v-else :key="event.id">
            <TableCell><IdCell :value="event.id" /></TableCell>
            <TableCell>{{ supplierLabel(event.supplier || suppliers.find((item) => item.id === event.supplier_id)) }}</TableCell>
            <TableCell>{{ productLabel(event.product, event.product_id) }}</TableCell>
            <TableCell>{{ event.card_secret_id ? `#${event.card_secret_id}` : '-' }}</TableCell>
            <TableCell>
              <Badge :variant="eventVariant(event.event_type)">
                {{ stockEventLabel(event.event_type) }}
              </Badge>
              <div class="mt-1 text-xs text-muted-foreground">{{ event.event_type }}</div>
            </TableCell>
            <TableCell>{{ event.quantity }}</TableCell>
            <TableCell>{{ actorText(event) }}</TableCell>
            <TableCell class="max-w-[260px] whitespace-pre-wrap text-xs">{{ event.remark || '-' }}</TableCell>
            <TableCell class="text-xs">{{ formatDate(event.created_at) || '-' }}</TableCell>
          </TableRow>
        </TableBody>
      </Table>
      <ListPagination
        :page="pagination.page"
        :total-page="pagination.total_page"
        :total="pagination.total"
        :page-size="pagination.page_size"
        :page-size-options="pageSizeOptions"
        @change-page="fetchEvents"
        @change-page-size="changePageSize"
      />
    </div>
  </div>
</template>
