<template>
  <section class="shrink-0 border-b border-slate-800/80 flex flex-col bg-[#070a0f]">
    <div
      class="neo-dock-hdr px-2 flex items-center justify-between shrink-0"
      title="背景条长度=当前耐久/上限(枪械=弹药/弹匣上限) · 淡红:武器 | 绿:补给 | 蓝:电子 | 黄:药剂/特殊 | 橙:弹药/陷阱 | 靛:防具 | 紫:饰品"
    >
      <span class="text-slate-300">随身包裹 1~7</span>
      <span class="font-mono neo-tabular text-[10px] text-slate-500">{{ usedCount }}/6</span>
    </div>

    <div class="p-1.5 space-y-1">
      <!-- [1] Equipped Primary Weapon Row (Full-Row Durability / Magazine Fill Bar) -->
      <div
        data-drop-zone="weapon"
        class="neo-item-bar-row rounded-xs border h-[30px] flex items-stretch text-xs"
        :class="weaponSlotDropClass"
        :style="weaponRowStyle"
        :title="weaponTooltip"
        @pointerdown="onWeaponRowPointerDown($event)"
      >
        <!-- Durability / Magazine Fill Layer -->
        <div
          class="absolute inset-y-0 left-0 pointer-events-none transition-[width] duration-150"
          :style="weaponFillStyle"
        ></div>

        <div
          v-if="canDragPrimaryWeapon"
          class="relative z-10 w-5 flex items-center justify-center border-r border-black/35 bg-black/30 text-slate-400 hover:text-white cursor-grab active:cursor-grabbing select-none shrink-0 text-[10px]"
          title="按住拖动到空槽卸下 / 拖到武器槽替换 / 拖到地图或下方丢弃"
          @pointerdown="onWeaponHandlePointerDown($event)"
        >⋮⋮</div>
        <div
          v-else
          class="relative z-10 w-5 flex items-center justify-center border-r border-black/30 bg-black/25 text-slate-600 select-none shrink-0 text-[10px]"
        >·</div>

        <div class="relative z-10 flex-1 min-w-0 px-1.5 flex items-center justify-between gap-1">
          <div class="flex items-center gap-1 min-w-0 flex-1">
            <span
              class="px-1 py-0 text-[10px] font-mono bg-black/55 border rounded-xs font-bold shrink-0"
              :style="{ color: weaponTheme.accentColor, borderColor: weaponTheme.borderColor }"
            >1</span>
            <img
              :src="itemIconUrl({ kind: snap.self.weaponKey, weaponClass: snap.self.weaponClass, name: snap.self.weaponName })"
              alt=""
              draggable="false"
              class="w-[18px] h-[18px] object-contain shrink-0 drop-shadow-[0_1px_2px_rgba(0,0,0,0.9)] pointer-events-none"
            />
            <span class="font-semibold text-slate-100 truncate text-[12px]">{{ snap.self.weaponName }}</span>
          </div>
          <div class="flex items-center gap-1 shrink-0 font-mono neo-tabular text-[10px]">
            <span v-if="isGunEquipped" class="font-semibold" :class="snap.self.gunButtReady ? 'text-orange-300' : 'text-rose-100'">
              {{ snap.self.magAmmo }}/{{ weaponRatio.maxLabel }}
            </span>
            <span v-else class="text-slate-200/90">
              {{ snap.self.weaponEffect ?? 0 }}/{{ formatDurability(snap.self.weaponStack ?? -1, snap.self.weaponKey) }}
            </span>
            <button
              v-if="canDragPrimaryWeapon"
              type="button"
              class="px-0.5 text-[10px] text-slate-300/80 hover:text-amber-200 cursor-pointer"
              title="卸下主武器"
              @pointerdown.stop
              @click.stop="$emit('cmd', $event, 'unequip_slot', { slot: 'weapon' })"
            >卸</button>
          </div>
        </div>
      </div>

      <!-- [2..7] Fixed 6 Bag Rows (Full-Row Category-Colored Durability Fill Bars) -->
      <div
        v-for="slotNum in [2, 3, 4, 5, 6, 7]"
        :key="'nlb-' + slotNum"
        data-drop-zone="bag"
        :data-slot="slotNum"
        class="neo-item-bar-row rounded-xs border flex items-stretch h-[28px] text-xs"
        :class="bagRowClass(slotNum)"
        :style="bagRowStyle(slotNum)"
        :title="bagTooltip(slotNum)"
        @pointerdown="onRowPointerDown($event, slotNum)"
      >
        <template v-if="bagItemAt(slotNum)">
          <!-- Full-row Durability / Magazine Background Bar -->
          <div
            class="absolute inset-y-0 left-0 pointer-events-none transition-[width] duration-150"
            :style="bagFillStyle(bagItemAt(slotNum)!)"
          ></div>

          <div
            class="relative z-10 w-5 flex items-center justify-center border-r border-black/35 bg-black/30 text-slate-400 hover:text-white cursor-grab active:cursor-grabbing select-none shrink-0 text-[10px]"
            title="按住拖动换位 / 合并 / 拖到地图或下方丢弃"
            @pointerdown="onHandlePointerDown($event, slotNum)"
          >⋮⋮</div>
          <div class="relative z-10 flex-1 min-w-0 px-1.5 flex items-center justify-between gap-1 cursor-pointer">
            <div class="flex items-center gap-1 min-w-0">
              <span
                class="font-mono text-[10px] font-bold shrink-0"
                :style="{ color: itemCategoryTheme(bagItemAt(slotNum)!.kind).accentColor }"
              >{{ slotNum }}</span>
              <img
                :src="itemIconUrl(bagItemAt(slotNum)!)"
                alt=""
                draggable="false"
                class="w-[17px] h-[17px] object-contain shrink-0 drop-shadow-[0_1px_2px_rgba(0,0,0,0.9)] pointer-events-none"
              />
              <span class="font-medium text-slate-100 truncate text-[12px]">
                {{ bagItemAt(slotNum)!.name }}
              </span>
            </div>
            <div class="flex items-center gap-1 shrink-0 font-mono neo-tabular text-[10px]">
              <span class="text-slate-200/95">
                {{ bagCompactMetric(bagItemAt(slotNum)!) }}
              </span>
              <button
                type="button"
                class="px-0.5 text-slate-400/85 hover:text-rose-300 cursor-pointer"
                title="丢弃到地面"
                @pointerdown.stop
                @click.stop="$emit('cmd', $event, 'drop_slot', { slot: slotNum })"
              >×</button>
            </div>
          </div>
        </template>
        <template v-else>
          <div class="w-5 flex items-center justify-center border-r border-slate-800/40 bg-[#05070c] text-slate-700 select-none text-[10px]">·</div>
          <div class="flex-1 px-1.5 flex items-center text-[11px] text-slate-600 font-mono">
            [{{ slotNum }}]
          </div>
        </template>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, type CSSProperties } from 'vue';
