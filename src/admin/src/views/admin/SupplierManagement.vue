<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useDebounceFn } from '@vueuse/core'
import { adminAPI } from '@/api/admin'
import type { AdminSupplier } from '@/api/types'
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
import { formatDate } from '@/utils/format'
import { notifyError, notifySuccess } from '@/utils/notify'
import {
  ALL_VALUE,
  applyPagination,
  defaultPagination,
  errorMessage,
  extractRows,
  normalizeSelect,
  pageSizeOptions,
  supplierLabel,
  supplierStatusLabel,
  supplierStatusVariant,
} from './supplierAdminUtils'

const suppliers = ref<AdminSupplier[]>([])
const loading = ref(false)
const pagination = reactive(defaultPagination())
const filters = reactive({
  status: ALL_VALUE,
  keyword: '',
})

const selectedSupplier = ref<AdminSupplier | null>(null)
const showDetail = ref(false)
const showEdit = ref(false)
const showReject = ref(false)
const showReset = ref(false)
const showGeneratedPassword = ref(false)
const generatedPassword = ref('')
const rejectReason = ref('')
const resetPassword = ref('')

const editForm = reactive({
  display_name: '',
  email: '',
  phone: '',
  qq: '',
  wechat: '',
  remark: '',
  admin_note: '',
})

const statusOptions = [
  { value: ALL_VALUE, label: '全部状态' },
  { value: 'pending_review', label: '待审核' },
  { value: 'active', label: '已启用' },
  { value: 'rejected', label: '已拒绝' },
  { value: 'disabled', label: '已禁用' },
]

const fetchSuppliers = async (page = 1) => {
  loading.value = true
  try {
    const keyword = filters.keyword.trim()
    const params: Record<string, unknown> = {
      page,
      page_size: pagination.page_size,
    }
    const status = normalizeSelect(filters.status)
    if (status) params.status = status
    if (keyword) {
      params.keyword = keyword
      params.search = keyword
    }
    const res = await adminAPI.listSuppliers(params)
    suppliers.value = extractRows<AdminSupplier>(res)
    applyPagination(pagination, res.data?.pagination)
  } catch (error: any) {
    notifyError(errorMessage(error))
  } finally {
    loading.value = false
  }
}

const debouncedFetch = useDebounceFn(() => fetchSuppliers(1), 300)

const openDetail = async (supplier: AdminSupplier) => {
  selectedSupplier.value = supplier
  showDetail.value = true
  try {
    const res = await adminAPI.getSupplier(supplier.id)
    selectedSupplier.value = res.data?.data?.supplier || res.data?.data || supplier
  } catch (error: any) {
    notifyError(errorMessage(error))
  }
}

const openEdit = (supplier: AdminSupplier) => {
  selectedSupplier.value = supplier
  editForm.display_name = supplier.display_name || ''
  editForm.email = supplier.email || ''
  editForm.phone = supplier.phone || ''
  editForm.qq = supplier.qq || ''
  editForm.wechat = supplier.wechat || ''
  editForm.remark = supplier.remark || supplier.notes || ''
  editForm.admin_note = supplier.admin_note || ''
  showEdit.value = true
}

const saveEdit = async () => {
  if (!selectedSupplier.value) return
  try {
    await adminAPI.updateSupplier(selectedSupplier.value.id, {
      display_name: editForm.display_name.trim(),
      email: editForm.email.trim(),
      phone: editForm.phone.trim(),
      qq: editForm.qq.trim(),
      wechat: editForm.wechat.trim(),
      remark: editForm.remark.trim(),
      admin_note: editForm.admin_note.trim(),
    })
    notifySuccess('供应商资料已保存')
    showEdit.value = false
    fetchSuppliers(pagination.page)
  } catch (error: any) {
    notifyError(errorMessage(error))
  }
}

const approveSupplier = async (supplier: AdminSupplier) => {
  const ok = await confirmAction({
    title: '审核通过供应商',
    description: `确认通过 ${supplierLabel(supplier)} 的供应商申请？`,
    confirmText: '通过',
  })
  if (!ok) return
  try {
    await adminAPI.approveSupplier(supplier.id)
    notifySuccess('已审核通过')
    fetchSuppliers(pagination.page)
  } catch (error: any) {
    notifyError(errorMessage(error))
  }
}

