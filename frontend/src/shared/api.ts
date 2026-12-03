import type {
  Device,
  Credentials,
  Intent,
  SSHConnectionSettings,
  AuditInput,
} from "./types";
import { normalizeResult, type BridgeContract } from "./generated-contract";
declare global {
  interface Window {
    go?: { bridge?: { App?: Partial<BridgeContract> } };
    runtime?: unknown;
  }
}
// All startup calls share one token fetch; a failure clears it for a later
// explicit request. Never retry a mutation or mix desktop and review transports.
let tokenRequest: Promise<string> | undefined;
function reviewToken() {
  if (tokenRequest) return tokenRequest;
  const pending = fetch("/review-token", {
    credentials: "same-origin",
  })
    .then(async (response) => {
      if (!response.ok)
        throw new Error("请启动 NetWorkbench 桌面程序或本地模拟审阅服务");
      return response.text();
    })
    .catch((error) => {
      if (tokenRequest === pending) tokenRequest = undefined;
      throw error;
    });
  tokenRequest = pending;
  return pending;
}
async function call<K extends keyof BridgeContract>(
  method: K,
  ...args: Parameters<BridgeContract[K]>
): Promise<Awaited<ReturnType<BridgeContract[K]>>> {
  const bridge = window.go?.bridge?.App;
  let result: unknown;
  if (bridge) {
    const binding = bridge[method];
    if (typeof binding !== "function")
      throw new Error(
        `桌面程序与界面版本不一致：缺少 ${method}，请使用同一构建版本。`,
      );
    result = await (binding as (...values: unknown[]) => Promise<unknown>)(
      ...args,
    );
  } else {
    const pendingToken = reviewToken();
    const token = await pendingToken;
    const r = await fetch("/api/" + method, {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-Review-Token": token },
      body: JSON.stringify(args),
    });
    if (r.status === 403) {
      // A response from an older token must not evict a freshly fetched one.
      if (tokenRequest === pendingToken) tokenRequest = undefined;
      throw new Error("审阅服务认证已失效，请重新操作；当前请求未自动重试。");
    }
    const data = await r.json();
    if (!r.ok || data.error) throw new Error(data.error || "请求失败");
    result = data.result;
  }
  return normalizeResult(method, result) as Awaited<
    ReturnType<BridgeContract[K]>
  >;
}
export const api = {
  reviewConfigs: (input: AuditInput) => call("ReviewConfigs", input),
  platforms: () => call("Platforms"),
  readCommands: (id: string) => call("ReadCommands", id),
  devices: (cursor = "") => call("Devices", cursor),
  device: (id: string) => call("Device", id),
  sessions: () => call("Sessions"),
  saveDevice: (device: Device, requestID = "") =>
    call("SaveDevice", device, requestID),
  saveConnection: (
    id: string,
    endpoint: string,
    fingerprint: string,
    legacy: boolean,
    credential: Credentials | null,
  ) => call("SaveConnection", id, endpoint, fingerprint, legacy, credential),
  deleteDevice: (id: string) => call("DeleteDevice", id),
  forgetCredentials: (id: string, endpoint: string) =>
    call("ForgetCredentials", id, endpoint),
  connect: (id: string, endpoint: string, credential: Credentials) =>
    call("Connect", id, endpoint, credential),
  disconnect: (id: string) => call("Disconnect", id),
  collect: (id: string) => call("Collect", id),
  snapshot: (id: string) => call("Snapshot", id),
  snapshotSource: (id: string, source: string, page = 1) =>
    call("SnapshotSource", id, source, page),
  snapshots: (id: string, cursor = "") => call("Snapshots", id, cursor),
  plan: (
    id: string,
    snapshot: string,
    intent: Intent,
    kind = "change",
    credential: Credentials | null = null,
  ) => call("CreatePlan", id, snapshot, intent, kind, credential),
  execute: (id: string, digest: string, request: string, save: boolean) =>
    call("Execute", id, digest, request, save),
  jobs: (id: string, cursor = "") => call("Jobs", id, cursor),
  jobEvents: (id: string, after: number) => call("JobEvents", id, after),
  jobStatus: (id: string) => call("JobStatus", id),
  storedPlan: (id: string) => call("Plan", id),
  cancel: (id: string) => call("Cancel", id),
  probe: (host: string, port: number, legacy = false) =>
    call("ProbeWithOptions", host, port, legacy),
  serialPorts: () => call("SerialPorts"),
  queryPage: (id: string, page: number) => call("QueryPage", id, page),
  releaseQuery: (id: string) => call("ReleaseQuery", id),
  runQuery: (id: string, query: string) => call("RunQuery", id, query),
  openTerminal: (
    id: string,
    endpoint: string,
    credential: Credentials,
    settings: SSHConnectionSettings | null = null,
  ) => call("OpenTerminal", id, endpoint, credential, 100, 30, settings),
  attachTerminal: (id: string, clientID: string, recoverOnly = false) =>
    call("AttachTerminal", id, clientID, recoverOnly),
  readTerminal: (id: string, epoch: number, cursor: number) =>
    call("ReadTerminal", id, epoch, cursor),
  writeTerminal: (id: string, epoch: number, sequence: number, data: string) =>
    call("WriteTerminal", id, epoch, sequence, data),
  resizeTerminal: (id: string, epoch: number, cols: number, rows: number) =>
    call("ResizeTerminal", id, epoch, cols, rows),
  closeTerminal: (id: string, epoch: number) =>
    call("CloseTerminal", id, epoch),
  commandReference: (platform: string) => call("CommandReference", platform),
  fault: (id: string, value: string) => call("SimulationFault", id, value),
  exportBackup: (password: string) => call("ExportBackup", password),
  importBackup: (password: string) => call("ImportBackup", password),
  storageStats: () => call("StorageStats"),
  previewMaintenance: () => call("PreviewMaintenance"),
  maintainStorage: () => call("MaintainStorage"),
  info: () => call("Info"),
};
export const errorText = (e: unknown) =>
  e instanceof Error ? e.message : String(e);
