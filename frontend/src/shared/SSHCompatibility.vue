<script setup lang="ts">
const enabled = defineModel<boolean>({ default: false });
defineProps<{ disabled?: boolean }>();
</script>

<template>
  <div class="stack">
    <label class="checkbox">
      <input v-model="enabled" type="checkbox" :disabled="disabled" />
      旧设备 SSH 兼容（仅此端点）
    </label>
    <p v-if="enabled" class="notice warning">
      允许此端点协商旧式 RSA、SHA-1 密钥交换和 CBC
      加密。仅在设备算法不匹配时启用；仍需核对主机指纹。
    </p>
  </div>
</template>
