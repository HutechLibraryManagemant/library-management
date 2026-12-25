<script lang="ts" setup>
import type { PermissionRow, RoleRow } from '#/types/models';

import { computed, onMounted, ref } from 'vue';

import { Page } from '@vben/common-ui';

import { Plus } from '@lucide/vue';
import {
  Alert,
  Button,
  Card,
  Checkbox,
  CheckboxGroup,
  Col,
  Collapse,
  CollapsePanel,
  List,
  ListItem,
  ListItemMeta,
  message,
  Popconfirm,
  Row,
  Switch,
  Tag,
} from 'ant-design-vue';

import { useVbenForm, z } from '#/adapter/form';
import { adminApi, errorMessage } from '#/api';
import ActionBar from '#/components/action-bar.vue';
import TopAction from '#/components/top-action.vue';
import { useCompact } from '#/composables/use-compact';
import { useAuthStore } from '#/store';

defineOptions({ name: 'AdminRoles' });

// YC15: vai trò và ma trận quyền. Vai trò admin bị khóa; vai trò hệ thống không xóa được (QĐ7).
const authStore = useAuthStore();
const roles = ref<RoleRow[]>([]);
const permissions = ref<PermissionRow[]>([]);
const selectedId = ref<null | number>(null); // null = đang tạo vai trò mới
const granted = ref<string[]>([]);
const saveError = ref('');
const loading = ref(true);
const saving = ref(false);
const compact = useCompact();

const selected = computed(() => roles.value.find((r) => r.id === selectedId.value) ?? null);
const locked = computed(() => selected.value?.code === 'admin');
/** Quyền nhóm theo module, giữ thứ tự API trả về */
const modules = computed(() => {
  const groups = new Map<string, PermissionRow[]>();
  for (const p of permissions.value) groups.set(p.module, [...(groups.get(p.module) ?? []), p]);
  return [...groups.entries()];
});

const grantedIn = (rows: PermissionRow[]) => rows.filter((p) => granted.value.includes(p.code)).length;

function toggle(code: string) {
  granted.value = granted.value.includes(code) ? granted.value.filter((c) => c !== code) : [...granted.value, code];
}

const [RoleForm, formApi] = useVbenForm({
  commonConfig: { componentProps: { class: 'w-full' } },
  layout: 'vertical',
  schema: [
    {
      component: 'Input',
      componentProps: { autocomplete: 'off', placeholder: 'vd: cashier' },
      defaultValue: '',
      description: 'Chữ thường, số và dấu gạch dưới. Không đổi được sau khi tạo.',
      fieldName: 'code',
      label: 'Mã vai trò',
      rules: z
        .string()
        .min(1, { message: 'Vui lòng nhập Mã vai trò' })
        .regex(/^[a-z][a-z0-9_]{1,49}$/, {
          message: 'Mã dài 2–50 ký tự, bắt đầu bằng chữ thường, chỉ gồm chữ thường, số và dấu gạch dưới',
        }),
    },
    { component: 'Input', defaultValue: '', fieldName: 'name', label: 'Tên', rules: 'required' },
    { component: 'Input', defaultValue: '', fieldName: 'description', formItemClass: 'sm:col-span-2', label: 'Mô tả' },
  ],
  showDefaultActions: false,
  wrapperClass: 'grid-cols-1 sm:grid-cols-2',
});

/** Chọn vai trò để sửa; null = tạo vai trò mới (chỉ lúc này mới nhập mã) */
async function pick(r: null | RoleRow) {
  selectedId.value = r?.id ?? null;
  saveError.value = '';
  granted.value = [...(r?.permissions ?? [])];
  formApi.setState({ commonConfig: { disabled: r?.code === 'admin' } });
  formApi.updateSchema([{ fieldName: 'code', hide: r !== null }]);
  await formApi.setValues({ code: '', description: r?.description ?? '', name: r?.name ?? '' });
  await formApi.clearValidation();
}

async function load(keep?: number) {
  loading.value = true;
  try {
    const [r, p] = await Promise.all([adminApi.roles(), adminApi.permissions()]);
    roles.value = r;
    permissions.value = p;
    await pick(r.find((x) => x.id === keep) ?? r[0] ?? null);
  } finally {
    loading.value = false;
  }
}

async function save() {
  const { valid } = await formApi.validate();
  if (!valid) return;
  const values = await formApi.getValues();
  saveError.value = '';
  saving.value = true;
  let saved: RoleRow;
  try {
    saved = await adminApi.saveRole(selectedId.value, {
      code: selectedId.value ? undefined : String(values.code).trim(),
      description: String(values.description ?? '').trim() || null,
      name: values.name,
      permissions: granted.value,
    });
  } catch (error) {
    saveError.value = errorMessage(error);
    return;
  } finally {
    saving.value = false;
  }
  message.success(`Đã lưu vai trò ${saved.name}`);
  await load(saved.id);
  await authStore.fetchUserInfo(); // quyền của chính mình có thể vừa đổi
}

