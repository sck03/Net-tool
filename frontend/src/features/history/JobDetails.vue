<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { api, errorText } from "../../shared/api";
import type { Job } from "../../shared/types";
import ResourcePager from "../config/ResourcePager.vue";
const props = defineProps<{ job: Job }>();
const emit = defineEmits<{
  snapshot: [string];
  plan: [string];
  cancel: [string];
}>();
const detail = ref<Job>();
const error = ref("");
const page = ref(1);
const events = computed(() => detail.value?.events || []);
const visible = computed(() =>
  events.value.slice((page.value - 1) * 50, page.value * 50),
);
const evidence = computed(() => [
  ...new Set(
    [
      props.job.afterSnapshotId,
      ...(props.job.evidenceSnapshotIds || []),
    ].filter(Boolean),
  ),
]);
watch(
  () => [props.job.id, props.job.eventCount, props.job.finishedAt],
  async (_, __, cleanup) => {
    let current = true;
    cleanup(() => {
      current = false;
    });
    error.value = "";
    try {
      const value = await api.job(props.job.id);
      if (current) detail.value = value;
    } catch (e) {
      if (current) error.value = errorText(e);
    }
  },
  { immediate: true },
);
</script>
<template>
  <div class="job-detail">
    <p v-if="job.error || error" class="error-box">{{ job.error || error }}</p>
    <p v-if="job.recovery" class="notice">{{ job.recovery }}</p>
    <div class="row">
      <button class="text-button" @click="emit('plan', job.planId)">
        查看关联计划与变更前快照
      </button>
      <button
        v-if="!job.finishedAt"
        class="danger-outline"
        @click="emit('cancel', job.id)"
      >
        停止后续步骤
      </button>
    </div>
    <div v-if="evidence.length" class="stack">
      <strong>执行证据</strong>
      <button
        v-for="(id, index) in evidence"
        :key="id"
        class="text-button"
        @click="emit('snapshot', id)"
      >
        {{
          id === job.afterSnapshotId ? "最终快照" : "中间观察 " + (index + 1)
        }}
        · {{ id.slice(0, 12) }}
      </button>
    </div>
    <ol class="timeline">
      <li v-for="e in visible" :key="e.sequence">
        <span>{{
          new Date(e.at).toLocaleString("zh-CN", { hour12: false })
        }}</span>
        <p>{{ e.message }}</p>
      </li>
    </ol>
    <ResourcePager v-model="page" :total="events.length" :page-size="50" />
    <p class="muted mono">作业 {{ job.id }} · 设备 {{ job.deviceId }}</p>
  </div>
</template>
