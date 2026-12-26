<template>
  <section class="field-gear" aria-label="人物装备部位">
    <div ref="chart" class="body-chart" aria-label="装备部位图">
      <div class="scope"></div>
      <EquipmentFigure class="figure-body" />
      <svg class="lines" fill="none" aria-hidden="true">
        <g v-for="lead in leads" :key="lead.slot" :class="{ marked: selectedSlot === lead.slot }">
          <path :d="lead.path" /><circle :cx="lead.x" :cy="lead.y" r="3" />
        </g>
      </svg>
      <button v-for="{ slot, eq, gauge } in worn" :key="slot" type="button" class="gear-node"
        :class="['slot-' + slot, dropState(slot), { 'item-gauge': gauge, equipped: !!eq?.name }]"
        :style="gauge?.style" :title="describe(slot, eq)" :aria-pressed="selectedSlot === slot" data-drop-zone="gear" :data-gear="slot"
        @click="inspect(slot)">
        <img v-if="eq?.name" :src="itemIconUrl(eq)" alt="" draggable="false" />
        <FieldIcon v-else name="plus" :size="18" />
        <span>{{ slotNames[slot] }}</span><small class="truncate">{{ eq?.name || '未装备' }}</small>
        <b v-if="gauge" class="gear-amount">{{ gauge.compact }}</b>
      </button>
    </div>
    <div class="kit-heading">
      <FieldIcon name="sword" /><h3>武器</h3><i></i>
      <button v-if="self.offhandName" @click="emit('cmd', 'swap_offhand')"><kbd>{{ fieldKeys.Q }}</kbd><FieldIcon name="switch" :size="15" />换手</button>
    </div>
    <div class="hand-slots">
      <button v-for="{ slot, eq, gauge } in hands" :key="slot" type="button" class="hand-slot"
        :class="[dropState(slot), { 'item-gauge': gauge, equipped: !!gauge }]" :style="gauge?.style"
        :data-drop-zone="slot" :title="describe(slot, eq)" :aria-pressed="selectedSlot === slot"
        @pointerdown="eq && start($event, eq)" @click="inspect(slot)">
        <span>{{ slotNames[slot] }}</span>
        <img v-if="eq?.name" :src="itemIconUrl(eq)" alt="" draggable="false" />
        <FieldIcon v-else name="plus" />
        <div><strong class="truncate">{{ eq?.name || '未装备' }}</strong><small>{{ gauge?.label || '空槽' }}</small></div>
      </button>
    </div>
    <section v-if="selectedEq" class="gear-detail" :aria-label="`${slotNames[selectedEq.slot] ?? selectedEq.slot}装备详情`">
      <div class="gear-detail-icon" :class="{ 'item-gauge': selectedGauge }" :style="selectedGauge?.style">
        <img v-if="selectedEq.name" :src="itemIconUrl(selectedEq)" alt="" draggable="false" />
        <FieldIcon v-else name="plus" />
      </div>
      <button class="gear-close" @click="selectedSlot = ''" aria-label="关闭装备详情"><FieldIcon name="cross" :size="16" /></button>
      <div class="gear-detail-copy">
        <div class="gear-detail-head">
          <div class="min-w-0">
            <small>{{ slotNames[selectedEq.slot] ?? selectedEq.slot }} · {{ itemKindLabel(selectedEq.kind, selectedEq.slot) }}</small>
            <strong>{{ selectedEq.name || '尚未装备' }}</strong>
            <small v-if="selectedEq.originName && selectedEq.name !== selectedEq.originName">原名 {{ selectedEq.originName }}</small>
            <small v-if="selectedEq.slot === 'weapon' && self.clubId && !self.weaponMatched" class="gear-mismatch">
              需{{ weaponKeyLabel(self.clubWeaponKey) }}
            </small>
          </div>
          <div v-if="selectedGauge" class="gear-actions">
            <button v-if="selectedEq.slot === 'offhand'" type="button" class="field-control"
              :title="'切换主副武器 [' + fieldKeys.Q + ']'" @click="$emit('cmd', 'swap_offhand')">切换</button>
            <button v-if="selectedEq.slot === 'weapon' && selectedEq.flags?.includes('j')" type="button" class="field-control"
              :class="{ irreversible: isIrreversibleSwap(selectedEq) }" :title="wepSwapTitle(selectedEq)"
              @click="$emit('cmd', 'weapon_swap', { slot: 1 })">{{ isIrreversibleSwap(selectedEq) ? '素材化' : '形态' }}</button>
            <button v-if="selectedEq.slot === 'accessory' && selectedEq.kind.startsWith('ss')" type="button" class="field-control"
              :disabled="(self.singCd ?? 0) > 0 || (self.ss ?? 0) < selectedEq.effect" :title="'消耗 ' + selectedEq.effect + ' 歌魂'"
              @click="$emit('cmd', 'sing')">{{ (self.singCd ?? 0) > 0 ? self.singCd?.toFixed(1) + 's' : '歌唱' }}</button>
            <button type="button" class="field-control" :title="'卸下' + selectedEq.name"
              @click="$emit('cmd', 'unequip_slot', { slot: selectedEq.slot })">卸下</button>
          </div>
        </div>
        <template v-if="selectedGauge">
          <div v-if="selectedEq.flags?.length" class="gear-flags">
            <span v-for="fl in formatItemFlags(selectedEq.flags)" :key="fl.code">{{ fl.label }}</span>
          </div>
          <div class="gear-value">
            <span>{{ selectedEq.kind.startsWith('W') ? '攻击' : selectedEq.kind.startsWith('D') ? '防御' : '效果' }} {{ selectedEq.effect }}</span>
            <span>{{ selectedGauge?.label }}</span>
          </div>
        </template>
        <p v-else class="gear-empty-hint">从背包拖入对应的装备即可穿戴。</p>
      </div>
    </section>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, onBeforeUnmount, onMounted } from 'vue';
