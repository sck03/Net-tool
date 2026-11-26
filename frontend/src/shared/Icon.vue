<script setup lang="ts">
withDefaults(defineProps<{ name: string; size?: number }>(), { size: 20 });
const paths: Record<string, string> = {
  network: "M4 4h6v6H4z M14 14h6v6h-6z M4 14h6v6H4z M7 10v4 M10 7h7v7",
  plus: "M12 5v14 M5 12h14",
  refresh:
    "M20 7v5h-5 M4 17v-5h5 M6.1 7a7 7 0 0 1 11.5-2L20 8 M4 16l2.4 3A7 7 0 0 0 18 17",
  plug: "m8 3 0 5 m8-5v5 M6 8h12v4a6 6 0 0 1-12 0z M12 18v3",
  settings:
    "M12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8 M5 5l14 14 M19 5 5 19 M12 2v3 M12 19v3 M2 12h3 M19 12h3",
  shield: "M12 3 4 6v6c0 4 4 7 8 9 4-2 8-5 8-9V6z m-4 9 3 3 5-6",
  terminal: "m5 7 5 5-5 5 M13 17h6",
  history: "M3 11a9 9 0 1 1 2.6 7 M3 4v7h7 M12 7v6l4 2",
  route: "M5 3v12a4 4 0 0 0 4 4h9 M14 15l4 4-4 4 M9 7h10 M15 3l4 4-4 4",
  file: "M5 3h9l5 5v13H5z M14 3v6h5 M8 13h8 M8 17h6",
  box: "M3 6h18v12H3z M7 10v4 M11 10v4 M15 10v4 M19 10v4",
  check: "m5 12 4 4L19 6",
  close: "m6 6 12 12 M18 6 6 18",
  arrow: "M4 12h16 M14 6l6 6-6 6",
  search: "M10 3a7 7 0 1 0 0 14 7 7 0 0 0 0-14 M15 15l6 6",
  warning: "m12 3 10 18H2z M12 9v5 M12 17h.01",
  download: "M12 3v12 M7 10l5 5 5-5 M4 16v5h16v-5",
  reset: "M3 4v6h6 M3 10a9 9 0 1 1 2 8",
  edit: "m14 4 6 6 M4 20l5-1L21 7l-4-4L5 15z",
  chevron: "m9 5 7 7-7 7",
  trash: "M3 6h18 M9 6V3h6v3 M5 6l1 15h12l1-15 M10 10v7 M14 10v7",
  help: "M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18 M9 9a3 3 0 0 1 6 0c0 2-3 2-3 5 M12 17h.01",
};
</script>
<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="1.6"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <path :d="paths[name] || paths.box" />
  </svg>
</template>
