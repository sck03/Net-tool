import { computed, ref, shallowRef, watch, type Ref } from "vue";
import { api } from "../../shared/api";
import type {
  Device,
  DeviceSummary,
  SessionInfo,
  SnapshotView,
  TerminalInfo,
} from "../../shared/types";
type Workspace = {
  selected: Ref<string>;
  summaryById: Readonly<Ref<Map<string, DeviceSummary>>>;
  device: Readonly<Ref<Device | undefined>>;
  sessions: Readonly<Ref<SessionInfo[]>>;
  session: Readonly<Ref<SessionInfo | undefined>>;
  selectionGuard: () => () => boolean;
  invalidate: (id: string) => void;
  acceptSnapshot: (snapshot: SnapshotView) => void;
  refreshSessions: () => Promise<void>;
  history: (id?: string) => Promise<void>;
};
type UI = {
  action: <T>(fn: () => Promise<T>) => Promise<T | undefined>;
  message: Ref<string>;
  tab: Ref<string>;
  platformOf: (device?: Pick<DeviceSummary, "platform" | "identity">) => string;
};

// Connection transitions own baseline invalidation and result isolation; the
// shell only chooses navigation and hosts the shared connection dialog.
export function useConnections(workspace: Workspace, ui: UI) {
  const showConnect = ref(false);
  const connectionDevice = shallowRef<Device>();
  watch(workspace.selected, () => {
    showConnect.value = false;
  });
  const manualConnect = ref(false);
  const manualActive = computed(
    () =>
      !!workspace.session.value?.manualId &&
      !workspace.session.value.manualClosed,
  );
  const manualSessions = computed(() =>
    workspace.sessions.value
      .filter((session) => session.manualId)
      .map((session) => ({
        info: {
          id: session.manualId!,
          deviceId: session.deviceId,
          endpointId: session.endpointId,
        },
        platform: ui.platformOf(
          workspace.summaryById.value.get(session.deviceId),
        ),
      })),
  );
  const activeEndpoint = computed(
    () =>
      workspace.device.value?.endpoints.find(
        (endpoint) => endpoint.id === workspace.session.value?.endpointId,
      ) || workspace.device.value?.endpoints[0],
  );

  function startConnection(manual = false) {
    if (!workspace.device.value) return;
    connectionDevice.value = workspace.device.value;
    manualConnect.value = manual;
    showConnect.value = true;
  }
  async function terminalConnected(info: TerminalInfo) {
    const current = workspace.selectionGuard();
    showConnect.value = false;
    workspace.invalidate(info.deviceId);
    await workspace.refreshSessions();
    if (current() && workspace.selected.value === info.deviceId) {
      ui.tab.value = "manual";
      ui.message.value =
        "已打开手工终端；命令直接发送到设备，关闭后请重新连接并采集。";
    }
  }
  async function terminalClosed() {
    const current = workspace.selectionGuard();
    await workspace.refreshSessions();
    if (current()) ui.message.value = "手工终端已关闭；请重新连接并采集配置。";
  }
  async function connectedResult(snapshot: SnapshotView) {
    await ui.action(async () => {
      const current = workspace.selectionGuard();
      showConnect.value = false;
      workspace.acceptSnapshot(snapshot);
      await workspace.refreshSessions();
      if (!current() || snapshot.deviceId !== workspace.selected.value) return;
      await workspace.history();
      if (current())
        ui.message.value = snapshot.complete
          ? "已连接，配置已加密备份。"
          : "已连接；部分采集信息不完整。";
    });
  }
  async function collect() {
    const id = workspace.selected.value;
    const current = workspace.selectionGuard();
    await ui.action(async () => {
      workspace.invalidate(id);
      const result = await api.collect(id);
      if (current()) workspace.acceptSnapshot(result);
      await workspace.refreshSessions();
      await workspace.history(id);
      if (current()) ui.message.value = "已重新采集并保存快照。";
    });
  }
  async function disconnect() {
    const id = workspace.selected.value;
    const current = workspace.selectionGuard();
    await ui.action(async () => {
      await api.disconnect(id);
      workspace.invalidate(id);
      await workspace.refreshSessions();
      if (current()) ui.message.value = "连接已断开。";
    });
  }
  return {
    showConnect,
    connectionDevice,
    manualConnect,
    manualActive,
    manualSessions,
    activeEndpoint,
    startConnection,
    terminalConnected,
    terminalClosed,
    terminalEnded: workspace.refreshSessions,
    connectedResult,
    collect,
    disconnect,
  };
}
