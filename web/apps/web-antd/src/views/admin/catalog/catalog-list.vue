<script lang="ts" setup>
import type { TableColumnsType } from 'ant-design-vue';

import type { CatalogKind } from '#/api';
import type { NamedItem } from '#/types/models';

import { computed, onMounted, ref } from 'vue';

import { Alert, Button, Input, message, Table } from 'ant-design-vue';

import { useVbenForm } from '#/adapter/form';
import { adminApi, errorMessage } from '#/api';

// Một danh mục (thể loại / tác giả / NXB): danh sách + form thêm/sửa tại chỗ.
const props = defineProps<{ kind: CatalogKind; label: string }>();

const withAddress = props.kind === 'publishers';
const items = ref<NamedItem[]>([]);
const editingId = ref<number>();
const filter = ref('');
const error = ref('');
const loading = ref(false);

const shown = computed(() => {
  const f = filter.value.trim().toLowerCase();
  return f ? items.value.filter((i) => i.name.toLowerCase().includes(f)) : items.value;
});

const columns: TableColumnsType<NamedItem> = [
  { dataIndex: 'name', key: 'name', title: props.label },
  ...(withAddress
    ? [{ customRender: ({ text }: { text: null | string }) => text ?? '—', dataIndex: 'address', key: 'address', title: 'Địa chỉ' }]
    : []),
  { align: 'right', key: 'action', width: 90 },
];

const [Form, formApi] = useVbenForm({
  // Nút Thêm/Lưu đứng trước nút Hủy sửa
  actionButtonsReverse: true,
  actionLayout: 'inline',
  actionPosition: 'left',
  commonConfig: { componentProps: { class: 'w-full' } },
  handleReset: reset,
  handleSubmit: save,
  layout: 'vertical',
  resetButtonOptions: { content: 'Hủy sửa', show: false },
  schema: [
    {
      component: 'Input',
      componentProps: { placeholder: `Tên ${props.label.toLowerCase()}` },
      fieldName: 'name',
      label: `Tên ${props.label.toLowerCase()}`,
      rules: 'required',
    },
    {
      component: 'Input',
      componentProps: { placeholder: 'Địa chỉ' },
      fieldName: 'address',
      hide: !withAddress,
      label: 'Địa chỉ',
    },
  ],
  submitButtonOptions: { content: 'Thêm' },
  submitOnEnter: true,
  wrapperClass: 'grid-cols-1 md:grid-cols-3',
});

async function load() {
  loading.value = true;
  try {
    items.value = await adminApi.listNamed(props.kind);
  } finally {
    loading.value = false;
  }
}

function setEditing(id: number | undefined) {
  editingId.value = id;
  formApi.setState({
    resetButtonOptions: { show: id !== undefined },
    submitButtonOptions: { content: id === undefined ? 'Thêm' : 'Lưu' },
  });
}

async function edit(item: NamedItem) {
  error.value = '';
  setEditing(item.id);
  await formApi.setValues({ address: item.address ?? '', name: item.name });
}

async function reset() {
  setEditing(undefined);
  error.value = '';
  await formApi.reset();
}

async function save(values: Record<string, any>) {
  error.value = '';
  const id = editingId.value;
  try {
    const saved = await adminApi.saveNamed(props.kind, {
      address: values.address?.trim() || null,
      id,
      name: values.name,
    });
    message.success(id ? `Đã sửa "${saved.name}"` : `Đã thêm "${saved.name}"`);
  } catch (error_) {
    error.value = errorMessage(error_);
    return;
  }
  await reset();
  await load();
}

onMounted(load);
</script>

<template>
  <div>
    <Form />
    <Alert v-if="error" :message="error" class="mb-4" show-icon type="error" />
    <Input
      v-model:value="filter"
      :aria-label="`Lọc ${label.toLowerCase()}`"
      allow-clear
      class="mb-4 max-w-xs"
      placeholder="Lọc…"
    />
    <Table
      :columns="columns"
      :data-source="shown"
      :loading="loading"
      :locale="{ emptyText: 'Chưa có dữ liệu.' }"
      :pagination="{ hideOnSinglePage: true, pageSize: 20 }"
      row-key="id"
      size="small"
    >
      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'name'">
          <span class="font-medium">{{ record.name }}</span>
        </template>
        <template v-else-if="column.key === 'action'">
          <Button size="small" type="link" @click="edit(record as NamedItem)">Sửa</Button>
        </template>
      </template>
    </Table>
  </div>
</template>
