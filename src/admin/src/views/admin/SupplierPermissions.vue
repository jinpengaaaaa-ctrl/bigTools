<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, RouterLink } from 'vue-router'
import { useDebounceFn } from '@vueuse/core'
import { adminAPI, type AdminSupplierPermissionPayload } from '@/api/admin'
import type { AdminProduct, AdminSupplier, AdminSupplierProductPermission } from '@/api/types'
import IdCell from '@/components/IdCell.vue'
import TableSkeleton from '@/components/TableSkeleton.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Dialog, DialogFooter, DialogHeader, DialogScrollContent, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { confirmAction } from '@/utils/confirm'
import { formatDate } from '@/utils/format'
import { notifyError, notifySuccess } from '@/utils/notify'
import {
  errorMessage,
  extractRows,
  parseOptionalId,
  productLabel,
  supplierLabel,
} from './supplierAdminUtils'

type PermissionFlag = keyof AdminSupplierPermissionPayload

const route = useRoute()
const supplierId = computed(() => Number(route.params.id || 0))
const supplier = ref<AdminSupplier | null>(null)
const permissions = ref<AdminSupplierProductPermission[]>([])
const products = ref<AdminProduct[]>([])
const loading = ref(false)
const productsLoading = ref(false)
const showEditor = ref(false)
const productKeyword = ref('')
const selectedProduct = ref('')
const editingPermission = ref<AdminSupplierProductPermission | null>(null)

const permissionForm = reactive<AdminSupplierPermissionPayload>({
  can_view_total_stock: false,
  can_add_stock: false,
  can_delete_own_stock: false,
  can_view_own_stock_detail: false,
  can_handle_after_sale: false,
  can_view_full_card: false,
})

const permissionItems: { key: PermissionFlag; label: string; description: string }[] = [
  { key: 'can_view_total_stock', label: '查看商品总库存', description: '允许看到该商品全站可售库存。' },
  { key: 'can_add_stock', label: '添加库存', description: '允许给授权商品添加自己的库存。' },
  { key: 'can_delete_own_stock', label: '删除自有库存', description: '允许删除自己添加且未售出的库存。' },
  { key: 'can_view_own_stock_detail', label: '查看自有库存明细', description: '允许查看自己添加的卡密列表。' },
  { key: 'can_handle_after_sale', label: '处理售后', description: '允许处理指派给自己的售后工单，默认关闭。' },
  { key: 'can_view_full_card', label: '查看完整卡密', description: '高风险权限，默认关闭。' },
]

const fetchSupplier = async () => {
  if (!supplierId.value) return
  try {
    const res = await adminAPI.getSupplier(supplierId.value)
    supplier.value = res.data?.data?.supplier || res.data?.data || null
  } catch (error: any) {
    notifyError(errorMessage(error))
  }
}

const fetchPermissions = async () => {
  if (!supplierId.value) return
  loading.value = true
  try {
    const res = await adminAPI.listSupplierProductPermissions(supplierId.value)
    permissions.value = extractRows<AdminSupplierProductPermission>(res)
  } catch (error: any) {
    notifyError(errorMessage(error))
  } finally {
    loading.value = false
  }
}

const fetchProducts = async () => {
  productsLoading.value = true
  try {
    const keyword = productKeyword.value.trim()
    const params: Record<string, unknown> = { page: 1, page_size: 50 }
    if (keyword) {
      params.keyword = keyword
      params.search = keyword
    }
    const res = await adminAPI.getProducts(params)
    products.value = extractRows<AdminProduct>(res)
  } catch (error: any) {
    notifyError(errorMessage(error))
  } finally {
    productsLoading.value = false
  }
}

const debouncedFetchProducts = useDebounceFn(fetchProducts, 300)

const resetForm = () => {
  selectedProduct.value = ''
  editingPermission.value = null
  permissionForm.can_view_total_stock = false
  permissionForm.can_add_stock = false
  permissionForm.can_delete_own_stock = false
  permissionForm.can_view_own_stock_detail = false
  permissionForm.can_handle_after_sale = false
  permissionForm.can_view_full_card = false
}

