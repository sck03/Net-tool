<script setup lang="ts">
import { computed, watch } from "vue";
import Icon from "../../shared/Icon.vue";
import ResourcePager from "../../shared/ResourcePager.vue";
import { useResourcePage } from "../../shared/useResourcePage";
import type { DeviceSummary, SessionInfo } from "../../shared/types";
import type { Environment } from "./useEnvironment";
import { devicePlatform } from "./platforms";
const props = defineProps<{
  devices: DeviceSummary[];
  sessions: SessionInfo[];
  filtered: DeviceSummary[];
  memberCount: number;
  selected: string;
  environment: Environment;
  counts: { real: number; sim: number };
}>();
const page = defineModel<string>("page", { required: true });
const search = defineModel<string>("search", { required: true });
const {
  page: devicePage,
  pageSize,
  visible,
} = useResourcePage(computed(() => props.filtered));
watch(
  [() => props.selected, () => props.filtered],
  () => {
    const index = props.filtered.findIndex((d) => d.id === props.selected);
    devicePage.value = index < 0 ? 1 : Math.floor(index / pageSize) + 1;
  },
  { immediate: true },
);
const emit = defineEmits<{
  select: [string];
  environment: [Environment];
  add: [];
}>();
const connectedIds = computed(
  () =>
    new Set(
      props.sessions
        .filter((s) => s.connected || (s.manualId && !s.manualClosed))
        .map((s) => s.deviceId),
    ),
);
</script>
<template>
  <aside class="sidebar">
    <a class="brand" href="#" @click.prevent="emit('environment', 'all')"
      ><span class="brand-mark"><Icon name="network" :size="25" /></span
      ><span>NetWorkbench<small>网络配置工作台</small></span></a
    >
    <div class="sidebar-nav">
      <button
        :class="{ active: page === 'workspace' }"
        @click="page = selected ? 'workspace' : 'home'"
      >
        <Icon name="network" />设备工作台
        <span>{{ devices.length }}</span></button
      ><button
        :class="{ active: page === 'settings' }"
        @click="page = 'settings'"
      >
        <Icon name="shield" />数据与帮助
      </button>
      <button :class="{ active: page === 'audit' }" @click="page = 'audit'">
        <Icon name="search" />配置检查
      </button>
      <button :class="{ active: page === 'archive' }" @click="page = 'archive'">
        <Icon name="history" />全部历史
      </button>
    </div>
    <div class="environment-nav" aria-label="环境切换">
      <button
        :aria-pressed="environment === 'real'"
        @click="emit('environment', 'real')"
      >
        <Icon name="plug" :size="16" />真实设备 <span>{{ counts.real }}</span>
      </button>
      <button
        :aria-pressed="environment === 'sim'"
        @click="emit('environment', 'sim')"
      >
        <Icon name="box" :size="16" />模拟实验室 <span>{{ counts.sim }}</span>
      </button>
    </div>
    <div class="sidebar-section">
      <span>我的设备</span
      ><button class="icon-button" aria-label="添加设备" @click="emit('add')">
        <Icon name="plus" :size="16" />
      </button>
    </div>
    <label class="search"
      ><Icon name="search" :size="16" /><input
        v-model="search"
        aria-label="搜索设备"
        placeholder="搜索设备或分组"
    /></label>
    <nav class="device-nav">
      <button
        v-for="d in visible"
        :key="d.id"
        :class="{ selected: selected === d.id && page === 'workspace' }"
        @click="emit('select', d.id)"
      >
        <span class="device-glyph"
          ><Icon
            :name="devicePlatform(d) === 'comware7' ? 'route' : 'box'"
            :size="19" /></span
        ><span
          ><strong>{{ d.name }}</strong
          ><small
            >{{ d.group || "未分组" }} ·
            {{
              d.simulated
                ? "模拟"
                : devicePlatform(d) === "auto"
                  ? "自动识别"
                  : devicePlatform(d)
            }}</small
          ></span
        ><i
          :class="['connection-dot', connectedIds.has(d.id) ? 'online' : '']"
        ></i>
      </button>
      <p v-if="!filtered.length" class="sidebar-empty">
        {{
          memberCount
            ? "没有匹配的设备"
            : environment === "real"
              ? "尚无真实设备，点击 ＋ 添加。"
              : "添加设备，开始配置工作。"
        }}
      </p>
    </nav>
    <ResourcePager
      class="device-pages"
      aria-label="设备分页"
      v-model="devicePage"
      :total="filtered.length"
      :page-size="pageSize"
    />
    <button class="demo-link" @click="emit('environment', 'all')">
      <Icon name="arrow" :size="16" />返回环境选择
    </button>
    <div class="sidebar-footer">
      <span class="local-indicator"></span>
      <div><strong>本地运行 · 数据加密</strong><small>无需云端账户</small></div>
      <span class="version">v0.2</span>
    </div>
  </aside>
</template>

<style scoped>
.device-pages {
  flex-wrap: wrap;
  gap: 8px;
  padding: 12px 0;
  font-size: 11px;
  color: #cfdee8;
}
.device-pages :deep(span) {
  order: -1;
  flex-basis: 100%;
  text-align: center;
}
.device-pages :deep(button) {
  flex: 1;
  background: #1e394b;
  border-color: #345064;
  color: #cfdee8;
  font-size: 11px;
}
</style>
