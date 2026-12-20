<template>
  <div v-if="!isNeoUi" class="subtitle">玩家排行榜</div>

  <!-- Tabs + Search + Refresh Toolbar -->
  <div :class="isNeoUi ? 'neo-dossier-toolbar' : 'space-y-2.5'">
    <div class="flex flex-wrap justify-center gap-1.5">
      <button
        v-for="t in rankTabDefs"
        :key="t.id"
        type="button"
        class="dts-classic-btn"
        :class="{ 'dts-tab-active': activeRankTab === t.id }"
        @click="selectRankTab(t.id)"
      >
        {{ t.label }}
      </button>
    </div>

    <form class="flex flex-wrap items-center justify-center gap-1.5 text-xs" @submit.prevent="submitRankSearch">
      <input
        v-model="rankSearchInput"
        type="text"
        class="w-44 sm:w-52 px-2 py-1 text-xs"
        placeholder="搜索账号或显示昵称..."
      />
      <button type="submit" :class="isNeoUi ? 'neo-dossier-btn !h-7 !px-3' : 'dts-classic-btn'">
        检索
      </button>
      <button
        v-if="rankAppliedQuery"
        type="button"
        :class="isNeoUi ? 'neo-dossier-btn !h-7 !px-2.5' : 'dts-classic-btn'"
        @click="clearRankSearch"
      >
        重置
      </button>
      <button
        type="button"
        :class="isNeoUi ? 'neo-dossier-btn !h-7 !px-3' : 'dts-classic-btn'"
        :disabled="loadingRank"
        @click="loadRank(rankOffset)"
      >
        {{ loadingRank ? '读取中...' : '刷新榜单' }}
      </button>
    </form>
  </div>

  <!-- Rank Meta Strip -->
  <div
    class="flex flex-wrap items-center justify-between gap-2 text-xs px-1"
    :class="isNeoUi ? 'text-[#4d463c]' : 'grey'"
  >
    <div class="flex flex-wrap items-center gap-2">
      <span>当前榜单：<strong class="yellow">{{ rankTabDefs.find((t) => t.id === activeRankTab)?.label }}</strong></span>
      <span>·</span>
      <span>共 <strong class="font-mono clan">{{ rankData?.total ?? 0 }}</strong> 名登记调查员</span>
      <span v-if="rankAppliedQuery" class="font-mono">· 筛选「{{ rankAppliedQuery }}」</span>
    </div>
    <div v-if="activeRankTab === 'winrate'" class="text-[11px]">
      入榜门槛：至少完成 <b class="font-mono yellow">{{ rankData?.minGamesForWinrate ?? 3 }}</b> 局有效对局
    </div>
  </div>

  <!-- Leaderboard Table -->
  <div :class="isNeoUi ? 'neo-dossier-ledger-wrap' : 'overflow-x-auto'">
    <table class="dts-table w-full text-xs">
      <thead>
        <tr>
          <td class="b1 whitespace-nowrap" style="width: 58px;">排名</td>
          <td class="b1 whitespace-nowrap" style="width: 52px;">UID</td>
          <td class="b1 whitespace-nowrap">头衔</td>
          <td class="b1 whitespace-nowrap">参展者</td>
          <td class="b1 whitespace-nowrap" style="width: 44px;">性别</td>
          <td class="b1 whitespace-nowrap" style="width: 76px;">头像</td>
          <td class="b1 min-w-[140px]">口头禅</td>
          <td class="b1 whitespace-nowrap">积分</td>
          <td class="b1 whitespace-nowrap">切糕</td>
          <td class="b1 whitespace-nowrap">胜场 / 胜率</td>
          <td class="b1 whitespace-nowrap">总击杀</td>
          <td class="b1 whitespace-nowrap">最高伤害</td>
          <td class="b1 whitespace-nowrap">最近对局</td>
        </tr>
      </thead>
      <tbody>
        <tr v-if="rankError">
          <td class="b3 red py-6" colspan="13">{{ rankError }}</td>
        </tr>
        <tr v-else-if="loadingRank && !rankData">
          <td class="b3 yellow py-8" colspan="13">正在统计全服调查员排行榜...</td>
        </tr>
        <tr v-else-if="!(rankData?.items?.length)">
          <td class="b3 grey py-8" colspan="13">
            {{ activeRankTab === 'winrate' ? '暂无满足胜率入榜门槛的调查员记录。' : '暂无匹配的排行榜记录。' }}
          </td>
        </tr>
        <tr v-for="item in rankData?.items ?? []" :key="item.userId">
          <td class="b2 font-mono whitespace-nowrap">
            <span v-if="item.rank === 1" :class="isNeoUi ? 'neo-dossier-rank-top1' : 'red b'">榜首</span>
            <span v-else-if="item.rank <= 10" :class="isNeoUi ? 'neo-dossier-rank-top10' : 'yellow b'">{{ item.rank }}</span>
            <span v-else>{{ item.rank }}</span>
          </td>
          <td class="b3 font-mono grey whitespace-nowrap">{{ item.userId }}</td>
          <td class="b3 whitespace-nowrap">
            <TitleBadge
              v-if="item.activeTitle || item.activeTitleId"
              :title-id="item.activeTitleId"
              :name="item.activeTitle"
              :css-class="item.activeTitleCss"
            />
            <span v-else class="grey">参展者</span>
          </td>
          <td class="b3 text-left whitespace-nowrap">
            <button
              type="button"
              class="evergreen b underline hover:opacity-80 cursor-pointer"
              @click="openPlayerProfile(item.username)"
            >{{ item.displayName || item.username }}</button>
            <span
              v-if="item.username && item.displayName && item.username !== item.displayName"
              class="grey font-mono text-[10px] ml-1"
            >@{{ item.username }}</span>
          </td>
          <td class="b3 whitespace-nowrap">{{ item.gender === 'm' ? '男' : '女' }}</td>
          <td class="b3 text-center">
            <img
              :src="`/img/${item.avatar || (item.gender === 'm' ? 'm_0.gif' : 'f_0.gif')}`"
              :alt="item.displayName || item.username"
              class="w-[60px] min-w-[60px] h-[36px] object-cover mx-auto border border-[#495264] bg-[#090c11]"
            />
          </td>
          <td class="b3 text-left max-w-[220px]">
            <span v-if="item.motto" class="text-slate-100 break-words">{{ item.motto }}</span>
            <span v-else class="grey">-</span>
          </td>
          <td
            class="b3 font-mono whitespace-nowrap"
            :class="activeRankTab === 'credits' ? (isNeoUi ? 'neo-dossier-col-active yellow' : 'yellow b') : 'yellow'"
          >
            {{ item.credits }}
          </td>
          <td
            class="b3 font-mono whitespace-nowrap"
            :class="activeRankTab === 'credits2' ? (isNeoUi ? 'neo-dossier-col-active gold' : 'gold b') : 'gold'"
          >
            {{ item.credits2 }}
          </td>
          <td
            class="b3 font-mono whitespace-nowrap"
            :class="activeRankTab === 'winrate' ? (isNeoUi ? 'neo-dossier-col-active lime' : 'lime b') : ''"
          >
            <span class="lime">{{ item.validGames > 0 ? `${item.winRatePct.toFixed(1)}%` : '-' }}</span>
            <span class="grey text-[11px] ml-1">({{ item.winGames }}/{{ item.validGames }})</span>
          </td>
          <td
            class="b3 font-mono whitespace-nowrap"
            :class="activeRankTab === 'kills' ? (isNeoUi ? 'neo-dossier-col-active red' : 'red b') : 'red'"
          >
            {{ item.totalKills }}
          </td>
          <td
            class="b3 font-mono whitespace-nowrap"
            :class="activeRankTab === 'damage' ? (isNeoUi ? 'neo-dossier-col-active clan' : 'clan b') : 'clan'"
          >
            {{ item.maxDamage }}
          </td>
          <td class="b3 font-mono whitespace-nowrap">
            <button
              v-if="item.lastMatchId > 0"
              type="button"
              class="evergreen underline hover:opacity-80 cursor-pointer"
              title="查看该局档案电文"
              @click="openWinnerCmd('news', item.lastMatchId)"
            >#{{ item.lastMatchId }}</button>
            <span v-else class="grey">-</span>
          </td>
        </tr>
      </tbody>
    </table>
  </div>

  <!-- Rank Pagination -->
  <div v-if="(rankData?.total ?? 0) > rankLimit" class="flex flex-wrap items-center justify-center gap-2 text-xs pt-1">
    <button
      type="button"
      class="dts-classic-btn"
      :disabled="rankOffset <= 0"
      @click="loadRank(0)"
    >
      首页
    </button>
    <button
      type="button"
      class="dts-classic-btn"
      :disabled="rankOffset <= 0"
      @click="loadRank(Math.max(0, rankOffset - rankLimit))"
    >
      上一页
    </button>
    <span class="font-mono grey px-2">第 {{ rankCurrentPage }} / {{ rankTotalPages }} 页</span>
    <button
      type="button"
      class="dts-classic-btn"
      :disabled="rankOffset + rankLimit >= (rankData?.total ?? 0)"
      @click="loadRank(rankOffset + rankLimit)"
    >
      下一页
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { apiLeaderboard } from '../../game/api';
import type { RankResponse, RankTab } from '../../game/types';
import { isNeoUi } from '../../game/uiTheme';
import TitleBadge from '../TitleBadge.vue';
import { openPlayerProfile, openWinnerCmd } from './statusHelpers';

