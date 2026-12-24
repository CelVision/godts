<template>
  <section
    data-drop-zone="ground"
    class="flex-1 min-h-0 flex flex-col overflow-hidden bg-[#070a0f] transition-colors"
    :class="isBagDroppingHere ? 'ring-1 ring-inset ring-amber-400/75 bg-amber-950/15' : ''"
  >
    <div class="neo-dock-hdr px-2 flex items-center justify-between shrink-0">
      <div class="flex items-center gap-1.5">
        <span :class="totalCount > 0 ? 'text-slate-200' : 'text-slate-500'">附近掉落</span>
        <span
          v-if="totalCount > 0"
          class="px-1 py-0 text-[10px] font-mono neo-tabular rounded-xs bg-amber-400/90 text-black font-bold"
        >{{ totalCount }}</span>
      </div>
      <span v-if="isBagDroppingHere" class="text-[10px] text-amber-300 font-semibold">松手丢弃到地面</span>
      <span v-else-if="unopenedChests.some((x) => !x.chest.dormant)" class="text-[10px] font-mono text-amber-300">[F]开箱</span>
    </div>

    <div class="flex-1 min-h-0 overflow-y-auto p-1.5 space-y-1 text-xs">
      <!-- Unopened Chests -->
      <button
        v-for="nc in unopenedChests"
        :key="'nuc-' + nc.chest.id"
        type="button"
        :disabled="Boolean(nc.chest.dormant)"
        class="w-full px-2 py-1 border flex items-center justify-between gap-1.5 rounded-xs"
        :class="nc.chest.dormant
          ? 'border-slate-500/55 bg-slate-900/70 text-slate-400 cursor-not-allowed'
          : 'border-amber-400/65 bg-[#1b1408] hover:border-yellow-300 text-amber-100 cursor-pointer'"
        @click="!nc.chest.dormant && $emit('cmd', $event, 'interact')"
      >
        <span class="font-bold truncate">
          {{ nc.chest.dormant ? '[封锁]' : '[F]' }} {{ nc.chest.label || ((nc.chest.tier || 'large') === 'large' ? '稀有宝箱' : '小型补给箱') }}
        </span>
        <span
          class="text-[10px] font-mono neo-tabular shrink-0"
          :class="nc.chest.dormant ? 'text-slate-400' : 'text-amber-200'"
        >
          {{ nc.chest.dormant
            ? `${nc.chest.unlockStage ?? 1}禁解锁`
            : (nc.chest.tier || 'large') === 'large' ? '-10体' : `${nc.chest.itemCount ?? 0}格` }} · {{ nc.dist.toFixed(1) }}m
        </span>
      </button>

      <!-- Opened Chest Items (click to loot or drag anywhere into [1~7]) -->
      <div
        v-for="ci in openedChestItems"
        :key="'noc-' + ci.chestId + '-' + ci.item.slot"
        class="neo-item-bar-row border flex items-stretch rounded-xs h-[26px]"
        :style="itemRowStyle(ci.item.kind)"
        :title="itemTooltip('[箱]', ci.item.name, ci.item.kind, ci.item.effect, ci.item.stack, ci.item.maxStack)"
        @pointerdown="onChestRowPointerDown($event, ci.chestId, ci.item)"
      >
        <div
          class="absolute inset-y-0 left-0 pointer-events-none transition-[width] duration-150"
          :style="itemFillStyle(ci.item.kind, ci.item.stack, ci.item.maxStack)"
        ></div>
        <div
          class="relative z-10 w-5 flex items-center justify-center border-r border-black/35 bg-black/30 text-cyan-300 cursor-grab active:cursor-grabbing select-none shrink-0 text-[10px]"
          title="拖到上方 [1~7] 包裹槽位"
          @pointerdown="onChestDrag($event, ci.chestId, ci.item)"
        >⋮⋮</div>
        <div class="relative z-10 flex-1 min-w-0 px-1.5 flex items-center justify-between gap-1 cursor-pointer">
          <div class="flex items-center gap-1 min-w-0">
            <img
              :src="itemIconUrl(ci.item)"
              alt=""
              draggable="false"
              class="w-[15px] h-[15px] object-contain shrink-0 drop-shadow-[0_1px_2px_rgba(0,0,0,0.9)] pointer-events-none"
            />
            <span class="truncate text-[11.5px] text-slate-100"><b class="text-cyan-300/90">[箱]</b> {{ ci.item.name }}</span>
          </div>
          <span class="text-[10px] font-mono neo-tabular text-slate-200/90 shrink-0">
            {{ ci.item.effect }}/{{ formatDurability(ci.item.stack, ci.item.kind) }}
          </span>
        </div>
      </div>

      <!-- Ground Items (click to pickup or drag anywhere into [1~7]) -->
      <div
        v-for="ng in groundItems"
        :key="'ngi-' + ng.item.id"
        class="neo-item-bar-row border flex items-stretch rounded-xs h-[26px]"
        :style="itemRowStyle(ng.item.kind)"
        :title="itemTooltip('[地]', ng.item.name, ng.item.kind, ng.item.effect, ng.item.stack, ng.item.maxStack)"
        @pointerdown="onGroundRowPointerDown($event, ng.item)"
      >
        <div
          class="absolute inset-y-0 left-0 pointer-events-none transition-[width] duration-150"
          :style="itemFillStyle(ng.item.kind, ng.item.stack, ng.item.maxStack)"
        ></div>
        <div
          class="relative z-10 w-5 flex items-center justify-center border-r border-black/35 bg-black/30 text-amber-300 cursor-grab active:cursor-grabbing select-none shrink-0 text-[10px]"
          title="拖到上方 [1~7] 包裹槽位"
          @pointerdown="onGroundDrag($event, ng.item)"
        >⋮⋮</div>
        <div class="relative z-10 flex-1 min-w-0 px-1.5 flex items-center justify-between gap-1 cursor-pointer">
          <div class="flex items-center gap-1 min-w-0">
            <img
              :src="itemIconUrl(ng.item)"
              alt=""
              draggable="false"
              class="w-[15px] h-[15px] object-contain shrink-0 drop-shadow-[0_1px_2px_rgba(0,0,0,0.9)] pointer-events-none"
            />
            <span class="truncate text-[11.5px] text-slate-100"><b class="text-amber-300/90">[地]</b> {{ ng.item.name }}</span>
          </div>
          <span class="text-[10px] font-mono neo-tabular text-slate-200/90 shrink-0">
            {{ ng.item.effect }}/{{ formatDurability(ng.item.stack, ng.item.kind) }}
          </span>
        </div>
      </div>

      <!-- Corpses -->
      <div
        v-for="nc in nearbyCorpses"
        :key="'ncp-' + nc.corpse.id"
        class="border border-rose-500/45 bg-[#130a0f] rounded-xs p-1 space-y-1"
      >
        <div class="flex items-center justify-between gap-1 text-[10.5px] px-0.5">
          <span class="font-bold text-rose-300 truncate">[尸] {{ nc.corpse.name }}</span>
          <div class="flex items-center gap-1 shrink-0">
            <span class="font-mono text-[9.5px] text-slate-500">{{ nc.corpse.ttl.toFixed(0) }}s</span>
            <button
              v-if="nc.corpse.money > 0"
              type="button"
              class="px-1.5 py-0 rounded-xs border border-amber-500/55 bg-amber-950/60 text-amber-200 hover:border-amber-300 cursor-pointer text-[10px] font-mono"
              @click="$emit('cmd', $event, 'loot_corpse', { corpseId: nc.corpse.id, itemIdx: -1, targetSlot: 0 })"
            >￥{{ nc.corpse.money }}</button>
          </div>
        </div>
        <div
          v-for="ci in nc.corpse.items"
          :key="'nci-' + nc.corpse.id + '-' + ci.slot"
          class="neo-item-bar-row border flex items-stretch rounded-xs h-[25px]"
          :style="itemRowStyle(ci.kind)"
          :title="itemTooltip('[尸]', ci.name, ci.kind, ci.effect, ci.stack, ci.maxStack)"
          @pointerdown="onCorpseRowPointerDown($event, nc.corpse.id, ci)"
        >
          <div
            class="absolute inset-y-0 left-0 pointer-events-none transition-[width] duration-150"
            :style="itemFillStyle(ci.kind, ci.stack, ci.maxStack)"
          ></div>
          <div
            class="relative z-10 w-5 flex items-center justify-center border-r border-black/35 bg-black/30 text-amber-300 cursor-grab active:cursor-grabbing select-none shrink-0 text-[10px]"
            title="摸取并拖到包裹槽位"
            @pointerdown="onCorpseDrag($event, nc.corpse.id, ci)"
          >⋮⋮</div>
          <div class="relative z-10 flex-1 min-w-0 px-1.5 flex items-center justify-between gap-1 cursor-pointer">
            <div class="flex items-center gap-1 min-w-0">
              <img
                :src="itemIconUrl(ci)"
                alt=""
                draggable="false"
                class="w-[15px] h-[15px] object-contain shrink-0 drop-shadow-[0_1px_2px_rgba(0,0,0,0.9)] pointer-events-none"
              />
              <span class="truncate text-[11px] text-slate-100">{{ ci.name }}</span>
            </div>
            <span class="text-[10px] font-mono neo-tabular text-slate-200/90 shrink-0">
              {{ ci.effect }}/{{ formatDurability(ci.stack, ci.kind) }}
            </span>
          </div>
        </div>
      </div>

      <!-- Ultra-quiet empty state (recedes visually during combat, lights up when dragging bag items to drop) -->
      <div
        v-if="totalCount === 0"
        class="h-full min-h-[40px] flex items-center justify-center text-center px-2 text-[10.5px] transition-colors"
        :class="isBagDroppingHere ? 'text-amber-300 font-semibold' : 'text-slate-700'"
      >
        {{ isBagDroppingHere ? '松手丢弃至脚边地面' : '靠近掉落可拖入包裹 · 包裹可拖出丢弃' }}
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, type CSSProperties } from 'vue';
import { itemIconUrl } from '../../game/assets';
import {
  dragState,
  startDragImmediate,
  startDragWithThreshold,
  torusDist,
  type DragSource,
  type DropTarget,
} from '../../game/dragDrop';
import { computeDurabilityRatio, formatDurability, itemCategoryTheme, itemKindLabel } from '../../game/itemMeta';
import type { BagItemView, ChestView, CorpseView, GroundItemView, WorldSnapshot } from '../../game/types';

