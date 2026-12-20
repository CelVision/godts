<template>
  <div
    v-if="hasAnyAction"
    data-ui-panel="true"
    class="shrink-0 border-t border-slate-800/80 bg-[#070a0f] px-2 py-1 flex items-center justify-center gap-1.5 overflow-x-auto select-none"
  >
    <template v-if="activeClub">
      <!-- Mobility Slot -->
      <div
        class="px-2 py-0.5 rounded-xs border text-center min-w-[66px] shrink-0"
        :class="!snap.self.weaponMatched ? 'border-slate-800 bg-[#05080f] opacity-55' : snap.self.mobilityCd > 0 ? 'border-slate-700 bg-[#0a0f18]' : 'border-teal-500/45 bg-teal-950/30'"
      >
        <div class="text-[10px] font-mono text-slate-400 leading-tight">Space/Shift</div>
        <div class="text-[11px] font-bold text-slate-100 truncate max-w-[72px] leading-tight">{{ activeClub.mobility.name }}</div>
        <div class="text-[10px] font-mono neo-tabular leading-tight" :class="snap.self.mobilityCd > 0 ? 'text-amber-300' : 'text-[#98fb98]'">
          {{ snap.self.mobilityCd > 0 ? `${snap.self.mobilityCd.toFixed(1)}s` : '就绪' }}
        </div>
      </div>

      <!-- E Active Slot -->
      <button
        v-if="activeClub.active?.id"
        type="button"
        class="px-2 py-0.5 rounded-xs border text-center min-w-[62px] shrink-0 cursor-pointer transition-colors"
        :class="!snap.self.weaponMatched ? 'border-slate-800 bg-[#05080f] opacity-55' : snap.self.activeCd > 0 ? 'border-slate-700 bg-[#0a0f18]' : 'border-teal-500/45 bg-teal-950/30 hover:border-teal-300'"
        @click="$emit('click-active', $event)"
      >
        <div class="text-[10px] font-mono text-slate-400 leading-tight">E</div>
        <div class="text-[11px] font-bold text-slate-100 truncate max-w-[70px] leading-tight">{{ activeClub.active.name }}</div>
        <div class="text-[10px] font-mono neo-tabular leading-tight" :class="snap.self.activeCd > 0 ? 'text-amber-300' : 'text-[#98fb98]'">
          {{ snap.self.activeCd > 0 ? `${snap.self.activeCd.toFixed(1)}s` : '就绪' }}
        </div>
      </button>

      <div class="h-7 w-px bg-teal-400/20 mx-0.5 shrink-0"></div>

      <!-- Z / X / C Skill Tree Slots -->
      <button
        v-for="item in hotbarTreeSlots"
        :key="'nah-' + item.key"
        type="button"
        class="px-2 py-0.5 rounded-xs border text-center min-w-[70px] shrink-0 cursor-pointer transition-colors"
        :class="slotClass(item)"
        @click="$emit('trigger-skill', $event, item)"
      >
        <div class="text-[10px] font-mono flex justify-between gap-1 text-slate-300 leading-tight">
          <span class="font-bold text-cyan-300">[{{ item.key }}]</span>
          <span v-if="item.skill?.rageCost" :class="(snap.self.rage ?? 0) >= item.skill.rageCost ? 'text-rose-300' : 'text-slate-500'">{{ item.skill.rageCost }}怒</span>
          <span v-else-if="item.skill?.maxUses" class="text-amber-300">{{ Math.max(0, item.skill.maxUses - (snap.self.skillUses?.[item.skill.id] ?? 0)) }}次</span>
        </div>
        <div class="text-[11px] font-bold truncate max-w-[78px] leading-tight" :class="item.needsBranchChoice ? 'text-amber-300' : 'text-slate-100'">
          {{ item.needsBranchChoice ? '抉择路线' : (item.skill?.name ?? '--') }}
        </div>
        <div class="text-[10px] font-mono neo-tabular leading-tight" :class="subTextClass(item)">
          {{ subText(item) }}
        </div>
      </button>

      <!-- Quick Switch Badge -->
      <button
        v-if="quickSwitchSkill"
        type="button"
        class="px-2.5 py-0.5 rounded-xs border border-cyan-500/60 bg-cyan-950/30 hover:border-cyan-300 text-center shrink-0 whitespace-nowrap cursor-pointer"
        @click="$emit('quick-switch', $event, quickSwitchSkill.id)"
      >
        <div class="text-[10px] text-cyan-300 font-bold leading-tight whitespace-nowrap">{{ quickSwitchSkill.name }}</div>
        <div class="text-[10px] font-mono text-amber-200 leading-tight whitespace-nowrap">{{ quickSwitchLabel(quickSwitchSkill.id) }}</div>
      </button>
    </template>

    <!-- Song Card Sing -->
    <button
      v-if="equippedSongCard"
      type="button"
      class="px-2.5 py-0.5 rounded-xs border border-fuchsia-500/70 bg-fuchsia-950/35 hover:border-fuchsia-300 text-center shrink-0 whitespace-nowrap cursor-pointer disabled:opacity-50"
      :disabled="(snap.self.singCd ?? 0) > 0 || (snap.self.ss ?? 0) < (equippedSongCard.effect || 1)"
      @click="$emit('sing', $event)"
    >
      <div class="text-[10px] text-fuchsia-300 font-bold truncate max-w-[96px] leading-tight">♪ {{ equippedSongCard.name }}</div>
      <div class="text-[10px] font-mono neo-tabular leading-tight whitespace-nowrap" :class="(snap.self.singCd ?? 0) > 0 ? 'text-amber-300' : 'text-fuchsia-200'">
        {{ (snap.self.singCd ?? 0) > 0 ? `${(snap.self.singCd ?? 0).toFixed(1)}s` : `歌唱 -${equippedSongCard.effect}` }}
      </div>
    </button>

    <!-- Dual-Mode Compound Weapon Switch -->
    <button
      v-if="snap.self.weaponAltKey"
      type="button"
      class="px-2.5 py-0.5 rounded-xs border border-teal-500/70 bg-teal-950/35 hover:border-teal-300 text-center shrink-0 whitespace-nowrap cursor-pointer"
      title="鼠标滚轮或点击切换复合武器主/副攻击模组（后台保留装填进度）"
      @click="$emit('compound-switch', $event)"
    >
      <div class="text-[10px] text-teal-300 font-bold leading-tight whitespace-nowrap">[滚轮] 切模组</div>
      <div class="text-[10px] font-mono text-amber-200 leading-tight whitespace-nowrap">
        {{ weaponShortLabel(snap.self.weaponKey) }} ⇄ {{ weaponShortLabel(snap.self.weaponAltKey) }}
      </div>
    </button>

    <!-- Multi-mode Weapon Swap -->
    <button
      v-if="snap.self.weaponFlags?.includes('j')"
      type="button"
      class="px-2.5 py-0.5 rounded-xs border bg-[#0d1924] text-center shrink-0 whitespace-nowrap cursor-pointer"
      :class="wepChangeInfo && !wepChangeInfo.reversible ? 'border-amber-500/70 hover:border-amber-300' : 'border-cyan-500/70 hover:border-cyan-300'"
      :title="wepChangeInfo ? (wepChangeInfo.reversible ? `切换「${wepChangeInfo.result.name}」` : `转为「${wepChangeInfo.result.name}」（不可逆）`) : '切换形态'"
      @click="$emit('weapon-swap', $event)"
    >
      <div class="text-[10px] font-bold leading-tight whitespace-nowrap" :class="wepChangeInfo && !wepChangeInfo.reversible ? 'text-amber-300' : 'text-cyan-300'">
        {{ wepChangeInfo && !wepChangeInfo.reversible ? '素材化' : '切形态' }}
      </div>
      <div class="text-[10px] font-mono text-amber-200 leading-tight whitespace-nowrap">
        {{ wepChangeInfo && !wepChangeInfo.reversible ? '不可逆' : '点击切换' }}
      </div>
    </button>

    <!-- Detonate Mines (WD) -->
    <button
      v-if="snap.self.weaponKey === 'WD' || ((snap.self.armedMines ?? 0) + (snap.self.pendingMines ?? 0)) > 0"
      type="button"
      class="inline-flex items-center gap-2 px-3 py-1 rounded-xs border border-orange-500/75 bg-orange-950/45 hover:border-orange-300 shrink-0 whitespace-nowrap cursor-pointer"
      @click="$emit('detonate', $event)"
    >
      <span class="text-[11px] text-orange-300 font-bold leading-none whitespace-nowrap">[右键] 起爆</span>
      <span class="text-[10px] font-mono neo-tabular text-amber-200 leading-none px-1.5 py-0.5 rounded-xs bg-orange-900/50 border border-orange-500/35 whitespace-nowrap">{{ snap.self.armedMines ?? 0 }} 枚就绪</span>
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { weaponShortLabel } from '../../game/itemMeta';
import type { ClubInfoSummary, ClubTreeSkill, EquipSlotView, WepChangeRecipeDef, WorldSnapshot } from '../../game/types';

