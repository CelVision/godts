<template>
  <button
    type="button"
    class="relative shrink-0 p-1 rounded-xs border bg-[#060910] flex flex-col items-center justify-center transition-colors"
    :class="hasAnyInjury ? 'border-rose-500/55 hover:border-rose-400 cursor-pointer' : 'border-slate-800/80 cursor-default'"
    :title="summaryTitle"
    @click="hasAnyInjury && $emit('heal-injury')"
  >
    <svg viewBox="0 0 64 94" class="w-12 h-[70px] block" fill="none">
      <!-- Head (h) -->
      <circle
        cx="32"
        cy="13"
        r="8"
        :fill="hasH ? 'rgba(225, 29, 72, 0.45)' : 'rgba(19, 34, 45, 0.8)'"
        :stroke="hasH ? '#fb7185' : 'rgba(94, 234, 212, 0.45)'"
        :stroke-width="hasH ? 2 : 1.4"
        :class="hasH ? 'animate-pulse' : ''"
      />
      <!-- Torso / Body (b) -->
      <path
        d="M21 25h22l2 24H19l2-24Z"
        :fill="hasB ? 'rgba(225, 29, 72, 0.45)' : 'rgba(19, 34, 45, 0.8)'"
        :stroke="hasB ? '#fb7185' : 'rgba(94, 234, 212, 0.45)'"
        :stroke-width="hasB ? 2 : 1.4"
        :class="hasB ? 'animate-pulse' : ''"
      />
      <!-- Arms / Wrists (a) -->
      <path
        d="M17 26l-7 22 5 2 5-18M47 26l7 22-5 2-5-18"
        :fill="hasA ? 'rgba(225, 29, 72, 0.45)' : 'rgba(19, 34, 45, 0.8)'"
        :stroke="hasA ? '#fb7185' : 'rgba(94, 234, 212, 0.45)'"
        :stroke-width="hasA ? 2 : 1.4"
        :class="hasA ? 'animate-pulse' : ''"
      />
      <!-- Legs / Feet (f) -->
      <path
        d="M22 51h8l-1.5 34h-5.5L22 51ZM34 51h8l-1 34h-5.5L34 51Z"
        :fill="hasF ? 'rgba(225, 29, 72, 0.45)' : 'rgba(19, 34, 45, 0.8)'"
        :stroke="hasF ? '#fb7185' : 'rgba(94, 234, 212, 0.45)'"
        :stroke-width="hasF ? 2 : 1.4"
        :class="hasF ? 'animate-pulse' : ''"
      />
      <!-- Micro injury cross markers -->
      <g v-if="hasH" stroke="#fecdd3" stroke-width="1.6" stroke-linecap="round">
        <path d="M29.5 10.5l5 5M34.5 10.5l-5 5" />
      </g>
      <g v-if="hasB" stroke="#fecdd3" stroke-width="1.6" stroke-linecap="round">
        <path d="M29 34l6 6M35 34l-6 6" />
      </g>
    </svg>
    <span
      class="text-[9.5px] font-mono leading-none mt-0.5"
      :class="hasAnyInjury ? 'text-rose-300 font-bold' : 'text-emerald-400/75'"
    >
      {{ hasAnyInjury ? '部位负伤' : '体征完好' }}
    </span>
  </button>
</template>

<script setup lang="ts">
import { computed } from 'vue';

const props = defineProps<{
  injuries?: string;
}>();

defineEmits<{
  (e: 'heal-injury'): void;
}>();

const inj = computed(() => props.injuries ?? '');
const hasH = computed(() => inj.value.includes('h'));
const hasB = computed(() => inj.value.includes('b'));
const hasA = computed(() => inj.value.includes('a'));
const hasF = computed(() => inj.value.includes('f'));
const hasAnyInjury = computed(() => hasH.value || hasB.value || hasA.value || hasF.value);

const summaryTitle = computed(() => {
  const parts: string[] = [];
  if (hasH.value) parts.push('头伤(命中↓)');
  if (hasB.value) parts.push('胸伤(防御↓)');
  if (hasA.value) parts.push('腕伤(攻击↓)');
  if (hasF.value) parts.push('足伤(移速↓)');
  if (!parts.length) return '身体四部位完好无损';
  return `负伤：${parts.join('、')}（点击消耗 50 体力包扎）`;
});
</script>
