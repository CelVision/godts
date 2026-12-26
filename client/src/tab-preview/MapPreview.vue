<template>
  <svg viewBox="0 0 90 90" role="img" :aria-label="maps[scene].name+'场景示意'" class="radar">
    <rect width="90" height="90" fill="#10232a"/>
    <image v-if="scene===0" width="90" height="90" opacity=".77" href="/assets/tiles/m15_ground_base.png"/>
    <g v-else stroke="#86b8b4" stroke-width=".7" fill="#172e35">
      <path fill="#425458" d="M39 0H51V39H90V51H51V90H39V51H0V39H39Z"/>
      <g v-for="q in [0,90,180,270]" :key="q" :transform="'rotate('+q+' 45 45)'">
        <path d="M7 3H32L37 8V32L32 37H7L3 33V7Z"/>
        <path d="M3 24H13V14H3M37 13H22V3M21 37V27H37M13 20H29" fill="none"/>
        <path d="M3 8V14M24 3H32M32 37H27" stroke="#efcc80" stroke-width="1.6"/>
      </g>
      <path d="M41 35H49L55 41V49L49 55H41L35 49V41Z"/>
    </g>
    <path d="M0 45H90M45 0V90" stroke="#abf3e8" opacity=".42" stroke-width=".55"/>
    <g fill="none" stroke="#76d6c3" stroke-width=".44" opacity=".6">
      <circle cx="45" cy="45" r="13"/><circle cx="45" cy="45" r="27"/>
    </g>
    <path d="M45 45L44 32Q52 31 57 41Z" fill="#74e5d6" opacity=".38"/>
    <path d="M49 41L46 49L44 46L41 44Z" fill="#95ffe7" stroke="#061516" stroke-width=".8"/>
    <path d="M43 8V4L47 8V4" stroke="#ffdfa0" stroke-width=".88" fill="none"/>
  </svg>
</template>
<script setup lang="ts">
import { maps } from './inventory';
defineProps<{ scene: number }>();
</script>
<style scoped>
.radar { display:block; height:100%; width:auto; aspect-ratio:1; }
</style>
