<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { api, errorText } from "../../shared/api";
import ResourcePager from "../../shared/ResourcePager.vue";
import type { SnapshotView } from "../../shared/types";
const props = defineProps<{ snapshot: SnapshotView }>();
const source = ref<"running" | "startup" | "main" | "backup">("running");
const text = ref("");
const error = ref("");
const page = ref(1);
const pages = ref(1);
watch(
  () => [props.snapshot.id, source.value],
  () => {
    page.value = 1;
    pages.value = 1;
  },
);
const loading = ref(false);
const retry = ref(0);
watch(
  () => [props.snapshot.id, source.value, page.value, retry.value],
  async (_, __, cleanup) => {
    let current = true;
    cleanup(() => {
      current = false;
    });
    text.value = "";
    error.value = "";
    loading.value = true;
    try {
      const value = await api.snapshotSource(
        props.snapshot.id,
        source.value,
        page.value,
      );
      if (current) {
        text.value = value.text;
        pages.value = value.pages;
      }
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
    <div v-else-if="error" class="stack">
      <p class="error-box" role="alert">{{ error }}</p>
      <button class="secondary" @click="retry++">重试本页</button>
    </div>
    <pre v-else class="config-output">{{
      text ||
      (fileStatus === "absent"
        ? "设备未指定此启动配置文件。"
        : "未取得此来源的原文；请检查采集状态，不能据此判定设备没有配置。")
    }}</pre>
    <ResourcePager
      v-if="!loading && !error"
      v-model="page"
      :total="pages"
      :page-size="1"
    />
  </section>
</template>
