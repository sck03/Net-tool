<script setup lang="ts">
import type { Capability } from "../../shared/types";
import Icon from "../../shared/Icon.vue";
defineProps<{ capabilities: Capability[] }>();
function status(capability: Capability) {
  const labels: Record<string, string> = {
    simulation_verified: "模拟可用",
    not_implemented: "尚未实现",
    experimental: "试验性只读",
    implemented: "已实现 · 待认证",
    certified: "已认证",
  };
  return labels[capability.status] || (capability.enabled ? "可用" : "待认证");
}
</script>
<template>
  <section class="card capabilities">
    <div class="card-heading">
      <div>
        <h3>能力与验证状态</h3>
        <p>按操作区分实现、模拟验证和实机认证</p>
      </div>
      <span class="badge neutral">实机认证 0</span>
    </div>
    <div class="capability-grid">
      <div
        v-for="capability in capabilities"
        :key="capability.id"
        class="capability-item"
      >
        <Icon :name="capability.enabled ? 'check' : 'shield'" :size="16" />
        <code>{{ capability.id }}</code
        ><span>{{ status(capability) }}</span>
        <small>{{ capability.reason }}</small>
      </div>
    </div>
  </section>
</template>
<style scoped>
.capability-item {
  flex-wrap: wrap;
}
.capability-item small {
  width: 100%;
  color: var(--muted, #667c8b);
  line-height: 1.6;
}
</style>
