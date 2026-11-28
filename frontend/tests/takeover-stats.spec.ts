import { test, expect } from "@playwright/test";
import { barrier, endpoint } from "./helpers";
import { createSSRApp } from "vue";
import { renderToString } from "vue/server-renderer";
import { api } from "../src/shared/api";
import { useStorageActions } from "../src/features/settings/useStorageActions";
import type { StorageStats } from "../src/shared/types";

test("statistics invalidated in the completion microtask start a fresh read", async () => {
  let actions!: ReturnType<typeof useStorageActions>;
  await renderToString(
    createSSRApp({
      setup() {
        actions = useStorageActions(
          async () => {},
          () => false,
        );
        return () => null;
      },
    }),
  );
  let resolve!: (value: StorageStats) => void;
  const pending = new Promise<StorageStats>((r) => {
    resolve = r;
  });
  const original = api.storageStats;
  let reads = 0;
  const fresh: StorageStats = {
    databaseBytes: 2,
    reclaimableBytes: 0,
    recordBytes: 0,
    records: {},
  };
  api.storageStats = () => (++reads === 1 ? pending : Promise.resolve(fresh));
  try {
    const first = actions.refreshStats();
    resolve({ ...fresh, databaseBytes: 1 });
    const invalidation = new Promise<void>((done, reject) => {
      queueMicrotask(() => {
        actions.refreshStats(true).then(done, reject);
      });
    });
    await Promise.all([first, invalidation]);
    expect(reads).toBe(2);
    expect(actions.state.stats?.databaseBytes).toBe(2);
  } finally {
    api.storageStats = original;
  }
});

test("SSH terminal takeover is one request and a rejected login keeps the connection", async ({
  page,
}) => {
  const device = {
    id: "takeover-ui",
    name: "Takeover SSH",
    group: "UI",
    platform: "comware5",
    endpoints: [
      {
        ...endpoint,
        id: "ssh",
        kind: "ssh",
        host: "192.0.2.42",
        fingerprint: "SHA256:fixture",
      },
    ],
    protectedInterfaces: [],
    createdAt: "",
  };
  await page.route("**/api/Devices", (route) =>
    route.fulfill({ json: { result: [device] } }),
  );
  await page.route("**/api/Device", (route) =>
    route.fulfill({ json: { result: device } }),
  );
  await page.route("**/api/Sessions", (route) =>
    route.fulfill({
      json: {
        result: [
          {
            deviceId: device.id,
            endpointId: "ssh",
            connected: true,
            latestSnapshotId: "",
            capabilities: [],
          },
        ],
      },
    }),
  );
  let premature = 0;
  for (const method of ["Disconnect", "SaveConnection"]) {
    await page.route("**/api/" + method, (route) => {
      premature++;
      return route.fulfill({ json: { error: "unexpected split takeover" } });
    });
  }
  const requests: unknown[][] = [];
  await page.route("**/api/OpenTerminal", (route) => {
    requests.push(route.request().postDataJSON());
    return route.fulfill({ json: { error: "凭据校验失败" } });
  });
  await page.goto("/");
  await page
    .getByRole("button", { name: "进入真实设备环境", exact: true })
    .click();
  await page.getByRole("tab", { name: "手工终端", exact: true }).click();
  await page.getByRole("button", { name: "打开手工终端", exact: true }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("用户名", { exact: true }).fill("operator");
  await dialog.getByLabel("使用当前 Windows 用户加密保存凭据").check();
  await dialog
    .getByRole("button", { name: "打开手工终端", exact: true })
    .click();
  await expect(dialog.getByRole("alert")).toContainText("凭据校验失败");
  expect(premature).toBe(0);
  expect(requests).toHaveLength(1);
  expect(requests[0]).toEqual([
    device.id,
    "ssh",
    { username: "operator", password: "", privateKey: "", passphrase: "" },
    100,
    30,
    { fingerprint: "SHA256:fixture", legacySSH: false, saveCredentials: true },
  ]);
  await dialog.getByRole("button", { name: "取消", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "断开", exact: true }),
  ).toBeEnabled();
});

test("statistics share in-flight reads and refresh after maintenance invalidates an old reply", async ({
  page,
}) => {
  const entered = barrier(),
    release = barrier();
  let reads = 0;
  const stats = (mib: number) => ({
    databaseBytes: mib * 1048576,
    reclaimableBytes: 0,
    recordBytes: 0,
    records: {},
  });
  await page.route("**/api/StorageStats", async (route) => {
    const read = ++reads;
    if (read === 1) {
      entered.release();
      await release.promise;
    }
    await route.fulfill({ json: { result: stats(read) } });
  });
  await page.route("**/api/MaintainStorage", (route) =>
    route.fulfill({
      json: { result: { before: stats(1), after: stats(2), deleted: {} } },
    }),
  );
  try {
    await page.goto("/");
    await page.getByRole("button", { name: "数据与帮助", exact: true }).click();
    await entered.promise;
    for (let i = 0; i < 3; i++) {
      await page.getByRole("button", { name: "配置检查", exact: true }).click();
      await page
        .getByRole("button", { name: "数据与帮助", exact: true })
        .click();
      await expect(page.locator(".settings-layout")).toBeVisible();
    }
    expect(reads).toBe(1);
    await page
      .getByRole("button", { name: "整理过期数据并回收空间", exact: true })
      .click();
    await expect(page.locator(".settings-layout")).toContainText("已清理");
    release.release();
    await expect(
      page
        .locator(".settings-layout .key-value")
        .filter({ hasText: "数据库页占用" }),
    ).toContainText("2.00 MiB");
    await expect(
      page.getByRole("button", { name: "整理过期数据并回收空间", exact: true }),
    ).toBeEnabled();
    await page.getByRole("button", { name: "配置检查", exact: true }).click();
    await page.getByRole("button", { name: "数据与帮助", exact: true }).click();
    await expect(
      page
        .locator(".settings-layout .key-value")
        .filter({ hasText: "数据库页占用" }),
    ).toContainText("2.00 MiB");
    expect(reads).toBe(2);
  } finally {
    release.release();
    await page.unrouteAll({ behavior: "wait" });
  }
});
