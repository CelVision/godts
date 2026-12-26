<template>
  <svg class="field-glyph" viewBox="0 0 36 36" fill="none" stroke="currentColor"
    stroke-linecap="round" stroke-linejoin="round" stroke-width="2" aria-hidden="true">
    <path d="M3 13V7l4-4h6M23 33h6l4-4v-6" opacity=".5" stroke-width="1" />
    <path :d="symbols[id] ?? fallback" />
  </svg>
</template>

<script setup lang="ts">
defineProps<{ id: string }>();

// Single-color engravings. The button supplies the pigment for its action family.
const fallback = 'M5 18 18 5l13 13-13 13Z M18 11v14M11 18h14';
const symbols: Record<string, string> = {
  wk_dash: 'M4 14h10M8 20h7M4 26h5M14 8l6 7-9 13 19-14-4-5-12-1ZM17 25l13-8',
  wp_charge: 'M8 24 23 9l6 6-15 15ZM20 12l-4-4-5 5 4 4M23 18l-6-6M6 20l6-6M17 25l-5-5M4 29l4-4',
  wf_phase: 'M13 28c-9-5-8-18 3-22M22 7c10 4 11 16 2 22M19 6l-7 13h6l-2 11 8-15h-6Z',
  wc_sprint: 'M23 9a3 3 0 1 1 6 0 3 3 0 1 1-6 0ZM6 13l9-3 8 4-7 6 6 3-3 7M7 28l7-3 3-5M23 14l3 4h5M6 18h6',
  wg_roll: 'M7 19c-2-8 8-16 16-12 10 4 9 19-1 22-7 2-13-5-10-11 3-6 12-4 10 3M3 15l4 5 4-6',
  wd_camouflage: 'M4 18q14-18 28 0-14 17-28 0ZM12 18a6 6 0 1 0 12 0 6 6 0 1 0-12 0ZM7 29 29 6',
  wk_deflect: 'M18 5 7 9v9q1 8 11 13 11-6 11-17M18 10v14M10 16l7 4 13-13M24 7h6v6',
  wd_smoke_bomb: 'M11 26c-7 1-10-9-3-12C7 6 18 4 21 11c5-1 8 3 7 7 6 3 2 10-3 9M16 28c-6-3-2-10 2-7 4-4 9 3 4 6M13 15q2-4 6-1',
  c2_butcher: 'M6 29 26 6l4 1-1 5-17 13ZM8 19l10 10M6 17l4-7 6-3M20 26l7-5 2-5',
  c2_raiding: 'M6 24 23 6l-6 12 13-6-19 18 6-10ZM4 14l5-6M25 27l6-6',
  c2_annihil: 'M5 6l12 7L30 6l-8 12 8 12-13-7-12 7 8-12ZM18 5v4M18 27v4M5 18h4M27 18h4',
  c1_stalk: 'M5 14q7-8 14-7l10 6-5 15-6 3-8-5ZM10 16l6 3-5 1ZM25 16l-5 3 5 1M18 23v3',
  c1_bjack: 'M6 27 16 17l-1-4 8-7 7 7-7 8-4-1-9 11ZM7 8l4 4M4 16h5M14 5v3',
  c9_lb: 'M18 4 21 14 32 18 21 21 18 32 14 21 4 18 14 14ZM7 6l4 5M29 6l-4 5M7 29l4-4M29 29l-4-4',
  c9_charge: 'M10 10a12 12 0 1 0 15-1M18 5v11M13 20h10M18 15v10',
  c9_heartfire: 'M18 31C3 27 5 18 10 13l2 5Q19 11 17 4q9 4 8 13l3-3c5 11-4 17-10 17ZM18 28q-6-3 1-11 6 8-1 11Z',
  c3_enchant: 'M6 25 23 9l5 6-17 15ZM10 21l5 5M7 7v8M3 11h8M26 21v8M22 25h8',
  c3_potential: 'M7 17 20 5l-2 9h10L13 31l4-13ZM5 22h6M23 24h7',
  c4_aiming: 'M7 18a11 11 0 1 1 22 0 11 11 0 1 1-22 0ZM18 4v8M18 24v8M4 18h8M24 18h8M17 18h2',
  c4_roar: 'M6 14h6l9-7v22l-9-7H6ZM25 13q5 5 0 10M29 9q8 9 0 18',
  c4_sniper: 'M4 30 30 6M20 7l10-1-2 10M16 13a8 8 0 1 0 6 7M6 20v8h8',
  c5_higheg: 'M8 20 4 14l10 1 4-11 4 11 10-2-6 9 4 7-11-3-11 4 3-8ZM18 15v5M18 23v1',
  c5_double: 'M6 21a7 7 0 1 0 14 0 7 7 0 1 0-14 0ZM16 14a7 7 0 1 1 5 8M25 8l2-4M12 10l-2-4M28 12l4-1',
};
</script>
