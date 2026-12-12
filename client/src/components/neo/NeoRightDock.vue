<template>
  <aside
    data-ui-panel="true"
    class="neo-area-right neo-dock-panel border-l flex flex-col min-h-0 overflow-hidden select-none"
  >
    <!-- ================================================================
         COLLAPSED COMBAT STATE (Slim Radar + Zone Info + 6-Icon Nav Rail)
         ================================================================ -->
    <template v-if="!expanded">
      <!-- Ultra-compact Top Utility Micro-Bar -->
      <div class="neo-dock-hdr px-1.5 flex items-center justify-between gap-1 shrink-0">
        <div class="flex items-center gap-1 font-mono neo-tabular text-[10px] min-w-0">
          <span
            class="w-1.5 h-1.5 rounded-full shrink-0"
            :class="connected ? 'bg-emerald-400' : 'bg-amber-400 animate-pulse'"
            :title="connected ? `WS 在线 · RTT ${rttMs}ms · 回滚 ${rollbackCount}` : '重连中'"
          ></span>
          <span class="text-slate-500 truncate">{{ rttMs > 0 ? `${rttMs}ms` : '--' }}</span>
        </div>

        <div class="flex items-center gap-0.5 shrink-0 font-mono text-[10px]">
          <button
            type="button"
            class="px-1 py-0 text-slate-400 hover:text-slate-100 border border-transparent hover:border-slate-700 rounded-xs cursor-pointer"
            title="缩小 [-]"
            @click="$emit('zoom', $event, -4)"
          >-</button>
          <button
            type="button"
            class="px-0.5 py-0 text-slate-400 hover:text-slate-100 cursor-pointer neo-tabular"
            title="重置缩放 [0]"
            @click="$emit('zoom-reset', $event)"
          >{{ zoomPct }}%</button>
          <button
            type="button"
            class="px-1 py-0 text-slate-400 hover:text-slate-100 border border-transparent hover:border-slate-700 rounded-xs cursor-pointer"
            title="放大 [+]"
            @click="$emit('zoom', $event, 4)"
          >+</button>
          <button
            type="button"
            class="ml-0.5 px-1 py-0 text-[10px] border border-slate-700/80 bg-[#0d121c] text-slate-300 hover:border-slate-500 hover:text-white rounded-xs cursor-pointer"
            title="系统菜单 [Esc]"
            @click="$emit('open-system-menu', $event)"
          >Esc</button>
        </div>
      </div>

      <!-- Compact Circular Radar + Single-Source Zone & Match Status -->
      <div class="shrink-0 border-b border-slate-800/80 px-1.5 py-2 space-y-1.5 bg-[#070a0f]">
        <div class="flex items-center justify-center">
          <TacticalRadar ref="radarRef" neo :size="collapsedRadarSize" />
        </div>

        <div class="space-y-0.5 text-center">
          <button
            type="button"
            class="w-full flex items-center justify-center gap-1 text-[12px] font-bold text-slate-100 hover:text-emerald-300 cursor-pointer truncate"
            title="打开常磐棋盘传送 [M]"
            @click="$emit('open-teleport-modal', $event)"
          >
            <span class="truncate">{{ snap.mapName }}</span>
            <span v-if="currentMapEntry?.gridCoord" class="font-mono text-[10px] text-slate-400 shrink-0">
              {{ currentMapEntry.gridCoord }}
            </span>
          </button>

          <div class="flex items-center justify-center flex-wrap gap-1 font-mono neo-tabular text-[10.5px]">
            <span class="text-amber-300/90 font-semibold">{{ snap.restrictStage }}/{{ snap.maxRestrictStages }}禁</span>
            <span class="text-slate-600">·</span>
            <span :class="snap.nextRestrictSec <= 20 && snap.matchPhase !== 'ended' ? 'text-amber-300 font-bold animate-pulse' : 'text-slate-300'">
              {{ snap.matchPhase === 'ended' ? '结束' : formatRestrictTime(snap.nextRestrictSec) }}
            </span>
            <span class="text-slate-600">·</span>
            <span class="text-slate-400">存{{ totalPlayers }}</span>
          </div>

          <div class="flex items-center justify-center flex-wrap gap-1 text-[9.5px]">
            <span class="text-slate-500">{{ snap.weatherName }}</span>
            <span v-if="snap.matchPhase === 'duel'" class="px-1 py-0 bg-rose-950/90 border border-rose-500/70 text-rose-200 rounded-xs font-bold animate-pulse">死斗</span>
            <span v-else-if="snap.matchPhase === 'combo'" class="px-1 py-0 bg-amber-950/80 border border-amber-500/60 text-amber-200 rounded-xs">连斗</span>
            <span v-else-if="snap.matchPhase === 'stop_entry'" class="px-1 py-0 bg-amber-950/80 border border-amber-500/60 text-amber-200 rounded-xs">停激活</span>
            <span v-if="snap.self.hacked" class="px-1 py-0 bg-cyan-950/85 border border-cyan-500/60 text-cyan-200 rounded-xs">黑入</span>
            <span v-if="currentMapEntry?.isShop" class="px-1 py-0 bg-amber-950/80 border border-amber-600/60 text-amber-300 rounded-xs">商店</span>
            <span v-if="currentMapEntry?.nextRestricted" class="px-1 py-0 bg-amber-950/80 border border-amber-500/60 text-amber-200 rounded-xs">预禁</span>
            <span v-else-if="currentMapEntry?.restricted" class="px-1 py-0 bg-rose-950/80 border border-rose-500/60 text-rose-300 rounded-xs">禁区</span>
            <button
              v-if="snap.self.consoleUnlocked"
              type="button"
              class="px-1 py-0 bg-emerald-950/80 border border-emerald-500/50 text-emerald-300 rounded-xs font-mono cursor-pointer"
              title="打开终端控制子面板 [M]"
              @click="$emit('open-teleport-modal', $event)"
            >信道{{ snap.consoleApi ?? 0 }}/{{ snap.consoleApiMax ?? 0 }}</button>
          </div>
        </div>
      </div>

      <!-- Dynamic Enemy Intel Card (strictly shown only while hovering an enemy) -->
      <div v-if="hoveredEnemy" class="shrink-0 border-b border-slate-800/80 p-1.5 bg-[#080c13]">
        <EnemyIntelCard :enemy="hoveredEnemy" docked compact />
      </div>

      <!-- Slim Vertical 6-Tab Navigation Rail (with P0 Tactical Nav Icons + 9-Slice Metal Buttons) -->
      <div class="flex-1 min-h-0 flex flex-col justify-between p-1.5 overflow-y-auto">
        <nav class="space-y-1">
          <button
            v-for="item in railTabs"
            :key="'rail-' + item.id"
            type="button"
            class="neo-btn-tactical w-full !py-1.5 !px-2 flex items-center justify-between gap-1.5 cursor-pointer text-left"
            :class="activeTab === item.id && item.id !== 'teleport' ? '!text-slate-100 brightness-110' : ''"
            :title="item.title"
            @click="onRailClick($event, item.id)"
          >
            <div class="flex items-center gap-2 min-w-0">
              <UiIcon :name="`nav_${item.id}`" :size="15" />
              <span class="text-[12px] font-medium truncate">{{ item.label }}</span>
            </div>

            <div class="flex items-center gap-1 shrink-0 font-mono text-[10px]">
              <span
                v-if="item.id === 'teleport'"
                class="px-1 py-0 rounded-xs bg-slate-900 border border-slate-700 text-slate-400"
              >M</span>
              <span
                v-else-if="item.id === 'equip' && (snap.self.injuries || snap.self.ailments)"
                class="w-1.5 h-1.5 rounded-full bg-amber-400"
                title="有负伤或异常状态可清理"
              ></span>
              <span
                v-else-if="item.id === 'skills' && (snap.self.skillPoints ?? 0) > 0"
                class="px-1 py-0 rounded-xs bg-emerald-950/90 border border-emerald-500/60 text-emerald-300 font-bold"
              >+{{ snap.self.skillPoints }}</span>
              <span
                v-else-if="item.id === 'skills' && snap.self.clubId === 0"
                class="px-1 py-0 rounded-xs bg-cyan-950/80 border border-cyan-500/50 text-cyan-300"
              >选</span>
              <span
                v-else-if="item.id === 'shop' && currentMapEntry?.isShop"
                class="w-1.5 h-1.5 rounded-full bg-amber-300"
                title="当前位于商店区域"
              ></span>
              <span
                v-else-if="item.id === 'team' && snap.self.teamId"
                class="w-1.5 h-1.5 rounded-full bg-cyan-400"
              ></span>
            </div>
          </button>
        </nav>

        <!-- Bottom Expand Toggle -->
        <button
          type="button"
          class="neo-btn-tactical mt-2 w-full !py-1 !px-2 text-[11px] font-mono flex items-center justify-center gap-1 cursor-pointer"
          title="展开右侧详情面板 [Tab]"
          @click="toggleExpand($event, true)"
        >
          <span>◀ Tab 展开面板</span>
        </button>
      </div>
    </template>

    <!-- ================================================================
         EXPANDED MANAGEMENT STATE (Collapsible Radar + Deduplicated RightMenu)
         ================================================================ -->
    <template v-else>
      <!-- Top Header Strip with Match Summary + Controls + Collapse Button -->
      <div class="neo-dock-hdr px-2 flex items-center justify-between gap-1.5 shrink-0">
        <button
          type="button"
          class="flex items-center gap-1.5 min-w-0 text-left hover:text-emerald-300 cursor-pointer truncate"
          title="打开居中大图棋盘 [M]"
          @click="$emit('open-teleport-modal', $event)"
        >
          <span class="font-bold text-slate-200 truncate">{{ snap.mapName }}</span>
          <span class="font-mono text-[10px] text-amber-300/90 shrink-0">
            {{ snap.restrictStage }}/{{ snap.maxRestrictStages }}禁 {{ snap.matchPhase === 'ended' ? '结束' : formatRestrictTime(snap.nextRestrictSec) }}
          </span>
          <span class="font-mono text-[10px] text-slate-400 shrink-0">存{{ totalPlayers }}</span>
        </button>

        <div class="flex items-center gap-1 shrink-0 font-mono text-[10px]">
          <span
            class="w-1.5 h-1.5 rounded-full"
            :class="connected ? 'bg-emerald-400' : 'bg-amber-400 animate-pulse'"
            :title="connected ? `WS ${rttMs}ms · R${rollbackCount}` : '重连中'"
          ></span>
          <button
            type="button"
            class="px-1 text-slate-400 hover:text-white cursor-pointer"
            title="缩小 [-]"
            @click="$emit('zoom', $event, -4)"
          >-</button>
          <button
            type="button"
            class="text-slate-400 hover:text-white cursor-pointer neo-tabular"
            title="重置缩放 [0]"
            @click="$emit('zoom-reset', $event)"
          >{{ zoomPct }}%</button>
          <button
            type="button"
            class="px-1 text-slate-400 hover:text-white cursor-pointer"
            title="放大 [+]"
            @click="$emit('zoom', $event, 4)"
          >+</button>
          <button
            type="button"
            class="px-1 border border-slate-700/80 bg-[#0d121c] text-slate-300 hover:text-white rounded-xs cursor-pointer"
            title="系统菜单 [Esc]"
            @click="$emit('open-system-menu', $event)"
          >Esc</button>
          <button
            type="button"
            class="px-1.5 py-0 border border-slate-700 bg-[#101723] text-slate-200 hover:border-slate-500 rounded-xs cursor-pointer"
            title="收起为侧栏图标轨 [Esc]"
            @click="toggleExpand($event, false)"
          >收起 ▶</button>
        </div>
      </div>

      <!-- Compact Collapsible Radar + Enemy Intel / Zone Scope -->
      <div class="shrink-0 border-b border-slate-800/80 bg-[#070a0f]">
        <div class="px-2 py-0.5 flex items-center justify-between text-[10.5px] text-slate-400 border-b border-slate-800/50">
          <span :class="hoveredEnemy ? 'text-amber-300 truncate font-semibold' : ''">
            {{ hoveredEnemy ? `侦察 · ${hoveredEnemy.name}` : `雷达 · ${snap.weatherName}` }}
          </span>
          <button
            type="button"
            class="text-slate-500 hover:text-slate-200 px-1 cursor-pointer text-[10px]"
            :title="scopeCollapsed ? '展开雷达' : '折叠雷达'"
            @click="toggleScope"
          >{{ scopeCollapsed ? '▾ 展开雷达' : '▴ 折叠雷达' }}</button>
        </div>

        <div v-show="!scopeCollapsed" class="p-1.5 flex items-stretch gap-2" :style="{ height: `${expandedRadarSize + 12}px` }">
          <div class="shrink-0 flex items-center justify-center">
            <TacticalRadar ref="radarRef" neo :size="expandedRadarSize" />
          </div>

          <div class="flex-1 min-w-0">
            <EnemyIntelCard v-if="hoveredEnemy" :enemy="hoveredEnemy" docked compact />

            <div
              v-else
              class="w-full h-full p-1.5 bg-[#060910] border border-slate-800/80 flex flex-col justify-between text-[11px] overflow-hidden"
            >
              <div class="flex items-start gap-1.5 min-w-0">
                <img
                  :src="`/img/location/${snap.mapId}.jpg`"
                  alt="map"
                  class="w-11 h-8 object-cover border border-slate-700/70 shrink-0 bg-[#04070d]"
                />
                <div class="min-w-0 flex-1">
                  <div class="font-bold text-slate-200 truncate">[{{ snap.mapId }}] {{ snap.mapName }}</div>
                  <div class="text-[10px] font-mono text-slate-400 leading-tight">
                    {{ currentMapEntry?.gridCoord || '' }} · 玩{{ currentMapEntry?.playerCount ?? 0 }} / N{{ currentMapEntry?.npcCount ?? 0 }}
                  </div>
                </div>
              </div>

              <div class="flex flex-wrap items-center gap-1 text-[10px]">
                <span v-if="currentMapEntry?.isShop" class="px-1 py-0 bg-amber-950/80 text-amber-300 border border-amber-600/50">商店</span>
                <span v-if="currentMapEntry?.nextRestricted" class="px-1 py-0 bg-amber-950/80 text-amber-200 border border-amber-500/50">即将禁区</span>
                <span v-else-if="currentMapEntry?.restricted" class="px-1 py-0 bg-rose-950/80 text-rose-300 border border-rose-500/50">禁区</span>
                <span v-if="snap.self.hacked" class="px-1 py-0 bg-cyan-950/80 text-cyan-200 border border-cyan-500/50">黑入解禁</span>
                <span v-if="currentMapEntry?.isDeepZone" class="px-1 py-0 bg-slate-900 text-slate-400 border border-slate-700">深区</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Deduplicated Docked Tabbed Menu -->
      <div class="flex-1 min-h-0 overflow-hidden">
        <RightMenu
          mode="docked"
          :open="true"
          :active-tab="activeTab"
          :snap="snap"
          :clubs="clubs"
          :on-drag-commit="onDragCommit"
          @update:active-tab="$emit('update:activeTab', $event)"
          @cycle-tab="$emit('cycle-tab')"
          @open-teleport-modal="$emit('open-teleport-modal', $event)"
          @collapse-dock="$emit('update:expanded', false)"
          @cmd="(t, p) => $emit('cmd', t, p)"
          @use-slot="$emit('use-slot', $event)"
        />
      </div>
    </template>
  </aside>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import type { DragSource, DropTarget } from '../../game/dragDrop';
