import { test, expect } from "./fixtures";
import { barrier, createDevice, endpoint, inventoryPage } from "./helpers";

test("initial inventory merges a newly saved device with the delayed full list", async ({
  page,
}) => {
  const existing = await createDevice(page, "UI-EXISTING-" + Date.now());
  const entered = barrier(),
    release = barrier();
  await page.route("**/api/Devices", async (route) => {
    const response = await route.fetch();
    entered.release();
    await release.promise;
    await route.fulfill({ response });
  });
  try {
    await page.reload();
    await entered.promise;
    await page
      .getByRole("button", { name: /^模拟实验室/ })
      .first()
      .click();
    await page.getByRole("button", { name: "添加设备", exact: true }).click();
    const name = "UI-CREATED-" + Date.now();
    await page.getByLabel("设备名称", { exact: true }).fill(name);
    await page.getByRole("button", { name: /保存档案/ }).click();
    await expect(page.getByRole("dialog")).toHaveCount(0);
    await expect(page.locator(".device-nav")).toContainText(name);
    release.release();
    await page.getByLabel("搜索设备").fill(existing.name);
    await expect(page.locator(".device-nav")).toContainText(existing.name);
    await page.getByLabel("搜索设备").fill(name);
    await expect(page.locator(".device-nav")).toContainText(name);
  } finally {
    release.release();
    await page.unrouteAll({ behavior: "wait" });
  }
});

test("maintenance reconciliation preserves concurrent edits and deletions", async ({
  page,
}) => {
  const device = await createDevice(page, "UI-MERGE-" + Date.now());
  await page.getByRole("button", { name: "断开", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "编辑设备", exact: true }),
  ).toBeEnabled();
  const token = await (await page.request.get("/review-token")).text();
  const deletedName = device.name + "-DELETE";
  const response = await page.request.post("/api/SaveDevice", {
    headers: { "X-Review-Token": token },
    data: [
      {
        ...device,
        id: "",
        identity: undefined,
        name: deletedName,
        endpoints: [endpoint],
      },
      crypto.randomUUID().replaceAll("-", ""),
    ],
  });
  expect(response.ok()).toBeTruthy();
  await page.reload();
  await page.waitForLoadState("networkidle");
  const entered = barrier(),
    release = barrier();
  await page.route("**/api/Devices", async (route) => {
    const response = await route.fetch();
    entered.release();
    await release.promise;
    await route.fulfill({ response });
  });
  try {
    await page.getByRole("button", { name: "数据与帮助", exact: true }).click();
    await page
      .getByRole("button", { name: "整理过期数据并回收空间", exact: true })
      .click();
    await entered.promise;
    await page
      .locator(".device-nav button")
      .filter({ hasText: device.name })
      .filter({ hasNotText: "-DELETE" })
      .click();
    await page.getByRole("button", { name: "编辑设备", exact: true }).click();
    const renamed = device.name + "-EDITED";
    await page.getByLabel("设备名称", { exact: true }).fill(renamed);
    await page.getByRole("button", { name: /保存档案/ }).click();
    await expect(page.getByRole("dialog")).toHaveCount(0);
    await page
      .locator(".device-nav button")
      .filter({ hasText: deletedName })
      .click();
    await page.getByRole("button", { name: "删除此档案", exact: true }).click();
    await expect(page.locator(".device-nav")).not.toContainText(deletedName);
    release.release();
    await expect(
      page.locator(".notification").filter({ hasText: "已清理" }),
    ).toBeVisible();
    await expect(page.locator(".device-nav")).toContainText(renamed);
    await expect(page.locator(".device-nav")).not.toContainText(deletedName);
  } finally {
    release.release();
    await page.unrouteAll({ behavior: "wait" });
  }
});

