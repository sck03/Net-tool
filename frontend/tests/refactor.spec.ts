import { test, expect } from "./fixtures";
import { createDevice, barrier, endpoint } from "./helpers";

test("save action preserves save intent and history exposes associated evidence", async ({
  page,
}) => {
  const device = await createDevice(page, "UI-SAVE-INTENT-" + Date.now());
  await page.getByRole("button", { name: "审阅并保存当前配置" }).click();
  const option = page.getByLabel("配置验证通过后保存整个运行配置");
  await expect(option).toBeChecked();
  await expect(option).toBeDisabled();
  await page.getByLabel("我已核对目标、影响范围和顺序命令").check();
  await page.getByRole("button", { name: "执行已审阅计划" }).click();
  await expect(page.getByText("已验证并保存", { exact: true })).toBeVisible();
  await page.locator(".job-summary").first().click();
  await page.getByRole("button", { name: "查看关联计划与变更前快照" }).click();
  await expect(
    page.getByRole("button", { name: "执行已审阅计划" }),
  ).toHaveCount(0);
  await page.getByRole("button", { name: "查看变更前快照" }).click();
  await expect(page.locator(".config-output")).toContainText("sysname");
  const token = await (await page.request.get("/review-token")).text();
  const post = (method: string, args: unknown[]) =>
    page.request.post("/api/" + method, {
      headers: { "X-Review-Token": token },
      data: args,
    });
  await post("Disconnect", [device.id]);
  await post("DeleteDevice", [device.id]);
  await page.reload();
  await page.getByRole("button", { name: "全部历史", exact: true }).click();
  await page.locator(".job-summary").first().click();
  await expect(page.locator(".job-detail")).toContainText(device.id);
});

test("job completing while another device is selected restores the new baseline", async ({
  page,
}) => {
  const name = "UI-OFFSCREEN-" + Date.now();
  const first = await createDevice(page, name);
  const token = await (await page.request.get("/review-token")).text();
  const response = await page.request.post("/api/SaveDevice", {
    headers: { "X-Review-Token": token },
    data: [
      {
        ...first,
        id: "",
        name: name + "-B",
        identity: undefined,
        endpoints: [{ ...endpoint }],
      },
      crypto.randomUUID().replaceAll("-", ""),
    ],
  });
  const second = (await response.json()).result;
  await page.reload();
  await page.getByRole("button", { name: new RegExp(name + " UI") }).click();
  // Delay only the first status response so completion is observed offscreen.
  const waiting = barrier();
  const release = barrier();
  await page.route("**/api/JobStatus", async (route) => {
    waiting.release();
    await release.promise;
    await route.continue();
  });
  try {
    await page.getByLabel("系统名称", { exact: true }).fill("OFFSCREEN-DONE");
    await page
      .getByRole("button", { name: "生成变更计划", exact: true })
      .click();
    await page.getByLabel("我已核对目标、影响范围和顺序命令").check();
    await page.getByRole("button", { name: "执行已审阅计划" }).click();
    await waiting.promise;
    await page
      .getByRole("button", { name: new RegExp(second.name + " UI") })
      .click();
    release.release();
    await expect
      .poll(async () => {
        const r = await page.request.post("/api/Jobs", {
          headers: { "X-Review-Token": token },
          data: [first.id, ""],
        });
        return (await r.json()).result.items[0]?.status;
      })
      .toBe("applied_unsaved");
    // Revisit the original device after its offscreen completion.
    await page.getByRole("button", { name: new RegExp(name + " UI") }).click();
    await expect(page.getByLabel("系统名称", { exact: true })).toHaveValue(
      "OFFSCREEN-DONE",
    );
    await expect(
      page.getByRole("button", { name: "生成变更计划", exact: true }),
    ).toBeEnabled();
  } finally {
    release.release();
    await page.unrouteAll({ behavior: "wait" });
  }
});

test("composite draft shares one backend plan and recovered jobs never display success", async ({
  page,
}) => {
  await createDevice(page, "UI-DRAFT-" + Date.now());
  await page.getByLabel("合并多项变更后统一审阅").check();
  await page.getByLabel("系统名称", { exact: true }).fill("DRAFT-NAME");
  await page.getByRole("button", { name: "加入变更草稿", exact: true }).click();
  await page.getByRole("tab", { name: "VLAN", exact: true }).click();
  await page.getByLabel("VLAN ID", { exact: true }).fill("99");
  await page.getByRole("button", { name: "加入变更草稿", exact: true }).click();
  await expect(page.getByText("2 项草稿", { exact: true })).toBeVisible();
  await page.screenshot({
    path: "test-results/refactor-draft.png",
    fullPage: true,
  });
  await page.getByRole("button", { name: "审阅合并计划", exact: true }).click();
  await expect(page.getByRole("dialog")).toContainText("DRAFT-NAME");
  await expect(page.getByRole("dialog")).toContainText("vlan.99");
  await page.getByRole("button", { name: "关闭计划" }).click();
  await page.route("**/api/Jobs", (route) =>
    route.fulfill({
      json: {
        result: {
          items: [
            {
              id: "recovered",
              deviceId: "archived",
              status: "recovery_required",
              applied: "unknown",
              verified: "not_checked",
              persisted: "unknown",
              at: new Date().toISOString(),
              finishedAt: new Date().toISOString(),
              error: "",
              eventCount: 0,
            },
          ],
          next: "",
        },
      },
    }),
  );
  await page.getByRole("button", { name: "全部历史", exact: true }).click();
  await expect(page.locator(".job-symbol")).toHaveClass(/bad/);
  await expect(page.getByText("需要恢复检查", { exact: true })).toBeVisible();
});
