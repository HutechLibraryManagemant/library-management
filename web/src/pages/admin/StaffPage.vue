<script setup lang="ts">
import { PlusIcon } from '@lucide/vue'
import { onMounted, reactive, ref } from 'vue'
import { toast } from 'vue-sonner'
import { errorMessage, notifyError } from '@/api/http'
import { adminApi } from '@/api/library'
import ConfirmAction from '@/components/shared/ConfirmAction.vue'
import PageHeader from '@/components/shared/PageHeader.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Checkbox } from '@/components/ui/checkbox'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { usePermission } from '@/composables/usePermission'
import { roleLabel } from '@/lib/format'
import { useAuthStore } from '@/stores/auth'
import type { RoleRow, StaffRow } from '@/types/models'

// YC11: tài khoản nhân viên; gán vai trò cần thêm role:manage (YC15).
const { can } = usePermission()
const auth = useAuthStore()
const staff = ref<StaffRow[]>([])
const roles = ref<RoleRow[]>([])

const createOpen = ref(false)
const createForm = reactive({ email: '', full_name: '', role_ids: [] as number[] })
const createError = ref('')

const rolesOpen = ref(false)
const rolesTarget = ref<StaffRow | null>(null)
const rolesSelected = ref<number[]>([])

const secret = ref<{ name: string, password: string } | null>(null)

const staffRoles = () => roles.value.filter(r => r.code !== 'reader')
const roleName = (code: string) => roleLabel[code] ?? roles.value.find(r => r.code === code)?.name ?? code

async function load() {
  try {
    staff.value = await adminApi.staff()
    if (can('role:manage')) roles.value = await adminApi.roles()
  } catch (err) {
    notifyError(err)
  }
}

function toggle(list: number[], id: number, on: boolean): number[] {
  return on ? [...list, id] : list.filter(x => x !== id)
}

function openCreate() {
  Object.assign(createForm, { email: '', full_name: '', role_ids: [] })
  createError.value = ''
  createOpen.value = true
}

async function create() {
  createError.value = ''
  try {
    const res = await adminApi.createStaff({ ...createForm })
    createOpen.value = false
    secret.value = { name: res.staff.full_name, password: res.temp_password }
    await load()
  } catch (err) {
    createError.value = errorMessage(err)
  }
}

async function setActive(s: StaffRow, active: boolean) {
  try {
    await adminApi.updateStaff(s.id, { is_active: active })
    toast.success(active ? `Đã mở khóa ${s.full_name}` : `Đã khóa ${s.full_name}`)
    await load()
  } catch (err) {
    notifyError(err)
  }
}

async function resetPassword(s: StaffRow) {
  try {
    const res = await adminApi.updateStaff(s.id, { reset_password: true })
    secret.value = { name: s.full_name, password: res.temp_password ?? '' }
    await load()
  } catch (err) {
    notifyError(err)
  }
}

function openRoles(s: StaffRow) {
  rolesTarget.value = s
  rolesSelected.value = [...s.role_ids]
  rolesOpen.value = true
}

async function saveRoles() {
  if (!rolesTarget.value) return
  try {
    await adminApi.assignRoles(rolesTarget.value.id, rolesSelected.value)
    toast.success(`Đã cập nhật vai trò của ${rolesTarget.value.full_name}`)
    rolesOpen.value = false
    await load()
    if (rolesTarget.value.id === auth.user?.id) await auth.fetchMe()
  } catch (err) {
    notifyError(err)
  }
}

onMounted(load)
</script>

