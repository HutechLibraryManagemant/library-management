<script setup lang="ts">
import { PrinterIcon } from '@lucide/vue'
import { reactive, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { errorMessage } from '@/api/http'
import { adminApi } from '@/api/library'
import PageHeader from '@/components/shared/PageHeader.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { formatDate } from '@/lib/format'
import { selectClass } from '@/lib/ui'
import type { CreatedReader } from '@/types/models'

// YC02: lập thẻ = tạo tài khoản (vai trò reader) + hồ sơ độc giả + thẻ; tuổi theo QĐ1.
const empty = () => ({ full_name: '', email: '', date_of_birth: '', gender: null as string | null, phone: '', address: '' })
const form = reactive(empty())
const created = ref<CreatedReader | null>(null)
const error = ref('')
const saving = ref(false)

async function submit() {
  error.value = ''
  saving.value = true
  try {
    created.value = await adminApi.createReader({ ...form, phone: form.phone.trim() || null, address: form.address.trim() || null })
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    saving.value = false
  }
}

function again() {
  Object.assign(form, empty())
  created.value = null
}

function print() {
  window.print()
}
</script>

<template>
  <PageHeader title="Lập thẻ độc giả" description="Thẻ có hạn theo quy định QĐ1; độc giả đăng nhập bằng email và mật khẩu tạm in trên phiếu." />

  <Card v-if="created" class="max-w-md">
    <CardHeader>
      <CardTitle>Thẻ thư viện {{ created.reader.card_no }}</CardTitle>
      <CardDescription>{{ created.reader.full_name }} · {{ created.reader.email }}</CardDescription>
    </CardHeader>
    <CardContent class="grid gap-4">
      <dl class="grid grid-cols-[9rem_1fr] gap-x-3 gap-y-1.5 text-sm">
        <dt class="text-muted-foreground">Ngày sinh</dt>
        <dd>{{ formatDate(created.reader.date_of_birth) }}</dd>
        <dt class="text-muted-foreground">Ngày lập</dt>
        <dd>{{ formatDate(created.reader.card_issued_at) }}</dd>
        <dt class="text-muted-foreground">Hạn thẻ</dt>
        <dd>{{ formatDate(created.reader.card_expires_at) }}</dd>
        <dt class="text-muted-foreground">Mật khẩu tạm</dt>
        <dd class="font-mono font-semibold">{{ created.temp_password }}</dd>
      </dl>
      <p class="text-xs text-muted-foreground">
        Mật khẩu tạm chỉ hiện một lần. Độc giả phải đổi mật khẩu ở lần đăng nhập đầu.
      </p>
      <div class="flex gap-2 print:hidden">
        <Button variant="outline" @click="print"><PrinterIcon />In thẻ</Button>
        <Button @click="again">Lập thẻ khác</Button>
        <Button as-child variant="ghost"><RouterLink :to="{ name: 'admin.readers' }">Danh sách độc giả</RouterLink></Button>
      </div>
    </CardContent>
  </Card>

  <Card v-else class="max-w-xl">
    <CardContent>
      <form class="grid gap-4 sm:grid-cols-2" @submit.prevent="submit">
        <div class="grid gap-2 sm:col-span-2">
          <Label for="name">Họ tên *</Label>
          <Input id="name" v-model="form.full_name" maxlength="100" required />
        </div>
        <div class="grid gap-2 sm:col-span-2">
          <Label for="email">Email *</Label>
          <Input id="email" v-model="form.email" type="email" required />
        </div>
        <div class="grid gap-2">
          <Label for="dob">Ngày sinh *</Label>
          <Input id="dob" v-model="form.date_of_birth" type="date" required />
        </div>
        <div class="grid gap-2">
          <Label for="gender">Giới tính</Label>
          <select id="gender" v-model="form.gender" :class="selectClass">
            <option :value="null">—</option>
            <option>Nam</option>
            <option>Nữ</option>
            <option>Khác</option>
          </select>
        </div>
        <div class="grid gap-2">
          <Label for="phone">Số điện thoại</Label>
          <Input id="phone" v-model="form.phone" maxlength="15" />
        </div>
        <div class="grid gap-2">
          <Label for="address">Địa chỉ</Label>
          <Input id="address" v-model="form.address" maxlength="255" />
        </div>
        <p v-if="error" class="text-sm text-destructive sm:col-span-2">{{ error }}</p>
        <div class="flex gap-2 sm:col-span-2">
          <Button type="submit" :disabled="saving">{{ saving ? 'Đang lập thẻ…' : 'Lập thẻ' }}</Button>
          <Button as-child variant="ghost"><RouterLink :to="{ name: 'admin.readers' }">Hủy</RouterLink></Button>
        </div>
      </form>
    </CardContent>
  </Card>
</template>