import { dragState, wearableSlot, startDragWithThreshold, type DragCommitHandler } from '../../game/dragDrop';
import { fieldKeys } from '../../game/fieldKeys';
import { itemIconUrl } from '../../game/assets';
import { formatItemFlags, itemKindLabel, weaponKeyLabel } from '../../game/itemMeta';
import type { ActorView, EquipSlotView } from '../../game/types';

import { equippedGauge } from '../../game/itemGauge';
import EquipmentFigure from './EquipmentFigure.vue';
import FieldIcon from './FieldIcon.vue';

const props = defineProps<{
  onDragCommit: DragCommitHandler;
  self: ActorView;
  isIrreversibleSwap: (item: EquipSlotView) => boolean;
  wepSwapTitle: (item: EquipSlotView) => string;
}>();

const emit = defineEmits<{ (e: 'cmd', type: string, payload?: unknown): void }>();

const slotNames: Record<string, string> = {
  weapon: '主手', offhand: '副手', head: '头部', arm: '腕部', body: '身体', foot: '足部', accessory: '饰品',
};
const bodySlots = ['head', 'body', 'arm', 'accessory', 'foot'];
const handSlots = ['weapon', 'offhand'];
const selectedSlot = ref('');
const equipped = (slot: string) => props.self.equipment?.find(eq => eq.slot === slot);
const slotData = (slot: string) => {
  const eq = equipped(slot);
  return { slot, eq, gauge: eq && equippedGauge(props.self, eq) };
};
const worn = computed(() => bodySlots.map(slotData));
const hands = computed(() => handSlots.map(slotData));
const selectedEq = computed(() => equipped(selectedSlot.value));
const selectedGauge = computed(() => selectedEq.value && equippedGauge(props.self, selectedEq.value));
function inspect(slot: string) { selectedSlot.value = selectedSlot.value === slot ? '' : slot; }
function describe(slot: string, eq?: EquipSlotView) {
  const gauge = eq && equippedGauge(props.self, eq);
  return [slotNames[slot], eq?.name || '空槽', gauge?.label].filter(Boolean).join(' · ');
}
function dropState(slot: string) {
  const { active, source, target } = dragState;
  if (!active || !source || (target.kind === 'gear' ? target.gear : target.kind) !== slot) return '';
  const k = source.item.kind;
  const valid = handSlots.includes(slot) ? k.startsWith('W') || (slot === 'weapon' && k.startsWith('GB')) :
    source.sourceKind === 'bag' && wearableSlot(k) === slot;
  return valid ? 'is-valid' : 'is-invalid';
}
const chart = ref<HTMLDivElement>();
const size = ref({ width:0, height:0 });
const observer = new ResizeObserver(([entry]) => { size.value = entry.contentRect; });
onMounted(() => { if (chart.value) observer.observe(chart.value); });
onBeforeUnmount(() => observer.disconnect());
// Match the figure's 144 × 308 viewBox and xMidYMid meet scaling even when a column gets taller.
const anchors = [
  [72,18,.26,.145], [72,91,.74,.60], [22,126,.26,.5], [81,55,.74,.24], [42,284,.26,.855],
];
const leads = computed(() => {
  const { width:w, height:h } = size.value;
  const scale = Math.min(w*.46/144, h/308);
  return anchors.map(([fx,fy,edge,level],i) => {
    const x = w/2 + (fx-72)*scale, y = h/2 + (fy-154)*scale;
    const sx = w*edge, sy = h*level;
    const path = 'M'+sx+' '+sy+'H'+(sx+(x-sx)*.38)+'L'+(x-(x-sx)*.25)+' '+y+'H'+x;
    return { slot:bodySlots[i], path, x, y };
  });
});
function start(ev: PointerEvent, eq: EquipSlotView) {
  const sourceKind = eq.slot === 'weapon' || eq.slot === 'offhand' ? eq.slot : undefined;
  if (!sourceKind || !eq.name || eq.kind === 'WN') return;
  startDragWithThreshold(ev, { sourceKind, fromSlot: sourceKind === 'weapon' ? 1 : 8, item: eq }, props.onDragCommit);
}
</script>

