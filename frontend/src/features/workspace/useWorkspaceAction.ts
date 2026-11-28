import { computed, ref, type Ref } from "vue";
import { errorText } from "../../shared/api";

// Count overlapping requests so a completed request cannot unlock another one.
export function useWorkspaceAction(
  guard: () => () => boolean,
  refresh: () => Promise<unknown>,
  error: Ref<string>,
) {
  const pending = ref(0);
  const busy = computed(() => pending.value > 0);
  const message = ref("");
  async function action<T>(fn: () => Promise<T>): Promise<T | undefined> {
    const current = guard();
    pending.value++;
    error.value = "";
    message.value = "";
    try {
      return await fn();
    } catch (e) {
      if (current()) error.value = errorText(e);
      try {
        await refresh();
      } catch {
        /* Preserve the operation error. */
      }
    } finally {
      pending.value--;
    }
  }
  return { busy, message, action };
}
