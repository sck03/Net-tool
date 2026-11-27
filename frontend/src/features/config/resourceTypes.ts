import type { Capability, SnapshotView } from "../../shared/types";
export type ResourceProps = {
  snapshot: SnapshotView;
  busy: boolean;
  batch?: boolean;
  capabilities: Capability[];
};
