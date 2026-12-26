<template>
  <div :class="{ 'item-gauge': gauge }" :style="gauge?.style" :data-category="gauge?.category"
    @pointerenter="schedule" @pointerleave="hide" @pointerdown="hide" @pointercancel="hide" @wheel="hide">
    <slot />
    <Teleport v-if="visible && item && gauge && !inactive && !dragState.active" to=".neo-arena-shell">
      <section role="tooltip" class="field-inspect" :style="{ '--anchor': anchor + 'px', '--side': side + 'px' }">
        <header>
          <img :src="itemIconUrl(item)" alt="" draggable="false" />
          <div>
            <strong>{{ item.name }}</strong>
            <div>{{ itemKindLabel(item.kind) }}</div>
          </div>
        </header>
        <div class="values">
          <span>效果 <b>{{ item.effect }}</b></span>
          <span>{{ gauge.metric }} <b>{{ gauge.amount }}</b></span>
        </div>
        <div v-if="flags.length" class="traits">
          <span v-for="flag in flags" :key="flag.code">{{ flag.label }}</span>
        </div>
        <div v-if="compared" class="compare">
          <span class="truncate">对比 {{ compared.name }}</span>
          <strong :class="{ negative: difference < 0 }">效果 {{ difference > 0 ? '+' : '' }}{{ difference }}</strong>
        </div>
        <footer v-if="nearby">单击拾取 · 拖入指定槽位</footer>
        <footer v-else>单击{{ action }} · 右键更多 · 拖动换位</footer>
      </section>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue';
import { itemIconUrl } from '../../game/assets';
import { dragState } from '../../game/dragDrop';
import { formatItemFlags, itemKindLabel } from '../../game/itemMeta';
import { itemGauge } from '../../game/itemGauge';
import type { BagItemView, EquipSlotView, GroundItemView } from '../../game/types';

const props = defineProps<{
  item?: BagItemView | GroundItemView;
  equipment?: EquipSlotView[];
  nearby?: boolean;
  inactive?: boolean;
}>();

const visible = ref(false);
const anchor = ref(0);
const side = ref(0);
let timer: number | undefined;
function hide(): void {
  window.clearTimeout(timer);
  visible.value = false;
}
function schedule(ev: PointerEvent): void {
  hide();
  if (!props.item || props.inactive || ev.buttons || ev.pointerType === 'touch' || dragState.active) return;
  const target = ev.currentTarget as HTMLElement;
  timer = window.setTimeout(() => {
    if (!target.matches(':hover') || dragState.active) return;
    const rect = target.getBoundingClientRect();
    side.value = rect.right + 266 < window.innerWidth ? rect.right + 9 : Math.max(4, rect.left - 259);
    anchor.value = rect.top + rect.height / 2;
    visible.value = true;
  }, 180);
}
onBeforeUnmount(hide);

const flags = computed(() => formatItemFlags(props.item?.flags));
const gauge = computed(() => props.item && itemGauge(props.item));
const action = computed(() => {
  const item = props.item;
  if (item && 'needsTarget' in item && item.needsTarget) return '选择目标';
  return item && 'isEquipment' in item && item.isEquipment ? '装备' : '使用';
});

// Only compare like-for-like base effects. Affixes and proficiencies are separate.
const compared = computed(() => {
  const kind = props.item?.kind;
  if (!kind || !/^(W|D)/.test(kind)) return;
  return props.equipment?.find((eq) => eq.name && eq.slot !== 'offhand' && eq.kind === kind);
});
const difference = computed(() => (props.item?.effect ?? 0) - (compared.value?.effect ?? 0));
</script>

<style scoped>
.field-inspect {
  pointer-events: none;
  position: fixed;
  z-index: 41;
  left: var(--side);
  top: clamp(130px, var(--anchor), calc(100vh - 136px));
  transform: translateY(-50%);
  width: min(250px, 27vw);
  padding: 10px 12px;
  display: grid;
  gap: 7px;
  font-size: 13px;
  color: #c6d1d1;
  border: 1px solid #a38b5f;
  border-radius: 4px;
  background: linear-gradient(115deg, #262e2c, #121d20 71%);
  box-shadow: 0 6px 16px #0009, inset 3px 0 #caa46a;
  overflow-wrap: anywhere;
}
header, .values, .traits, .compare { display: flex; align-items: center; gap: 8px; }
header img { flex: none; width: 42px; height: 42px; object-fit: contain; }
header strong { font-size: 16px; color: var(--field-paper); }
.values, .compare { justify-content: space-between; }
.values b { font: 600 15px var(--field-numbers); color: var(--field-gold); }
.traits { flex-wrap: wrap; gap: 3px; }
.traits span { padding: 1px 4px; background: #0e181a; color: #b6cecd; }
.compare strong { flex: none; color: var(--field-signal); }
.compare .negative { color: var(--field-danger); }
footer { border-top: 1px solid #515349; padding-top: 6px; font-size: 12px; color: #c5cbc6; }
</style>