import { itemIconUrl } from '../../game/assets';
import {
  canMergeItemsPreview,
  dragState,
  startDragImmediate,
  startDragWithThreshold,
  type DragItemPreview,
  type DragSource,
  type DropTarget,
} from '../../game/dragDrop';
import {
  computeDurabilityRatio,
  formatDurability,
  formatItemFlags,
  itemCategoryTheme,
  itemKindLabel,
} from '../../game/itemMeta';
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

const isGunEquipped = computed(() => {
  const wk = props.snap.self.weaponKey || '';
  return wk.startsWith('WG') || wk.startsWith('WJ');
});

const canDragPrimaryWeapon = computed(() => {
  const wk = props.snap.self.weaponKey || '';
  return Boolean(wk && wk !== 'WN' && equippedWeaponView.value);
});

const weaponTheme = computed(() => itemCategoryTheme(props.snap.self.weaponKey || 'WN'));

const weaponRatio = computed(() => {
  const s = props.snap.self;
  if (isGunEquipped.value) {
    const den = s.magMax > 0 ? s.magMax : (s.weaponMaxStack ?? s.weaponStack ?? 1);
    return computeDurabilityRatio(s.magAmmo, den, s.weaponKey);
  }
  return computeDurabilityRatio(s.weaponStack ?? -1, s.weaponMaxStack, s.weaponKey);
});

const isWeaponDragTarget = computed(() =>
  dragState.active &&
  dragState.target.kind === 'weapon' &&
  Boolean(dragState.source) &&
  dragState.source?.sourceKind !== 'weapon',
);

const weaponRowStyle = computed<CSSProperties>(() => {
  if (isWeaponDragTarget.value) return {};
  return {
    backgroundColor: weaponTheme.value.trackBg,
    borderColor: weaponTheme.value.borderColor,
  };
});

const weaponFillStyle = computed<CSSProperties>(() => {
  const r = weaponRatio.value;
  if (r.pct <= 0) return { width: '0%' };
  return {
    width: `${r.pct}%`,
    background: weaponTheme.value.fillBg,
    borderRight: r.pct > 0 && r.pct < 100 ? `1px solid ${weaponTheme.value.edgeColor}` : undefined,
  };
});

