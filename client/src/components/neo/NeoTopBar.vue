<template>
  <header
    data-ui-panel="true"
    class="neo-area-top neo-dock-panel border-b flex items-center justify-between gap-2 px-2.5 text-xs select-none overflow-hidden"
  >
    <!-- Left: Room + Current Sector -->
    <div class="flex items-center gap-1.5 min-w-0">
      <span
        class="px-1.5 py-0.5 text-[10px] font-mono rounded-xs bg-teal-950/75 border border-teal-400/35 text-teal-200 truncate max-w-[116px]"
        :title="roomLabel"
      >{{ roomLabel }}</span>
      <button
        type="button"
        class="flex items-center gap-1 min-w-0 text-left hover:text-teal-200 cursor-pointer truncate"
        title="跳转传送地图 [M]"
        @click="$emit('open-teleport', $event)"
      >
        <span class="font-bold text-slate-100 text-[12.5px] truncate">[{{ snap.mapId }}] {{ snap.mapName }}</span>
        <span v-if="gridCoord" class="font-mono text-[11px] text-teal-300/85 shrink-0">({{ gridCoord }})</span>
      </button>
    </div>

    <!-- Center: Restrict Stage + Phase + Weather + Countdown -->
    <div class="flex items-center gap-1.5 font-mono neo-tabular shrink-0">
      <span class="text-amber-300 font-bold">{{ snap.restrictStage }}/{{ snap.maxRestrictStages }}禁</span>
      <span
        v-if="snap.matchPhase === 'duel'"
        class="px-1 py-0.2 text-[10px] font-bold rounded-xs bg-rose-950/90 border border-rose-400/80 text-rose-200 animate-pulse"
      >死斗</span>
      <span
        v-else-if="snap.matchPhase === 'combo'"
        class="px-1 py-0.2 text-[10px] font-bold rounded-xs bg-amber-950/80 border border-amber-500/60 text-amber-200"
      >连斗</span>
      <span
        v-else-if="snap.matchPhase === 'stop_entry'"
        class="px-1 py-0.2 text-[10px] font-bold rounded-xs bg-amber-950/80 border border-amber-500/60 text-amber-200"
      >停激活</span>
      <span
        v-if="snap.self.hacked"
        class="px-1 py-0.2 text-[10px] font-bold rounded-xs bg-cyan-950/85 border border-cyan-400/65 text-cyan-200"
      >黑入</span>
      <span class="text-cyan-200 text-[11px] hidden sm:inline">{{ snap.weatherName }}</span>
      <span
        class="px-1.5 py-0.5 text-[11px] rounded-xs border"
        :class="
          snap.matchPhase === 'ended'
            ? 'border-rose-500/50 bg-rose-950/60 text-rose-300'
            : snap.nextRestrictSec <= 20
              ? 'border-amber-400/65 bg-amber-950/65 text-amber-200 animate-pulse'
              : 'border-slate-700 bg-[#0b111e] text-slate-200'
        "
      >{{ snap.matchPhase === 'ended' ? '结束' : formatRestrictTime(snap.nextRestrictSec) }}</span>
      <button
        v-if="snap.self.consoleUnlocked"
        type="button"
        class="px-1.5 py-0.5 text-[10px] rounded-xs bg-emerald-950/80 border border-emerald-500/50 text-[#98fb98] hover:border-teal-300 cursor-pointer"
        @click="$emit('open-teleport', $event)"
      >信道 {{ snap.consoleApi ?? 0 }}/{{ snap.consoleApiMax ?? 0 }}</button>
    </div>

    <!-- Right: Coords + Zoom + Net + Menu -->
    <div class="flex items-center gap-1.5 shrink-0 font-mono neo-tabular text-[11px]">
      <span class="hidden xl:inline text-slate-400">
        ({{ snap.self.x.toFixed(1) }},{{ snap.self.y.toFixed(1) }})
        <span class="text-teal-300/90 ml-0.5">{{ snap.self.speedMps.toFixed(1) }}m/s</span>
      </span>

      <span class="hidden xl:inline-block h-3.5 w-px bg-slate-700/80"></span>

      <div class="flex items-center gap-0.5">
        <button class="dts-btn !py-0.2 !px-1.5 text-[11px]" title="缩小 [-]" @click="$emit('zoom', $event, -4)">-</button>
        <button class="dts-btn !py-0.2 !px-1.5 text-[11px]" title="重置缩放 [0]" @click="$emit('zoom-reset', $event)">{{ zoomPct }}%</button>
        <button class="dts-btn !py-0.2 !px-1.5 text-[11px]" title="放大 [+]" @click="$emit('zoom', $event, 4)">+</button>
      </div>

      <span class="h-3.5 w-px bg-slate-700/80"></span>

      <div class="flex items-center gap-1">
        <span class="w-1.5 h-1.5 rounded-full" :class="connected ? 'bg-[#98fb98]' : 'bg-amber-400 animate-pulse'"></span>
        <span :class="connected ? 'text-emerald-300' : 'text-amber-300'">{{ connected ? 'WS' : '重连' }}</span>
        <span class="text-slate-400">{{ rttMs > 0 ? `${rttMs}ms` : '--' }}·R{{ rollbackCount }}</span>
      </div>

      <button
        v-if="showRightCollapseToggle"
        type="button"
        class="dts-btn !py-0.5 !px-1.5 text-[11px]"
        @click="$emit('toggle-right-collapse', $event)"
      >{{ rightCollapsed ? '展开终端' : '收起终端' }}</button>

      <button
        type="button"
        class="dts-btn !py-0.5 !px-2 text-[11px] text-slate-100"
        @click="$emit('open-system-menu', $event)"
      >[Esc] 菜单</button>
    </div>
  </header>
</template>

<script setup lang="ts">
import type { WorldSnapshot } from '../../game/types';

defineProps<{
  snap: WorldSnapshot;
  roomLabel: string;
  gridCoord?: string;
  zoomPct: number;
  connected: boolean;
  rttMs: number;
  rollbackCount: number;
  showRightCollapseToggle?: boolean;
  rightCollapsed?: boolean;
}>();

defineEmits<{
  (e: 'open-teleport', ev: Event): void;
  (e: 'zoom', ev: Event, delta: number): void;
  (e: 'zoom-reset', ev: Event): void;
  (e: 'toggle-right-collapse', ev: Event): void;
  (e: 'open-system-menu', ev: Event): void;
}>();

function formatRestrictTime(sec: number): string {
  const s = Math.max(0, Math.ceil(sec));
  if (s < 60) return `${s}s`;
  const m = Math.floor(s / 60);
  const r = s % 60;
  return `${m}:${String(r).padStart(2, '0')}`;
}
</script>