<style scoped>
.field-gear { display: flex; flex-direction: column; flex: 1; min-height: max-content; gap: var(--terminal-gap); }
.body-chart { flex: 1; min-height: 222px; position: relative; isolation: isolate; background: radial-gradient(ellipse closest-side,#50887c27, transparent 100%); }
.body-chart::before { content: ''; position: absolute; inset: 0; background-image: linear-gradient(#a5e2cf15 1px,transparent 1px),linear-gradient(90deg,#a5e2cf15 1px,transparent 1px); background-size: 1.05rem 1.05rem; background-position: center; mask-image: radial-gradient(ellipse,#000 45%,transparent 85%); }
.scope { position: absolute; width: 56%; aspect-ratio: 1; border: 1px solid #8eccbd33; border-radius: 50%; top: 50%; left: 50%; transform: translate(-50%,-50%); }
.scope::before { content:''; position:absolute; inset: 10%; border: 1px dashed #a6dac633; border-radius: 50%; }
.figure-body { height: 100%; width: 46%; position: absolute; left: 27%; filter: drop-shadow(1px 3px 4px #030f1580); }
.lines { position: absolute; inset: 0; width: 100%; height: 100%; stroke: #f4ce8aa8; stroke-width: 1; }
.lines circle { fill: #ffcf7e; stroke: #3f4034; }
.marked { stroke: #fff5bd; stroke-width: 2; }
.gear-node,.hand-slot {
  border: 1px solid #87aeab60; background: #142a2f88; min-width: 0; touch-action: none; border-radius: 3px;
  color: var(--field-muted); transition: border-color .14s, background-color .14s;
}
.gear-node { position: absolute; width: 26%; height: 29%; display: grid; justify-items: center; grid-template-columns: minmax(0,1fr);
  grid-template-rows: minmax(0,1fr) auto auto; padding: 3px 2px 4px; line-height: 1.15; align-items: center; }
.gear-node:not(.equipped),.hand-slot:not(.equipped) { border-style: dashed; background: #0e202450; }
.gear-node img { height: 100%; max-width: 91%; object-fit: contain; }
.gear-node span,.hand-slot span { font-size: 13px; font-weight: 600; color: var(--field-gold); }
.gear-node small,.hand-slot small { font-size: 12px; max-width: 100%; }
.equipped { color: var(--field-paper); }
.gear-amount { position: absolute; top: 3px; right: 3px; padding: 1px 3px; border-radius: 2px; background: #081417b8; font: 600 12px var(--field-numbers); }
.slot-head { top: 0; left: 0; }.slot-body { top: 45.5%; right: 0; }.slot-arm { top: 35.5%; left: 0; }
.slot-accessory { top: 9.5%; right: 0; }.slot-foot { bottom: 0; left: 0; }
.hand-slots { display: grid; grid-template-columns: repeat(2,minmax(0,1fr)); gap: 7px; }
.hand-slot { display: flex; align-items: center; gap: 5px; padding: 6px; min-height: clamp(52px,7.6vh,82px); text-align: left; }
.hand-slot span { writing-mode: vertical-rl; letter-spacing: 3px; }
.hand-slot img { width: 28%; height: clamp(34px,6vh,60px); object-fit: contain; }
.hand-slot div { min-width: 0; }
.hand-slot strong { display: block; font-size: 13px; }
.hand-slot small { display: block; color: var(--item-accent,var(--field-muted)); font: 12px var(--field-numbers); }
:is(.gear-node,.hand-slot):is(:hover,[aria-pressed=true]) { border-color: var(--field-gold); background-color: #3a392d99; }
.gear-close { position: absolute; top: 6px; right: 4px; color: var(--field-muted); }
.gear-close:hover { color: var(--field-gold); }
.gear-detail { position: relative; min-height: 74px; display: grid; grid-template-columns: 42px minmax(0,1fr); gap: 10px; align-items: center; padding: 7px 25px 7px 7px;
  border: 1px solid #435556; border-radius: 5px; background: #091417b8; }
.gear-detail-icon { display: grid; place-items: center; width: 42px; height: 50px; border: 1px solid #5b6d68; border-radius: 4px; background: #162326; color: var(--field-gold); font-size: 24px; font-weight: 700; }
.gear-detail-icon img { width: 92%; height: 92%; object-fit: contain; }
.gear-detail-copy { min-width: 0; }
.gear-detail-head { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: flex-start; gap: 8px; }
.gear-detail-head > div:first-child { min-width: 0; display: grid; gap: 2px; }
.gear-detail-head small { color: var(--field-muted); font-size: 11px; line-height: 1.25; }
.gear-detail-head strong { overflow: hidden; color: var(--field-paper); font-size: 15px; text-overflow: ellipsis; white-space: nowrap; }
.gear-mismatch { color: #ffb18f !important; }
.gear-actions { display: flex; flex-wrap: wrap; justify-content: flex-end; gap: 4px; }
.gear-actions button { min-width: max-content; height: 25px; font-size: 11px; }
.gear-flags { display: flex; flex-wrap: wrap; gap: 4px; margin-top: 6px; }
.gear-flags span { padding: 1px 5px; color: #9cddd1; background: #142125; border: 1px solid #34494a; font-size: 11px; }
.gear-value { display: flex; flex-wrap: wrap; gap: 4px 14px; margin-top: 7px; color: #ccdad7; font: 12px var(--field-numbers); }
.gear-empty-hint { color: var(--field-muted); font-size: 12px; }
@media (max-width: 1040px), (max-height: 680px) {
  .gear-node small,.hand-slot small { font-size: 11px; }
  .hand-slot { gap: 3px; padding: 3px; min-height: 46px; }
  .hand-slot span,.gear-node span { font-size: 12px; }
}
</style>
