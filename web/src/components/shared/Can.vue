<script setup lang="ts">
import { usePermission } from '@/composables/usePermission'
import type { Permission } from '@/types/auth'

/** Chỉ hiện nội dung bên trong khi tài khoản có mã quyền `code` */
defineProps<{ code: Permission }>()
const { can } = usePermission()
</script>

<template>
  <slot v-if="can(code)" />
</template>