const weaponTooltip = computed(() => {
  const s = props.snap.self;
  const r = weaponRatio.value;
  const kindStr = itemKindLabel(s.weaponKey, 'weapon');
  const durPart = isGunEquipped.value
    ? `弹药 ${r.curLabel}/${r.maxLabel}`
    : r.isInfinite
      ? '耐久 ∞'
      : `耐久 ${r.curLabel}/${r.maxLabel}`;
  const flags = formatItemFlags(s.weaponFlags).map((f) => f.label).join(' ');
  const dragHint = canDragPrimaryWeapon.value ? '（可拖到空槽卸下 / 拖到武器槽互换 / 拖到地图或下方丢弃）' : '（空手状态，可将武器拖入装备）';
  return `[${kindStr}] ${s.weaponName} · 效${s.weaponEffect ?? 0} · ${durPart}${flags ? ` · ${flags}` : ''}${dragHint}`;
});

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
    if (src.sourceKind === 'weapon') return '';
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
    }
    return valid
      ? '!border-[#98fb98] !bg-[#1a3525] ring-1 ring-[#98fb98]'
      : '!border-rose-500 !bg-[#2a1216] ring-1 ring-rose-500';
  }
  return '';
});

function isBagDragTarget(slotNum: number): boolean {
  return dragState.active && dragState.target.kind === 'bag' && dragState.target.slot === slotNum;
}

function bagRowClass(slotNum: number): string {
  if (isBagDragTarget(slotNum)) {
    const dst = bagItemAt(slotNum);
    if (!dst) {
      return '!border-[#98fb98] !bg-[#163022] ring-1 ring-[#98fb98]';
    }
    if (dragState.source?.sourceKind === 'weapon') {
      if (dst.kind.startsWith('W')) {
        return canMergeItemsPreview(dst, dragState.source.item, false).canMerge
          ? '!border-[#98fb98] !bg-[#153122] ring-1 ring-[#98fb98]'
          : '!border-cyan-400 !bg-[#10232e] ring-1 ring-cyan-400';
      }
      return '!border-rose-500 !bg-[#2a1216] ring-1 ring-rose-500';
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
  if (!it) return 'border-slate-800/60 bg-[#05080d]';
  return '';
}

function bagRowStyle(slotNum: number): CSSProperties {
  if (isBagDragTarget(slotNum)) return {};
  const it = bagItemAt(slotNum);
  if (!it) return {};
  const theme = itemCategoryTheme(it.kind);
  return {
    backgroundColor: theme.trackBg,
    borderColor: theme.borderColor,
  };
}

function bagFillStyle(it: BagItemView): CSSProperties {
  const theme = itemCategoryTheme(it.kind);
  const r = computeDurabilityRatio(it.stack, it.maxStack, it.kind);
  if (r.pct <= 0) return { width: '0%' };
  return {
    width: `${r.pct}%`,
    background: theme.fillBg,
    borderRight: r.pct > 0 && r.pct < 100 ? `1px solid ${theme.edgeColor}` : undefined,
  };
}

function bagCompactMetric(it: BagItemView): string {
  if (it.isAmmo) {
    return `×${formatDurability(it.stack)}`;
  }
  const k = it.kind || '';
  if (k.startsWith('WG') || k.startsWith('WJ')) {
    const r = computeDurabilityRatio(it.stack, it.maxStack, it.kind);
    return `${r.curLabel}/${r.maxLabel}`;
  }
  return `${it.effect}/${formatDurability(it.stack, it.kind)}`;
}

function bagTooltip(slotNum: number): string | undefined {
  const it = bagItemAt(slotNum);
  if (!it) return `[${slotNum}] 空位（可将附近掉落拖入此处）`;
  const r = computeDurabilityRatio(it.stack, it.maxStack, it.kind);
  const kindStr = itemKindLabel(it.kind);
  const isGun = it.kind.startsWith('WG') || it.kind.startsWith('WJ');
  const durStr = isGun
    ? `弹药 ${r.curLabel}/${r.maxLabel}`
    : r.isInfinite
      ? '耐久 ∞'
      : `耐久 ${r.curLabel}/${r.maxLabel}`;
  const flags = formatItemFlags(it.flags).map((f) => f.label).join(' ');
  const actionHint = it.isEquipment ? '点击直接装备/替换 · 拖拽可换位或丢弃' : '点击使用 · 拖拽可合并/换位或丢弃';
  return `[${kindStr}] ${it.name} · 效${it.effect} · ${durStr}${flags ? ` · ${flags}` : ''}（${actionHint}）`;
}

function onWeaponHandlePointerDown(ev: PointerEvent): void {
  if (!canDragPrimaryWeapon.value || !equippedWeaponView.value) return;
  startDragImmediate(ev, { sourceKind: 'weapon', fromSlot: 1, item: { ...equippedWeaponView.value } }, props.onDragCommit);
}

function onWeaponRowPointerDown(ev: PointerEvent): void {
  if (!canDragPrimaryWeapon.value || !equippedWeaponView.value) return;
  startDragWithThreshold(
    ev,
    { sourceKind: 'weapon', fromSlot: 1, item: { ...equippedWeaponView.value } },
    props.onDragCommit,
  );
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
