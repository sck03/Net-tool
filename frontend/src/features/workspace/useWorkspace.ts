import { computed, onUnmounted, ref, shallowRef, watch } from "vue";
import { api } from "../../shared/api";
import { useJobTracker } from "./useJobTracker";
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
  const devices = ref<Device[]>([]);
  const sessions = ref<SessionInfo[]>([]);
  const selected = ref("");
  const snapshot = shallowRef<SnapshotView>();
  const snapshots = shallowRef<SnapshotSummary[]>([]);
  const jobs = ref<JobSummary[]>([]);
  const jobsNext = ref("");
  const snapshotsNext = ref("");
  const moreLoading = ref({ jobs: false, snapshots: false });
  const plan = ref<Plan>();
  const invalidated = ref(new Set<string>());
  let selectionSerial = 0;
  let refreshSerial = 0;
  let sessionSerial = 0;
  let historySerial = 0;
  let snapshotSerial = 0;
  let disposed = false;
  let sessionTimer: ReturnType<typeof setTimeout> | undefined;

  const device = computed(() =>
    devices.value.find((d) => d.id === selected.value),
  );
  const session = computed(() =>
    sessions.value.find((s) => s.deviceId === selected.value),
  );
  const connected = computed(() => !!session.value?.connected);
  const tracker = useJobTracker({
    updated(updates) {
      const byId = new Map(updates.map((job) => [job.id, job]));
      jobs.value = jobs.value.map((job) => byId.get(job.id) || job);
    },
    async completed(completed) {
      const current = selectionGuard();
      const version = snapshotSerial;
      const id = selected.value;
      await refresh();
      if (!current() || !completed.some((job) => job.deviceId === id)) return;
      await history(id);
      if (!current() || running.value || version !== snapshotSerial) return;
      const latest = session.value?.latestSnapshotId;
      if (latest) await loadSnapshot(latest, true);
    },
    error: reportError,
  });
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
    const serial = ++refreshSerial;
    const sessionRequest = ++sessionSerial;
    const [ds, ss] = await Promise.all([api.devices(), api.sessions()]);
    if (disposed || serial !== refreshSerial) return;
    devices.value = ds;
    if (sessionRequest === sessionSerial) acceptSessions(ss);
  }
  function acceptSessions(next: SessionInfo[]) {
    for (const previous of sessions.value) {
      if (
        previous.connected &&
        !next.some(
          (item) => item.deviceId === previous.deviceId && item.connected,
        )
      )
        invalidate(previous.deviceId);
    }
    sessions.value = next;
  }
  function scheduleSessionPoll() {
    clearTimeout(sessionTimer);
    if (!disposed && sessions.value.some((item) => item.connected))
      sessionTimer = setTimeout(async () => {
        const serial = ++sessionSerial;
        try {
          const next = await api.sessions();
          if (!disposed && serial === sessionSerial) acceptSessions(next);
        } catch (error) {
          if (!disposed) reportError(error);
        } finally {
          scheduleSessionPoll();
        }
      }, 10000);
  }
  watch(
    () => sessions.value.some((item) => item.connected),
    scheduleSessionPoll,
  );
  async function history(id = selected.value) {
    if (!id) return;
    const current = selectionGuard();
    const serial = ++historySerial;
    try {
      const [js, snaps] = await Promise.all([api.jobs(id), api.snapshots(id)]);
      if (disposed) return;
      const statuses = tracker.observe(js.items);
      if (id === selected.value && current() && serial === historySerial) {
        jobs.value = statuses;
        snapshots.value = snaps.items;
        jobsNext.value = js.next;
        snapshotsNext.value = snaps.next;
      }
    } catch (error) {
      if (current() && serial === historySerial) throw error;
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
      // A refresh or job update may move a record to a newer page. Keep one copy.
      if (kind === "jobs") {
        const ids = new Set(jobs.value.map((item) => item.id));
        jobs.value.push(
          ...tracker
            .observe(page.items as JobSummary[])
            .filter((item) => !ids.has(item.id)),
        );
      } else {
        const ids = new Set(snapshots.value.map((item) => item.id));
        snapshots.value = [
          ...snapshots.value,
          ...(page.items as SnapshotSummary[]).filter(
            (item) => !ids.has(item.id),
          ),
        ];
      }
      next.value = page.next;
    } catch (error) {
      if (current() && serial === historySerial) reportError(error);
    } finally {
      pending[kind] = false;
    }
  }
  function acceptJob(job: JobSummary) {
    invalidate(job.deviceId);
    job = tracker.submitted(job);
    if (job.deviceId !== selected.value) return;
    ++historySerial;
    jobs.value = [job, ...jobs.value.filter((item) => item.id !== job.id)];
  }
  function acceptSnapshot(value: SnapshotView) {
    if (value.deviceId !== selected.value) return;
    ++snapshotSerial;
    snapshot.value = value;
    invalidated.value.delete(value.deviceId);
  }
  function invalidate(id: string) {
    if (id === selected.value) ++snapshotSerial;
    invalidated.value.add(id);
    const live = sessions.value.find((s) => s.deviceId === id);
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
      if (currentOnly && session.value?.latestSnapshotId !== id) return false;
      snapshot.value = value;
      if (currentOnly) invalidated.value.delete(value.deviceId);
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
    jobs.value = [];
    snapshots.value = [];
    jobsNext.value = "";
    snapshotsNext.value = "";
    moreLoading.value = { jobs: false, snapshots: false };
    plan.value = undefined;
    try {
      await Promise.all([history(id), refresh()]);
      if (!current() || running.value) return;
      const latest = sessions.value.find(
        (s) => s.deviceId === id,
      )?.latestSnapshotId;
      if (latest) {
        await loadSnapshot(latest, true);
      }
    } catch (error) {
      if (current()) reportError(error);
    }
  }
  onUnmounted(() => {
    disposed = true;
    clearTimeout(sessionTimer);
  });

  return {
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
    history,
    acceptSnapshot,
    loadSnapshot,
    acceptJob,
    invalidate,
    selectDevice,
  };
}
