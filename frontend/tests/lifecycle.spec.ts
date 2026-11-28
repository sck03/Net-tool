import { test, expect } from "@playwright/test";
import { barrier, createDevice, endpoint } from "./helpers";

test("A to B to A while status is pending keeps completion and restores baseline", async ({
  page,
}) => {
  const name = "UI-ROUNDTRIP-" + Date.now();
  const first = await createDevice(page, name);
  const token = await (await page.request.get("/review-token")).text();
  await page.request.post("/api/SaveDevice", {
    headers: { "X-Review-Token": token },
    data: [
      {
        ...first,
        id: "",
        name: name + "-B",
        identity: undefined,
        endpoints: [{ ...endpoint }],
      },
      crypto.randomUUID().replaceAll("-", ""),
    ],
  });
  // API fixture creation bypasses UI inventory mutations; reload its read model.
  await page.reload();
  const selectFirst = page.getByRole("button", {
    name: new RegExp(name + " UI"),
  });
  await selectFirst.click();
  const waiting = barrier();
  const release = barrier();
  let stale = true;
  let submitted = false;
  await page.route("**/api/JobStatus", async (route) => {
    const response = await route.fetch();
    waiting.release();
    await release.promise;
    await route.fulfill({ response });
  });
  await page.route("**/api/Jobs", async (route) => {
    const response = await route.fetch();
    const body = await response.json();
    if (submitted && stale && route.request().postDataJSON()[0] === first.id) {
      body.result.items = body.result.items.map((job: object) => ({
        ...job,
        status: "applying",
        finishedAt: "",
      }));
    }
    await route.fulfill({ json: body });
  });
  try {
    await page.getByLabel("系统名称", { exact: true }).fill("ROUNDTRIP-DONE");
    await page
      .getByRole("button", { name: "生成变更计划", exact: true })
      .click();
    await page.getByLabel("我已核对目标、影响范围和顺序命令").check();
    submitted = true;
    await page.getByRole("button", { name: "执行已审阅计划" }).click();
    await waiting.promise;
    await page
      .getByRole("button", { name: new RegExp(name + "-B UI") })
      .click();
    await selectFirst.click();
    await page.getByRole("tab", { name: "历史", exact: true }).click();
    await expect(page.getByText("正在应用", { exact: true })).toBeVisible();
    stale = false;
    release.release();
    await expect(
      page.getByText("已生效 · 未保存", { exact: true }),
    ).toBeVisible();
    await page.getByRole("tab", { name: "概览", exact: true }).click();
    await expect(page.getByLabel("系统名称", { exact: true })).toHaveValue(
      "ROUNDTRIP-DONE",
    );
    await expect(
      page.getByRole("button", { name: "生成变更计划", exact: true }),
    ).toBeEnabled();
  } finally {
    release.release();
    await page.unrouteAll({ behavior: "wait" });
  }
});

test("lost execute response reuses the accepted request and creates only one job", async ({
  page,
}) => {
  const device = await createDevice(page, "UI-IDEMPOTENT-" + Date.now());
  const requests: string[] = [];
  await page.route("**/api/Execute", async (route) => {
    requests.push(route.request().postDataJSON()[2]);
    const response = await route.fetch();
    if (requests.length === 1)
      await route.fulfill({
        status: 503,
        json: { error: "模拟响应丢失，请重试" },
      });
    else await route.fulfill({ response });
  });
  await page.getByLabel("系统名称", { exact: true }).fill("RETRY-ONCE");
  await page.getByRole("button", { name: "生成变更计划", exact: true }).click();
  await page.getByLabel("我已核对目标、影响范围和顺序命令").check();
  await page.getByRole("button", { name: "执行已审阅计划" }).click();
  await expect(
    page.getByText("模拟响应丢失，请重试", { exact: true }),
  ).toBeVisible();
  await page.getByRole("button", { name: "执行已审阅计划" }).click();
  await expect(
    page.getByText("已生效 · 未保存", { exact: true }),
  ).toBeVisible();
  expect(requests).toHaveLength(2);
  expect(requests[0]).toBe(requests[1]);
  const token = await (await page.request.get("/review-token")).text();
  const jobs = await page.request.post("/api/Jobs", {
    headers: { "X-Review-Token": token },
    data: [device.id, ""],
  });
  expect((await jobs.json()).result.items).toHaveLength(1);
  await page.getByRole("tab", { name: "概览", exact: true }).click();
  await expect(page.getByLabel("系统名称", { exact: true })).toHaveValue(
    "RETRY-ONCE",
  );
  await expect(
    page.getByRole("button", { name: "生成变更计划", exact: true }),
  ).toBeEnabled();
  await page.unrouteAll({ behavior: "wait" });
});

test("job detail requests only the selected event page", async ({ page }) => {
  const device = await createDevice(page, "UI-EVENT-PAGE-" + Date.now());
  const cursors: number[] = [];
  await page.route("**/api/Jobs", (route) =>
    route.fulfill({
      json: {
        result: {
          items: [
            {
              id: "paged-job",
              deviceId: device.id,
              status: "applied_unsaved",
              applied: "applied",
              verified: "configuration_passed",
              persisted: "not_requested",
              at: new Date().toISOString(),
              finishedAt: new Date().toISOString(),
              eventCount: 151,
            },
          ],
          next: "",
        },
      },
    }),
  );
  await page.route("**/api/JobEvents", (route) => {
    const after = route.request().postDataJSON()[1] as number;
    cursors.push(after);
    return route.fulfill({
      json: {
        result: {
          total: 151,
          next: Math.min(151, after + 50),
          items: Array.from(
            { length: Math.min(50, 151 - after) },
            (_, index) => ({
              sequence: after + index + 1,
              at: new Date().toISOString(),
              message: "事件 " + (after + index + 1),
              stage: "applying",
              step: after + index,
              effect: "possible",
            }),
          ),
        },
      },
    });
  });
  await page
    .locator(".device-nav button")
    .filter({ hasText: device.name })
    .click();
  await page.getByRole("tab", { name: "历史", exact: true }).click();
  await page.locator(".job-summary").click();
  const detail = page.locator(".job-detail");
  await expect(detail.locator(".timeline li")).toHaveCount(50);
  await expect(detail.locator(".timeline li").first()).toContainText("事件 1");
  await expect(detail.locator(".timeline li").first()).toContainText(
    "正在应用 · 步骤 1 · 可能已修改设备",
  );
  await detail.getByRole("button", { name: "下一页" }).click();
  await expect(detail.locator(".timeline li").first()).toContainText("事件 51");
  await expect(detail.locator(".timeline li")).toHaveCount(50);
  expect(cursors).toEqual([0, 50]);
  await page.unrouteAll({ behavior: "wait" });
});
