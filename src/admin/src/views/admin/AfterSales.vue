<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import { adminAPI } from '@/api/admin'
import type {
  AdminAfterSaleMessage,
  AdminAfterSaleStatusHistory,
  AdminAfterSaleTicket,
  AdminProduct,
  AdminSupplier,
} from '@/api/types'
import IdCell from '@/components/IdCell.vue'
import ListPagination from '@/components/ListPagination.vue'
import TableSkeleton from '@/components/TableSkeleton.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Dialog, DialogFooter, DialogHeader, DialogScrollContent, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Textarea } from '@/components/ui/textarea'
import { confirmAction } from '@/utils/confirm'
import { formatDate, toRFC3339 } from '@/utils/format'
import { notifyError, notifySuccess } from '@/utils/notify'
import {
  ALL_VALUE,
  afterSaleStatusLabel,
  applyPagination,
  defaultPagination,
  errorMessage,
  extractRows,
  normalizeSelect,
  pageSizeOptions,
  parseOptionalId,
  productLabel,
  supplierLabel,
} from './supplierAdminUtils'

const suppliers = ref<AdminSupplier[]>([])
const products = ref<AdminProduct[]>([])
const tickets = ref<AdminAfterSaleTicket[]>([])
const detailTicket = ref<AdminAfterSaleTicket | null>(null)
const messages = ref<AdminAfterSaleMessage[]>([])
const histories = ref<AdminAfterSaleStatusHistory[]>([])
const loading = ref(false)
const detailLoading = ref(false)
const supplierLoading = ref(false)
const productLoading = ref(false)
const showDetail = ref(false)
const pagination = reactive(defaultPagination())

const filters = reactive({
  supplier_id: ALL_VALUE,
  product_id: ALL_VALUE,
  status: ALL_VALUE,
  order_no: '',
  ticket_no: '',
  card_secret: '',
  created_from: '',
  created_to: '',
  supplier_keyword: '',
  product_keyword: '',
})

const actionForm = reactive({
  message: '',
  visibility: 'public',
  status: 'processing',
  remark: '',
  assign_supplier_id: '',
  assign_remark: '',
  replacement_card_id: '',
  replacement_remark: '',
  close_remark: '',
})

const statusOptions = [
  { value: ALL_VALUE, label: '全部状态' },
  { value: 'pending', label: '待处理' },
  { value: 'processing', label: '处理中' },
  { value: 'waiting_user', label: '等待用户' },
  { value: 'waiting_supplier', label: '等待供应商' },
  { value: 'supplier_resolved', label: '供应商已处理' },
  { value: 'resolved', label: '已解决' },
  { value: 'rejected', label: '已拒绝' },
  { value: 'closed', label: '已关闭' },
]

const editableStatusOptions = statusOptions.filter((item) => item.value !== ALL_VALUE)

const visibleTickets = computed(() => {
  const keyword = filters.ticket_no.trim().toLowerCase()
  if (!keyword) return tickets.value
  return tickets.value.filter((ticket) => {
    const value = String(ticket.ticket_no || ticket.id || '').toLowerCase()
    return value.includes(keyword)
  })
})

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

const fetchTickets = async (page = 1) => {
  loading.value = true
  try {
    const params: Record<string, unknown> = {
      page,
      page_size: pagination.page_size,
    }
    const supplierId = parseOptionalId(filters.supplier_id)
    const productId = parseOptionalId(filters.product_id)
    const status = normalizeSelect(filters.status)
    if (supplierId) params.supplier_id = supplierId
    if (productId) params.product_id = productId
    if (status) params.status = status
    if (filters.order_no.trim()) params.order_no = filters.order_no.trim()
    if (filters.card_secret.trim()) params.card_secret = filters.card_secret.trim()
    if (filters.created_from) params.created_from = toRFC3339(filters.created_from)
    if (filters.created_to) params.created_to = toRFC3339(filters.created_to)
    const res = await adminAPI.getAfterSales(params)
    tickets.value = extractRows<AdminAfterSaleTicket>(res)
    applyPagination(pagination, res.data?.pagination)
  } catch (error: any) {
    notifyError(errorMessage(error))
  } finally {
    loading.value = false
  }
}

