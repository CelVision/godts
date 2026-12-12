<template>
  <div
    v-if="open"
    data-ui-panel="true"
    class="fixed inset-0 z-[45] bg-black/72 backdrop-blur-[2px] flex items-center justify-center p-4 select-none"
    @click.self="$emit('close')"
  >
    <div class="neo-frame-9slice w-full max-w-[776px] max-h-[92vh] flex flex-col overflow-hidden text-xs">
      <!-- Modal Header -->
      <div class="flex items-center justify-between gap-2 px-3 py-2 border-b border-slate-800/90 bg-[#0b1019]/90 shrink-0">
        <div class="flex items-center gap-2 min-w-0 flex-wrap">
          <span class="font-bold text-[13.5px] text-slate-100">区域传送 · 常磐棋盘</span>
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
          <div class="flex items-center border border-slate-700/80 rounded-xs overflow-hidden">
            <button
              type="button"
              class="px-2 py-0.5 text-[11px] cursor-pointer transition-colors"
              :class="viewMode === 'board' ? 'bg-slate-700/80 text-emerald-300 font-bold' : 'bg-[#0b1018] text-slate-400 hover:text-slate-200'"
              @click="viewMode = 'board'"
            >棋盘</button>
            <button
              type="button"
              class="px-2 py-0.5 text-[11px] cursor-pointer transition-colors border-l border-slate-700/80"
              :class="viewMode === 'list' ? 'bg-slate-700/80 text-emerald-300 font-bold' : 'bg-[#0b1018] text-slate-400 hover:text-slate-200'"
              @click="viewMode = 'list'"
            >列表</button>
          </div>
          <button
            type="button"
            class="px-2 py-0.5 rounded-xs border border-slate-700 bg-[#101723] text-slate-200 hover:border-slate-500 cursor-pointer font-mono text-[11px]"
            @click="$emit('close')"
          >[M / Esc] 关闭</button>
        </div>
      </div>

      <!-- Modal Body -->
      <div class="flex-1 min-h-0 overflow-y-auto p-3 space-y-3">
        <!-- Spacious Non-Dense 10x10 Chessboard -->
        <ChessboardMap
          v-if="viewMode === 'board'"
          :maps="snap.maps ?? []"
          :current-map-id="snap.mapId"
          :hacked="Boolean(snap.self.hacked)"
          :interactive="true"
          :compact="true"
          :dense="false"
          :teleport-target-name="snap.self.teleportPhase ? snap.self.teleportTarget : ''"
          @select="onSelectMap"
        />

        <!-- Filterable List View -->
        <template v-else>
          <div class="flex flex-wrap gap-1.5">
            <button
              v-for="ft in filterTabs"
              :key="ft.id"
              type="button"
              class="px-2 py-0.5 text-[11px] border rounded-xs cursor-pointer"
              :class="mapFilter === ft.id ? 'border-emerald-400/70 bg-emerald-950/40 text-emerald-300 font-bold' : 'border-slate-700/80 bg-[#0d121c] text-slate-300'"
              @click="mapFilter = ft.id"
            >{{ ft.label }}</button>
          </div>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 max-h-[520px] overflow-y-auto pr-1">
            <div
              v-for="m in filteredMaps"
              :key="m.id"
              class="flex items-center gap-2.5 p-2 border rounded-xs"
              :class="m.id === snap.mapId ? 'bg-[#101e18] border-emerald-500/60' : 'bg-[#0b1018] border-slate-800'"
            >
              <img :src="`/img/location/${m.id}.jpg`" alt="loc" class="w-14 h-10 object-cover border border-slate-700 shrink-0" />
              <div class="flex-1 min-w-0">
                <div class="flex items-center gap-1 flex-wrap">
                  <span class="font-bold text-slate-100 truncate">[{{ m.id }}] {{ m.name }}</span>
                  <span v-if="m.gridCoord" class="font-mono text-[10px] text-slate-400">({{ m.gridCoord }})</span>
                  <span v-if="m.isShop" class="px-1 text-[10px] bg-amber-950 text-amber-300 border border-amber-700/70">商店</span>
                  <span v-if="m.restricted && !snap.self.hacked" class="px-1 text-[10px] bg-rose-950 text-rose-300 border border-rose-700/70">禁</span>
                  <span v-else-if="m.nextRestricted" class="px-1 text-[10px] bg-amber-950 text-amber-300 border border-amber-500/70">预禁</span>
                </div>
                <div class="text-[11px] text-slate-400 font-mono">玩:{{ m.playerCount }} · NPC:{{ m.npcCount }}</div>
              </div>
              <button
                v-if="m.id !== snap.mapId && (!m.restricted || snap.self.hacked)"
                type="button"
                class="dts-btn !py-1 !px-2 text-[11px] shrink-0"
                @click="onSelectMap(m)"
              >传送</button>
              <span v-else-if="m.id === snap.mapId" class="text-emerald-300 text-[11px] font-bold shrink-0">当前</span>
            </div>
          </div>
        </template>

        <!-- Preserved Isolated Battlefield Console Sub-Panel (locked initially until Poem of Ruin) -->
        <ConsoleSubPanel :snap="snap" @cmd="(t, p) => $emit('cmd', t, p)" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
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

const viewMode = ref<'board' | 'list'>('board');
const mapFilter = ref<'all' | 'open' | 'next' | 'restricted' | 'shop'>('all');

const filterTabs: Array<{ id: 'all' | 'open' | 'next' | 'restricted' | 'shop'; label: string }> = [
  { id: 'all', label: '全部' },
  { id: 'open', label: '开放安全' },
  { id: 'next', label: '即将禁区' },
  { id: 'restricted', label: '已禁区' },
  { id: 'shop', label: '商店区' },
];

const currentMapEntry = computed(() => props.snap.maps?.find((m) => m.id === props.snap.mapId) ?? null);

const filteredMaps = computed(() => {
  const list = props.snap.maps ?? [];
  if (mapFilter.value === 'open') return list.filter((m) => !m.restricted);
  if (mapFilter.value === 'next') return list.filter((m) => !m.restricted && m.nextRestricted);
  if (mapFilter.value === 'restricted') return list.filter((m) => m.restricted);
  if (mapFilter.value === 'shop') return list.filter((m) => m.isShop);
  return list;
});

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

