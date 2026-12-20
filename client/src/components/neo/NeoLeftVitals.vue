<template>
  <section class="shrink-0 border-b border-slate-800/80 px-2 py-2 space-y-1.5 bg-[#070a0f]">
    <!-- Identity Row with LoL-Style Square Perimeter XP Progress Bar around Avatar Frame -->
    <div class="flex items-start gap-2">
      <div
        class="relative shrink-0 w-[54px] h-[54px] select-none"
        :class="ailmentBorderClass"
        :title="`等级 Lv.${snap.self.level} · 经验 ${snap.self.exp ?? 0}/${snap.self.expNext ?? 9} (${Math.round(expPct)}%)`"
      >
        <img
          :src="`/img/${snap.self.avatar}`"
          alt="avatar"
          class="absolute inset-[13%] w-[74%] h-[74%] object-cover block rounded-[2px] bg-[#0b0d12]"
        />
        <!-- Painted Dark-Gunmetal & Antique-Brass Avatar Frame -->
        <img
          src="/assets/ui/frames/avatar_frame.png"
          alt=""
          aria-hidden="true"
          draggable="false"
          class="absolute inset-[3px] w-[48px] h-[48px] object-contain pointer-events-none select-none z-10"
        />
        <!-- LoL-Style 4-Sided Square Perimeter XP Progress Ring (clockwise from top-center) -->
        <svg
          viewBox="0 0 54 54"
          class="absolute inset-0 w-full h-full pointer-events-none select-none z-20"
          aria-hidden="true"
        >
          <defs>
            <linearGradient id="neoAvatarXpGrad" x1="0" y1="0" x2="1" y2="1">
              <stop offset="0%" stop-color="#818cf8" />
              <stop offset="52%" stop-color="#38bdf8" />
              <stop offset="100%" stop-color="#5eead4" />
            </linearGradient>
          </defs>
          <!-- Recessed Dark Square Track -->
          <path
            d="M 27 1.6 H 50.4 Q 52.4 1.6 52.4 3.6 V 50.4 Q 52.4 52.4 50.4 52.4 H 3.6 Q 1.6 52.4 1.6 50.4 V 3.6 Q 1.6 1.6 3.6 1.6 H 27"
            fill="none"
            stroke="#131c2e"
            stroke-width="2.6"
          />
          <!-- Glowing XP Progress Perimeter -->
          <path
            d="M 27 1.6 H 50.4 Q 52.4 1.6 52.4 3.6 V 50.4 Q 52.4 52.4 50.4 52.4 H 3.6 Q 1.6 52.4 1.6 50.4 V 3.6 Q 1.6 1.6 3.6 1.6 H 27"
            fill="none"
            stroke="url(#neoAvatarXpGrad)"
            stroke-width="2.6"
            stroke-linecap="round"
            pathLength="100"
            stroke-dasharray="100"
            :stroke-dashoffset="100 - expPct"
            style="transition: stroke-dashoffset 180ms ease-out; filter: drop-shadow(0 0 3px rgba(56, 189, 248, 0.72));"
          />
        </svg>
        <span class="absolute -top-0.5 -left-0.5 z-30 px-1 py-0 text-[9px] leading-tight bg-[#060910]/95 text-sky-200 font-mono font-bold border border-slate-700/80 rounded-xs">
          Lv.{{ snap.self.level }}
        </span>
        <span
          class="absolute -bottom-0.5 -right-0.5 z-30 w-[18px] h-[18px] flex items-center justify-center bg-[#060910]/95 border rounded-xs"
          :class="snap.self.weaponMatched || snap.self.clubId === 0 ? 'border-slate-600/80' : 'border-amber-500/80'"
          :title="`当前主手：${weaponKeyLabel(snap.self.weaponKey)}`"
        >
          <UiIcon :name="weaponKeyIconName(snap.self.weaponKey)" :size="12" />
        </span>
      </div>

      <div class="flex-1 min-w-0 space-y-1">
        <div class="flex items-center justify-between gap-1">
          <div class="flex items-center gap-1 min-w-0">
            <span
              v-if="snap.self.activeTitle"
              class="px-1 py-0 text-[9.5px] rounded-xs bg-[#060911] border shrink-0 font-bold"
              :class="titlePillBorderClass(snap.self.activeTitleCss)"
            ><TitleBadge :title-id="snap.self.activeTitleId" :name="snap.self.activeTitle" :css-class="snap.self.activeTitleCss" /></span>
            <span class="font-bold text-[12.5px] text-slate-100 truncate">{{ snap.self.name }}</span>
          </div>
          <span class="inline-flex items-center gap-0.5 text-[10.5px] font-mono neo-tabular text-rose-200/90 font-semibold shrink-0" title="击杀数">
            <UiIcon name="stat_kill" :size="12" />
            <span>{{ snap.self.kills }}</span>
          </span>
        </div>

        <div class="flex items-center flex-wrap gap-1 text-[10.5px]">
          <button
            v-if="snap.self.clubId === 0"
            type="button"
            class="neo-btn-primary !py-0 !px-1.5 text-[10.5px] cursor-pointer leading-tight"
            @click="$emit('open-skills', $event)"
          >选社团</button>
          <span v-else class="text-slate-300 truncate max-w-[88px]">{{ snap.self.clubName }}</span>
          <span
            v-if="snap.self.clubId > 0 && !snap.self.weaponMatched"
            class="px-1 py-0 text-[9.5px] rounded-xs bg-rose-950/85 text-amber-300 border border-amber-500/55 font-bold"
            :title="`需${weaponKeyLabel(snap.self.clubWeaponKey)}`"
          >非本系</span>
          <span
            v-if="snap.self.teamId"
            class="px-1 py-0 text-[9.5px] rounded-xs bg-cyan-950/80 text-cyan-300 border border-cyan-500/45 font-semibold"
          >队:{{ snap.self.teamId }}</span>
          <!-- Single unique Money readout with tactile icon -->
          <span class="ml-auto inline-flex items-center gap-0.5 font-mono neo-tabular text-[13px] font-extrabold text-amber-300 bg-amber-950/45 border border-amber-500/40 px-1.5 py-0 rounded-xs leading-tight">
            <UiIcon name="stat_money" :size="13" />
            <span>{{ snap.self.money ?? 0 }}</span>
          </span>
        </div>
      </div>
    </div>

    <!-- Primary Vitals: Enlarged HP & SP -->
    <div class="space-y-1 font-mono neo-tabular">
      <div>
        <div class="flex items-center justify-between gap-1">
          <span class="inline-flex items-center gap-1 text-[13.5px] font-extrabold tracking-tight leading-tight" :class="lowHp ? 'text-rose-400 animate-pulse' : 'text-emerald-300'">
            <UiIcon name="stat_hp" :size="13" />
            <span>{{ snap.self.hp }}/{{ snap.self.maxHp }}</span>
          </span>
        </div>
        <div class="w-full h-3.5 bg-[#05080d] border border-slate-800 rounded-xs overflow-hidden mt-0.5" :class="ailmentBorderClass">
          <div
            class="h-full transition-all duration-75"
            :class="lowHp ? 'bg-gradient-to-r from-rose-600 to-rose-400' : 'bg-gradient-to-r from-emerald-600 to-emerald-400'"
            :style="{ width: `${pct(snap.self.hp, snap.self.maxHp)}%` }"
          ></div>
        </div>
        <div
          class="flex items-center justify-between text-[10px] leading-tight mt-0.5 text-slate-400"
          :title="`基础攻 ${snap.self.baseAtt ?? 0} / 基础防 ${snap.self.baseDef ?? 0}｜含装备、姿态、天气、地形、伤病实时修正`"
        >
          <span>攻 <b class="text-amber-300 font-bold">{{ snap.self.att ?? snap.self.baseAtt ?? 0 }}</b></span>
          <span>防 <b class="text-cyan-300 font-bold">{{ snap.self.def ?? snap.self.baseDef ?? 0 }}</b></span>
        </div>
      </div>

      <div>
        <div class="flex items-center justify-between gap-1">
          <span class="inline-flex items-center gap-1 text-[12px] font-bold text-sky-300 leading-tight">
            <UiIcon name="stat_sp" :size="12" />
            <span>{{ snap.self.sp }}/{{ snap.self.maxSp }}</span>
          </span>
        </div>
        <div class="w-full h-2.5 bg-[#05080d] border border-slate-800 rounded-xs overflow-hidden mt-0.5">
          <div
            class="h-full bg-gradient-to-r from-sky-600 to-cyan-400 transition-all duration-75"
            :style="{ width: `${pct(snap.self.sp, snap.self.maxSp)}%` }"
          ></div>
        </div>
      </div>

      <!-- Compact Mini Rage & Song Soul Bars -->
      <div class="grid gap-1.5 pt-0.5" :class="(snap.self.maxSs ?? 0) > 0 ? 'grid-cols-2' : 'grid-cols-1'">
        <div class="space-y-0.5">
          <div class="flex items-center justify-between text-[9.5px] leading-none text-rose-300/85">
            <span class="inline-flex items-center gap-0.5">
              <UiIcon name="stat_rage" :size="10" />
              <span>怒</span>
            </span>
            <span>{{ snap.self.rage ?? 0 }}</span>
          </div>
          <div class="w-full h-1 bg-[#05080d] rounded-xs overflow-hidden">
            <div class="h-full bg-rose-400/85 transition-all duration-75" :style="{ width: `${pct(snap.self.rage ?? 0, 100)}%` }"></div>
          </div>
        </div>
        <div v-if="(snap.self.maxSs ?? 0) > 0" class="space-y-0.5">
          <div class="flex items-center justify-between text-[9.5px] leading-none text-fuchsia-300/85">
            <span class="inline-flex items-center gap-0.5">
              <UiIcon name="stat_ss" :size="10" />
              <span>歌</span>
            </span>
            <span>{{ snap.self.ss ?? 0 }}/{{ snap.self.maxSs ?? 0 }}</span>
          </div>
          <div class="w-full h-1 bg-[#05080d] rounded-xs overflow-hidden">
            <div class="h-full bg-fuchsia-400/85 transition-all duration-75" :style="{ width: `${pct(snap.self.ss ?? 0, snap.self.maxSs ?? 1)}%` }"></div>
          </div>
        </div>
      </div>
    </div>

    <!-- Stance + Active Combat Telemetry -->
    <div class="flex flex-wrap items-center justify-between gap-1 text-[10.5px] pt-0.5">
      <div class="flex items-center gap-1 flex-wrap min-w-0">
        <button
          type="button"
          class="neo-btn-tactical !py-0 !px-1.5 inline-flex items-center gap-1 text-[10.5px] cursor-pointer"
          title="切换战斗/探物/偷袭防/治疗姿态 [Ctrl]"
          @click="$emit('cmd', $event, 'stance_cycle')"
        >
          <UiIcon :name="`stance_${snap.self.stance}`" :size="12" />
          <span class="text-slate-400 font-mono text-[9.5px]">Ctrl</span>
          <b class="text-emerald-300">{{ stanceLabel(snap.self.stance) }}</b>
        </button>

        <button
          v-if="(snap.self.skillPoints ?? 0) > 0"
          type="button"
          class="neo-btn-primary !py-0 !px-1.5 text-[10px] cursor-pointer"
          @click="$emit('open-skills', $event)"
        >+{{ snap.self.skillPoints }}技</button>
      </div>

      <div class="flex items-center gap-1 shrink-0 font-mono neo-tabular">
        <template v-if="snap.self.weaponKey === 'WG' || snap.self.weaponKey === 'WJ'">
          <span
            class="text-[11px] font-bold"
            :class="snap.self.gunButtReady ? 'text-orange-300' : 'text-amber-300'"
          >
            <template v-if="snap.self.reloadLeft > 0">换弹 {{ snap.self.reloadLeft.toFixed(1) }}s</template>
            <template v-else-if="snap.self.unreloadable">{{ snap.self.magAmmo > 0 ? `弹${snap.self.magAmmo}` : '空仓' }}</template>
            <template v-else>{{ snap.self.gunButtReady ? '空仓' : `${snap.self.magAmmo}/${snap.self.magMax}` }}</template>
          </span>
          <button
            v-if="snap.self.reloadLeft === 0 && !snap.self.unreloadable && snap.self.magAmmo < snap.self.magMax"
            type="button"
            class="neo-btn-tactical !py-0 !px-1 inline-flex items-center gap-0.5 cursor-pointer text-[10px]"
            title="装填弹药 [R]"
            @click="$emit('cmd', $event, 'reload')"
          >
            <UiIcon name="stat_reload" :size="11" />
            <span>R</span>
          </button>
        </template>
        <span v-else-if="snap.self.aimingThrow" class="text-orange-300 font-bold">
          {{ snap.self.weaponClass === 'wc_lob' ? `抛${Math.max(1.8, Math.min(12.0, (snap.self.aimDistM ?? 0) * 2)).toFixed(1)}m` : `投${(snap.self.aimDistM ?? 0).toFixed(1)}m` }}
        </span>
        <span v-else-if="snap.self.attackCharging" class="text-amber-300 font-bold">
          蓄{{ Math.round((snap.self.attackChargePct ?? 0) * 100) }}%
        </span>
        <span v-else-if="(snap.self.brickChaseLeft ?? 0) > 0" class="text-yellow-300 font-bold">
          追{{ (snap.self.brickChaseLeft ?? 0).toFixed(1) }}s
        </span>
        <span v-else-if="snap.self.weaponKey === 'WD'" class="text-lime-300">
          雷{{ snap.self.armedMines + snap.self.pendingMines }}/{{ snap.self.maxMines }}
        </span>
        <span v-else-if="(snap.self.scopeFogRadiusM ?? 0) > 0.1" class="text-sky-300 font-bold">窥视镜</span>
        <span v-else-if="snap.self.sprinting" class="text-orange-300 font-bold">疾跑</span>

        <span v-if="(snap.self.phaseLeft ?? 0) > 0" class="text-violet-300 font-bold">相位{{ (snap.self.phaseLeft ?? 0).toFixed(1) }}s</span>
        <span v-else-if="snap.self.deflecting" class="text-cyan-300 font-bold">偏折</span>
        <span v-else-if="snap.self.stealth" class="text-lime-300 font-bold">潜行</span>
        <span v-else-if="snap.self.superArmor" class="text-yellow-300 font-bold">霸体</span>
        <span v-if="snap.self.unbrokenTalent" class="text-emerald-300 font-bold">百折</span>
      </div>
    </div>

    <!-- Injuries / Ailments / CC / Active Club Buffs (with custom vector icons) -->
    <div v-if="hasStatusPills" class="flex flex-wrap gap-1 text-[10px]">
      <span v-if="snap.self.stunned" class="px-1 py-0.2 rounded-xs bg-rose-950/90 border border-rose-400 text-rose-200 font-bold">眩晕</span>
      <span v-else-if="snap.self.staggered" class="px-1 py-0.2 rounded-xs bg-orange-950/90 border border-orange-400 text-orange-200 font-bold">硬直</span>
      <button
        v-for="inj in (snap.self.injuries || '').split('').filter(Boolean)"
        :key="'ni-' + inj"
        type="button"
        class="inline-flex items-center gap-0.5 px-1 py-0.2 rounded-xs bg-amber-950/85 border border-amber-500/65 text-amber-200 font-bold cursor-pointer"
        title="去装备页包扎"
        @click="$emit('open-equip', $event)"
      >
        <UiIcon :name="`inj_${inj}`" group="status" :size="11" />
        <span>{{ injuryTagLabel(inj) }}</span>
      </button>
      <button
        v-for="ail in (snap.self.ailments || '').split('').filter(Boolean)"
        :key="'na-' + ail"
        type="button"
        class="inline-flex items-center gap-0.5 px-1 py-0.2 rounded-xs bg-purple-950/85 border border-fuchsia-500/65 text-fuchsia-200 font-bold cursor-pointer"
        title="去装备页净化"
        @click="$emit('open-equip', $event)"
      >
        <UiIcon :name="`ail_${ail}`" group="status" :size="11" />
        <span>{{ ailmentTagLabel(ail) }}</span>
      </button>
      <span
        v-if="(snap.self.buffTimers?.c2_annihil ?? 0) > 0"
        class="px-1 py-0.2 rounded-xs bg-rose-950/85 border border-rose-500/70 text-rose-200 font-mono"
      >歼灭 {{ snap.self.buffTimers?.c2_annihil?.toFixed(0) }}s</span>
      <span
        v-if="(snap.self.buffTimers?.c4_steady ?? 0) > 0"
        class="px-1 py-0.2 rounded-xs bg-emerald-950/85 border border-emerald-500/70 text-emerald-200 font-mono"
      >静息 +{{ ((snap.self.buffTimers?.c4_steady ?? 0) * 100).toFixed(0) }}%</span>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { weaponKeyIconName } from '../../game/assets';
