import { test, expect } from "./fixtures";
import { barrier, createDevice as create, endpoint } from "./helpers";
import { mkdir } from "node:fs/promises";
import { join } from "node:path";
const evidenceDirectory =
  process.env.REVIEW_EVIDENCE_DIR || "test-results/evidence";

test("manual terminal changes device, handles controls, survives navigation and releases ownership", async ({
  page,
}) => {
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(e.message));
  await create(page, "UI-MANUAL-" + Date.now());
  await page.getByRole("tab", { name: "手工终端", exact: true }).click();
  await page.getByRole("button", { name: "打开手工终端", exact: true }).click();
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "打开手工终端", exact: true })
    .click();
  const screen = page.locator(".manual-terminal:visible .xterm-screen");
  await expect(screen).toContainText("SIM terminal");
  await page.locator(".manual-terminal:visible summary").click();
  await page.getByLabel("查找参考命令").fill("修改设备名称");
  await page.getByRole("button", { name: "放入待输入区", exact: true }).click();
  await expect(page.getByLabel("待发送文本")).toHaveValue("sysname <设备名称>");
  await expect(
    page.getByRole("button", { name: "发送到终端", exact: true }),
  ).toBeDisabled();
  await page
    .getByRole("dialog", { name: "审阅终端粘贴" })
    .getByRole("button", { name: "取消", exact: true })
    .click();
  await page.locator(".manual-terminal:visible summary").click();
  await page.locator(".manual-terminal:visible .xterm-helper-textarea").focus();
  await page.keyboard.type("system-view");
  await page.keyboard.press("Enter");
  await page.keyboard.type("sysname MANUAL-UI");
  await page.keyboard.press("Enter");
  await expect(screen).toContainText("MANUAL-UI");
  await page.getByRole("button", { name: "Ctrl+Z", exact: true }).click();
  await expect(screen).toContainText("<MANUAL-UI>");
  await page.getByRole("tab", { name: "概览", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "生成变更计划", exact: true }),
  ).toBeDisabled();
  await page.getByRole("button", { name: "返回环境选择", exact: true }).click();
  await page
    .getByRole("button", { name: "进入真实设备环境", exact: true })
    .click();
  await page.getByRole("button", { name: /^模拟实验室\s+\d+$/ }).click();
  await page.getByRole("button", { name: "数据与帮助", exact: true }).click();
  await page.getByRole("button", { name: /设备工作台/ }).click();
  await page.getByRole("tab", { name: "手工终端", exact: true }).click();
  await expect(screen).toContainText("MANUAL-UI");
  await page.getByRole("button", { name: "粘贴…", exact: true }).click();
  await page.getByLabel("待发送文本").fill("sysname MUST-NOT-SEND\n");
  await page
    .getByRole("dialog", { name: "审阅终端粘贴" })
    .getByRole("button", { name: "取消", exact: true })
    .click();
  await expect(screen).not.toContainText("MUST-NOT-SEND");
  await page.getByRole("button", { name: "粘贴…", exact: true }).click();
  await page.getByLabel("待发送文本").fill("save\n");
  await page.getByRole("button", { name: "发送到终端", exact: true }).click();
  await expect(screen).toContainText("[Y/N]");
  await page.locator(".manual-terminal:visible .xterm-helper-textarea").focus();
  await page.keyboard.type("y");
  await page.keyboard.press("Enter");
  await expect(screen).toContainText("Configuration saved successfully");
  await mkdir(evidenceDirectory, { recursive: true });
  await page.screenshot({
    path: join(evidenceDirectory, "manual-terminal.png"),
    fullPage: true,
  });
  await page.getByRole("button", { name: "关闭手工终端", exact: true }).click();
  await page.getByRole("button", { name: "连接设备", exact: true }).click();
  await page.getByRole("button", { name: "连接并读取", exact: true }).click();
  await page.getByRole("tab", { name: "概览", exact: true }).click();
  await expect(page.getByLabel("系统名称", { exact: true })).toHaveValue(
    "MANUAL-UI",
  );
  expect(errors).toEqual([]);
});
for (const [platform, query] of [
  ["vrp5", "display version"],
  ["vrp8", "display version"],
  ["rgos11", "show version"],
  ["rgos12", "show version"],
]) {
  test(`${platform} read-only workspace and dynamic queries`, async ({
    page,
  }) => {
    const errors: string[] = [];
    page.on("pageerror", (e) => errors.push(e.message));
    await create(page, "UI-" + platform + "-" + Date.now(), platform);
    await expect(page.getByText("尚未解析", { exact: true })).toBeVisible();
    await expect(page.getByRole("heading", { name: "快速变更" })).toHaveCount(
      0,
    );
    await page.getByRole("tab", { name: "VLAN", exact: true }).click();
    await expect(
      page.getByRole("heading", { name: "此系统当前仅支持只读采集" }),
    ).toBeVisible();
    await page.getByRole("tab", { name: "设备查询", exact: true }).click();
    await expect(page.getByLabel("查询命令")).toHaveValue(query!);
    await page.getByRole("button", { name: "执行查询", exact: true }).click();
    await expect(page.locator(".terminal-output")).toContainText("SIM");
    await expect(page.locator(".terminal-output")).toContainText(
      platform!.startsWith("vrp") ? "Huawei" : "Ruijie",
    );
    await page.getByRole("tab", { name: "配置原文", exact: true }).click();
    await expect(page.locator(".config-output")).toContainText("LAB-");
    expect(errors).toEqual([]);
  });
}
test("system change, reviewed save, history and responsive workspace", async ({
  page,
}) => {
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(e.message));
  await create(page, "UI-SW-" + Date.now());
  await mkdir(evidenceDirectory, { recursive: true });
  await page.screenshot({
    path: join(evidenceDirectory, "workspace.png"),
    fullPage: true,
  });
  await page.getByLabel("系统名称", { exact: true }).fill("REVIEW-SW01");
  await page.getByRole("button", { name: "生成变更计划", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "审阅变更计划" }),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: "执行已审阅计划" }),
  ).toBeDisabled();
  await page.screenshot({
    path: join(evidenceDirectory, "plan-review.png"),
    fullPage: true,
  });
  await page.getByLabel("配置验证通过后保存整个运行配置").check();
  await page.getByLabel("我已核对目标、影响范围和顺序命令").check();
  await page.getByRole("button", { name: "执行已审阅计划" }).click();
  await expect(page.getByText("已验证并保存", { exact: true })).toBeVisible();
  await page.getByRole("tab", { name: "概览", exact: true }).click();
  await expect(page.getByLabel("系统名称", { exact: true })).toHaveValue(
    "REVIEW-SW01",
  );
  await page.setViewportSize({ width: 1060, height: 800 });
  await expect(
    page.getByRole("button", { name: "读取配置", exact: true }),
  ).toBeVisible();
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= window.innerWidth,
    ),
  ).toBeTruthy();
  expect(errors).toEqual([]);
});
test("VLAN editor and input rejection", async ({ page }) => {
  await create(page, "UI-VLAN-" + Date.now());
  await page.getByRole("tab", { name: "VLAN", exact: true }).click();
  await page.getByLabel("VLAN ID", { exact: true }).fill("200");
  await page.getByLabel("名称（可选）").fill("OFFICE200");
  await page.getByRole("button", { name: "生成变更计划", exact: true }).click();
  await page.getByLabel("我已核对目标、影响范围和顺序命令").check();
  await page.getByRole("button", { name: "执行已审阅计划" }).click();
  // Device jobs include collection and durable checkpoints; wait for their
  // terminal state before asserting read-back resources, even under host load.
  await expect(page.getByText("已生效 · 未保存", { exact: true })).toBeVisible({
    timeout: 15000,
  });
  await page.getByRole("tab", { name: "VLAN", exact: true }).click();
  await expect(
    page.getByRole("cell", { name: "OFFICE200", exact: true }),
  ).toBeVisible();
  await page.getByRole("tab", { name: "概览", exact: true }).click();
  await page.getByLabel("系统名称", { exact: true }).fill("bad;reboot");
  await page.getByRole("button", { name: "生成变更计划", exact: true }).click();
  await expect(page.getByRole("alert")).toContainText("系统名须");
});
test("interface editor restores Access VLAN 1 and accepts surrounding VLAN whitespace", async ({
  page,
}) => {
  await create(page, "UI-PORT-RESET-" + Date.now());
  await page.getByRole("tab", { name: "接口", exact: true }).click();
  await page
    .getByRole("button", { name: "GigabitEthernet1/0/1", exact: true })
    .click();
  await page.getByLabel("Access VLAN", { exact: true }).fill("1");
  await page.getByRole("button", { name: "预览接口变更" }).click();
  await expect(
    page.getByText("undo port access vlan", { exact: true }),
  ).toBeVisible();
  await page.getByLabel("配置验证通过后保存整个运行配置").check();
  await page.getByLabel("我已核对目标、影响范围和顺序命令").check();
  await page.getByRole("button", { name: "执行已审阅计划" }).click();
  await expect(page.getByText("已验证并保存", { exact: true })).toBeVisible();
  await page.getByRole("tab", { name: "接口", exact: true }).click();
  await page
    .getByRole("button", { name: "GigabitEthernet1/0/1", exact: true })
    .click();
  await expect(page.getByLabel("Access VLAN", { exact: true })).toHaveValue(
    "1",
  );
  await page
    .getByRole("button", { name: "GigabitEthernet1/0/2", exact: true })
    .click();
  await page
    .getByRole("combobox", { name: "端口模式", exact: true })
    .selectOption("trunk");
  await page.getByLabel("添加允许 VLAN", { exact: true }).fill(" 20, 30 ");
  await page.getByRole("button", { name: "预览接口变更" }).click();
  await expect(
    page.getByText("port trunk permit vlan 20 30", { exact: true }),
  ).toBeVisible();
  await page.getByLabel("我已核对目标、影响范围和顺序命令").check();
  await page.getByRole("button", { name: "执行已审阅计划" }).click();
  // Device jobs include collection and durable checkpoints; wait for their
  // terminal state before asserting read-back resources, even under host load.
  await expect(page.getByText("已生效 · 未保存", { exact: true })).toBeVisible({
    timeout: 15000,
  });
});

