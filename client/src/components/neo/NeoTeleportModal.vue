<template>
  <div
    v-if="open"
    data-ui-panel="true"
    class="fixed inset-0 z-[45] bg-black/48 backdrop-blur-[2px] flex items-center justify-center p-4 select-none"
    @click.self="$emit('close')"
  >
    <div class="neo-frame-9slice w-full max-w-[776px] max-h-[92vh] flex flex-col overflow-hidden text-xs">
      <!-- Modal Header -->
      <div class="flex items-center justify-between gap-2 px-3 py-2 border-b border-slate-800/90 bg-[#0b1019]/90 shrink-0">
        <div class="flex items-center gap-2 min-w-0 flex-wrap">
          <span class="font-bold text-[13.5px] text-slate-100">区域传送 · 虚拟幻境棋盘</span>
          <span class="px-1.5 py-0.5 rounded-xs bg-[#0d141f] border border-slate-700/80 font-mono text-[11px] text-slate-200">
            [{{ snap.mapId }}] {{ snap.mapName }}
            <template v-if="currentMapEntry?.gridCoord"> ({{ currentMapEntry.gridCoord }})</template>
          </span>
          <span class="font-mono neo-tabular text-[11px] text-amber-300/90">
            {{ snap.restrictStage }}/{{ snap.maxRestrictStages }}禁 · {{ snap.matchPhase === 'ended' ? '已结束' : formatRestrictTime(snap.nextRestrictSec) }}
          </span>
          <span
            v-if="snap.self.hacked"
            class="px-1.5 py-0.5 text-[10px] rounded-xs bg-cyan-950/90 border border-cyan-500/60 text-cyan-200 font-bold"
          >已黑入解禁</span>
        </div>

        <div class="flex items-center gap-1.5 shrink-0">
          <button
            type="button"
            class="px-2 py-0.5 rounded-xs border border-slate-700 bg-[#101723] text-slate-200 hover:border-slate-500 cursor-pointer font-mono text-[11px]"
            @click="$emit('close')"
          >[M / Esc] 关闭</button>
        </div>
      </div>

      <!-- Modal Body -->
      <div class="flex-1 min-h-0 overflow-y-auto p-3 space-y-3">
        <ChessboardMap
          :maps="snap.maps ?? []"
          :current-map-id="snap.mapId"
          :hacked="Boolean(snap.self.hacked)"
          :interactive="true"
          :compact="true"
          :dense="false"
          :teleport-target-name="snap.self.teleportPhase ? snap.self.teleportTarget : ''"
          @select="onSelectMap"
        />

        <!-- Preserved Isolated Battlefield Console Sub-Panel (locked initially until Poem of Ruin) -->
        <ConsoleSubPanel :snap="snap" @cmd="(t, p) => $emit('cmd', t, p)" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import type { MapListEntry, WorldSnapshot } from '../../game/types';
import ChessboardMap from '../ChessboardMap.vue';
import ConsoleSubPanel from '../ConsoleSubPanel.vue';

const props = defineProps<{
  open: boolean;
  snap: WorldSnapshot;
}>();

const emit = defineEmits<{
  (e: 'close'): void;
  (e: 'cmd', type: string, payload?: unknown): void;
}>();

const currentMapEntry = computed(() => props.snap.maps?.find((m) => m.id === props.snap.mapId) ?? null);

function formatRestrictTime(sec: number): string {
  const s = Math.max(0, Math.ceil(sec));
  if (s < 60) return `${s}s`;
  const m = Math.floor(s / 60);
  const r = s % 60;
  return `${m}:${String(r).padStart(2, '0')}`;
}

function onSelectMap(m: MapListEntry): void {
  if (m.id === props.snap.mapId) return;
  if (m.restricted && !props.snap.self.hacked) return;
  emit('cmd', 'teleport', { mapId: m.id });
  emit('close');
}
</script>