const props = defineProps<{
  snap: WorldSnapshot;
  onDragCommit: (src: DragSource, target: DropTarget) => void;
}>();

const emit = defineEmits<{
  (e: 'cmd', ev: Event, type: string, payload?: unknown): void;
}>();

const isBagDroppingHere = computed(() =>
  dragState.active &&
  (dragState.source?.sourceKind === 'bag' || dragState.source?.sourceKind === 'weapon') &&
  dragState.target.kind === 'map',
);

const unopenedChests = computed<Array<{ chest: ChestView; dist: number }>>(() => {
  const sx = props.snap.self.x;
  const sy = props.snap.self.y;
  const out: Array<{ chest: ChestView; dist: number }> = [];
  for (const c of props.snap.chests ?? []) {
    if (c.opened) continue;
    const d = torusDist(sx, sy, c.x, c.y);
    if (d <= 2.65) out.push({ chest: c, dist: d });
  }
  out.sort((a, b) => a.dist - b.dist || a.chest.id - b.chest.id);
  return out;
});

const openedChestItems = computed<Array<{ chestId: number; item: BagItemView }>>(() => {
  const sx = props.snap.self.x;
  const sy = props.snap.self.y;
  const chests = (props.snap.chests ?? [])
    .filter((c) => c.opened && c.items && c.items.length > 0 && torusDist(sx, sy, c.x, c.y) <= 2.65)
    .sort((a, b) => torusDist(sx, sy, a.x, a.y) - torusDist(sx, sy, b.x, b.y));
  const out: Array<{ chestId: number; item: BagItemView }> = [];
  for (const ch of chests) {
    for (const it of ch.items ?? []) {
      out.push({ chestId: ch.id, item: it });
    }
  }
  return out;
});

