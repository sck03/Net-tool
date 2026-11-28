import { expect, test, type Page } from "./fixtures";
import { barrier, createDevice, endpoint } from "./helpers";

test("failed collection refreshes the closed connection and storage maintenance reports its result", async ({
  page,
}) => {
  const device = await createDevice(page, "UI-CLOSED-REGRESSION-" + Date.now());
  await page.route("**/api/Collect", async (route) => {
    await page.route("**/api/Sessions", (sessions) =>
      sessions.fulfill({
        json: {
          result: [
            {
              deviceId: device.id,
              connected: false,
              endpointId: "",
              latestSnapshotId: "",
              capabilities: [],
            },
          ],
        },
      }),
    );
    await route.fulfill({ json: { error: "连接已断开" } });
  });
  await page.getByRole("button", { name: "读取配置", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "连接设备", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: "生成变更计划", exact: true }),
  ).toBeDisabled();
  await page.getByRole("button", { name: "数据与帮助", exact: true }).click();
  await page
    .getByRole("button", { name: "整理过期数据并回收空间", exact: true })
    .click();
  await expect(
    page
      .locator(".settings-layout")
      .getByRole("status")
      .filter({ hasText: "数据库页占用" }),
  ).toBeVisible();
});

async function sshFixture(page: Page) {
  const device = {
    id: "ssh-regression",
    name: "SSH Regression",
    group: "UI",
    platform: "comware5",
    endpoints: [
      {
        ...endpoint,
        id: "ssh-endpoint",
        kind: "ssh",
        host: "192.0.2.10",
        fingerprint: "SHA256:fixture",
        credentialRef: "saved-reference",
      },
    ],
    protectedInterfaces: [],
    createdAt: "",
  };
  await page.route("**/api/Devices", (route) =>
    route.fulfill({ json: { result: [device] } }),
  );
  await page.route("**/api/Device", (route) =>
    route.fulfill({
      json: {
        result: route.request().postDataJSON()[0] === device.id ? device : null,
      },
    }),
  );
  await page.route("**/api/Sessions", (route) =>
    route.fulfill({ json: { result: [] } }),
  );
  await page.goto("/");
  await page
    .getByRole("button", { name: "进入真实设备环境", exact: true })
    .click();
  await page.getByRole("button", { name: /^SSH Regression UI/ }).click();
  return device;
}

