import { computed, ref, watch, type Ref } from "vue";
import { api } from "../../shared/api";
import type {
  Intent,
  Credentials,
  JobSummary,
  PlanView,
  SnapshotView,
} from "../../shared/types";

type Context = {
  selected: Ref<string>;
  snapshot: Ref<SnapshotView | undefined>;
  plan: Ref<PlanView | undefined>;
  disabled: Readonly<Ref<boolean>>;
  guard: () => () => boolean;
  action: <T>(fn: () => Promise<T>) => Promise<T | undefined>;
  acceptJob: (job: JobSummary) => void;
  submitted: () => void;
};

// Drafts contain typed resource intent only. Every entry is tied to one baseline;
// editing the same resource replaces its earlier draft before backend validation.
export function usePlanReview(ctx: Context) {
  const batch = ref(false);
  const draft = ref<Intent>({});
  const saveRequested = ref(false);
  const submitting = ref(false);
  const requests = new Map<boolean, string>();
  watch(
    () => ctx.plan.value?.id,
    () => requests.clear(),
    { flush: "sync" },
  );
  const count = computed(
    () =>
      (draft.value.sysname === undefined ? 0 : 1) +
      (draft.value.interfaces?.length || 0) +
      (draft.value.vlans?.length || 0) +
      (draft.value.routes?.length || 0),
  );
  watch(
    () => [ctx.selected.value, ctx.snapshot.value?.id],
    () => {
      draft.value = {};
      batch.value = false;
    },
  );
  function merge<T>(
    previous: T[] | undefined,
    incoming: T[] | undefined,
    key: (item: T) => string,
  ) {
    const values = new Map((previous || []).map((item) => [key(item), item]));
    for (const item of incoming || []) values.set(key(item), item);
    return [...values.values()];
  }
  async function review(
    intent: Intent,
    kind = "change",
    save = false,
    credential: Credentials | null = null,
  ) {
    if (!ctx.snapshot.value || ctx.disabled.value) return false;
    const snapshotID = ctx.snapshot.value.id;
    const current = ctx.guard();
    return (
      (await ctx.action(async () => {
        const result = await api.plan(
          ctx.selected.value,
          snapshotID,
          intent,
          kind,
          credential,
        );
        if (current() && ctx.snapshot.value?.id === snapshotID) {
          ctx.plan.value = result;
          saveRequested.value = save;
          return true;
        }
        return false;
      })) ?? false
    );
  }
  async function preview(intent: Intent, kind = "change") {
    if (ctx.disabled.value) return;
    if (!batch.value || kind !== "change" || intent.ssh)
      return review(intent, kind);
    draft.value = {
      ...draft.value,
      ...intent,
      interfaces: merge(
        draft.value.interfaces,
        intent.interfaces,
        (item) => item.name,
      ),
      vlans: merge(draft.value.vlans, intent.vlans, (item) => String(item.id)),
      routes: merge(
        draft.value.routes,
        intent.routes,
        (item) => item.prefix + "/" + item.nextHop,
      ),
    };
  }
  async function execute(save: boolean) {
    const plan = ctx.plan.value;
    if (!plan || submitting.value) return;
    const persist = saveRequested.value || save;
    const request = requests.get(persist) || crypto.randomUUID();
    requests.set(persist, request);
    const current = ctx.guard();
    submitting.value = true;
    try {
      await ctx.action(async () => {
        const job = await api.execute(plan.id, plan.digest, request, persist);
        ctx.acceptJob(job);
        if (!current() || (ctx.plan.value && ctx.plan.value.id !== plan.id))
          return;
        ctx.plan.value = undefined;
        draft.value = {};
        batch.value = false;
        ctx.submitted();
      });
    } finally {
      submitting.value = false;
    }
  }
  return {
    batch,
    draft,
    count,
    saveRequested,
    preview,
    previewBootstrap: (intent: Intent, credential: Credentials | null) =>
      review(intent, "change", false, credential),
    execute,
    reviewDraft: () => review(draft.value),
    saveCurrent: () => review({}, "change", true),
  };
}
