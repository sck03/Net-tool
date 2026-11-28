import { computed, ref, type Ref } from "vue";
import { errorText } from "../../shared/api";

// Count overlapping requests so a completed request cannot unlock another one.
export function useWorkspaceAction(
  selected: Readonly<Ref<string>>,
  guard: () => () => boolean,
  refresh: () => Promise<unknown>,
  error: Ref<string>,
) {
  const pending = ref(new Map<string, number>());
  const busy = computed(
    () =>
      (pending.value.get("") || 0) +
        (selected.value ? pending.value.get(selected.value) || 0 : 0) >
      0,
  );
  const message = ref("");
  async function action<T>(
    fn: () => Promise<T>,
    scope = selected.value,
  ): Promise<T | undefined> {
    const current = guard();
    pending.value.set(scope, (pending.value.get(scope) || 0) + 1);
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
      const remaining = (pending.value.get(scope) || 1) - 1;
      if (remaining) pending.value.set(scope, remaining);
      else pending.value.delete(scope);
    }
  }
  return { busy, message, action };
}
