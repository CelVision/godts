<template>
  <section class="field-profile" aria-label="人物属性">
    <header class="kit-heading"><h3>人物资料</h3><i></i><span v-if="s.entryNo">{{ s.gender === 'm' ? '男生' : s.gender === 'f' ? '女生' : '' }} {{ s.entryNo }} 号</span></header>
    <div class="profile-id">
      <img :src="'/img/' + s.avatar" alt="" />
      <div>
        <b>{{ s.name }}</b> Lv.{{ s.level }}
        <div v-if="s.activeTitle"><TitleBadge :title-id="s.activeTitleId" :name="s.activeTitle" :css-class="s.activeTitleCss" /></div>
        <div>{{ s.clubName || '未选社团' }} · {{ s.teamId ? '队伍 ' + s.teamId : '未组队' }}</div>
      </div>
    </div>
    <dl>
      <div><dt>生命</dt><dd>{{ s.hp }} / {{ s.maxHp }}</dd></div>
      <div><dt>体力</dt><dd>{{ s.sp }} / {{ s.maxSp }}</dd></div>
      <div><dt>金钱</dt><dd>{{ (s.money ?? 0).toLocaleString() }}</dd></div>
      <div><dt>当前区域</dt><dd>{{ snap.mapName }}</dd></div>
      <div><dt>经验</dt><dd>{{ s.exp ?? 0 }} / {{ s.expNext ?? '—' }}</dd></div>
      <div><dt>技能点</dt><dd>{{ s.skillPoints ?? 0 }}</dd></div>
      <div><dt>怒气</dt><dd>{{ s.rage ?? 0 }} / 255</dd></div>
      <div><dt>歌魂</dt><dd>{{ s.ss ?? 0 }} / {{ s.maxSs ?? 0 }}</dd></div>
      <div><dt>击杀</dt><dd>{{ s.kills }}</dd></div>
      <div><dt>业力 RP</dt><dd>{{ s.rp ?? 0 }}</dd></div>
      <div><dt>基础攻击</dt><dd>{{ s.baseAtt ?? 0 }}</dd></div>
      <div><dt>基础防御</dt><dd>{{ s.baseDef ?? 0 }}</dd></div>
      <div><dt>总攻击</dt><dd>{{ s.att ?? 0 }}</dd></div>
      <div><dt>总防御</dt><dd>{{ s.def ?? 0 }}</dd></div>
    </dl>
    <div class="prof-head">武器熟练度 <small>高亮当前社团本系</small></div>
    <div class="proficiencies">
      <span v-for="(label, k) in prof" :key="k" :class="{ matched: k === s.clubWeaponKey }">{{ label }}<b>{{ s.proficiencies?.[k] ?? 0 }}</b></span>
    </div>
    <dl>
      <div><dt>姿态</dt><dd><button title="切换姿态" @click="emit('cmd', 'stance_cycle')">{{ stances[s.stance] }} ⇄</button></dd></div>
      <div><dt>移动</dt><dd>{{ (s.speedMps ?? 0).toFixed(1) }} m/s</dd></div>
      <div><dt>{{ s.inWater ? '涉水索敌' : '索敌' }}</dt><dd>{{ s.enemyVisionM.toFixed(1) }} m</dd></div>
      <div><dt>探物</dt><dd>{{ s.itemSenseM.toFixed(1) }} m</dd></div>
      <div><dt>侦测</dt><dd>{{ s.detectRadiusM ? s.detectRadiusM.toFixed(1) + ' m' : '—' }}</dd></div>
      <div><dt>探雷</dt><dd>{{ (s.trapDetectRadiusM ?? 1.3).toFixed(1) }} m</dd></div>
    </dl>
    <div v-if="s.sectorBonusM" class="barrier">
      朝向扇区 {{ s.sectorHalfDeg * 2 }}° · 额外索敌 {{ s.sectorBonusM.toFixed(1) }} m
    </div>
    <div v-if="s.barrierMask" class="barrier">
      {{ barriers }} 热量 {{ Math.round((s.barrierHeatPct ?? 0) * 100) }}%
    </div>
    <div v-if="s.hacked || s.consoleUnlocked" class="barrier">
      {{ s.hacked ? '黑入解禁' : '' }} {{ s.consoleUnlocked ? '信道 ' + (snap.consoleApi ?? 0) + '/' + (snap.consoleApiMax ?? 0) : '' }}
    </div>
  </section>
</template>
<script setup lang="ts">
import { computed } from 'vue';
import type { WorldSnapshot } from '../../game/types';
import TitleBadge from '../TitleBadge.vue';
const props = defineProps<{ snap: WorldSnapshot }>();
const emit = defineEmits<{ (e: 'cmd', type: string): void }>();
const s = computed(() => props.snap.self);
const prof = { WP: '殴', WK: '斩', WG: '射', WC: '投', WD: '爆', WF: '灵' };
const stances = { combat: '战斗', loot: '探物', stealth_defend: '偷袭防', heal: '治疗' };
const barriers = computed(() => ['物理屏障', '属性屏障', '伤害制御', '已破盾']
  .filter((_, i) => (s.value.barrierMask ?? 0) & (1 << i)).join(' · '));
</script>
<style scoped>
.field-profile { display: grid; gap: 9px; font-size: 14px; }
.profile-id { display: flex; align-items: center; gap: 14px; padding: 10px; background: #0c171aab; overflow-wrap: anywhere; }
.profile-id img { width: 62px; height: 62px; object-fit: cover; border: 1px solid #856e48; }
.profile-id b { font-size: 18px; color: var(--field-paper); }
.profile-id > div { color: #c9d7d4; }
dl { display: grid; grid-template-columns: repeat(2, minmax(0,1fr)); gap: 4px 14px; }
dl div, .prof-head { display: flex; align-items: center; justify-content: space-between; padding: 6px 2px; border-bottom: 1px solid #5266676b; }
dt, small { color: #afc3c2; }
dd { font-family: var(--field-numbers); }
dd button, .barrier, .prof-head { color: var(--field-gold); }
.proficiencies { display: grid; grid-template-columns: repeat(6, minmax(0,1fr)); gap: 4px; }
.proficiencies span { text-align: center; padding: 4px 0; color: #b1c6c3; background: #0a161ac9; }
.proficiencies b { display: block; font: bold 17px var(--field-numbers); color: var(--field-paper); }
.proficiencies .matched { box-shadow: inset 0 0 0 1px #ad8c54; color: #ffd387; background: #3a3527; }
</style>
