<template>
  <section class="field-pack" :class="{ listing, replacing: pending, named: prefs.names }" aria-label="随身背包">
    <header class="kit-heading">
      <button v-if="!listing" type="button" :aria-expanded="!folded" :disabled="!!pending" @click="folded = !folded">
        <FieldIcon name="bag" />随身背包 <span :class="{ full: usedCount >= 6 }">{{ usedCount }} / 6</span>
        <FieldIcon :name="folded ? 'down' : 'lift'" :size="14" />
      </button>
      <template v-else><FieldIcon name="bag" /><h3>随身背包</h3><i></i><span>{{ usedCount }} / 6</span></template>
      <button v-if="!listing" type="button" class="pack-open" @click="$emit('open', $event)"><kbd>Tab</kbd> 整备 ›</button>
    </header>
    <div v-if="!folded || listing || pending" class="neo-bag-grid" :class="{ 'is-list': listing }">
      <NeoItemTile v-for="{ slot, item } in slots" :key="slot" :item="item" :inactive="!!pending || inactive" :equipment="snap.self.equipment"
        data-drop-zone="bag" :data-slot="slot" class="field-bag-slot" role="button" tabindex="0"
        :class="[bagRowClass(slot, item), { 'is-empty': !item, 'is-source': dragState.active && dragState.source?.fromSlot === slot,
          chosen: pending?.slot === slot, 'in-pool': mixSlots?.includes(slot) }]"
        :aria-label="item ? bagTooltip(item) : '[' + slot + '] 空位 · 可拖入物品'"
        @pointerdown="onRowPointerDown($event, item, slot)"
        @keydown.enter.prevent.stop="pending ? replace(slot) : item && emit('slot-click', $event, slot)"
        @contextmenu.prevent="openBagContextMenu($event, slot)">
        <kbd>{{ slot }}</kbd>
        <template v-if="item">
          <img :src="itemIconUrl(item)" alt="" draggable="false" />
          <div v-if="listing || prefs.names" class="field-item-name truncate">
            {{ item.name }}
            <small v-if="listing">{{ itemSummary(item) }}</small>
          </div>
          <span class="field-item-count">{{ itemGauge(item).compact }}</span>
          <span v-if="mixSlots?.includes(slot)" class="pool-flag">已放入</span>
          <button v-if="listing && item.kind.startsWith('W') && item.flags?.includes('j') && !pending" type="button"
            class="field-control" :title="swapTitle?.(item)" @click.stop="emit('cmd', $event, 'weapon_swap', { slot })">
            {{ irreversible?.(item) ? '素材化' : '形态' }}
          </button>
          <button v-if="listing && !pending" class="field-unload" type="button" :aria-label="'更多操作 ' + item.name"
            @click.stop="openBagContextMenu($event, slot)">•••</button>
        </template>
        <template v-else><span class="field-cross" aria-hidden="true"></span><span v-if="listing">空位</span></template>
      </NeoItemTile>
    </div>
    <BagItemContextMenu v-if="!pending" :open="ctxMenu.open" :x="ctxMenu.x" :y="ctxMenu.y"
      :item="ctxMenu.slot ? bagItemAt(ctxMenu.slot) ?? null : null"
      @close="ctxMenu.open = false" @use-batch="onContextUseBatch" @drop="onContextDrop" />
  </section>
</template>

<script setup lang="ts">
import { computed, reactive, watch } from 'vue';
import { useFieldLayout } from '../../game/fieldLayout';
import { useFieldLoot, itemSummary } from '../../game/fieldLoot';
import FieldIcon from './FieldIcon.vue';
import BagItemContextMenu from '../BagItemContextMenu.vue';
import NeoItemTile from './NeoItemTile.vue';
import { itemIconUrl } from '../../game/assets';
import {
  canMergeItemsPreview, dragState, startDragWithThreshold, type DragSource, type DropTarget,
} from '../../game/dragDrop';
import { formatItemFlags, itemKindLabel } from '../../game/itemMeta';
import { itemGauge } from '../../game/itemGauge';
import type { BagItemView, WorldSnapshot } from '../../game/types';

