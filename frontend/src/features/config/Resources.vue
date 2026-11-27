<script setup lang="ts">
import InterfaceResources from "./InterfaceResources.vue";
import VLANResources from "./VLANResources.vue";
import RouteResources from "./RouteResources.vue";
import type { ResourceProps } from "./resourceTypes";
import type { Intent } from "../../shared/types";
defineProps<ResourceProps & { tab: string }>();
const emit = defineEmits<{ plan: [Intent] }>();
</script>
<template>
  <component
    :is="
      tab === 'ports'
        ? InterfaceResources
        : tab === 'vlans'
          ? VLANResources
          : RouteResources
    "
    :key="snapshot.id + tab"
    :snapshot="snapshot"
    :busy="busy"
    :batch="batch"
    :capabilities="capabilities"
    @plan="emit('plan', $event)"
  />
</template>
