<template>
  <section class="shrink-0 border-b border-teal-400/20 flex flex-col bg-[#070b14]">
    <div class="neo-dock-hdr px-2 flex items-center justify-between text-slate-200 shrink-0">
      <span class="text-[#cceafa]">随身背包</span>
      <span class="font-mono neo-tabular text-[10px] text-slate-400">{{ usedCount }}/6</span>
    </div>

    <div class="p-1.5 space-y-1">
      <!-- [1] Equipped Primary Weapon Slot -->
      <div
        data-drop-zone="weapon"
        class="rounded-xs border px-1.5 py-1 flex items-center justify-between gap-1.5 transition-colors text-xs"
        :class="weaponSlotDropClass"
      >
        <div class="flex items-center gap-1 min-w-0 flex-1">
          <span class="px-1 py-0 text-[10px] font-mono bg-teal-950/90 text-[#98fb98] border border-teal-400/40 rounded-xs font-bold shrink-0">1</span>
          <span class="text-[10px] font-mono text-teal-300/85 shrink-0">{{ weaponShortLabel(snap.self.weaponKey) }}</span>
          <span class="font-bold text-[#98fb98] truncate" :title="snap.self.weaponName">{{ snap.self.weaponName }}</span>
        </div>
        <div class="flex items-center gap-1 shrink-0 font-mono neo-tabular text-[10px]">
          <span v-if="(snap.self.weaponKey === 'WG' || snap.self.weaponKey === 'WJ') && snap.self.gunSpreadDeg != null" class="text-sky-300">
            ±{{ snap.self.gunSpreadDeg.toFixed(1) }}°
          </span>
          <span class="text-amber-200">
            {{ snap.self.weaponEffect ?? 0 }}/{{ formatDurability(snap.self.weaponStack ?? -1, snap.self.weaponKey) }}
          </span>
          <button
            v-if="snap.self.weaponKey && snap.self.weaponKey !== 'WN'"
            type="button"
            class="px-1 text-[10px] text-slate-400 hover:text-amber-200 cursor-pointer"
            title="卸下主武器"
            @click="$emit('cmd', $event, 'unequip_slot', { slot: 'weapon' })"
          >卸</button>
        </div>
      </div>

      <!-- [2..7] Fixed 6 Bag Rows -->
      <div
        v-for="slotNum in [2, 3, 4, 5, 6, 7]"
        :key="'nlb-' + slotNum"
        data-drop-zone="bag"
        :data-slot="slotNum"
        class="rounded-xs border flex items-stretch gap-1 h-[27px] transition-colors overflow-hidden text-xs"
        :class="bagRowClass(slotNum)"
        @pointerdown="onRowPointerDown($event, slotNum)"
      >
        <template v-if="bagItemAt(slotNum)">
          <div
            class="w-5 flex items-center justify-center border-r border-slate-800 bg-[#060911] text-slate-400 hover:text-[#98fb98] cursor-grab active:cursor-grabbing select-none shrink-0 text-[10px]"
            title="拖拽换位/合并/丢弃"
            @pointerdown="onHandlePointerDown($event, slotNum)"
          >⋮⋮</div>
          <div class="flex-1 min-w-0 px-1 flex items-center justify-between gap-1 cursor-pointer">
            <div class="flex items-center gap-1 min-w-0">
              <span class="font-mono text-[10px] text-sky-300 font-bold shrink-0">[{{ slotNum }}]</span>
              <span class="font-medium text-slate-100 truncate text-[12px]" :title="bagItemAt(slotNum)!.name">
                {{ bagItemAt(slotNum)!.name }}
              </span>
            </div>
            <div class="flex items-center gap-1 shrink-0 font-mono neo-tabular text-[10px]">
              <span v-if="bagItemAt(slotNum)!.isAmmo" class="text-amber-300">
                ×{{ formatDurability(bagItemAt(slotNum)!.stack) }}
              </span>
              <span v-else class="text-amber-200">
                {{ bagItemAt(slotNum)!.effect }}/{{ formatDurability(bagItemAt(slotNum)!.stack, bagItemAt(slotNum)!.kind) }}
              </span>
              <button
                type="button"
                class="px-1 text-slate-400 hover:text-rose-300 cursor-pointer"
                title="丢弃"
                @pointerdown.stop
                @click.stop="$emit('cmd', $event, 'drop_slot', { slot: slotNum })"
              >×</button>
            </div>
          </div>
        </template>
        <template v-else>
          <div class="w-5 flex items-center justify-center border-r border-slate-800/60 bg-[#05080f] text-slate-700 select-none text-[10px]">·</div>
          <div class="flex-1 px-1.5 flex items-center text-[11px] text-slate-600 font-mono">
            [{{ slotNum }}] 空
          </div>
        </template>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import {
  canMergeItemsPreview,
  dragState,
  startDragImmediate,
  startDragWithThreshold,
  type DragItemPreview,
  type DragSource,
  type DropTarget,
} from '../../game/dragDrop';
import { ammoKindLabel, formatDurability, weaponShortLabel } from '../../game/itemMeta';
import type { BagItemView, WorldSnapshot } from '../../game/types';

