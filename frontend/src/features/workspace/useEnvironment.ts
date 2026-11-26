import { computed, ref, type Ref } from "vue";
import type { Device } from "../../shared/types";

export type Environment = "all" | "real" | "sim";
export const deviceEnvironment = (device: Device): Environment =>
  device.endpoints.every((endpoint) => endpoint.kind === "sim")
    ? "sim"
    : "real";

// Navigation only: changing an environment never changes a device or connection.
export function useEnvironment(devices: Ref<Device[]>) {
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
