<script setup lang="ts">
import Icon from "../../shared/Icon.vue";
import type { Environment } from "./useEnvironment";
defineProps<{
  environment: Environment;
  counts: { real: number; sim: number };
  busy: boolean;
  reviewOnly: boolean;
}>();
defineEmits<{ enter: [Environment]; add: []; seed: [] }>();
</script>
<template>
  <div class="page-heading">
    <div>
      <span class="eyebrow">NETWORK WORKSPACE</span>
      <h1>
        {{
          environment === "real"
            ? "真实设备环境"
            : environment === "sim"
              ? "模拟实验室"
              : "选择工作环境"
        }}
      </h1>
      <p>通过左侧入口随时切换；设备档案、已有连接和历史记录会保留。</p>
    </div>
  </div>
  <div class="environment-grid">
    <section v-if="environment !== 'sim'" class="card environment-card">
      <Icon name="plug" :size="32" />
      <h2>真实设备</h2>
      <p>
        通过 SSH 或 Console 连接华三、华为、锐捷设备，读取配置或打开手工终端。
      </p>
      <small>{{ counts.real }} 个真实设备档案</small>
      <div class="row">
        <button
          v-if="environment === 'all'"
          class="primary"
          @click="$emit('enter', 'real')"
        >
          进入真实设备环境
        </button>
        <button @click="$emit('add')">添加真实设备</button>
      </div>
      <p v-if="environment === 'real' && !counts.real" class="notice">
        尚未添加真实设备。添加后选择 SSH 地址或 Console 串口，再连接设备。
      </p>
    </section>
    <section v-if="environment !== 'real'" class="card environment-card">
      <Icon name="box" :size="32" />
      <h2>模拟实验室</h2>
      <p>无需硬件即可演练配置、变更审阅与重开局；模拟结果单独记录。</p>
      <small>{{ counts.sim }} 个模拟设备档案</small>
      <div class="row">
        <button
          v-if="counts.sim"
          class="primary"
          @click="$emit('enter', 'sim')"
        >
          进入模拟实验室
        </button>
        <button :disabled="busy" @click="$emit('seed')">
          {{ busy ? "准备中…" : "载入演示环境" }}
        </button>
      </div>
    </section>
  </div>
  <p v-if="reviewOnly" class="notice">
    当前为浏览器审阅服务，仅提供模拟操作。真实 SSH / Console 连接请使用桌面程序
    NetWorkbench.exe。
  </p>
  <p class="notice">
    真实设备自动写入、保存与清空仍需对应型号、固件和操作的实机认证；手工终端可独立使用。
  </p>
</template>
<style scoped>
.environment-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(290px, 1fr));
  gap: 24px;
}
.environment-card {
  padding: 32px;
}
.environment-card > svg {
  color: var(--teal);
}
.environment-card h2 {
  margin-top: 20px;
}
.environment-card p {
  line-height: 1.8;
}
.environment-card small {
  display: block;
  margin: 24px 0;
}
.environment-card .row {
  flex-wrap: wrap;
}
</style>
