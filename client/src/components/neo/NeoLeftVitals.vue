<template>
  <section class="shrink-0 border-b border-teal-400/20 p-2 space-y-1.5 bg-[#070b14]">
    <!-- Identity Row -->
    <div class="flex items-start gap-2">
      <div
        class="relative shrink-0 p-0.5 rounded-xs border border-teal-400/45 bg-[#050810]"
        :class="ailmentBorderClass"
      >
        <img
          :src="`/img/${snap.self.avatar}`"
          alt="avatar"
          class="w-11 h-11 object-cover block rounded-xs bg-[#0b0d12]"
        />
        <span class="absolute top-0 left-0 px-1 py-0 text-[10px] leading-tight bg-black/85 text-sky-200 font-mono font-bold border-r border-b border-slate-700">
          Lv.{{ snap.self.level }}
        </span>
        <span
          class="absolute bottom-0 right-0 px-1 py-0 text-[10px] leading-tight bg-black/90 border-t border-l font-bold font-mono"
          :class="snap.self.weaponMatched || snap.self.clubId === 0 ? 'text-[#98fb98] border-teal-400/40' : 'text-amber-300 border-amber-500/75'"
        >{{ weaponShortLabel(snap.self.weaponKey) }}</span>
      </div>

      <div class="flex-1 min-w-0 space-y-0.5">
        <div class="flex items-center justify-between gap-1">
          <div class="flex items-center gap-1 min-w-0">
            <span
              v-if="snap.self.activeTitle"
              class="px-1 py-0 text-[10px] rounded-xs bg-[#060911] border shrink-0 font-bold"
              :class="[snap.self.activeTitleCss || 'tgrey', titlePillBorderClass(snap.self.activeTitleCss)]"
            >【{{ snap.self.activeTitle }}】</span>
            <span class="font-bold text-[13px] text-slate-100 truncate">{{ snap.self.name }}</span>
          </div>
          <span class="text-[11px] font-mono neo-tabular text-[#98fb98] font-bold shrink-0">杀{{ snap.self.kills }}</span>
        </div>

        <div class="flex items-center flex-wrap gap-1 text-[11px]">
          <button
            v-if="snap.self.clubId === 0"
            type="button"
            class="px-1.5 py-0.2 rounded-xs bg-cyan-950/85 border border-cyan-500/60 text-cyan-200 hover:border-[#98fb98] cursor-pointer font-bold"
            @click="$emit('open-skills', $event)"
          >选社团</button>
          <span v-else class="text-teal-300/90 truncate max-w-[110px]">{{ snap.self.clubName }}</span>
          <span
            v-if="snap.self.clubId > 0 && !snap.self.weaponMatched"
            class="px-1 py-0 text-[10px] rounded-xs bg-rose-950/90 text-amber-300 border border-amber-500/60 font-bold"
            :title="`需${weaponKeyLabel(snap.self.clubWeaponKey)}`"
          >非本系</span>
          <span
            v-if="snap.self.teamId"
            class="px-1 py-0 text-[10px] rounded-xs bg-cyan-950/90 text-cyan-300 border border-cyan-500/50 font-bold"
          >队:{{ snap.self.teamId }}</span>
          <span class="ml-auto font-mono neo-tabular text-[14px] xl:text-[15px] font-extrabold text-amber-300 bg-amber-950/60 border border-amber-400/55 px-2 py-0.2 rounded-xs">
            ￥{{ snap.self.money ?? 0 }}
          </span>
        </div>
      </div>
    </div>

    <!-- HP / SP / Rage / SS Bars -->
    <div class="space-y-1 font-mono neo-tabular">
      <div>
        <div class="flex items-baseline justify-between gap-1">
          <span class="text-[14px] xl:text-[15px] font-extrabold tracking-tight" :class="lowHp ? 'text-rose-400 animate-pulse' : 'text-[#98fb98]'">
            HP {{ snap.self.hp }}/{{ snap.self.maxHp }}
          </span>
          <span class="text-[10px] text-slate-400">EXP {{ snap.self.exp ?? 0 }}/{{ snap.self.expNext ?? 9 }}</span>
        </div>
        <div class="w-full h-4 bg-[#050810] border border-slate-700/90 rounded-xs overflow-hidden" :class="ailmentBorderClass">
          <div
            class="h-full transition-all duration-75"
            :class="lowHp ? 'bg-gradient-to-r from-rose-600 to-rose-400' : 'bg-gradient-to-r from-emerald-500 to-teal-300'"
            :style="{ width: `${pct(snap.self.hp, snap.self.maxHp)}%` }"
          ></div>
        </div>
      </div>

      <div>
        <div class="flex items-baseline justify-between gap-1">
          <span class="text-[13px] xl:text-[14px] font-bold text-sky-300">SP {{ snap.self.sp }}/{{ snap.self.maxSp }}</span>
          <span class="text-[10.5px] text-slate-300">攻<b class="text-rose-300 ml-0.5">{{ snap.self.att }}</b> 防<b class="text-sky-300 ml-0.5">{{ snap.self.def }}</b></span>
        </div>
        <div class="w-full h-3 bg-[#050810] border border-slate-700/85 rounded-xs overflow-hidden">
          <div
            class="h-full bg-gradient-to-r from-sky-500 to-cyan-300 transition-all duration-75"
            :style="{ width: `${pct(snap.self.sp, snap.self.maxSp)}%` }"
          ></div>
        </div>
      </div>

      <div class="grid gap-1.5" :class="(snap.self.maxSs ?? 0) > 0 ? 'grid-cols-2' : 'grid-cols-1'">
        <div>
          <div class="flex justify-between text-[10px] text-rose-300">
            <span>怒气</span>
            <span>{{ snap.self.rage ?? 0 }}</span>
          </div>
          <div class="w-full h-1.5 bg-[#050810] border border-slate-700/80 rounded-xs overflow-hidden">
            <div class="h-full bg-rose-400 transition-all duration-75" :style="{ width: `${pct(snap.self.rage ?? 0, 100)}%` }"></div>
          </div>
        </div>
        <div v-if="(snap.self.maxSs ?? 0) > 0">
          <div class="flex justify-between text-[10px] text-fuchsia-300">
            <span>歌魂</span>
            <span>{{ snap.self.ss ?? 0 }}/{{ snap.self.maxSs ?? 0 }}</span>
          </div>
          <div class="w-full h-1.5 bg-[#050810] border border-slate-700/80 rounded-xs overflow-hidden">
            <div class="h-full bg-fuchsia-400 transition-all duration-75" :style="{ width: `${pct(snap.self.ss ?? 0, snap.self.maxSs ?? 1)}%` }"></div>
          </div>
        </div>
      </div>
    </div>

    <!-- Stance + Active Combat Telemetry -->
    <div class="flex flex-wrap items-center gap-1 text-[11px]">
      <button
        type="button"
        class="dts-btn !py-0.5 !px-1.5 text-[11px]"
        @click="$emit('cmd', $event, 'stance_cycle')"
      >[Ctrl] <b class="text-[#98fb98]">{{ stanceLabel(snap.self.stance) }}</b></button>

      <button
        v-if="(snap.self.skillPoints ?? 0) > 0"
        type="button"
        class="dts-btn active !py-0.5 !px-1.5 text-[11px] text-[#98fb98]"
        @click="$emit('open-skills', $event)"
      >技能点 +{{ snap.self.skillPoints }}</button>

      <template v-if="snap.self.weaponKey === 'WG' || snap.self.weaponKey === 'WJ'">
        <span
          class="font-mono neo-tabular text-[11px] font-bold truncate"
          :class="snap.self.gunButtReady ? 'text-orange-300' : 'text-amber-300'"
        >
          <template v-if="snap.self.reloadLeft > 0">换弹 {{ snap.self.reloadLeft.toFixed(1) }}s</template>
          <template v-else-if="snap.self.unreloadable">{{ snap.self.magAmmo > 0 ? `弹${snap.self.magAmmo}(一发)` : '空仓·枪托' }}</template>
          <template v-else>{{ snap.self.gunButtReady ? '空仓·枪托' : `${snap.self.magAmmo}/${snap.self.magMax}` }}</template>
        </span>
        <button
          v-if="snap.self.reloadLeft === 0 && !snap.self.unreloadable && snap.self.magAmmo < snap.self.magMax"
          type="button"
          class="dts-btn !py-0.2 !px-1.5 text-[10px]"
          @click="$emit('cmd', $event, 'reload')"
        >[R]装弹</button>
      </template>
      <span v-else-if="snap.self.aimingThrow" class="text-orange-300 font-bold">
        {{ snap.self.weaponClass === 'wc_lob' ? `抛投 ${Math.max(1.8, Math.min(12.0, (snap.self.aimDistM ?? 0) * 2)).toFixed(1)}m` : `平投 ${(snap.self.aimDistM ?? 0).toFixed(1)}m` }}
      </span>
      <span v-else-if="snap.self.attackCharging" class="text-amber-300 font-bold">
        蓄力 {{ Math.round((snap.self.attackChargePct ?? 0) * 100) }}%
      </span>
      <span v-else-if="(snap.self.brickChaseLeft ?? 0) > 0" class="text-yellow-300 font-bold">
        追击 {{ (snap.self.brickChaseLeft ?? 0).toFixed(1) }}s
      </span>
      <span v-else-if="snap.self.weaponKey === 'WD'" class="text-lime-300 font-mono">
        雷 {{ snap.self.armedMines + snap.self.pendingMines }}/{{ snap.self.maxMines }}
      </span>
      <span v-else-if="(snap.self.scopeFogRadiusM ?? 0) > 0.1" class="text-sky-300 font-bold">窥视镜</span>
      <span v-else-if="snap.self.sprinting" class="text-orange-300 font-bold">疾跑</span>

      <span v-if="(snap.self.phaseLeft ?? 0) > 0" class="text-violet-300 font-bold">相位 {{ (snap.self.phaseLeft ?? 0).toFixed(1) }}s</span>
      <span v-else-if="snap.self.deflecting" class="text-cyan-300 font-bold">偏折</span>
      <span v-else-if="snap.self.stealth" class="text-lime-300 font-bold">潜行</span>
      <span v-else-if="snap.self.superArmor" class="text-yellow-300 font-bold">霸体</span>
      <span v-if="snap.self.unbrokenTalent" class="text-emerald-300 font-bold">百折</span>
    </div>

    <!-- Injuries / Ailments / CC / Active Club Buffs -->
    <div
      v-if="hasStatusPills"
      class="flex flex-wrap gap-1 text-[10px]"
    >
      <span v-if="snap.self.stunned" class="px-1 py-0.2 rounded-xs bg-rose-950/90 border border-rose-400 text-rose-200 font-bold">眩晕</span>
      <span v-else-if="snap.self.staggered" class="px-1 py-0.2 rounded-xs bg-orange-950/90 border border-orange-400 text-orange-200 font-bold">硬直</span>
      <button
        v-for="inj in (snap.self.injuries || '').split('').filter(Boolean)"
        :key="'ni-' + inj"
        type="button"
        class="px-1 py-0.2 rounded-xs bg-amber-950/90 border border-amber-500/70 text-amber-200 font-bold cursor-pointer"
        title="去装备页包扎"
        @click="$emit('open-equip', $event)"
      >{{ injuryTagLabel(inj) }}</button>
      <button
        v-for="ail in (snap.self.ailments || '').split('').filter(Boolean)"
        :key="'na-' + ail"
        type="button"
        class="px-1 py-0.2 rounded-xs bg-purple-950/90 border border-fuchsia-500/70 text-fuchsia-200 font-bold cursor-pointer"
        title="去装备页净化"
        @click="$emit('open-equip', $event)"
      >{{ ailmentTagLabel(ail) }}</button>
      <span
        v-if="(snap.self.buffTimers?.c2_annihil ?? 0) > 0"
        class="px-1 py-0.2 rounded-xs bg-rose-950/90 border border-rose-500 text-rose-200 font-mono"
      >歼灭 {{ snap.self.buffTimers?.c2_annihil?.toFixed(0) }}s</span>
      <span
        v-if="(snap.self.buffTimers?.c4_steady ?? 0) > 0"
        class="px-1 py-0.2 rounded-xs bg-emerald-950/90 border border-emerald-500 text-emerald-200 font-mono"
      >静息 +{{ ((snap.self.buffTimers?.c4_steady ?? 0) * 100).toFixed(0) }}%</span>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { weaponKeyLabel, weaponShortLabel } from '../../game/itemMeta';
import type { WorldSnapshot } from '../../game/types';

const props = defineProps<{
  snap: WorldSnapshot;
  ailmentBorderClass?: string;
}>();

defineEmits<{
  (e: 'cmd', ev: Event, type: string, payload?: unknown): void;
  (e: 'open-skills', ev: Event): void;
  (e: 'open-equip', ev: Event): void;
}>();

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
    case 'tlime': return 'border-lime-400/60';
    case 'tclan': return 'border-sky-400/65';
    case 'tmagenta': return 'border-fuchsia-400/65';
    case 'torange': return 'border-orange-400/65';
    case 'minirainbow': return 'border-amber-300/75';
    default: return 'border-slate-500/65';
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
