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
  const page = ref(1);
  const pages = ref(1);
  const pageLoading = ref(false);
  let resultId = "";
  let pageRequest = 0;
  function releaseResult() {
    ++pageRequest;
    pageLoading.value = false;
    if (resultId) void api.releaseQuery(resultId).catch(() => {});
    resultId = "";
    page.value = pages.value = 1;
  }
  async function loadPage(target: number) {
    if (!resultId || target < 1 || target > pages.value) return;
    const id = resultId;
    const serial = ++pageRequest;
    pageLoading.value = true;
    output.value = "";
    try {
      const result = await api.queryPage(id, target);
      if (!disposed && resultId === id && serial === pageRequest) {
        output.value = result.text;
        page.value = result.page;
        pages.value = result.pages;
      }
    } catch (error) {
      if (!disposed && resultId === id && serial === pageRequest)
        output.value = errorText(error);
    } finally {
      if (!disposed && resultId === id && serial === pageRequest)
        pageLoading.value = false;
    }
  }
  const pending = ref(new Set<string>());
  const busy = computed(() => pending.value.has(deviceId.value));
  let generation = 0;
  let disposed = false;
  watch(
    [deviceId, () => catalogKey?.value || ""],
    async ([id]) => {
      const current = ++generation;
      releaseResult();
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
    releaseResult();
    disposed = true;
    ++generation;
  });

  async function run(command: string) {
    const id = deviceId.value;
    if (!id || busy.value || !commands.value.includes(command)) return;
    const current = generation;
    releaseResult();
    pending.value.add(id);
    output.value = "";
    lifecycle.started(id);
    try {
      const result = await api.runQuery(id, command);
      if (!disposed && current === generation) {
        resultId = result.id;
        output.value = result.content.text;
        page.value = result.content.page;
        pages.value = result.content.pages;
      } else void api.releaseQuery(result.id).catch(() => {});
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
  return {
    commands,
    output,
    loading,
    busy,
    run,
    page,
    pages,
    pageLoading,
    loadPage,
  };
}
