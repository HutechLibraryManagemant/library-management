<script lang="ts" setup>
import type { BookSummary, LibraryInfo } from '#/types/models';

import { computed, onMounted, ref } from 'vue';
import { RouterLink, useRouter } from 'vue-router';

import { useAccessStore } from '@vben/stores';

import { Button, InputSearch, Skeleton, SkeletonImage } from 'ant-design-vue';

import { publicApi } from '#/api';
import BookCard from '#/components/book-card.vue';
import BookCover from '#/components/book-cover.vue';
import { useAuthStore } from '#/store';
import { formatMoney } from '#/utils/format';

defineOptions({ name: 'Home' });

// Trang giới thiệu thư viện: số liệu và quy định lấy từ API (GET /library), không ghi cứng
const router = useRouter();
const accessStore = useAccessStore();
const authStore = useAuthStore();
const info = ref<LibraryInfo | null>(null);
/** 12 cuốn nhập gần nhất: 6 cuốn đầu cho "Sách mới về", kệ đầu trang chọn từ cả 12 */
const recent = ref<BookSummary[]>([]);
const newest = computed(() => recent.value.slice(0, 6));
const loading = ref(true);
const q = ref('');

const loggedIn = computed(() => Boolean(accessStore.accessToken));
const rules = computed(() => info.value?.rules);
const categoryCount = computed(() => info.value?.categories.filter((c) => c.titles > 0).length ?? 0);
/** Ba bìa trên kệ ở đầu trang: ba cuốn mới nhất thuộc ba thể loại khác nhau (khác màu bìa), cuốn mới nhất ở giữa */
const shelf = computed(() => {
  const picked: BookSummary[] = [];
  for (const b of recent.value) {
    if (picked.length < 3 && !picked.some((p) => p.category_id === b.category_id)) picked.push(b);
  }
  const [first, second, third] = picked;
  return [second, first, third].filter((b): b is BookSummary => Boolean(b));
});

function search() {
  router.push({ name: 'Search', query: { q: q.value.trim() || undefined } });
}

/** Ô thể loại dùng đúng màu bìa vải của sách thuộc thể loại đó (xem book-cover.vue) */
function cloth(id: number) {
  return { '--cover': `var(--cloth-${(Math.abs(id) % 8) + 1})` };
}

onMounted(async () => {
  try {
    const [lib, books] = await Promise.all([publicApi.library(), publicApi.searchBooks({ page_size: 12, sort: 'new' })]);
    info.value = lib;
    recent.value = books.data;
  } finally {
    loading.value = false;
  }
});
</script>