import { weaponKeyLabel } from '../../game/itemMeta';
import type { WorldSnapshot } from '../../game/types';
import TitleBadge from '../TitleBadge.vue';
import UiIcon from './UiIcon.vue';

const props = defineProps<{
  snap: WorldSnapshot;
  ailmentBorderClass?: string;
}>();

defineEmits<{
  (e: 'cmd', ev: Event, type: string, payload?: unknown): void;
  (e: 'open-skills', ev: Event): void;
  (e: 'open-equip', ev: Event): void;
}>();

const expPct = computed(() => pct(props.snap.self.exp ?? 0, props.snap.self.expNext ?? 9));

const lowHp = computed(() => {
  const cur = props.snap.self.hp;
  const max = Math.max(1, props.snap.self.maxHp);
  return cur / max <= 0.25;
});

const hasStatusPills = computed(() => {
  const s = props.snap.self;
  return Boolean(
    s.injuries ||
      s.ailments ||
      s.stunned ||
      s.staggered ||
      (s.buffTimers?.c2_annihil ?? 0) > 0 ||
      (s.buffTimers?.c4_steady ?? 0) > 0,
  );
});

function pct(cur: number, max: number): number {
  return Math.max(0, Math.min(100, (cur / Math.max(1, max)) * 100));
}

function titlePillBorderClass(css?: string): string {
  switch (css) {
    case 'tlime': return 'border-lime-400/55';
    case 'tclan': return 'border-sky-400/60';
    case 'tmagenta': return 'border-fuchsia-400/60';
    case 'torange': return 'border-orange-400/60';
    case 'minirainbow': return 'border-amber-300/70';
    default: return 'border-slate-600/60';
  }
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
