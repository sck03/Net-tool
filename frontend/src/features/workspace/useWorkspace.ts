import { computed, onUnmounted, ref, shallowRef, watch } from "vue";
import { api } from "../../shared/api";
import { useJobTracker } from "../history/useJobTracker";
import type {
  Device,
  SessionInfo,
  SnapshotView,
  SnapshotSummary,
  JobSummary,
  Plan,
} from "../../shared/types";

// Own selection and read models here; forms and mutations stay in their features.
export function useWorkspace(reportError: (error: unknown) => void) {
  const devices = shallowRef<Device[]>([]);
  const sessions = ref<SessionInfo[]>([]);
  const selected = ref("");
  const snapshot = shallowRef<SnapshotView>();
  const snapshots = shallowRef<SnapshotSummary[]>([]);
  const jobPage = shallowRef<JobSummary[]>([]);
  const jobsNext = ref("");
  const snapshotsNext = ref("");
  const moreLoading = ref({ jobs: false, snapshots: false });
  const plan = ref<Plan>();
  const invalidated = ref(new Map<string, string>());
  let selectionSerial = 0;
  let refreshSerial = 0;
  let sessionSerial = 0;
  let sessionUncertain = false;
  const deviceRequests = new Map<string, number>();
  let deviceSerial = 0;
  let historySerial = 0;
  let snapshotSerial = 0;
  let disposed = false;
  let sessionTimer: ReturnType<typeof setTimeout> | undefined;

  const deviceById = computed(
    () => new Map(devices.value.map((d) => [d.id, d])),
  );
  const sessionByDevice = computed(
    () => new Map(sessions.value.map((s) => [s.deviceId, s])),
  );
  const device = computed(() => deviceById.value.get(selected.value));
  const session = computed(() => sessionByDevice.value.get(selected.value));
  const connected = computed(() => !!session.value?.connected);
  const tracker = useJobTracker({
    async completed(completed) {
      const current = selectionGuard();
      const id = selected.value;
      await refreshSessions();
      if (!current() || !completed.some((job) => job.deviceId === id)) return;
      await history(id);
    },
    error: reportError,
  });
  const jobs = computed(() => jobPage.value.map(tracker.resolve));
  const running = computed(() =>
    tracker.active.value.some((job) => job.deviceId === selected.value),
  );
  const snapshotCurrent = computed(
    () =>
      connected.value &&
      !invalidated.value.has(selected.value) &&
      !!snapshot.value &&
      snapshot.value.deviceId === selected.value &&
      snapshot.value.id === session.value?.latestSnapshotId,
  );

  // A -> B -> A must reject responses from the first visit to A, including errors.
  function selectionGuard() {
    const id = selected.value;
    const serial = selectionSerial;
    return () =>
      !disposed && selected.value === id && selectionSerial === serial;
  }
  async function refresh() {
    await Promise.all([refreshDevices(), refreshSessions()]);
  }
  async function refreshDevices() {
    const serial = ++refreshSerial;
    const ds = await api.devices();
    if (disposed || serial !== refreshSerial) return;
    deviceRequests.clear();
    devices.value = ds;
  }
  function acceptDevice(value: Device) {
    ++refreshSerial;
    deviceRequests.delete(value.id);
    const index = devices.value.findIndex((d) => d.id === value.id);
    const next = [...devices.value];
    if (index < 0) next.push(value);
    else next[index] = value;
    devices.value = next;
  }
  function forgetDevice(id: string) {
    ++refreshSerial;
    deviceRequests.delete(id);
    devices.value = devices.value.filter((d) => d.id !== id);
  }
  function reconcileDevice(id: string, value: Device | null) {
    if (value) acceptDevice(value);
    else forgetDevice(id);
  }
  async function refreshDevice(id: string) {
    const serial = ++deviceSerial;
    deviceRequests.set(id, serial);
    try {
      const value = await api.device(id);
      if (disposed || deviceRequests.get(id) !== serial) return undefined;
      reconcileDevice(id, value);
      return value;
    } finally {
      if (deviceRequests.get(id) === serial) deviceRequests.delete(id);
    }
  }
  async function reconcileConnection(id: string) {
    const current = selectionGuard();
    await Promise.all([
      reconcileSessions(),
      refreshDevice(id).catch((error) => {
        if (current() && selected.value === id) reportError(error);
      }),
    ]);
  }
  async function reconcileSessions() {
    sessionUncertain = true;
    try {
      await refreshSessions();
    } catch (error) {
      if (!disposed) reportError(error);
    } finally {
      scheduleSessionPoll();
    }
  }
  async function refreshSessions() {
    const serial = ++sessionSerial;
    const next = await api.sessions();
    if (!disposed && serial === sessionSerial) {
      sessionUncertain = false;
      await acceptSessions(next);
    }
  }
  async function acceptSessions(next: SessionInfo[]) {
    const previousLatest = session.value?.latestSnapshotId;
    const connectedIds = new Set(
      next.filter((item) => item.connected).map((item) => item.deviceId),
    );
    for (const previous of sessions.value) {
      if (previous.connected && !connectedIds.has(previous.deviceId))
        invalidate(previous.deviceId);
    }
    sessions.value = next;
    const latest = session.value?.latestSnapshotId;
    if (
      latest &&
      !running.value &&
      latest !== invalidated.value.get(selected.value) &&
      ((latest !== previousLatest && snapshot.value?.id !== latest) ||
        !snapshot.value ||
        invalidated.value.has(selected.value))
    )
      await loadSnapshot(latest, true);
  }
  function scheduleSessionPoll() {
    clearTimeout(sessionTimer);
    if (!disposed && (sessions.value.length || sessionUncertain))
      sessionTimer = setTimeout(async () => {
        try {
          await refreshSessions();
        } catch (error) {
          if (!disposed) reportError(error);
        } finally {
          scheduleSessionPoll();
        }
      }, 10000);
  }
  watch(() => sessions.value.length > 0, scheduleSessionPoll);
  async function history(id = selected.value) {
    if (!id) return;
    const current = selectionGuard();
    const serial = id === selected.value ? ++historySerial : historySerial;
    try {
      const [js, snaps] = await Promise.all([api.jobs(id), api.snapshots(id)]);
      if (disposed) return;
      const statuses = tracker.observe(js.items);
      if (id === selected.value && current() && serial === historySerial) {
        jobPage.value = statuses;
        snapshots.value = snaps.items;
        jobsNext.value = js.next;
        snapshotsNext.value = snaps.next;
      }
    } catch (error) {
      if (id === selected.value && current() && serial === historySerial)
        throw error;
    }
  }
  async function loadOlder(kind: "jobs" | "snapshots") {
    const next = kind === "jobs" ? jobsNext : snapshotsNext;
    const cursor = next.value;
    const pending = moreLoading.value;
    if (!cursor || pending[kind]) return;
    pending[kind] = true;
    const current = selectionGuard();
    const serial = historySerial;
    try {
      const page = await api[kind](selected.value, cursor);
      if (!current() || serial !== historySerial || cursor !== next.value)
        return;
      // Keep one bounded page. Active jobs are owned by the tracker separately.
      if (kind === "jobs") {
        jobPage.value = tracker.observe(page.items as JobSummary[]);
      } else {
        snapshots.value = page.items as SnapshotSummary[];
      }
      next.value = page.next;
    } catch (error) {
      if (current() && serial === historySerial) reportError(error);
    } finally {
      pending[kind] = false;
    }
  }
  function acceptJob(job: JobSummary) {
    invalidate(job.deviceId, false);
    job = tracker.submitted(job);
    if (job.deviceId !== selected.value) return;
    ++historySerial;
    jobPage.value = [
      job,
      ...jobs.value.filter((item) => item.id !== job.id),
    ].slice(0, 30);
  }
  // Only current observations may update inventory identity; browsing archived
  // snapshots must never roll current device metadata backwards.
  function acceptIdentity(value: SnapshotView) {
    const device = deviceById.value.get(value.deviceId);
    if (device && value.identity.os)
      acceptDevice({ ...device, identity: value.identity });
  }
  function acceptSnapshot(value: SnapshotView) {
    if (value.deviceId !== selected.value) return;
    ++snapshotSerial;
    snapshot.value = value;
    acceptIdentity(value);
    invalidated.value.delete(value.deviceId);
  }
  function invalidate(id: string, blockPrevious = true) {
    if (id === selected.value) ++snapshotSerial;
    ++sessionSerial;
    const live = sessionByDevice.value.get(id);
    invalidated.value.set(
      id,
      blockPrevious
        ? live?.latestSnapshotId || invalidated.value.get(id) || ""
        : "",
    );
    if (live) live.latestSnapshotId = "";
    if (plan.value?.deviceId === id) plan.value = undefined;
  }
  async function loadSnapshot(id: string, currentOnly = false) {
    const current = selectionGuard();
    const serial = ++snapshotSerial;
    try {
      const value = await api.snapshot(id);
      if (!current() || serial !== snapshotSerial) return false;
      if (value.deviceId !== selected.value) return false;
      if (
        currentOnly &&
        (session.value?.latestSnapshotId !== id ||
          running.value ||
          invalidated.value.get(value.deviceId) === id)
      )
        return false;
      snapshot.value = value;
      if (currentOnly) {
        acceptIdentity(value);
        invalidated.value.delete(value.deviceId);
      }
      return true;
    } catch (error) {
      if (current() && serial === snapshotSerial) throw error;
      return false;
    }
  }
  async function selectDevice(id: string) {
    selected.value = id;
    ++selectionSerial;
    ++snapshotSerial;
    const current = selectionGuard();
    snapshot.value = undefined;
    jobPage.value = [];
    snapshots.value = [];
    jobsNext.value = "";
    snapshotsNext.value = "";
    moreLoading.value = { jobs: false, snapshots: false };
    plan.value = undefined;
    try {
      await history(id);
      if (current()) await refreshSessions();
    } catch (error) {
      if (current()) reportError(error);
    }
  }
  onUnmounted(() => {
    disposed = true;
    clearTimeout(sessionTimer);
  });

  return {
    tracker,
    deviceById,
    devices,
    sessions,
    selected,
    snapshot,
    snapshots,
    jobs,
    jobsNext,
    snapshotsNext,
    moreLoading,
    loadOlder,
    plan,
    device,
    session,
    connected,
    running,
    snapshotCurrent,
    selectionGuard,
    refresh,
    refreshDevices,
    refreshDevice,
    reconcileDevice,
    acceptDevice,
    forgetDevice,
    reconcileConnection,
    refreshSessions,
    history,
    acceptSnapshot,
    loadSnapshot,
    acceptJob,
    invalidate,
    selectDevice,
  };
}