const debouncedSuppliers = useDebounceFn(fetchSuppliers, 300)
const debouncedProducts = useDebounceFn(fetchProducts, 300)
const debouncedTickets = useDebounceFn(() => fetchTickets(1), 300)

const openDetail = async (ticket: AdminAfterSaleTicket) => {
  showDetail.value = true
  detailTicket.value = ticket
  actionForm.message = ''
  actionForm.remark = ''
  actionForm.status = ticket.status || 'processing'
  actionForm.assign_supplier_id = ticket.supplier_id ? String(ticket.supplier_id) : ''
  actionForm.assign_remark = ''
  actionForm.replacement_card_id = ''
  actionForm.replacement_remark = ''
  actionForm.close_remark = ''
  await fetchDetail(ticket.id)
}

const fetchDetail = async (id: number) => {
  detailLoading.value = true
  try {
    const res = await adminAPI.getAfterSale(id)
    const data = res.data?.data || {}
    detailTicket.value = data.ticket || data
    messages.value = Array.isArray(data.messages) ? data.messages : []
    histories.value = Array.isArray(data.history) ? data.history : []
    actionForm.status = detailTicket.value?.status || actionForm.status
    actionForm.assign_supplier_id = detailTicket.value?.supplier_id ? String(detailTicket.value.supplier_id) : ''
  } catch (error: any) {
    notifyError(errorMessage(error))
  } finally {
    detailLoading.value = false
  }
}

const refreshAfterAction = async () => {
  if (detailTicket.value?.id) {
    await fetchDetail(detailTicket.value.id)
  }
  fetchTickets(pagination.page)
}

const addMessage = async () => {
  if (!detailTicket.value) return
  const content = actionForm.message.trim()
  if (!content) {
    notifyError('请输入回复内容')
    return
  }
  try {
    await adminAPI.addAfterSaleMessage(detailTicket.value.id, {
      content,
      visibility: actionForm.visibility as 'public' | 'supplier' | 'internal',
    })
    actionForm.message = ''
    notifySuccess('消息已发送')
    refreshAfterAction()
  } catch (error: any) {
    notifyError(errorMessage(error))
  }
}

const updateStatus = async () => {
  if (!detailTicket.value) return
  const target = actionForm.status
  if (target === 'rejected' || target === 'closed') {
    const ok = await confirmAction({
      title: target === 'rejected' ? '拒绝售后工单' : '关闭售后工单',
      description: `确认将工单状态改为 ${afterSaleStatusLabel(target)}？`,
      confirmText: '确认修改',
      variant: 'destructive',
    })
    if (!ok) return
  }
  try {
    await adminAPI.updateAfterSaleStatus(detailTicket.value.id, {
      status: target,
      remark: actionForm.remark.trim(),
    })
    actionForm.remark = ''
    notifySuccess('状态已更新')
    refreshAfterAction()
  } catch (error: any) {
    notifyError(errorMessage(error))
  }
}

const assignSupplier = async () => {
  if (!detailTicket.value) return
  const supplierId = parseOptionalId(actionForm.assign_supplier_id)
  if (!supplierId) {
    notifyError('请选择供应商')
    return
  }
  try {
    await adminAPI.assignAfterSaleSupplier(detailTicket.value.id, {
      supplier_id: supplierId,
      remark: actionForm.assign_remark.trim(),
    })
    actionForm.assign_remark = ''
    notifySuccess('已指派供应商')
    refreshAfterAction()
  } catch (error: any) {
    notifyError(errorMessage(error))
  }
}

