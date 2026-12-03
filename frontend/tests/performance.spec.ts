import { test, expect } from "./fixtures";
import { barrier, createDevice } from "./helpers";

test.afterEach(async ({ page }) => {
  // Let route.fetch/json/fulfill finish before Playwright disposes the context.
  await page.unrouteAll({ behavior: "wait" });
});

test("idle workspace stops scanning history and terminal code loads on demand", async ({
  page,
}) => {
  const chunks: string[] = [];
  page.on("request", (request) => {
    if (/\/assets\/ManualTerminal-.*\.js/.test(request.url()))
      chunks.push(request.url());
  });
  await createDevice(page, "UI-IDLE-" + Date.now());
  await page.getByRole("tab", { name: "历史", exact: true }).click();
  await expect(page.locator(".snapshot-item").first()).toBeVisible();
  // Allow the connection's explicit refresh to finish before measuring idle traffic.
  await page.waitForLoadState("networkidle");
  const requests: string[] = [];
  page.on("request", (request) => {
    if (/\/api\/(Jobs|Snapshots|JobEvents)$/.test(request.url()))
      requests.push(request.url());
  });
  await page.waitForTimeout(2600);
  expect(requests).toEqual([]);
  expect(chunks).toEqual([]);
  await page.getByRole("tab", { name: "手工终端", exact: true }).click();
  await page.getByRole("button", { name: "打开手工终端", exact: true }).click();
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "打开手工终端", exact: true })
    .click();
  await expect(
    page.locator(".manual-terminal:visible .xterm-screen"),
  ).toContainText("SIM terminal");
  expect(chunks.length).toBeGreaterThan(0);
  await page.getByRole("button", { name: "关闭手工终端", exact: true }).click();
});

test("terminal backs off when idle and rejects oversized UTF-8 paste before enqueueing", async ({
  page,
}) => {
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await createDevice(page, "UI-TERMINAL-IDLE-" + Date.now());
  await page.getByRole("tab", { name: "手工终端", exact: true }).click();
  await page.getByRole("button", { name: "打开手工终端", exact: true }).click();
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "打开手工终端", exact: true })
    .click();
  const screen = page.locator(".manual-terminal:visible .xterm-screen");
  await expect(screen).toContainText("SIM terminal");
  let reads = 0;
  let writes = 0;
  let references = 0;
  page.on("request", (request) => {
    if (request.url().endsWith("/api/ReadTerminal")) reads++;
    if (request.url().endsWith("/api/WriteTerminal")) writes++;
    if (request.url().endsWith("/api/CommandReference")) references++;
  });
  await page.waitForTimeout(3100);
  expect(reads).toBeLessThan(9);
  expect(references).toBe(0);
  await page.locator(".command-reference summary").click();
  await expect(page.locator(".reference-entry").first()).toBeVisible();
  await page.getByLabel("命令分类", { exact: true }).selectOption("视图与会话");
  await page.getByLabel("参考系统", { exact: true }).selectOption("rgos11");
  await expect(page.getByLabel("命令分类", { exact: true })).toHaveValue("");
  await expect(page.locator(".reference-entry").first()).toContainText(
    "show version",
  );
  expect(references).toBe(2);
  await page.locator(".command-reference summary").click();
  await page.locator(".command-reference summary").click();
  await expect(page.locator(".reference-entry").first()).toBeVisible();
  expect(references).toBe(2);
  await page.locator(".command-reference summary").click();
  await page.getByLabel("终端字号").fill("");
  await page.getByLabel("终端字号").fill("1000");
  await page.getByLabel("终端字号").fill("14");
  await page.getByRole("button", { name: "粘贴…", exact: true }).click();
  await page.getByLabel("待发送文本").fill("中".repeat(23000));
  await expect(
    page.getByText("单次粘贴最多 64 KiB，请分段发送。", { exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: "发送到终端", exact: true }),
  ).toBeDisabled();
  await page
    .getByRole("dialog", { name: "审阅终端粘贴" })
    .getByRole("button", { name: "取消", exact: true })
    .click();
  expect(writes).toBe(0);
  await page.locator(".manual-terminal:visible .xterm-helper-textarea").focus();
  await page.keyboard.type("display version");
  await page.keyboard.press("Enter");
  await expect(screen).toContainText("Comware");
  await page.getByRole("button", { name: "关闭手工终端", exact: true }).click();
  expect(errors).toEqual([]);
});

test("query list refreshes when automatic identification arrives without changing selection", async ({
  page,
}) => {
  let identified = false;
  let emptyCatalogs = 0;
  await page.route("**/api/Devices", async (route) => {
    const response = await route.fetch();
    const data = await response.json();
    data.result.items = data.result.items.map(
      (device: Record<string, unknown>) => ({
        ...device,
        platform: "auto",
        identity: identified
          ? { ...(device.identity as Record<string, unknown>), model: "" }
          : undefined,
      }),
    );
    await route.fulfill({ json: data });
  });
  await page.route("**/api/Device", async (route) => {
    const data = await (await route.fetch()).json();
    if (data.result) {
      data.result.platform = "auto";
      data.result.identity = identified ? data.result.identity : undefined;
    }
    await route.fulfill({ json: data });
  });
  await page.route("**/api/ReadCommands", async (route) => {
    if (!identified) {
      emptyCatalogs++;
      await route.fulfill({ json: { result: [] } });
    } else await route.continue();
  });
  await page.route("**/api/Connect", async (route) => {
    const response = await route.fetch();
    identified = true;
    await route.fulfill({ response });
  });
  await createDevice(page, "UI-AUTO-" + Date.now());
  await expect(page.locator(".page-heading p")).toContainText("S5120-28C-EI");
  await page.getByRole("tab", { name: "设备查询", exact: true }).click();
  await expect(page.getByLabel("查询命令")).toHaveValue("display version");
  expect(emptyCatalogs).toBeGreaterThan(0);
  await expect(
    page
      .getByLabel("查询命令")
      .locator("option", { hasText: "display nat session" }),
  ).toHaveCount(0);
  await page.getByRole("button", { name: "执行查询", exact: true }).click();
  await expect(page.locator(".terminal-output")).toContainText("Comware");
});

