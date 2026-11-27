import { test, expect } from "@playwright/test";
import { createDevice } from "./helpers";
import type { Capability } from "../src/shared/types";

test("partial implementation allows previews while execution and unsupported fields stay disabled", async ({
  page,
}) => {
  const name = "UI-CAPABILITIES-" + Date.now();
  const device = await createDevice(page, name);
  await page.route("**/api/Sessions", async (route) => {
    const response = await route.fetch();
    const body = await response.json();
    for (const session of body.result) {
      if (session.deviceId === device.id)
        session.capabilities = session.capabilities.map((cap: Capability) => ({
          ...cap,
          enabled: cap.id.endsWith(".read"),
          implemented: cap.id !== "interface.admin_state",
        }));
    }
    await route.fulfill({ json: body });
  });
  await page.route("**/api/CreatePlan", async (route) => {
    const response = await route.fetch();
    const body = await response.json();
    body.result.executable = false;
    body.result.blockReason = "fixture: certification required";
    await route.fulfill({ json: body });
  });
  await page.reload();
  await page.locator(".device-nav button").filter({ hasText: name }).click();
  await page.getByRole("tab", { name: "接口", exact: true }).click();
  await page
    .getByRole("button", { name: "GigabitEthernet1/0/1", exact: true })
    .click();
  await expect(page.getByLabel("端口描述", { exact: true })).toBeEnabled();
  await expect(page.getByLabel("管理状态：启用")).toBeDisabled();
  await page.getByRole("tab", { name: "概览", exact: true }).click();
  await page.getByLabel("系统名称", { exact: true }).fill("PREVIEW-ONLY");
  await page.getByRole("button", { name: "生成变更计划", exact: true }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog).toContainText("certification required");
  await expect(
    dialog.getByLabel("配置验证通过后保存整个运行配置"),
  ).toBeDisabled();
  await dialog.getByLabel("我已核对目标、影响范围和顺序命令").check();
  await expect(
    dialog.getByRole("button", { name: "执行已审阅计划" }),
  ).toBeDisabled();
});
