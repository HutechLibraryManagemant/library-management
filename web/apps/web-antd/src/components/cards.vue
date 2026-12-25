<script generic="T" lang="ts" setup>
import type { ListProps } from 'ant-design-vue';

import { Card, List, ListItem } from 'ant-design-vue';

// Danh sách thẻ cho màn hình hẹp, thay cho bảng: 1 cột trên điện thoại, 2 cột trên máy tính bảng
defineProps<{
  empty: string;
  items: T[];
  loading?: boolean;
  pagination?: ListProps['pagination'];
  rowKey: ((item: T) => number | string) | string;
}>();
</script>

<template>
  <List
    :data-source="items"
    :grid="{ gutter: 12, lg: 2, md: 2, sm: 1, xs: 1 }"
    :loading="loading"
    :locale="{ emptyText: empty }"
    :pagination="pagination ?? false"
    :row-key="rowKey as any"
  >
    <template #renderItem="{ item, index }">
      <ListItem class="!mb-3 !px-0">
        <Card :body-style="{ padding: '14px 16px' }">
          <slot :index="index" :item="item as T"></slot>
        </Card>
      </ListItem>
    </template>
  </List>
</template>
