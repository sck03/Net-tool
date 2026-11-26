import { test, expect } from "@playwright/test";
import { createDevice } from "./helpers";

test.afterEach(async ({ page }) => {
  await page.unrouteAll({ behavior: "wait" });
});

test("VLAN default name is explicit, reviewed, saved and read back", async ({
  page,
}) => {
  await createDevice(page, "UI-VLAN-NAME-" + Date.now());
  await page.getByRole("tab", { name: "VLAN", exact: true }).click();
  await page.getByLabel("VLAN ID", { exact: true }).fill("10");
  await page.getByLabel("恢复 VLAN 缺省名称").check();
  await expect(page.getByLabel("名称（可选）")).toBeDisabled();
  await page.getByRole("button", { name: "生成变更计划", exact: true }).click();
  await expect(page.getByText("undo name", { exact: true })).toBeVisible();
  await page.getByLabel("配置验证通过后保存整个运行配置").check();
  await page.getByLabel("我已核对目标、影响范围和顺序命令").check();
  await page.getByRole("button", { name: "执行已审阅计划" }).click();
  await expect(page.getByText("已验证并保存", { exact: true })).toBeVisible();
  await page.getByRole("tab", { name: "VLAN", exact: true }).click();
  const row = page
    .getByRole("row")
    .filter({ has: page.getByRole("cell", { name: "10", exact: true }) });
  await expect(row).toContainText("默认名称");
  await expect(row).not.toContainText("OFFICE");
});

test("large resource tables bound DOM rows and retain exact second-page targets", async ({
  page,
}) => {
  let large = true;
  await page.route("**/api/Collect", async (route) => {
    const response = await route.fetch();
    const payload = await response.json();
    if (large) {
      const state = payload.result.state;
      const port = state.interfaces["GigabitEthernet1/0/1"];
      state.interfaces = Object.fromEntries(
        Array.from({ length: 512 }, (_, index) => {
          const name = `GigabitEthernet1/0/${index + 1}`;
          return [name, { ...port, name }];
        }),
      );
      state.vlans = Object.fromEntries(
        Array.from({ length: 4094 }, (_, index) => [
          index + 1,
          `VLAN-${index + 1}`,
        ]),
      );
      state.routes = Array.from({ length: 4096 }, (_, index) => ({
        prefix: `10.${Math.floor(index / 256)}.${index % 256}.0/24`,
        nextHop: "192.0.2.254",
      }));
    }
    await route.fulfill({ json: payload });
  });
  await createDevice(page, "UI-RESOURCE-PAGE-" + Date.now());
  await page.getByRole("button", { name: "读取配置", exact: true }).click();
  await expect(
    page.getByText("已重新采集并保存快照。", { exact: true }),
  ).toBeVisible();
  for (const [tab, count] of [
    ["接口", 512],
    ["VLAN", 4094],
    ["路由", 4096],
  ] as const) {
    await page.getByRole("tab", { name: tab, exact: true }).click();
    await expect(page.locator(".resource-layout tbody tr")).toHaveCount(50);
    const pager = page.getByRole("navigation", { name: "资源分页" });
    await expect(pager).toContainText(`共 ${count} 项`);
    await expect(pager.getByRole("button", { name: "上一页" })).toBeDisabled();
    await pager.getByRole("button", { name: "下一页" }).click();
    await expect(pager).toContainText("第 2 /");
    const first = page.locator(".resource-layout tbody tr").first();
    await expect(first).toContainText(
      tab === "接口"
        ? "GigabitEthernet1/0/51"
        : tab === "VLAN"
          ? "VLAN-51"
          : "10.0.50.0/24",
    );
    await expect(page.locator(".resource-layout tbody tr")).toHaveCount(50);
  }
  // A fresh, smaller snapshot must reset page state and remove stale rows.
  large = false;
  await page.getByRole("button", { name: "读取配置", exact: true }).click();
  await expect(page.getByRole("navigation", { name: "资源分页" })).toHaveCount(
    0,
  );
  await expect(page.locator(".resource-layout tbody tr")).toHaveCount(0);
});