for (const lost of [false, true]) {
  test(`backup import survives navigation and reconciles ${lost ? "a lost reply" : "completion"}`, async ({
    page,
  }) => {
    const entered = barrier(),
      release = barrier();
    let imported = false,
      calls = 0;
    const device = {
      id: "imported-device",
      name: "IMPORTED-INVENTORY",
      group: "",
      platform: "comware5",
      endpoints: [{ ...endpoint, id: "ep" }],
      protectedInterfaces: [],
      createdAt: "",
    };
    await page.route("**/api/Info", async (route) => {
      const body = await (await route.fetch()).json();
      body.result.mode = "desktop";
      await route.fulfill({ json: body });
    });
    await page.route("**/api/Devices", (route) =>
      route.fulfill({
        json: { result: inventoryPage(imported ? [device] : []) },
      }),
    );
    await page.route("**/api/Device", (route) =>
      route.fulfill({ json: { result: imported ? device : null } }),
    );
    await page.route("**/api/Snapshots", (route) =>
      route.fulfill({
        json: {
          result: {
            items: imported
              ? [
                  {
                    id: "imported-snapshot",
                    deviceId: device.id,
                    at: new Date().toISOString(),
                    complete: true,
                  },
                ]
              : [],
            next: "",
          },
        },
      }),
    );
    await page.route("**/api/StorageStats", (route) =>
      route.fulfill({
        json: {
          result: {
            databaseBytes: imported ? 3145728 : 1048576,
            recordBytes: 0,
            reclaimableBytes: 0,
            records: {},
          },
        },
      }),
    );
    await page.route("**/api/ImportBackup", async (route) => {
      calls++;
      entered.release();
      await release.promise;
      imported = true;
      await route.fulfill({
        json: lost ? { error: "IMPORT_REPLY_LOST" } : { result: "恢复成功" },
      });
    });
    try {
      await page.goto("/");
      await page
        .getByRole("button", { name: "数据与帮助", exact: true })
        .click();
      await page
        .getByLabel("恢复包口令", { exact: true })
        .fill("fixture-passphrase-2026");
      await page
        .getByRole("button", { name: "从恢复包导入", exact: true })
        .click();
      await entered.promise;
      await page.getByRole("button", { name: "配置检查", exact: true }).click();
      await expect(page.locator(".notification")).toContainText("导入恢复包中");
      await page
        .getByRole("button", { name: "数据与帮助", exact: true })
        .click();
      await expect(
        page.getByRole("button", { name: "从恢复包导入", exact: true }),
      ).toBeDisabled();
      await expect(page.getByLabel("恢复包口令", { exact: true })).toHaveValue(
        "",
      );
      await page.getByRole("button", { name: "配置检查", exact: true }).click();
      await page.getByRole("button", { name: "全部历史", exact: true }).click();
      await expect(page.locator(".snapshot-item")).toHaveCount(0);
      release.release();
      await expect(page.locator(".device-nav")).toContainText(device.name);
      await expect(page.locator(".notification")).toContainText(
        lost ? "IMPORT_REPLY_LOST" : "恢复成功",
      );
      await expect(page.locator(".snapshot-item")).toHaveCount(1);
      await page
        .getByRole("button", { name: "数据与帮助", exact: true })
        .click();
      await expect(page.locator(".settings-layout")).toContainText("3.00 MiB");
      expect(calls).toBe(1);
    } finally {
      release.release();
      await page.unrouteAll({ behavior: "wait" });
    }
  });
}

test("review mode explains unavailable native backup actions", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("button", { name: "数据与帮助", exact: true }).click();
  await expect(page.getByLabel("恢复包口令", { exact: true })).toBeDisabled();
  await expect(
    page.getByRole("button", { name: "从恢复包导入", exact: true }),
  ).toBeDisabled();
  await expect(
    page.getByRole("button", { name: "导出加密恢复包", exact: true }),
  ).toBeDisabled();
  await expect(page.locator(".settings-layout")).toContainText(
    "请使用 Windows 桌面版",
  );
});

test("slow event reads survive identical summaries and catch up without duplicate requests", async ({
  page,
}) => {
  const device = await createDevice(page, "UI-SLOW-EVENTS-" + Date.now());
  const entered = barrier(),
    release = barrier();
  let polls = 0,
    reads = 0;
  const job = {
    id: "slow-job",
    deviceId: device.id,
    status: "applying",
    applied: "partial",
    verified: "not_checked",
    persisted: "not_requested",
    at: new Date().toISOString(),
    finishedAt: "",
    eventCount: 1,
  };
  await page.route("**/api/Jobs", (route) =>
    route.fulfill({ json: { result: { items: [job], next: "" } } }),
  );
  await page.route("**/api/JobStatus", (route) => {
    polls++;
    return route.fulfill({
      json: { result: { ...job, eventCount: polls >= 2 ? 2 : 1 } },
    });
  });
  await page.route("**/api/JobEvents", async (route) => {
    const after = route.request().postDataJSON()[1] as number;
    reads++;
    if (after === 0) {
      entered.release();
      await release.promise;
    }
    await route.fulfill({
      json: {
        result: {
          next: after + 1,
          total: 2,
          items: [
            {
              sequence: after + 1,
              at: job.at,
              message: "SLOW-EVENT-" + (after + 1),
              stage: "applying",
              step: 0,
              effect: "possible",
            },
          ],
        },
      },
    });
  });
  try {
    await page
      .locator(".device-nav button")
      .filter({ hasText: device.name })
      .click();
    await page.getByRole("tab", { name: "历史", exact: true }).click();
    await page.locator(".job-summary").click();
    await entered.promise;
    await expect.poll(() => polls, { timeout: 8000 }).toBeGreaterThanOrEqual(2);
    expect(reads).toBe(1);
    release.release();
    await expect(page.locator(".timeline li")).toHaveCount(2);
    await expect(page.locator(".timeline")).toContainText("SLOW-EVENT-1");
    await expect(page.locator(".timeline")).toContainText("SLOW-EVENT-2");
    expect(reads).toBe(2);
  } finally {
    release.release();
    await page.unrouteAll({ behavior: "wait" });
  }
});
