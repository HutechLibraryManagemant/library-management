<script setup lang="ts">
import { Card, CardContent } from '@/components/ui/card'

defineProps<{ label: string, value: string | number, hint?: string, tone?: 'danger' }>()
</script>

<template>
  <Card>
    <CardContent class="grid gap-1">
      <span class="text-sm text-muted-foreground">{{ label }}</span>
      <span class="text-2xl font-semibold tabular-nums" :class="tone === 'danger' && value !== 0 && value !== '0 đ' ? 'text-destructive' : ''">
        {{ value }}
      </span>
      <span v-if="hint" class="text-xs text-muted-foreground">{{ hint }}</span>
    </CardContent>
  </Card>
</template>
