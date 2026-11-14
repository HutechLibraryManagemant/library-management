<script setup lang="ts">
import { ChevronLeftIcon, ChevronRightIcon } from '@lucide/vue'
import { computed } from 'vue'
import { Button } from '@/components/ui/button'

const props = defineProps<{ meta: { page: number, page_size: number, total: number } }>()
const emit = defineEmits<{ change: [page: number] }>()

const pages = computed(() => Math.max(1, Math.ceil(props.meta.total / props.meta.page_size)))
</script>

<template>
  <div v-if="meta.total > 0" class="mt-4 flex items-center justify-between text-sm text-muted-foreground">
    <span>{{ meta.total }} kết quả · trang {{ meta.page }}/{{ pages }}</span>
    <div class="flex gap-1">
      <Button variant="outline" size="icon-sm" :disabled="meta.page <= 1" aria-label="Trang trước"
        @click="emit('change', meta.page - 1)">
        <ChevronLeftIcon />
      </Button>
      <Button variant="outline" size="icon-sm" :disabled="meta.page >= pages" aria-label="Trang sau"
        @click="emit('change', meta.page + 1)">
        <ChevronRightIcon />
      </Button>
    </div>
  </div>
</template>
