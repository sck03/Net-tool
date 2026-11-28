import { test, expect } from "@playwright/test";
import { barrier, createDevice } from "./helpers";

test.afterEach(async ({ page }) => {
  await page.unrouteAll({ behavior: "wait" });
});

for (const recover of [true, false]) {
  test(`terminal read failure ${recover ? "recovers without replay" : "stops after bounded retries"}`, async ({
    page,
  }) => {
    await createDevice(page, "UI-READ-RETRY-" + Date.now());
    let reads = 0;
    let writes = 0;
    const cursors: number[] = [];
    const epochs: number[] = [];
    page.on("request", (request) => {
      if (request.url().endsWith("/api/WriteTerminal")) writes++;
    });
    await page.route("**/api/ReadTerminal", async (route) => {
      reads++;
      const args = route.request().postDataJSON();
      cursors.push(args[2]);
      epochs.push(args[1]);
      // Lose a committed read response: retry must reuse its cursor.
      if (recover && reads > 1) await route.continue();
      else {
        if (recover) expect((await route.fetch()).ok()).toBeTruthy();
        await route.fulfill({
          status: 503,
          json: { error: "READ_UNAVAILABLE" },
        });
      }
    });
    await page.getByRole("tab", { name: "手工终端", exact: true }).click();
    await page
      .getByRole("button", { name: "打开手工终端", exact: true })
      .click();
    await page
      .getByRole("dialog")
      .getByRole("button", { name: "打开手工终端", exact: true })
      .click();
    if (recover) {
      const screen = page.locator(".manual-terminal:visible .xterm-screen");
      await expect(screen).toContainText("SIM terminal");
      await expect(
        page.locator(".manual-terminal:visible [role=alert]"),
      ).toHaveCount(0);
      expect(cursors[0]).toBe(cursors[1]);
      expect(epochs[0]).toBe(epochs[1]);
      expect(writes).toBe(0);
      await screen.click();
      await page.keyboard.type("display version");
      await page.keyboard.press("Enter");
      await expect(screen).toContainText("Comware Software");
    } else {
      await expect(
        page.locator(".manual-terminal:visible [role=alert]"),
      ).toContainText("终端读取连续失败");
      expect(reads).toBe(4);
      await page.waitForTimeout(1800);
      expect(reads).toBe(4);
      expect(writes).toBe(0);
      expect(new Set(cursors).size).toBe(1);
      expect(new Set(epochs).size).toBe(1);
    }
    await page
      .getByRole("button", { name: "关闭手工终端", exact: true })
      .click();
  });
}

test("a slow device action does not lock a different device", async ({
  page,
}) => {
  const a = await createDevice(page, "UI-BUSY-A-" + Date.now());
  const b = await createDevice(page, "UI-BUSY-B-" + Date.now());
  const started = barrier();
  const finish = barrier();
  await page.route("**/api/Collect", async (route) => {
    if (route.request().postDataJSON()[0] === a.id) {
      started.release();
      await finish.promise;
    }
    await route.continue();
  });
  try {
    await page
      .getByRole("button", { name: new RegExp(a.name + " UI") })
      .click();
    await page.getByRole("button", { name: "读取配置", exact: true }).click();
    await started.promise;
    await page
      .getByRole("button", { name: new RegExp(b.name + " UI") })
      .click();
    await expect(
      page.getByRole("button", { name: "读取配置", exact: true }),
    ).toBeEnabled();
    await page.getByRole("button", { name: "读取配置", exact: true }).click();
    await expect(
      page.getByRole("button", { name: "读取配置", exact: true }),
    ).toBeEnabled();
    await page
      .getByRole("button", { name: new RegExp(a.name + " UI") })
      .click();
    await expect(
      page.getByRole("button", { name: "处理中…", exact: true }),
    ).toBeDisabled();
  } finally {
    finish.release();
  }
  await expect(
    page.getByRole("button", { name: "读取配置", exact: true }),
  ).toBeEnabled();
});

