import type { Device } from "../../shared/types";
export const devicePlatform = (device?: Device) =>
  device?.platform === "auto"
    ? device.identity?.os || "auto"
    : device?.platform || "";
