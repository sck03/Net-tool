<script setup lang="ts">
import { computed, defineAsyncComponent } from "vue";
import type { TerminalInfo } from "../../shared/types";

const ManualTerminal = defineAsyncComponent(
  () => import("./ManualTerminal.vue"),
);
const props = defineProps<{
  sessions: { info: TerminalInfo; platform: string }[];
  activeId: string;
  visible: boolean;
  platforms: { id: string; label: string }[];
}>();
defineEmits<{ closed: []; ended: [] }>();
// Keep sessions alive when navigating, with a shared budget for archived lines.
// Each terminal also retains its visible screen; backend byte buffers stay bounded.
const scrollback = computed(() =>
  Math.floor(5000 / Math.max(1, props.sessions.length)),
);
</script>
<template>
  <ManualTerminal
    v-for="session in sessions"
    :key="session.info.id"
    v-show="visible && activeId === session.info.deviceId"
    :visible="visible && activeId === session.info.deviceId"
    :session="session.info"
    :platform="session.platform"
    :platforms="platforms"
    :scrollback="scrollback"
    @closed="$emit('closed')"
    @ended="$emit('ended')"
  />
</template>
