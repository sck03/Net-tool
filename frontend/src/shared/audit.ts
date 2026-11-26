export interface AuditDevice {
  name: string;
  platform: string;
  model: string;
  config: string;
}
export interface AuditInput {
  devices: AuditDevice[];
  reserved: string[];
}
export interface AuditReport {
  findings: {
    code: string;
    severity: string;
    device: string;
    message: string;
  }[];
  addresses: {
    device: string;
    interface: string;
    address: string;
    network: string;
  }[];
  limitations: string[];
}
