export interface Endpoint {
  id: string;
  kind: "sim" | "ssh" | "serial";
  host: string;
  port: number;
  fingerprint: string;
  legacySSH?: boolean;
  serialPort: string;
  baud: number;
  dataBits: number;
  stopBits: number;
  parity: string;
  flowControl: string;
  credentialRef: string;
}
export interface Identity {
  vendor: string;
  model: string;
  os: string;
  software: string;
  serial: string;
  mode: string;
}
export interface Device {
  id: string;
  name: string;
  group: string;
  platform: string;
  endpoints: Endpoint[];
  protectedInterfaces: string[];
  identity?: Identity;
  createdAt: string;
}
export interface Capability {
  id: string;
  status: string;
  enabled: boolean;
  reason: string;
}
export interface SessionInfo {
  deviceId: string;
  connected: boolean;
  manualId?: string;
  endpointId: string;
  latestSnapshotId: string;
  capabilities: Capability[];
}
export interface TerminalInfo {
  id: string;
  deviceId: string;
  endpointId: string;
}
export interface TerminalOutput {
  data: string;
  cursor: number;
  closed: boolean;
  reason: string;
}
export interface CommandReference {
  id: string;
  category: string;
  title: string;
  command: string;
  view: string;
  scope: string;
  effect: string;
  notes: string;
  source: string;
  evidence: string;
}
export interface Port {
  name: string;
  description: string;
  enabled: boolean;
  mode: string;
  accessVlan: number;
  pvid: number;
  allowed: number[];
  ipv4: string;
  protected: boolean;
  unknown: string[];
}
export interface Route {
  prefix: string;
  nextHop: string;
}
export interface State {
  sysname: string;
  interfaces: Record<string, Port>;
  vlans: Record<string, string>;
  routes: Route[];
  sshUsers: string[];
  sshEnabled: boolean;
  unknown: string[];
}
export interface ConfigFile {
  path: string;
  status: string;
  raw: string;
}
export interface Snapshot {
  id: string;
  deviceId: string;
  identity: Identity;
  at: string;
  raw: string;
  startupRaw: string;
  main: ConfigFile;
  backup: ConfigFile;
  state: State;
  complete: boolean;
  problems: string[];
  fingerprint: string;
  restoreScope: string;
}
export type HistoryPage<T> = { items: T[]; next: string };
export type SnapshotSummary = Pick<
  Snapshot,
  "id" | "deviceId" | "at" | "complete"
>;
export interface InterfaceChange {
  name: string;
  description?: string;
  enabled?: boolean;
  mode?: string;
  accessVlan?: number;
  pvid?: number;
  addVlans?: number[];
  removeVlans?: number[];
  ipv4?: string;
}
export interface Intent {
  sysname?: string;
  vlans?: { id: number; name?: string; delete: boolean }[];
  interfaces?: InterfaceChange[];
  routes?: (Route & { delete: boolean })[];
  ssh?: {
    username: string;
    secretRef: string;
    managementHost: string;
    fingerprint: string;
  };
}
export interface Step {
  command: string;
  secretRef?: string;
  purpose: string;
  effect: string;
  replies?: { pattern: string; answer: string }[];
}
export interface Plan {
  id: string;
  deviceId: string;
  snapshotId: string;
  identity: Identity;
  profileVersion: string;
  epoch: number;
  sessionId: string;
  kind: string;
  at: string;
  intent: Intent;
  diff: { resource: string; before: string; after: string }[];
  steps: Step[];
  warnings: string[];
  required: string[];
  executable: boolean;
  blockReason: string;
  digest: string;
}
export interface Job {
  saveRequested: boolean;
  id: string;
  planId: string;
  deviceId: string;
  requestId: string;
  kind: string;
  status: string;
  applied: string;
  verified: string;
  persisted: string;
  at: string;
  finishedAt: string;
  error: string;
  recovery: string;
  afterSnapshotId: string;
  evidenceSnapshotIds?: string[];
  events: {
    sequence: number;
    at: string;
    stage: string;
    step: number;
    message: string;
    effect: string;
  }[];
}
export interface Credentials {
  username: string;
  password: string;
  privateKey: string;
  passphrase: string;
}
export interface StorageStats {
  databaseBytes: number;
  reclaimableBytes: number;
  recordBytes: number;
  records: Record<string, number>;
}
export interface MaintenanceResult {
  before: StorageStats;
  after: StorageStats;
  deleted: Record<string, number>;
}
export const blankCredentials = (): Credentials => ({
  username: "",
  password: "",
  privateKey: "",
  passphrase: "",
});
export const blankEndpoint = (kind: Endpoint["kind"] = "sim"): Endpoint => ({
  id: "",
  kind,
  host: "",
  port: 22,
  fingerprint: "",
  serialPort: "COM1",
  baud: 9600,
  dataBits: 8,
  stopBits: 1,
  parity: "none",
  flowControl: "none",
  credentialRef: "",
});
