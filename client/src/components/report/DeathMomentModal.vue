<template>
  <div
    v-if="open"
    data-ui-panel="true"
    class="fixed inset-0 z-50 bg-black/72 backdrop-blur-[2px] flex items-center justify-center p-4"
  >
    <div
      class="w-full max-w-[520px] bg-[#121010] border border-rose-700/80 shadow-[0_24px_60px_rgba(0,0,0,0.85)] text-[#f3ece0] overflow-hidden"
    >
      <div class="px-5 py-2.5 bg-gradient-to-r from-[#2c0b0e] via-[#1a0d10] to-[#121010] border-b border-rose-800/70 flex items-center justify-between gap-3">
        <span class="font-mono text-[11px] tracking-[0.12em] text-rose-300 font-bold">
          STATE #{{ stateCode || 10 }} // SIGNAL LOST
        </span>
        <span class="text-[11px] text-rose-200/75 font-mono">
          {{ report?.finalMapName || mapName || '虚拟幻境' }}
        </span>
      </div>

      <div class="p-6 space-y-4">
        <div class="text-2xl font-bold tracking-wider text-rose-300" style="font-family: var(--dossier-font-head, 'Songti SC', serif);">
          {{ headline || '你在战场上阵亡了' }}
        </div>

        <div
          v-if="narrative"
          class="text-sm leading-7 text-[#ede4d4] whitespace-pre-line border-l-2 border-rose-600/80 pl-3.5 py-0.5 bg-rose-950/20"
        >
          {{ narrative }}
        </div>

        <div class="text-xs text-[#cbbda8] border-t border-dashed border-[#4d3d3d] pt-3 flex flex-wrap gap-x-4 gap-y-1">
          <span v-if="killerName">元凶：<b class="text-rose-200">{{ killerName }}</b></span>
          <span v-if="report?.weatherName">天气：<b>{{ report.weatherName }}</b></span>
          <span v-if="lastWord">遗言：「{{ lastWord }}」</span>
          <span v-if="report">等级：Lv.{{ report.level }} · 击杀玩家 {{ report.playerKills }} · 推倒 NPC {{ report.npcKills?.total ?? 0 }}</span>
        </div>

        <div class="flex flex-wrap gap-2.5 pt-2">
          <button
            type="button"
            class="px-4 py-2 text-xs font-bold border border-[#5f5549] bg-[#1e1b18] text-[#e5dccd] hover:bg-[#2c2722] cursor-pointer"
            @click="$emit('spectate')"
          >
            留场观战
          </button>
          <button
            type="button"
            class="flex-1 px-4 py-2 text-sm font-bold border border-amber-300/80 bg-[#7f1d1d] hover:bg-[#991b1b] text-[#fff7e6] tracking-wide cursor-pointer shadow-lg"
            @click="$emit('start-rewind')"
          >
            启动回溯 · 撰写调查报告 [Space]
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, watch } from 'vue';
import type { InvestigationReportView } from '../../game/types';

const props = defineProps<{
  open: boolean;
  stateCode?: number;
  headline?: string;
  narrative?: string;
  killerName?: string;
  lastWord?: string;
  mapName?: string;
  report?: InvestigationReportView | null;
}>();

const emit = defineEmits<{
  (e: 'spectate'): void;
  (e: 'start-rewind'): void;
}>();

const stateCode = computed(() => props.stateCode ?? props.report?.stateCode ?? 10);
const headline = computed(() => props.report?.headline || props.headline || '阵亡结算');
const narrative = computed(() => props.report?.narrative || props.narrative || '');
const killerName = computed(() => props.report?.killerName || props.killerName || '');
const lastWord = computed(() => props.report?.lastWord || props.lastWord || '');

function onKey(e: KeyboardEvent): void {
  if (!props.open) return;
  if (e.code === 'Space' || e.code === 'Enter') {
    e.preventDefault();
    emit('start-rewind');
  } else if (e.code === 'Escape') {
    e.preventDefault();
    emit('spectate');
  }
}

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) {
      window.addEventListener('keydown', onKey);
    } else {
      window.removeEventListener('keydown', onKey);
    }
  },
  { immediate: true },
);

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKey);
});
</script>
