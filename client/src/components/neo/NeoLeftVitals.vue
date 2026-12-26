<template>
  <section class="neo-vitals" :class="{ 'is-critical': lowHp }" aria-label="角色状态">
    <div class="field-status" :class="{ compact: statusCount > 4 }">
      <button v-for="inj in (s.injuries || '').split('')" :key="'i-' + inj"
        :title="injuryTagLabel(inj) + ' · 查看包扎'" @click="$emit('open-equip', $event)">
        {{ statusCount > 4 ? injuryTagLabel(inj)[0] : injuryTagLabel(inj) }}
      </button>
      <button v-for="ail in (s.ailments || '').split('')" :key="'a-' + ail" class="affected"
        :title="ailmentTagLabel(ail) + ' · 查看异常状态及背包药物'" @click="$emit('open-equip', $event)">
        {{ statusCount > 4 ? shortAilment[ail] ?? ail : ailmentTagLabel(ail) }}
      </button>
      <button v-if="combatState.length" :class="{ danger: s.stunned || s.staggered }" :title="combatState.join(' · ')"
        @click="$emit('open-equip', $event)">{{ combatState[0] }}{{ combatState.length > 1 ? ' +' + (combatState.length - 1) : '' }}</button>
    </div>
    <div class="life-card">
      <div class="life-head">
        <button class="field-photo" :class="ailmentBorderClass" title="查看人物资料与装备" @click="$emit('open-profile', $event)">
          <img :src="'/img/' + s.avatar" alt="" draggable="false" /><span>Lv.{{ s.level }}</span>
        </button>
        <div class="min-w-0">
          <div class="life-id">
            <strong class="truncate" :title="s.name">{{ s.name }}</strong>
            <button class="truncate" @click="$emit('open-skills', $event)" :title="s.clubName || '选择社团'">
              <em v-if="lowHp">危急</em><template v-else>{{ s.clubId ? s.clubName : '选择社团' }}</template>
              <b v-if="s.skillPoints && s.clubId" class="skill-credit" :title="'可用技能点 ' + s.skillPoints">+{{ s.skillPoints }}</b>
            </button>
            <span title="本局击杀"><FieldIcon name="skull" :size="15" /> {{ s.kills }}</span>
          </div>
          <div class="life-meter hp" aria-label="生命">
            <FieldIcon name="hp" />
            <div class="field-track" :class="ailmentBorderClass"><i :style="{ width: pct(s.hp, s.maxHp) + '%' }"></i></div>
            <span><b>{{ s.hp }}</b> / {{ s.maxHp }}</span>
          </div>
          <div class="life-meter sp" aria-label="体力">
            <FieldIcon name="sp" />
            <div class="field-track"><i :style="{ width: pct(s.sp, s.maxSp) + '%' }"></i></div>
            <span><b>{{ s.sp }}</b> / {{ s.maxSp }}</span>
          </div>
        </div>
      </div>
      <div class="life-detail">
        <button @click="$emit('cmd', $event, 'stance_cycle')" title="切换姿态">
          <FieldIcon name="sword" :size="16" />{{ stanceLabel(s.stance) }} <kbd>Ctrl</kbd>
        </button>
        <span title="怒气上限 255"><FieldIcon name="rage" :size="16" />怒气 <b>{{ s.rage ?? 0 }}</b></span>
        <span v-if="s.maxSs" :title="'歌魂上限 ' + s.maxSs"><FieldIcon name="ss" :size="16" />歌魂 <b>{{ s.ss ?? 0 }}</b></span>
      </div>
      <div class="life-detail xp">
        <span>经验 {{ s.exp ?? 0 }} / {{ s.expNext ?? '—' }}</span>
        <div class="field-track"><i :style="{ width: expPct + '%' }"></i></div>
        <span title="金钱"><FieldIcon name="cash" :size="15" />{{ (s.money ?? 0).toLocaleString() }}</span>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import type { WorldSnapshot } from '../../game/types';
import FieldIcon from './FieldIcon.vue';

const props = defineProps<{
  snap: WorldSnapshot;
  ailmentBorderClass?: string;
}>();

defineEmits<{
  (e: 'cmd', ev: Event, type: string, payload?: unknown): void;
  (e: 'open-skills', ev: Event): void;
  (e: 'open-equip' | 'open-profile', ev: Event): void;
}>();

const s = computed(() => props.snap.self);
const expPct = computed(() => pct(s.value.exp ?? 0, s.value.expNext ?? 9));
const lowHp = computed(() => s.value.hp <= Math.max(1, s.value.maxHp) * 0.25);
const statusCount = computed(() => (s.value.injuries?.length ?? 0) + (s.value.ailments?.length ?? 0));
const shortAilment: Record<string, string> = { p: '毒', u: '烧', i: '冻', e: '麻', w: '乱' };

const combatState = computed(() => {
  const self = s.value;
  const labels: string[] = [];
  if (self.stunned) labels.push('眩晕');
  else if (self.staggered) labels.push('硬直');
  if (self.aimingThrow) {
    const dist = self.aimDistM ?? 0;
    labels.push(self.weaponClass === 'wc_lob' ? `抛 ${Math.max(1.8, Math.min(12, dist * 2)).toFixed(1)}m` : `投 ${dist.toFixed(1)}m`);
  } else if (self.attackCharging) labels.push(`蓄力 ${Math.round((self.attackChargePct ?? 0) * 100)}%`);
  else if (self.brickChaseLeft) labels.push(`追击 ${self.brickChaseLeft.toFixed(1)}s`);
  if (self.weaponKey === 'WD') labels.push(`雷 ${self.armedMines + self.pendingMines}/${self.maxMines}`);
  if ((self.scopeFogRadiusM ?? 0) > 0.1) labels.push('窥视镜');
  if (self.invulnerable) labels.push('无敌');
  if (self.slowed) labels.push('减速');
  if (self.sprinting) labels.push('疾跑');
  if (self.phaseLeft) labels.push(`相位 ${self.phaseLeft.toFixed(1)}s`);
  if (self.deflecting) labels.push('偏折');
  if (self.stealth) labels.push('潜行');
  if (self.superArmor) labels.push('霸体');
  if (self.unbrokenTalent) labels.push('百折');
  if (self.buffTimers?.c2_annihil) labels.push(`歼灭 ${self.buffTimers.c2_annihil.toFixed(0)}s`);
  if (self.buffTimers?.c4_steady) labels.push(`静息 +${(self.buffTimers.c4_steady * 100).toFixed(0)}%`);
  return labels;
});

function pct(cur: number, max: number): number {
  return Math.max(0, Math.min(100, (cur / Math.max(1, max)) * 100));
}

function stanceLabel(id: string): string {
  switch (id) {
    case 'loot': return '探物';
    case 'combat': return '战斗';
    case 'stealth_defend': return '偷袭防';
    case 'heal': return '治疗';
    default: return id;
  }
}

function injuryTagLabel(ch: string): string {
  switch (ch) {
    case 'h': return '头伤';
    case 'b': return '胸伤';
    case 'a': return '腕伤';
    case 'f': return '足伤';
    default: return ch;
  }
}

function ailmentTagLabel(ch: string): string {
  switch (ch) {
    case 'p': return '中毒';
    case 'u': return '烧伤';
    case 'i': return '冻结';
    case 'e': return '麻痹';
    case 'w': return '混乱';
    default: return ch;
  }
}
</script>
