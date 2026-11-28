import { test, expect } from "@playwright/test";
import { createDevice, barrier } from "./helpers";
import type { JobSummary, SessionInfo } from "../src/shared/types";

test("final-write recovery updates the UI without reexecuting the device job", async ({
  page,
}) => {
  const device = await createDevice(page, "UI-RESULT-" + Date.now());
  const token = await (await page.request.get("/review-token")).text();
  await page.clock.install({ time: new Date("2026-11-28T00:00:00Z") });
  await page.clock.pauseAt(new Date("2026-11-28T00:10:00Z"));
  let pending = true;
  let polls = 0;
  let historyReads = 0;
  let executions = 0;
  let replayPending = false;
  let oldResult: JobSummary;
  const mark = (job: JobSummary) =>
    pending
      ? {
          ...job,
          recordPending: true,
          error: "AUDIT_PENDING_FINAL_WRITE",
          recovery: "current result is volatile",
        }
      : job;
  await page.route("**/api/Execute", async (route) => {
    executions++;
    const body = await (await route.fetch()).json();
    let job = body.result;
    await expect
      .poll(async () => {
        const response = await page.request.post("/api/JobStatus", {
          headers: { "X-Review-Token": token },
          data: [job.id],
        });
        job = (await response.json()).result;
        return job.finishedAt;
      })
      .not.toBe("");
    oldResult = mark(job);
    await route.fulfill({ json: { result: oldResult } });
  });
  await page.route("**/api/Jobs", async (route) => {
    historyReads++;
    const body = await (await route.fetch()).json();
    body.result.items = replayPending
      ? [oldResult]
      : body.result.items.map(mark);
    await route.fulfill({ json: body });
  });
  await page.route("**/api/JobStatus", async (route) => {
    polls++;
    const body = await (await route.fetch()).json();
    body.result = mark(body.result);
    await route.fulfill({ json: body });
  });
  await page.getByLabel("系统名称", { exact: true }).fill("AUDIT-FINAL");
  await page.getByRole("button", { name: "生成变更计划", exact: true }).click();
  await page.getByLabel("我已核对目标、影响范围和顺序命令").check();
  await page.getByRole("button", { name: "执行已审阅计划" }).click();
  await page.getByRole("button", { name: /已生效 · 未保存/ }).click();
  await expect(
    page.getByText("AUDIT_PENDING_FINAL_WRITE", { exact: true }),
  ).toBeVisible();
  await page.clock.runFor(1500);
  await expect.poll(() => historyReads).toBeGreaterThan(0);
  await page.waitForLoadState("networkidle");
  const readsBeforeRecovery = historyReads;
  pending = false;
  await page.clock.runFor(35000);
  await page.waitForLoadState("networkidle");
  expect(polls).toBeGreaterThan(0);
  await expect
    .poll(async () => {
      await page.clock.runFor(6000);
      return historyReads;
    })
    .toBeGreaterThan(readsBeforeRecovery);
  expect(executions).toBe(1);
  await expect(
    page.getByText("AUDIT_PENDING_FINAL_WRITE", { exact: true }),
  ).toHaveCount(0);
  replayPending = true;
  const lateHistory = page.waitForResponse("**/api/Jobs");
  await page
    .getByRole("button", { name: new RegExp(device.name + " UI") })
    .click();
  await lateHistory;
  await page.getByRole("tab", { name: "历史", exact: true }).click();
  await page.getByRole("button", { name: /已生效 · 未保存/ }).click();
  await expect(
    page.getByText("AUDIT_PENDING_FINAL_WRITE", { exact: true }),
  ).toHaveCount(0);
});