const props = defineProps<{
  snap: WorldSnapshot;
  inactive?: boolean;
  listing?: boolean;
  mixSlots?: number[];
  swapTitle?: (item: BagItemView) => string;
  irreversible?: (item: BagItemView) => boolean;
  onDragCommit: (src: DragSource, target: DropTarget) => void;
}>();

const emit = defineEmits<{
  (e: 'cmd', ev: Event, type: string, payload?: unknown): void;
  (e: 'open', ev: Event): void;
  (e: 'slot-click', ev: Event, slotNum: number): void;
}>();

const ctxMenu = reactive({ open: false, x: 0, y: 0, slot: 0 });

const { pending, folded, replace } = useFieldLoot();
const { prefs } = useFieldLayout();
watch([pending, () => props.inactive], () => { ctxMenu.open = false; });

const slots = computed(() => [2, 3, 4, 5, 6, 7].map((slot) => ({ slot, item: bagItemAt(slot) })));

function openBagContextMenu(ev: MouseEvent, slotNum: number): void {
  if (pending.value || !bagItemAt(slotNum)) return;
  ctxMenu.slot = slotNum;
  ctxMenu.x = ev.clientX;
  ctxMenu.y = ev.clientY;
  ctxMenu.open = true;
}

function onContextUseBatch(slot: number, quantity: number): void {
  if (quantity === 1 || bagItemAt(slot)?.needsTarget) {
    emit('slot-click', new Event('click'), slot);
    return;
  }
  emit('cmd', new Event('click'), 'use_slot', { slot, quantity });
}

function onContextDrop(slot: number): void {
  emit('cmd', new Event('click'), 'drop_slot', { slot });
}

const usedCount = computed(() => (props.snap.inventory ?? []).filter((x) => x.slot >= 2 && x.slot <= 7).length);

function bagItemAt(slotNum: number): BagItemView | undefined {
  return props.snap.inventory?.find((x) => x.slot === slotNum);
}

function bagRowClass(slot: number, dst?: BagItemView): string {
  if (!dragState.active || dragState.target.kind !== 'bag' || dragState.target.slot !== slot) return '';
  const src = dragState.source;
  if (!src || src.fromSlot === slot) return '';
  if (!dst) return 'is-valid';
  if (src.sourceKind === 'weapon' || src.sourceKind === 'offhand') {
    if (!dst.kind.startsWith('W')) return 'is-invalid';
    return canMergeItemsPreview(dst, src.item, false).canMerge ? 'is-valid' : 'is-swap';
  }
  const preview = canMergeItemsPreview(dst, src.item, true);
  if (!preview.canMerge) return 'is-swap';
  return preview.willTurnPoison ? 'is-invalid' : 'is-valid';
}

function bagTooltip(it: BagItemView): string {
  const durStr = itemGauge(it).label;
  const kindStr = itemKindLabel(it.kind);
  const flags = formatItemFlags(it.flags).map((f) => f.label).join(' ');
  const actionHint = it.isEquipment ? '点击直接装备/替换 · 拖拽可换位或丢弃' : '点击使用 · 拖拽可合并/换位或丢弃';
  return `[${it.slot} · ${kindStr}] ${it.name} · 效${it.effect} · ${durStr}${flags ? ` · ${flags}` : ''}（${actionHint}）`;
}

function onRowPointerDown(ev: PointerEvent, item: BagItemView | undefined, slot: number): void {
  if (pending.value) {
    if (ev.button === 0) {
      ev.preventDefault();
      replace(slot);
    }
    return;
  }
  if (!item) return;
  startDragWithThreshold(
    ev, { sourceKind: 'bag', fromSlot: item.slot, item: { ...item } }, props.onDragCommit,
    () => emit('slot-click', ev, item.slot),
  );
}
</script>
