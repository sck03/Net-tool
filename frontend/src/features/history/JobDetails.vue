<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from "vue";
import { api, errorText } from "../../shared/api";
import type { Event, JobSummary } from "../../shared/types";
import ResourcePager from "../../shared/ResourcePager.vue";
import { statusText, effectText } from "./presentation";
const props = defineProps<{ job: JobSummary }>();
const emit = defineEmits<{
  snapshot: [string];
  plan: [string];
  cancel: [string];
}>();
const events = ref<Event[]>([]);
const error = ref("");
const page = ref(1);
const retry = ref(0);
const loading = ref(false);
let generation = 0;
watch(
  () => props.job.id,
  () => {
    page.value = 1;
  },
  { flush: "sync" },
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
  [() => props.job.id, page],
  () => {
    ++generation;
    events.value = [];
    error.value = "";
    loading.value = false;
  },
  { flush: "sync" },
);
onUnmounted(() => {
  ++generation;
});
async function loadEvents() {
  if (loading.value) return;
  const current = generation;
  const id = props.job.id;
  const offset = (page.value - 1) * 50;
  loading.value = true;
  error.value = "";
  try {
    // Summary polling may append events while this read is pending. Keep the
    // response and catch up serially; only changing job/page invalidates it.
    while (
      events.value.length < 50 &&
      offset + events.value.length < props.job.eventCount
    ) {
      const value = await api.jobEvents(id, offset + events.value.length);
      if (current !== generation) return;
      events.value = [...events.value, ...value.items].slice(0, 50);
      if (!value.items.length) break;
    }
  } catch (e) {
    if (current === generation) error.value = errorText(e);
  } finally {
    if (current === generation) loading.value = false;
  }
}
watch(
  [
    () => props.job.id,
    page,
    () =>
      Math.min(50, Math.max(0, props.job.eventCount - (page.value - 1) * 50)),
    () => props.job.finishedAt,
    retry,
  ],
  loadEvents,
  { immediate: true },
);
</script>
<template>
  <div class="job-detail">
    <p v-if="job.recordPending" class="notice warning" role="status">
      本地记录待落盘，正在自动重试；设备执行结果保持不变。
    </p>
    <p v-if="job.error" class="error-box">{{ job.error }}</p>
    <p v-if="error" class="error-box">
      {{ error }} <button @click="retry++">重试读取事件</button>
    </p>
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
      <li v-for="e in events" :key="e.sequence">
        <span>{{
          new Date(e.at).toLocaleString("zh-CN", { hour12: false })
        }}</span>
        <div>
          <small class="muted"
            >{{ statusText[e.stage]
            }}<template v-if="e.step >= 0"> · 步骤 {{ e.step + 1 }}</template
            ><template v-if="e.effect">
              · {{ effectText[e.effect] || e.effect }}</template
            ></small
          >
          <p>{{ e.message }}</p>
        </div>
      </li>
    </ol>
    <p v-if="loading" class="muted" role="status">读取事件中…</p>
    <ResourcePager v-model="page" :total="job.eventCount" :page-size="50" />
    <p class="muted mono">作业 {{ job.id }} · 设备 {{ job.deviceId }}</p>
  </div>
</template>
