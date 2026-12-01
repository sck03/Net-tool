<script setup lang="ts">
import { computed, ref } from "vue";
import ResourcePager from "../../shared/ResourcePager.vue";
import type { PlanView } from "../../shared/types";
import Icon from "../../shared/Icon.vue";
import ModalFrame from "../../shared/ModalFrame.vue";
const props = defineProps<{
  plan: PlanView;
  busy: boolean;
  saveRequested?: boolean;
  readOnly?: boolean;
  canPersist?: boolean;
}>();
const emit = defineEmits<{
  close: [];
  execute: [boolean];
  snapshot: [string];
}>();
const reviewed = ref(false);
const save = ref(props.saveRequested || false);
const diffPage = ref(1);
const stepPage = ref(1);
const visibleDiff = computed(() =>
  props.plan.diff.slice((diffPage.value - 1) * 50, diffPage.value * 50),
);
const visibleSteps = computed(() =>
  props.plan.steps.slice((stepPage.value - 1) * 50, stepPage.value * 50),
);
</script>
<template>
  <ModalFrame
    drawer
    :locked="busy"
    labelledby="plan-title"
    @close="emit('close')"
  >
    <section class="drawer">
      <header>
        <div>
          <span class="eyebrow">REVIEW CHANGE</span>
          <h2 id="plan-title">
            {{ plan.kind === "reset" ? "清空与重启计划" : "审阅变更计划" }}
          </h2>
          <p>
            {{ plan.identity.model }} · {{ plan.diff.length }} 项差异 ·
            {{ plan.steps.length }} 条命令
          </p>
        </div>
        <button
          class="icon-button"
          aria-label="关闭计划"
          :disabled="busy"
          @click="emit('close')"
        >
          <Icon name="close" />
        </button>
      </header>
      <div class="drawer-body">
        <div v-if="!plan.executable" class="notice warning">
          <Icon name="shield" />
          <div>
            <strong>此设备当前仅可审阅</strong>
            <p>{{ plan.blockReason }}</p>
          </div>
        </div>
        <div
          v-if="!plan.diff.length && plan.kind !== 'reset'"
          class="notice success"
        >
          配置已经满足意图，无业务变更。
        </div>
        <div class="plan-target">
          <span>目标序列号</span><code>{{ plan.identity.serial }}</code
          ><span>固件</span><code>{{ plan.identity.software }}</code
          ><span>备份快照</span><code>{{ plan.snapshotId }}</code>
        </div>
        <h3>字段差异</h3>
        <button
          v-if="readOnly"
          class="text-button"
          @click="emit('snapshot', plan.snapshotId)"
        >
          查看变更前快照
        </button>
        <p v-if="saveRequested" class="notice">
          本次操作将审阅并保存整个运行配置。
        </p>
        <div v-for="(diff, i) in visibleDiff" :key="i" class="diff-row">
          <strong>{{ diff.resource }}</strong>
          <div>
            <del>{{ diff.before || "空" }}</del
            ><Icon name="arrow" :size="14" /><ins>{{ diff.after || "空" }}</ins>
          </div>
        </div>
        <h3>顺序命令</h3>
        <ResourcePager
          v-model="diffPage"
          :total="plan.diff.length"
          :page-size="50"
        />
        <ol class="command-list" :start="(stepPage - 1) * 50 + 1">
          <li v-for="(step, i) in visibleSteps" :key="i">
            <code>{{
              step.command.replace("${secret}", "〈加密秘密引用〉")
            }}</code
            ><span>{{ step.purpose }}</span
            ><small v-if="step.replies?.length"
              >交互答复：{{
                step.replies.map((r) => r.answer).join(" → ")
              }}</small
            >
          </li>
        </ol>
        <ResourcePager
          v-model="stepPage"
          :total="plan.steps.length"
          :page-size="50"
        />
        <h3>影响与恢复边界</h3>
        <ul class="warning-list">
          <li v-for="w in plan.warnings" :key="w">{{ w }}</li>
        </ul>
        <details>
          <summary>计划摘要与适配版本</summary>
          <code class="wrap">{{ plan.digest }}</code>
          <p class="muted">
            {{ plan.profileVersion }} ·
            计划修改、重新连接或终端操作后须重新规划。
          </p>
        </details>
      </div>
      <footer v-if="!readOnly" class="drawer-footer">
        <label v-if="plan.kind !== 'reset'" class="checkbox"
          ><input
            v-model="save"
            :disabled="busy || saveRequested || !canPersist"
            type="checkbox"
          />配置验证通过后保存整个运行配置</label
        ><label class="checkbox"
          ><input
            v-model="reviewed"
            :disabled="busy"
            type="checkbox"
          />我已核对目标、影响范围和顺序命令</label
        >
        <div class="row">
          <button @click="emit('close')" :disabled="busy">返回修改</button
          ><button
            :class="plan.kind === 'reset' ? 'danger' : 'primary'"
            :disabled="
              !reviewed ||
              !plan.executable ||
              busy ||
              (plan.kind !== 'reset' && (save || saveRequested) && !canPersist)
            "
            @click="emit('execute', plan.kind === 'reset' ? false : save)"
          >
            {{
              busy
                ? "提交中…"
                : plan.kind === "reset"
                  ? "执行清空与重启"
                  : "执行已审阅计划"
            }}<Icon name="arrow" :size="16" />
          </button>
        </div>
      </footer>
    </section>
  </ModalFrame>
</template>
