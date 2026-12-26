<template>
  <div class="field-weapons" aria-label="主副武器">
    <div data-drop-zone="weapon" class="field-weapon main-hand" :class="[weaponSlotDropClass, { 'item-gauge': canDragPrimaryWeapon }]"
      :style="canDragPrimaryWeapon ? weaponRatio.style : undefined"
      :title="weaponTooltip" @pointerdown="onWeaponRowPointerDown">
      <img :src="itemIconUrl({ kind: s.weaponKey, weaponClass: s.weaponClass, name: s.weaponName })" alt="" draggable="false" />
      <div class="min-w-0 flex-1">
        <div class="field-line">
          <strong class="truncate">{{ s.weaponName || '空手' }}</strong>
          <span v-if="s.clubId && !s.weaponMatched" class="field-mismatch" :title="`需${weaponKeyLabel(s.clubWeaponKey)}`">非本系</span>
        </div>
        <div class="field-line field-weapon-info">
          <span v-if="isGunEquipped">弹药</span>
          <span v-else>攻击 {{ s.weaponEffect ?? 0 }}</span>
          <b v-if="isGunEquipped" :class="{ 'field-mismatch': s.gunButtReady || s.magAmmo <= 0 }">
            {{ ammoLabel }}
          </b>
          <span v-else>耐 {{ weaponRatio.curLabel }}</span>
        </div>
      </div>
      <button v-if="isGunEquipped && !s.unreloadable" class="field-control" :title="'换弹 [' + fieldKeys.R + ']'"
        :disabled="s.reloadLeft > 0 || s.magAmmo >= s.magMax"
        @click.stop="$emit('cmd', $event, 'reload')">{{ fieldKeys.R }}</button>
      <button v-if="canDragPrimaryWeapon" class="field-unload" title="卸下主武器"
        @click.stop="$emit('cmd', $event, 'unequip_slot', { slot: 'weapon' })">卸</button>
    </div>

    <div data-drop-zone="offhand" class="field-weapon off-hand" :class="[offhandSlotDropClass, { 'item-gauge': hasOffhandWeapon }]"
      :style="offhandGauge?.style"
      :title="offhandTooltip" @pointerdown="onOffhandRowPointerDown">
      <button class="field-control" :title="'切换主副武器 [' + fieldKeys.Q + ']'" :disabled="!hasOffhandWeapon"
        @click.stop="$emit('cmd', $event, 'swap_offhand')">{{ fieldKeys.Q }}</button>
      <template v-if="hasOffhandWeapon">
        <img :src="itemIconUrl({ kind: s.offhandKey, weaponClass: s.offhandClass, name: s.offhandName })" alt="" draggable="false" />
        <span class="truncate flex-1">{{ s.offhandName }}</span>
        <span class="field-side-value">{{ offhandGauge?.label }}</span>
        <button class="field-unload" title="卸下副武器"
          @click.stop="$emit('cmd', $event, 'unequip_slot', { slot: 'offhand' })">卸</button>
      </template>
      <span v-else class="field-note">拖入副手武器</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { fieldKeys } from '../../game/fieldKeys';
import { computed } from 'vue';
import { itemIconUrl } from '../../game/assets';
import { dragState, startDragWithThreshold, type DragItemPreview, type DragSource, type DropTarget } from '../../game/dragDrop';
import { formatItemFlags, itemKindLabel, weaponKeyLabel } from '../../game/itemMeta';
import { itemGauge, primaryGauge } from '../../game/itemGauge';
import type { WorldSnapshot } from '../../game/types';

const props = defineProps<{
  snap: WorldSnapshot;
  onDragCommit: (src: DragSource, target: DropTarget) => void;
}>();

defineEmits<{ (e: 'cmd', ev: Event, type: string, payload?: unknown): void }>();

