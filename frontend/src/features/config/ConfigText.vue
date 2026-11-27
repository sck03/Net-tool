<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { api, errorText } from "../../shared/api";
import ResourcePager from "../../shared/ResourcePager.vue";
import type { SnapshotView } from "../../shared/types";
const props = defineProps<{ snapshot: SnapshotView }>();
const source = ref<"running" | "startup" | "main" | "backup">("running");
const raw = ref("");
const error = ref("");
const page = ref(1);
const pageSize = 64 * 1024;
// Bound rendered text without splitting the entire configuration into lines.
const offsets = computed(() => {
  const positions = [0];
  let start = 0;
  while (start + pageSize < raw.value.length) {
    let end = start + pageSize;
    const newline = raw.value.lastIndexOf("\n", end);
    if (newline >= start) end = newline + 1;
    else if (
      raw.value.charCodeAt(end - 1) >= 0xd800 &&
      raw.value.charCodeAt(end - 1) <= 0xdbff
    )
      end--;
    positions.push(end);
    start = end;
  }
  return positions;
});
const visible = computed(() =>
  raw.value.slice(offsets.value[page.value - 1], offsets.value[page.value]),
);
const loading = ref(false);
watch(
  () => [props.snapshot.id, source.value],
  async (_, __, cleanup) => {
    let current = true;
    cleanup(() => {
      current = false;
    });
    raw.value = "";
    page.value = 1;
    error.value = "";
    loading.value = true;
    try {
      const value = await api.snapshotSource(props.snapshot.id, source.value);
      if (current) raw.value = value;
    } catch (e) {
      if (current) error.value = errorText(e);
    } finally {
      if (current) loading.value = false;
    }
  },
  { immediate: true },
);
const fileStatus = computed(() =>
  source.value === "main"
    ? props.snapshot.main.status
    : source.value === "backup"
      ? props.snapshot.backup.status
      : "",
);
</script>
<template>
  <section class="card">
    <div class="card-heading">
      <div>
        <h3>配置原文</h3>
        <p>
          {{ new Date(snapshot.at).toLocaleString("zh-CN", { hour12: false }) }}
          · {{ snapshot.id.slice(0, 12) }} · 脱敏显示
        </p>
      </div>
      <select v-model="source" aria-label="配置来源">
        <option value="running">运行配置</option>
        <option value="startup">启动信息原文</option>
        <option value="main">主启动配置</option>
        <option value="backup">备用启动配置</option>
      </select>
    </div>
    <p v-if="source === 'startup'" class="notice">
      启动查询的原始返回：随系统可能是文件指针或启动配置正文，不代表主备文件已完整采集。
    </p>
    <p v-if="loading" role="status">正在读取脱敏配置…</p>
    <p v-else-if="error" class="error-box" role="alert">{{ error }}</p>
    <pre v-else class="config-output">{{
      visible ||
      (fileStatus === "absent"
        ? "设备未指定此启动配置文件。"
        : "未取得此来源的原文；请检查采集状态，不能据此判定设备没有配置。")
    }}</pre>
    <ResourcePager
      v-if="!loading && !error"
      v-model="page"
      :total="offsets.length"
      :page-size="1"
    />
  </section>
</template>
