import { test, expect } from "./fixtures";
import { createDevice, reviewClient } from "./helpers";
import { blankCredentials } from "../src/shared/types";

test("concurrent startup requests share a single token fetch", async ({
  page,
}) => {
  let requests = 0;
  let release!: () => void;
  const gate = new Promise<void>((resolve) => {
    release = resolve;
  });
  await page.route("**/review-token", async (route) => {
    requests++;
    await gate;
    await route.continue();
  });
  try {
    await page.goto("/");
    await expect.poll(() => requests).toBe(1);
  } finally {
    release();
  }
  await expect(
    page.getByRole("button", { name: "载入演示环境", exact: true }),
  ).toBeVisible();
  expect(requests).toBe(1);
});

test("an incomplete desktop binding fails without falling back to HTTP", async ({
  page,
}) => {
  const requests: string[] = [];
  page.on("request", (request) => {
    if (/\/review-token|\/api\//.test(request.url()))
      requests.push(request.url());
  });
  await page.addInitScript(() => {
    window.go = { bridge: { App: {} } };
  });
  await page.goto("/");
  await expect(
    page.getByText(/桌面程序与界面版本不一致/).first(),
  ).toBeVisible();
  expect(requests).toEqual([]);
});

test("rejected review tokens refresh on explicit retry without replaying a mutation", async ({
  page,
}) => {
  await createDevice(page, "UI-TOKEN-RESTART-" + Date.now());
  let tokenRequests = 0;
  let planRequests = 0;
  page.on("request", (request) => {
    if (request.url().endsWith("/review-token")) tokenRequests++;
  });
  await page.route("**/api/CreatePlan", async (route) => {
    planRequests++;
    if (planRequests === 1)
      await route.fulfill({ status: 403, json: { error: "forbidden" } });
    else await route.continue();
  });
  await page.getByLabel("系统名称", { exact: true }).fill("TOKEN-REFRESHED");
  const preview = page.getByRole("button", {
    name: "生成变更计划",
    exact: true,
  });
  await preview.click();
  await expect(page.getByRole("alert")).toContainText("当前请求未自动重试");
  await expect(preview).toBeEnabled();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  expect(planRequests).toBe(1);
  await preview.click();
  await expect(page.getByRole("dialog")).toContainText("TOKEN-REFRESHED");
  expect(planRequests).toBe(2);
  expect(tokenRequests).toBe(1);
});

test("fixture teardown attaches and closes a terminal left open by a test", async ({
  page,
}) => {
  const device = await createDevice(page, "UI-TEARDOWN-" + Date.now());
  const token = await (await page.request.get("/review-token")).text();
  const call = reviewClient(page.request, token);
  const response = await call("OpenTerminal", [
    device.id,
    device.endpoints[0].id,
    blankCredentials(),
    100,
    30,
    null,
  ]);
  expect(response.ok()).toBeTruthy();
  expect((await response.json()).result.id).toBeTruthy();
  // Deliberately leave ownership to the fixture. Its close assertion verifies
  // the generated two-argument contract even if a UI test exits early.
});
