import { api } from "../../shared/api";
import { blankEndpoint, type Device } from "../../shared/types";

// Reuse fixtures on repeated entry; never overwrite a user's edited device.
export async function ensureDemoDevices() {
  const devices = await api.devices();
  let first: Device | undefined;
  for (const [name, platform, protectedInterface] of [
    ["LAB-SW01", "comware5", "GigabitEthernet1/0/24"],
    ["LAB-R01", "comware7", ""],
  ] as const) {
    const device =
      devices.find(
        (item) =>
          item.name === name &&
          item.platform === platform &&
          item.endpoints.every((endpoint) => endpoint.kind === "sim"),
      ) ||
      (await api.saveDevice(
        {
          id: "",
          name,
          platform,
          group: "模拟实验室",
          endpoints: [blankEndpoint()],
          protectedInterfaces: protectedInterface ? [protectedInterface] : [],
          createdAt: "",
        },
        crypto.randomUUID().replaceAll("-", ""),
      ));
    first ||= device;
  }
  return first!;
}
