<script lang="ts" setup>
import { RouterLink, RouterView } from 'vue-router';

import BrandMark from '#/components/brand-mark.vue';

// Trang đăng nhập / đổi mật khẩu: cột trái màu xanh bìa vải với hàng gáy sách, cột phải là form.
// Hàng gáy sách: [độ rộng rem, chiều cao %, màu, độ nghiêng]
const spines: [number, number, string, number?][] = [
  [2.2, 78, 'var(--cloth-2)'],
  [1.6, 64, 'var(--cloth-4)'],
  [2.6, 88, 'var(--cloth-3)'],
  [1.8, 70, 'var(--paper)'],
  [2.4, 82, 'var(--cloth-5)'],
  [1.5, 58, 'var(--cloth-8)'],
  [2.8, 92, 'var(--cloth-6)'],
  [2, 74, 'var(--cloth-2)'],
  [1.7, 66, 'var(--cloth-7)'],
  [2.3, 80, 'var(--cloth-4)', 9],
];
</script>

<template>
  <div class="grid min-h-full bg-background lg:grid-cols-[minmax(0,1fr)_minmax(0,1.1fr)]">
    <aside class="relative hidden flex-col justify-between overflow-hidden bg-primary p-10 text-primary-foreground lg:flex">
      <!-- cuốn sách xanh của logo trùng nền xanh: đổi sang màu giấy -->
      <RouterLink :to="{ name: 'Home' }" class="flex w-fit items-center gap-2.5 !text-primary-foreground" style="--cloth-1: var(--paper)">
        <BrandMark class="size-8" />
        <span class="font-serif text-xl font-semibold">Thư viện</span>
      </RouterLink>

      <div class="max-w-md">
        <p class="font-serif text-4xl leading-[1.15] font-semibold text-balance">
          Mượn, gia hạn và đặt giữ sách ở cùng một chỗ.
        </p>
        <p class="mt-4 leading-relaxed opacity-75">
          Độc giả tra cứu sách và theo dõi phiếu mượn của mình. Thủ thư cho mượn, nhận trả và thu tiền phạt ngay tại quầy.
        </p>
      </div>

      <div aria-hidden="true">
        <div class="flex h-40 items-end gap-1.5 px-2">
          <span
            v-for="([w, h, c, tilt], i) in spines"
            :key="i"
            class="spine"
            :style="{ width: `${w}rem`, height: `${h}%`, background: c, transform: tilt ? `rotate(${tilt}deg)` : undefined }"
          ></span>
        </div>
        <div class="h-2 rounded-full bg-black/25"></div>
      </div>
    </aside>

    <div class="flex flex-col items-center justify-center gap-8 p-6 sm:p-10">
      <div class="w-full max-w-sm lg:hidden">
        <RouterLink :to="{ name: 'Home' }" class="flex w-fit items-center gap-2.5 !text-foreground">
          <BrandMark class="size-7" />
          <span class="font-serif text-lg font-semibold">Thư viện</span>
        </RouterLink>
      </div>
      <div class="w-full max-w-sm">
        <RouterView />
      </div>
    </div>
  </div>
</template>

<style scoped>
.spine {
  position: relative;
  flex-shrink: 0;
  border-radius: 3px 3px 1px 1px;
  transform-origin: bottom left;
  box-shadow:
    inset -3px 0 0 rgb(0 0 0 / 18%),
    inset 2px 0 0 rgb(255 255 255 / 12%);
}

/* hai vạch nhũ trên gáy */
.spine::before,
.spine::after {
  position: absolute;
  right: 18%;
  left: 18%;
  height: 2px;
  content: '';
  background: var(--foil);
  opacity: 0.8;
}

.spine::before {
  top: 12%;
}

.spine::after {
  top: calc(12% + 6px);
}
</style>
