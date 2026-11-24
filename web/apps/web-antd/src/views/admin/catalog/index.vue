<script lang="ts" setup>
import { Page } from '@vben/common-ui';

import { Card, TabPane, Tabs } from 'ant-design-vue';

import CatalogList from './catalog-list.vue';

defineOptions({ name: 'AdminCatalog' });
</script>

<template>
  <Page description="Thể loại, tác giả và nhà xuất bản dùng khi nhập đầu sách." title="Danh mục">
    <Card>
      <Tabs>
        <TabPane key="categories" tab="Thể loại">
          <CatalogList kind="categories" label="Thể loại" />
        </TabPane>
        <TabPane key="authors" tab="Tác giả">
          <CatalogList kind="authors" label="Tác giả" />
        </TabPane>
        <TabPane key="publishers" tab="Nhà xuất bản">
          <CatalogList kind="publishers" label="Nhà xuất bản" />
        </TabPane>
      </Tabs>
    </Card>
  </Page>
</template>
