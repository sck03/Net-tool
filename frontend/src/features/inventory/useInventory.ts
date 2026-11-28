import { computed, onUnmounted, shallowRef } from "vue";
import { api } from "../../shared/api";
import type { Device } from "../../shared/types";

// Full reads merge mutations completed while they were in flight. Only the
// latest full read owns an overlay, so tombstones never accumulate at rest.
export function useInventory() {
  const devices = shallowRef<Device[]>([]);
  const deviceById = computed(
    () => new Map(devices.value.map((d) => [d.id, d])),
  );
  let refreshSerial = 0;
  let deviceSerial = 0;
  let disposed = false;
  let changes: Map<string, Device | null> | undefined;
  const requests = new Map<string, number>();

  function reconcileDevice(id: string, value: Device | null) {
    if (disposed) return;
    requests.delete(id);
    changes?.set(id, value);
    const next = new Map(deviceById.value);
    if (value) next.set(id, value);
    else next.delete(id);
    devices.value = [...next.values()];
  }
  const acceptDevice = (value: Device) => reconcileDevice(value.id, value);
  const forgetDevice = (id: string) => reconcileDevice(id, null);

  async function refreshDevices() {
    const serial = ++refreshSerial;
    const overlay = new Map<string, Device | null>();
    changes = overlay;
    // Earlier single-record reads cannot roll back this newer full read.
    requests.clear();
    try {
      const values = await api.devices();
      if (disposed || serial !== refreshSerial) return;
      const next = new Map(values.map((d) => [d.id, d]));
      for (const [id, value] of overlay) {
        if (value) next.set(id, value);
        else next.delete(id);
      }
      devices.value = [...next.values()];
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
    refreshDevices,
    refreshDevice,
    reconcileDevice,
    acceptDevice,
    forgetDevice,
  };
}