test("saving an inventory record avoids a full reload and cannot undo later navigation", async ({
  page,
}) => {
  await page.goto("/");
  await page
    .getByRole("button", { name: /^模拟实验室/ })
    .first()
    .click();
  await page.getByRole("button", { name: "添加设备", exact: true }).click();
  const name = "UI-SAVE-" + Date.now();
  await page.getByLabel("设备名称", { exact: true }).fill(name);
  const waiting = barrier();
  const release = barrier();
  let inventoryReads = 0;
  page.on("request", (req) => {
    if (req.url().endsWith("/api/Devices")) inventoryReads++;
  });
  await page.route("**/api/Jobs", async (route) => {
    const response = await route.fetch();
    waiting.release();
    await release.promise;
    await route.fulfill({ response });
  });
  try {
    await page.getByRole("button", { name: /保存档案/ }).click();
    await waiting.promise;
    await page.getByRole("button", { name: "返回环境选择" }).click();
    release.release();
    await page.waitForLoadState("networkidle");
    await expect(
      page.getByRole("heading", { name: /选择工作环境/ }),
    ).toBeVisible();
    expect(inventoryReads).toBe(0);
  } finally {
    release.release();
    await page.unrouteAll({ behavior: "wait" });
  }
});

test("lost automatic-connect response reconciles even after the first session read fails", async ({
  page,
}) => {
  const device = await createDevice(page, "AUDIT-CONNECT-" + Date.now());
  await page.getByRole("button", { name: "断开", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "连接设备", exact: true }),
  ).toBeVisible();
  const token = await (await page.request.get("/review-token")).text();
  await page.clock.install({ time: new Date("2026-11-28T00:00:00Z") });
  await page.clock.pauseAt(new Date("2026-11-28T00:10:00Z"));
  let sessionReads = 0;
  page.on("request", (req) => {
    if (req.url().endsWith("/api/Sessions")) sessionReads++;
  });
  await page.route("**/api/Connect", async (route) => {
    const response = await route.fetch();
    expect(response.ok()).toBeTruthy();
    await route.fulfill({
      status: 503,
      json: { error: "AUDIT_CONNECT_RESPONSE_LOST" },
    });
  });
  let firstSessionRead = true;
  await page.route("**/api/Sessions", async (route) => {
    if (firstSessionRead) {
      firstSessionRead = false;
      await route.fulfill({
        status: 503,
        json: { error: "temporary session read failure" },
      });
    } else await route.continue();
  });
  await page.getByRole("button", { name: "连接设备", exact: true }).click();
  await page.getByRole("button", { name: "连接并读取", exact: true }).click();
  await expect(
    page.getByText("AUDIT_CONNECT_RESPONSE_LOST", { exact: true }),
  ).toBeVisible();
  const backend = await page.request.post("/api/Sessions", {
    headers: { "X-Review-Token": token },
    data: [],
  });
  expect(
    (await backend.json()).result.some(
      (s: SessionInfo) => s.deviceId === device.id && s.connected,
    ),
  ).toBe(true);
  // Process the failed read before advancing its retry timer.
  await expect(
    page.getByText("temporary session read failure", { exact: true }),
  ).toBeVisible();
  await page.clock.runFor(35000);
  await expect.poll(() => sessionReads).toBeGreaterThan(1);
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "关闭", exact: true })
    .click();
  await expect(
    page.getByRole("button", { name: "断开", exact: true }),
  ).toBeVisible();
});

test("query pages are bounded and released on selection changes", async ({
  page,
}) => {
  await createDevice(page, "UI-QUERY-PAGES-" + Date.now());
  const released: string[] = [];
  await page.route("**/api/RunQuery", (route) =>
    route.fulfill({
      json: {
        result: {
          id: "paged-query",
          content: {
            text: "FIRST-" + "界".repeat(20000),
            page: 1,
            pages: 2,
            totalBytes: 120000,
          },
        },
      },
    }),
  );
  await page.route("**/api/QueryPage", (route) =>
    route.fulfill({
      json: {
        result: {
          text: "LAST-PAGE",
          page: 2,
          pages: 2,
          totalBytes: 120000,
        },
      },
    }),
  );
  await page.route("**/api/ReleaseQuery", async (route) => {
    released.push(route.request().postDataJSON()[0]);
    await route.fulfill({ json: { result: null } });
  });
  await page.getByRole("tab", { name: "设备查询", exact: true }).click();
  await page.getByRole("button", { name: "执行查询", exact: true }).click();
  await expect(page.locator(".terminal-output")).toContainText("FIRST-");
  await page.getByRole("button", { name: "下一页", exact: true }).click();
  await expect(page.locator(".terminal-output")).toHaveText("LAST-PAGE");
  await page.getByRole("button", { name: "返回环境选择" }).click();
  await expect.poll(() => released).toContain("paged-query");
});
