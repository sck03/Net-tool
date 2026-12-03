import { test, expect } from "./fixtures";
import { barrier, createDevice, endpoint, inventoryPage } from "./helpers";

test.afterEach(async ({ page }) => {
  await page.unrouteAll({ behavior: "wait" });
});

test("simulated inventory has one endpoint and large navigation stays bounded", async ({
  page,
}) => {
  const devices = Array.from({ length: 125 }, (_, i) => ({
    id: `paged-${i}`,
    name: `Device-${i}`,
    group: "UI",
    platform: "comware5",
    endpoints: [{ ...endpoint, id: `ep-${i}` }],
    protectedInterfaces: [],
    createdAt: "",
  }));
  let reads = 0;
  await page.route("**/api/Devices", (route) => {
    reads++;
    const offset = route.request().postDataJSON()[0] ? 100 : 0;
    return route.fulfill({
      json: {
        result: inventoryPage(
          devices.slice(offset, offset + 100),
          offset ? "" : "page-two",
        ),
      },
    });
  });
  const details = barrier();
  const delayed = new Set(devices.slice(1, 17).map((d) => d.id));
  let delayedReads = 0;
  let receivedDetails = 0;
  page.on("response", (response) => {
    if (
      response.url().endsWith("/api/Device") &&
      delayed.has(response.request().postDataJSON()[0])
    )
      receivedDetails++;
  });
  await page.route("**/api/Device", async (route) => {
    if (delayed.has(route.request().postDataJSON()[0])) {
      delayedReads++;
      await details.promise;
    }
    return route.fulfill({
      json: {
        result:
          devices.find((d) => d.id === route.request().postDataJSON()[0]) ??
          null,
      },
    });
  });
  await page.route("**/api/Sessions", (route) =>
    route.fulfill({ json: { result: [] } }),
  );
  await page.goto("/");
  await page
    .getByRole("button", { name: "进入模拟实验室", exact: true })
    .click();
  await expect(page.locator(".device-nav button")).toHaveCount(50);
  expect(reads).toBe(2);
  // Older selections may finish after the current one. Filling the bounded
  // cache must not evict the details currently displayed by the workspace.
  try {
    for (let i = 1; i <= 16; i++)
      await page.locator(".device-nav button").nth(i).click();
    await expect.poll(() => delayedReads).toBe(16);
    await page.locator(".device-nav button").nth(17).click();
    await expect(
      page.getByRole("heading", { name: /^Device-17 / }),
    ).toBeVisible();
  } finally {
    details.release();
  }
  await expect.poll(() => receivedDetails).toBe(16);
  await page.evaluate(
    () =>
      new Promise<void>((resolve) => requestAnimationFrame(() => resolve())),
  );
  await expect(
    page.getByRole("heading", { name: /^Device-17 / }),
  ).toBeVisible();
  const pager = page.getByRole("navigation", { name: "设备分页" });
  await pager.getByRole("button", { name: "下一页" }).click();
  await expect(page.locator(".device-nav button").first()).toContainText(
    "Device-50",
  );
  await page.getByLabel("搜索设备").fill("Device-124");
  await expect(page.locator(".device-nav button")).toHaveCount(1);
  await page.getByRole("button", { name: "添加设备", exact: true }).click();
  await expect(
    page.getByRole("dialog").getByRole("button", { name: "添加端点" }),
  ).toHaveCount(0);
  await expect(page.getByRole("dialog").getByLabel("连接方式")).toHaveCount(1);
});

test("invalid next hops are rejected before submitting a plan", async ({
  page,
}) => {
  await createDevice(page, "UI-IPV4-" + Date.now(), "comware7");
  await page.getByRole("tab", { name: "路由", exact: true }).click();
  let submitted = 0;
  page.on("request", (request) => {
    if (request.url().endsWith("/api/CreatePlan")) submitted++;
  });
  await page.getByLabel("目的网络 / 前缀").fill("198.51.100.0/24");
  for (const host of ["255.255.255.255", "127.0.0.1", "240.0.0.1"]) {
    await page.getByLabel("下一跳 IPv4").fill(host);
    await page
      .getByRole("button", { name: "生成变更计划", exact: true })
      .click();
    await expect(page.getByRole("alert")).toContainText("有效 IPv4 单播地址");
  }
  expect(submitted).toBe(0);
  await page.getByLabel("下一跳 IPv4").fill("192.0.2.254");
  await page.getByRole("button", { name: "生成变更计划", exact: true }).click();
  await expect(page.getByRole("dialog")).toContainText("198.51.100.0");
});

test("global history follows active jobs and their events through the shared tracker", async ({
  page,
}) => {
  await page.goto("/");
  const job = {
    id: "global-active",
    deviceId: "removed-device",
    planId: "history-plan",
    kind: "change",
    status: "applying",
    applied: "unknown",
    persisted: "not_requested",
    verified: "not_run",
    at: new Date().toISOString(),
    finishedAt: "",
    eventCount: 0,
  };
  let polls = 0;
  let finished = false;
  await page.route("**/api/Jobs", (route) =>
    route.fulfill({ json: { result: { items: [job], next: "" } } }),
  );
  await page.route("**/api/JobStatus", (route) => {
    polls++;
    return route.fulfill({
      json: {
        result: finished
          ? {
              ...job,
              status: "applied_unsaved",
              applied: "applied",
              verified: "configuration_passed",
              finishedAt: new Date().toISOString(),
              eventCount: 1,
            }
          : job,
      },
    });
  });
  await page.route("**/api/JobEvents", (route) =>
    route.fulfill({
      json: {
        result: {
          items: finished
            ? [
                {
                  sequence: 1,
                  at: new Date().toISOString(),
                  message: "global completion event",
                },
              ]
            : [],
          next: 1,
          total: 1,
        },
      },
    }),
  );
  await page.getByRole("button", { name: "全部历史", exact: true }).click();
  await expect(page.getByRole("heading", { name: "全部历史" })).toBeVisible();
  await expect.poll(() => polls).toBeGreaterThan(0);
  finished = true;
  await expect(
    page.getByText("已生效 · 未保存", { exact: true }),
  ).toBeVisible();
  await page.locator(".job-summary").click();
  await expect(
    page.getByText("global completion event", { exact: true }),
  ).toBeVisible();
  await page.getByRole("button", { name: "刷新", exact: true }).click();
  await expect(
    page.getByText("已生效 · 未保存", { exact: true }),
  ).toBeVisible();
});