test("slow terminal resizing is serialized and keeps only the latest dimensions", async ({
  page,
}) => {
  await createDevice(page, "UI-RESIZE-" + Date.now());
  const entered = barrier();
  const release = barrier();
  const sizes: number[][] = [];
  await page.route("**/api/ResizeTerminal", async (route) => {
    sizes.push(route.request().postDataJSON().slice(2));
    if (sizes.length === 1) {
      entered.release();
      await release.promise;
    }
    await route.continue();
  });
  await page.getByRole("tab", { name: "手工终端", exact: true }).click();
  await page.getByRole("button", { name: "打开手工终端", exact: true }).click();
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "打开手工终端", exact: true })
    .click();
  try {
    await entered.promise;
    // Keep the first transport call pending while the resize debounce fires twice.
    await page.getByLabel("终端字号").fill("18");
    await page.waitForTimeout(250);
    await page.getByLabel("终端字号").fill("22");
    await page.waitForTimeout(250);
    expect(sizes).toHaveLength(1);
    release.release();
    await expect.poll(() => sizes.length).toBe(2);
    expect(sizes[1][0]).toBeLessThan(sizes[0][0]);
    expect(sizes[1][1]).toBeLessThan(sizes[0][1]);
    await page.waitForTimeout(250);
    expect(sizes).toHaveLength(2);
    await expect(
      page.locator(".manual-terminal:visible .error-box"),
    ).toHaveCount(0);
  } finally {
    release.release();
  }
  await page.getByRole("button", { name: "关闭手工终端", exact: true }).click();
});

test("input wakes a pending idle terminal read without waiting for old backoff", async ({
  page,
}) => {
  await createDevice(page, "UI-WAKE-" + Date.now());
  await page.getByRole("tab", { name: "手工终端", exact: true }).click();
  await page.getByRole("button", { name: "打开手工终端", exact: true }).click();
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "打开手工终端", exact: true })
    .click();
  await expect(
    page.locator(".manual-terminal:visible .xterm-screen"),
  ).toContainText("SIM terminal");
  const entered = barrier();
  const release = barrier();
  let emptyReads = 0;
  let releasedAt = 0;
  let nextReadAt = 0;
  await page.route("**/api/ReadTerminal", async (route) => {
    if (releasedAt && !nextReadAt) nextReadAt = Date.now();
    const response = await route.fetch();
    const payload = await response.json();
    if (!payload.result.data && ++emptyReads === 5) {
      entered.release();
      await release.promise;
    }
    await route.fulfill({ response });
  });
  try {
    await entered.promise;
    const written = page.waitForResponse("**/api/WriteTerminal");
    await page
      .locator(".manual-terminal:visible .xterm-helper-textarea")
      .focus();
    await page.keyboard.type("x");
    await written;
    // Let the acknowledged input wake the still-pending read.
    await page.waitForTimeout(50);
    releasedAt = Date.now();
    release.release();
    await expect.poll(() => nextReadAt, { timeout: 700 }).toBeGreaterThan(0);
    expect(nextReadAt - releasedAt).toBeLessThan(700);
  } finally {
    release.release();
  }
  await page.getByRole("button", { name: "关闭手工终端", exact: true }).click();
});

for (const outcome of ["success", "failure"] as const) {
  test(`late snapshot ${outcome} cannot overwrite a newer collection on the same device`, async ({
    page,
  }) => {
    const name = "UI-SNAPSHOT-RACE-" + Date.now();
    await createDevice(page, name);
    const entered = barrier();
    const release = barrier();
    const delivered = barrier();
    let delayed = false;
    await page.route("**/api/Snapshot", async (route) => {
      if (delayed) return route.continue();
      delayed = true;
      const response = await route.fetch();
      const payload = await response.json();
      payload.result.state.sysname = "STALE-SNAPSHOT";
      entered.release();
      await release.promise;
      await route.fulfill(
        outcome === "success"
          ? { json: payload }
          : { status: 500, json: { error: "STALE-SNAPSHOT-ERROR" } },
      );
      delivered.release();
    });
    try {
      await page
        .locator(".device-nav button")
        .filter({ hasText: name })
        .click();
      await entered.promise;
      await page.getByRole("button", { name: "读取配置", exact: true }).click();
      await expect(
        page.getByText("已重新采集并保存快照。", { exact: true }),
      ).toBeVisible();
      release.release();
      await delivered.promise;
      await page.waitForLoadState("networkidle");
      await expect(page.getByLabel("系统名称", { exact: true })).toHaveValue(
        "LAB-SW01",
      );
      await expect(page.getByText(/STALE-SNAPSHOT/)).toHaveCount(0);
      await expect(
        page.getByText("当前显示历史配置，不能用于新变更。", { exact: false }),
      ).toHaveCount(0);
    } finally {
      release.release();
    }
  });
}
