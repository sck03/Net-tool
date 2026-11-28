import { test, expect } from "./fixtures";
import { barrier, createDevice, endpoint } from "./helpers";

test.afterEach(async ({ page }) => {
  await page.unrouteAll({ behavior: "wait" });
});

test("collection completion restores the current baseline after A to B to A", async ({
  page,
}) => {
  const name = "UI-COLLECT-RETURN-" + Date.now();
  const device = await createDevice(page, name);
  const token = await (await page.request.get("/review-token")).text();
  await page.request.post("/api/SaveDevice", {
    headers: { "X-Review-Token": token },
    data: [
      {
        ...device,
        id: "",
        name: name + "-B",
        identity: undefined,
        endpoints: [endpoint],
      },
      crypto.randomUUID().replaceAll("-", ""),
    ],
  });
  await page.reload();
  const select = page.getByRole("button", { name: new RegExp(name + " UI") });
  await select.click();
  const entered = barrier(),
    release = barrier();
  let collecting = false;
  await page.route("**/api/Collect", async (route) => {
    const response = await route.fetch();
    collecting = true;
    entered.release();
    await release.promise;
    collecting = false;
    await route.fulfill({ response });
  });
  await page.route("**/api/Sessions", async (route) => {
    const response = await route.fetch();
    const body = await response.json();
    if (collecting)
      body.result = body.result.map((session: { deviceId: string }) =>
        session.deviceId === device.id
          ? { ...session, latestSnapshotId: "" }
          : session,
      );
    await route.fulfill({ json: body });
  });
  try {
    await page.getByRole("button", { name: "读取配置", exact: true }).click();
    await entered.promise;
    await page
      .getByRole("button", { name: new RegExp(name + "-B UI") })
      .click();
    await select.click();
    await expect(page.getByLabel("系统名称", { exact: true })).toHaveCount(0);
    release.release();
    await expect(page.getByLabel("系统名称", { exact: true })).toHaveValue(
      "LAB-SW01",
    );
    await expect(
      page.getByRole("button", { name: "生成变更计划", exact: true }),
    ).toBeEnabled();
  } finally {
    release.release();
  }
});

test("history observed completion runs synchronization exactly once before any status poll", async ({
  page,
}) => {
  const name = "UI-HISTORY-COMPLETE-" + Date.now();
  await createDevice(page, name);
  const token = await (await page.request.get("/review-token")).text();
  await page.clock.install({ time: new Date("2026-11-29T00:00:00Z") });
  await page.clock.pauseAt(new Date("2026-11-29T00:10:00Z"));
  await page.route("**/api/Execute", async (route) => {
    const response = await route.fetch();
    const body = await response.json();
    await expect
      .poll(async () => {
        const status = await page.request.post("/api/JobStatus", {
          headers: { "X-Review-Token": token },
          data: [body.result.id],
        });
        return (await status.json()).result.finishedAt;
      })
      .not.toBe("");
    body.result.finishedAt = "";
    body.result.status = "applying";
    await route.fulfill({ json: body });
  });
  await page.getByLabel("系统名称", { exact: true }).fill("HISTORY-COMPLETE");
  await page.getByRole("button", { name: "生成变更计划", exact: true }).click();
  await page.getByLabel("我已核对目标、影响范围和顺序命令").check();
  await page.getByRole("button", { name: "执行已审阅计划" }).click();
  await page.getByRole("button", { name: new RegExp(name + " UI") }).click();
  await page.getByRole("tab", { name: "历史", exact: true }).click();
  await expect(
    page.getByText("已生效 · 未保存", { exact: true }),
  ).toBeVisible();
  await page.waitForLoadState("networkidle");
  let refreshes = 0;
  page.on("request", (request) => {
    if (request.url().endsWith("/api/Sessions")) refreshes++;
  });
  await page.clock.runFor(1300);
  await expect.poll(() => refreshes).toBe(1);
  await page.waitForLoadState("networkidle");
  await page.clock.runFor(2600);
  expect(refreshes).toBe(1);
  await page.getByRole("tab", { name: "概览", exact: true }).click();
  await expect(page.getByLabel("系统名称", { exact: true })).toHaveValue(
    "HISTORY-COMPLETE",
  );
});

