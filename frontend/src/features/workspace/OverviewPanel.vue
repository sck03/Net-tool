<script setup lang="ts">
import { ref, watch } from "vue";
import type { SnapshotView, Capability, Intent } from "../../shared/types";
import Icon from "../../shared/Icon.vue";
import CapabilityPanel from "./CapabilityPanel.vue";
import { implemented } from "../../shared/capabilities";
const props = defineProps<{
  snapshot: SnapshotView;
  platformName: string;
  readOnly: boolean;
  editingDisabled: boolean;
  capabilities: Capability[];
  batch?: boolean;
}>();
const emit = defineEmits<{ plan: [Intent]; tab: [string]; save: [] }>();
const sysname = ref(props.snapshot.state.sysname);
watch(
  () => props.snapshot.id,
  () => {
    sysname.value = props.snapshot.state.sysname;
  },
);
const date = (value: string) =>
  new Date(value).toLocaleString("zh-CN", { hour12: false });
</script>
<template>
  <div class="metrics">
    <div>
      <span>设备系统</span><strong>{{ platformName }}</strong
      ><small>{{ snapshot.identity.model || "型号未识别" }}</small>
    </div>
    <div>
      <span>接口与 VLAN</span><strong v-if="readOnly">尚未解析</strong
      ><strong v-else
        >{{ Object.keys(snapshot.state.interfaces).length }}<small>接口</small
        ><i>/</i>{{ Object.keys(snapshot.state.vlans).length
        }}<small>VLAN</small></strong
      ><small>{{
        readOnly ? "请查阅配置原文和设备查询" : "来自实际采集内容"
      }}</small>
    </div>
    <div>
      <span>配置采集</span
      ><strong :class="snapshot.complete ? 'teal-text' : 'danger-text'">{{
        snapshot.complete ? "完整" : "不完整"
      }}</strong
      ><small>{{ date(snapshot.at) }}</small>
    </div>
    <div>
      <span>启动配置</span
      ><strong>{{
        snapshot.main.status === "complete"
          ? "主配置可读"
          : snapshot.main.status === "absent"
            ? "无主配置"
            : "状态未知"
      }}</strong
      ><small>{{ snapshot.main.path || "尚未指定启动文件" }}</small>
    </div>
  </div>
  <div class="overview-grid">
    <section class="card">
      <div class="card-heading">
        <div>
          <h3>设备概况</h3>
          <p>身份依据和备份状态</p>
        </div>
        <span class="badge">{{
          snapshot.identity.mode === "standalone"
            ? "独立运行"
            : snapshot.identity.mode
        }}</span>
      </div>
      <div class="key-value">
        <span>系统名称</span><strong>{{ snapshot.state.sysname }}</strong
        ><span>序列号</span
        ><code>{{ snapshot.identity.serial || "未识别" }}</code
        ><span>完整软件版本</span
        ><code class="wrap">{{ snapshot.identity.software || "未识别" }}</code
        ><span>主启动配置</span
        ><strong>{{ snapshot.main.path || snapshot.main.status }}</strong
        ><span>备用启动配置</span
        ><strong>{{ snapshot.backup.path || snapshot.backup.status }}</strong
        ><span>备份范围</span
        ><strong>{{
          snapshot.restoreScope === "configuration_text_only"
            ? "配置文本 · 不包含不可导出密钥/证书"
            : snapshot.restoreScope === "unparsed_configuration_text"
              ? "未解析的配置文本 · 不支持结构化恢复"
              : "备份范围未确认"
        }}</strong>
      </div>
      <div class="card-bottom">
        <Icon name="shield" :size="17" /><span
          >原始配置已加密保存，界面显示脱敏副本。</span
        ><button class="text-button" @click="emit('tab', 'config')">
          查看配置 <Icon name="arrow" :size="14" />
        </button>
      </div>
    </section>
    <section v-if="!readOnly" class="card editor-card">
      <div class="card-heading">
        <div>
          <h3>快速变更</h3>
          <p>先预览，再执行</p>
        </div>
        <Icon name="edit" />
      </div>
      <form
        v-if="implemented(capabilities, 'system.name')"
        @submit.prevent="emit('plan', { sysname })"
      >
        <label
          >系统名称<input
            v-model="sysname"
            :disabled="editingDisabled"
            placeholder="输入新的系统名称" /></label
        ><button class="primary full-width" :disabled="editingDisabled">
          {{ batch ? "加入变更草稿" : "生成变更计划" }}
          <Icon name="arrow" :size="16" />
        </button>
      </form>
      <div class="quick-links">
        <button @click="emit('tab', 'ports')">
          <Icon name="box" /><span>配置接口与端口</span
          ><Icon name="chevron" :size="15" /></button
        ><button @click="emit('tab', 'bootstrap')">
          <Icon name="reset" /><span>清空与重新开局</span
          ><Icon name="chevron" :size="15" /></button
        ><button
          v-if="implemented(capabilities, 'config.persist')"
          :disabled="editingDisabled"
          @click="emit('save')"
        >
          <Icon name="file" /><span>审阅并保存当前配置</span
          ><Icon name="chevron" :size="15" />
        </button>
      </div>
    </section>
  </div>
  <CapabilityPanel :capabilities="capabilities" />
</template>
