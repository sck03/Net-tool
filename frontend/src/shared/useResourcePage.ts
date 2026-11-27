import { computed, ref, watch, type Ref } from "vue";
export function useResourcePage<T>(items: Readonly<Ref<T[]>>, pageSize = 50) {
  const page = ref(1);
  watch(items, () => {
    page.value = 1;
  });
  const visible = computed(() =>
    items.value.slice((page.value - 1) * pageSize, page.value * pageSize),
  );
  return { page, pageSize, visible };
}
