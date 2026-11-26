import { test, expect } from "@playwright/test";
import { createDevice } from "./helpers";

test("failed write stays read-only after reloading the workspace until collection", async ({
  page,
}) => {
  const name = "UI-FAILED-BASELINE-" + Date.now();
  const device = await createDevice(page, name);
  const token = await (await page.request.get("/review-token")).text();
  const fault = await page.request.post("/api/SimulationFault", {
    headers: { "X-Review-Token": token },
    data: [device.id, "command"],
  });
  expect(fault.ok()).toBeTruthy();
  await page.getByLabel("系统名称", { exact: true }).fill("FAILED-WRITE");
  await page.getByRole("button", { name: "生成变更计划", exact: true }).click();
  await page.getByLabel("我已核对目标、影响范围和顺序命令").check();
  await page.getByRole("button", { name: "执行已审阅计划" }).click();
  await expect(page.getByText("操作中断", { exact: true })).toBeVisible();
  // Discard frontend invalidation flags: the backend must preserve this rule.
  await page.reload();
  await page.locator(".device-nav button").filter({ hasText: name }).click();
  await expect(
    page.getByRole("heading", { name: "请重新读取配置现状" }),
  ).toBeVisible();
  await page.getByRole("button", { name: "重新读取配置", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "生成变更计划", exact: true }),
  ).toBeEnabled();
});