test("forgetting a saved credential updates only the selected endpoint", async ({
  page,
}) => {
  const device = await sshFixture(page);
  let calls = 0;
  await page.route("**/api/ForgetCredentials", async (route) => {
    expect(route.request().postDataJSON()).toEqual([
      device.id,
      device.endpoints[0]!.id,
    ]);
    calls++;
    device.endpoints[0]!.credentialRef = "";
    await route.fulfill({ json: { result: device } });
  });
  await page.getByRole("button", { name: "连接设备", exact: true }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByRole("button", { name: "忘记此端点凭据" }).click();
  await expect(dialog.getByRole("status")).toContainText("下次连接需重新输入");
  await expect(
    dialog.getByRole("button", { name: "忘记此端点凭据" }),
  ).toHaveCount(0);
  await expect(dialog.getByLabel("用户名", { exact: true })).toHaveAttribute(
    "required",
    "",
  );
  await expect(dialog).toContainText("SHA256:fixture");
  await page.keyboard.press("Escape");
  await page.getByRole("button", { name: "连接设备", exact: true }).click();
  await expect(page.getByRole("dialog")).not.toContainText(
    "留空用户名使用已保存凭据",
  );
  expect(calls).toBe(1);
});

test("connection modal traps keyboard focus and preserves saved settings after failure", async ({
  page,
}) => {
  const device = await sshFixture(page);
  const target = page.getByRole("button", { name: /^SSH Regression UI/ });
  await page.route("**/api/SaveConnection", async (route) => {
    const args = route.request().postDataJSON();
    Object.assign(device.endpoints[0]!, {
      fingerprint: args[2],
      legacySSH: args[3],
    });
    await route.fulfill({ json: { result: device } });
  });
  await page.route("**/api/Connect", async (route) => {
    expect(route.request().postDataJSON()[0]).toBe(device.id);
    await route.fulfill({ json: { error: "connection fixture failed" } });
  });
  await page.getByRole("button", { name: "连接设备", exact: true }).click();
  const dialog = page.getByRole("dialog");
  await target.evaluate((node) => (node as HTMLButtonElement).focus());
  expect(await target.evaluate((node) => node === document.activeElement)).toBe(
    false,
  );
  for (let i = 0; i < 18; i++) {
    await page.keyboard.press("Tab");
    expect(
      await dialog.evaluate((node) => node.contains(document.activeElement)),
    ).toBe(true);
  }
  await dialog.getByLabel("旧设备 SSH 兼容（仅此端点）").check();
  await dialog.getByRole("button", { name: "连接并读取", exact: true }).click();
  await expect(dialog.getByRole("alert")).toContainText(
    "connection fixture failed",
  );
  await page.keyboard.press("Escape");
  await expect(dialog).toHaveCount(0);
  await page.getByRole("button", { name: "连接设备", exact: true }).click();
  await expect(dialog.getByLabel("旧设备 SSH 兼容（仅此端点）")).toBeChecked();
  await expect(dialog).toContainText("SSH Regression");
});

test("backup import refreshes storage statistics and rejects an older response", async ({
  page,
}) => {
  await page.route("**/api/Info", async (route) => {
    const body = await (await route.fetch()).json();
    body.result.mode = "desktop";
    await route.fulfill({ json: body });
  });
  await page.goto("/");
  let reads = 0;
  const first = barrier();
  const release = barrier();
  await page.route("**/api/StorageStats", async (route) => {
    const call = ++reads;
    if (call === 1) {
      first.release();
      await release.promise;
    }
    await route.fulfill({
      json: {
        result: {
          databaseBytes: (call === 1 ? 1 : 3) * 1048576,
          recordBytes: 0,
          reclaimableBytes: 0,
          records: { snapshot: call === 1 ? 0 : 17 },
        },
      },
    });
  });
  await page.route("**/api/ImportBackup", (route) =>
    route.fulfill({ json: { result: "恢复成功" } }),
  );
  await page.getByRole("button", { name: "数据与帮助", exact: true }).click();
  await first.promise;
  await page
    .getByLabel("恢复包口令", { exact: true })
    .fill("fixture-passphrase-2026");
  await page.getByRole("button", { name: "从恢复包导入", exact: true }).click();
  await expect(page.locator(".settings-layout")).toContainText("恢复成功");
  expect(reads).toBe(1);
  release.release();
  await expect(page.locator(".settings-layout")).toContainText("3.00 MiB");
  await page.waitForLoadState("networkidle");
  await expect(page.locator(".settings-layout")).toContainText("17 / 0 / 0");
  await expect(page.locator(".settings-layout")).not.toContainText("1.00 MiB");
});

test("saved credentials stay intact and authentication payload contains only the selected method", async ({
  page,
}) => {
  const device = await sshFixture(page);
  const updates: unknown[][] = [];
  const connections: {
    username: string;
    password: string;
    privateKey: string;
    passphrase: string;
  }[] = [];
  let secretCalls = 0;
  await page.route("**/api/StoreCredentials", async (route) => {
    secretCalls++;
    await route.fulfill({
      json: { error: "Unexpected standalone secret write" },
    });
  });
  await page.route("**/api/SaveConnection", async (route) => {
    updates.push(route.request().postDataJSON());
    await route.fulfill({ json: { result: device } });
  });
  await page.route("**/api/Connect", async (route) => {
    connections.push(route.request().postDataJSON()[2]);
    await route.fulfill({ json: { error: "UI fixture: connection stopped" } });
  });
  await page.getByRole("button", { name: "连接设备", exact: true }).click();
  const dialog = page.getByRole("dialog");
  const save = dialog.getByLabel("使用当前 Windows 用户加密保存凭据");
  await expect(save).toBeDisabled();
  await dialog.getByRole("button", { name: "连接并读取", exact: true }).click();
  await expect(dialog.getByRole("alert")).toContainText("connection stopped");
  expect(updates[0]![4]).toBeNull();
  expect(connections[0]).toEqual({
    username: "",
    password: "",
    privateKey: "",
    passphrase: "",
  });
  await dialog.getByLabel("用户名", { exact: true }).fill("operator");
  await dialog.getByLabel("认证方式").selectOption("key");
  await dialog
    .getByLabel("私钥内容", { exact: true })
    .fill("fixture-key-that-must-be-cleared");
  await dialog
    .getByLabel("私钥口令", { exact: true })
    .fill("fixture-passphrase");
  await dialog.getByLabel("认证方式").selectOption("password");
  await dialog.getByLabel("密码", { exact: true }).fill("fixture-password");
  await save.check();
  await dialog.getByRole("button", { name: "连接并读取", exact: true }).click();
  await expect.poll(() => connections.length).toBe(2);
  expect(connections[1]).toEqual({
    username: "operator",
    password: "fixture-password",
    privateKey: "",
    passphrase: "",
  });
  expect(updates[1]![4]).toEqual(connections[1]);
  expect(secretCalls).toBe(0);
});

test("bootstrap submission freezes a coherent draft during credential storage", async ({
  page,
}) => {
  await createDevice(page, "UI-BOOTSTRAP-REGRESSION-" + Date.now(), "comware7");
  await page.getByRole("tab", { name: "重新开局", exact: true }).click();
  await page.getByLabel("管理接口").selectOption("GigabitEthernet0/1");
  await page
    .getByLabel("管理 IPv4 / 前缀", { exact: true })
    .fill("192.0.2.25/24");
  await page.getByLabel("新 SSH 用户名", { exact: true }).fill("operator");
  await page
    .getByLabel("新密码", { exact: true })
    .fill("Fixture-password-2026");
  await page.getByLabel("SSH 验证端口", { exact: true }).fill("2222");
  const entered = barrier();
  const release = barrier();
  await page.route("**/api/StoreCredentials", async (route) => {
    entered.release();
    await release.promise;
    await route.continue();
  });
  const plan = page.waitForRequest("**/api/CreatePlan");
  await page
    .getByRole("button", { name: "预览新开局计划", exact: true })
    .click();
  await entered.promise;
  await expect(
    page.getByLabel("管理 IPv4 / 前缀", { exact: true }),
  ).toBeDisabled();
  await expect(
    page.getByLabel("新 SSH 用户名", { exact: true }),
  ).toBeDisabled();
  await expect(
    page.getByRole("button", { name: "生成清空与重启计划", exact: true }),
  ).toBeDisabled();
  release.release();
  const intent = (await plan).postDataJSON()[2];
  expect(intent.interfaces[0].ipv4).toBe("192.0.2.25/24");
  expect(intent.ssh.verification).toEqual({
    host: "192.0.2.25",
    port: 2222,
    fingerprint: "SIMULATOR",
    legacySSH: false,
  });
  expect(intent.ssh.username).toBe("operator");
});

test("read-only startup output and implementation status are visible", async ({
  page,
}) => {
  await createDevice(page, "UI-STARTUP-REGRESSION-" + Date.now(), "rgos12");
  await expect(page.locator(".capability-grid")).toContainText("尚未实现");
  await expect(page.locator(".capability-grid")).toContainText(
    "未实现保存与读回验证",
  );
  await page.getByRole("tab", { name: "配置原文", exact: true }).click();
  await page.getByLabel("配置来源").selectOption("startup");
  await expect(page.locator(".config-output")).not.toContainText(
    "未取得此来源",
  );
  await expect(page.locator(".config-output")).not.toBeEmpty();
  await page.getByRole("button", { name: "断开", exact: true }).click();
  await page.getByRole("button", { name: "编辑设备", exact: true }).click();
  await expect(page.getByRole("dialog").getByLabel("设备系统")).toBeDisabled();
});

test("serial detection offers all ports and preserves explicit selection", async ({
  page,
}) => {
  const device = await sshFixture(page);
  await page.route("**/api/SerialPorts", (route) =>
    route.fulfill({
      json: {
        result: [
          {
            name: "COM3",
            usb: true,
            vid: "1111",
            pid: "2222",
            serialNumber: "fixture-A",
          },
          {
            name: "COM9",
            usb: true,
            vid: "3333",
            pid: "4444",
            serialNumber: "fixture-B",
          },
        ],
      },
    }),
  );
  const saved: (typeof device)[] = [];
  await page.route("**/api/SaveDevice", async (route) => {
    saved.push(route.request().postDataJSON()[0]);
    await route.fulfill({ json: { result: saved[0] } });
  });
  await page.getByRole("button", { name: "编辑设备", exact: true }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("连接方式").selectOption("serial");
  await dialog.getByRole("button", { name: "检测", exact: true }).click();
  const choices = dialog.getByLabel("检测到的串口");
  await expect(choices).toContainText("3333:4444 · fixture-B");
  await choices.selectOption("COM9");
  await dialog.getByRole("button", { name: "保存档案", exact: true }).click();
  await expect.poll(() => saved.length).toBe(1);
  expect(saved[0]!.endpoints[0]!.serialPort).toBe("COM9");
});

for (const accepted of [true, false]) {
  test(`uncertain credential removal ${accepted ? "reconciles the accepted reference" : "keeps the rejected reference"}`, async ({
    page,
  }) => {
    const device = await sshFixture(page);
    let lookups = 0;
    let inventories = 0;
    page.on("request", (request) => {
      if (request.url().endsWith("/api/Device")) lookups++;
      if (request.url().endsWith("/api/Devices")) inventories++;
    });
    await page.route("**/api/ForgetCredentials", async (route) => {
      if (accepted) device.endpoints[0]!.credentialRef = "";
      await route.fulfill({ status: 503, json: { error: "FORGET_UNCERTAIN" } });
    });
    await page.getByRole("button", { name: "连接设备", exact: true }).click();
    const dialog = page.getByRole("dialog");
    await dialog.getByRole("button", { name: "忘记此端点凭据" }).click();
    if (accepted) {
      await expect(dialog.getByRole("status")).toContainText(
        "下次连接需重新输入",
      );
      await expect(
        dialog.getByRole("button", { name: "忘记此端点凭据" }),
      ).toHaveCount(0);
    } else {
      await expect(dialog.getByRole("alert")).toContainText("FORGET_UNCERTAIN");
      await expect(
        dialog.getByRole("button", { name: "忘记此端点凭据" }),
      ).toBeEnabled();
    }
    expect(lookups).toBe(1);
    expect(inventories).toBe(0);
    await page.keyboard.press("Escape");
    await page.getByRole("button", { name: "连接设备", exact: true }).click();
    await expect(
      page.getByRole("dialog").getByRole("button", { name: "忘记此端点凭据" }),
    ).toHaveCount(accepted ? 0 : 1);
  });
}
