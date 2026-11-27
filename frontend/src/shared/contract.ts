import type { AuditInput, AuditReport } from "./audit";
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
  StorageStats,
  MaintenanceResult,
} from "./types";

export interface SerialPort {
  name: string;
  usb: boolean;
  vid: string;
  pid: string;
  serialNumber: string;
}
export interface AppInfo {
  version: string;
  mode: string;
  dataDirectory: string;
}
export interface Platform {
  id: string;
  label: string;
  vendor: string;
  readOnly: boolean;
}

// One explicit contract for native bindings and the simulator HTTP transport.
// Call sites infer both argument tuples and results from the method name.
export interface BridgeContract {
  ReviewConfigs(input: AuditInput): Promise<AuditReport>;
  Platforms(): Promise<Platform[]>;
  ReadCommands(id: string): Promise<string[]>;
  Devices(): Promise<Device[]>;
  Sessions(): Promise<SessionInfo[]>;
  SaveDevice(device: Device): Promise<Device>;
  SaveConnection(
    id: string,
    endpoint: string,
    fingerprint: string,
    legacy: boolean,
    credential: Credentials | null,
  ): Promise<Device>;
  DeleteDevice(id: string): Promise<void>;
  Connect(
    id: string,
    endpoint: string,
    credential: Credentials,
  ): Promise<Snapshot>;
  Disconnect(id: string): Promise<void>;
  Collect(id: string): Promise<Snapshot>;
  Snapshot(id: string): Promise<Snapshot>;
  Snapshots(id: string, cursor: string): Promise<HistoryPage<SnapshotSummary>>;
  CreatePlan(
    id: string,
    snapshot: string,
    intent: Intent,
    kind: string,
  ): Promise<Plan>;
  Execute(
    id: string,
    digest: string,
    request: string,
    save: boolean,
  ): Promise<Job>;
  Jobs(id: string, cursor: string): Promise<HistoryPage<Job>>;
  Job(id: string): Promise<Job>;
  Cancel(id: string): Promise<void>;
  StoreCredentials(credential: Credentials): Promise<string>;
  ProbeWithOptions(
    host: string,
    port: number,
    legacy: boolean,
  ): Promise<string>;
  SerialPorts(): Promise<SerialPort[]>;
  RunQuery(id: string, query: string): Promise<string>;
  OpenTerminal(
    id: string,
    endpoint: string,
    credential: Credentials,
    cols: number,
    rows: number,
  ): Promise<TerminalInfo>;
  ReadTerminal(id: string, cursor: number): Promise<TerminalOutput>;
  WriteTerminal(id: string, sequence: number, data: string): Promise<void>;
  ResizeTerminal(id: string, cols: number, rows: number): Promise<void>;
  CloseTerminal(id: string): Promise<void>;
  CommandReference(platform: string): Promise<CommandReference[]>;
  SimulationFault(id: string, value: string): Promise<void>;
  ExportBackup(password: string): Promise<string>;
  ImportBackup(password: string): Promise<string>;
  StorageStats(): Promise<StorageStats>;
  MaintainStorage(): Promise<MaintenanceResult>;
  Info(): Promise<AppInfo>;
}
