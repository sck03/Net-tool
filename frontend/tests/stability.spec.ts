import { test, expect } from "@playwright/test";
import { createDevice } from "./helpers";

test.afterEach(async ({ page }) => {
  await page.unrouteAll({ behavior: "wait" });
});

test("lost terminal attachment response can close without replaying input", async ({
  page,
}) => {
  const device = await createDevice(page, "UI-ATTACH-RECOVERY-" + Date.now());
  let lost = false;
  const attachments: unknown[][] = [];
  const closes: number[] = [];
  let writes = 0;
  page.on("request", (request) => {
    if (request.url().endsWith("/api/WriteTerminal")) writes++;
    if (request.url().endsWith("/api/CloseTerminal"))
      closes.push(request.postDataJSON()[1]);
  });
  await page.route("**/api/AttachTerminal", async (route) => {
    attachments.push(route.request().postDataJSON());
    const response = await route.fetch();
    if (!lost) {
      lost = true;
      await route.fulfill({ status: 500, json: { error: "挂接响应丢失" } });
    } else await route.fulfill({ response });
  });
  await page.getByRole("tab", { name: "手工终端", exact: true }).click();
  await page.getByRole("button", { name: "打开手工终端", exact: true }).click();
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "打开手工终端", exact: true })
    .click();
  await expect(page.locator(".manual-terminal [role=alert]")).toContainText(
    "挂接响应丢失",
  );
  await page.getByRole("button", { name: "关闭手工终端", exact: true }).click();
  await expect(page.locator(".manual-terminal")).toHaveCount(0);
  expect(attachments).toHaveLength(2);
  expect(attachments[1]).toEqual([
    attachments[0]![0],
    attachments[0]![1],
    true,
  ]);
  expect(closes).toHaveLength(1);
  expect(closes[0]).toBeGreaterThan(0);
  expect(writes).toBe(0);
  const token = await (await page.request.get("/review-token")).text();
  const response = await page.request.post("/api/Sessions", {
    headers: { "X-Review-Token": token },
    data: [],
  });
  expect(
    (await response.json()).result.some(
      (s: { deviceId: string; manualId?: string }) =>
        s.deviceId === device.id && s.manualId,
    ),
  ).toBe(false);
});

for (const description of [
  "Uplink to Bob's switch",
  "设备原有描述".repeat(20),
]) {
  test(
    "unchanged observed description allows independent interface edit: " +
      description.slice(0, 24),
    async ({ page }) => {
      await page.route("**/api/Connect", async (route) => {
        const response = await route.fetch();
        const payload = await response.json();
        payload.result.state.interfaces["GigabitEthernet1/0/1"].description =
          description;
        await route.fulfill({ json: payload });
      });
      await createDevice(page, "UI-OBSERVED-DESCRIPTION-" + Date.now());
      await page.getByRole("tab", { name: "接口", exact: true }).click();
      await page
        .getByRole("button", { name: "GigabitEthernet1/0/1", exact: true })
        .click();
      await expect(page.getByLabel("端口描述", { exact: true })).toHaveValue(
        description,
      );
      await page.getByLabel("管理状态：启用").uncheck();
      const planned = page.waitForRequest("**/api/CreatePlan");
      await page
        .getByRole("button", { name: "预览接口变更", exact: true })
        .click();
      const request = await planned;
      expect(request.postDataJSON()[2].interfaces).toEqual([
        { name: "GigabitEthernet1/0/1", enabled: false },
      ]);
      await expect(page.getByText("shutdown", { exact: true })).toBeVisible();
    },
  );
}

test("early command failure displays requested save as not attempted", async ({
  page,
}) => {
  const device = await createDevice(page, "UI-SAVE-STATE-" + Date.now());
  await page.getByLabel("系统名称", { exact: true }).fill("FAIL-BEFORE-SAVE");
  await page.getByRole("button", { name: "生成变更计划", exact: true }).click();
  await page.getByLabel("配置验证通过后保存整个运行配置").check();
  await page.getByLabel("我已核对目标、影响范围和顺序命令").check();
  const token = await (await page.request.get("/review-token")).text();
  const fault = await page.request.post("/api/SimulationFault", {
    headers: { "X-Review-Token": token },
    data: [device.id, "command"],
  });
  expect(fault.ok()).toBeTruthy();
  await page.getByRole("button", { name: "执行已审阅计划" }).click();
  await expect(page.getByText("操作中断", { exact: true })).toBeVisible();
  await expect(page.locator(".job-states").first()).toContainText(
    "已请求 · 尚未执行",
  );
});