export interface ActionHotbarSlot {
  key: 'Z' | 'X' | 'C';
  skill: ClubTreeSkill | null;
  needsBranchChoice?: boolean;
}

const props = defineProps<{
  snap: WorldSnapshot;
  activeClub: ClubInfoSummary | null;
  hotbarTreeSlots: ActionHotbarSlot[];
  quickSwitchSkill: ClubTreeSkill | null;
  equippedSongCard: EquipSlotView | null;
  wepChangeInfo: WepChangeRecipeDef | null;
}>();

const hasAnyAction = computed(() =>
  Boolean(
    props.activeClub ||
      props.equippedSongCard ||
      props.snap.self.weaponAltKey ||
      props.snap.self.weaponFlags?.includes('j') ||
      props.snap.self.weaponKey === 'WD' ||
      ((props.snap.self.armedMines ?? 0) + (props.snap.self.pendingMines ?? 0)) > 0,
  ),
);

defineEmits<{
  (e: 'click-active', ev: Event): void;
  (e: 'trigger-skill', ev: Event, item: ActionHotbarSlot): void;
  (e: 'quick-switch', ev: Event, skillId: string): void;
  (e: 'open-skills', ev: Event): void;
  (e: 'sing', ev: Event): void;
  (e: 'weapon-swap', ev: Event): void;
  (e: 'compound-switch', ev: Event): void;
  (e: 'detonate', ev: Event): void;
}>();