test("reset confirms default and never saves old configuration", async ({
  page,
}) => {
  await create(page, "UI-RESET-" + Date.now());
  await page.getByRole("tab", { name: "重新开局", exact: true }).click();
  await page.getByRole("button", { name: "生成清空与重启计划" }).click();
  await expect(
    page.getByText("reset saved-configuration main", { exact: true }),
  ).toBeVisible();
  await expect(
    page.getByText("reset saved-configuration backup", { exact: true }),
  ).toBeVisible();
  await page.getByLabel("我已核对目标、影响范围和顺序命令").check();
  await page
    .getByRole("button", { name: "执行清空与重启", exact: true })
    .click();
  await expect(
    page.getByText("默认状态通过 · 等待新开局", { exact: true }),
  ).toBeVisible();
  await page.getByRole("tab", { name: "概览", exact: true }).click();
  await expect(page.getByLabel("系统名称", { exact: true })).toHaveValue("H3C");
  await expect(page.getByText("无主配置", { exact: true })).toBeVisible();
});
test("browser harness rejects physical device endpoints", async ({ page }) => {
  await page.goto("/");
  const token = await (await page.request.get("/review-token")).text();
  const response = await page.request.post("/api/SaveDevice", {
    headers: { "X-Review-Token": token },
    data: [
      {
        id: "",
        name: "must-reject",
        group: "UI",
        platform: "comware5",
        endpoints: [{ ...endpoint, kind: "ssh", host: "192.0.2.1" }],
        protectedInterfaces: [],
        createdAt: "",
      },
      crypto.randomUUID().replaceAll("-", ""),
    ],
  });
  expect(response.status()).toBe(400);
  expect((await response.json()).error).toContain("只允许模拟设备");
  const denied = await page.request.post("/api/Devices", { data: [] });
  expect(denied.status()).toBe(403);
});

