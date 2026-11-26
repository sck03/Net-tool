import { computed, onUnmounted, ref, watch, type Ref } from "vue";
import { api, errorText } from "../../shared/api";

// Lives with the workspace so leaving the panel cannot release an active query.
export function useDeviceQueries(
  deviceId: Ref<string>,
  lifecycle: {
    started: (id: string) => void;
    settled: () => Promise<void>;
  },
  catalogKey?: Readonly<Ref<string>>,
) {
  const commands = ref<string[]>([]);
  const output = ref("");
  const loading = ref(false);
  const pending = ref(new Set<string>());
  const busy = computed(() => pending.value.has(deviceId.value));
  let generation = 0;
  let disposed = false;
  watch(
    [deviceId, () => catalogKey?.value || ""],
    async ([id]) => {
      const current = ++generation;
      commands.value = [];
      output.value = "";
      loading.value = !!id;
      if (!id) return;
      try {
        const list = await api.readCommands(id);
        if (!disposed && current === generation) commands.value = list;
      } catch (error) {
        if (!disposed && current === generation)
          output.value = errorText(error);
      } finally {
        if (!disposed && current === generation) loading.value = false;
      }
    },
    { immediate: true, flush: "sync" },
  );
  onUnmounted(() => {
    disposed = true;
    ++generation;
  });

  async function run(command: string) {
    const id = deviceId.value;
    if (!id || busy.value || !commands.value.includes(command)) return;
    const current = generation;
    pending.value.add(id);
    output.value = "";
    lifecycle.started(id);
    try {
      const result = await api.runQuery(id, command);
      if (!disposed && current === generation) output.value = result;
    } catch (error) {
      if (!disposed && current === generation) output.value = errorText(error);
    } finally {
      try {
        if (!disposed) await lifecycle.settled();
      } catch (error) {
        if (!disposed && current === generation)
          output.value += "\n连接状态刷新失败：" + errorText(error);
      } finally {
        pending.value.delete(id);
      }
    }
  }
  return { commands, output, loading, busy, run };
}
