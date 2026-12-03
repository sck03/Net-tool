import { test, expect } from "./fixtures";
import { mkdir } from "node:fs/promises";
import { join } from "node:path";
import { inventoryPage } from "./helpers";

test("SSH compatibility stays per endpoint and probe trust is invalidated on changes", async ({
  page,
}) => {
  let device = {
    id: "legacy-ui",
    name: "Legacy SSH UI",
    group: "UI",
    platform: "comware5",
    endpoints: [
      {
        id: "legacy-ep",
        kind: "ssh",
        host: "192.0.2.42",
        port: 22,
        fingerprint: "",
        legacySSH: false,
      },
    ],
    protectedInterfaces: [],
    createdAt: "",
  };
  await page.route("**/api/Devices", (route) =>
    route.fulfill({ json: { result: inventoryPage([device]) } }),
  );
  await page.route("**/api/Device", (route) =>
    route.fulfill({ json: { result: device } }),
  );
  await page.route("**/api/SaveDevice", async (route) => {
    device = route.request().postDataJSON()[0];
    await route.fulfill({ json: { result: device } });
  });
  const probeArgs: unknown[][] = [];
  let rejectProbe = false;
  await page.route("**/api/ProbeWithOptions", async (route) => {
    probeArgs.push(route.request().postDataJSON());
    await route.fulfill({
      json: rejectProbe
        ? { error: "指纹探测失败" }
        : { result: "SHA256:ui-only-candidate" },
    });
  });
  await page.goto("/");
  await page
    .getByRole("button", { name: "进入真实设备环境", exact: true })
    .click();
  await page.getByRole("button", { name: "编辑设备", exact: true }).click();
  let dialog = page.getByRole("dialog");
  const label = "旧设备 SSH 兼容（仅此端点）";
  await expect(dialog.getByLabel(label)).not.toBeChecked();
  await dialog.getByLabel(label).check();
  await dialog.getByRole("button", { name: "保存档案", exact: true }).click();
  expect(device.endpoints[0]!.legacySSH).toBe(true);
  await page.getByRole("button", { name: "连接设备", exact: true }).click();
  dialog = page.getByRole("dialog");
  await expect(dialog.getByLabel(label)).toBeChecked();
  await dialog.getByRole("button", { name: "读取指纹", exact: true }).click();
  await expect(
    dialog.getByText("SHA256:ui-only-candidate", { exact: true }),
  ).toBeVisible();
  expect(probeArgs[0]).toEqual(["192.0.2.42", 22, true]);
  await dialog.getByLabel("我已通过设备端或可信渠道核对该指纹").check();
  await dialog.getByLabel(label).uncheck();
  await expect(
    dialog.getByText("SHA256:ui-only-candidate", { exact: true }),
  ).toHaveCount(0);
  await expect(
    dialog.getByLabel("我已通过设备端或可信渠道核对该指纹"),
  ).toHaveCount(0);
  await dialog.getByRole("button", { name: "读取指纹", exact: true }).click();
  await expect(
    dialog.getByLabel("我已通过设备端或可信渠道核对该指纹"),
  ).not.toBeChecked();
  expect(probeArgs[1]).toEqual(["192.0.2.42", 22, false]);
  await dialog.getByLabel("我已通过设备端或可信渠道核对该指纹").check();
  rejectProbe = true;
  await dialog.getByRole("button", { name: "读取指纹", exact: true }).click();
  await expect(dialog.getByRole("alert")).toContainText("指纹探测失败");
  await expect(
    dialog.getByText("SHA256:ui-only-candidate", { exact: true }),
  ).toHaveCount(0);
  await expect(
    dialog.getByLabel("我已通过设备端或可信渠道核对该指纹"),
  ).toHaveCount(0);
  await dialog.getByLabel(label).check();
  const evidence = process.env.REVIEW_EVIDENCE_DIR || "test-results/evidence";
  await mkdir(evidence, { recursive: true });
  await page.screenshot({
    path: join(evidence, "ssh-compat.png"),
    fullPage: true,
  });

  // APIRequestContext bypasses the UI stubs: the real review API must not dial.
  const token = await (await page.request.get("/review-token")).text();
  const response = await page.request.post("/api/ProbeWithOptions", {
    headers: { "X-Review-Token": token },
    data: ["192.0.2.42", 22, true],
  });
  expect((await response.json()).error).toContain("不访问真实网络");
});
