<script setup lang="ts">
import { ref, watch } from "vue";
import Icon from "../../shared/Icon.vue";
const props = defineProps<{
  commands: string[];
  output: string;
  busy: boolean;
  loading: boolean;
  disabled: boolean;
}>();
const emit = defineEmits<{ run: [command: string] }>();
const query = ref("");
watch(
  () => props.commands,
  (list) => {
    query.value = list[0] || "";
  },
  { immediate: true },
);
</script>
<template>
  <section class="card">
    <div class="card-heading">
      <div>
        <h3>设备查询（只读）</h3>
        <p>选择固定命令查看结果；查询后请重新读取配置，再创建变更计划。</p>
      </div>
      <Icon name="terminal" />
    </div>
    <p class="notice">
      本面板只执行固定查询。需要自由输入、交互登录或修改配置，请使用“手工终端”；关闭手工会话后重新连接并读取配置。
    </p>
    <form class="terminal-toolbar" @submit.prevent="emit('run', query)">
      <select
        v-model="query"
        aria-label="查询命令"
        :disabled="busy || loading || disabled"
      >
        <option v-for="q in commands" :key="q">{{ q }}</option></select
      ><button
        class="primary"
        :disabled="busy || loading || disabled || !query"
      >
        {{ busy ? "读取中…" : loading ? "加载命令…" : "执行查询" }}
      </button>
    </form>
    <pre class="terminal-output">{{
      output || "选择查询命令，结果以脱敏纯文本显示。"
    }}</pre>
  </section>
</template>