async function remove() {
  const r = selected.value;
  if (!r) return;
  await adminApi.deleteRole(r.id);
  message.success(`Đã xóa vai trò ${r.name}`);
  await load();
}

onMounted(() => load());
</script>

<template>
  <Page
    description="Quyền của tài khoản = hợp quyền các vai trò được gán. Code chỉ kiểm mã quyền nên thêm vai trò mới không cần sửa code."
    title="Vai trò & quyền"
  >
    <template #extra>
      <Button @click="pick(null)">
        <template #icon><Plus class="mr-1 inline size-4" /></template>
        Thêm vai trò
      </Button>
    </template>

    <TopAction>
      <Button type="primary" @click="pick(null)">
        <template #icon><Plus class="mr-1 inline size-4" /></template>
        Thêm
      </Button>
    </TopAction>
    <div v-if="compact" aria-label="Chọn vai trò" class="mb-3 flex flex-wrap gap-2" role="group">
      <Button
        v-for="r in roles"
        :key="r.id"
        :aria-pressed="r.id === selectedId"
        :type="r.id === selectedId ? 'primary' : 'default'"
        shape="round"
        @click="pick(r)"
      >
        {{ r.name }}
      </Button>
    </div>

    <Row :gutter="[16, 16]">
      <Col v-if="!compact" :lg="7" :xl="6" :xs="24">
        <Card :body-style="{ padding: '8px' }" :loading="loading">
          <List :data-source="roles" :split="false" size="small">
            <template #renderItem="{ item }">
              <ListItem
                :aria-current="item.id === selectedId ? 'true' : undefined"
                :class="item.id === selectedId ? 'bg-accent' : 'hover:bg-accent/50'"
                class="cursor-pointer rounded-md !px-3"
                role="button"
                tabindex="0"
                @click="pick(item)"
                @keydown.enter="pick(item)"
              >
                <ListItemMeta :title="item.name">
                  <template #description>
                    <span class="font-mono">{{ item.code }}</span>, {{ item.user_count }} tài khoản
                  </template>
                </ListItemMeta>
                <Tag v-if="item.is_system">hệ thống</Tag>
              </ListItem>
            </template>
          </List>
        </Card>
      </Col>

      <Col :lg="compact ? 24 : 17" :xl="18" :xs="24">
        <Card :title="selected ? selected.name : 'Vai trò mới'">
          <template v-if="compact && selected" #extra>
            <span class="text-sm text-muted-foreground">{{ selected.user_count }} tài khoản đang giữ</span>
          </template>
          <p class="mb-4 text-muted-foreground">
            <template v-if="locked">Vai trò admin luôn có đủ quyền, không sửa được.</template>
            <template v-else>{{ granted.length }} / {{ permissions.length }} quyền được chọn.</template>
          </p>

          <RoleForm />

          <Collapse v-if="compact" class="mt-2">
            <CollapsePanel v-for="[module, list] in modules" :key="module" :header="module">
              <template #extra>
                <Tag :color="grantedIn(list) ? 'success' : 'default'" class="!mr-0">{{ grantedIn(list) }} / {{ list.length }}</Tag>
              </template>
              <div v-for="p in list" :key="p.code" class="flex items-center justify-between gap-3 py-2.5">
                <div class="min-w-0">
                  <div>{{ p.name }}</div>
                  <div class="font-mono text-xs text-muted-foreground">{{ p.code }}</div>
                </div>
                <Switch
                  :aria-label="p.name"
                  :checked="granted.includes(p.code)"
                  :disabled="locked"
                  class="shrink-0"
                  @change="toggle(p.code)"
                />
              </div>
            </CollapsePanel>
          </Collapse>
          <CheckboxGroup v-else v-model:value="granted" :disabled="locked" class="mt-2 w-full">
            <div class="grid w-full gap-4 sm:grid-cols-2">
              <div v-for="[module, list] in modules" :key="module" class="min-w-0 rounded-lg border border-border p-3">
                <div class="mb-2 font-medium">{{ module }}</div>
                <div class="grid gap-2">
                  <Checkbox v-for="p in list" :key="p.code" :value="p.code" class="whitespace-normal">
                    <div>{{ p.name }}</div>
                    <div class="font-mono text-xs text-muted-foreground">{{ p.code }}</div>
                  </Checkbox>
                </div>
              </div>
            </div>
          </CheckboxGroup>

          <Alert v-if="saveError" :message="saveError" class="mt-4" show-icon type="error" />

          <ActionBar v-if="!locked" class="mt-4 flex gap-2">
            <Button :loading="saving" type="primary" @click="save">Lưu vai trò</Button>
            <Popconfirm
              v-if="selected && !selected.is_system"
              :description="`Xóa vai trò ${selected.name}. Chỉ xóa được khi không còn tài khoản nào giữ vai trò này.`"
              ok-text="Xóa"
              title="Xóa vai trò?"
              @confirm="remove"
            >
              <Button danger type="text">Xóa vai trò</Button>
            </Popconfirm>
          </ActionBar>
        </Card>
      </Col>
    </Row>
  </Page>
</template>
