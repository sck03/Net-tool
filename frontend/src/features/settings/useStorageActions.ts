import { onUnmounted, shallowReactive } from "vue";
import { api, errorText } from "../../shared/api";
import type { MaintenancePreview, StorageStats } from "../../shared/types";
import { utf8Length } from "../../shared/validation";

export const mib = (bytes: number) => (bytes / 1048576).toFixed(2) + " MiB";

// Owned by App, not the settings page: navigation must not lose completion,
// unlock a second mutation, or discard the reconciliation of a lost reply.
export function useStorageActions(
  synchronize: () => Promise<void>,
  desktop: () => boolean,
) {
  const state = shallowReactive({
    busy: false,
    operation: "",
    message: "",
    revision: 0,
    stats: undefined as StorageStats | undefined,
    preview: undefined as MaintenancePreview | undefined,
  });
  let statsRequest = 0;
  let statsFlight: Promise<void> | undefined;
  let statsAt = 0;
  let disposed = false;
  onUnmounted(() => {
    disposed = true;
    ++statsRequest;
  });

  async function refreshStats(force = false): Promise<void> {
    if (disposed) return;
    if (force) {
      ++statsRequest;
      statsAt = 0;
      state.stats = undefined;
    }
    if (statsFlight) return statsFlight;
    if (state.stats && Date.now() - statsAt < 30_000) return;
    statsFlight = (async () => {
      try {
        while (!disposed) {
          const request = statsRequest;
          try {
            const value = await api.storageStats();
            if (!disposed && request === statsRequest) {
              state.stats = value;
              statsAt = Date.now();
            }
          } catch (error) {
            if (!disposed && request === statsRequest)
              state.message += ` 统计刷新失败：${errorText(error)}`;
          }
          // A completed mutation invalidates even a request already in flight.
          if (request === statsRequest) return;
        }
      } finally {
        // Release before resolving: a queued invalidation must start a new read.
        statsFlight = undefined;
      }
    })();
    return statsFlight;
  }
  async function perform(
    label: string,
    operation: () => Promise<void>,
    reconcile = false,
  ) {
    if (state.busy || disposed) return;
    state.busy = true;
    state.operation = label;
    state.message = "";
    try {
      await operation();
    } catch (error) {
      state.message = errorText(error);
    } finally {
      if (reconcile && !disposed) {
        // A transport error can follow a committed import/cleanup. Read back;
        // never repeat the mutation in an attempt to recover its response.
        const results = await Promise.allSettled([
          synchronize(),
          refreshStats(true),
        ]);
        if (results[0].status === "rejected")
          state.message += ` 工作区同步失败：${errorText(results[0].reason)}`;
        if (!disposed) ++state.revision;
      }
      state.busy = false;
    }
  }
  function previewCleanup() {
    return perform("预览数据整理", async () => {
      state.preview = undefined;
      state.preview = await api.previewMaintenance();
    });
  }
  function maintain() {
    return perform(
      "整理本地数据",
      async () => {
        state.preview = undefined;
        const result = await api.maintainStorage();
        const count = Object.values(result.deleted).reduce((a, b) => a + b, 0);
        state.message = `已清理 ${count} 条过期或无引用记录，数据库页占用 ${mib(result.before.databaseBytes)} → ${mib(result.after.databaseBytes)}。`;
      },
      true,
    );
  }
  function archive(password: string, importing = false) {
    if (state.busy) return;
    if (!desktop()) {
      state.message = "加密恢复包的文件选择仅在 Windows 桌面版提供。";
      return;
    }
    const length = utf8Length(password);
    if (length > 1024 || length < (importing ? 1 : 12)) {
      state.message = importing
        ? "请输入恢复包口令（最多 1024 字节）。"
        : "恢复包口令须为 12–1024 字节。";
      return;
    }
    return perform(
      importing ? "导入恢复包" : "导出恢复包",
      async () => {
        if (importing) state.preview = undefined;
        state.message = importing
          ? await api.importBackup(password)
          : await api.exportBackup(password);
      },
      importing,
    );
  }
  return { state, refreshStats, previewCleanup, maintain, archive };
}
export type StorageActions = ReturnType<typeof useStorageActions>;