const markProblemCard = async () => {
  if (!detailTicket.value) return
  const ok = await confirmAction({
    title: '标记问题卡',
    description: '确认将该售后关联卡密标记为问题卡？此操作会影响库存售后状态。',
    confirmText: '标记问题卡',
    variant: 'destructive',
  })
  if (!ok) return
  try {
    await adminAPI.markAfterSaleProblemCard(detailTicket.value.id)
    notifySuccess('已标记问题卡')
    refreshAfterAction()
  } catch (error: any) {
    notifyError(errorMessage(error))
  }
}

const replaceCard = async () => {
  if (!detailTicket.value) return
  const replacementCardId = parseOptionalId(actionForm.replacement_card_id)
  if (!replacementCardId) {
    notifyError('请输入替换卡密 ID')
    return
  }
  const ok = await confirmAction({
    title: '执行换卡',
    description: `确认使用库存卡密 #${replacementCardId} 替换该售后问题卡？`,
    confirmText: '确认换卡',
    variant: 'destructive',
  })
  if (!ok) return
  try {
    await adminAPI.replaceAfterSaleCard(detailTicket.value.id, {
      replacement_card_id: replacementCardId,
      remark: actionForm.replacement_remark.trim(),
    })
    actionForm.replacement_card_id = ''
    actionForm.replacement_remark = ''
    notifySuccess('换卡已完成')
    refreshAfterAction()
  } catch (error: any) {
    notifyError(errorMessage(error))
  }
}

const closeTicket = async () => {
  if (!detailTicket.value) return
  const ok = await confirmAction({
    title: '关闭售后工单',
    description: '确认关闭该售后工单？关闭后应只用于流程终态。',
    confirmText: '关闭工单',
    variant: 'destructive',
  })
  if (!ok) return
  try {
    await adminAPI.closeAfterSale(detailTicket.value.id, {
      remark: actionForm.close_remark.trim(),
    })
    actionForm.close_remark = ''
    notifySuccess('工单已关闭')
    refreshAfterAction()
  } catch (error: any) {
    notifyError(errorMessage(error))
  }
}

const changePageSize = (pageSize: number) => {
  pagination.page_size = pageSize
  fetchTickets(1)
}

const ticketStatusVariant = (status?: string) => {
  if (status === 'resolved' || status === 'supplier_resolved') return 'default'
  if (status === 'pending' || status === 'processing') return 'secondary'
  if (status === 'rejected' || status === 'closed') return 'destructive'
  return 'outline'
}

const messageVisibilityLabel = (value?: string, isInternal?: boolean) => {
  if (isInternal) return '内部'
  const map: Record<string, string> = {
    public: '用户可见',
    supplier: '供应商可见',
    internal: '内部',
  }
  return map[String(value || '')] || value || '-'
}

onMounted(() => {
  fetchSuppliers()
  fetchProducts()
  fetchTickets()
})
</script>

