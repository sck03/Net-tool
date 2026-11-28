<script setup lang="ts">
import { onUnmounted, ref } from "vue";
import type {
  JobSummary,
  SnapshotSummary,
  Plan,
  JobStatus,
  AppliedState,
  VerifiedState,
  PersistedState,
} from "../../shared/types";
import { api, errorText } from "../../shared/api";
import JobDetails from "./JobDetails.vue";
import PlanDrawer from "../plans/PlanDrawer.vue";
import Icon from "../../shared/Icon.vue";
defineProps<{
  jobs: JobSummary[];
  snapshots: SnapshotSummary[];
  jobsNext: boolean;
  snapshotsNext: boolean;
  loading: { jobs: boolean; snapshots: boolean };
}>();
const emit = defineEmits<{
  snapshot: [string];
  cancel: [string];
  older: ["jobs" | "snapshots"];
  latest: [];
}>();
const open = ref("");
const storedPlan = ref<Plan>();
const error = ref("");
let planRequest = 0;
onUnmounted(() => {
  planRequest++;
});
async function showPlan(id: string) {
  const request = ++planRequest;
  error.value = "";
  try {
    const value = await api.storedPlan(id);
    if (request === planRequest) storedPlan.value = value;
  } catch (e) {
    if (request === planRequest) error.value = errorText(e);
  }
}
const succeeded = (job: JobSummary) =>
  !job.error &&
  ["persisted", "applied_unsaved", "awaiting_bootstrap"].includes(job.status);
const statusText: Record<JobStatus, string> = {
  queued: "已排队",
  preflight: "执行前核对",
  applying: "正在应用",
  verifying: "验证配置",
  management_verifying: "验证 SSH",
  persisting: "正在保存",
  persisted: "已验证并保存",
  applied_unsaved: "已生效 · 未保存",
  save_uncertain: "已生效 · 保存未确认",
  stale: "计划已失效",
  interrupted: "操作中断",
  verification_failed: "验证失败",
  storage_failed: "记录写入失败",
  recovery_required: "需要恢复检查",
  clearing_startup: "清除启动配置",
  startup_cleared: "已清除启动配置",
  rebooting: "重启中",
  reidentifying: "核对默认状态",
  awaiting_bootstrap: "默认状态通过 · 等待新开局",
  not_started: "未执行",
};
const appliedText: Record<AppliedState, string> = {
  not_started: "未执行",
  unknown: "未知",
  partial: "部分执行",
  applied: "已应用",
  startup_cleared_and_rebooted: "已清空并重启",
};
const verifiedText: Record<VerifiedState, string> = {
  not_checked: "未验证",
  configuration_passed: "配置通过",
  management_passed: "SSH 通过",
  management_failed: "SSH 失败",
  failed: "失败",
  incomplete: "不完整",
  default_verified: "默认状态通过",
};
const persistedText: Record<PersistedState, string> = {
  not_requested: "未请求",
  not_attempted: "已请求 · 尚未执行",
  unknown: "已尝试 · 未确认",
  confirmed: "已确认",
};
const date = (v: string) =>
  new Date(v).toLocaleString("zh-CN", { hour12: false });
</script>
<template>
  <div class="row">
    <p class="muted">
      每次显示一页，每页最多 30 条；翻页不影响正在运行的作业。
    </p>
    <button
      class="text-button"
      :disabled="loading.jobs || loading.snapshots"
      @click="emit('latest')"
    >
      返回最新记录
    </button>
  </div>
  <div class="history-grid">
    <p v-if="error" class="error-box" role="alert">{{ error }}</p>
    <section class="card">
      <div class="card-heading">
        <h3>变更作业</h3>
        <span class="badge">本页 {{ jobs.length }} 项</span>
      </div>
      <div v-if="!jobs.length" class="empty compact">
        <Icon name="history" :size="36" />
        <h3>还没有作业记录</h3>
        <p>执行后的每一步和恢复信息将在这里保留。</p>
      </div>
      <article v-for="j in jobs" :key="j.id" class="job-item">
        <button class="job-summary" @click="open = open === j.id ? '' : j.id">
          <span
            :class="[
              'job-symbol',
              !j.finishedAt ? 'active' : succeeded(j) ? 'good' : 'bad',
            ]"
            ><Icon
              :name="
                !j.finishedAt ? 'refresh' : succeeded(j) ? 'check' : 'warning'
              " /></span
          ><span class="grow"
            ><strong>{{ statusText[j.status] || j.status }}</strong
            ><small
              >{{ j.kind === "reset" ? "清空重开局" : "配置变更" }} ·
              {{ date(j.at) }}</small
            ></span
          ><Icon name="chevron" :size="16" />
        </button>
        <div class="job-states">
          <span
            >生效 <b>{{ appliedText[j.applied] || j.applied }}</b></span
          ><span
            >验证 <b>{{ verifiedText[j.verified] || j.verified }}</b></span
          ><span
            >保存 <b>{{ persistedText[j.persisted] || j.persisted }}</b></span
          >
        </div>
        <JobDetails
          v-if="open === j.id"
          :key="j.id"
          :job="j"
          @snapshot="emit('snapshot', $event)"
          @plan="showPlan"
          @cancel="emit('cancel', $event)"
        />
      </article>
      <button
        v-if="jobsNext"
        class="text-button"
        :disabled="loading.jobs"
        @click="emit('older', 'jobs')"
      >
        {{ loading.jobs ? "加载中…" : "加载更早作业" }}
      </button>
    </section>
    <section class="card">
      <div class="card-heading">
        <div>
          <h3>加密快照</h3>
          <p>每页 30 条；查看时加载脱敏配置，原文加密保存</p>
        </div>
        <Icon name="shield" />
      </div>
      <div v-for="s in snapshots" :key="s.id" class="snapshot-item">
        <div>
          <strong>{{ date(s.at) }}</strong
          ><small
            >{{ s.complete ? "采集完整" : "采集不完整" }} · 配置文本</small
          >
        </div>
        <button class="text-button" @click="emit('snapshot', s.id)">
          查看
        </button>
      </div>
      <button
        v-if="snapshotsNext"
        class="text-button"
        :disabled="loading.snapshots"
        @click="emit('older', 'snapshots')"
      >
        {{ loading.snapshots ? "加载中…" : "加载更早快照" }}
      </button>
      <p v-if="!snapshots.length" class="empty-line">
        连接并读取后创建第一份快照。
      </p>
    </section>
  </div>
  <PlanDrawer
    v-if="storedPlan"
    :key="storedPlan.id"
    :plan="storedPlan"
    :busy="false"
    read-only
    @close="storedPlan = undefined"
    @snapshot="
      emit('snapshot', $event);
      storedPlan = undefined;
    "
  />
</template>
