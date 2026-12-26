<template>
  <svg :width="size" :height="size" fill="none" viewBox="0 0 24 24" stroke="currentColor"
    :stroke-width="name === 'mark' ? 1.8 : 1.65" stroke-linejoin="round" stroke-linecap="round" aria-hidden="true">
    <path :d="paths[name]" />
  </svg>
</template>

<script lang="ts">
const paths = {
  bag: 'M8 6V4q0-2 4-2t4 2v2M5 12H2v7h3m14 0h3v-7h-3M5 20V9q0-3 3-3h8q3 0 3 3v11q0 1-1 1H6q-1 0-1-1ZM8 19v-5h8v5M9 9h6',
  timer: 'M8 2h8M12 2v3M19 5l2 2m-1-1-2 2M12 9v5l3 1M4 13a8 8 0 1 0 16 0 8 8 0 1 0-16 0Z',
  hp: 'M3 9C3 3 9 2 12 7c3-5 9-4 9 2q0 4-9 11Q3 13 3 9Zm2 3h4l2-3 2 6 2-3h4',
  sp: 'M14 2 4 14h7l-1 8 10-13h-7Z',
  rage: 'M12 2q6 4 5 11l3-3q4 10-8 12Q1 21 5 9l3 4q-1-6 4-11Zm0 12q-5 6 0 7 5-1 0-7Z',
  ss: 'M10 16V5l10-2v12M10 9l10-2M10 16q-1-2-4-1c-5 2-2 7 2 5q2-1 2-4ZM20 14q-1-2-4-1c-5 2-2 7 2 5q2-1 2-4Z',
  sun: 'M8 12a4 4 0 1 0 8 0 4 4 0 1 0-8 0ZM12 2v3m0 14v3M2 12h3m14 0h3M5 5l2 2m10 10 2 2M19 5l-2 2M7 17l-2 2',
  map: 'M3 5l6-2 6 3 6-2v15l-6 2-6-3-6 2ZM9 3v15m6-12v15',
  point: 'M12 22q-8-8-8-13a8 8 0 1 1 16 0q0 5-8 13ZM9 9a3 3 0 1 0 6 0 3 3 0 1 0-6 0Z',
  person: 'M8 7a4 4 0 1 0 8 0 4 4 0 1 0-8 0ZM4 21v-2q0-5 8-5t8 5v2Z',
  skull: 'M5 15C1 7 7 3 12 3s11 4 7 12l-3 1v4H8v-4ZM8 11h1m6 0h1M11 18v2m2 0v-2',
  arrow: 'M9 5l7 7-7 7',
  lift: 'M5 15l7-7 7 7',
  plus: 'M12 5v14M5 12h14',
  down: 'M6 9l6 6 6-6',
  switch: 'M4 8h16l-4-4m4 12H4l4 4',
  shield: 'M12 2 3 5v6q1 7 9 11 8-4 9-11V5ZM8 11h8m-4-4v8',
  sword: 'M3 21l5-5m-3-4 7 7M8 15 18 4l3-1-1 4-10 10',
  cash: 'M12 2 3 7v10l9 5 9-5V7ZM9 7l3 4 3-4M8 12h8m-8 3h8m-4-4v7',
  cross: 'M5 5l14 14M5 19 19 5',
  sound: 'M3 9h4l5-5v16l-5-5H3Zm13-1q3 4 0 8m3-11q6 7 0 14',
  alarm: 'M12 3 2 21h20ZM12 10v4m0 3v1',
  cube: 'M12 2 2 7v10l10 5 10-5V7ZM2 7l10 5 10-5M12 12v10M7 5l10 5',
  link: 'M9 8a3 3 0 1 0-6 0 3 3 0 0 0 6 0ZM21 8a3 3 0 1 0-6 0 3 3 0 0 0 6 0ZM15 18a3 3 0 1 0-6 0 3 3 0 0 0 6 0ZM7 11l3 4m7-4-3 4',
  store: 'M3 8h18l-2 13H5ZM8 8V6q0-4 4-4t4 4v2M9 13h6',
  star: 'M12 2l3 7h7l-6 5 2 7-6-4-6 4 2-7-6-5h7Z',
  team: 'M8 5a3 3 0 1 0 0 6 3 3 0 0 0 0-6ZM2 20v-2q0-4 6-4t6 4v2M15 5a3 3 0 1 1 0 6m2 3q5 0 5 6',
  mark: 'M12 1 23 12 12 23 1 12ZM8 5h8m-8 14h8m-4-2V7M8 9h8M5 12h14m-9 0-2 4m6-4 2 4',
  frame: 'M3 4h18v16H3ZM3 10h18M10 10v10',
  keys: 'M2 5h20v14H2ZM6 9h.5m3.5 0h.5M14 9h.5M18 9h.5M6 12h.5M10 12h.5m3.5 0h.5m3.5 0h.5M8 15h8',
  exit: 'M11 4H4v16h7M9 12h13M17 7l5 5-5 5',
  check: 'M4 12l5 5L20 6',
  aim: 'M3 9V4h5m8 0h5v5m0 6v5h-5M8 20H3v-5M9 12h6M12 9v6',
  move: 'M12 2v20M9 5l3-3 3 3M9 19l3 3 3-3M2 12h20M5 9l-3 3 3 3m14-6 3 3-3 3',
  mute: 'M3 9h4l5-5v16l-5-5H3Zm13 0 6 6m0-6-6 6',
  reload: 'M3 11a9 9 0 1 1 2 7M3 5v6h6',
  pointer: 'M5 3l15 10-7 1 3 7-4 1-3-7-5 4Z',
  stack: 'M12 3 2 8l10 5 10-5ZM2 12l10 5 10-5M2 16l10 5 10-5',
  pin: 'M6 3h12l-3 4v5l4 3H5l4-3V7ZM12 15v7',
  undo: 'M8 4 2 10l6 6M3 10h12a6 6 0 0 1 0 12',
} as const;
</script>

<script setup lang="ts">
withDefaults(defineProps<{ name: keyof typeof paths; size?: number }>(), { size: 18 });
</script>
