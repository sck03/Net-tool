import { test, expect, type Page } from "@playwright/test";
import { mkdir } from "node:fs/promises";
import { join } from "node:path";

const evidence = process.env.REVIEW_EVIDENCE_DIR || "test-results/evidence";
async function inventory(page: Page) {
  const token = await (await page.request.get("/review-token")).text();
  return (
    await (
      await page.request.post("/api/Devices", {
        headers: { "X-Review-Token": token },
        data: [],
      })
    ).json()
  ).result as { id: string; name: string }[];
}

test("leaving while demo selection is loading does not open a connection later", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("button", { name: "载入演示环境", exact: true }).click();
  await expect(page.getByRole("heading", { name: "设备概况" })).toBeVisible();
  await page.getByRole("button", { name: "断开", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "连接设备", exact: true }),
  ).toBeEnabled();
  await page.getByRole("button", { name: "返回环境选择", exact: true }).click();
  let release!: () => void;
  let started!: () => void;
  const delayed = new Promise<void>((resolve) => {
    release = resolve;
  });
  const arrived = new Promise<void>((resolve) => {
    started = resolve;
  });
  await page.route("**/api/Jobs", async (route) => {
    const response = await route.fetch();
    started();
    await delayed;
    await route.fulfill({ response });
  });
  let connects = 0;
  page.on("request", (request) => {
    if (request.url().endsWith("/api/Connect")) connects++;
  });
  await page.getByRole("button", { name: "载入演示环境", exact: true }).click();
  await arrived;
  await page
    .getByRole("button", { name: "切换到真实设备", exact: true })
    .click();
  release();
  await expect(
    page.getByRole("heading", { name: "真实设备环境" }),
  ).toBeVisible();
  await page.getByRole("button", { name: "返回环境选择", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "载入演示环境", exact: true }),
  ).toBeEnabled();
  expect(connects).toBe(0);
});

test("simulation can return home, enter real environment and resume without duplicate fixtures", async ({
  page,
}) => {
  await page.goto("/");
  await expect(
    page.getByRole("heading", { name: "选择工作环境" }),
  ).toBeVisible();
  await page.getByRole("button", { name: "载入演示环境", exact: true }).click();
  await expect(page.getByRole("heading", { name: "设备概况" })).toBeVisible();
  const before = await inventory(page);
  const connectionCount = await page
    .locator(".topbar-right .badge")
    .innerText();
  await page.getByLabel("搜索设备").fill("LAB-SW01");
  await page
    .getByRole("button", { name: "切换到真实设备", exact: true })
    .click();
  await expect(
    page.getByRole("heading", { name: "真实设备环境" }),
  ).toBeVisible();
  await expect(page.getByLabel("搜索设备")).toHaveValue("");
  await expect(page.locator(".device-nav button")).toHaveCount(0);
  await expect(page.locator(".topbar-right .badge")).toHaveText(
    connectionCount,
  );
  await page.getByRole("button", { name: "添加真实设备", exact: true }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog.getByLabel("连接方式")).toHaveValue("ssh");
  await expect(dialog.getByLabel("设备系统")).toHaveValue("auto");
  await dialog.getByLabel("设备系统").selectOption("vrp8");
  await expect(dialog.getByLabel("设备系统")).toHaveValue("vrp8");
  await dialog.getByLabel("设备系统").selectOption("auto");
  await expect(
    dialog.getByLabel("连接方式").locator("option[value=sim]"),
  ).toHaveCount(0);
  await dialog.getByLabel("连接方式").selectOption("serial");
  await expect(
    dialog.getByText("波特率", { exact: false }).first(),
  ).toBeVisible();
  await dialog
    .getByRole("button", { name: "＋ 添加端点", exact: true })
    .click();
  await expect(dialog.getByLabel("连接方式").nth(1)).toHaveValue("ssh");
  await dialog.getByRole("button", { name: "取消", exact: true }).click();
  await mkdir(evidence, { recursive: true });
  await page.screenshot({
    path: join(evidence, "real-environment.png"),
    fullPage: true,
  });
  await page.getByRole("button", { name: "返回环境选择", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "选择工作环境" }),
  ).toBeVisible();
  await page.getByRole("button", { name: "载入演示环境", exact: true }).click();
  await expect(page.getByRole("heading", { name: "设备概况" })).toBeVisible();
  expect(await inventory(page)).toEqual(before);
  await page.setViewportSize({ width: 1060, height: 800 });
  await page.screenshot({
    path: join(evidence, "environment-switch.png"),
    fullPage: true,
  });
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBeTruthy();
});

test("entering real environment selects only real inventory; delayed simulation response stays isolated", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("button", { name: "载入演示环境", exact: true }).click();
  await expect(page.getByRole("heading", { name: "设备概况" })).toBeVisible();
  const devices = await inventory(page);
  const physical = {
    ...devices[0],
    id: "real-navigation-test",
    name: "REAL-SSH",
    group: "现场",
    platform: "vrp8",
    endpoints: [{ id: "real-ep", kind: "ssh", host: "192.0.2.10", port: 22 }],
    protectedInterfaces: [],
  };
  // Browser harness forbids real endpoints. Stub inventory only; never connect.
  await page.route("**/api/Devices", async (route) =>
    route.fulfill({ json: { result: [...devices, physical] } }),
  );
  await page.reload();
  await page
    .getByRole("button", { name: "进入真实设备环境", exact: true })
    .click();
  await expect(page.getByRole("heading", { name: "REAL-SSH" })).toBeVisible();
  await expect(page.locator(".device-nav button")).toHaveCount(1);
  await page
    .getByRole("button", { name: "切换到模拟实验室", exact: true })
    .click();
  await page
    .locator(".device-nav button")
    .filter({ hasText: "LAB-SW01" })
    .click();
  await expect(page.getByRole("heading", { name: "设备概况" })).toBeVisible();
  let release!: () => void;
  let started!: () => void;
  const pending = new Promise<void>((resolve) => {
    release = resolve;
  });
  const arrived = new Promise<void>((resolve) => {
    started = resolve;
  });
  await page.route("**/api/Collect", async (route) => {
    const response = await route.fetch();
    started();
    await pending;
    await route.fulfill({ response });
  });
  await page.getByRole("button", { name: "读取配置", exact: true }).click();
  await arrived;
  await page
    .getByRole("button", { name: "切换到真实设备", exact: true })
    .click();
  release();
  await expect(
    page.getByRole("button", { name: "连接设备", exact: true }),
  ).toBeEnabled();
  await expect(page.getByRole("heading", { name: "REAL-SSH" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "设备概况" })).toHaveCount(0);
});
