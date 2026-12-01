import { test, expect } from "./fixtures";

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
