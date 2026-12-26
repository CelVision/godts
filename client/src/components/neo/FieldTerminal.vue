<template>
  <section class="field-terminal" data-ui-panel="true" aria-label="战术整备" role="dialog" aria-modal="false">
    <aside class="terminal-panel terminal-left" aria-label="整备与背包">
      <header class="terminal-title">
        <FieldIcon name="mark" :size="34" /><h2>战术整备</h2><i></i>
        <button class="terminal-close" @click="emit('close')"><kbd>Tab</kbd> 收起</button>
      </header>
      <FieldInventory :snap="snap" :on-drag-commit="inventoryDrop"
        :mix-slots="profileOpen ? undefined : menu?.mixSlots" :swap-title="menu?.wepSwapTitle" :irreversible="menu?.isIrreversibleSwap"
        @cmd="(t, p) => emit('cmd', t, p)" @use-slot="emit('use-slot', $event)" />
    </aside>
    <aside class="terminal-panel terminal-right" aria-label="人物与战况">
      <section class="terminal-profile" :class="{ critical: s.hp <= s.maxHp * 0.25 }">
        <button @click="showProfile" class="field-photo" title="查看人物资料" :aria-expanded="profileOpen">
          <img :src="'/img/' + s.avatar" alt="" draggable="false" /><span>Lv.{{ s.level }}</span>
        </button>
        <div class="terminal-vitals">
          <div class="terminal-name">
            <strong class="truncate">{{ s.name }}</strong>
            <span v-if="hit" class="term-running" aria-live="polite">受到攻击</span>
            <button v-else class="truncate" @click="change('skills')">{{ s.clubName || '选择社团' }}</button>
          </div>
          <div v-for="stat in stats" :key="stat.icon" class="term-meter" :class="'term-' + stat.icon">
            <FieldIcon :name="stat.icon" :size="17" /><span>{{ stat.name }}</span>
            <i><b :style="{ width: Math.min(100, Math.max(0, stat.amount / Math.max(1, stat.max) * 100)) + '%' }"></b></i>
            <strong>{{ stat.amount }} <small>/ {{ stat.max }}</small></strong>
          </div>
        </div>
      </section>
      <div class="terminal-resources">
        <span><FieldIcon name="rage" />怒气 <b>{{ s.rage ?? 0 }}</b></span>
        <span><FieldIcon name="ss" />歌魂 <b>{{ s.ss ?? 0 }}</b></span>
        <span><FieldIcon name="skull" />击杀 <b>{{ s.kills ?? 0 }}</b></span>
        <span><FieldIcon name="cash" /><b>{{ (s.money ?? 0).toLocaleString() }}</b></span>
      </div>
      <nav aria-label="战术功能">
        <button v-for="t in tabs" :key="t.id" type="button" :aria-pressed="!profileOpen && t.id === activeTab" @click="change(t.id)">
          <FieldIcon :name="t.icon" :size="22" />{{ t.label }}
          <sup v-if="t.id === 'skills' && s.skillPoints">+{{ s.skillPoints }}</sup>
          <sup v-else-if="t.id === 'skills' && !s.clubId">选</sup>
          <sup v-else-if="t.id === 'shop' && s.inShopMap">●</sup>
        </button>
      </nav>
      <div class="terminal-content">
        <div v-if="profileOpen" class="kit-profile">
          <button class="profile-close" aria-label="关闭资料" @click="profileOpen = false"><FieldIcon name="cross" /></button>
          <FieldProfile :snap="snap" @cmd="t => emit('cmd', t)" />
        </div>
        <RightMenu v-show="!profileOpen" ref="menu" mode="docked" :open="true" :snap="snap" :clubs="clubs" :active-tab="activeTab"
          :on-drag-commit="onDragCommit" @cmd="(t, p) => emit('cmd', t, p)" @use-slot="emit('use-slot', $event)"
          @update:active-tab="change" @open-teleport-modal="emit('map')" @close="emit('close')" />
      </div>
      <button class="terminal-location" @click="change('teleport')" title="区域传送 · M 打开大图">
        <span>
          <b><FieldIcon name="point" :size="17" />{{ snap.mapName }} <em>{{ region?.gridCoord }}</em></b>
          <small>{{ snap.weatherName }} · 存活 {{ snap.alivePlayers ?? 0 }} 人 · 区域 NPC {{ region?.npcCount ?? '—' }}</small>
        </span>
        <FieldClock :snap="snap" brief />
      </button>
    </aside>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import type { ClubInfoSummary, WorldSnapshot } from '../../game/types';
