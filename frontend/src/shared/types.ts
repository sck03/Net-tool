export type * from "./generated-contract";
import type { Credentials, Endpoint } from "./generated-contract";
export type HistoryPage<T> = { items: T[]; next: string };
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
