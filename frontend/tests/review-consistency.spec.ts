import { test, expect } from "./fixtures";
import { createDevice, reviewClient } from "./helpers";

test("rejected bootstrap keeps password and stores neither plan nor credential", async ({
  page,
}) => {
  await createDevice(page, "UI-ATOMIC-BOOTSTRAP-" + Date.now(), "comware7");
  const token = await (await page.request.get("/review-token")).text();
  const call = reviewClient(page.request, token);
  const before = (await (await call("StorageStats", [])).json()).result.records;
  await page.getByRole("tab", { name: "重新开局", exact: true }).click();
  await page.getByLabel("管理接口").selectOption("GigabitEthernet0/1");
  await page
    .getByLabel("管理 IPv4 / 前缀", { exact: true })
    .fill("192.0.2.25/24");
  await page.getByLabel("新 SSH 用户名", { exact: true }).fill("operator");
  const password = page.getByLabel("新密码", { exact: true });
  await password.fill("short");
  await page
    .getByRole("button", { name: "预览新开局计划", exact: true })
    .click();
  await expect(page.getByRole("alert")).toContainText("开局密码须为");
  await expect(password).toHaveValue("short");
  const after = (await (await call("StorageStats", [])).json()).result.records;
  expect(after.secret || 0).toBe(before.secret || 0);
  expect(after.plan || 0).toBe(before.plan || 0);
  await password.fill("Fixture-password-2026");
  await page
    .getByRole("button", { name: "预览新开局计划", exact: true })
    .click();
  await expect(page.getByRole("dialog")).toBeVisible();
  await expect(password).toHaveValue("");
  await expect(page.getByRole("dialog")).not.toContainText(
    "Fixture-password-2026",
  );
});

test("unmodeled interfaces disable structural fields while description remains editable", async ({
  page,
}) => {
  await page.route("**/api/Connect", async (route) => {
    const payload = await (await route.fetch()).json();
    payload.result.state.interfaces[
      "GigabitEthernet1/0/1"
    ].structuralEditReason =
      "此接口含未建模配置，不能改变二三层属性；可修改描述和管理状态。";
    await route.fulfill({ json: payload });
  });
  await createDevice(page, "UI-UNMODELED-" + Date.now());
  await page.getByRole("tab", { name: "接口", exact: true }).click();
  await page
    .getByRole("button", { name: "GigabitEthernet1/0/1", exact: true })
    .click();
  await expect(page.getByLabel("端口模式")).toBeDisabled();
  await expect(page.getByLabel("Access VLAN", { exact: true })).toBeDisabled();
  await expect(
    page.getByLabel("管理状态：启用", { exact: true }),
  ).toBeEnabled();
  await page
    .getByLabel("端口描述", { exact: true })
    .fill("Updated description");
  await page.getByRole("button", { name: "预览接口变更", exact: true }).click();
  await expect(page.getByRole("dialog")).toContainText("Updated description");
});

test("configuration source retries the same page after a temporary failure", async ({
  page,
}) => {
  await createDevice(page, "UI-SOURCE-RETRY-" + Date.now());
  const reads: unknown[][] = [];
  await page.route("**/api/SnapshotSource", async (route) => {
    reads.push(route.request().postDataJSON());
    if (reads.length === 1)
      await route.fulfill({ status: 503, json: { error: "临时读取失败" } });
    else await route.continue();
  });
  await page.getByRole("tab", { name: "配置原文", exact: true }).click();
  await expect(page.getByRole("alert")).toContainText("临时读取失败");
  await page.getByRole("button", { name: "重试本页", exact: true }).click();
  await expect(page.locator(".config-output")).not.toBeEmpty();
  expect(reads).toHaveLength(2);
  expect(reads[1]).toEqual(reads[0]);
  await expect(
    page.getByRole("button", { name: "重试本页", exact: true }),
  ).toHaveCount(0);
});