import type { ActorView, ClubInfoSummary, WorldSnapshot } from '../../game/types';
import EnemyIntelCard from '../EnemyIntelCard.vue';
import RightMenu, { type MenuTabId } from '../RightMenu.vue';
import TacticalRadar from '../TacticalRadar.vue';
import UiIcon from './UiIcon.vue';

const props = defineProps<{
  snap: WorldSnapshot;
  clubs: ClubInfoSummary[];
  activeTab: MenuTabId;
  expanded: boolean;
  hoveredEnemy: ActorView | null;
  viewportW: number;
  roomLabel: string;
  zoomPct: number;
  connected: boolean;
  rttMs: number;
  rollbackCount: number;
  onDragCommit: (src: DragSource, target: DropTarget) => void;
}>();

const emit = defineEmits<{
  (e: 'update:activeTab', tab: MenuTabId): void;
  (e: 'update:expanded', val: boolean): void;
  (e: 'open-teleport-modal', ev?: Event): void;
  (e: 'cycle-tab'): void;
  (e: 'cmd', type: string, payload?: unknown): void;
  (e: 'use-slot', slot: number): void;
  (e: 'zoom', ev: Event, delta: number): void;
  (e: 'zoom-reset', ev: Event): void;
  (e: 'open-system-menu', ev: Event): void;
}>();

