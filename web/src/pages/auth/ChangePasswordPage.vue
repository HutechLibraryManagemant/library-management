<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import { errorMessage } from '@/api/http'
import { meApi } from '@/api/library'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const router = useRouter()
const oldPassword = ref('')
const newPassword = ref('')
const confirm = ref('')
const error = ref('')
const saving = ref(false)

async function submit() {
  error.value = ''
  if (newPassword.value !== confirm.value) {
    error.value = 'Hai lần nhập mật khẩu mới không khớp'
    return
  }
  saving.value = true
  try {
    await meApi.changePassword(oldPassword.value, newPassword.value)
    await auth.fetchMe()
    toast.success('Đã đổi mật khẩu')
    await router.replace(auth.can('admin:access') ? '/admin' : '/')
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <Card class="w-full max-w-sm">
    <CardHeader>
      <CardTitle>Đổi mật khẩu</CardTitle>
      <CardDescription v-if="auth.user?.must_change_password">
        Bạn đang dùng mật khẩu tạm do thư viện cấp, hãy đặt mật khẩu mới để tiếp tục.
      </CardDescription>
      <CardDescription v-else>Mật khẩu mới có ít nhất 8 ký tự.</CardDescription>
    </CardHeader>
    <CardContent>
      <form class="grid gap-4" @submit.prevent="submit">
        <div class="grid gap-2">
          <Label for="old">Mật khẩu hiện tại</Label>
          <Input id="old" v-model="oldPassword" type="password" autocomplete="current-password" required />
        </div>
        <div class="grid gap-2">
          <Label for="new">Mật khẩu mới</Label>
          <Input id="new" v-model="newPassword" type="password" autocomplete="new-password" minlength="8" required />
        </div>
        <div class="grid gap-2">
          <Label for="confirm">Nhập lại mật khẩu mới</Label>
          <Input id="confirm" v-model="confirm" type="password" autocomplete="new-password" required />
        </div>
        <p v-if="error" class="text-sm text-destructive">{{ error }}</p>
        <Button type="submit" :disabled="saving">{{ saving ? 'Đang lưu…' : 'Đổi mật khẩu' }}</Button>
      </form>
    </CardContent>
  </Card>
</template>