const openReject = (supplier: AdminSupplier) => {
  selectedSupplier.value = supplier
  rejectReason.value = ''
  showReject.value = true
}

const rejectSupplier = async () => {
  if (!selectedSupplier.value) return
  const reason = rejectReason.value.trim()
  if (!reason) {
    notifyError('请填写拒绝原因')
    return
  }
  const ok = await confirmAction({
    title: '拒绝供应商',
    description: `确认拒绝 ${supplierLabel(selectedSupplier.value)}？`,
    confirmText: '拒绝',
    variant: 'destructive',
  })
  if (!ok) return
  try {
    await adminAPI.rejectSupplier(selectedSupplier.value.id, { reason })
    notifySuccess('已拒绝申请')
    showReject.value = false
    fetchSuppliers(pagination.page)
  } catch (error: any) {
    notifyError(errorMessage(error))
  }
}

const toggleSupplier = async (supplier: AdminSupplier) => {
  const disabling = supplier.status !== 'disabled'
  const ok = await confirmAction({
    title: disabling ? '禁用供应商' : '启用供应商',
    description: disabling
      ? `确认禁用 ${supplierLabel(supplier)}？禁用后该供应商不能登录供货端。`
      : `确认启用 ${supplierLabel(supplier)}？`,
    confirmText: disabling ? '禁用' : '启用',
    variant: disabling ? 'destructive' : 'default',
  })
  if (!ok) return
  try {
    if (disabling) {
      await adminAPI.disableSupplier(supplier.id)
    } else {
      await adminAPI.enableSupplier(supplier.id)
    }
    notifySuccess(disabling ? '供应商已禁用' : '供应商已启用')
    fetchSuppliers(pagination.page)
  } catch (error: any) {
    notifyError(errorMessage(error))
  }
}

const openReset = (supplier: AdminSupplier) => {
  selectedSupplier.value = supplier
  resetPassword.value = ''
  generatedPassword.value = ''
  showReset.value = true
}

const resetSupplierPassword = async (generate: boolean) => {
  if (!selectedSupplier.value) return
  if (!generate && resetPassword.value.length < 8) {
    notifyError('新密码至少 8 位')
    return
  }
  const ok = await confirmAction({
    title: '重置供应商密码',
    description: `确认重置 ${supplierLabel(selectedSupplier.value)} 的登录密码？`,
    confirmText: '重置',
    variant: 'destructive',
  })
  if (!ok) return
  try {
    const payload = generate ? {} : { password: resetPassword.value }
    const res = await adminAPI.resetSupplierPassword(selectedSupplier.value.id, payload)
    const data = res.data?.data || {}
    const temp = String(data.temporary_password || data.temp_password || data.password || '').trim()
    notifySuccess('密码已重置')
    showReset.value = false
    resetPassword.value = ''
    if (temp) {
      generatedPassword.value = temp
      showGeneratedPassword.value = true
    }
  } catch (error: any) {
    notifyError(errorMessage(error))
  }
}

const changePageSize = (pageSize: number) => {
  pagination.page_size = pageSize
  fetchSuppliers(1)
}

onMounted(() => fetchSuppliers())
</script>

