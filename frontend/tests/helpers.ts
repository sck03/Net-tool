import { expect, type Page } from "@playwright/test";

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
) {
  await page.goto("/");
  const token = await (await page.request.get("/review-token")).text();
  const response = await page.request.post("/api/SaveDevice", {
    headers: { "X-Review-Token": token },
    data: [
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
    ],
  });
  expect(response.ok()).toBeTruthy();
  await page.reload();
  await page.getByRole("button", { name: new RegExp(name + " UI") }).click();
  await page.getByRole("button", { name: "连接设备", exact: true }).click();
  await page.getByRole("button", { name: "连接并读取", exact: true }).click();
  await expect(page.getByRole("heading", { name: "设备概况" })).toBeVisible();
  return (await response.json()).result;
}
