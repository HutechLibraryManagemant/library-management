<script setup lang="ts">
import CatalogList from '@/components/admin/CatalogList.vue'
import PageHeader from '@/components/shared/PageHeader.vue'
import { Card, CardContent } from '@/components/ui/card'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
</script>

<template>
  <PageHeader title="Danh mục" description="Thể loại, tác giả và nhà xuất bản dùng khi nhập đầu sách." />
  <Card>
    <CardContent>
      <Tabs default-value="categories">
        <TabsList>
          <TabsTrigger value="categories">Thể loại</TabsTrigger>
          <TabsTrigger value="authors">Tác giả</TabsTrigger>
          <TabsTrigger value="publishers">Nhà xuất bản</TabsTrigger>
        </TabsList>
        <TabsContent value="categories"><CatalogList kind="categories" label="Thể loại" /></TabsContent>
        <TabsContent value="authors"><CatalogList kind="authors" label="Tác giả" /></TabsContent>
        <TabsContent value="publishers"><CatalogList kind="publishers" label="Nhà xuất bản" /></TabsContent>
      </Tabs>
    </CardContent>
  </Card>
</template>
