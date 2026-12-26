<template>
  <div class="kit-right">
    <div class="kit-heading">
      <FieldIcon name="shield" /><h3>人物装备</h3><i></i>
      <button class="kit-stats" @click="profileOpen = true" title="人物属性">
        <span>攻击 <b>{{ s.att ?? 0 }}</b></span>
        <span>防御 <b>{{ s.def ?? 0 }}</b></span>
        <FieldIcon name="arrow" :size="14" />
      </button>
    </div>
    <NeoEquipmentList :self="s" :on-drag-commit="onDragCommit" :is-irreversible-swap="irreversible" :wep-swap-title="swapTitle"
      @cmd="(t, p) => emit('cmd', t, p)" />
    <div class="kit-care" :class="{ hurt: s.injuries || s.ailments }">
      <div><FieldIcon name="hp" /> 身体状况
        <button v-if="s.injuries" :disabled="s.sp < 50" class="field-control" title="每次包扎第一处负伤"
          @click="emit('cmd', 'heal_injury')">包扎 · 50 体力</button>
        <span v-else-if="!s.ailments">{{ s.hp <= s.maxHp * 0.25 ? '生命危急' : '无伤病' }}</span>
      </div>
      <p v-if="s.injuries || s.ailments">
        {{ condition }}<small v-if="s.ailments"> 可使用药物</small><small v-if="s.injuries && s.sp < 50"> 体力不足</small>
      </p>
    </div>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue';
import type { WorldSnapshot, EquipSlotView } from '../../game/types';
import type { DragCommitHandler } from '../../game/dragDrop';
import { useFieldLayout } from '../../game/fieldLayout';
import NeoEquipmentList from './NeoEquipmentList.vue';
import FieldIcon from './FieldIcon.vue';
const props = defineProps<{
  snap: WorldSnapshot;
  onDragCommit: DragCommitHandler;
  irreversible: (item: EquipSlotView) => boolean;
  swapTitle: (item: EquipSlotView) => string;
}>();
const emit = defineEmits<{ (e: 'cmd', type: string, data?: unknown): void }>();
const { profileOpen } = useFieldLayout();
const s = computed(() => props.snap.self);
const labels: Record<string, string> = { h: '头伤', b: '胸伤', a: '腕伤', f: '足伤',
  p: '中毒', u: '烧伤', i: '冻结', e: '麻痹', w: '混乱' };
const condition = computed(() => [...(s.value.injuries || '') + (s.value.ailments || '')].map(k => labels[k] ?? k).join(' · '));
</script>
