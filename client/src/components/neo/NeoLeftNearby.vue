<template>
  <section class="flex-1 min-h-0 flex flex-col overflow-hidden bg-[#070b14]">
    <div class="neo-dock-hdr px-2 flex items-center justify-between text-slate-200 shrink-0">
      <div class="flex items-center gap-1.5">
        <span class="text-[#cceafa]">附近物品</span>
        <span
          v-if="totalCount > 0"
          class="px-1 py-0 text-[10px] font-mono neo-tabular rounded-xs bg-amber-400 text-black font-bold"
        >{{ totalCount }}</span>
      </div>
      <span v-if="unopenedChests.length > 0" class="text-[10px] font-mono text-amber-300">[F]开箱</span>
    </div>

    <div class="flex-1 min-h-0 overflow-y-auto p-1.5 space-y-1 text-xs">
      <!-- Unopened Chests -->
      <button
        v-for="nc in unopenedChests"
        :key="'nuc-' + nc.chest.id"
        type="button"
        class="w-full px-2 py-1 border border-amber-400/75 bg-[#1f1708] hover:border-yellow-300 text-amber-100 flex items-center justify-between gap-1.5 cursor-pointer rounded-xs"
        @click="$emit('cmd', $event, 'interact')"
      >
        <span class="font-bold truncate">
          [F] {{ (nc.chest.tier || 'large') === 'large' ? '稀有宝箱' : '小型补给箱' }}
        </span>
        <span class="text-[10px] font-mono neo-tabular text-amber-200 shrink-0">
          {{ (nc.chest.tier || 'large') === 'large' ? '-10体' : `${nc.chest.itemCount ?? 0}格` }} · {{ nc.dist.toFixed(1) }}m
        </span>
      </button>

      <!-- Opened Chest Items -->
      <div
        v-for="ci in openedChestItems"
        :key="'noc-' + ci.chestId + '-' + ci.item.slot"
        class="border border-cyan-500/65 bg-[#0a1820] hover:border-cyan-300 text-cyan-100 flex items-stretch gap-1 rounded-xs"
      >
        <div
          class="w-5 flex items-center justify-center border-r border-cyan-500/35 bg-cyan-950/60 text-amber-300 cursor-grab active:cursor-grabbing select-none shrink-0 text-[10px]"
          title="拖到背包槽位"
          @pointerdown="onChestDrag($event, ci.chestId, ci.item)"
        >⋮⋮</div>
        <div
          class="flex-1 min-w-0 px-1.5 py-0.5 flex items-center justify-between gap-1 cursor-pointer"
          @click="$emit('cmd', $event, 'loot_chest', { chestId: ci.chestId, itemIdx: ci.item.slot, targetSlot: 0 })"
        >
          <span class="truncate text-[11.5px]"><b class="text-cyan-300">[箱]</b> {{ ci.item.name }}</span>
          <span class="text-[10px] font-mono neo-tabular text-amber-200 shrink-0">
            {{ ci.item.effect }}/{{ formatDurability(ci.item.stack, ci.item.kind) }}
          </span>
        </div>
      </div>

      <!-- Ground Items -->
      <div
        v-for="ng in groundItems"
        :key="'ngi-' + ng.item.id"
        class="border border-amber-500/65 bg-[#1b1509] hover:border-amber-300 text-amber-100 flex items-stretch gap-1 rounded-xs"
      >
        <div
          class="w-5 flex items-center justify-center border-r border-amber-500/35 bg-amber-950/60 text-amber-300 cursor-grab active:cursor-grabbing select-none shrink-0 text-[10px]"
          title="拖到背包槽位"
          @pointerdown="onGroundDrag($event, ng.item)"
        >⋮⋮</div>
        <div
          class="flex-1 min-w-0 px-1.5 py-0.5 flex items-center justify-between gap-1 cursor-pointer"
          @click="$emit('cmd', $event, 'pickup_item', { itemId: ng.item.id, targetSlot: 0 })"
        >
          <span class="truncate text-[11.5px]"><b class="text-amber-300">[地]</b> {{ ng.item.name }}</span>
          <span class="text-[10px] font-mono neo-tabular text-amber-200 shrink-0">
            {{ ng.item.effect }}/{{ formatDurability(ng.item.stack, ng.item.kind) }}
          </span>
        </div>
      </div>

      <!-- Corpses -->
      <div
        v-for="nc in nearbyCorpses"
        :key="'ncp-' + nc.corpse.id"
        class="border border-rose-500/55 bg-[#180c12] rounded-xs p-1.5 space-y-1"
      >
        <div class="flex items-center justify-between gap-1 text-[11px]">
          <span class="font-bold text-rose-300 truncate">[尸] {{ nc.corpse.name }}</span>
          <div class="flex items-center gap-1 shrink-0">
            <span class="font-mono text-[10px] text-slate-400">{{ nc.corpse.ttl.toFixed(0) }}s</span>
            <button
              v-if="nc.corpse.money > 0"
              type="button"
              class="dts-btn active !py-0 !px-1.5 text-[10px]"
              @click="$emit('cmd', $event, 'loot_corpse', { corpseId: nc.corpse.id, itemIdx: -1, targetSlot: 0 })"
            >￥{{ nc.corpse.money }}</button>
          </div>
        </div>
        <div
          v-for="ci in nc.corpse.items"
          :key="'nci-' + nc.corpse.id + '-' + ci.slot"
          class="border border-slate-700/80 bg-[#0d111a] hover:border-rose-400/70 flex items-stretch gap-1 rounded-xs"
        >
          <div
            class="w-5 flex items-center justify-center border-r border-slate-800 bg-[#141925] text-amber-300 cursor-grab active:cursor-grabbing select-none shrink-0 text-[10px]"
            title="摸取并拖到背包槽位"
            @pointerdown="onCorpseDrag($event, nc.corpse.id, ci)"
          >⋮⋮</div>
          <div
            class="flex-1 min-w-0 px-1.5 py-0.5 flex items-center justify-between gap-1 cursor-pointer"
            @click="$emit('cmd', $event, 'loot_corpse', { corpseId: nc.corpse.id, itemIdx: ci.slot, targetSlot: 0 })"
          >
            <span class="truncate text-[11px] text-slate-100">{{ ci.name }}</span>
            <span class="text-[10px] font-mono neo-tabular text-amber-200 shrink-0">
              {{ ci.effect }}/{{ formatDurability(ci.stack, ci.kind) }}
            </span>
          </div>
        </div>
      </div>

      <div v-if="totalCount === 0" class="py-4 text-center text-[11px] text-slate-600">
        无
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { startDragImmediate, torusDist, type DragSource, type DropTarget } from '../../game/dragDrop';
import { formatDurability } from '../../game/itemMeta';
import type { BagItemView, ChestView, CorpseView, GroundItemView, WorldSnapshot } from '../../game/types';

const props = defineProps<{
  snap: WorldSnapshot;
  onDragCommit: (src: DragSource, target: DropTarget) => void;
}>();

defineEmits<{
  (e: 'cmd', ev: Event, type: string, payload?: unknown): void;
}>();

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

function onChestDrag(ev: PointerEvent, chestId: number, ci: BagItemView): void {
  startDragImmediate(
    ev,
    { sourceKind: 'chest', chestId, chestItemIdx: ci.slot, item: { ...ci } },
    props.onDragCommit,
  );
}

function onGroundDrag(ev: PointerEvent, gi: GroundItemView): void {
  startDragImmediate(
    ev,
    {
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
    },
    props.onDragCommit,
  );
}

function onCorpseDrag(ev: PointerEvent, corpseId: number, ci: BagItemView): void {
  startDragImmediate(
    ev,
    { sourceKind: 'corpse', corpseId, corpseItemIdx: ci.slot, item: { ...ci } },
    props.onDragCommit,
  );
}
</script>