import { wearableSlot, type DragCommitHandler } from '../../game/dragDrop';
import { useFieldLayout } from '../../game/fieldLayout';
import { useFieldLoot } from '../../game/fieldLoot';
import RightMenu, { type MenuTabId } from '../RightMenu.vue';
import FieldClock from './FieldClock.vue';
import FieldInventory from './FieldInventory.vue';
import FieldProfile from './FieldProfile.vue';
import FieldIcon from './FieldIcon.vue';
const props = defineProps<{ snap: WorldSnapshot; clubs: ClubInfoSummary[]; activeTab: MenuTabId; onDragCommit: DragCommitHandler }>();
const emit = defineEmits<{
  (e: 'update:activeTab', tab: MenuTabId): void;
  (e: 'close'): void;
  (e: 'map'): void;
  (e: 'cmd', type: string, data?: unknown): void;
  (e: 'use-slot', n: number): void;
}>();
const menu = ref<InstanceType<typeof RightMenu>>();
const { profileOpen } = useFieldLayout();
const { cancel } = useFieldLoot();
const tabs = [
  { id: 'equip', label: '整备', icon: 'bag' },
  { id: 'craft', label: '合成', icon: 'link' },
  { id: 'skills', label: '技能', icon: 'star' },
  { id: 'shop', label: '商店', icon: 'store' },
  { id: 'team', label: '队伍', icon: 'team' },
  { id: 'teleport', label: '地图', icon: 'map' },
] as const;
const s = computed(() => props.snap.self);
const region = computed(() => props.snap.maps?.find(m => m.id === props.snap.mapId));
const stats = computed(() => [
  { icon: 'hp', name: '生命', amount: s.value.hp, max: s.value.maxHp },
  { icon: 'sp', name: '体力', amount: s.value.sp, max: s.value.maxSp },
] as const);
const hit = ref(false);
let timer = 0;
watch(() => s.value.hp, (hp, prior) => {
  if (hp >= prior) return;
  hit.value = true;
  window.clearTimeout(timer);
  timer = window.setTimeout(() => { hit.value = false; }, 2000);
});
function change(tab: MenuTabId) {
  profileOpen.value = false;
  cancel();
  emit('update:activeTab', tab);
}
function showProfile() {
  profileOpen.value = !profileOpen.value;
  cancel();
}
const inventoryDrop: DragCommitHandler = (source, target) => {
  if (target.kind !== 'gear' && target.kind !== 'craft') return props.onDragCommit(source, target);
  if (source.sourceKind !== 'bag' || !source.fromSlot || profileOpen.value) return;
  const item = props.snap.inventory?.find(it => it.slot === source.fromSlot);
  if (!item || item.kind !== source.item.kind || item.name !== source.item.name || item.templateId !== source.item.templateId) return;
  if (target.kind === 'craft' && props.activeTab === 'craft') menu.value?.addMaterial(item.slot);
  if (target.kind === 'gear' && target.gear && props.activeTab === 'equip' && wearableSlot(item.kind) === target.gear) {
    emit('cmd', 'equip_slot', { slot: item.slot });
  }
};
onBeforeUnmount(() => { window.clearTimeout(timer); profileOpen.value = false; });
defineExpose({ revealSkill: (id: string) => menu.value?.revealSkill(id) });
</script>