test("terminal reload reattaches with the acknowledged cursor and next input sequence", async ({
  page,
}) => {
  const name = "UI-TERMINAL-RELOAD-" + Date.now();
  await createDevice(page, name);
  const writes: { epoch: number; sequence: number }[] = [];
  page.on("request", (request) => {
    if (request.url().endsWith("/api/WriteTerminal")) {
      const args = request.postDataJSON();
      writes.push({ epoch: args[1], sequence: args[2] });
    }
  });
  await page.getByRole("tab", { name: "手工终端", exact: true }).click();
  await page.getByRole("button", { name: "打开手工终端", exact: true }).click();
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "打开手工终端", exact: true })
    .click();
  const terminal = page.locator(".manual-terminal:visible");
  await expect(terminal.locator(".xterm-screen")).toContainText("SIM terminal");
  await terminal.locator(".xterm-helper-textarea").focus();
  await page.keyboard.type("display version");
  await page.keyboard.press("Enter");
  await expect(terminal.locator(".xterm-screen")).toContainText("Comware");
  const last = writes.at(-1)!;
  await page.reload();
  await page.getByRole("button", { name: new RegExp(name + " UI") }).click();
  await page.getByRole("tab", { name: "手工终端", exact: true }).click();
  await expect(
    terminal.getByRole("button", { name: "Ctrl+C", exact: true }),
  ).toBeEnabled();
  await terminal.locator(".xterm-helper-textarea").focus();
  await page.keyboard.type("display version");
  await page.keyboard.press("Enter");
  await expect(terminal.locator(".xterm-screen")).toContainText("Comware");
  const resumed = writes.find((write) => write.epoch > last.epoch);
  expect(resumed?.sequence).toBe(last.sequence + 1);
  await expect(page.getByText(/游标无效|序号不连续/)).toHaveCount(0);
  await terminal
    .getByRole("button", { name: "关闭手工终端", exact: true })
    .click();
});

test("large configuration pages remain bounded and return every character", async ({
  page,
}) => {
  await createDevice(page, "UI-CONFIG-PAGES-" + Date.now());
  const text =
    "config-start\n" +
    " interface fixture configuration\n".repeat(5000) +
    "config-end";
  await page.route("**/api/SnapshotSource", (route) => {
    const [, , number] = route.request().postDataJSON();
    return route.fulfill({
      json: {
        result: {
          text: text.slice((number - 1) * 65536, number * 65536),
          page: number,
          pages: Math.ceil(text.length / 65536),
          totalBytes: text.length,
        },
      },
    });
  });
  await page.getByRole("tab", { name: "配置原文", exact: true }).click();
  const output = page.locator(".config-output");
  await expect(output).toContainText("config-start");
  let collected = "";
  while (true) {
    const part = await output.textContent();
    expect(part!.length).toBeLessThanOrEqual(65536);
    collected += part;
    const next = page.getByRole("button", { name: "下一页", exact: true });
    if (await next.isDisabled()) break;
    const loaded = page.waitForResponse("**/api/SnapshotSource");
    await next.click();
    await loaded;
    await expect(output).toBeVisible();
  }
  expect(collected).toBe(text);
  await page.getByLabel("配置来源").selectOption("startup");
  await expect(output).toContainText("config-start");
  await expect(
    page.getByRole("button", { name: "上一页", exact: true }),
  ).toBeDisabled();
});

test("maintenance preview is read-only and device selection does not reload inventory", async ({
  page,
}) => {
  const name = "UI-MAINTENANCE-PREVIEW-" + Date.now();
  await createDevice(page, name);
  await page.waitForLoadState("networkidle");
  let inventoryReads = 0,
    maintenanceWrites = 0;
  page.on("request", (request) => {
    if (request.url().endsWith("/api/Devices")) inventoryReads++;
    if (request.url().endsWith("/api/MaintainStorage")) maintenanceWrites++;
  });
  await page.getByRole("button", { name: new RegExp(name + " UI") }).click();
  await expect(page.getByLabel("系统名称", { exact: true })).toHaveValue(
    "LAB-SW01",
  );
  expect(inventoryReads).toBe(0);
  await page.getByRole("button", { name: "数据与帮助", exact: true }).click();
  await page
    .getByRole("button", { name: "预览可清理记录", exact: true })
    .click();
  await expect(page.getByText(/可清理 0 条记录/)).toBeVisible();
  expect(maintenanceWrites).toBe(0);
});
