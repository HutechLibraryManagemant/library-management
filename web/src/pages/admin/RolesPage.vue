<script setup lang="ts">
import { PlusIcon } from '@lucide/vue'
import { computed, onMounted, reactive, ref } from 'vue'
import { toast } from 'vue-sonner'
import { errorMessage, notifyError } from '@/api/http'
import { adminApi } from '@/api/library'
import ConfirmAction from '@/components/shared/ConfirmAction.vue'
import PageHeader from '@/components/shared/PageHeader.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { useAuthStore } from '@/stores/auth'
import type { PermissionRow, RoleRow } from '@/types/models'

// YC15: vai trò và ma trận quyền. Vai trò admin bị khóa; vai trò hệ thống không xóa được (QĐ7).
const auth = useAuthStore()
const roles = ref<RoleRow[]>([])
const permissions = ref<PermissionRow[]>([])
const selectedId = ref<number | null>(null) // null = đang tạo vai trò mới
const form = reactive({ code: '', name: '', description: '', permissions: [] as string[] })
const error = ref('')
const saving = ref(false)

const selected = computed(() => roles.value.find(r => r.id === selectedId.value) ?? null)
const locked = computed(() => selected.value?.code === 'admin')
const modules = computed(() => {
  const groups = new Map<string, PermissionRow[]>()
  for (const p of permissions.value) groups.set(p.module, [...(groups.get(p.module) ?? []), p])
  return [...groups.entries()]
})

function pick(r: RoleRow | null) {
  selectedId.value = r?.id ?? null
  error.value = ''
  Object.assign(form, {
    code: r?.code ?? '', name: r?.name ?? '', description: r?.description ?? '', permissions: [...(r?.permissions ?? [])],
  })
}

function toggle(code: string, on: boolean) {
  form.permissions = on ? [...form.permissions, code] : form.permissions.filter(c => c !== code)
}

async function load(keep?: number) {
  try {
    const [r, p] = await Promise.all([adminApi.roles(), adminApi.permissions()])
    roles.value = r
    permissions.value = p
    pick(r.find(x => x.id === keep) ?? r[0] ?? null)
  } catch (err) {
    notifyError(err)
  }
}

async function save() {
  error.value = ''
  saving.value = true
  try {
    const saved = await adminApi.saveRole(selectedId.value, {
      code: selectedId.value ? undefined : form.code.trim(),
      name: form.name, description: form.description.trim() || null, permissions: form.permissions,
    })
    toast.success(`Đã lưu vai trò ${saved.name}`)
    await load(saved.id)
    await auth.fetchMe() // quyền của chính mình có thể vừa đổi
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    saving.value = false
  }
}

async function remove() {
  if (!selected.value) return
  try {
    await adminApi.deleteRole(selected.value.id)
    toast.success(`Đã xóa vai trò ${selected.value.name}`)
    await load()
  } catch (err) {
    notifyError(err)
  }
}

onMounted(() => load())
</script>

<template>
  <PageHeader title="Vai trò & quyền" description="Quyền của tài khoản = hợp quyền các vai trò được gán. Code chỉ kiểm mã quyền nên thêm vai trò mới không cần sửa code.">
    <Button variant="outline" @click="pick(null)"><PlusIcon />Thêm vai trò</Button>
  </PageHeader>

  <div class="grid gap-6 lg:grid-cols-[16rem_1fr]">
    <Card>
      <CardContent class="grid gap-1 p-2">
        <button v-for="r in roles" :key="r.id" type="button"
          class="flex items-center justify-between rounded-md px-3 py-2 text-left text-sm hover:bg-muted"
          :class="r.id === selectedId ? 'bg-muted font-medium' : ''" @click="pick(r)">
          <span>{{ r.name }}<span class="block font-mono text-xs text-muted-foreground">{{ r.code }} · {{ r.user_count }} tài khoản</span></span>
          <Badge v-if="r.is_system" variant="outline">hệ thống</Badge>
        </button>
      </CardContent>
    </Card>

    <Card>
      <CardHeader>
        <CardTitle>{{ selected ? selected.name : 'Vai trò mới' }}</CardTitle>
        <CardDescription v-if="locked">Vai trò admin luôn có đủ quyền, không sửa được.</CardDescription>
        <CardDescription v-else>{{ form.permissions.length }} / {{ permissions.length }} quyền được chọn.</CardDescription>
      </CardHeader>
      <CardContent>
        <form class="grid gap-5" @submit.prevent="save">
          <div class="grid gap-4 sm:grid-cols-2">
            <div v-if="!selected" class="grid gap-2">
              <Label for="code">Mã vai trò *</Label>
              <Input id="code" v-model="form.code" placeholder="vd: cashier" required pattern="[a-z][a-z0-9_]{1,49}" />
            </div>
            <div class="grid gap-2">
              <Label for="name">Tên *</Label>
              <Input id="name" v-model="form.name" required :disabled="locked" />
            </div>
            <div class="grid gap-2 sm:col-span-2">
              <Label for="desc">Mô tả</Label>
              <Input id="desc" v-model="form.description" :disabled="locked" />
            </div>
          </div>

          <div class="grid gap-4 sm:grid-cols-2">
            <fieldset v-for="[module, list] in modules" :key="module" class="grid gap-2 rounded-lg border p-3">
              <legend class="px-1 text-sm font-medium">{{ module }}</legend>
              <label v-for="p in list" :key="p.code" class="flex items-start gap-2 text-sm">
                <Checkbox :model-value="form.permissions.includes(p.code)" :disabled="locked" class="mt-0.5"
                  @update:model-value="(v) => toggle(p.code, v === true)" />
                <span>{{ p.name }}<span class="block font-mono text-xs text-muted-foreground">{{ p.code }}</span></span>
              </label>
            </fieldset>
          </div>

          <p v-if="error" class="text-sm text-destructive">{{ error }}</p>
          <div v-if="!locked" class="flex gap-2">
            <Button type="submit" :disabled="saving">{{ saving ? 'Đang lưu…' : 'Lưu vai trò' }}</Button>
            <ConfirmAction v-if="selected && !selected.is_system" title="Xóa vai trò?"
              :description="`Xóa vai trò ${selected.name}. Chỉ xóa được khi không còn tài khoản nào giữ vai trò này.`"
              confirm-text="Xóa" @confirm="remove">
              <Button type="button" variant="ghost" class="text-destructive">Xóa vai trò</Button>
            </ConfirmAction>
          </div>
        </form>
      </CardContent>
    </Card>
  </div>
</template>