for (const method of ["Collect", "CreatePlan"]) {
  test(`late ${method} response cannot replace another device workspace`, async ({
    page,
  }) => {
    const suffix = Date.now();
    const secondName = "UI-SECOND-" + suffix;
    await create(page, secondName);
    const secondSerial = await page
      .locator(".key-value code")
      .first()
      .innerText();
    await create(page, "UI-FIRST-" + suffix);
    let release!: () => void;
    const barrier = new Promise<void>((resolve) => {
      release = resolve;
    });
    let arrived!: () => void;
    const requested = new Promise<void>((resolve) => {
      arrived = resolve;
    });
    await page.route(`**/api/${method}`, async (route) => {
      const response = await route.fetch();
      arrived();
      await barrier;
      await route.fulfill({ response });
    });
    if (method === "Collect") {
      await page.getByRole("button", { name: "读取配置", exact: true }).click();
    } else {
      await page
        .getByLabel("系统名称", { exact: true })
        .fill("OLD-DEVICE-PLAN");
      await page
        .getByRole("button", { name: "生成变更计划", exact: true })
        .click();
    }
    await requested;
    await page
      .getByRole("button", { name: new RegExp(secondName + " UI") })
      .click();
    await expect(page.getByRole("heading", { name: secondName })).toBeVisible();
    const responseDone = page.waitForResponse(`**/api/${method}`);
    release();
    await responseDone;
    await expect(
      page.getByRole("button", { name: "读取配置", exact: true }),
    ).toBeEnabled();
    await expect(
      page.getByRole("heading", { name: "审阅变更计划" }),
    ).toHaveCount(0);
    await expect(page.getByText(secondSerial, { exact: true })).toBeVisible();
  });
}

