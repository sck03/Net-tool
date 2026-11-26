<script setup lang="ts">
import { ref } from "vue";
import type { Plan } from "../../shared/types";
import Icon from "../../shared/Icon.vue";
defineProps<{ plan: Plan; busy: boolean }>();
const emit = defineEmits<{ close: []; execute: [boolean] }>();
const reviewed = ref(false);
const save = ref(false);
</script>
<template>
  <div class="drawer-backdrop" @click.self="emit('close')">
    <section
      class="drawer"
      role="dialog"
      aria-modal="true"
      aria-labelledby="plan-title"
    >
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
        <div v-for="(diff, i) in plan.diff" :key="i" class="diff-row">
          <strong>{{ diff.resource }}</strong>
          <div>
            <del>{{ diff.before || "空" }}</del
            ><Icon name="arrow" :size="14" /><ins>{{ diff.after || "空" }}</ins>
          </div>
        </div>
        <h3>顺序命令</h3>
        <ol class="command-list">
          <li v-for="(step, i) in plan.steps" :key="i">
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
      <footer class="drawer-footer">
        <label v-if="plan.kind !== 'reset'" class="checkbox"
          ><input
            v-model="save"
            type="checkbox"
          />配置验证通过后保存整个运行配置</label
        ><label class="checkbox"
          ><input
            v-model="reviewed"
            type="checkbox"
          />我已核对目标、影响范围和顺序命令</label
        >
        <div class="row">
          <button @click="emit('close')" :disabled="busy">返回修改</button
          ><button
            :class="plan.kind === 'reset' ? 'danger' : 'primary'"
            :disabled="!reviewed || !plan.executable || busy"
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
  </div>
</template>
