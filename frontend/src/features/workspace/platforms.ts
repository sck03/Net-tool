import type { DeviceSummary } from "../../shared/types";
export const devicePlatform = (
  device?: Pick<DeviceSummary, "platform" | "identity">,
) =>
  device?.platform === "auto"
    ? device.identity?.os || "auto"
    : device?.platform || "";
