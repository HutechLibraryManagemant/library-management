<script lang="ts" setup>
import type { TableColumnsType } from 'ant-design-vue';

import type { CopyRow, CopyStatus } from '#/types/models';

import { computed, ref } from 'vue';

import { useVbenModal } from '@vben/common-ui';

import { Button, Form, FormItem, InputNumber, List, ListItem, message, Table, Tag } from 'ant-design-vue';

import { adminApi } from '#/api';
import { useCompact } from '#/composables/use-compact';
import { copyStatus, formatDate } from '#/utils/format';

// Tiếp nhận sách (YC04): mỗi cuốn có mã vạch riêng do hệ thống sinh.
const emit = defineEmits<{ changed: [] }>();

const book = ref<null | { id: number; title: string }>(null);
const copies = ref<CopyRow[]>([]);
const count = ref<number | undefined>(1);
const loading = ref(false);
const saving = ref(false);
const compact = useCompact();

const validCount = computed(() => !!count.value && count.value >= 1 && count.value <= 50);

const columns: TableColumnsType<CopyRow> = [
  { dataIndex: 'barcode', key: 'barcode', title: 'Mã vạch', width: 130 },
  { dataIndex: 'status', key: 'status', title: 'Trạng thái', width: 120 },
  { customRender: ({ text }) => formatDate(text), dataIndex: 'received_at', key: 'received', title: 'Ngày nhập', width: 120 },
  { key: 'note', title: 'Ghi chú' },
];

const [Modal, modalApi] = useVbenModal<{ id: number; title: string }>({
  footer: false,
  onOpenChange: (isOpen) => {
    if (isOpen) void load();
  },
});

async function load() {
  book.value = modalApi.getData() ?? null;
  if (!book.value) return;
  loading.value = true;
  try {
    copies.value = await adminApi.copies(book.value.id);
  } finally {
    loading.value = false;
  }
}

async function add() {
  if (!book.value || !validCount.value) return;
  saving.value = true;
  try {
    const before = copies.value.length;
    copies.value = await adminApi.addCopies(book.value.id, count.value as number);
    message.success(`Đã nhập ${copies.value.length - before} cuốn`);
    emit('changed');
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <Modal
    :description="`${copies.length} cuốn. Cuốn mới nhập sẽ được giữ ngay cho người đang chờ đặt giữ (nếu có).`"
    :title="`Cuốn sách: ${book?.title ?? ''}`"
    class="w-168"
  >
    <Form
      :class="{ 'flex items-end gap-2 [&_.ant-form-item]:!mb-0': compact }"
      :layout="compact ? 'vertical' : 'inline'"
      class="mb-4"
      @submit.prevent="add"
    >
      <FormItem label="Nhập thêm (cuốn)">
        <InputNumber v-model:value="count" :max="50" :min="1" :precision="0" class="w-24" />
      </FormItem>
      <FormItem>
        <Button :disabled="!validCount" :loading="saving" html-type="submit" type="primary">Tiếp nhận</Button>
      </FormItem>
    </Form>
    <List v-if="compact" :data-source="copies" :loading="loading" :locale="{ emptyText: 'Chưa có cuốn nào.' }" row-key="id">
      <template #renderItem="{ item }">
        <ListItem class="!px-0">
          <div class="min-w-0">
            <div class="font-mono text-base font-medium">{{ item.barcode }}</div>
            <div class="text-sm text-muted-foreground">
              Nhập {{ formatDate(item.received_at) }}<template v-if="item.borrower_name">, {{ item.borrower_name }} mượn đến {{ formatDate(item.due_date) }}</template>
              <template v-else-if="item.held_for">, giữ cho {{ item.held_for }}</template>
            </div>
          </div>
          <Tag :color="copyStatus[item.status as CopyStatus].color" class="!mr-0 !ml-3">
            {{ copyStatus[item.status as CopyStatus].label }}
          </Tag>
        </ListItem>
      </template>
    </List>
    <Table
      v-else
      :columns="columns"
      :data-source="copies"
      :loading="loading"
      :locale="{ emptyText: 'Chưa có cuốn nào.' }"
      :pagination="{ hideOnSinglePage: true }"
      row-key="id"
      size="small"
    >
      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'barcode'">
          <span class="font-mono text-xs">{{ record.barcode }}</span>
        </template>
        <template v-else-if="column.key === 'status'">
          <Tag :color="copyStatus[record.status as CopyStatus].color">
            {{ copyStatus[record.status as CopyStatus].label }}
          </Tag>
        </template>
        <template v-else-if="column.key === 'note'">
          <template v-if="record.borrower_name">{{ record.borrower_name }}, hạn {{ formatDate(record.due_date) }}</template>
          <template v-else-if="record.held_for">Giữ cho {{ record.held_for }}</template>
        </template>
      </template>
    </Table>
  </Modal>
</template>
