<template>
  <section class="club-picker" :class="{ 'field-clubs': docked }" aria-label="选择社团">
    <header>
      <strong>选择社团</strong>
      <span class="truncate">主手 · {{ self.weaponName || '空手' }}</span>
    </header>
    <div v-if="docked" class="club-options">
      <button v-for="club in choices" :key="club.id" type="button"
        :aria-pressed="preview?.id === club.id" @click="selection = club.id">
        <NeoAbilityIcon :id="club.mobility.id" />
        <span>
          <strong>{{ club.name }}</strong>
          <small>{{ weaponShortLabel(club.primaryWeaponKey) }}系 · {{ club.mobility.name }}</small>
        </span>
        <em v-if="club.id === suggested?.id">契合</em>
      </button>
    </div>
    <select v-else v-model.number="selection" aria-label="预览社团" class="bg-[#090d14] p-1.5">
      <option :value="0" disabled>请选择社团</option>
      <option v-for="club in choices" :key="club.id" :value="club.id">
        [{{ weaponShortLabel(club.primaryWeaponKey) }}] {{ club.name }}{{ club.id === suggested?.id ? ' ★契合主手' : '' }}
      </option>
    </select>
    <div v-if="preview" class="club-preview">
      <p v-if="preview.summary">{{ preview.summary }}</p>
      <div class="club-moves">
        <span><kbd>Shift</kbd> {{ preview.mobility.name }}</span>
        <span v-if="preview.active?.id"><kbd>{{ fieldKeys.E }}</kbd> {{ preview.active.name }}</span>
        <span v-if="preview.primaryWeaponKey === 'WD'"><kbd>右键</kbd> 起爆</span>
        <span :title="preview.passive.description">被动 · {{ preview.passive.name }}</span>
        <span v-if="preview.countersTarget && preview.countersTarget !== 'NONE'">克制{{ weaponShortLabel(preview.countersTarget) }}系</span>
      </div>
      <div v-if="preview.id !== suggested?.id" class="club-warning">
        主手不匹配，换用{{ weaponKeyLabel(preview.primaryWeaponKey) }}后才能发挥专精。
      </div>
      <footer>
        <span>本局确认后无法直接更换社团</span>
        <button type="button" :class="docked ? 'field-promote' : 'dts-btn active'"
          @click="$emit('select', preview.id)">加入{{ preview.name }}</button>
      </footer>
      <details v-if="preview.skillTree?.length">
        <summary>查看技能与解锁等级</summary>
        <p v-for="skill in preview.skillTree" :key="skill.id">
          <b>{{ skill.slotKey ? '[' + fieldKeyLabel(skill.slotKey) + '] ' : '' }}{{ skill.name }}</b>
          <span v-if="skill.unlockLevel"> Lv.{{ skill.unlockLevel }}</span> {{ skill.description }}
        </p>
      </details>
    </div>
    <p v-else>选择一项预览技能，再确认加入。</p>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import { fieldKeyLabel, fieldKeys } from '../game/fieldKeys';
import { weaponKeyLabel, weaponShortLabel } from '../game/itemMeta';
import type { ActorView, ClubInfoSummary } from '../game/types';
import NeoAbilityIcon from './neo/NeoAbilityIcon.vue';

const props = defineProps<{ clubs: ClubInfoSummary[]; self: ActorView; docked: boolean }>();
defineEmits<{ (e: 'select', id: number): void }>();

// Follow ClubSpec.IsBaseSelectable. Explicit flags override the tier default.
const choices = computed(() => props.clubs.filter((c) => c.selectable ?? (!c.tier || c.tier === 'base')));
const family: Record<string, string> = { WN: 'WP', WB: 'WC', WJ: 'WG' };
const suggested = computed(() => {
  const weapon = props.self.weaponKey;
  return choices.value.find((club) => club.primaryWeaponKey === (family[weapon] ?? weapon));
});
const selectedId = ref<number>();
const selection = computed({
  get: () => selectedId.value ?? suggested.value?.id ?? 0,
  set: (id: number) => { selectedId.value = id; },
});
const preview = computed(() => choices.value.find((club) => club.id === selection.value));
</script>

<style scoped>
.club-picker {
  display: grid;
  gap: 8px;
  padding: 10px;
  font-size: 13px;
  background: #0e141f;
  border: 1px solid #354354;
}
.field-clubs {
  color: var(--field-paper);
  background: linear-gradient(150deg, #2c332f, #142022 60%);
  border-color: #766342;
}
header, footer, .club-moves { display: flex; align-items: center; gap: 6px; justify-content: space-between; }
header strong, .club-preview b { color: var(--field-gold, #a5f3fc); white-space: nowrap; }
header strong { font-size: 15px; }
header span, .club-moves, details { color: var(--field-muted, #b0c0ca); }
.club-options { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 5px; }
.club-options button {
  position: relative; display: flex; align-items: center; gap: 6px; padding: 6px;
  border: 1px solid #455352; border-radius: 3px; background: #142022; text-align: left;
}
.club-options button:hover { border-color: var(--field-gold); }
.club-options button[aria-pressed="true"] {
  background: linear-gradient(125deg, #285446, #193532);
  border-color: var(--field-signal);
}
.club-options svg { flex: none; width: 30px; height: 30px; color: var(--field-gold); }
.club-options small { display: block; font-size: 12px; color: #c1ceca; }
.club-options em {
  position: absolute; right: 3px; top: 4px; padding: 0 2px;
  font-size: 11px; font-style: normal; color: var(--field-signal);
}
.club-preview { display: grid; gap: 7px; }
.club-moves { justify-content: flex-start; flex-wrap: wrap; gap: 4px 12px; }
.club-warning, footer { color: var(--field-gold, #ffdc8c); }
footer button { flex: none; }
summary { cursor: pointer; }
details p { margin-top: 6px; }
@media (max-width: 1100px) {
  .club-options button { gap: 4px; padding: 5px 3px; }
  .club-options svg { width: 21px; }
}
</style>
