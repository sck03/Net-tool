<script setup lang="ts">
import { computed } from "vue";
const props = defineProps<{ total: number; pageSize: number }>();
const page = defineModel<number>({ required: true });
const pages = computed(() =>
  Math.max(1, Math.ceil(props.total / props.pageSize)),
);
</script>

<template>
  <nav v-if="pages > 1" class="resource-pager" aria-label="资源分页">
    <button :disabled="page === 1" @click="page--">上一页</button>
    <span role="status"
      >第 {{ page }} / {{ pages }} 页 · 共 {{ total }} 项</span
    >
    <button :disabled="page >= pages" @click="page++">下一页</button>
  </nav>
</template>

<style scoped>
.resource-pager {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 16px;
}
</style>
