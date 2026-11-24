<script lang="ts" setup>
import type { BookDetail, ReservationRow } from '#/types/models';

import { computed, onMounted, ref } from 'vue';
import { RouterLink, useRoute, useRouter } from 'vue-router';

import { useAccessStore } from '@vben/stores';

import { ArrowLeft, BookmarkPlus } from '@lucide/vue';
import { Alert, Button, Card, Descriptions, DescriptionsItem, message, Spin } from 'ant-design-vue';

import { errorMessage, meApi, publicApi } from '#/api';
import BookCover from '#/components/book-cover.vue';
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
  <RouterLink :to="{ name: 'Search' }" class="mb-8 inline-flex items-center gap-1.5 text-sm !text-muted-foreground hover:!text-foreground">
    <ArrowLeft class="size-4" />
    Về tra cứu
  </RouterLink>

  <Alert v-if="error" :message="error" class="max-w-xl" show-icon type="error" />

  <article v-else-if="book" class="grid gap-10 md:grid-cols-[15rem_minmax(0,1fr)] lg:gap-14">
    <BookCover :author="book.authors" :title="book.title" :tone="book.category_id" class="w-44 md:w-full" />

    <div class="max-w-2xl min-w-0">
      <RouterLink :to="{ name: 'Search', query: { category_id: book.category_id } }" class="text-sm font-medium">
        {{ book.category_name }}
      </RouterLink>
      <h1 class="mt-2 font-serif text-4xl leading-tight font-semibold tracking-tight text-balance">{{ book.title }}</h1>
      <p class="mt-2 text-lg text-muted-foreground">{{ book.authors || 'Chưa rõ tác giả' }}</p>

      <Card :class="available ? 'border-primary/40 bg-primary/5' : 'bg-muted/40'" class="mt-8" size="small">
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
          <template v-if="!mine && !available">
            <Button v-if="authStore.can('self:reserve')" :loading="reserving" type="primary" @click="reserve">
              <template #icon><BookmarkPlus class="mr-1 inline size-4" /></template>
              Đặt giữ sách này
            </Button>
            <Button v-else-if="!loggedIn" @click="router.push({ name: 'Login', query: { redirect: route.fullPath } })">
              Đăng nhập để đặt giữ
            </Button>
          </template>
        </div>
      </Card>

      <p v-if="book.description" class="mt-8 font-serif text-[1.0625rem] leading-relaxed whitespace-pre-line">
        {{ book.description }}
      </p>

      <Descriptions :column="{ xs: 1, sm: 2, md: 3 }" class="mt-8" layout="vertical" size="small">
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
