<template>
  <aside
    data-ui-panel="true"
    class="neo-area-right neo-dock-panel border-l flex flex-col min-h-0 overflow-hidden select-none"
  >
    <!-- Top-Right Corner: Collapsible Radar & Enemy Intel / Location Scope -->
    <div class="shrink-0 border-b border-teal-400/20 bg-[#080d17]">
      <div class="neo-dock-hdr px-2 flex items-center justify-between gap-2">
        <span :class="hoveredEnemy ? 'text-amber-300 truncate' : 'text-[#cceafa]'">
          {{ hoveredEnemy ? `侦察 · ${hoveredEnemy.name}` : '雷达 / 区域' }}
        </span>
        <div class="flex items-center gap-1.5 shrink-0">
          <span v-if="!hoveredEnemy" class="font-mono text-[10px] text-slate-400">
            全图玩家 {{ totalPlayers }}
          </span>
          <button
            type="button"
            class="text-slate-400 hover:text-teal-200 px-1 cursor-pointer text-[11px]"
            :title="scopeCollapsed ? '展开雷达' : '收起雷达'"
            @click="toggleScope"
          >{{ scopeCollapsed ? '▾' : '▴' }}</button>
        </div>
      </div>

      <div v-show="!scopeCollapsed" class="p-1.5 flex items-stretch gap-2" :style="{ height: `${radarSize + 12}px` }">
        <div class="shrink-0 flex items-center justify-center">
          <TacticalRadar ref="radarRef" neo :size="radarSize" />
        </div>

        <div class="flex-1 min-w-0">
          <EnemyIntelCard v-if="hoveredEnemy" :enemy="hoveredEnemy" docked compact />

          <div
            v-else
            class="w-full h-full p-1.5 bg-[#060a12] border border-slate-800/85 flex flex-col justify-between text-[11px] overflow-hidden"
          >
            <div class="flex items-start gap-1.5 min-w-0">
              <img
                :src="`/img/location/${snap.mapId}.jpg`"
                alt="map"
                class="w-12 h-9 xl:w-14 xl:h-10 object-cover border border-teal-400/35 shrink-0 bg-[#04070d]"
              />
              <div class="min-w-0 flex-1">
                <div class="font-bold text-slate-100 truncate">[{{ snap.mapId }}] {{ snap.mapName }}</div>
                <div class="text-[10px] font-mono text-teal-300/85 leading-tight">
                  {{ currentMapEntry?.gridCoord || '' }}
                </div>
                <div class="text-[10px] font-mono text-slate-400 leading-tight mt-0.5">
                  玩家 {{ currentMapEntry?.playerCount ?? 0 }} · NPC {{ currentMapEntry?.npcCount ?? 0 }}
                </div>
              </div>
            </div>

            <div class="flex flex-wrap items-center gap-1 text-[10px]">
              <span v-if="currentMapEntry?.isShop" class="px-1 py-0.2 bg-amber-950/85 text-amber-300 border border-amber-600/60">商店</span>
              <span v-if="currentMapEntry?.nextRestricted" class="px-1 py-0.2 bg-amber-950/85 text-amber-200 border border-amber-500/60">即将禁区</span>
              <span v-else-if="currentMapEntry?.restricted" class="px-1 py-0.2 bg-rose-950/85 text-rose-300 border border-rose-500/60">禁区</span>
              <span v-if="currentMapEntry?.isDeepZone" class="px-1 py-0.2 bg-slate-900 text-slate-300 border border-slate-700">深区</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Shifted-Down Docked Tabbed Menu (fills remaining height down to viewport bottom) -->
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
        @cmd="(t, p) => $emit('cmd', t, p)"
        @use-slot="$emit('use-slot', $event)"
      />
    </div>
  </aside>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import type { DragSource, DropTarget } from '../../game/dragDrop';
import type { ActorView, ClubInfoSummary, WorldSnapshot } from '../../game/types';
import EnemyIntelCard from '../EnemyIntelCard.vue';
import RightMenu, { type MenuTabId } from '../RightMenu.vue';
import TacticalRadar from '../TacticalRadar.vue';

const props = defineProps<{
  snap: WorldSnapshot;
  clubs: ClubInfoSummary[];
  activeTab: MenuTabId;
  hoveredEnemy: ActorView | null;
  viewportW: number;
  onDragCommit: (src: DragSource, target: DropTarget) => void;
}>();

defineEmits<{
  (e: 'update:activeTab', tab: MenuTabId): void;
  (e: 'cycle-tab'): void;
  (e: 'cmd', type: string, payload?: unknown): void;
  (e: 'use-slot', slot: number): void;
}>();

const radarRef = ref<InstanceType<typeof TacticalRadar> | null>(null);
const scopeCollapsed = ref(false);

const radarSize = computed(() => {
  if (props.viewportW >= 1920) return 126;
  if (props.viewportW >= 1440) return 114;
  return 102;
});

const currentMapEntry = computed(() => props.snap.maps?.find((m) => m.id === props.snap.mapId) ?? null);
const totalPlayers = computed(() => (props.snap.maps ?? []).reduce((sum, m) => sum + (m.playerCount ?? 0), 0));

function toggleScope(ev: Event): void {
  (ev.currentTarget as HTMLElement | undefined)?.blur();
  scopeCollapsed.value = !scopeCollapsed.value;
}

function drawRadar(snap: WorldSnapshot, selfX: number, selfY: number, nowMs: number): void {
  radarRef.value?.draw(snap, selfX, selfY, nowMs);
}

defineExpose({ drawRadar });
</script>