const groundItems = computed<Array<{ item: GroundItemView; dist: number }>>(() => {
  const sx = props.snap.self.x;
  const sy = props.snap.self.y;
  const out: Array<{ item: GroundItemView; dist: number }> = [];
  for (const gi of props.snap.items ?? []) {
    const d = torusDist(sx, sy, gi.x, gi.y);
    if (d <= 2.55) out.push({ item: gi, dist: d });
  }
  out.sort((a, b) => a.dist - b.dist || a.item.id - b.item.id);
  return out;
});

const nearbyCorpses = computed<Array<{ corpse: CorpseView; dist: number }>>(() => {
  const sx = props.snap.self.x;
  const sy = props.snap.self.y;
  const out: Array<{ corpse: CorpseView; dist: number }> = [];
  for (const cp of props.snap.corpses ?? []) {
    const d = torusDist(sx, sy, cp.x, cp.y);
    if (d <= 2.55) out.push({ corpse: cp, dist: d });
  }
  out.sort((a, b) => a.dist - b.dist || a.corpse.id - b.corpse.id);
  return out;
});

const totalCount = computed(() =>
  unopenedChests.value.length +
  openedChestItems.value.length +
  groundItems.value.length +
  nearbyCorpses.value.length,
);

function itemRowStyle(kind: string): CSSProperties {
  const theme = itemCategoryTheme(kind);
  return {
    backgroundColor: theme.trackBg,
    borderColor: theme.borderColor,
  };
}

