<template>
  <div class="space-y-4 text-left">
    <!-- Multi-winner Team Selector when winning via team ending -->
    <div
      v-if="winners.length > 1"
      class="flex flex-wrap items-center gap-2 text-xs"
      :class="isNeoUi ? 'neo-card px-3 py-2' : ''"
    >
      <span class="yellow b">共同优胜队友 ({{ winners.length }}人)：</span>
      <button
        v-for="(w, idx) in winners"
        :key="w.actorId || w.name"
        type="button"
        class="dts-classic-btn"
        :class="{ 'dts-tab-active b': selectedIdx === idx }"
        @click="selectedIdx = idx"
      >
        {{ w.name }} <span class="grey">({{ w.clubName }})</span>
      </button>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-[minmax(0,1fr)_270px] gap-4 items-start">
      <!-- Left: Legacy profile.htm Read-Only Snapshot -->
      <div :class="isNeoUi ? 'neo-card p-3 space-y-3 overflow-x-auto' : 'overflow-x-auto space-y-2'">
        <div v-if="!currentWinner" class="dts-table w-full p-6 text-center grey text-xs">
          该局未记录优胜者角色快照。
        </div>

        <template v-else>
          <table class="dts-table w-full min-w-[600px] text-xs">
            <tbody>
              <tr>
                <td class="b1 px-2 text-left" colspan="3">
                  <TitleBadge
                    :title-id="currentWinner.activeTitleId"
                    :name="currentWinner.activeTitle"
                    :css-class="currentWinner.activeTitleCss"
                    fallback="参展者"
                    class="mr-1.5"
                  />
                  <button
                    type="button"
                    class="evergreen b underline hover:opacity-80 cursor-pointer"
                    @click="$emit('open-player', currentWinner.name)"
                  >
                    {{ currentWinner.name }}
                  </button>
                </td>
                <td class="b1" colspan="1">
                  {{ currentWinner.gender === 'm' ? '男性' : '女性' }}
                </td>
                <td class="b1" colspan="2">
                  终局区域：<span class="yellow">{{ currentWinner.mapName || '虚拟幻境' }}</span>
                </td>
                <td class="b1" colspan="1">
                  第 {{ match.roundNum > 0 ? match.roundNum : match.id }} 回优胜
                </td>
              </tr>

              <tr>
                <td rowspan="4" colspan="2" class="b3 w-[152px] text-center align-middle">
                  <div class="iconImg mx-auto">
                    <img
                      :src="`/img/${currentWinner.avatar || 'f_0.gif'}`"
                      :alt="currentWinner.name"
                      :class="{ 'grayscale opacity-70': currentWinner.hp <= 0 }"
                    />
                  </div>
                  <div class="mt-1 text-[11px] font-bold" :class="currentWinner.hp > 0 ? 'lime' : 'red'">
                    {{ currentWinner.hp > 0 ? '幸存胜利' : '阵亡结算' }}
                  </div>
                </td>
                <td class="b2 w-[72px]">等级</td>
                <td class="b3 w-[110px] font-mono">Lv. {{ currentWinner.level }}</td>
                <td class="b2 w-[66px]">
                  <span :class="profValue('WP') >= 100 ? 'clan' : 'grey'">殴熟</span>
                </td>
                <td class="b3 w-[70px] font-mono">{{ profValue('WP') }}</td>
                <td class="b3 w-[150px] text-left px-2 align-top" rowspan="8">
                  <div class="space-y-1.5 py-1">
                    <div class="yellow b border-b border-slate-700/60 pb-0.5">终局状态评估</div>
                    <div>受伤部位：<span :class="currentWinner.injuries ? 'red b' : 'grey'">{{ formatInjuries(currentWinner.injuries) }}</span></div>
                    <div>异常状态：<span :class="currentWinner.ailments ? 'yellow b' : 'grey'">{{ formatAilments(currentWinner.ailments) }}</span></div>
                    <div>输出伤害：<span class="cyan b font-mono">{{ currentWinner.damageDealt }}</span></div>
                    <div>存活耗时：<span class="font-mono">{{ formatHMSDuration(currentWinner.survivalSec) }}</span></div>
                    <div class="pt-1 border-t border-slate-700/60">
                      <div class="gold b mb-0.5">胜利者留言</div>
                      <div v-if="currentWinner.motto" class="text-slate-100 leading-snug break-words">
                        「{{ currentWinner.motto }}」
                      </div>
                      <div v-else class="grey">暂无留言</div>
                    </div>
                  </div>
                </td>
              </tr>

              <tr>
                <td class="b2">经验值</td>
                <td class="b3 font-mono">{{ currentWinner.exp }}</td>
                <td class="b2">
                  <span :class="profValue('WK') >= 100 ? 'clan' : 'grey'">斩熟</span>
                </td>
                <td class="b3 font-mono">{{ profValue('WK') }}</td>
              </tr>

              <tr>
                <td class="b2">队伍</td>
                <td class="b3">{{ currentWinner.teamId || '无' }}</td>
                <td class="b2">
                  <span :class="profValue('WG') >= 100 ? 'clan' : 'grey'">射熟</span>
                </td>
                <td class="b3 font-mono">{{ profValue('WG') }}</td>
              </tr>

              <tr>
                <td class="b2">社团</td>
                <td class="b3">{{ currentWinner.clubName || '无社团' }}</td>
                <td class="b2">
                  <span :class="profValue('WC') >= 100 ? 'clan' : 'grey'">投熟</span>
                </td>
                <td class="b3 font-mono">{{ profValue('WC') }}</td>
              </tr>

              <tr>
                <td class="b2 w-[70px]">攻击力</td>
                <td class="b3 w-[82px] font-mono text-amber-200">{{ currentWinner.att }}</td>
                <td class="b2">金钱</td>
                <td class="b3 font-mono">{{ currentWinner.money }} 元</td>
                <td class="b2">
                  <span :class="profValue('WD') >= 100 ? 'clan' : 'grey'">爆熟</span>
                </td>
                <td class="b3 font-mono">{{ profValue('WD') }}</td>
              </tr>

              <tr>
                <td class="b2">防御力</td>
                <td class="b3 font-mono text-sky-200">{{ currentWinner.def }}</td>
                <td class="b2">业力 RP</td>
                <td class="b3 font-mono">{{ currentWinner.rp }}</td>
                <td class="b2">
                  <span :class="profValue('WF') >= 100 ? 'clan' : 'grey'">灵熟</span>
                </td>
                <td class="b3 font-mono">{{ profValue('WF') }}</td>
              </tr>

              <tr>
                <td class="b2">基础攻防</td>
                <td class="b3 font-mono grey">{{ currentWinner.baseAtt }} / {{ currentWinner.baseDef }}</td>
                <td class="b2">体力 SP</td>
                <td class="b3 font-mono clan">{{ currentWinner.sp }} / {{ currentWinner.maxSp }}</td>
                <td class="b2">怒气</td>
                <td class="b3 font-mono" :class="currentWinner.rage >= 30 ? 'yellow' : ''">{{ currentWinner.rage }}</td>
              </tr>

              <tr>
                <td class="b2">战斗姿态</td>
                <td class="b3">{{ stanceLabel(currentWinner.stanceIdx) }}</td>
                <td class="b2">生命 HP</td>
                <td class="b3 font-mono" :class="currentWinner.hp > 0 ? 'clan' : 'red'">
                  {{ currentWinner.hp }} / {{ currentWinner.maxHp }}
                </td>
                <td class="b2">杀敌数</td>
                <td class="b3 font-mono text-rose-300 b">{{ currentWinner.kills }}</td>
              </tr>

              <tr>
                <td class="b2">歌魂 SS</td>
                <td class="b3 font-mono text-fuchsia-300" colspan="2">
                  {{ currentWinner.ss }} / {{ currentWinner.maxSs }}
                </td>
                <td class="b2">胜利武器</td>
                <td class="b3 text-left px-2 text-amber-200" colspan="3">
                  {{ currentWinner.weaponName || '空手' }}
                  <span v-if="currentWinner.weaponEffect > 0" class="grey font-mono ml-1">
                    (效 {{ currentWinner.weaponEffect }} / 耐 {{ formatDurability(currentWinner.weaponStack) }})
                  </span>
                </td>
              </tr>
            </tbody>
          </table>

          <!-- Side-by-Side Equipment & Bag Inventory (matching profile.htm lower tables) -->
          <div class="grid grid-cols-1 xl:grid-cols-2 gap-3">
            <table class="dts-table w-full text-xs">
              <thead>
                <tr>
                  <td class="b1" style="width: 68px;">装备种类</td>
                  <td class="b1">名称</td>
                  <td class="b1" style="width: 90px;">属性</td>
                  <td class="b1" style="width: 44px;">效</td>
                  <td class="b1" style="width: 48px;">耐</td>
                </tr>
              </thead>
              <tbody>
                <tr v-for="row in equipRows" :key="row.slot">
                  <td class="b2" :class="row.item ? '' : 'grey'">{{ row.kindLabel }}</td>
                  <td class="b3 text-left px-2">
                    <span v-if="row.item" class="text-slate-100">{{ row.item.name }}</span>
                    <span v-else class="grey">{{ row.emptyText }}</span>
                  </td>
                  <td class="b3">
                    <span v-if="row.item && row.flagsText" class="cyan text-[11px]">{{ row.flagsText }}</span>
                    <span v-else class="grey">-</span>
                  </td>
                  <td class="b3 font-mono">{{ row.item ? row.item.effect : '-' }}</td>
                  <td class="b3 font-mono">{{ row.item ? formatDurability(row.item.stack, row.item.kind) : '-' }}</td>
                </tr>
              </tbody>
            </table>

            <table class="dts-table w-full text-xs">
              <thead>
                <tr>
                  <td class="b1" style="width: 68px;">道具用途</td>
                  <td class="b1">名称</td>
                  <td class="b1" style="width: 90px;">属性</td>
                  <td class="b1" style="width: 44px;">效</td>
                  <td class="b1" style="width: 48px;">耐</td>
                </tr>
              </thead>
              <tbody>
                <tr v-for="row in bagRows" :key="row.slot">
                  <td class="b2" :class="row.item ? '' : 'grey'">{{ row.kindLabel }}</td>
                  <td class="b3 text-left px-2">
                    <span v-if="row.item" class="text-slate-100">{{ row.item.name }}</span>
                    <span v-else class="grey">无</span>
                  </td>
                  <td class="b3">
                    <span v-if="row.item && row.flagsText" class="cyan text-[11px]">{{ row.flagsText }}</span>
                    <span v-else class="grey">-</span>
                  </td>
                  <td class="b3 font-mono">{{ row.item ? row.item.effect : '-' }}</td>
                  <td class="b3 font-mono">{{ row.item ? formatDurability(row.item.stack, row.item.kind) : '-' }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </template>
      </div>

      <!-- Right: Legacy winnerinfo.htm "系统状况" Sidebar Card -->
      <div :class="isNeoUi ? 'neo-card p-3' : ''">
        <table class="dts-table w-full text-xs">
          <tbody>
            <tr>
              <td class="b1"><span class="yellow">系统状况</span></td>
            </tr>
            <tr>
              <td class="b3 text-left p-3 space-y-2 leading-relaxed">
                <div>第 <b class="yellow font-mono">{{ match.roundNum > 0 ? match.roundNum : match.id }}</b> 回生存游戏 <span class="grey font-mono">(#{{ match.id }})</span></div>
                <div>房间：<span class="evergreen">{{ match.roomName }}</span> <span class="grey">({{ roomModeChineseLabel(match.mode) }})</span></div>
                <div>参加人数：<span class="font-mono clan">{{ match.participantCnt }}</span> 人</div>
                <div>胜利方式：<span class="yellow b">{{ endingModeLabel(match.endingType) }}</span></div>
                <div v-if="match.endingReason" class="text-[11px] text-slate-300 border-l-2 border-slate-600 pl-2">
                  {{ match.endingReason }}
                </div>
                <div>游戏进行时间：<span class="font-mono">{{ formatHMSDuration(match.durationSec) }}</span></div>
                <div>游戏开始时间：<span class="font-mono text-[11px]">{{ formatDateTimeReadable(match.startedAt) }}</span></div>
                <div>游戏结束时间：<span class="font-mono text-[11px]">{{ formatDateTimeReadable(match.endedAt) }}</span></div>
                <div>
                  本场最高伤害者：
                  <template v-if="match.highPlayer">
                    <button
                      type="button"
                      class="evergreen underline hover:opacity-80 cursor-pointer"
                      @click="$emit('open-player', match.highPlayer)"
                    >{{ match.highPlayer }}</button>
                    <span class="font-mono grey ml-1">({{ match.highDamage }})</span>
                  </template>
                  <span v-else class="grey">无</span>
                </div>
                <div>
                  本场最多杀人者：
                  <template v-if="match.highKillPlayer">
                    <button
                      type="button"
                      class="evergreen underline hover:opacity-80 cursor-pointer"
                      @click="$emit('open-player', match.highKillPlayer)"
                    >{{ match.highKillPlayer }}</button>
                    <span class="font-mono grey ml-1">({{ match.highKills }})</span>
                  </template>
                  <span v-else class="grey">无</span>
                </div>

                <div class="pt-2 border-t border-slate-700/60 flex flex-col gap-2">
                  <button
                    type="button"
                    :class="isNeoUi ? 'neo-pill-btn text-xs w-full font-bold' : 'dts-classic-btn yellow w-full'"
                    @click="$emit('view-report', currentWinner)"
                  >
                    {{ isNeoUi ? '查看胜利报告' : '📋 查看胜利报告' }}
                  </button>
                  <button
                    v-if="match.hasNewsLog"
                    type="button"
                    :class="isNeoUi ? 'neo-pill-btn text-xs w-full' : 'dts-classic-btn evergreen w-full'"
                    @click="$emit('view-news')"
                  >
                    {{ isNeoUi ? '查看该局电文归档' : '📼 查看该局状况（游戏记录）' }}
                  </button>
                  <button
                    type="button"
                    :class="isNeoUi ? 'neo-pill-btn text-xs w-full' : 'dts-classic-btn w-full'"
                    @click="$emit('back')"
                  >
                    &lt;&lt; 返回历史优胜列表
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { formatDurability, formatItemFlags, itemKindLabel } from '../game/itemMeta';
import {
  endingModeLabel,
  formatDateTimeReadable,
  formatHMSDuration,
  roomModeChineseLabel,
} from '../game/archiveMeta';
import TitleBadge from './TitleBadge.vue';
import type { ArchivedItemSnapshot, MatchArchiveSummary, WinnerActorSnapshot } from '../game/types';
import { isNeoUi } from '../game/uiTheme';

const props = defineProps<{
  match: MatchArchiveSummary;
  winners: WinnerActorSnapshot[];
}>();

defineEmits<{
  (e: 'back'): void;
  (e: 'view-news'): void;
  (e: 'view-report', winner: WinnerActorSnapshot | null): void;
  (e: 'open-player', username: string): void;
}>();

const selectedIdx = ref(0);
watch(() => props.match.id, () => {
  selectedIdx.value = 0;
});

const currentWinner = computed(() => props.winners[selectedIdx.value] ?? props.winners[0] ?? null);

function profValue(key: string): number {
  return currentWinner.value?.proficiencies?.[key] ?? 0;
}

function stanceLabel(idx?: number): string {
  switch (idx) {
    case 1:
      return '作战姿态';
    case 2:
      return '强袭姿态';
    case 3:
      return '探物姿态';
    case 4:
      return '躲避姿态';
    case 5:
      return '治疗姿态';
    default:
      return '通常';
  }
}

function formatInjuries(raw?: string): string {
  if (!raw) return '无';
  const map: Record<string, string> = { h: '头', b: '胸', a: '腕', f: '足' };
  return [...raw].map((c) => map[c] ?? c).join('、');
}

function formatAilments(raw?: string): string {
  if (!raw) return '正常';
  const map: Record<string, string> = { p: '毒', u: '烧', i: '冻', e: '麻', w: '混' };
  return [...raw].map((c) => map[c] ?? c).join('、');
}

const EQUIP_SLOT_META: Array<{ slot: string; defaultLabel: string; emptyText: string }> = [
  { slot: 'weapon', defaultLabel: '武器', emptyText: '空手' },
  { slot: 'body', defaultLabel: '身体装备', emptyText: '无' },
  { slot: 'head', defaultLabel: '头部装备', emptyText: '无' },
  { slot: 'arm', defaultLabel: '手臂装备', emptyText: '无' },
  { slot: 'foot', defaultLabel: '腿部装备', emptyText: '无' },
  { slot: 'accessory', defaultLabel: '饰品', emptyText: '无' },
];

function formatFlagsLine(item: ArchivedItemSnapshot | null): string {
  if (!item?.flags?.length) return '';
  return formatItemFlags(item.flags).map((f) => f.label).join('·');
}

const equipRows = computed(() => {
  const w = currentWinner.value;
  const bySlot = new Map<string, ArchivedItemSnapshot>();
  for (const it of w?.equipment ?? []) {
    bySlot.set(it.slot, it);
  }
  return EQUIP_SLOT_META.map((m) => {
    const it = bySlot.get(m.slot) ?? null;
    return {
      slot: m.slot,
      item: it,
      kindLabel: it ? (it.kindLabel || itemKindLabel(it.kind, m.slot)) : m.defaultLabel,
      emptyText: m.emptyText,
      flagsText: formatFlagsLine(it),
    };
  });
});

const bagRows = computed(() => {
  const w = currentWinner.value;
  const bySlot = new Map<string, ArchivedItemSnapshot>();
  for (const it of w?.bag ?? []) {
    bySlot.set(it.slot, it);
  }
  return Array.from({ length: 6 }, (_, i) => {
    const slot = `bag${i + 1}`;
    const it = bySlot.get(slot) ?? null;
    return {
      slot,
      item: it,
      kindLabel: it ? (it.kindLabel || itemKindLabel(it.kind)) : `包裹${i + 1}`,
      flagsText: formatFlagsLine(it),
    };
  });
});
</script>
