import { test, expect } from "./fixtures";
import { createDevice } from "./helpers";

test("incomplete current snapshots keep history readable and disable all planning", async ({
  page,
}) => {
  await createDevice(page, "UI-INCOMPLETE-" + Date.now());
  await page.route("**/api/Collect", async (route) => {
    const response = await route.fetch();
    const payload = await response.json();
    payload.result.complete = false;
    payload.result.problems = ["fixture: incomplete source"];
    await route.fulfill({ json: payload });
  });
  await page.getByRole("button", { name: "读取配置", exact: true }).click();
  await expect(page.getByLabel("系统名称", { exact: true })).toBeDisabled();
  await expect(
    page.getByRole("button", { name: "生成变更计划", exact: true }),
  ).toBeDisabled();
  await page.getByRole("tab", { name: "接口", exact: true }).click();
  await page
    .getByRole("button", { name: "GigabitEthernet1/0/1", exact: true })
    .click();
  await expect(page.getByLabel("端口描述", { exact: true })).toBeDisabled();
  await page.getByRole("tab", { name: "重新开局", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "预览新开局计划" }),
  ).toBeDisabled();
  await expect(
    page.getByRole("button", { name: "生成清空与重启计划" }),
  ).toBeDisabled();
  await page.unroute("**/api/Collect");
  await page.getByRole("button", { name: "读取配置", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "预览新开局计划" }),
  ).toBeEnabled();
});

test("interface and bootstrap editors consume backend IPv4 constraints", async ({
  page,
}) => {
  await createDevice(page, "UI-PREFIX-" + Date.now(), "comware7");
  let planRequests = 0;
  page.on("request", (request) => {
    if (request.url().endsWith("/api/CreatePlan")) planRequests++;
  });
  await page.getByRole("tab", { name: "接口", exact: true }).click();
  await page
    .getByRole("button", { name: "GigabitEthernet0/0", exact: true })
    .click();
  await page
    .getByLabel("IPv4 地址 / 前缀", { exact: true })
    .fill("192.0.2.10/32");
  await page.getByRole("button", { name: "预览接口变更" }).click();
  await expect(page.locator(".error-box")).toContainText("/1–/31");
  expect(planRequests).toBe(0);
  await page.getByRole("tab", { name: "重新开局", exact: true }).click();
  await page
    .getByRole("combobox", { name: "管理接口", exact: true })
    .selectOption("GigabitEthernet0/0");
  await page
    .getByLabel("管理 IPv4 / 前缀", { exact: true })
    .fill("192.0.2.10/32");
  await page.getByRole("button", { name: "预览新开局计划" }).click();
  await expect(page.locator(".error-box")).toContainText("/1–/31");
  expect(planRequests).toBe(0);
  await page
    .getByLabel("管理 IPv4 / 前缀", { exact: true })
    .fill("192.0.2.10/31");
  await page.getByLabel("创建 SSH 管理账户并验证新会话").uncheck();
  await page.getByRole("button", { name: "预览新开局计划" }).click();
  await expect(page.getByRole("dialog")).toBeVisible();
  expect(planRequests).toBe(1);
});

test("reopening an ended terminal at capacity reaches backend admission", async ({
  page,
}) => {
  const device = await createDevice(page, "UI-ENDED-CAPACITY-" + Date.now());
  await page.route("**/api/Sessions", async (route) => {
    const response = await route.fetch();
    const payload = await response.json();
    const session = payload.result.find(
      (s: { deviceId: string }) => s.deviceId === device.id,
    );
    payload.result = Array.from({ length: 8 }, (_, index) => ({
      ...session,
      deviceId: index === 0 ? device.id : "other-" + index,
      connected: false,
      manualId: "ended-capacity-" + index,
      manualClosed: index === 0,
    }));
    await route.fulfill({ json: payload });
  });
  await page.route("**/api/AttachTerminal", (route) =>
    route.fulfill({ json: { error: "fixture transcript" } }),
  );
  let attempts = 0;
  await page.route("**/api/OpenTerminal", (route) => {
    attempts++;
    return route.fulfill({
      json: { error: "fixture backend admission reached" },
    });
  });
  await page.reload();
  await page.getByLabel("搜索设备").fill(device.name);
  await page
    .locator(".device-nav button")
    .filter({ hasText: device.name })
    .click();
  await page.getByRole("tab", { name: "手工终端", exact: true }).click();
  await page.getByRole("button", { name: "打开手工终端", exact: true }).click();
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "打开手工终端", exact: true })
    .click();
  await expect(page.getByRole("dialog")).toContainText(
    "fixture backend admission reached",
  );
  expect(attempts).toBe(1);
});

test("interface descriptions normalize trailing whitespace and still verify and save", async ({
  page,
}) => {
  await createDevice(page, "UI-DESCRIPTION-" + Date.now());
  for (const [input, expected] of [
    [" Office-01 \u3000", " Office-01"],
    ["   ", ""],
  ]) {
    await page.getByRole("tab", { name: "接口", exact: true }).click();
    await page
      .getByRole("button", { name: "GigabitEthernet1/0/1", exact: true })
      .click();
    await page.getByLabel("端口描述", { exact: true }).fill(input!);
    const requested = page.waitForRequest("**/api/CreatePlan");
    await page.getByRole("button", { name: "预览接口变更" }).click();
    expect((await requested).postDataJSON()[2].interfaces[0].description).toBe(
      expected,
    );
    await expect(page.getByRole("dialog")).toBeVisible();
    if (!expected)
      await expect(
        page.getByText("undo description", { exact: true }),
      ).toBeVisible();
    await page.getByLabel("配置验证通过后保存整个运行配置").check();
    await page.getByLabel("我已核对目标、影响范围和顺序命令").check();
    await page.getByRole("button", { name: "执行已审阅计划" }).click();
    await expect(page.locator(".job-summary").first()).toContainText(
      "已验证并保存",
    );
    await page.getByRole("tab", { name: "接口", exact: true }).click();
    await page
      .getByRole("button", { name: "GigabitEthernet1/0/1", exact: true })
      .click();
    await expect(page.getByLabel("端口描述", { exact: true })).toHaveValue(
      expected!,
    );
  }
});