test("read recovery does not truncate input already queued", async ({
  page,
}) => {
  await createDevice(page, "UI-QUEUED-INPUT-" + Date.now());
  await page.getByRole("tab", { name: "手工终端", exact: true }).click();
  await page.getByRole("button", { name: "打开手工终端", exact: true }).click();
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "打开手工终端", exact: true })
    .click();
  await expect(
    page.locator(".manual-terminal:visible .xterm-screen"),
  ).toContainText("SIM terminal");
  const firstWrite = barrier();
  const releaseWrite = barrier();
  const releaseReads = barrier();
  let writtenBytes = 0;
  let failRead = false;
  let failed = false;
  await page.route("**/api/WriteTerminal", async (route) => {
    const data = route.request().postDataJSON()[3];
    writtenBytes += Buffer.from(data, "base64").length;
    const response = await route.fetch();
    if (writtenBytes === 4096) {
      failRead = true;
      firstWrite.release();
      await releaseWrite.promise;
    }
    await route.fulfill({ response });
  });
  await page.route("**/api/ReadTerminal", async (route) => {
    if (!failRead) {
      await route.continue();
      return;
    }
    if (!failed) {
      failed = true;
      await route.fulfill({
        status: 503,
        json: { error: "READ_RETRY_DURING_PASTE" },
      });
    } else {
      await releaseReads.promise;
      await route.continue();
    }
  });
  try {
    await page.getByRole("button", { name: "粘贴…", exact: true }).click();
    await page.getByLabel("待发送文本").fill(" ".repeat(5000));
    await page.getByRole("button", { name: "发送到终端", exact: true }).click();
    await firstWrite.promise;
    await expect(
      page.locator(".manual-terminal:visible [role=alert]"),
    ).toContainText("READ_RETRY_DURING_PASTE");
    releaseWrite.release();
    await expect.poll(() => writtenBytes).toBe(5000);
  } finally {
    releaseWrite.release();
    releaseReads.release();
  }
  await expect(
    page.locator(".manual-terminal:visible [role=alert]"),
  ).toHaveCount(0);
  await page.getByRole("button", { name: "关闭手工终端", exact: true }).click();
});

test("multiple terminal sessions remain available while navigating", async ({
  page,
}) => {
  const a = await createDevice(page, "UI-MULTI-TERMINAL-A-" + Date.now());
  const b = await createDevice(page, "UI-MULTI-TERMINAL-B-" + Date.now());
  for (const device of [a, b]) {
    await page
      .getByRole("button", { name: new RegExp(device.name + " UI") })
      .click();
    await page.getByRole("tab", { name: "手工终端", exact: true }).click();
    await page
      .getByRole("button", { name: "打开手工终端", exact: true })
      .click();
    await page
      .getByRole("dialog")
      .getByRole("button", { name: "打开手工终端", exact: true })
      .click();
    await expect(
      page.locator(".manual-terminal:visible .xterm-screen"),
    ).toContainText("SIM terminal");
  }
  await expect(page.locator(".manual-terminal")).toHaveCount(2);
  let attachments = 0;
  page.on("request", (request) => {
    if (request.url().endsWith("/api/AttachTerminal")) attachments++;
  });
  for (const device of [a, b]) {
    await page
      .getByRole("button", { name: new RegExp(device.name + " UI") })
      .click();
    await page.getByRole("tab", { name: "手工终端", exact: true }).click();
    const screen = page.locator(".manual-terminal:visible .xterm-screen");
    await screen.click();
    await page.keyboard.type("display version");
    await page.keyboard.press("Enter");
    await expect(screen).toContainText("Comware Software");
    await page
      .getByRole("button", { name: "关闭手工终端", exact: true })
      .click();
  }
  expect(attachments).toBe(0);
  await expect(page.locator(".manual-terminal")).toHaveCount(0);
});
