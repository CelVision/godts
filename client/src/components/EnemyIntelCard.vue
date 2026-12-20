<template>
  <div
    v-if="enemy"
    class="pointer-events-none z-40"
    :class="[
      compact
        ? 'w-full h-full p-1 text-[10.5px] leading-tight bg-[#080d17] border border-teal-400/25 overflow-hidden flex flex-col justify-between'
        : [
            'dts-panel p-3 rounded-sm text-[13px] shadow-2xl border-[#6b768f]',
            docked ? 'relative w-full max-w-[364px] shrink-0' : 'fixed w-[380px]',
            isNeoUi ? 'neo-hud-frame neo-intel-card overflow-hidden' : '',
          ],
    ]"
    :style="docked || compact ? undefined : { left: `${clampedX}px`, top: `${clampedY}px` }"
  >
    <div
      v-if="isNeoUi && !compact"
      class="-mx-3 -mt-3 mb-2 px-3 py-1 border-b border-slate-700/70 flex items-center justify-between text-[10px] font-mono"
      :class="tierRibbonClass(enemy.tier)"
    >
      <span class="tracking-widest uppercase">TARGET INTEL // 敌情侦察</span>
      <span>{{ enemy.isBot ? (enemy.npcTypeName || 'NPC') : 'OPERATOR' }}</span>
    </div>
    <!-- Header row -->
    <div
      class="flex items-center border-b"
      :class="[
        compact ? 'gap-1.5 pb-0.5 mb-0.5' : 'gap-3 pb-2 mb-2',
        isNeoUi || compact ? 'border-teal-400/20' : 'border-[#3b4252]',
      ]"
    >
      <img
        :src="`/img/${enemy.avatar}`"
        alt="enemy"
        class="object-cover border bg-[#0b0d12] shrink-0"
        :class="[
          compact ? 'w-8 h-8' : 'w-14 h-14',
          isNeoUi || compact ? 'border-teal-400/45 rounded-xs' : 'border-[#606c82]',
        ]"
      />
      <div class="flex-1 min-w-0">
        <div class="flex items-center justify-between gap-1">
          <div class="flex items-center gap-1 min-w-0">
            <span
              v-if="enemy.activeTitle"
              class="px-1 py-0.2 text-[10px] rounded-xs bg-[#060911]/90 border border-slate-600/75 shrink-0 font-bold"
            ><TitleBadge :title-id="enemy.activeTitleId" :name="enemy.activeTitle" :css-class="enemy.activeTitleCss" /></span>
            <span class="font-bold text-[#cceafa] truncate" :class="compact ? 'text-xs' : 'text-sm'">{{ enemy.name }}</span>
          </div>
          <span class="text-[#98fb98] font-mono neo-tabular shrink-0" :class="compact ? 'text-[11px]' : 'text-xs'">Lv.{{ enemy.level }}</span>
        </div>
        <div class="text-slate-300 mt-0.5 flex items-center justify-between gap-1" :class="compact ? 'text-[10px]' : 'text-xs'">
          <span class="truncate">
            <b :class="tierClass(enemy.tier)">{{ enemy.isBot ? (enemy.npcTypeName || 'NPC') : '参战者' }}</b>·{{ enemy.clubName || '无社团' }}
            <span v-if="enemy.teamId" class="ml-0.5 text-cyan-300 font-mono">[{{ enemy.teamId }}]</span>
          </span>
          <span class="text-slate-400 shrink-0">{{ stanceText(enemy.stance) }}</span>
        </div>
      </div>
    </div>

    <!-- Qualitative-only grid (no exact HP/SP/Att leaked) -->
    <div
      class="grid grid-cols-2"
      :class="[
        compact ? 'gap-x-2 gap-y-0.5 px-1.5 py-1 text-[10px] bg-[#060a12] border border-slate-800/80' : 'gap-x-3 gap-y-1.5 p-2 text-xs',
        !compact && isNeoUi ? 'neo-panel-soft' : '',
        !compact && !isNeoUi ? 'bg-[#0e1118] border border-[#2c3342]' : '',
      ]"
    >
      <div class="truncate">
        <span class="text-slate-400">生:</span>
        <span :class="hpClass(enemy.hpState)" class="font-bold">{{ enemy.hpState }}</span>
      </div>
      <div class="truncate">
        <span class="text-slate-400">体:</span>
        <span class="text-sky-300">{{ enemy.spState }}</span>
      </div>
      <div class="truncate">
        <span class="text-slate-400">怒:</span>
        <span :class="enemy.rageState === '暴怒' ? 'text-rose-400 font-bold' : enemy.rageState === '愤怒' ? 'text-amber-300' : 'text-slate-200'">
          {{ enemy.rageState }}
        </span>
      </div>
      <div class="truncate">
        <span class="text-slate-400">威:</span>
        <span :class="enemy.wepeState === '无敌神器' ? 'text-fuchsia-300 font-bold' : 'text-amber-200'">
          {{ enemy.wepeState }}
        </span>
      </div>
      <div class="col-span-2 truncate">
        <span class="text-slate-400">武:</span>
        <span class="text-slate-100">{{ enemy.weaponName }} [{{ weaponShortLabel(enemy.weaponKey) }}]</span>
        <span v-if="!enemy.weaponMatched" class="ml-1 text-amber-300">(非本系)</span>
      </div>
      <div class="col-span-2 flex flex-wrap items-center gap-1 truncate">
        <span class="text-slate-400">异常:</span>
        <template v-if="badges.length">
          <span
            v-for="b in badges"
            :key="b.text"
            class="px-1 py-0 rounded-xs font-bold border border-black/40"
            :class="b.cls"
          >{{ b.text }}</span>
        </template>
        <span v-else class="text-slate-500">{{ compact ? '-' : '无明显外伤与异常' }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { itemKindLabel, weaponShortLabel } from '../game/itemMeta';
import type { ActorView } from '../game/types';
import { isNeoUi } from '../game/uiTheme';
import TitleBadge from './TitleBadge.vue';

const props = defineProps<{
  enemy: ActorView | null;
  x?: number;
  y?: number;
  docked?: boolean;
  compact?: boolean;
}>();

const clampedX = computed(() => {
  const maxX = typeof window !== 'undefined' ? window.innerWidth - 360 : 900;
  return Math.max(12, Math.min((props.x ?? 0) + 18, maxX));
});

const clampedY = computed(() => {
  const maxY = typeof window !== 'undefined' ? window.innerHeight - 230 : 600;
  return Math.max(12, Math.min((props.y ?? 0) + 18, maxY));
});

function hpClass(st: string): string {
  if (st === '生命危险') return 'text-rose-400';
  if (st === '伤痕累累') return 'text-amber-300';
  return 'text-cyan-300';
}

function tierClass(tier: string): string {
  if (tier === 'boss') return 'text-rose-300';
  if (tier === 'artisan') return 'text-amber-300';
  if (tier === 'hologram') return 'text-sky-300';
  return 'text-slate-200';
}

function tierRibbonClass(tier: string): string {
  if (tier === 'boss') return 'bg-rose-950/75 text-rose-200 border-rose-500/40';
  if (tier === 'artisan') return 'bg-amber-950/75 text-amber-200 border-amber-500/40';
  if (tier === 'hologram') return 'bg-sky-950/75 text-sky-200 border-sky-500/40';
  return 'bg-teal-950/70 text-teal-200 border-teal-500/35';
}

function stanceText(s: string): string {
  switch (s) {
    case 'loot': return '探物姿态';
    case 'combat': return '战斗姿态';
    case 'stealth_defend': return '偷袭防御';
    case 'heal': return '治疗姿态';
    default: return s;
  }
}

const INF_META: Record<string, { text: string; cls: string }> = {
  h: { text: '头伤', cls: 'bg-rose-900/80 text-rose-200' },
  b: { text: '胸伤', cls: 'bg-rose-900/80 text-rose-200' },
  a: { text: '腕伤', cls: 'bg-rose-900/80 text-rose-200' },
  f: { text: '足伤', cls: 'bg-rose-900/80 text-rose-200' },
  p: { text: '中毒', cls: 'bg-purple-900/80 text-purple-200' },
  u: { text: '烧伤', cls: 'bg-orange-900/80 text-orange-200' },
  i: { text: '冻结', cls: 'bg-cyan-900/80 text-cyan-200' },
  e: { text: '麻痹', cls: 'bg-yellow-900/80 text-yellow-200' },
  w: { text: '混乱', cls: 'bg-slate-700 text-slate-200' },
};

const badges = computed(() => {
  if (!props.enemy) return [];
  const all = `${props.enemy.injuries || ''}${props.enemy.ailments || ''}`;
  return all.split('').map((c) => INF_META[c]).filter(Boolean);
});
</script>
