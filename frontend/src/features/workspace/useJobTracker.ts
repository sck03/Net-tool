import { computed, onUnmounted, shallowRef } from "vue";
import { api } from "../../shared/api";
import type { JobSummary } from "../../shared/types";

type Callbacks = {
  updated: (jobs: JobSummary[]) => void;
  completed: (jobs: JobSummary[]) => Promise<void>;
  error: (error: unknown) => void;
};

// Job identity survives device selection changes. Keep active jobs plus a bounded
// set of terminal results so a slower history response cannot resurrect a job.
export function useJobTracker(callbacks: Callbacks) {
  const known = shallowRef(new Map<string, JobSummary>());
  const active = computed(() =>
    [...known.value.values()].filter((job) => !job.finishedAt),
  );
  let disposed = false;
  let polling = false;
  let timer: ReturnType<typeof setTimeout> | undefined;
  const completions = new Map<string, JobSummary>();

  function observe(values: JobSummary[], submitted = false) {
    const next = new Map(known.value);
    const result = values.map((value) => {
      const previous = next.get(value.id);
      const job =
        previous &&
        ((previous.finishedAt && !value.finishedAt) ||
          previous.eventCount > value.eventCount)
          ? previous
          : value;
      next.delete(job.id);
      next.set(job.id, job);
      // Completion belongs to the transition, regardless of whether history,
      // submission or status polling delivered it. Old history is not an event.
      if (job.finishedAt && (previous ? !previous.finishedAt : submitted))
        completions.set(job.id, job);
      return job;
    });
    const finished = [...next.values()].filter((job) => job.finishedAt);
    for (const job of finished.slice(0, Math.max(0, finished.length - 100)))
      next.delete(job.id);
    known.value = next;
    schedule();
    return result;
  }

  function schedule() {
    clearTimeout(timer);
    if (!disposed && !polling && (active.value.length || completions.size))
      timer = setTimeout(poll, 1200);
  }

  async function poll() {
    if (disposed || polling) return;
    polling = true;
    try {
      const results = await Promise.allSettled(
        active.value.map((job) => api.jobStatus(job.id)),
      );
      if (disposed) return;
      const updates: JobSummary[] = [];
      for (const result of results) {
        if (result.status === "fulfilled") updates.push(result.value);
        else callbacks.error(result.reason);
      }
      const accepted = observe(updates);
      callbacks.updated(accepted);
      if (completions.size) {
        const pending = [...completions.values()];
        await callbacks.completed(pending);
        for (const job of pending)
          if (completions.get(job.id) === job) completions.delete(job.id);
      }
    } catch (error) {
      if (!disposed) callbacks.error(error);
    } finally {
      polling = false;
      schedule();
    }
  }

  onUnmounted(() => {
    disposed = true;
    clearTimeout(timer);
    known.value = new Map();
    completions.clear();
  });
  function submitted(job: JobSummary) {
    return observe([job], true)[0]!;
  }
  return { active, observe, submitted };
}
