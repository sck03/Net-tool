import { computed, ref, type Ref } from "vue";
import type { Device, DeviceSummary } from "../../shared/types";

export type Environment = "all" | "real" | "sim";
export const deviceEnvironment = (
  device: Device | DeviceSummary,
): Environment =>
  (
    "simulated" in device
      ? device.simulated
      : device.endpoints[0]?.kind === "sim"
  )
    ? "sim"
    : "real";

// Navigation only: changing an environment never changes a device or connection.
export function useEnvironment(devices: Ref<DeviceSummary[]>) {
  const environment = ref<Environment>("all");
  const search = ref("");
  const remembered: Partial<Record<Environment, string>> = {};
  const members = computed(() =>
    devices.value.filter(
      (device) =>
        environment.value === "all" ||
        deviceEnvironment(device) === environment.value,
    ),
  );
  const filtered = computed(() =>
    members.value.filter((device) =>
      `${device.name} ${device.identity?.model || ""} ${device.group}`
        .toLowerCase()
        .includes(search.value.trim().toLowerCase()),
    ),
  );
  const counts = computed(() => ({
    real: devices.value.filter((device) => deviceEnvironment(device) === "real")
      .length,
    sim: devices.value.filter((device) => deviceEnvironment(device) === "sim")
      .length,
  }));
  function remember(id: string) {
    const device = devices.value.find((item) => item.id === id);
    if (device) remembered[deviceEnvironment(device)] = id;
  }
  function enter(target: Environment) {
    environment.value = target;
    search.value = "";
    return (
      members.value.find((item) => item.id === remembered[target])?.id ||
      members.value[0]?.id ||
      ""
    );
  }
  return { environment, search, members, filtered, counts, remember, enter };
}
