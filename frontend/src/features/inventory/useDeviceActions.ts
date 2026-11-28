import { ref, shallowRef, type Ref } from "vue";
import { api } from "../../shared/api";
import {
  blankCredentials,
  type Device,
  type SessionInfo,
  type SnapshotView,
} from "../../shared/types";
import { ensureDemoDevices } from "./demo";
import {
  deviceEnvironment,
  type Environment,
} from "../workspace/useEnvironment";
type Workspace = {
  device: Readonly<Ref<Device | undefined>>;
  sessions: Readonly<Ref<SessionInfo[]>>;
  selectionGuard: () => () => boolean;
  refreshDevices: () => Promise<void>;
  refreshDevice: (id: string) => Promise<Device | null | undefined>;
  refreshSessions: () => Promise<void>;
  acceptDevice: (device: Device) => void;
  forgetDevice: (id: string) => void;
  acceptSnapshot: (snapshot: SnapshotView) => void;
  history: (id?: string) => Promise<void>;
};
type UI = {
  action: <T>(fn: () => Promise<T>, scope?: string) => Promise<T | undefined>;
  message: Ref<string>;
  environment: Ref<Environment>;
  enter: (target: Environment) => string;
  select: (id: string) => Promise<void>;
};

export function useDeviceActions(workspace: Workspace, ui: UI) {
  const showDevice = ref(false);
  const editing = shallowRef<Device>();
  const defaultKind = ref<"ssh" | "sim">("ssh");
  function addDevice(real = ui.environment.value !== "sim") {
    editing.value = undefined;
    defaultKind.value = real ? "ssh" : "sim";
    showDevice.value = true;
  }
  async function saved(device: Device) {
    showDevice.value = false;
    editing.value = undefined;
    workspace.acceptDevice(device);
    await ui.action(async () => {
      ui.enter(deviceEnvironment(device));
      await ui.select(device.id);
    }, device.id);
  }
  async function remove() {
    const device = workspace.device.value;
    if (!device) return;
    const current = workspace.selectionGuard();
    await ui.action(async () => {
      try {
        await api.deleteDevice(device.id);
      } catch (failure) {
        // Only a successful nullable lookup confirms absence; read failures or
        // stale results must not remove an existing device from the UI.
        const remaining = await workspace.refreshDevice(device.id);
        if (remaining !== null) throw failure;
      }
      if (current()) await ui.select("");
      workspace.forgetDevice(device.id);
      if (!workspace.device.value)
        ui.message.value = "档案已删除；既有加密历史记录仍保留。";
    });
  }
  async function seed() {
    const current = workspace.selectionGuard();
    await ui.action(async () => {
      const first = await ensureDemoDevices();
      await workspace.refreshDevices();
      if (!current()) return;
      ui.enter("sim");
      const selection = ui.select(first.id);
      const stillSelected = workspace.selectionGuard();
      await selection;
      if (!stillSelected()) return;
      const existing = workspace.sessions.value.find(
        (s) => s.deviceId === first.id,
      );
      if (existing?.connected || (existing?.manualId && !existing.manualClosed))
        return;
      const result = await api.connect(
        first.id,
        first.endpoints[0]!.id,
        blankCredentials(),
      );
      if (stillSelected()) workspace.acceptSnapshot(result);
      await workspace.refreshSessions();
      if (!stillSelected()) return;
      await workspace.history();
      if (stillSelected())
        ui.message.value = "已载入两台模拟设备；所有操作仅发生在本机。";
    }, "");
  }
  return { showDevice, editing, defaultKind, addDevice, saved, remove, seed };
}
