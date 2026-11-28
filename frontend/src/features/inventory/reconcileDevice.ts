import { api } from "../../shared/api";
import type { Device, Endpoint } from "../../shared/types";

export type DeviceReconciler = (id: string, value: Device | null) => void;

// Read once after an uncertain mutation. A successful read updates inventory even
// if the intended change was rejected; a failed read must never imply deletion.
export async function reconcileDeviceChange(
  id: string,
  mutate: () => Promise<Device>,
  accepted: (value: Device) => boolean,
  reconcile: DeviceReconciler,
): Promise<Device> {
  try {
    return await mutate();
  } catch (failure) {
    let actual: Device | null;
    try {
      actual = await api.device(id);
    } catch {
      throw failure;
    }
    reconcile(id, actual);
    if (actual && accepted(actual)) return actual;
    throw failure;
  }
}

function endpointState(value: Endpoint) {
  return {
    ...value,
    legacySSH: !!value.legacySSH,
    host:
      value.kind === "ssh"
        ? value.host.toLowerCase().replace(/\.$/, "")
        : value.host,
  };
}

// Compare only editable fields; timestamps and discovered identity belong to the
// backend. Be conservative if server normalization changes an endpoint spelling.
export function matchesDeviceEdit(actual: Device, intended: Device): boolean {
  if (
    actual.name !== intended.name ||
    actual.group !== intended.group ||
    actual.platform !== intended.platform
  )
    return false;
  if (
    JSON.stringify(actual.protectedInterfaces) !==
      JSON.stringify(intended.protectedInterfaces) ||
    actual.endpoints.length !== intended.endpoints.length
  )
    return false;
  return intended.endpoints.every((endpoint, index) => {
    const wanted = endpointState(endpoint);
    const found = endpointState(actual.endpoints[index]!);
    return (Object.keys(wanted) as (keyof Endpoint)[]).every(
      (key) => wanted[key] === found[key],
    );
  });
}