function quickSwitchLabel(skillId: string): string {
  const val = props.snap.self.skillChoices?.[skillId];
  if (skillId === 'c3_offset') return val === 'off' ? '已关' : '已开';
  if (skillId === 'c5_focus') return val === '1' ? '索敌+视野' : val === '2' ? '探物+寻宝' : '中立';
  return `防:${weaponShortLabel(val || 'WD')}`;
}

function slotClass(item: ActionHotbarSlot): string {
  const s = props.snap;
  if (!item.skill || !s.self.weaponMatched) return 'border-slate-800 bg-[#05080f] opacity-55';
  if (s.self.armedSkillId === item.skill.id) return 'border-amber-400 bg-amber-950/65 ring-1 ring-amber-400';
  if (item.needsBranchChoice) return 'border-amber-500/80 bg-[#1a150b]';
  if ((item.skill.unlockLevel ?? 0) > s.self.level) return 'border-slate-800 bg-[#05080f] opacity-60';
  if ((s.self.skillCds?.[item.skill.id] ?? 0) > 0) return 'border-slate-700 bg-[#0a0f18]';
  if (item.skill.kind === 'active' && (s.self.buffTimers?.[item.skill.id] ?? 0) > 0) return 'border-rose-400 bg-rose-950/55';
  return 'border-slate-700/80 bg-[#0c1320] hover:border-cyan-400';
}

function subText(item: ActionHotbarSlot): string {
  const s = props.snap;
  if (!item.skill) return '--';
  if (item.needsBranchChoice) return '点此抉择';
  if ((item.skill.unlockLevel ?? 0) > s.self.level) return `Lv.${item.skill.unlockLevel}`;
  if (s.self.armedSkillId === item.skill.id) return '下发触发';
  const cd = s.self.skillCds?.[item.skill.id] ?? 0;
  if (cd > 0) return `${cd.toFixed(1)}s`;
  if (item.skill.maxUses && (s.self.skillUses?.[item.skill.id] ?? 0) >= item.skill.maxUses) return '耗尽';
  if ((item.skill.rageCost ?? 0) > (s.self.rage ?? 0)) return '怒不足';
  return '就绪';
}

function subTextClass(item: ActionHotbarSlot): string {
  const s = props.snap;
  if (!item.skill) return 'text-slate-500';
  if (s.self.armedSkillId === item.skill.id) return 'text-amber-300 font-bold';
  if (item.needsBranchChoice) return 'text-amber-300';
  if ((item.skill.unlockLevel ?? 0) > s.self.level || (item.skill.rageCost ?? 0) > (s.self.rage ?? 0)) return 'text-slate-500';
  if ((s.self.skillCds?.[item.skill.id] ?? 0) > 0) return 'text-amber-300';
  return 'text-[#98fb98]';
}
</script>