const radarRef = ref<InstanceType<typeof TacticalRadar> | null>(null);
const scopeCollapsed = ref(false);

const railTabs: Array<{ id: MenuTabId; label: string; title: string }> = [
  { id: 'equip', label: '装备', title: '展开已穿戴装备、熟练度与伤病清理' },
  { id: 'craft', label: '合成', title: '展开常规 / 同调 / 超量合成台' },
  { id: 'teleport', label: '传送', title: '打开居中大棋盘传送与终端控制 [M]' },
  { id: 'skills', label: '技能', title: '展开社团选择与技能树' },
  { id: 'shop', label: '商店', title: '展开区域商店补给购买' },
  { id: 'team', label: '队伍', title: '展开队伍与队友位置' },
];

const collapsedRadarSize = computed(() => {
  if (props.viewportW >= 1600) return 168;
  if (props.viewportW >= 1366) return 158;
  return 146;
});

const expandedRadarSize = computed(() => {
  if (props.viewportW >= 1600) return 136;
  return 124;
});

const currentMapEntry = computed(() => props.snap.maps?.find((m) => m.id === props.snap.mapId) ?? null);
const totalPlayers = computed(() => (props.snap.maps ?? []).reduce((sum, m) => sum + (m.playerCount ?? 0), 0));

function formatRestrictTime(sec: number): string {
  const s = Math.max(0, Math.ceil(sec));
  if (s < 60) return `${s}s`;
  const m = Math.floor(s / 60);
  const r = s % 60;
  return `${m}:${String(r).padStart(2, '0')}`;
}

function toggleScope(ev: Event): void {
  (ev.currentTarget as HTMLElement | undefined)?.blur();
  scopeCollapsed.value = !scopeCollapsed.value;
}

function toggleExpand(ev: Event, val: boolean): void {
  (ev.currentTarget as HTMLElement | undefined)?.blur();
  emit('update:expanded', val);
}

function onRailClick(ev: Event, tab: MenuTabId): void {
  (ev.currentTarget as HTMLElement | undefined)?.blur();
  if (tab === 'teleport') {
    emit('open-teleport-modal', ev);
    return;
  }
  emit('update:activeTab', tab);
  emit('update:expanded', true);
}

function drawRadar(snap: WorldSnapshot, selfX: number, selfY: number, nowMs: number): void {
  radarRef.value?.draw(snap, selfX, selfY, nowMs);
}

defineExpose({ drawRadar });
</script>