<template>
  <!-- Đầu trang: thư viện làm được gì cho bạn + kệ sách mới -->
  <section class="grid items-center gap-12 lg:grid-cols-[minmax(0,1.15fr)_minmax(0,1fr)]">
    <div>
      <h1 class="font-serif text-4xl leading-[1.08] font-semibold tracking-tight text-balance md:text-6xl">
        Tìm sách trước khi đến quầy, gia hạn khi chưa đọc xong.
      </h1>
      <p class="mt-5 max-w-xl text-lg leading-relaxed text-muted-foreground">
        <template v-if="info">
          Thư viện có {{ info.stats.titles }} đầu sách thuộc {{ categoryCount }} thể loại,
          {{ info.stats.available }} cuốn đang nằm trên kệ.
        </template>
        Xem cuốn nào còn, đặt giữ cuốn đang hết và theo dõi hạn trả ngay trên điện thoại.
      </p>
      <InputSearch
        v-model:value="q"
        aria-label="Từ khóa tìm sách"
        class="mt-8 max-w-xl"
        enter-button="Tìm sách"
        placeholder="Tên sách, tác giả hoặc mã ISBN"
        size="large"
        @search="search"
      />
      <div class="mt-5 flex flex-wrap items-center gap-3">
        <Button size="large" @click="router.push({ name: 'Search' })">Xem toàn bộ sách</Button>
        <Button v-if="!loggedIn" size="large" type="link" @click="router.push({ name: 'Login' })">Đăng nhập</Button>
        <Button
          v-else-if="authStore.can('self:read')"
          size="large"
          type="link"
          @click="router.push({ name: 'MyAccount' })"
        >
          Tài khoản của tôi
        </Button>
      </div>
    </div>

    <!-- Kệ sách: ba cuốn mới về, cuốn giữa đứng trước -->
    <div aria-label="Sách mới về" class="relative mx-auto w-full max-w-md">
      <div class="flex items-end justify-center gap-0 px-6">
        <template v-if="shelf.length">
          <RouterLink
            v-for="(b, i) in shelf"
            :key="b.id"
            :class="i === 1 ? 'z-10 w-[44%]' : i === 0 ? 'w-[36%] -mr-6 -rotate-6' : 'w-[36%] -ml-6 rotate-6'"
            :title="b.title"
            :to="{ name: 'BookDetail', params: { id: b.id } }"
            class="block origin-bottom drop-shadow-xl"
          >
            <BookCover :author="b.authors" :title="b.title" :tone="b.category_id" />
          </RouterLink>
        </template>
        <SkeletonImage v-else-if="loading" class="!aspect-[2/3] !h-auto !w-[44%]" />
      </div>
      <div class="mx-2 h-3 rounded-full bg-foreground/15"></div>
      <p v-if="newest[0]" class="mt-4 text-center text-sm text-muted-foreground">
        Mới về: <span class="font-serif text-foreground">{{ newest[0].title }}</span>
      </p>
    </div>
  </section>

  <!-- Số liệu thật của kho sách -->
  <section v-if="info" class="mt-16 grid grid-cols-2 gap-y-6 border-y border-border py-8 md:grid-cols-4">
    <div>
      <div class="font-serif text-4xl font-semibold">{{ info.stats.titles }}</div>
      <div class="mt-1 text-sm text-muted-foreground">đầu sách</div>
    </div>
    <div>
      <div class="font-serif text-4xl font-semibold">{{ info.stats.copies }}</div>
      <div class="mt-1 text-sm text-muted-foreground">cuốn trong kho</div>
    </div>
    <div>
      <div class="font-serif text-4xl font-semibold">{{ info.stats.available }}</div>
      <div class="mt-1 text-sm text-muted-foreground">cuốn đang trên kệ</div>
    </div>
    <div>
      <div class="font-serif text-4xl font-semibold">{{ info.stats.readers }}</div>
      <div class="mt-1 text-sm text-muted-foreground">độc giả có thẻ</div>
    </div>
  </section>

  <!-- Sách mới về -->
  <section class="mt-16">
    <div class="mb-6 flex items-baseline justify-between gap-4">
      <h2 class="font-serif text-3xl font-semibold tracking-tight">Sách mới về</h2>
      <RouterLink :to="{ name: 'Search' }" class="text-sm font-medium">Xem tất cả sách</RouterLink>
    </div>
    <ul v-if="newest.length" class="grid grid-cols-2 gap-x-5 gap-y-9 sm:grid-cols-3 lg:grid-cols-6">
      <li v-for="b in newest" :key="b.id"><BookCard :book="b" /></li>
    </ul>
    <div v-else-if="loading" class="grid grid-cols-2 gap-x-5 sm:grid-cols-3 lg:grid-cols-6">
      <div v-for="i in 6" :key="i">
        <SkeletonImage class="!aspect-[2/3] !h-auto !w-full" />
        <Skeleton :paragraph="{ rows: 1 }" active class="mt-3" />
      </div>
    </div>
    <p v-else class="text-muted-foreground">Thư viện chưa nhập sách nào.</p>
  </section>

  <!-- Theo thể loại: mỗi ô mang màu bìa vải của thể loại -->
  <section v-if="info && categoryCount" class="mt-16">
    <h2 class="mb-6 font-serif text-3xl font-semibold tracking-tight">Theo thể loại</h2>
    <ul class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
      <li v-for="c in info.categories.filter((x) => x.titles > 0)" :key="c.id">
        <RouterLink
          :style="cloth(c.id)"
          :to="{ name: 'Search', query: { category_id: c.id } }"
          class="category block rounded-md p-4 !text-[var(--cover-ink)]"
        >
          <span class="block font-serif text-lg leading-snug font-semibold">{{ c.name }}</span>
          <span class="mt-6 block text-sm opacity-80">{{ c.titles }} đầu sách</span>
        </RouterLink>
      </li>
    </ul>
  </section>

  <!-- Quy trình mượn sách: số liệu theo quy định đang áp dụng -->
  <section v-if="rules" class="mt-16">
    <h2 class="font-serif text-3xl font-semibold tracking-tight">Mượn sách ở thư viện</h2>
    <p class="mt-2 max-w-2xl text-muted-foreground">Bốn bước, từ lúc làm thẻ đến lúc trả sách.</p>
    <ol class="mt-8 grid gap-8 md:grid-cols-2 lg:grid-cols-4">
      <li>
        <div class="font-serif text-5xl font-semibold text-primary">1</div>
        <h3 class="mt-3 text-lg font-semibold">Làm thẻ độc giả</h3>
        <p class="mt-2 text-sm leading-relaxed text-muted-foreground">
          <RouterLink :to="{ name: 'Register' }">Đăng ký trên web</RouterLink> là có thẻ ngay, hoặc đến quầy thủ thư làm thẻ.
          Độc giả từ {{ rules.reader_min_age }} đến {{ rules.reader_max_age }} tuổi, thẻ có hạn {{ rules.card_valid_months }} tháng.
        </p>
      </li>
      <li>
        <div class="font-serif text-5xl font-semibold text-primary">2</div>
        <h3 class="mt-3 text-lg font-semibold">Tra cứu và đặt giữ</h3>
        <p class="mt-2 text-sm leading-relaxed text-muted-foreground">
          Tìm sách ngay trên trang này. Sách đang hết thì đặt giữ, tối đa {{ rules.max_reservations }} cuốn; khi có cuốn
          trả về, thư viện để riêng cho bạn {{ rules.hold_days }} ngày.
        </p>
      </li>
      <li>
        <div class="font-serif text-5xl font-semibold text-primary">3</div>
        <h3 class="mt-3 text-lg font-semibold">Mượn tại quầy</h3>
        <p class="mt-2 text-sm leading-relaxed text-muted-foreground">
          Mỗi độc giả mượn cùng lúc tối đa {{ rules.max_loans }} cuốn, hạn trả {{ rules.loan_days }} ngày. Thẻ phải còn
          hạn và không có sách quá hạn chưa trả.
          <template v-if="rules.borrow_fee > 0">
            Phí mượn {{ formatMoney(rules.borrow_fee) }} mỗi cuốn, quét mã QR tại quầy để trả qua VNPay.
          </template>
        </p>
      </li>
      <li>
        <div class="font-serif text-5xl font-semibold text-primary">4</div>
        <h3 class="mt-3 text-lg font-semibold">Gia hạn và trả sách</h3>
        <p class="mt-2 text-sm leading-relaxed text-muted-foreground">
          Gia hạn trên mạng tối đa {{ rules.max_renewals }} lần, mỗi lần thêm {{ rules.renew_days }} ngày, khi chưa quá
          hạn và không ai đặt giữ. Trả trễ phạt {{ formatMoney(rules.fine_per_day) }} mỗi ngày cho mỗi cuốn.
        </p>
      </li>
    </ol>
  </section>

  <!-- Lời mời làm thẻ -->
  <section class="mt-16 flex flex-col gap-6 rounded-xl bg-primary p-8 text-primary-foreground md:flex-row md:items-center md:p-10">
    <div class="flex-1">
      <h2 class="font-serif text-3xl leading-tight font-semibold">Chưa có thẻ thư viện?</h2>
      <p class="mt-2 max-w-xl opacity-80">
        Đăng ký trên web là có thẻ ngay, rồi tra cứu, đặt giữ, gia hạn mà không cần đến thư viện.
      </p>
    </div>
    <div class="flex flex-wrap gap-3">
      <Button ghost size="large" @click="router.push({ name: 'Search' })">Tra cứu sách</Button>
      <Button v-if="!loggedIn" class="!bg-[var(--paper)] !text-primary !border-[var(--paper)]" size="large" @click="router.push({ name: 'Register' })">
        Đăng ký
      </Button>
    </div>
  </section>
</template>

<style scoped>
/* Ô thể loại: màu bìa vải, vạch nhũ trên và gáy tối như bìa sách */
.category {
  position: relative;
  min-height: 8.5rem;
  overflow: hidden;
  background-color: var(--cover);
  background-image: linear-gradient(90deg, rgb(0 0 0 / 22%) 0 5px, transparent 5px);
}

.category::before {
  position: absolute;
  top: 10px;
  right: 14px;
  left: 18px;
  height: 1px;
  content: '';
  background: var(--foil);
  opacity: 0.8;
}
</style>
