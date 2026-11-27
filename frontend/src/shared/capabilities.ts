import type { Capability, CapabilityID } from "./types";

export const implemented = (capabilities: Capability[], id: CapabilityID) =>
  capabilities.some(
    (capability) => capability.id === id && capability.implemented,
  );

export const enabled = (capabilities: Capability[], id: CapabilityID) =>
  capabilities.some((capability) => capability.id === id && capability.enabled);
