import { computed, onUnmounted, shallowRef, type Ref } from "vue";
import { api } from "../../shared/api";
import type { Device, DeviceSummary } from "../../shared/types";

export const summarizeDevice = (device: Device): DeviceSummary => ({
  id: device.id,
  name: device.name,
  group: device.group,
  platform: device.platform,
  identity: device.identity,
  simulated: device.endpoints[0]?.kind === "sim",
});

// Full reads merge mutations completed while they were in flight. Only the
// latest full read owns an overlay, so tombstones never accumulate at rest.
export function useInventory(selected: Readonly<Ref<string>>) {
  const devices = shallowRef<DeviceSummary[]>([]);
  const summaryById = computed(
    () => new Map(devices.value.map((d) => [d.id, d])),
  );
  // Keep details bounded independently of the searchable inventory summaries.
  const deviceById = shallowRef(new Map<string, Device>());
  let refreshSerial = 0;
  let deviceSerial = 0;
  let disposed = false;
  let changes: Map<string, DeviceSummary | null> | undefined;
  const requests = new Map<string, number>();

  function reconcileDevice(id: string, value: Device | null) {
    if (disposed) return;
    requests.delete(id);
    const summary = value ? summarizeDevice(value) : null;
    changes?.set(id, summary);
    const next = new Map(summaryById.value);
    if (summary) next.set(id, summary);
    else next.delete(id);
    devices.value = [...next.values()];
    const details = new Map(deviceById.value);
    details.delete(id);
    if (value) details.set(id, value);
    for (const cached of details.keys()) {
      if (details.size <= 16) break;
      if (cached !== selected.value) details.delete(cached);
    }
    deviceById.value = details;
  }
  const acceptDevice = (value: Device) => reconcileDevice(value.id, value);
  const forgetDevice = (id: string) => reconcileDevice(id, null);

  async function refreshDevices() {
    const serial = ++refreshSerial;
    const overlay = new Map<string, DeviceSummary | null>();
    changes = overlay;
    // Earlier single-record reads cannot roll back this newer full read.
    requests.clear();
    try {
      const next = new Map<string, DeviceSummary>();
      const cursors = new Set<string>();
      let cursor = "";
      do {
        const page = await api.devices(cursor);
        if (disposed || serial !== refreshSerial) return;
        for (const summary of page.items) next.set(summary.id, summary);
        cursor = page.next;
        if (cursor && cursors.has(cursor))
          throw new Error("设备列表游标重复，请重新读取");
        cursors.add(cursor);
      } while (cursor);
      for (const [id, value] of overlay) {
        if (value) next.set(id, value);
        else next.delete(id);
      }
      devices.value = [...next.values()];
      // Import or a full refresh may replace endpoint details under the same ID.
      deviceById.value = new Map(
        [...deviceById.value].filter(([id]) => overlay.has(id) && next.has(id)),
      );
    } catch (error) {
      if (!disposed && serial === refreshSerial) throw error;
    } finally {
      if (changes === overlay) changes = undefined;
    }
  }
  async function refreshDevice(id: string) {
    const serial = ++deviceSerial;
    requests.set(id, serial);
    try {
      const value = await api.device(id);
      if (disposed || requests.get(id) !== serial) return undefined;
      reconcileDevice(id, value);
      return value;
    } finally {
      if (requests.get(id) === serial) requests.delete(id);
    }
  }
  onUnmounted(() => {
    disposed = true;
    changes = undefined;
    requests.clear();
  });
  return {
    devices,
    deviceById,
    summaryById,
    refreshDevices,
    refreshDevice,
    reconcileDevice,
    acceptDevice,
    forgetDevice,
  };
}
