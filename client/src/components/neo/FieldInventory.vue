<template>
  <section class="kit-inventory">
    <NeoLeftNearby :snap="snap" :on-drag-commit="onDragCommit" listing @cmd="forward" />
    <NeoLeftBag :snap="snap" :on-drag-commit="onDragCommit" listing :swap-title="swapTitle" :irreversible="irreversible" :mix-slots="mixSlots"
      @cmd="forward" @slot-click="(_, n) => emit('use-slot', n)" />
    <FieldExchange v-if="pending" />
    <div v-else-if="selected" class="loot-inspect">
      <div class="loot-paper">
        <FieldIcon v-if="selected.money" name="cash" :size="38" />
        <img v-else :src="itemIconUrl(selected.item)" draggable="false" alt="" />
        <small>{{ selected.origin }}</small>
      </div>
      <div class="min-w-0">
        <small>{{ selected.money ? '遗体财物' : itemSummary(selected.item) }}</small>
        <h3>{{ selected.item.name }}</h3>
        <div v-if="compare" class="loot-compare"><span class="truncate">对比 {{ compare.name }}</span>
          <b :class="{ worse: diff < 0 }">{{ diff > 0 ? '↑ +' : diff < 0 ? '↓ ' : '＝ ' }}{{ diff }}</b>
        </div>
        <div v-else-if="selected.money">￥{{ selected.money }}</div>
        <div v-else-if="flags || selected.label !== selected.origin" class="loot-traits">{{ flags || selected.label }}</div>
        <button class="field-promote" @click="take(selected)"><kbd>{{ fieldKeys.F }}</kbd>
          {{ pickupPlan(snap, selected, prefs.merge) < 0 ? '选择替换格' : '拾取' }}
        </button>
      </div>
    </div>
    <div v-else class="kit-guide">
      <FieldIcon name="move" :size="18" />
      <span>点击物资拾取，点击背包使用。拖至战场丢弃。</span>
    </div>
  </section>
</template>
<script setup lang="ts">
import { computed } from 'vue';
import type { WorldSnapshot, BagItemView } from '../../game/types';
import type { DragCommitHandler } from '../../game/dragDrop';
import { formatItemFlags } from '../../game/itemMeta';
import { itemIconUrl } from '../../game/assets';
import { fieldKeys } from '../../game/fieldKeys';
import { useFieldLayout } from '../../game/fieldLayout';
import { useFieldLoot, itemSummary, pickupPlan } from '../../game/fieldLoot';
import NeoLeftNearby from './NeoLeftNearby.vue';
import NeoLeftBag from './NeoLeftBag.vue';
import FieldExchange from './FieldExchange.vue';
import FieldIcon from './FieldIcon.vue';
const props = defineProps<{
  snap: WorldSnapshot;
  onDragCommit: DragCommitHandler;
  irreversible?: (item: BagItemView) => boolean;
  swapTitle?: (item: BagItemView) => string;
  mixSlots?: number[];
}>();
const emit = defineEmits<{
  (e: 'cmd', type: string, data?: unknown): void;
  (e: 'use-slot', n: number): void;
}>();
const { pending, selected, take } = useFieldLoot();
const { prefs } = useFieldLayout();
const s = computed(() => props.snap.self);
const compare = computed(() => {
  const kind = selected.value?.item.kind;
  if (!kind || !/^(W|D)/.test(kind)) return;
  return s.value.equipment?.find(eq => eq.name && eq.slot !== 'offhand' && eq.kind === kind);
});
const diff = computed(() => (selected.value?.item.effect ?? 0) - (compare.value?.effect ?? 0));
const flags = computed(() => formatItemFlags(selected.value?.item.flags).map(f => f.label).join(' · '));
function forward(ev: Event, t: string, data?: unknown) {
  (ev.currentTarget as HTMLElement | null)?.blur?.();
  emit('cmd', t, data);
}
</script>
