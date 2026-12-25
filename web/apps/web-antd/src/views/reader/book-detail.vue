<script lang="ts" setup>
import type { BookDetail, ReservationRow } from '#/types/models';

import { computed, onMounted, ref } from 'vue';
import { RouterLink, useRoute, useRouter } from 'vue-router';

import { useAccessStore } from '@vben/stores';

import { ArrowLeft, BookmarkPlus } from '@lucide/vue';
import { Alert, Button, Card, Descriptions, DescriptionsItem, message, Spin } from 'ant-design-vue';

import { errorMessage, meApi, publicApi } from '#/api';
import BookCover from '#/components/book-cover.vue';
import { useCompact } from '#/composables/use-compact';
import { useAuthStore } from '#/store';
import { formatMoney } from '#/utils/format';

defineOptions({ name: 'BookDetail' });

const route = useRoute();
const router = useRouter();
const authStore = useAuthStore();
const accessStore = useAccessStore();
const book = ref<BookDetail | null>(null);
/** lượt đặt giữ đang mở của mình cho sách này */
const mine = ref<null | ReservationRow>(null);
const error = ref('');
const reserving = ref(false);
const compact = useCompact();

const loggedIn = computed(() => Boolean(accessStore.accessToken));
const available = computed(() => (book.value?.available_copies ?? 0) > 0);

async function load() {
  try {
    book.value = await publicApi.getBook(Number(route.params.id));
    if (authStore.can('self:reserve')) {
      const list = await meApi.reservations();
      mine.value =
        list.find((r) => r.book_id === book.value?.id && (r.status === 'waiting' || r.status === 'ready')) ?? null;
    }
  } catch (error_) {
    error.value = errorMessage(error_);
  }
}

async function reserve() {
  if (!book.value) return;
  reserving.value = true;
  try {
    const r = await meApi.reserve(book.value.id);
    message.success(`Đã đặt giữ, bạn xếp thứ ${r.position}. Sách về thư viện sẽ được giữ cho bạn.`);
    await load();
  } finally {
    reserving.value = false;
  }
}

onMounted(load);
</script>

<template>
  <RouterLink :to="{ name: 'Search' }" class="mb-8 hidden items-center gap-1.5 text-sm !text-muted-foreground hover:!text-foreground md:inline-flex">
    <ArrowLeft class="size-4" />
    Về tra cứu
  </RouterLink>

  <Alert v-if="error" :message="error" class="max-w-xl" show-icon type="error" />

  <article v-else-if="book" class="grid grid-cols-[7.5rem_minmax(0,1fr)] gap-x-4 md:grid-cols-[15rem_minmax(0,1fr)] md:gap-10 lg:gap-14">
    <BookCover :author="book.authors" :title="book.title" :tone="book.category_id" />

    <!-- Điện thoại: tên sách cạnh bìa, phần còn lại rộng hết trang (contents để con tham gia lưới ngoài) -->
    <div class="max-w-2xl min-w-0 max-md:contents">
      <div>
      <RouterLink :to="{ name: 'Search', query: { category_id: book.category_id } }" class="text-sm font-medium">
        {{ book.category_name }}
      </RouterLink>
      <h1 class="mt-2 font-serif text-2xl leading-tight font-semibold tracking-tight text-balance md:text-4xl">{{ book.title }}</h1>
      <p class="mt-2 text-muted-foreground md:text-lg">{{ book.authors || 'Chưa rõ tác giả' }}</p>
      </div>

      <Card :class="available ? 'border-primary/40 bg-primary/5' : 'bg-muted/40'" class="col-span-2 mt-5 md:mt-8" size="small">
        <div class="flex flex-wrap items-center gap-x-6 gap-y-3">
          <div class="min-w-0 flex-1">
            <div class="text-base font-medium">
              {{ available ? `Còn ${book.available_copies} trên ${book.total_copies} cuốn` : 'Đang hết sách' }}
            </div>
            <div class="mt-0.5 text-sm text-muted-foreground">
              <template v-if="mine">
                {{ mine.status === 'ready' ? 'Sách đã về, thư viện đang giữ cho bạn.' : `Bạn đã đặt giữ, đang xếp thứ ${mine.position}.` }}
                <RouterLink :to="{ name: 'MyAccount' }">Xem đặt giữ</RouterLink>
              </template>
              <template v-else-if="available">Mang thẻ thư viện đến quầy để mượn.</template>
              <template v-else>
                {{ book.waiting_reservations > 0 ? `${book.waiting_reservations} người đang chờ sách về.` : 'Chưa ai đặt giữ sách này.' }}
              </template>
            </div>
          </div>
          <div
            v-if="!mine && !available && (authStore.can('self:reserve') || !loggedIn)"
            class="max-md:fixed max-md:inset-x-0 max-md:bottom-0 max-md:z-[220] max-md:flex max-md:border-t max-md:border-border max-md:bg-card max-md:px-4 max-md:py-3 max-md:[&>.ant-btn]:h-12 max-md:[&>.ant-btn]:flex-1"
          >
            <Button v-if="authStore.can('self:reserve')" :loading="reserving" type="primary" @click="reserve">
              <template #icon><BookmarkPlus class="mr-1 inline size-4" /></template>
              Đặt giữ sách này
            </Button>
            <Button v-else-if="!loggedIn" @click="router.push({ name: 'Login', query: { redirect: route.fullPath } })">
              Đăng nhập để đặt giữ
            </Button>
          </div>
        </div>
      </Card>

      <p v-if="book.description" class="col-span-2 mt-6 font-serif text-[1.0625rem] leading-relaxed whitespace-pre-line md:mt-8">
        {{ book.description }}
      </p>

      <Descriptions
        :bordered="compact"
        :column="compact ? 1 : 3"
        :layout="compact ? 'horizontal' : 'vertical'"
        class="col-span-2 mt-6 md:mt-8"
        size="small"
      >
        <DescriptionsItem label="Nhà xuất bản">{{ book.publisher_name ?? '—' }}</DescriptionsItem>
        <DescriptionsItem label="Năm xuất bản">{{ book.publish_year }}</DescriptionsItem>
        <DescriptionsItem label="Số trang">{{ book.pages ?? '—' }}</DescriptionsItem>
        <DescriptionsItem label="ISBN">{{ book.isbn ?? '—' }}</DescriptionsItem>
        <DescriptionsItem label="Giá bìa">{{ book.price ? formatMoney(book.price) : '—' }}</DescriptionsItem>
      </Descriptions>
    </div>
  </article>

  <Spin v-else class="mt-10 block" tip="Đang tải…" />
</template>