const openCreate = () => {
  resetForm()
  showEditor.value = true
}

const openEdit = (permission: AdminSupplierProductPermission) => {
  editingPermission.value = permission
  selectedProduct.value = String(permission.product_id)
  permissionForm.can_view_total_stock = Boolean(permission.can_view_total_stock)
  permissionForm.can_add_stock = Boolean(permission.can_add_stock)
  permissionForm.can_delete_own_stock = Boolean(permission.can_delete_own_stock)
  permissionForm.can_view_own_stock_detail = Boolean(permission.can_view_own_stock_detail)
  permissionForm.can_handle_after_sale = Boolean(permission.can_handle_after_sale)
  permissionForm.can_view_full_card = Boolean(permission.can_view_full_card)
  showEditor.value = true
}

const setPermission = (key: PermissionFlag, value: unknown) => {
  permissionForm[key] = Boolean(value)
}

const savePermission = async () => {
  const productId = parseOptionalId(selectedProduct.value)
  if (!supplierId.value || !productId) {
    notifyError('请选择授权商品')
    return
  }
  if (permissionForm.can_view_full_card) {
    const ok = await confirmAction({
      title: '开启完整卡密权限',
      description: '确认允许该供应商查看完整卡密？这是高风险权限，请确认业务确实需要。',
      confirmText: '确认开启',
      variant: 'destructive',
    })
    if (!ok) return
  }
  try {
    await adminAPI.upsertSupplierProductPermission(supplierId.value, productId, { ...permissionForm })
    notifySuccess('商品授权已保存')
    showEditor.value = false
    fetchPermissions()
  } catch (error: any) {
    notifyError(errorMessage(error))
  }
}

const clearPermission = async (permission: AdminSupplierProductPermission) => {
  const ok = await confirmAction({
    title: '清空商品授权',
    description: `当前后端暂无删除授权接口。确认将 ${productLabel(permission.product, permission.product_id)} 的六项权限全部关闭？`,
    confirmText: '清空权限',
    variant: 'destructive',
  })
  if (!ok) return
  try {
    await adminAPI.upsertSupplierProductPermission(supplierId.value, permission.product_id, {
      can_view_total_stock: false,
      can_add_stock: false,
      can_delete_own_stock: false,
      can_view_own_stock_detail: false,
      can_handle_after_sale: false,
      can_view_full_card: false,
    })
    notifySuccess('权限已清空')
    fetchPermissions()
  } catch (error: any) {
    notifyError(errorMessage(error))
  }
}

onMounted(() => {
  fetchSupplier()
  fetchPermissions()
  fetchProducts()
})
</script>