<template>
  <div class="space-y-4 p-4 md:p-6">
    <div>
      <h1 class="text-2xl font-bold">售后工单</h1>
      <p class="mt-1 text-sm text-muted-foreground">
        管理售后查询、指派供应商、回复、标记问题卡、换卡和关闭流程。
      </p>
    </div>

    <div class="rounded-md border p-4">
      <div class="grid gap-4 md:grid-cols-3 xl:grid-cols-6">
        <div class="space-y-2 md:col-span-2">
          <Label>供应商</Label>
          <div class="flex gap-2">
            <Input v-model="filters.supplier_keyword" placeholder="搜索供应商" @update:model-value="debouncedSuppliers" />
            <Button variant="outline" :disabled="supplierLoading" @click="fetchSuppliers">
              {{ supplierLoading ? '加载中' : '刷新' }}
            </Button>
          </div>
          <Select v-model="filters.supplier_id" @update:model-value="fetchTickets(1)">
            <SelectTrigger>
              <SelectValue placeholder="全部供应商" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem :value="ALL_VALUE">全部供应商</SelectItem>
              <SelectItem v-for="supplier in suppliers" :key="supplier.id" :value="String(supplier.id)">
                {{ supplierLabel(supplier) }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>

        <div class="space-y-2 md:col-span-2">
          <Label>商品</Label>
          <div class="flex gap-2">
            <Input v-model="filters.product_keyword" placeholder="搜索商品" @update:model-value="debouncedProducts" />
            <Button variant="outline" :disabled="productLoading" @click="fetchProducts">
              {{ productLoading ? '加载中' : '刷新' }}
            </Button>
          </div>
          <Select v-model="filters.product_id" @update:model-value="fetchTickets(1)">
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
          <Label>状态</Label>
          <Select v-model="filters.status" @update:model-value="fetchTickets(1)">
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

        <div class="space-y-2">
          <Label>订单号</Label>
          <Input v-model="filters.order_no" placeholder="order_no" @update:model-value="debouncedTickets" />
        </div>
        <div class="space-y-2">
          <Label>售后单号</Label>
          <Input v-model="filters.ticket_no" placeholder="当前页过滤" />
        </div>
        <div class="space-y-2">
          <Label>卡密查询</Label>
          <Input v-model="filters.card_secret" type="password" placeholder="仅用于查询，不显示" @keyup.enter="fetchTickets(1)" />
        </div>
        <div class="space-y-2">
          <Label>开始时间</Label>
          <Input v-model="filters.created_from" type="datetime-local" />
        </div>
        <div class="space-y-2">
          <Label>结束时间</Label>
          <Input v-model="filters.created_to" type="datetime-local" />
        </div>
        <div class="flex items-end gap-2">
          <Button @click="fetchTickets(1)">查询</Button>
          <Button
            variant="outline"
            @click="filters.supplier_id = ALL_VALUE; filters.product_id = ALL_VALUE; filters.status = ALL_VALUE; filters.order_no = ''; filters.ticket_no = ''; filters.card_secret = ''; filters.created_from = ''; filters.created_to = ''; fetchTickets(1)"
          >
            重置
          </Button>
        </div>
      </div>
    </div>

    <div class="overflow-x-auto rounded-md border">
      <Table class="min-w-[1180px]">
        <TableHeader>
          <TableRow>
            <TableHead>ID</TableHead>
            <TableHead>售后单</TableHead>
            <TableHead>订单</TableHead>
            <TableHead>商品</TableHead>
            <TableHead>供应商</TableHead>
            <TableHead>状态</TableHead>
            <TableHead>原因</TableHead>
            <TableHead>创建时间</TableHead>
            <TableHead>更新时间</TableHead>
            <TableHead>操作</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-if="loading">
            <TableCell :colspan="10" class="p-0">
              <TableSkeleton :columns="10" :rows="5" />
            </TableCell>
          </TableRow>
          <TableRow v-else-if="visibleTickets.length === 0">
            <TableCell :colspan="10" class="py-8 text-center text-muted-foreground">
              暂无售后工单，或售后功能未启用
            </TableCell>
          </TableRow>
          <TableRow v-for="ticket in visibleTickets" v-else :key="ticket.id">
            <TableCell><IdCell :value="ticket.id" /></TableCell>
            <TableCell class="font-mono text-xs">{{ ticket.ticket_no || '-' }}</TableCell>
            <TableCell>{{ ticket.order_no || (ticket.order_id ? `#${ticket.order_id}` : '-') }}</TableCell>
            <TableCell>{{ productLabel(ticket.product, ticket.product_id) }}</TableCell>
            <TableCell>{{ supplierLabel(ticket.supplier || suppliers.find((item) => item.id === ticket.supplier_id)) }}</TableCell>
            <TableCell>
              <Badge :variant="ticketStatusVariant(ticket.status)">
                {{ afterSaleStatusLabel(ticket.status) }}
              </Badge>
            </TableCell>
            <TableCell class="max-w-[180px] truncate">{{ ticket.reason || '-' }}</TableCell>
            <TableCell class="text-xs">{{ formatDate(ticket.created_at) || '-' }}</TableCell>
            <TableCell class="text-xs">{{ formatDate(ticket.updated_at) || '-' }}</TableCell>
            <TableCell>
              <Button size="xs" variant="outline" @click="openDetail(ticket)">处理</Button>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
      <ListPagination
        :page="pagination.page"
        :total-page="pagination.total_page"
        :total="pagination.total"
        :page-size="pagination.page_size"
        :page-size-options="pageSizeOptions"
        @change-page="fetchTickets"
        @change-page-size="changePageSize"
      />
    </div>

    <Dialog v-model:open="showDetail">
      <DialogScrollContent class="max-w-5xl">
        <DialogHeader>
          <DialogTitle>售后工单详情</DialogTitle>
        </DialogHeader>

        <div v-if="detailLoading" class="py-8 text-center text-muted-foreground">加载中...</div>
        <div v-else-if="detailTicket" class="space-y-6">
          <div class="grid gap-3 rounded-md border p-4 text-sm md:grid-cols-3">
            <div><span class="text-muted-foreground">工单：</span>{{ detailTicket.ticket_no || `#${detailTicket.id}` }}</div>
            <div><span class="text-muted-foreground">订单：</span>{{ detailTicket.order_no || (detailTicket.order_id ? `#${detailTicket.order_id}` : '-') }}</div>
            <div>
              <span class="text-muted-foreground">状态：</span>
              <Badge :variant="ticketStatusVariant(detailTicket.status)">
                {{ afterSaleStatusLabel(detailTicket.status) }}
              </Badge>
            </div>
            <div><span class="text-muted-foreground">商品：</span>{{ productLabel(detailTicket.product, detailTicket.product_id) }}</div>
            <div><span class="text-muted-foreground">供应商：</span>{{ supplierLabel(detailTicket.supplier || suppliers.find((item) => item.id === detailTicket?.supplier_id)) }}</div>
            <div><span class="text-muted-foreground">卡密 ID：</span>{{ detailTicket.card_secret_id ? `#${detailTicket.card_secret_id}` : '-' }}</div>
            <div><span class="text-muted-foreground">联系方式：</span>{{ detailTicket.customer_contact || '-' }}</div>
            <div><span class="text-muted-foreground">创建：</span>{{ formatDate(detailTicket.created_at) || '-' }}</div>
            <div><span class="text-muted-foreground">关闭：</span>{{ formatDate(detailTicket.closed_at) || '-' }}</div>
            <div class="md:col-span-3"><span class="text-muted-foreground">问题描述：</span>{{ detailTicket.description || '-' }}</div>
          </div>

          <div class="grid gap-4 lg:grid-cols-2">
            <div class="space-y-3 rounded-md border p-4">
              <h2 class="font-semibold">回复 / 内部备注</h2>
              <div class="grid gap-3 sm:grid-cols-3">
                <div class="space-y-2">
                  <Label>可见范围</Label>
                  <Select v-model="actionForm.visibility">
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="public">用户可见</SelectItem>
                      <SelectItem value="supplier">供应商可见</SelectItem>
                      <SelectItem value="internal">内部备注</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
                <div class="space-y-2 sm:col-span-2">
                  <Label>内容</Label>
                  <Textarea v-model="actionForm.message" rows="3" placeholder="不要填写完整卡密或密钥" />
                </div>
              </div>
              <Button @click="addMessage">发送消息</Button>
            </div>

            <div class="space-y-3 rounded-md border p-4">
              <h2 class="font-semibold">状态与指派</h2>
              <div class="grid gap-3 sm:grid-cols-2">
                <div class="space-y-2">
                  <Label>目标状态</Label>
                  <Select v-model="actionForm.status">
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem v-for="option in editableStatusOptions" :key="option.value" :value="option.value">
                        {{ option.label }}
                      </SelectItem>
                    </SelectContent>
                  </Select>
                </div>
                <div class="space-y-2">
                  <Label>状态备注</Label>
                  <Input v-model="actionForm.remark" placeholder="可选" />
                </div>
              </div>
              <Button variant="outline" @click="updateStatus">更新状态</Button>

              <div class="grid gap-3 border-t pt-3 sm:grid-cols-2">
                <div class="space-y-2">
                  <Label>指派供应商</Label>
                  <Select v-model="actionForm.assign_supplier_id">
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
                <div class="space-y-2">
                  <Label>指派备注</Label>
                  <Input v-model="actionForm.assign_remark" placeholder="可选" />
                </div>
              </div>
              <Button variant="outline" @click="assignSupplier">保存指派</Button>
            </div>
          </div>

          <div class="grid gap-4 lg:grid-cols-3">
            <div class="space-y-3 rounded-md border p-4">
              <h2 class="font-semibold">问题卡</h2>
              <p class="text-sm text-muted-foreground">标记售后关联卡密为问题卡。</p>
              <Button variant="destructive" @click="markProblemCard">标记问题卡</Button>
            </div>
            <div class="space-y-3 rounded-md border p-4">
              <h2 class="font-semibold">换卡</h2>
              <Input v-model="actionForm.replacement_card_id" type="number" placeholder="替换卡密 ID" />
              <Input v-model="actionForm.replacement_remark" placeholder="换卡备注，可选" />
              <Button variant="destructive" @click="replaceCard">执行换卡</Button>
            </div>
            <div class="space-y-3 rounded-md border p-4">
              <h2 class="font-semibold">关闭工单</h2>
              <Input v-model="actionForm.close_remark" placeholder="关闭备注，可选" />
              <Button variant="destructive" @click="closeTicket">关闭工单</Button>
            </div>
          </div>

          <div class="grid gap-4 lg:grid-cols-2">
            <div class="space-y-3">
              <h2 class="font-semibold">消息记录</h2>
              <div v-if="messages.length === 0" class="rounded-md border p-4 text-sm text-muted-foreground">
                暂无消息
              </div>
              <div v-for="message in messages" v-else :key="message.id" class="rounded-md border p-3 text-sm">
                <div class="mb-2 flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                  <span>{{ message.sender_type || '-' }} {{ message.sender_id ? `#${message.sender_id}` : '' }}</span>
                  <Badge variant="outline">{{ messageVisibilityLabel(message.visibility, message.is_internal) }}</Badge>
                  <span>{{ formatDate(message.created_at) || '-' }}</span>
                </div>
                <div class="whitespace-pre-wrap">{{ message.content }}</div>
              </div>
            </div>

            <div class="space-y-3">
              <h2 class="font-semibold">状态历史</h2>
              <div v-if="histories.length === 0" class="rounded-md border p-4 text-sm text-muted-foreground">
                暂无历史
              </div>
              <div v-for="history in histories" v-else :key="history.id" class="rounded-md border p-3 text-sm">
                <div class="mb-2 text-xs text-muted-foreground">
                  {{ formatDate(history.created_at) || '-' }} · {{ history.actor_type || '-' }} {{ history.actor_id ? `#${history.actor_id}` : '' }}
                </div>
                <div>
                  {{ afterSaleStatusLabel(history.from_status) }} -> {{ afterSaleStatusLabel(history.to_status) }}
                </div>
                <div v-if="history.remark" class="mt-1 text-xs text-muted-foreground">{{ history.remark }}</div>
              </div>
            </div>
          </div>
        </div>

        <DialogFooter>
          <Button variant="outline" @click="showDetail = false">关闭</Button>
        </DialogFooter>
      </DialogScrollContent>
    </Dialog>
  </div>
</template>
