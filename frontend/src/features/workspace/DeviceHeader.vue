<script setup lang="ts">
import Icon from "../../shared/Icon.vue";
import type { Device, Endpoint } from "../../shared/types";
import type { Environment } from "./useEnvironment";
defineProps<{
  device: Device;
  activeEndpoint?: Endpoint;
  platformId: string;
  platformLabel: string;
  connected: boolean;
  manualActive: boolean;
  busy: boolean;
  operationBusy: boolean;
  simulation: boolean;
  readOnly: boolean;
}>();
const emit = defineEmits<{
  edit: [];
  connect: [];
  disconnect: [];
  collect: [];
  environment: [Environment];
}>();
</script>
<template>
  <div class="page-heading">
    <div>
      <span class="eyebrow">DEVICE WORKSPACE</span>
      <h1>
        {{ device.name
        }}<span :class="['badge', connected ? 'connected' : 'neutral']">{{
          manualActive ? "手工会话" : connected ? "已连接" : "未连接"
        }}</span>
      </h1>
      <p>
        {{ device.identity?.model || platformLabel
        }}<span class="separator">/</span
        >{{
          activeEndpoint?.kind === "sim"
            ? "本地模拟设备"
            : activeEndpoint?.kind === "ssh"
              ? activeEndpoint?.host
              : activeEndpoint?.serialPort
        }}
      </p>
    </div>
    <div class="row">
      <button
        class="icon-button bordered"
        aria-label="编辑设备"
        :disabled="connected || busy || manualActive"
        @click="emit('edit')"
      >
        <Icon name="settings" /></button
      ><button
        v-if="connected"
        @click="emit('disconnect')"
        :disabled="operationBusy"
      >
        断开</button
      ><button
        v-if="connected"
        class="primary"
        :disabled="operationBusy"
        @click="emit('collect')"
      >
        <Icon name="refresh" :size="17" />{{
          busy ? "处理中…" : "读取配置"
        }}</button
      ><button
        v-else-if="!manualActive"
        class="primary"
        @click="emit('connect')"
        :disabled="busy || manualActive"
      >
        <Icon name="plug" :size="18" />连接设备
      </button>
    </div>
  </div>
  <div
    :class="['environment-banner', simulation ? 'simulation' : 'production']"
  >
    <Icon :name="simulation ? 'box' : 'shield'" :size="18" /><strong>{{
      simulation ? "模拟实验室" : manualActive ? "手工维护" : "自动化只读"
    }}</strong
    ><span>{{
      manualActive
        ? "手工命令直接在设备上执行，请核对当前视图、影响范围与保存结果。"
        : platformId === "auto"
          ? "连接后自动识别系统分支并读取配置；也可在档案中手动指定系统。"
          : readOnly
            ? "只读试验适配：可查看配置原文和查询结果，资源编辑、保存与清空尚未实现。"
            : simulation
              ? "在隔离环境演练完整工作流，验证结果不代表实机认证。"
              : "当前无精确固件认证；可读取和审阅，自动写入、保存与清空已关闭。"
    }}</span
    ><button
      class="text-button"
      @click="emit('environment', simulation ? 'real' : 'sim')"
    >
      {{ simulation ? "切换到真实设备" : "切换到模拟实验室" }}
    </button>
  </div>
</template>
