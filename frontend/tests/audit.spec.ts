import { test, expect } from "./fixtures";

test("large audit results bound rendered rows while exporting the complete report", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("button", { name: "配置检查", exact: true }).click();
  await page.getByLabel("配置文本 1", { exact: true }).fill("sysname audit");
  const report = {
    addresses: Array.from({ length: 121 }, (_, index) => ({
      device: "fixture",
      interface: "GE" + (index + 1),
      address: "192.0.2.1/24",
      network: "192.0.2.0/24",
    })),
    findings: Array.from({ length: 121 }, (_, index) => ({
      device: "fixture",
      severity: "warning",
      code: "fixture",
      message: "发现 " + (index + 1),
    })),
    limitations: [],
    dhcp: [],
  };
  await page.route("**/api/ReviewConfigs", (route) =>
    route.fulfill({ json: { result: report } }),
  );
  await page.getByRole("button", { name: "检查配置", exact: true }).click();
  const result = page.getByRole("region", { name: "检查结果", exact: true });
  await expect(result.locator("tbody tr")).toHaveCount(50);
  await expect(result.locator(".audit-finding")).toHaveCount(50);
  await result
    .getByRole("navigation")
    .first()
    .getByRole("button", { name: "下一页" })
    .click();
  await expect(result.locator("tbody tr").first()).toContainText("GE51");
  const download = page.waitForEvent("download");
  await result.getByRole("button", { name: "导出报告" }).click();
  const stream = await (await download).createReadStream();
  const chunks: Buffer[] = [];
  for await (const chunk of stream!) chunks.push(Buffer.from(chunk));
  const exported = JSON.parse(Buffer.concat(chunks).toString("utf8"));
  expect(exported.addresses).toHaveLength(121);
  expect(exported.findings).toHaveLength(121);
  await page.unrouteAll({ behavior: "wait" });
});

test("DHCP ranges expose class-only scope and invalidate a report after a failed import", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("button", { name: "配置检查", exact: true }).click();
  await page.getByLabel("系统分支 1", { exact: true }).selectOption("comware7");
  await page
    .getByLabel("配置文本 1", { exact: true })
    .fill(
      "dhcp server ip-pool clients\n network 172.23.0.0 mask 24\n class selected range 172.23.0.200 172.23.0.229\n" +
        Array.from(
          { length: 60 },
          (_, index) => ` forbidden-ip 172.23.0.${index + 10}`,
        ).join("\n") +
        "\nquit\ndhcp server ip-pool fixed\n static-bind ip-address 172.23.0.240 hardware-address 0011-2233-4455\nquit",
    );
  await page
    .getByLabel("拟新增静态 IPv4 地址", { exact: true })
    .fill("172.23.0.100 172.23.0.229 172.23.0.240");
  await page.getByRole("button", { name: "检查配置", exact: true }).click();
  const result = page.getByRole("region", { name: "检查结果", exact: true });
  await expect(result).toContainText("普通终端可能无法获取地址");
  await expect(result).toContainText("172.23.0.229 落入");
  await expect(result).not.toContainText("172.23.0.100 落入");
  await expect(result).toContainText("172.23.0.240 已在 DHCP 静态绑定中使用");
  const ranges = page.getByRole("region", {
    name: "DHCP 地址范围",
    exact: true,
  });
  await expect(ranges.locator("tbody tr")).toHaveCount(50);
  await ranges.getByRole("button", { name: "下一页" }).click();
  await expect(ranges).toContainText("用户类地址段 · selected");
  await expect(ranges).toContainText("静态绑定地址");
  const download = page.waitForEvent("download");
  await result.getByRole("button", { name: "导出报告" }).click();
  const stream = await (await download).createReadStream();
  const chunks: Buffer[] = [];
  for await (const chunk of stream!) chunks.push(Buffer.from(chunk));
  const text = Buffer.concat(chunks).toString("utf8");
  expect(JSON.parse(text).dhcp).toHaveLength(62);
  expect(text).not.toContain("0011-2233-4455");
  await page.screenshot({
    path: "test-results/evidence/dhcp-ranges.png",
    fullPage: true,
  });
  await page.getByLabel("导入配置 1", { exact: true }).setInputFiles({
    name: "invalid.cfg",
    mimeType: "text/plain",
    buffer: Buffer.from([0xff]),
  });
  await expect(page.getByRole("alert")).toContainText("无法以 UTF-8 读取");
  await expect(result).toHaveCount(0);
});

test("offline configuration review keeps V5 separate and invalidates edited results", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("button", { name: "配置检查", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "配置检查", exact: true }),
  ).toBeVisible();
  await page
    .getByLabel("配置文本 1", { exact: true })
    .fill(
      "interface Vlan-interface1\n ip address 10.50.0.1 255.255.254.0\nquit\nip route-static 10.50.1.0 24 10.50.1.254\ninterface Bridge-Aggregation1\n dhcp-snooping trust\nquit",
    );
  await page.getByRole("button", { name: "检查配置", exact: true }).click();
  const result = page.getByRole("region", { name: "检查结果", exact: true });
  await expect(result).toBeVisible();
  await expect(
    result.getByRole("cell", { name: "10.50.0.0/23", exact: true }),
  ).toBeVisible();
  await expect(result).toContainText("比直连路由更具体");
  await expect(result).not.toContainText("发现 V7 风格");
  await page
    .getByLabel("拟新增静态 IPv4 地址", { exact: true })
    .fill("10.50.0.50");
  await expect(result).toHaveCount(0);
  await page.getByRole("button", { name: "添加设备配置", exact: true }).click();
  await page.getByLabel("系统分支 2", { exact: true }).selectOption("comware7");
  await page
    .getByLabel("配置文本 2", { exact: true })
    .fill(
      "interface GigabitEthernet0/0\n ip address 10.50.0.2 23\nquit\ndhcp server ip-pool staff\n network 10.50.0.0 mask 255.255.254.0\n address range 10.50.0.10 10.50.0.100\nquit\nlocal-user demo\n password simple PRIVATE-TEST-SECRET\nquit\ninterface Dialer1\n nat server protocol tcp global current-interface 443 inside 10.50.0.20 443\nquit\ninterface Dialer2\n nat server protocol tcp global current-interface 443 inside 10.50.0.20 443\nquit",
    );
  await page.getByRole("button", { name: "检查配置", exact: true }).click();
  await expect(result).toContainText("10.50.0.50");
  await expect(result).not.toContainText("PRIVATE-TEST-SECRET");
  await expect(result).toContainText("在多个接口发布");
  const download = page.waitForEvent("download");
  await page.getByRole("button", { name: "导出报告", exact: true }).click();
  expect((await download).suggestedFilename()).toBe(
    "configuration-review.json",
  );
  await page.getByRole("button", { name: "数据与帮助", exact: true }).click();
  await page.getByRole("button", { name: "配置检查", exact: true }).click();
  await expect(page.getByLabel("配置文本 1", { exact: true })).toHaveValue("");
  await page.getByLabel("导入配置 1", { exact: true }).setInputFiles({
    name: "switch.cfg",
    mimeType: "text/plain",
    buffer: Buffer.from(
      "interface Vlan-interface9\n ip address 172.27.0.1 24\nquit\n",
    ),
  });
  await expect(page.getByLabel("配置文本 1", { exact: true })).toHaveValue(
    /172\.27\.0\.1/,
  );
  await page.getByRole("button", { name: "检查配置", exact: true }).click();
  await expect(
    page.getByRole("cell", { name: "172.27.0.0/24", exact: true }),
  ).toBeVisible();
});