function itemFillStyle(kind: string, stack: number, maxStack?: number): CSSProperties {
  const theme = itemCategoryTheme(kind);
  const r = computeDurabilityRatio(stack, maxStack, kind);
  if (r.pct <= 0) return { width: '0%' };
  return {
    width: `${r.pct}%`,
    background: theme.fillBg,
    borderRight: r.pct > 0 && r.pct < 100 ? `1px solid ${theme.edgeColor}` : undefined,
  };
}

function itemTooltip(prefix: string, name: string, kind: string, effect: number, stack: number, maxStack?: number): string {
  const r = computeDurabilityRatio(stack, maxStack, kind);
  const durStr = r.isInfinite ? '耐久 ∞' : `${r.curLabel}/${r.maxLabel}`;
  return `${prefix} [${itemKindLabel(kind)}] ${name} · 效${effect} · ${durStr}（点击拾取，拖动放入 [1~7]）`;
}

function buildGroundSource(gi: GroundItemView): DragSource {
  return {
    sourceKind: 'ground',
    itemId: gi.id,
    item: {
      templateId: gi.templateId,
      itemId: gi.itemId,
      originName: gi.originName,
      enhanceLv: gi.enhanceLv,
      behaviorId: gi.behaviorId,
      name: gi.name,
      kind: gi.kind,
      effect: gi.effect,
      stack: gi.stack,
      flags: gi.flags,
      isEquipment: gi.kind.startsWith('W') || gi.kind.startsWith('D') || gi.kind.startsWith('A') || gi.kind.startsWith('ss'),
      isAmmo: gi.kind.startsWith('GB') || gi.kind === 'GA',
    },
  };
}

function onChestDrag(ev: PointerEvent, chestId: number, ci: BagItemView): void {
  startDragImmediate(
    ev,
    { sourceKind: 'chest', chestId, chestItemIdx: ci.slot, item: { ...ci } },
    props.onDragCommit,
  );
}

function onChestRowPointerDown(ev: PointerEvent, chestId: number, ci: BagItemView): void {
  startDragWithThreshold(
    ev,
    { sourceKind: 'chest', chestId, chestItemIdx: ci.slot, item: { ...ci } },
    props.onDragCommit,
    () => emit('cmd', ev, 'loot_chest', { chestId, itemIdx: ci.slot, targetSlot: 0 }),
  );
}

function onGroundDrag(ev: PointerEvent, gi: GroundItemView): void {
  startDragImmediate(ev, buildGroundSource(gi), props.onDragCommit);
}

function onGroundRowPointerDown(ev: PointerEvent, gi: GroundItemView): void {
  startDragWithThreshold(
    ev,
    buildGroundSource(gi),
    props.onDragCommit,
    () => emit('cmd', ev, 'pickup_item', { itemId: gi.id, targetSlot: 0 }),
  );
}

function onCorpseDrag(ev: PointerEvent, corpseId: number, ci: BagItemView): void {
  startDragImmediate(
    ev,
    { sourceKind: 'corpse', corpseId, corpseItemIdx: ci.slot, item: { ...ci } },
    props.onDragCommit,
  );
}

function onCorpseRowPointerDown(ev: PointerEvent, corpseId: number, ci: BagItemView): void {
  startDragWithThreshold(
    ev,
    { sourceKind: 'corpse', corpseId, corpseItemIdx: ci.slot, item: { ...ci } },
    props.onDragCommit,
    () => emit('cmd', ev, 'loot_corpse', { corpseId, itemIdx: ci.slot, targetSlot: 0 }),
  );
}
</script>