<template>
  <div class="space-y-4 p-4 md:p-6">
    <div>
      <h1 class="text-2xl font-bold">供应商管理</h1>
      <p class="mt-1 text-sm text-muted-foreground">
        审核、启用、禁用供应商，并维护联系方式和后台备注。
      </p>
    </div>

    <div class="flex flex-wrap items-center gap-3">
      <Select v-model="filters.status" @update:model-value="fetchSuppliers(1)">
        <SelectTrigger class="w-full sm:w-[160px]">
          <SelectValue placeholder="状态" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem v-for="option in statusOptions" :key="option.value" :value="option.value">
            {{ option.label }}
          </SelectItem>
        </SelectContent>
      </Select>
      <Input
        v-model="filters.keyword"
        class="w-full sm:w-[260px]"
        placeholder="搜索用户名 / 邮箱 / 手机号"
        @update:model-value="debouncedFetch"
        @keyup.enter="fetchSuppliers(1)"
      />
      <Button variant="outline" size="sm" @click="fetchSuppliers(1)">搜索</Button>
    </div>

    <div class="overflow-x-auto rounded-md border">
      <Table class="min-w-[1120px]">
        <TableHeader>
          <TableRow>
            <TableHead>ID</TableHead>
            <TableHead>供应商</TableHead>
            <TableHead>联系方式</TableHead>
            <TableHead>状态</TableHead>
            <TableHead>最近登录</TableHead>
            <TableHead>创建时间</TableHead>
            <TableHead class="w-[320px]">操作</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-if="loading">
            <TableCell :colspan="7" class="p-0">
              <TableSkeleton :columns="7" :rows="5" />
            </TableCell>
          </TableRow>
          <TableRow v-else-if="suppliers.length === 0">
            <TableCell :colspan="7" class="py-8 text-center text-muted-foreground">
              暂无供应商，或功能未启用
            </TableCell>
          </TableRow>
          <TableRow v-for="supplier in suppliers" v-else :key="supplier.id">
            <TableCell><IdCell :value="supplier.id" /></TableCell>
            <TableCell>
              <div class="font-medium">{{ supplier.display_name || supplier.username }}</div>
              <div class="text-xs text-muted-foreground">{{ supplier.username }}</div>
            </TableCell>
            <TableCell>
              <div class="max-w-[260px] space-y-1 text-xs">
                <div class="break-all">邮箱：{{ supplier.email || '-' }}</div>
                <div>手机：{{ supplier.phone || '-' }}</div>
                <div v-if="supplier.qq">QQ：{{ supplier.qq }}</div>
                <div v-if="supplier.wechat">微信：{{ supplier.wechat }}</div>
              </div>
            </TableCell>
            <TableCell>
              <Badge :variant="supplierStatusVariant(supplier.status)">
                {{ supplierStatusLabel(supplier.status) }}
              </Badge>
            </TableCell>
            <TableCell class="text-xs">{{ formatDate(supplier.last_login_at) || '-' }}</TableCell>
            <TableCell class="text-xs">{{ formatDate(supplier.created_at) || '-' }}</TableCell>
            <TableCell>
              <div class="flex flex-wrap gap-1">
                <Button size="xs" variant="outline" @click="openDetail(supplier)">详情</Button>
                <Button size="xs" variant="outline" @click="openEdit(supplier)">编辑</Button>
                <RouterLink :to="`/suppliers/${supplier.id}/permissions`">
                  <Button size="xs" variant="outline">商品授权</Button>
                </RouterLink>
                <Button
                  v-if="supplier.status === 'pending_review'"
                  size="xs"
                  @click="approveSupplier(supplier)"
                >
                  通过
                </Button>
                <Button
                  v-if="supplier.status === 'pending_review'"
                  size="xs"
                  variant="destructive"
                  @click="openReject(supplier)"
                >
                  拒绝
                </Button>
                <Button size="xs" variant="outline" @click="toggleSupplier(supplier)">
                  {{ supplier.status === 'disabled' ? '启用' : '禁用' }}
                </Button>
                <Button size="xs" variant="outline" @click="openReset(supplier)">重置密码</Button>
              </div>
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
        @change-page="fetchSuppliers"
        @change-page-size="changePageSize"
      />
    </div>

    <Dialog v-model:open="showDetail">
      <DialogScrollContent class="max-w-2xl">
        <DialogHeader>
          <DialogTitle>供应商详情</DialogTitle>
        </DialogHeader>
        <div v-if="selectedSupplier" class="grid gap-3 text-sm md:grid-cols-2">
          <div><span class="text-muted-foreground">ID：</span>{{ selectedSupplier.id }}</div>
          <div><span class="text-muted-foreground">用户名：</span>{{ selectedSupplier.username }}</div>
          <div><span class="text-muted-foreground">显示名：</span>{{ selectedSupplier.display_name || '-' }}</div>
          <div><span class="text-muted-foreground">状态：</span>{{ supplierStatusLabel(selectedSupplier.status) }}</div>
          <div><span class="text-muted-foreground">邮箱：</span>{{ selectedSupplier.email || '-' }}</div>
          <div><span class="text-muted-foreground">手机：</span>{{ selectedSupplier.phone || '-' }}</div>
          <div><span class="text-muted-foreground">QQ：</span>{{ selectedSupplier.qq || '-' }}</div>
          <div><span class="text-muted-foreground">微信：</span>{{ selectedSupplier.wechat || '-' }}</div>
          <div class="md:col-span-2">
            <span class="text-muted-foreground">备注：</span>{{ selectedSupplier.remark || selectedSupplier.notes || '-' }}
          </div>
          <div class="md:col-span-2">
            <span class="text-muted-foreground">后台备注：</span>{{ selectedSupplier.admin_note || '-' }}
          </div>
        </div>
      </DialogScrollContent>
    </Dialog>

    <Dialog v-model:open="showEdit">
      <DialogScrollContent class="max-w-2xl">
        <DialogHeader>
          <DialogTitle>编辑供应商资料</DialogTitle>
        </DialogHeader>
        <div class="grid gap-4 md:grid-cols-2">
          <div class="space-y-2">
            <Label>显示名</Label>
            <Input v-model="editForm.display_name" />
          </div>
          <div class="space-y-2">
            <Label>邮箱</Label>
            <Input v-model="editForm.email" />
          </div>
          <div class="space-y-2">
            <Label>手机</Label>
            <Input v-model="editForm.phone" />
          </div>
          <div class="space-y-2">
            <Label>QQ</Label>
            <Input v-model="editForm.qq" />
          </div>
          <div class="space-y-2">
            <Label>微信</Label>
            <Input v-model="editForm.wechat" />
          </div>
          <div class="space-y-2 md:col-span-2">
            <Label>备注</Label>
            <Textarea v-model="editForm.remark" rows="3" />
          </div>
          <div class="space-y-2 md:col-span-2">
            <Label>后台备注</Label>
            <Textarea v-model="editForm.admin_note" rows="3" />
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" @click="showEdit = false">取消</Button>
          <Button @click="saveEdit">保存</Button>
        </DialogFooter>
      </DialogScrollContent>
    </Dialog>

    <Dialog v-model:open="showReject">
      <DialogScrollContent class="max-w-lg">
        <DialogHeader>
          <DialogTitle>拒绝供应商申请</DialogTitle>
        </DialogHeader>
        <div class="space-y-2">
          <Label>拒绝原因</Label>
          <Textarea v-model="rejectReason" rows="4" placeholder="请填写原因，便于后续审计" />
        </div>
        <DialogFooter>
          <Button variant="outline" @click="showReject = false">取消</Button>
          <Button variant="destructive" @click="rejectSupplier">拒绝</Button>
        </DialogFooter>
      </DialogScrollContent>
    </Dialog>

    <Dialog v-model:open="showReset">
      <DialogScrollContent class="max-w-lg">
        <DialogHeader>
          <DialogTitle>重置供应商密码</DialogTitle>
        </DialogHeader>
        <div class="space-y-3 text-sm">
          <p class="text-muted-foreground">
            可留空让后端生成安全临时密码；临时密码只会在下一步弹窗显示一次。
          </p>
          <div class="space-y-2">
            <Label>指定新密码（可选）</Label>
            <Input v-model="resetPassword" type="password" placeholder="留空则自动生成" />
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" @click="showReset = false">取消</Button>
          <Button variant="outline" @click="resetSupplierPassword(true)">自动生成</Button>
          <Button variant="destructive" @click="resetSupplierPassword(false)">使用输入密码</Button>
        </DialogFooter>
      </DialogScrollContent>
    </Dialog>

    <Dialog v-model:open="showGeneratedPassword">
      <DialogScrollContent class="max-w-lg">
        <DialogHeader>
          <DialogTitle>临时密码</DialogTitle>
        </DialogHeader>
        <div class="space-y-3">
          <p class="text-sm text-muted-foreground">请立即复制并通过安全渠道发送给供应商，关闭后不再展示。</p>
          <div class="rounded-md border bg-muted p-3 font-mono text-sm break-all">
            {{ generatedPassword }}
          </div>
        </div>
        <DialogFooter>
          <Button @click="showGeneratedPassword = false; generatedPassword = ''">我已记录</Button>
        </DialogFooter>
      </DialogScrollContent>
    </Dialog>
  </div>
</template>