const rankTabDefs: Array<{ id: RankTab; label: string }> = [
  { id: 'credits', label: '积分榜' },
  { id: 'credits2', label: '切糕榜' },
  { id: 'winrate', label: '胜率榜' },
  { id: 'kills', label: '总击杀榜' },
  { id: 'damage', label: '最高伤害榜' },
];

const activeRankTab = ref<RankTab>('credits');
const rankSearchInput = ref('');
const rankAppliedQuery = ref('');
const rankData = ref<RankResponse | null>(null);
const rankLimit = 25;
const rankOffset = ref(0);
const loadingRank = ref(false);
const rankError = ref('');

const rankTotalPages = computed(() => Math.max(1, Math.ceil((rankData.value?.total ?? 0) / rankLimit)));
const rankCurrentPage = computed(() => Math.floor(rankOffset.value / rankLimit) + 1);

async function loadRank(offset = 0): Promise<void> {
  loadingRank.value = true;
  rankError.value = '';
  try {
    const res = await apiLeaderboard({
      tab: activeRankTab.value,
      q: rankAppliedQuery.value || undefined,
      limit: rankLimit,
      offset,
    });
    rankData.value = res;
    rankOffset.value = res.offset ?? offset;
  } catch (e: any) {
    rankError.value = e?.message || '读取排行榜失败';
  } finally {
    loadingRank.value = false;
  }
}

function selectRankTab(tab: RankTab): void {
  activeRankTab.value = tab;
  void loadRank(0);
}

function submitRankSearch(): void {
  rankAppliedQuery.value = rankSearchInput.value.trim();
  void loadRank(0);
}

function clearRankSearch(): void {
  rankSearchInput.value = '';
  rankAppliedQuery.value = '';
  void loadRank(0);
}

onMounted(() => {
  void loadRank(0);
});
</script>
