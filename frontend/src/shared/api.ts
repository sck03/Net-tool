import type {
  Device,
  Credentials,
  SessionInfo,
  Snapshot,
  SnapshotSummary,
  HistoryPage,
  Intent,
  Plan,
  Job,
  TerminalInfo,
  TerminalOutput,
  CommandReference,
} from "./types";
declare global {
  interface Window {
    go?: {
      bridge?: {
        App?: Record<string, (...args: unknown[]) => Promise<unknown>>;
      };
    };
    runtime?: unknown;
  }
}
let token = "";
async function call<T>(method: string, ...args: unknown[]): Promise<T> {
  const binding = window.go?.bridge?.App?.[method];
  if (binding) return (await binding(...args)) as T;
  // The browser review server is local, token protected and simulator-only.
  if (!token) {
    const r = await fetch("/review-token", { credentials: "same-origin" });
    if (!r.ok)
      throw new Error("请启动 NetWorkbench 桌面程序或本地模拟审阅服务");
    token = await r.text();
  }
  const r = await fetch("/api/" + method, {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-Review-Token": token },
    body: JSON.stringify(args),
  });
  const data = await r.json();
  if (!r.ok || data.error) throw new Error(data.error || "请求失败");
  return data.result as T;
}
export const api = {
  reviewConfigs: (input: import("./audit").AuditInput) =>
    call<import("./audit").AuditReport>("ReviewConfigs", input),
  platforms: () =>
    call<{ id: string; label: string; vendor: string; readOnly: boolean }[]>(
      "Platforms",
    ),
  readCommands: (id: string) => call<string[]>("ReadCommands", id),
  devices: () => call<Device[]>("Devices"),
  sessions: () => call<SessionInfo[]>("Sessions"),
  saveDevice: (d: Device) => call<Device>("SaveDevice", d),
  deleteDevice: (id: string) => call<void>("DeleteDevice", id),
  connect: (id: string, endpoint: string, c: Credentials) =>
    call<Snapshot>("Connect", id, endpoint, c),
  disconnect: (id: string) => call<void>("Disconnect", id),
  collect: (id: string) => call<Snapshot>("Collect", id),
  snapshot: (id: string) => call<Snapshot>("Snapshot", id),
  snapshots: (id: string, cursor = "") =>
    call<HistoryPage<SnapshotSummary>>("Snapshots", id, cursor),
  plan: (id: string, snapshot: string, intent: Intent, kind = "change") =>
    call<Plan>("CreatePlan", id, snapshot, intent, kind),
  execute: (id: string, digest: string, request: string, save: boolean) =>
    call<Job>("Execute", id, digest, request, save),
  jobs: (id: string, cursor = "") => call<HistoryPage<Job>>("Jobs", id, cursor),
  job: (id: string) => call<Job>("Job", id),
  cancel: (id: string) => call<void>("Cancel", id),
  credentials: (c: Credentials) => call<string>("StoreCredentials", c),
  probe: (host: string, port: number, legacySSH = false) =>
    call<string>("ProbeWithOptions", host, port, legacySSH),
  serialPorts: () =>
    call<{ name: string; vid: string; pid: string; serialNumber: string }[]>(
      "SerialPorts",
    ),
  runQuery: (id: string, q: string) => call<string>("RunQuery", id, q),
  openTerminal: (id: string, endpoint: string, credentials: Credentials) =>
    call<TerminalInfo>("OpenTerminal", id, endpoint, credentials, 100, 30),
  readTerminal: (id: string, cursor: number) =>
    call<TerminalOutput>("ReadTerminal", id, cursor),
  writeTerminal: (id: string, sequence: number, data: string) =>
    call<void>("WriteTerminal", id, sequence, data),
  resizeTerminal: (id: string, cols: number, rows: number) =>
    call<void>("ResizeTerminal", id, cols, rows),
  closeTerminal: (id: string) => call<void>("CloseTerminal", id),
  commandReference: (platform: string) =>
    call<CommandReference[]>("CommandReference", platform),
  fault: (id: string, value: string) =>
    call<void>("SimulationFault", id, value),
  exportBackup: (password: string) => call<string>("ExportBackup", password),
  importBackup: (password: string) => call<string>("ImportBackup", password),
  info: () =>
    call<{ version: string; mode: string; dataDirectory: string }>("Info"),
};
export const errorText = (e: unknown) =>
  e instanceof Error ? e.message : String(e);