test("failed query invalidates editing and keeps ownership across tabs", async ({
  page,
}) => {
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(e.message));
  await create(page, "UI-QUERY-" + Date.now());
  const requested = barrier();
  const delayed = barrier();
  await page.route("**/api/RunQuery", async (route) => {
    await route.fetch(); // Exercise the real backend's baseline invalidation.
    requested.release();
    await delayed.promise;
    await route.fulfill({ status: 400, json: { error: "查询中断测试" } });
  });
  await page.getByRole("tab", { name: "设备查询", exact: true }).click();
  await expect(page.getByText(/本面板只执行固定查询/)).toBeVisible();
  await page.getByRole("button", { name: "执行查询", exact: true }).click();
  await requested.promise;
  await page.getByRole("tab", { name: "概览", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "读取配置", exact: true }),
  ).toBeDisabled();
  await expect(
    page.getByRole("button", { name: "生成变更计划", exact: true }),
  ).toBeDisabled();
  await page.getByRole("tab", { name: "设备查询", exact: true }).click();
  await expect(page.getByLabel("查询命令")).toBeDisabled();
  delayed.release();
  await expect(page.locator(".terminal-output")).toContainText("查询中断测试");
  await page.getByRole("tab", { name: "概览", exact: true }).click();
  await expect(page.getByText(/当前显示历史配置/)).toBeVisible();
  await expect(
    page.getByRole("button", { name: "生成变更计划", exact: true }),
  ).toBeDisabled();
  await page.getByRole("button", { name: "读取配置", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "生成变更计划", exact: true }),
  ).toBeEnabled();
  expect(errors).toEqual([]);
});

test("query survives A-B-A selection without publishing old output or requiring a snapshot", async ({
  page,
}) => {
  const suffix = Date.now();
  const second = "UI-QUERY-B-" + suffix;
  const first = "UI-QUERY-A-" + suffix;
  await create(page, second);
  await create(page, first);
  const requested = barrier();
  const delayed = barrier();
  await page.route("**/api/RunQuery", async (route) => {
    await route.fetch();
    requested.release();
    await delayed.promise;
    await route.fulfill({
      json: {
        result: {
          id: "stale-query",
          content: {
            text: "STALE-QUERY-OUTPUT",
            page: 1,
            pages: 1,
            totalBytes: 18,
          },
        },
      },
    });
  });
  await page.getByRole("tab", { name: "设备查询", exact: true }).click();
  await page.getByRole("button", { name: "执行查询", exact: true }).click();
  await requested.promise;
  await page.getByRole("button", { name: new RegExp(second + " UI") }).click();
  await expect(
    page.getByRole("button", { name: "生成变更计划", exact: true }),
  ).toBeEnabled();
  await page.getByRole("button", { name: new RegExp(first + " UI") }).click();
  await expect(
    page.getByRole("heading", { name: "请重新读取配置现状" }),
  ).toBeVisible();
  await page.getByRole("tab", { name: "设备查询", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "设备查询（只读）" }),
  ).toBeVisible();
  await expect(page.getByLabel("查询命令")).toBeDisabled();
  delayed.release();
  await expect(
    page.getByRole("button", { name: "执行查询", exact: true }),
  ).toBeEnabled();
  await expect(page.locator(".terminal-output")).not.toContainText(
    "STALE-QUERY-OUTPUT",
  );
  await mkdir(evidenceDirectory, { recursive: true });
  await page.screenshot({
    path: join(evidenceDirectory, "device-query.png"),
    fullPage: true,
  });
  await page.getByRole("tab", { name: "概览", exact: true }).click();
  await page.getByRole("button", { name: "重新读取配置", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "生成变更计划", exact: true }),
  ).toBeEnabled();
});
