import { test, expect } from "@playwright/test";
import { barrier, createDevice } from "./helpers";

test.afterEach(async ({ page }) => {
  await page.unrouteAll({ behavior: "wait" });
});

test("history pages load on demand, suppress duplicates and isolate a late page", async ({
  page,
}) => {
  const name = "UI-PAGES-" + Date.now();
  const device = await createDevice(page, name);
  const deviceButton = page
    .locator(".device-nav button")
    .filter({ hasText: name });
  await page.waitForLoadState("networkidle");
  const started = barrier();
  const delayed = barrier();
  let olderCalls = 0;
  let firstPageCalls = 0;
  const summary = (id: string) => ({
    id,
    deviceId: device.id,
    at: "2026-11-08T00:00:00Z",
    complete: true,
  });
  await page.route("**/api/Snapshots", async (route) => {
    const [id, cursor] = route.request().postDataJSON();
    if (id !== device.id) return route.continue();
    if (!cursor) {
      firstPageCalls++;
      return route.fulfill({
        json: { result: { items: [summary("newest")], next: "page2" } },
      });
    }
    olderCalls++;
    if (cursor === "page2") {
      return route.fulfill({
        json: {
          result: {
            items: [summary("newest"), summary("older")],
            next: "page3",
          },
        },
      });
    }
    started.release();
    await delayed.promise;
    await route.fulfill({
      json: { result: { items: [summary("late")], next: "" } },
    });
  });
  await deviceButton.click();
  await page.getByRole("tab", { name: "历史", exact: true }).click();
  await expect(page.locator(".snapshot-item")).toHaveCount(1);
  expect(olderCalls).toBe(0);
  await page.getByRole("button", { name: "加载更早快照", exact: true }).click();
  await expect(page.locator(".snapshot-item")).toHaveCount(2);
  expect(olderCalls).toBe(1);
  await page.getByRole("button", { name: "加载更早快照", exact: true }).click();
  await started.promise;
  await expect(
    page.getByRole("button", { name: "加载中…", exact: true }),
  ).toBeDisabled();
  // A second visit to the same device must invalidate the first visit's page.
  await deviceButton.click();
  await page.getByRole("tab", { name: "历史", exact: true }).click();
  await expect(page.locator(".snapshot-item")).toHaveCount(1);
  delayed.release();
  await page.waitForLoadState("networkidle");
  await expect(page.locator(".snapshot-item")).toHaveCount(1);
  expect(firstPageCalls).toBe(2);
});
