<template>
  <Teleport to="body">
    <div
      v-if="open && item"
      ref="menuEl"
      data-ui-panel="true"
      role="group"
      aria-label="背包物品操作"
      class="bag-context fixed z-50 min-w-[184px] rounded-xs border border-teal-400/50 bg-[#0b1019]/98 shadow-[0_12px_32px_rgba(0,0,0,0.75)] p-1.5 text-xs text-slate-200 select-none"
      :style="menuStyle"
      @click.stop
      @contextmenu.prevent
    >
      <div class="px-1.5 py-1 border-b border-slate-800/90 mb-1">
        <div class="font-bold text-slate-100 truncate">{{ item.name }}</div>
        <div class="text-[10.5px] font-mono text-slate-400">
          槽 [{{ item.slot }}] · 剩余 ×{{ item.stack }}
        </div>
      </div>

      <button
        type="button"
        class="w-full text-left px-2 py-1 rounded-xs hover:bg-teal-950/70 hover:text-teal-200 cursor-pointer flex items-center justify-between"
        @click="chooseQty(1)"
      >
        <span>单次使用</span>
        <span class="font-mono text-slate-400">×1</span>
      </button>

      <template v-if="policy.eligible && policy.maxQty > 1">
        <div class="mt-1 pt-1 border-t border-slate-800/80 space-y-1">
          <div class="px-1.5 flex items-center gap-1">
            <span class="text-[10.5px] text-slate-400 shrink-0">批量</span>
            <input
              v-model="customQtyRaw"
              type="number"
              min="1"
              :max="policy.maxQty"
              step="1"
              inputmode="numeric"
              class="w-14 bg-[#070a10] border border-slate-700 focus:border-teal-400 px-1 py-0.5 text-[11px] font-mono text-center text-slate-100 outline-none rounded-xs"
              @keydown.enter.prevent="chooseCustom"
            />
            <button
              type="button"
              class="flex-1 px-1.5 py-0.5 rounded-xs border border-teal-500/50 bg-teal-950/50 hover:bg-teal-900/65 text-teal-200 font-bold cursor-pointer"
              @click="chooseCustom"
            >执行</button>
          </div>
          <button
            type="button"
            class="w-full text-left px-2 py-1 rounded-xs hover:bg-amber-950/60 hover:text-amber-200 cursor-pointer flex items-center justify-between"
            @click="chooseQty(policy.maxQty)"
          >
            <span>全部使用</span>
            <span class="font-mono text-amber-300">×{{ policy.maxQty }}</span>
          </button>
          <div
            v-if="policy.risky"
            class="px-1.5 py-0.5 text-[10px] leading-snug text-amber-300/90 bg-amber-950/30 border border-amber-500/30 rounded-xs"
          >
            强化失败或碎裂时自动中止后续消耗。
          </div>
        </div>
      </template>

      <div class="mt-1 pt-1 border-t border-slate-800/80 flex gap-1">
        <button
          type="button"
          class="flex-1 px-2 py-0.5 rounded-xs border border-slate-700/80 hover:border-rose-400/70 hover:text-rose-300 text-slate-400 text-[10.5px] cursor-pointer"
          @click="$emit('drop', item.slot); $emit('close')"
        >丢弃</button>
        <button
          type="button"
          class="px-2 py-0.5 rounded-xs border border-slate-700/80 hover:border-slate-500 text-slate-400 text-[10.5px] cursor-pointer"
          @click="$emit('close')"
        >取消</button>
      </div>
    </div>
  </Teleport>
</template>

<script lang="ts">
import type { BagItemView } from '../game/types';

export interface ClientBatchUsePolicy {
  eligible: boolean;
  maxQty: number;
  risky: boolean;
}

const MAX_BATCH_USE_QTY = 99;

export function getBatchUsePolicy(item?: Pick<BagItemView, 'behaviorId' | 'stack'> | null): ClientBatchUsePolicy {
  if (!item || !(item.stack > 0)) {
    return { eligible: false, maxQty: 0, risky: false };
  }
  const maxQty = Math.min(MAX_BATCH_USE_QTY, item.stack);
  switch (item.behaviorId) {
    case 'mod_whetstone':
    case 'mod_whetstone_dark':
    case 'mod_whetstone_silence':
    case 'mod_nail':
      return { eligible: true, maxQty, risky: true };
    case 'mod_needle':
    case 'mod_button':
      return { eligible: true, maxQty, risky: false };
    default:
      return { eligible: false, maxQty: 1, risky: false };
  }
}
</script>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';

const props = defineProps<{
  open: boolean;
  x: number;
  y: number;
  item: BagItemView | null;
}>();

const emit = defineEmits<{
  (e: 'close'): void;
  (e: 'use-batch', slot: number, quantity: number): void;
  (e: 'drop', slot: number): void;
}>();

const menuEl = ref<HTMLElement | null>(null);
const customQtyRaw = ref('5');

const policy = computed(() => getBatchUsePolicy(props.item));

watch(
  () => [props.open, props.item?.slot, props.item?.stack] as const,
  ([open]) => {
    if (open && policy.value.maxQty > 1) {
      customQtyRaw.value = String(Math.min(5, policy.value.maxQty));
    }
  },
);

const menuStyle = computed(() => {
  const vw = typeof window !== 'undefined' ? window.innerWidth : 1280;
  const vh = typeof window !== 'undefined' ? window.innerHeight : 720;
  const left = Math.max(8, Math.min(props.x, vw - 208));
  const top = Math.max(8, Math.min(props.y, vh - 220));
  return { left: `${left}px`, top: `${top}px` };
});

function chooseQty(qty: number): void {
  if (!props.item) return;
  const clamped = Math.max(1, Math.min(Math.max(1, policy.value.maxQty), Math.floor(qty)));
  emit('use-batch', props.item.slot, clamped);
  emit('close');
}

function chooseCustom(): void {
  const parsed = Number.parseInt(customQtyRaw.value, 10);
  if (!Number.isFinite(parsed) || parsed < 1) {
    chooseQty(1);
    return;
  }
  chooseQty(parsed);
}

function onGlobalPointerDown(ev: PointerEvent): void {
  if (!props.open) return;
  if (menuEl.value && menuEl.value.contains(ev.target as Node)) return;
  emit('close');
}

function onKeyDown(ev: KeyboardEvent): void {
  if (props.open && ev.key === 'Escape' && !ev.isComposing) {
    ev.preventDefault();
    ev.stopPropagation();
    emit('close');
  }
}

onMounted(() => {
  window.addEventListener('pointerdown', onGlobalPointerDown, true);
  window.addEventListener('keydown', onKeyDown, true);
});

onBeforeUnmount(() => {
  window.removeEventListener('pointerdown', onGlobalPointerDown, true);
  window.removeEventListener('keydown', onKeyDown, true);
});
</script>