const s = computed(() => props.snap.self);
const ammoLabel = computed(() => {
  const self = s.value;
  if (self.reloadLeft > 0) return `换弹 ${self.reloadLeft.toFixed(1)}s`;
  if (self.gunButtReady || self.magAmmo <= 0) return '空仓';
  return self.unreloadable ? `弹 ${self.magAmmo}` : `${self.magAmmo}/${self.magMax}`;
});
const hasOffhandWeapon = computed(() => Boolean(s.value.offhandName && s.value.offhandKey && s.value.offhandKey !== 'WN'));
const canDragPrimaryWeapon = computed(() => Boolean(s.value.weaponKey && s.value.weaponKey !== 'WN' && s.value.weaponName));
const weaponRatio = computed(() => primaryGauge(s.value));
const isGunEquipped = computed(() => weaponRatio.value.metric === '弹药');
const offhandGauge = computed(() => hasOffhandWeapon.value ? itemGauge({
  kind: s.value.offhandKey!, stack: s.value.offhandStack ?? -1, maxStack: s.value.offhandMaxStack,
}) : undefined);

const weaponTooltip = computed(() => {
  const s = props.snap.self;
  const r = weaponRatio.value;
  const kindStr = itemKindLabel(s.weaponKey, 'weapon');
  const durPart = r.label;
  const flags = formatItemFlags(s.weaponFlags).map((f) => f.label).join(' ');
  const dragHint = canDragPrimaryWeapon.value ? '（可拖到空槽卸下 / 拖到武器槽互换 / 拖到地图或下方丢弃）' : '（空手状态，可将武器拖入装备）';
  return `[${kindStr}] ${s.weaponName} · 效${s.weaponEffect ?? 0} · ${durPart}${flags ? ` · ${flags}` : ''}${dragHint}`;
});

const offhandTooltip = computed(() => {
  if (!hasOffhandWeapon.value) return '副手武器槽（拖入武器后按 ' + fieldKeys.value.Q + ' 切换主副武器）';
  const s = props.snap.self;
  const kindStr = itemKindLabel(s.offhandKey || 'WN', 'weapon');
  const flags = formatItemFlags(s.offhandFlags).map((f) => f.label).join(' ');
  return `[副手·${kindStr}] ${s.offhandName} · 攻击 ${s.offhandEffect ?? 0} · ${offhandGauge.value?.label}${flags ? ` · ${flags}` : ''}（按 ${fieldKeys.value.Q} 切换主副）`;
});

const offhandSlotDropClass = computed(() => {
  if (!dragState.active || dragState.target.kind !== 'offhand' || dragState.source?.sourceKind === 'offhand') return '';
  return dragState.source?.item.kind.startsWith('W') ? 'is-valid' : 'is-invalid';
});

const weaponSlotDropClass = computed(() => {
  if (!dragState.active || dragState.target.kind !== 'weapon' || dragState.source?.sourceKind === 'weapon') return '';
  const src = dragState.source?.item;
  const self = s.value;
  const isMatchingAmmo = src?.kind.startsWith('GB') && isGunEquipped.value && !self.unreloadable &&
    (!self.requiredAmmoKind || src.kind === self.requiredAmmoKind) && (self.magMax <= 0 || self.magAmmo < self.magMax);
  return src?.kind.startsWith('W') || isMatchingAmmo ? 'is-valid' : 'is-invalid';
});

function weaponPreview(slot: 'weapon' | 'offhand'): DragItemPreview {
  const self = s.value;
  const eq = self.equipment?.find((e) => e.slot === slot);
  if (eq?.name) return { ...eq, isEquipment: true };
  return slot === 'weapon'
    ? { name: self.weaponName, kind: self.weaponKey, effect: self.weaponEffect ?? 0, stack: self.weaponStack ?? -1, flags: self.weaponFlags, isEquipment: true }
    : { name: self.offhandName || '', kind: self.offhandKey || 'WN', effect: self.offhandEffect ?? 0, stack: self.offhandStack ?? -1, flags: self.offhandFlags, isEquipment: true };
}

function onWeaponRowPointerDown(ev: PointerEvent): void {
  if (!canDragPrimaryWeapon.value) return;
  startDragWithThreshold(ev, { sourceKind: 'weapon', fromSlot: 1, item: weaponPreview('weapon') }, props.onDragCommit);
}

function onOffhandRowPointerDown(ev: PointerEvent): void {
  if (!hasOffhandWeapon.value) return;
  startDragWithThreshold(ev, { sourceKind: 'offhand', fromSlot: 8, item: weaponPreview('offhand') }, props.onDragCommit);
}
</script>
