import type { Capability } from "./types";

export const implemented = (capabilities: Capability[], id: string) =>
  capabilities.some(
    (capability) => capability.id === id && capability.implemented,
  );

export const enabled = (capabilities: Capability[], id: string) =>
  capabilities.some((capability) => capability.id === id && capability.enabled);
