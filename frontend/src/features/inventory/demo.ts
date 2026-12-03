import { api } from "../../shared/api";
import { blankEndpoint, type Device } from "../../shared/types";

// Reuse fixtures on repeated entry; never overwrite a user's edited device.
export async function ensureDemoDevices() {
  const devices = [];
  let cursor = "";
  do {
    const page = await api.devices(cursor);
    devices.push(...page.items);
    cursor = page.next;
  } while (cursor);
  let first: Device | undefined;
  for (const [name, platform, protectedInterface] of [
    ["LAB-SW01", "comware5", "GigabitEthernet1/0/24"],
    ["LAB-R01", "comware7", ""],
  ] as const) {
    const existing = devices.find(
      (item) =>
        item.name === name && item.platform === platform && item.simulated,
    );
    const device =
      (existing && (await api.device(existing.id))) ||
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
