import { expect, type Page, type APIRequestContext } from "@playwright/test";

import type { BridgeContract, Device } from "../src/shared/generated-contract";

export function inventoryPage(
  devices: readonly (Pick<
    Device,
    "id" | "name" | "group" | "platform" | "identity"
  > & { endpoints: { kind: string }[] })[],
  next = "",
) {
  return {
    items: devices.map(
      ({ id, name, group, platform, identity, endpoints }) => ({
        id,
        name,
        group,
        platform,
        identity,
        simulated: endpoints[0]?.kind === "sim",
      }),
    ),
    next,
  };
}

export function reviewClient(request: APIRequestContext, token: string) {
  return <K extends keyof BridgeContract>(
    method: K,
    args: Parameters<BridgeContract[K]>,
  ) =>
    request.post("/api/" + method, {
      headers: { "X-Review-Token": token },
      data: args,
    });
}

export const endpoint = {
  id: "",
  kind: "sim",
  host: "",
  port: 22,
  fingerprint: "",
  serialPort: "COM1",
  baud: 9600,
  dataBits: 8,
  stopBits: 1,
  parity: "none",
  flowControl: "none",
  credentialRef: "",
};

export function barrier() {
  let release!: () => void;
  const promise = new Promise<void>((resolve) => {
    release = resolve;
  });
  return { promise, release };
}

export async function createDevice(
  page: Page,
  name: string,
  platform = "comware5",
): Promise<Device> {
  await page.goto("/");
  const token = await (await page.request.get("/review-token")).text();
  const response = await reviewClient(page.request, token)("SaveDevice", [
    {
      id: "",
      name,
      group: "UI 验证",
      platform,
      endpoints: [endpoint],
      protectedInterfaces: [],
      createdAt: "",
    },
    crypto.randomUUID().replaceAll("-", ""),
  ]);
  expect(response.ok()).toBeTruthy();
  await page.reload();
  await page.getByRole("button", { name: new RegExp(name + " UI") }).click();
  await page.getByRole("button", { name: "连接设备", exact: true }).click();
  await page.getByRole("button", { name: "连接并读取", exact: true }).click();
  await expect(page.getByRole("heading", { name: "设备概况" })).toBeVisible();
  return (await response.json()).result;
}
