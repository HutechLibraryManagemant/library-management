<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { toast } from 'vue-sonner'
import { errorMessage, notifyError } from '@/api/http'
import { adminApi } from '@/api/library'
import PageHeader from '@/components/shared/PageHeader.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { usePermission } from '@/composables/usePermission'
import type { SettingItem } from '@/types/models'

// YC10: thủ thư xem được quy định; chỉ tài khoản có setting:update mới sửa (QĐ6).
const { can } = usePermission()
const items = ref<SettingItem[]>([])
const values = reactive<Record<string, number>>({})
const error = ref('')
const saving = ref(false)

function apply(list: SettingItem[]) {
  items.value = list
  for (const s of list) values[s.key] = s.value
}

async function save() {
  error.value = ''
  saving.value = true
  try {
    const changed = Object.fromEntries(items.value.filter(s => values[s.key] !== s.value).map(s => [s.key, values[s.key] ?? s.value]))
    if (Object.keys(changed).length === 0) {
      toast.info('Không có thay đổi')
      return
    }
    apply(await adminApi.saveSettings(changed))
    toast.success('Đã lưu quy định')
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  try {
    apply(await adminApi.settings())
  } catch (err) {
    notifyError(err)
  }
})
</script>

<template>
  <PageHeader title="Quy định" description="Các giá trị dùng cho QĐ1–QĐ4 và đặt giữ; thay đổi có hiệu lực ngay cho nghiệp vụ tiếp theo." />
  <Card class="max-w-3xl">
    <CardContent>
      <form class="grid gap-4 sm:grid-cols-2" @submit.prevent="save">
        <div v-for="s in items" :key="s.key" class="grid gap-1.5">
          <Label :for="s.key">{{ s.description }}</Label>
          <Input :id="s.key" v-model.number="values[s.key]" type="number" min="0" :disabled="!can('setting:update')" />
          <span class="font-mono text-xs text-muted-foreground">{{ s.key }}</span>
        </div>
        <p v-if="error" class="text-sm text-destructive sm:col-span-2">{{ error }}</p>
        <div v-if="can('setting:update')" class="sm:col-span-2">
          <Button type="submit" :disabled="saving">{{ saving ? 'Đang lưu…' : 'Lưu quy định' }}</Button>
        </div>
        <p v-else class="text-sm text-muted-foreground sm:col-span-2">Bạn chỉ có quyền xem quy định.</p>
      </form>
    </CardContent>
  </Card>
</template>