<template>
  <div class="space-y-4 p-4 md:p-6">
    <div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
      <div>
        <h1 class="text-2xl font-bold">供应商商品授权</h1>
        <p class="mt-1 text-sm text-muted-foreground">
          当前供应商：{{ supplierLabel(supplier) }}
        </p>
      </div>
      <div class="flex gap-2">
        <RouterLink to="/suppliers">
          <Button variant="outline">返回供应商</Button>
        </RouterLink>
        <Button @click="openCreate">新增授权</Button>
      </div>
    </div>

    <div class="rounded-md border bg-muted/40 p-3 text-sm text-muted-foreground">
      高风险权限默认关闭。当前后端阶段未提供物理删除授权接口，页面使用“清空权限”作为安全停用方式。
    </div>

    <div class="overflow-x-auto rounded-md border">
      <Table class="min-w-[1100px]">
        <TableHeader>
          <TableRow>
            <TableHead>ID</TableHead>
            <TableHead>商品</TableHead>
            <TableHead>总库存</TableHead>
            <TableHead>添加库存</TableHead>
            <TableHead>删自有库存</TableHead>
            <TableHead>自有明细</TableHead>
            <TableHead>处理售后</TableHead>
            <TableHead>完整卡密</TableHead>
            <TableHead>更新时间</TableHead>
            <TableHead class="w-[160px]">操作</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-if="loading">
            <TableCell :colspan="10" class="p-0">
              <TableSkeleton :columns="10" :rows="5" />
            </TableCell>
          </TableRow>
          <TableRow v-else-if="permissions.length === 0">
            <TableCell :colspan="10" class="py-8 text-center text-muted-foreground">
              暂无商品授权
            </TableCell>
          </TableRow>
          <TableRow v-for="permission in permissions" v-else :key="permission.id || permission.product_id">
            <TableCell><IdCell :value="permission.id || permission.product_id" /></TableCell>
            <TableCell>{{ productLabel(permission.product, permission.product_id) }}</TableCell>
            <TableCell><Badge :variant="permission.can_view_total_stock ? 'default' : 'outline'">{{ permission.can_view_total_stock ? '开' : '关' }}</Badge></TableCell>
            <TableCell><Badge :variant="permission.can_add_stock ? 'default' : 'outline'">{{ permission.can_add_stock ? '开' : '关' }}</Badge></TableCell>
            <TableCell><Badge :variant="permission.can_delete_own_stock ? 'default' : 'outline'">{{ permission.can_delete_own_stock ? '开' : '关' }}</Badge></TableCell>
            <TableCell><Badge :variant="permission.can_view_own_stock_detail ? 'default' : 'outline'">{{ permission.can_view_own_stock_detail ? '开' : '关' }}</Badge></TableCell>
            <TableCell><Badge :variant="permission.can_handle_after_sale ? 'secondary' : 'outline'">{{ permission.can_handle_after_sale ? '开' : '关' }}</Badge></TableCell>
            <TableCell><Badge :variant="permission.can_view_full_card ? 'destructive' : 'outline'">{{ permission.can_view_full_card ? '开' : '关' }}</Badge></TableCell>
            <TableCell class="text-xs">{{ formatDate(permission.updated_at) || '-' }}</TableCell>
            <TableCell>
              <div class="flex flex-wrap gap-1">
                <Button size="xs" variant="outline" @click="openEdit(permission)">编辑</Button>
                <Button size="xs" variant="destructive" @click="clearPermission(permission)">清空权限</Button>
              </div>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </div>

    <Dialog v-model:open="showEditor">
      <DialogScrollContent class="max-w-2xl">
        <DialogHeader>
          <DialogTitle>{{ editingPermission ? '编辑商品授权' : '新增商品授权' }}</DialogTitle>
        </DialogHeader>
        <div class="space-y-4">
          <div class="space-y-2">
            <Label>商品</Label>
            <div class="flex gap-2">
              <Input
                v-model="productKeyword"
                class="max-w-[260px]"
                placeholder="搜索商品"
                :disabled="Boolean(editingPermission)"
                @update:model-value="debouncedFetchProducts"
              />
              <Button variant="outline" :disabled="productsLoading || Boolean(editingPermission)" @click="fetchProducts">
                {{ productsLoading ? '加载中' : '刷新' }}
              </Button>
            </div>
            <Select v-model="selectedProduct" :disabled="Boolean(editingPermission)">
              <SelectTrigger>
                <SelectValue placeholder="选择商品" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem v-for="product in products" :key="product.id" :value="String(product.id)">
                  {{ productLabel(product) }}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div class="grid gap-3 md:grid-cols-2">
            <label
              v-for="item in permissionItems"
              :key="item.key"
              class="flex gap-3 rounded-md border p-3"
            >
              <Checkbox
                :model-value="permissionForm[item.key]"
                @update:model-value="(value) => setPermission(item.key, value)"
              />
              <span>
                <span class="block text-sm font-medium">{{ item.label }}</span>
                <span class="block text-xs text-muted-foreground">{{ item.description }}</span>
              </span>
            </label>
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" @click="showEditor = false">取消</Button>
          <Button @click="savePermission">保存授权</Button>
        </DialogFooter>
      </DialogScrollContent>
    </Dialog>
  </div>
</template>