<template>
  <PageHeader title="Nhân viên" description="Tài khoản thủ thư và quản trị viên. Tài khoản mới dùng mật khẩu tạm, phải đổi ở lần đăng nhập đầu.">
    <Button @click="openCreate"><PlusIcon />Thêm nhân viên</Button>
  </PageHeader>

  <Card>
    <CardContent>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Nhân viên</TableHead>
            <TableHead>Vai trò</TableHead>
            <TableHead>Trạng thái</TableHead>
            <TableHead class="text-right" />
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="s in staff" :key="s.id">
            <TableCell>
              <div class="font-medium">{{ s.full_name }}<span v-if="s.id === auth.user?.id" class="text-muted-foreground"> (bạn)</span></div>
              <div class="text-xs text-muted-foreground">{{ s.email }}</div>
            </TableCell>
            <TableCell class="flex flex-wrap gap-1">
              <Badge v-for="r in s.roles" :key="r" variant="secondary">{{ roleName(r) }}</Badge>
            </TableCell>
            <TableCell>
              <Badge :variant="s.is_active ? 'default' : 'destructive'">{{ s.is_active ? 'Hoạt động' : 'Đã khóa' }}</Badge>
              <Badge v-if="s.must_change_password" variant="outline" class="ml-1">Mật khẩu tạm</Badge>
            </TableCell>
            <TableCell class="text-right">
              <div class="flex justify-end gap-1">
                <Button v-if="can('role:manage')" size="sm" variant="outline" @click="openRoles(s)">Vai trò</Button>
                <ConfirmAction title="Đặt lại mật khẩu?" :description="`Tạo mật khẩu tạm mới cho ${s.full_name}; mật khẩu cũ hết hiệu lực.`"
                  confirm-text="Đặt lại" @confirm="resetPassword(s)">
                  <Button size="sm" variant="ghost">Đặt lại mật khẩu</Button>
                </ConfirmAction>
                <ConfirmAction v-if="s.id !== auth.user?.id" :title="s.is_active ? 'Khóa tài khoản?' : 'Mở khóa tài khoản?'"
                  :description="s.is_active ? `${s.full_name} sẽ bị đăng xuất và không đăng nhập được.` : `${s.full_name} đăng nhập lại được.`"
                  :confirm-text="s.is_active ? 'Khóa' : 'Mở khóa'" @confirm="setActive(s, !s.is_active)">
                  <Button size="sm" variant="ghost" :class="s.is_active ? 'text-destructive' : ''">{{ s.is_active ? 'Khóa' : 'Mở khóa' }}</Button>
                </ConfirmAction>
              </div>
            </TableCell>
          </TableRow>
          <TableEmpty v-if="staff.length === 0" :colspan="4">Chưa có nhân viên.</TableEmpty>
        </TableBody>
      </Table>
    </CardContent>
  </Card>

  <Dialog v-model:open="createOpen">
    <DialogContent class="sm:max-w-md">
      <DialogHeader>
        <DialogTitle>Thêm nhân viên</DialogTitle>
        <DialogDescription>Không chọn vai trò thì tài khoản là Thủ thư.</DialogDescription>
      </DialogHeader>
      <form id="staff-form" class="grid gap-4" @submit.prevent="create">
        <div class="grid gap-2"><Label for="s-name">Họ tên *</Label><Input id="s-name" v-model="createForm.full_name" required /></div>
        <div class="grid gap-2"><Label for="s-email">Email *</Label><Input id="s-email" v-model="createForm.email" type="email" required /></div>
        <div v-if="can('role:manage')" class="grid gap-2">
          <Label>Vai trò</Label>
          <label v-for="r in staffRoles()" :key="r.id" class="flex items-center gap-2 text-sm">
            <Checkbox :model-value="createForm.role_ids.includes(r.id)"
              @update:model-value="(v) => (createForm.role_ids = toggle(createForm.role_ids, r.id, v === true))" />
            {{ r.name }} <span class="font-mono text-xs text-muted-foreground">{{ r.code }}</span>
          </label>
        </div>
        <p v-if="createError" class="text-sm text-destructive">{{ createError }}</p>
      </form>
      <DialogFooter>
        <Button variant="outline" @click="createOpen = false">Hủy</Button>
        <Button type="submit" form="staff-form">Tạo tài khoản</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>

  <Dialog v-model:open="rolesOpen">
    <DialogContent class="sm:max-w-md">
      <DialogHeader>
        <DialogTitle>Vai trò của {{ rolesTarget?.full_name }}</DialogTitle>
        <DialogDescription>Quyền của tài khoản là hợp quyền của mọi vai trò được chọn (QĐ7).</DialogDescription>
      </DialogHeader>
      <div class="grid gap-2">
        <label v-for="r in staffRoles()" :key="r.id" class="flex items-center gap-2 text-sm">
          <Checkbox :model-value="rolesSelected.includes(r.id)"
            @update:model-value="(v) => (rolesSelected = toggle(rolesSelected, r.id, v === true))" />
          {{ r.name }} <span class="font-mono text-xs text-muted-foreground">{{ r.code }}</span>
        </label>
      </div>
      <DialogFooter>
        <Button variant="outline" @click="rolesOpen = false">Hủy</Button>
        <Button :disabled="rolesSelected.length === 0" @click="saveRoles">Lưu</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>

  <Dialog :open="secret !== null" @update:open="(v) => { if (!v) secret = null }">
    <DialogContent class="sm:max-w-sm">
      <DialogHeader>
        <DialogTitle>Mật khẩu tạm của {{ secret?.name }}</DialogTitle>
        <DialogDescription>Chỉ hiện một lần. Gửi cho nhân viên; họ phải đổi ở lần đăng nhập đầu.</DialogDescription>
      </DialogHeader>
      <p class="rounded-lg bg-muted p-3 text-center font-mono text-lg font-semibold">{{ secret?.password }}</p>
      <DialogFooter><Button @click="secret = null">Đã ghi lại</Button></DialogFooter>
    </DialogContent>
  </Dialog>
</template>
