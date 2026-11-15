<script lang="ts" setup>
import type { BookDetail, BookInput, NamedItem } from '#/types/models';

import { ref } from 'vue';

import { useVbenModal } from '@vben/common-ui';

import { Alert, message } from 'ant-design-vue';

import { useVbenForm } from '#/adapter/form';
import { adminApi, errorMessage } from '#/api';
import { formatThousands, parseThousands } from '#/utils/format';

// Form đầu sách (YC04). Năm xuất bản kiểm theo QĐ2 ở server.
const emit = defineEmits<{ saved: [book: BookDetail] }>();

const bookId = ref<null | number>(null);
const error = ref('');
const thisYear = new Date().getFullYear();

const toOptions = (items: NamedItem[]) => items.map((i) => ({ label: i.name, value: i.id }));

const [Form, formApi] = useVbenForm({
  commonConfig: { componentProps: { class: 'w-full' } },
  layout: 'vertical',
  schema: [
    {
      component: 'Input',
      componentProps: { maxlength: 255 },
      fieldName: 'title',
      formItemClass: 'sm:col-span-2',
      label: 'Tên sách',
      rules: 'required',
    },
    {
      component: 'Select',
      componentProps: { optionFilterProp: 'label', options: [], placeholder: 'Chọn thể loại', showSearch: true },
      fieldName: 'category_id',
      label: 'Thể loại',
      rules: 'selectRequired',
    },
    {
      component: 'Select',
      componentProps: {
        allowClear: true,
        optionFilterProp: 'label',
        options: [],
        placeholder: 'Không ghi',
        showSearch: true,
      },
      fieldName: 'publisher_id',
      label: 'Nhà xuất bản',
    },
    {
      component: 'InputNumber',
      componentProps: { max: thisYear, precision: 0 },
      defaultValue: thisYear,
      fieldName: 'publish_year',
      label: 'Năm xuất bản',
      rules: 'required',
    },
    {
      component: 'Input',
      componentProps: { maxlength: 17 },
      fieldName: 'isbn',
      label: 'ISBN',
    },
    {
      component: 'InputNumber',
      componentProps: { min: 1, precision: 0, step: 10 },
      fieldName: 'pages',
      label: 'Số trang',
    },
    {
      component: 'InputNumber',
      componentProps: {
        formatter: formatThousands,
        min: 0,
        parser: parseThousands,
        precision: 0,
        step: 1000,
      },
      defaultValue: 0,
      description: 'Dùng để tính tiền phạt khi độc giả làm mất sách.',
      fieldName: 'price',
      label: 'Giá (đồng)',
    },
    {
      component: 'Select',
      componentProps: {
        mode: 'multiple',
        notFoundContent: 'Chưa có tác giả, thêm ở trang Danh mục.',
        optionFilterProp: 'label',
        options: [],
        placeholder: 'Chọn tác giả',
      },
      defaultValue: [],
      fieldName: 'author_ids',
      formItemClass: 'sm:col-span-2',
      label: 'Tác giả',
    },
    {
      component: 'Textarea',
      componentProps: { rows: 3 },
      fieldName: 'description',
      formItemClass: 'sm:col-span-2',
      label: 'Mô tả',
    },
  ],
  showDefaultActions: false,
  wrapperClass: 'grid-cols-1 sm:grid-cols-2',
});

const [Modal, modalApi] = useVbenModal<{ id: null | number }>({
  confirmText: 'Lưu',
  description: 'Sau khi lưu, nhập số cuốn ở nút “Cuốn sách”.',
  onConfirm: submit,
  onOpenChange: (isOpen) => {
    if (isOpen) void load();
  },
});

async function load() {
  bookId.value = modalApi.getData()?.id ?? null;
  error.value = '';
  modalApi.setState({ loading: true, title: bookId.value ? 'Sửa đầu sách' : 'Thêm đầu sách' });
  try {
    const [c, p, a] = await Promise.all([
      adminApi.listNamed('categories'),
      adminApi.listNamed('publishers'),
      adminApi.listNamed('authors'),
    ]);
    formApi.updateSchema([
      { componentProps: { options: toOptions(c) }, fieldName: 'category_id' },
      { componentProps: { options: toOptions(p) }, fieldName: 'publisher_id' },
      { componentProps: { options: toOptions(a) }, fieldName: 'author_ids' },
    ]);
    if (bookId.value) {
      const b = await adminApi.book(bookId.value);
      await formApi.setValues({
        author_ids: [...b.author_ids],
        category_id: b.category_id,
        description: b.description ?? '',
        isbn: b.isbn ?? '',
        pages: b.pages ?? undefined,
        price: b.price,
        publish_year: b.publish_year,
        publisher_id: b.publisher_id ?? undefined,
        title: b.title,
      });
    } else if (c[0]) {
      await formApi.setValues({ category_id: c[0].id });
    }
  } catch (error_) {
    error.value = errorMessage(error_);
  } finally {
    modalApi.setState({ loading: false });
  }
}

async function submit() {
  const { valid } = await formApi.validate();
  if (!valid) return;
  const v = await formApi.getValues();
  const input: BookInput = {
    author_ids: v.author_ids ?? [],
    category_id: v.category_id,
    description: v.description?.trim() || null,
    isbn: v.isbn?.trim() || null,
    pages: v.pages || null,
    price: v.price ?? 0,
    publish_year: v.publish_year,
    publisher_id: v.publisher_id ?? null,
    title: v.title,
  };
  error.value = '';
  modalApi.lock();
  let saved: BookDetail;
  try {
    saved = bookId.value ? await adminApi.updateBook(bookId.value, input) : await adminApi.createBook(input);
  } catch (error_) {
    error.value = errorMessage(error_);
    return;
  } finally {
    modalApi.unlock();
  }
  message.success(bookId.value ? 'Đã cập nhật đầu sách' : `Đã thêm "${saved.title}"`);
  emit('saved', saved);
  await modalApi.close();
}
</script>

<template>
  <Modal class="w-168">
    <Form />
    <Alert v-if="error" :message="error" show-icon type="error" />
  </Modal>
</template>