const props = defineProps<{
  snap: WorldSnapshot;
  onDragCommit: (src: DragSource, target: DropTarget) => void;
}>();

const emit = defineEmits<{
  (e: 'cmd', ev: Event, type: string, payload?: unknown): void;
  (e: 'slot-click', ev: Event, slotNum: number): void;
}>();

const usedCount = computed(() => (props.snap.inventory ?? []).filter((x) => x.slot >= 2 && x.slot <= 7).length);

function bagItemAt(slotNum: number): BagItemView | undefined {
  return props.snap.inventory?.find((x) => x.slot === slotNum);
}

const equippedWeaponView = computed<DragItemPreview | null>(() => {
  const eq = props.snap.self.equipment?.find((e) => e.slot === 'weapon');
  if (eq && eq.name) {
    return {
      templateId: eq.templateId,
      itemId: eq.itemId,
      originName: eq.originName,
      enhanceLv: eq.enhanceLv,
      behaviorId: eq.behaviorId,
      name: eq.name,
      kind: eq.kind,
      effect: eq.effect,
      stack: eq.stack,
      flags: eq.flags,
      isEquipment: true,
    };
  }
  const s = props.snap.self;
  if (!s?.weaponName) return null;
  return {
    name: s.weaponName,
    kind: s.weaponKey || 'WN',
    effect: s.weaponEffect ?? 0,
    stack: s.weaponStack ?? -1,
    flags: s.weaponFlags,
    isEquipment: true,
  };
});

const weaponSlotDropClass = computed(() => {
  if (dragState.active && dragState.target.kind === 'weapon' && dragState.source) {
    const src = dragState.source;
    const isWeapon = src.item.kind.startsWith('W');
    const isAmmo = src.item.kind.startsWith('GB');
    let valid = false;
    if (isWeapon) {
      valid = true;
    } else if (isAmmo) {
      const s = props.snap.self;
      const matches = !s.requiredAmmoKind || src.item.kind === s.requiredAmmoKind;
      const hasRoom = (s.magMax ?? 0) <= 0 || (s.magAmmo ?? 0) < (s.magMax ?? 0);
      valid = (s.weaponKey === 'WG' || s.weaponKey === 'WJ') && !s.unreloadable && matches && hasRoom;
    } else {
      void canMergeItemsPreview(equippedWeaponView.value, src.item, false);
      void ammoKindLabel;
    }
    return valid
      ? 'border-[#98fb98] bg-[#1a3525] ring-1 ring-[#98fb98]'
      : 'border-rose-500 bg-[#2a1216] ring-1 ring-rose-500';
  }
  return 'border-teal-500/45 bg-[#0d1c19]';
});

function bagRowClass(slotNum: number): string {
  if (dragState.active && dragState.target.kind === 'bag' && dragState.target.slot === slotNum) {
    const dst = bagItemAt(slotNum);
    if (!dst) {
      return '!border-[#98fb98] !bg-[#163022] ring-1 ring-[#98fb98]';
    }
    if (dragState.source && canMergeItemsPreview(dst, dragState.source.item, true).canMerge) {
      const m = canMergeItemsPreview(dst, dragState.source.item, true);
      return m.willTurnPoison
        ? '!border-rose-400 !bg-[#2b1218] ring-1 ring-rose-400'
        : '!border-[#98fb98] !bg-[#153122] ring-1 ring-[#98fb98]';
    }
    return '!border-amber-400 !bg-[#2b2010] ring-1 ring-amber-400';
  }
  const it = bagItemAt(slotNum);
  if (!it) return 'border-slate-800/80 bg-[#05080f]';
  if (it.isEquipment) return 'border-slate-700/80 bg-[#0d121d] hover:border-amber-400/75';
  if (it.isAmmo) return 'border-amber-600/55 bg-[#17140d] hover:border-amber-300';
  return 'border-slate-700/80 bg-[#0a0f19] hover:border-teal-400/70';
}

function onHandlePointerDown(ev: PointerEvent, slotNum: number): void {
  const it = bagItemAt(slotNum);
  if (!it) return;
  startDragImmediate(ev, { sourceKind: 'bag', fromSlot: slotNum, item: { ...it } }, props.onDragCommit);
}

function onRowPointerDown(ev: PointerEvent, slotNum: number): void {
  const it = bagItemAt(slotNum);
  if (!it) return;
  startDragWithThreshold(
    ev,
    { sourceKind: 'bag', fromSlot: slotNum, item: { ...it } },
    props.onDragCommit,
    () => emit('slot-click', ev, slotNum),
  );
}
</script>
