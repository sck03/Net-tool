<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from "vue";

const props = defineProps<{
  labelledby?: string;
  label?: string;
  locked?: boolean;
  drawer?: boolean;
}>();
const emit = defineEmits<{ close: [] }>();
const dialog = ref<HTMLDialogElement>();
const close = () => {
  if (!props.locked) emit("close");
};
function keepFocus(event: KeyboardEvent) {
  if (event.key !== "Tab" || !dialog.value) return;
  if (
    event.target instanceof Element &&
    event.target.closest("dialog") !== dialog.value
  )
    return;
  const items = [
    ...dialog.value.querySelectorAll<HTMLElement>(
      "button, input, select, textarea, a[href], [tabindex]",
    ),
  ].filter(
    (item) =>
      item.tabIndex >= 0 &&
      !item.matches(":disabled") &&
      item.getClientRects().length,
  );
  const first = items[0];
  const last = items.at(-1);
  if (!first) {
    event.preventDefault();
    dialog.value.focus();
  } else if (
    event.shiftKey &&
    (document.activeElement === first ||
      document.activeElement === dialog.value)
  ) {
    event.preventDefault();
    last!.focus();
  } else if (!event.shiftKey && document.activeElement === last) {
    event.preventDefault();
    first.focus();
  }
}
onMounted(() => dialog.value?.showModal());
onBeforeUnmount(() => dialog.value?.close());
</script>

<template>
  <dialog
    ref="dialog"
    :class="[drawer ? 'drawer-backdrop' : 'modal-backdrop', 'modal-frame']"
    :aria-labelledby="labelledby"
    :aria-label="label"
    tabindex="-1"
    @keydown="keepFocus"
    @cancel.prevent="close"
    @click.self="close"
  >
    <slot />
  </dialog>
</template>

<style scoped>
.modal-frame {
  width: 100%;
  height: 100%;
  max-width: none;
  max-height: none;
  margin: 0;
  border: 0;
  color: inherit;
  background: transparent;
  backdrop-filter: none;
}
.modal-frame:not([open]) {
  display: none;
}
.modal-frame::backdrop {
  background: #102b3c70;
  backdrop-filter: blur(2px);
}
</style>
