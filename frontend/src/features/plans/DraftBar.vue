<script setup lang="ts">
const batch = defineModel<boolean>({ required: true });
defineProps<{ count: number; disabled: boolean; busy: boolean }>();
const emit = defineEmits<{ review: []; clear: [] }>();
</script>
<template>
  <section class="card editor-card stack draft-bar">
    <label class="checkbox"
      ><input
        v-model="batch"
        type="checkbox"
        :disabled="disabled"
      />合并多项变更后统一审阅</label
    >
    <template v-if="batch">
      <p class="muted">
        先在各资源表单加入草稿；同一资源再次加入会替换先前条目。重新采集或切换设备会清空草稿。
      </p>
      <div class="row">
        <strong>{{ count }} 项草稿</strong
        ><button
          class="primary"
          :disabled="disabled || !count"
          @click="emit('review')"
        >
          审阅合并计划</button
        ><button :disabled="busy" @click="emit('clear')">清空草稿</button>
      </div>
    </template>
  </section>
</template>
<style scoped>
.draft-bar {
  margin-bottom: 20px;
}
</style>
