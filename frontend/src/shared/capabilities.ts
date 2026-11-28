import type { Capability, CapabilityID } from "./types";

export const interfaceIPv4Constraints = (capabilities: Capability[]) =>
  capabilities.find((capability) => capability.id === "interface.ipv4")?.ipv4;

export const implemented = (capabilities: Capability[], id: CapabilityID) =>
  capabilities.some(
    (capability) => capability.id === id && capability.implemented,
  );

export const enabled = (capabilities: Capability[], id: CapabilityID) =>
  capabilities.some((capability) => capability.id === id && capability.enabled);
