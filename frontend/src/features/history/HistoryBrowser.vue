<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, shallowRef } from "vue";
import { api, errorText } from "../../shared/api";
import type {
  JobSummary,
  SnapshotView,
  SnapshotSummary,
} from "../../shared/types";
import HistoryPanel from "./HistoryPanel.vue";
import ConfigText from "../config/ConfigText.vue";
import type { JobTracker } from "./useJobTracker";
const props = defineProps<{ tracker: JobTracker }>();
const jobs = shallowRef<JobSummary[]>([]);
const currentJobs = computed(() => jobs.value.map(props.tracker.resolve));
const snapshots = shallowRef<SnapshotSummary[]>([]);
const next = ref({ jobs: "", snapshots: "" });
const loading = ref({ jobs: false, snapshots: false });
const snapshot = shallowRef<SnapshotView>();
const error = ref("");
let disposed = false;
onUnmounted(() => {
  disposed = true;
  request++;
});
async function load(kind: "jobs" | "snapshots", more = false) {
  if (loading.value[kind]) return;
  loading.value[kind] = true;
  error.value = "";
  try {
    const page = await api[kind]("", more ? next.value[kind] : "");
    if (disposed) return;
    if (kind === "jobs")
      jobs.value = props.tracker.observe(page.items as JobSummary[]);
    else snapshots.value = page.items as SnapshotSummary[];
    next.value[kind] = page.next;
  } catch (e) {
    error.value = errorText(e);
  } finally {
    loading.value[kind] = false;
  }
}
let request = 0;
async function view(id: string) {
  const serial = ++request;
  error.value = "";
  snapshot.value = undefined;
  try {
    const value = await api.snapshot(id);
    if (serial === request) snapshot.value = value;
  } catch (e) {
    if (serial === request) error.value = errorText(e);
  }
}
async function cancel(id: string) {
  try {
    await api.cancel(id);
    await load("jobs");
  } catch (e) {
    error.value = errorText(e);
  }
}
onMounted(() => Promise.all([load("jobs"), load("snapshots")]));
</script>
<template>
  <div class="page-heading">
    <div>
      <h1>全部历史</h1>
      <p>包含已删除设备的加密记录；历史计划仅供查阅。</p>
    </div>
    <button
      :disabled="loading.jobs || loading.snapshots"
      @click="
        load('jobs');
        load('snapshots');
      "
    >
      刷新
    </button>
  </div>
  <p v-if="error" class="error-box" role="alert">{{ error }}</p>
  <template v-if="snapshot"
    ><button
      @click="
        snapshot = undefined;
        request++;
      "
    >
      返回历史列表</button
    ><ConfigText :snapshot="snapshot"
  /></template>
  <HistoryPanel
    v-else
    :jobs="currentJobs"
    :snapshots="snapshots"
    :jobs-next="!!next.jobs"
    :snapshots-next="!!next.snapshots"
    :loading="loading"
    @older="load($event, true)"
    @latest="
      load('jobs');
      load('snapshots');
    "
    @snapshot="view"
    @cancel="cancel"
  />
</template>
