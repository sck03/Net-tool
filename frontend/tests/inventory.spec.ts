import { test, expect, type Page } from "@playwright/test";
import { createDevice } from "./helpers";

async function inventory(page: Page) {
  const token = await (await page.request.get("/review-token")).text();
  const response = await page.request.post("/api/Devices", {
    headers: { "X-Review-Token": token },
    data: [],
  });
  expect(response.ok()).toBeTruthy();
  return (await response.json()).result as { id: string; name: string }[];
}

for (const loseLookup of [false, true]) {
  test(`lost creation reply ${loseLookup ? "retries with the same identity" : "reconciles without a second creation"}`, async ({
    page,
  }) => {
    await page.goto("/");
    await page
      .getByRole("button", { name: /^模拟实验室/ })
      .first()
      .click();
    await page.getByRole("button", { name: "添加设备", exact: true }).click();
    const name = "UI-CREATE-RETRY-" + Date.now();
    await page.getByLabel("设备名称", { exact: true }).fill(name);
    const requests: string[] = [];
    await page.route("**/api/SaveDevice", async (route) => {
      requests.push(route.request().postDataJSON()[1]);
      const response = await route.fetch();
      expect(response.ok()).toBeTruthy();
      if (requests.length === 1)
        await route.fulfill({
          status: 503,
          json: { error: "CREATE_REPLY_LOST" },
        });
      else await route.fulfill({ response });
    });
    if (loseLookup)
      await page.route(
        "**/api/Device",
        (route) =>
          route.fulfill({ status: 503, json: { error: "LOOKUP_UNAVAILABLE" } }),
        { times: 1 },
      );
    await page.getByRole("button", { name: "保存档案", exact: true }).click();
    if (loseLookup) {
      await expect(
        page.getByText("CREATE_REPLY_LOST", { exact: true }),
      ).toBeVisible();
      await page.getByRole("button", { name: "保存档案", exact: true }).click();
    }
    await expect(page.getByRole("dialog")).toHaveCount(0);
    const matches = (await inventory(page)).filter(
      (device) => device.name === name,
    );
    expect(matches).toHaveLength(1);
    expect(requests).toHaveLength(loseLookup ? 2 : 1);
    expect(new Set(requests).size).toBe(1);
    expect(matches[0]!.id).toBe(requests[0]);
    await expect(page.locator(".page-heading")).toContainText(name);
  });
}

for (const accepted of [true, false]) {
  test(`uncertain deletion ${accepted ? "removes the absent device" : "retains the existing device"}`, async ({
    page,
  }) => {
    const name = "UI-DELETE-RECONCILE-" + Date.now();
    const device = await createDevice(page, name);
    await page.getByRole("button", { name: "断开", exact: true }).click();
    await expect(
      page.getByRole("button", { name: "删除此档案", exact: true }),
    ).toBeVisible();
    let fullRefreshes = 0;
    page.on("request", (request) => {
      if (request.url().endsWith("/api/Devices")) fullRefreshes++;
    });
    await page.route("**/api/DeleteDevice", async (route) => {
      if (accepted) expect((await route.fetch()).ok()).toBeTruthy();
      await route.fulfill({ status: 503, json: { error: "DELETE_UNCERTAIN" } });
    });
    await page.getByRole("button", { name: "删除此档案", exact: true }).click();
    const item = page.getByRole("button", { name: new RegExp(name + " UI") });
    if (accepted) {
      await expect(item).toHaveCount(0);
      await expect(
        page.getByText("档案已删除；既有加密历史记录仍保留。", { exact: true }),
      ).toBeVisible();
    } else {
      await expect(item).toBeVisible();
      await expect(
        page.getByText("DELETE_UNCERTAIN", { exact: true }),
      ).toBeVisible();
    }
    expect(fullRefreshes).toBe(0);
    expect(
      (await inventory(page)).some((value) => value.id === device.id),
    ).toBe(!accepted);
  });
}

for (const outcome of ["accepted", "rejected", "unreadable"] as const) {
  test(`uncertain inventory edit ${outcome}`, async ({ page }) => {
    const name = "UI-EDIT-" + outcome + "-" + Date.now();
    await createDevice(page, name);
    await page.getByRole("button", { name: "断开", exact: true }).click();
    await page.getByRole("button", { name: "编辑设备", exact: true }).click();
    await page.getByLabel("设备名称", { exact: true }).fill(name + "-EDITED");
    let fullRefreshes = 0;
    page.on("request", (request) => {
      if (request.url().endsWith("/api/Devices")) fullRefreshes++;
    });
    await page.route("**/api/SaveDevice", async (route) => {
      if (outcome !== "rejected")
        expect((await route.fetch()).ok()).toBeTruthy();
      await route.fulfill({ status: 503, json: { error: "EDIT_UNCERTAIN" } });
    });
    if (outcome === "unreadable")
      await page.route("**/api/Device", (route) =>
        route.fulfill({ status: 503, json: { error: "LOOKUP_UNAVAILABLE" } }),
      );
    await page.getByRole("button", { name: "保存档案", exact: true }).click();
    if (outcome === "accepted") {
      await expect(page.getByRole("dialog")).toHaveCount(0);
      await expect(page.locator(".page-heading")).toContainText(
        name + "-EDITED",
      );
    } else {
      await expect(page.getByRole("dialog").getByRole("alert")).toContainText(
        "EDIT_UNCERTAIN",
      );
      await expect(page.locator(".page-heading")).not.toContainText(
        name + "-EDITED",
      );
    }
    expect(fullRefreshes).toBe(0);
    await page.unrouteAll({ behavior: "wait" });
  });
}
