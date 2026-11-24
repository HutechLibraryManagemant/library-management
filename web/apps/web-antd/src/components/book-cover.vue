<script setup lang="ts">
import { computed } from 'vue';

// Bìa sách tự sinh: thư viện chưa lưu ảnh bìa nên vẽ bìa vải theo thể loại.
// Độ rộng do nơi dùng quyết định (class), chữ co theo độ rộng bìa.
const props = defineProps<{
  author?: string;
  /** Chỉ vẽ màu bìa, không chữ (bìa nhỏ trong bảng) */
  bare?: boolean;
  title: string;
  /** Chọn màu bìa, thường là category_id để sách cùng thể loại cùng màu */
  tone?: number;
}>();

const color = computed(() => `var(--cloth-${(Math.abs(props.tone ?? 0) % 8) + 1})`);
</script>

<template>
  <div class="cover" :class="{ 'cover--bare': bare }" :style="{ '--cover': color }" aria-hidden="true">
    <template v-if="!bare">
      <span class="cover__title">{{ title }}</span>
      <span v-if="author" class="cover__author">{{ author }}</span>
    </template>
  </div>
</template>

<style scoped>
.cover {
  container-type: inline-size;
  position: relative;
  display: flex;
  aspect-ratio: 2 / 3;
  flex-direction: column;
  overflow: hidden;
  border-radius: 2px 6px 6px 2px;
  padding: 16% 11% 12% 19%;
  color: var(--cover-ink);
  background-color: var(--cover);
  background-image:
    /* gáy: bản lề tối rồi một vệt sáng */
    linear-gradient(90deg, rgb(0 0 0 / 0.3) 0 6%, rgb(255 255 255 / 0.14) 6% 7%, rgb(0 0 0 / 0.06) 7% 11%, transparent 11%),
    /* thớ vải */
    repeating-linear-gradient(0deg, rgb(255 255 255 / 0.03) 0 1px, transparent 1px 3px);
  box-shadow:
    inset 0 0 0 1px rgb(0 0 0 / 0.1),
    0 1px 1px rgb(0 0 0 / 0.08),
    0 8px 18px -10px rgb(0 0 0 / 0.45);
}

/* hai đường nhũ trên và dưới như sách đóng bìa cứng */
.cover::before,
.cover::after {
  content: '';
  position: absolute;
  right: 9%;
  left: 17%;
  height: max(1px, 0.8cqi);
  background: var(--foil);
  opacity: 0.85;
}

.cover::before {
  top: 7%;
}

.cover::after {
  bottom: 6%;
}

.cover--bare {
  /* padding % tính theo khối chứa (ô bảng), sẽ ép bìa nhỏ rộng ra; bìa trơn không cần padding */
  padding: 0;
  border-radius: 1px 3px 3px 1px;
}

.cover--bare::before,
.cover--bare::after {
  display: none;
}

.cover__title {
  display: -webkit-box;
  overflow: hidden;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 5;
  font-family: var(--font-serif);
  font-size: 11.5cqi;
  font-weight: 600;
  line-height: 1.15;
  text-wrap: balance;
}

.cover__author {
  margin-top: auto;
  overflow: hidden;
  font-size: 7cqi;
  line-height: 1.3;
  text-overflow: ellipsis;
  white-space: nowrap;
  opacity: 0.8;
}
</style>
