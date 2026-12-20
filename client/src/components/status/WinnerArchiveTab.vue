<template>
  <div v-if="!isNeoUi" class="subtitle">历史优胜者</div>

  <!-- STATE A: 优胜者角色信息 (command = info) -->
  <template v-if="winnerCmd === 'info' && winnerGnum > 0">
    <div v-if="loadingDetail" :class="isNeoUi ? 'neo-dossier-ledger-wrap py-10 text-center yellow text-xs' : 'dts-table w-full py-10 text-center yellow text-xs'">
      正在读取第 #{{ winnerGnum }} 局优胜者角色资料...
    </div>
    <div v-else-if="detailError" :class="isNeoUi ? 'neo-dossier-ledger-wrap p-6 text-center space-y-3 text-xs' : 'dts-table w-full p-6 text-center space-y-3 text-xs'">
      <div class="red">{{ detailError }}</div>
      <button type="button" :class="isNeoUi ? 'neo-dossier-btn' : 'dts-classic-btn'" @click="openWinnerList">返回优胜列表</button>
    </div>
    <WinnerProfilePanel
      v-else-if="matchDetail"
      :match="matchDetail.match"
      :winners="matchDetail.winners"
      @back="openWinnerList"
      @view-news="openWinnerCmd('news', matchDetail.match.id)"
      @view-report="openArchiveReportFromDetail"
      @open-player="openPlayerProfile"
    />
  </template>

  <!-- STATE B: 该局进行状况与游戏记录 (command = news) -->
  <template v-else-if="winnerCmd === 'news' && winnerGnum > 0">
    <div :class="isNeoUi ? 'space-y-3 text-left' : 'dts-table w-full text-left'">
      <div :class="isNeoUi ? 'space-y-3' : 'b3 p-3.5 text-left space-y-3'">
        <div :class="isNeoUi ? 'neo-dossier-toolbar' : 'flex flex-wrap items-center justify-between gap-2'">
          <div class="flex flex-wrap items-center gap-2">
            <button type="button" :class="isNeoUi ? 'neo-dossier-btn' : 'dts-classic-btn'" @click="openWinnerList">&lt;&lt; 返回优胜列表</button>
            <button
              v-if="matchDetail?.match?.hasWinnerInfo"
              type="button"
              :class="isNeoUi ? 'neo-dossier-btn' : 'dts-classic-btn evergreen inline-flex items-center gap-1'"
              @click="openWinnerCmd('info', matchDetail.match.id)"
            >
              <template v-if="isNeoUi">
                <span>查看优胜者角色档案</span>
              </template>
              <template v-else>
                <span>🥇</span>
                <span>查看优胜者角色信息</span>
              </template>
            </button>
          </div>
          <div v-if="matchDetail" class="text-xs grey font-mono">
            局号 #{{ matchDetail.match.id }}
            <span v-if="matchDetail.match.roundNum"> · 第 {{ matchDetail.match.roundNum }} 回</span>
            · {{ matchDetail.match.roomName }} ({{ roomModeChineseLabel(matchDetail.match.mode) }})
          </div>
        </div>

        <div v-if="loadingDetail" class="py-8 text-center yellow text-xs">正在读取该局进行状况归档...</div>
        <div v-else-if="detailError" class="py-6 text-center red text-xs">{{ detailError }}</div>
        <template v-else-if="matchDetail">
          <!-- Match Summary Header -->
          <div
            class="p-3 border text-xs leading-relaxed space-y-1"
            :class="isNeoUi ? 'bg-[#f6f1e6] border-[#23201c]' : 'bg-[#0b0e14] border-[#2c3342]'"
          >
            <div class="flex flex-wrap items-center gap-x-4 gap-y-1">
              <span>结局类型：<b class="yellow">{{ endingModeLabel(matchDetail.match.endingType) }}</b></span>
              <span v-if="matchDetail.match.winnerName">
                优胜者：<b class="lime">{{ matchDetail.match.winnerName }}</b>
              </span>
              <span>耗时：<b class="font-mono">{{ formatHMSDuration(matchDetail.match.durationSec) }}</b></span>
              <span>参战人数：<b class="font-mono clan">{{ matchDetail.match.participantCnt }}</b></span>
              <span>结束时间：<b class="font-mono grey">{{ formatDateTimeReadable(matchDetail.match.endedAt) }}</b></span>
            </div>
            <div v-if="matchDetail.match.winnerMotto" class="text-amber-200">
              胜利者留言：「{{ matchDetail.match.winnerMotto }}」
            </div>
            <div v-if="matchDetail.match.endingReason" class="linen">
              {{ matchDetail.match.endingReason }}
            </div>
          </div>

          <!-- Filter + Chronological Order Controls -->
          <div :class="isNeoUi ? 'neo-dossier-toolbar' : 'flex flex-wrap items-center justify-between gap-2 text-xs'">
            <div class="flex flex-wrap gap-1.5">
              <button
                type="button"
                class="dts-classic-btn"
                :class="{ 'dts-tab-active b': archiveNewsFilter === 'news' }"
                @click="archiveNewsFilter = 'news'"
              >
                战况事件 ({{ archiveNewsCounts.news }})
              </button>
              <button
                type="button"
                class="dts-classic-btn"
                :class="{ 'dts-tab-active b': archiveNewsFilter === 'all' }"
                @click="archiveNewsFilter = 'all'"
              >
                全部记录 ({{ archiveNewsCounts.all }})
              </button>
              <button
                type="button"
                class="dts-classic-btn"
                :class="{ 'dts-tab-active b': archiveNewsFilter === 'chat' }"
                @click="archiveNewsFilter = 'chat'"
              >
                聊天与遗言 ({{ archiveNewsCounts.chat }})
              </button>
            </div>

            <button
              type="button"
              class="dts-classic-btn"
              @click="archiveReverseOrder = !archiveReverseOrder"
            >
              {{ archiveReverseOrder ? '排序：最新在前（原版默认）' : '排序：开局正序回放' }}
            </button>
          </div>

          <!-- Neo Dossier Wire Format vs Classic Dark Format -->
          <div v-if="isNeoUi" class="neo-dossier-wire-feed">
            <div v-if="!filteredArchivedNews.length" class="py-8 text-center text-[#6a6154] text-xs">
              该局暂无详细战况流水记录（早期版本对局或无事件对局仅保留终局摘要）。
            </div>
            <div v-else class="space-y-4">
              <div v-for="grp in groupedArchivedNews" :key="grp.dayLabel">
                <div class="neo-dossier-wire-day">
                  <span>{{ grp.dayLabel }}</span>
                  <span class="font-mono text-[10.5px] font-normal text-[#6a6154]">{{ grp.items.length }} 条记录</span>
                </div>
                <div>
                  <div v-for="ev in grp.items" :key="ev.seq" class="neo-dossier-wire-row">
                    <span class="neo-dossier-wire-time">{{ formatNewsTimeHMS(ev.timestamp, ev.elapsedSec) }}</span>
                    <span class="neo-dossier-wire-badge" :class="newsDossierToneClass(ev)">
                      {{ newsKindBadgeLabel(ev) }}
                    </span>
                    <span class="neo-dossier-wire-text" :class="newsDossierToneClass(ev)">
                      <template v-if="ev.channel === 'chat_public' && ev.sender">
                        【全员】{{ ev.sender }}：{{ ev.text }}
                      </template>
                      <template v-else-if="ev.channel === 'chat_story' && ev.sender">
                        {{ ev.sender }}：「{{ ev.text }}」
                      </template>
                      <template v-else>
                        {{ ev.text }}
                      </template>
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <div
            v-else
            class="p-3 border max-h-[580px] overflow-y-auto text-xs leading-relaxed bg-[#090c11] border-[#262c38]"
          >
            <div v-if="!filteredArchivedNews.length" class="grey py-6 text-center">
              该局暂无详细战况流水记录（早期版本对局或无事件对局仅保留终局摘要）。
            </div>
            <div v-else class="space-y-3">
              <div v-for="grp in groupedArchivedNews" :key="grp.dayLabel" class="space-y-1">
                <div class="evergreen font-bold">{{ grp.dayLabel }}</div>
                <ul class="list-disc pl-5 space-y-0.5">
                  <li v-for="ev in grp.items" :key="ev.seq">
                    <span class="font-mono text-slate-400">{{ formatNewsTimeHMS(ev.timestamp, ev.elapsedSec) }}，</span>
                    <span v-if="archiveNewsFilter === 'chat' || ev.channel === 'chat_public'" class="grey mr-1">[{{ newsKindBadgeLabel(ev) }}]</span>
                    <span :class="newsKindColorClass(ev)">
                      <template v-if="ev.channel === 'chat_public' && ev.sender">
                        【全员】{{ ev.sender }}：{{ ev.text }}
                      </template>
                      <template v-else-if="ev.channel === 'chat_story' && ev.sender">
                        {{ ev.sender }}：「{{ ev.text }}」
                      </template>
                      <template v-else>
                        {{ ev.text }}
                      </template>
                    </span>
                  </li>
                </ul>
              </div>
            </div>
          </div>

          <div class="flex flex-wrap gap-2">
            <button type="button" :class="isNeoUi ? 'neo-dossier-btn' : 'dts-classic-btn'" @click="openWinnerList">&lt;&lt; 返回优胜列表</button>
          </div>
        </template>
      </div>
    </div>
  </template>

  <!-- STATE C: 历史优胜者列表 (还原 winnerlist.htm) -->
  <template v-else>
    <div class="space-y-3">
      <div v-if="isNeoUi" class="neo-dossier-toolbar">
        <div class="flex flex-wrap items-center gap-2">
          <span class="font-bold text-[13.5px] text-[#1e1b18]" style="font-family: var(--dossier-font-head);">
            历届终局归档卷宗
          </span>
          <span class="neo-dossier-chip">HALL OF FAME // 共 {{ archiveTotal }} 局</span>
        </div>
        <button type="button" class="neo-dossier-btn !h-7 !px-3" @click="loadWinnersPage(archiveOffset)">
          刷新档案
        </button>
      </div>

      <div :class="isNeoUi ? 'neo-dossier-ledger-wrap' : 'overflow-x-auto'">
        <table class="dts-table w-full text-xs">
          <thead>
            <tr v-if="!isNeoUi">
              <td class="b1" colspan="11">
                <div class="flex flex-wrap items-center justify-between gap-2 px-1">
                  <span>历届生存游戏优胜档案（共 {{ archiveTotal }} 局）</span>
                  <button type="button" class="dts-classic-btn font-normal" @click="loadWinnersPage(archiveOffset)">
                    刷新记录
                  </button>
                </div>
              </td>
            </tr>
            <tr>
              <td class="b1 whitespace-nowrap">回</td>
              <td class="b1 whitespace-nowrap">胜利方式</td>
              <td class="b1 whitespace-nowrap">头衔</td>
              <td class="b1 whitespace-nowrap">优胜者名</td>
              <td class="b1 whitespace-nowrap">头像</td>
              <td class="b1 whitespace-nowrap">游戏结束时间</td>
              <td class="b1 min-w-[100px]">胜利者留言</td>
              <td class="b1 min-w-[84px]">使用武器</td>
              <td class="b1 whitespace-nowrap">最高伤害</td>
              <td class="b1 whitespace-nowrap">杀人最多</td>
              <td class="b1 whitespace-nowrap">查看信息</td>
            </tr>
          </thead>
          <tbody>
            <tr v-if="loadingWinners">
              <td class="b3 py-6 yellow" colspan="11">正在加载历史优胜列表...</td>
            </tr>
            <tr v-else-if="!archiveMatches.length">
              <td class="b3 grey py-8" colspan="11">
                暂无历史终局结算记录（当房间分出胜负或达到 3 禁强制结束时将自动存档）。
              </td>
            </tr>
            <tr v-for="m in archiveMatches" :key="m.id">
              <td class="b2 font-mono whitespace-nowrap" :title="`局号 #${m.id} · ${m.roomName}`">
                <div>#{{ m.id }}</div>
                <div class="text-[10px] grey font-normal">{{ roomModeChineseLabel(m.mode) }}</div>
              </td>
              <td class="b3 yellow whitespace-nowrap">
                <div>{{ endingModeLabel(m.endingType) }}</div>
                <div class="text-[10px] grey truncate max-w-[110px]" :title="m.roomName">{{ m.roomName }}</div>
              </td>
              <td class="b3 whitespace-nowrap">
                <template v-if="m.winnerTitles && m.winnerTitles.length > 1">
                  <div class="flex flex-col gap-0.5">
                    <div
                      v-for="wt in m.winnerTitles"
                      :key="`${m.id}-wt-${wt.actorId}`"
                      class="flex items-center gap-1"
                    >
                      <TitleBadge
                        v-if="wt.title || wt.titleId"
                        :title-id="wt.titleId"
                        :name="wt.title"
                        :css-class="wt.cssClass"
                      />
                      <span v-else class="grey">-</span>
                    </div>
                  </div>
                </template>
                <TitleBadge
                  v-else-if="m.winnerTitle || m.winnerTitleId"
                  :title-id="m.winnerTitleId"
                  :name="m.winnerTitle"
                  :css-class="m.winnerTitleCss"
                />
                <span v-else class="grey">-</span>
              </td>
              <td class="b3 whitespace-nowrap">
                <template v-if="m.winnerNames?.length">
                  <div v-for="wname in m.winnerNames" :key="wname">
                    <button
                      type="button"
                      class="evergreen underline hover:opacity-80 cursor-pointer"
                      @click="openPlayerProfile(wname)"
                    >{{ wname }}</button>
                  </div>
                </template>
                <template v-else-if="m.winnerName">
                  <button
                    type="button"
                    class="evergreen underline hover:opacity-80 cursor-pointer"
                    @click="openPlayerProfile(m.winnerName)"
                  >{{ m.winnerName }}</button>
                </template>
                <span v-else class="grey">无</span>
              </td>
              <td class="b3 text-center">
                <img
                  v-if="m.winnerAvatar"
                  :src="`/img/${m.winnerAvatar}`"
                  :alt="m.winnerName || 'winner'"
                  class="w-[64px] min-w-[64px] h-[38px] object-cover mx-auto border border-[#495264] bg-[#090c11]"
                />
                <span v-else class="grey">-</span>
              </td>
              <td class="b3 font-mono text-[11px] whitespace-nowrap">
                {{ formatDateTimeReadable(m.endedAt || m.startedAt) }}
              </td>
              <td class="b3 text-left max-w-[220px]">
                <span v-if="m.winnerMotto" class="text-slate-100 break-words">{{ m.winnerMotto }}</span>
                <span v-else class="grey">无</span>
              </td>
              <td class="b3">
                <span v-if="m.winnerWeapon" class="text-amber-200">{{ m.winnerWeapon }}</span>
                <span v-else class="grey">无</span>
              </td>
              <td class="b3 whitespace-nowrap">
                <template v-if="m.highPlayer">
                  <button
                    type="button"
                    class="text-slate-100 underline hover:opacity-80 cursor-pointer"
                    @click="openPlayerProfile(m.highPlayer)"
                  >{{ m.highPlayer }}</button>
                  <div class="text-[10px] grey font-mono">({{ m.highDamage }})</div>
                </template>
                <span v-else class="grey">无</span>
              </td>
              <td class="b3 whitespace-nowrap">
                <template v-if="m.highKillPlayer">
                  <button
                    type="button"
                    class="text-slate-100 underline hover:opacity-80 cursor-pointer"
                    @click="openPlayerProfile(m.highKillPlayer)"
                  >{{ m.highKillPlayer }}</button>
                  <div class="text-[10px] grey font-mono">({{ m.highKills }})</div>
                </template>
                <span v-else class="grey">无</span>
              </td>
              <td class="b3 whitespace-nowrap">
                <div class="flex flex-col sm:flex-row items-center justify-center gap-1">
                  <button
                    type="button"
                    class="dts-classic-btn"
                    :disabled="!canShowWinnerInfo(m)"
                    :title="canShowWinnerInfo(m) ? '查看优胜者胜利调查报告（支持导出 PNG）' : '本局无优胜者胜利报告'"
                    @click="openArchiveReportByMatchId(m.id)"
                  >
                    {{ isNeoUi ? '胜利报告' : '📋 报告' }}
                  </button>
                  <button
                    type="button"
                    class="dts-classic-btn"
                    :disabled="!canShowWinnerInfo(m)"
                    :title="canShowWinnerInfo(m) ? '查看优胜者终局角色资料与装备' : '本局无优胜者角色快照'"
                    @click="openWinnerCmd('info', m.id)"
                  >
                    {{ isNeoUi ? '角色档案' : '🥇 角色信息' }}
                  </button>
                  <button
                    type="button"
                    class="dts-classic-btn"
                    :disabled="!canShowMatchNews(m)"
                    :title="canShowMatchNews(m) ? '查看该局保存的进行状况与游戏记录' : '该局暂无详细战况存档'"
                    @click="openWinnerCmd('news', m.id)"
                  >
                    {{ isNeoUi ? '战况电文' : '📼 该局状况' }}
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Legacy-style Winner Pagination Strip -->
      <div v-if="archiveTotal > archiveLimit" class="flex flex-wrap items-center justify-center gap-1.5 text-xs pt-1">
        <button
          type="button"
          class="dts-classic-btn"
          :disabled="archiveOffset <= 0"
          @click="loadWinnersPage(0)"
        >
          最近 {{ archiveLimit }} 回
        </button>
        <button
          type="button"
          class="dts-classic-btn"
          :disabled="archiveOffset <= 0"
          @click="loadWinnersPage(Math.max(0, archiveOffset - archiveLimit))"
        >
          上一页
        </button>
        <button
          v-for="pg in winnerPageButtons"
          :key="pg.offset"
          type="button"
          class="dts-classic-btn"
          :class="{ 'dts-tab-active b': archiveOffset === pg.offset }"
          @click="loadWinnersPage(pg.offset)"
        >
          第 {{ pg.label }} 条
        </button>
        <button
          type="button"
          class="dts-classic-btn"
          :disabled="archiveOffset + archiveLimit >= archiveTotal"
          @click="loadWinnersPage(archiveOffset + archiveLimit)"
        >
          下一页
        </button>
      </div>
    </div>
  </template>

  <!-- Shared Victory Report Overlay hydrated strictly from persisted winners + news archive -->
  <InvestigationReportSheet
    v-if="reportModalView"
    :report="reportModalView"
    :allow-manifesto-edit="Boolean(token && reportModalView.matchId)"
    :save-manifesto-fn="saveArchiveManifesto"
  >
    <template #actions>
      <button
        v-if="reportModalWinners.length > 1"
        type="button"
        class="dossier-btn"
        @click="cycleArchiveReportWinner"
      >
        切换共同优胜者 ({{ reportModalWinnerIdx + 1 }}/{{ reportModalWinners.length }})
      </button>
      <button type="button" class="dossier-btn" @click="closeArchiveReport">
        关闭报告
      </button>
    </template>
  </InvestigationReportSheet>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import InvestigationReportSheet from '../report/InvestigationReportSheet.vue';
import WinnerProfilePanel from '../WinnerProfilePanel.vue';
import { apiMatchDetail, apiMatchesArchive, apiUpdateMatchManifesto } from '../../game/api';
import {
  endingModeLabel,
  formatDateTimeReadable,
  formatHMSDuration,
  formatNewsTimeHMS,
  groupNewsEventsByDay,
  newsDossierToneClass,
  newsKindBadgeLabel,
  newsKindColorClass,
  roomModeChineseLabel,
} from '../../game/archiveMeta';
import { buildVictoryReportFromArchive } from '../../game/reportBuilder';
import TitleBadge from '../TitleBadge.vue';
import type {
  AuthUser,
  InvestigationReportView,
  MatchArchiveSummary,
  MatchDetailResponse,
  MatchNewsEntry,
  WinnerActorSnapshot,
} from '../../game/types';
import { isNeoUi } from '../../game/uiTheme';
import { routeSearch } from '../../router';
import { openPlayerProfile, openWinnerCmd, openWinnerList } from './statusHelpers';

const props = defineProps<{
  token?: string;
  user?: AuthUser | null;
}>();

const reportModalDetail = ref<MatchDetailResponse | null>(null);
const reportModalWinnerIdx = ref(0);
const reportModalWinners = computed(() => reportModalDetail.value?.winners ?? []);
const reportModalView = computed<InvestigationReportView | null>(() => {
  const det = reportModalDetail.value;
  if (!det || !det.winners?.length) return null;
  const w = det.winners[reportModalWinnerIdx.value] ?? det.winners[0];
  return buildVictoryReportFromArchive(det.match, w, det.news ?? [], props.user?.id);
});

const archiveMatches = ref<MatchArchiveSummary[]>([]);
const archiveTotal = ref(0);
const archiveLimit = 15;
const archiveOffset = ref(0);
const loadingWinners = ref(false);
const matchDetail = ref<MatchDetailResponse | null>(null);
const loadingDetail = ref(false);
const detailError = ref('');
const archiveNewsFilter = ref<'news' | 'all' | 'chat'>('news');
const archiveReverseOrder = ref(true);

const winnerSearchParams = computed(() => {
  const p = new URLSearchParams(routeSearch.value || '');
  const cmdRaw = (p.get('cmd') || '').trim();
  const cmd = cmdRaw === 'info' || cmdRaw === 'news' ? cmdRaw : 'list';
  const gnum = Number(p.get('gnum') || '0') || 0;
  return { cmd, gnum };
});

const winnerCmd = computed(() => winnerSearchParams.value.cmd);
const winnerGnum = computed(() => winnerSearchParams.value.gnum);

function isNewsArchChannel(ch: string): boolean {
  return ch === 'broadcast' || ch === 'entry' || ch === 'system';
}

function isChatArchChannel(ch: string): boolean {
  return ch === 'chat_public' || ch === 'chat_lastword' || ch === 'chat_story' || ch === 'chat_system' || ch === 'chat_notice';
}

const deduplicatedAllArchiveNews = computed<MatchNewsEntry[]>(() => {
  const raw = matchDetail.value?.news ?? [];
  const out: MatchNewsEntry[] = [];
  for (const ev of raw) {
    // Avoid double-printing identical broadcast + chat_system echo emitted in the same second.
    if (
      ev.channel === 'chat_system' &&
      out.length > 0 &&
      out[out.length - 1].channel === 'broadcast' &&
      out[out.length - 1].text === ev.text &&
      Math.abs((out[out.length - 1].timestamp || 0) - (ev.timestamp || 0)) <= 1
    ) {
      continue;
    }
    out.push(ev);
  }
  return out;
});

const archiveNewsCounts = computed(() => {
  const raw = matchDetail.value?.news ?? [];
  return {
    news: raw.filter((e) => isNewsArchChannel(e.channel)).length,
    all: deduplicatedAllArchiveNews.value.length,
    chat: raw.filter((e) => isChatArchChannel(e.channel)).length,
  };
});

const filteredArchivedNews = computed<MatchNewsEntry[]>(() => {
  const raw = matchDetail.value?.news ?? [];
  let list: MatchNewsEntry[];
  if (archiveNewsFilter.value === 'news') {
    list = raw.filter((e) => isNewsArchChannel(e.channel));
  } else if (archiveNewsFilter.value === 'chat') {
    list = raw.filter((e) => isChatArchChannel(e.channel));
  } else {
    list = deduplicatedAllArchiveNews.value;
  }
  return archiveReverseOrder.value ? [...list].reverse() : list;
});

const groupedArchivedNews = computed(() => groupNewsEventsByDay(filteredArchivedNews.value));

const winnerPageButtons = computed(() => {
  const total = archiveTotal.value;
  const pages = Math.ceil(total / archiveLimit);
  const out: Array<{ offset: number; label: string }> = [];
  for (let i = 0; i < Math.min(pages, 12); i++) {
    const off = i * archiveLimit;
    const from = off + 1;
    const to = Math.min(total, off + archiveLimit);
    out.push({ offset: off, label: `${from}~${to}` });
  }
  return out;
});

function canShowWinnerInfo(m: MatchArchiveSummary): boolean {
  return m.hasWinnerInfo && m.winMode !== 1 && m.winMode !== 4 && m.winMode !== 6;
}

function canShowMatchNews(m: MatchArchiveSummary): boolean {
  return m.winMode !== 4 && (m.hasNewsLog || m.winMode !== 0);
}

async function loadWinnersPage(offset = 0): Promise<void> {
  loadingWinners.value = true;
  try {
    const res = await apiMatchesArchive(archiveLimit, offset);
    archiveMatches.value = res.matches ?? [];
    archiveTotal.value = res.total ?? 0;
    archiveOffset.value = res.offset ?? offset;
  } catch {
    archiveMatches.value = [];
  } finally {
    loadingWinners.value = false;
  }
}

async function loadMatchDetailById(id: number): Promise<void> {
  if (!id || id <= 0) {
    matchDetail.value = null;
    return;
  }
  loadingDetail.value = true;
  detailError.value = '';
  try {
    matchDetail.value = await apiMatchDetail(id);
  } catch (e: any) {
    detailError.value = e?.message || '读取历史对局详情失败';
    matchDetail.value = null;
  } finally {
    loadingDetail.value = false;
  }
}

async function openArchiveReportByMatchId(id: number): Promise<void> {
  if (!id || id <= 0) return;
  try {
    const det = matchDetail.value?.match?.id === id ? matchDetail.value : await apiMatchDetail(id);
    if (!det?.winners?.length) return;
    reportModalDetail.value = det;
    reportModalWinnerIdx.value = 0;
  } catch {
    // ignore transient load failure
  }
}

function openArchiveReportFromDetail(winner: WinnerActorSnapshot | null): void {
  const det = matchDetail.value;
  if (!det?.winners?.length) return;
  reportModalDetail.value = det;
  const idx = winner ? det.winners.findIndex((w) => w.actorId === winner.actorId && w.name === winner.name) : 0;
  reportModalWinnerIdx.value = idx >= 0 ? idx : 0;
}

function cycleArchiveReportWinner(): void {
  if (reportModalWinners.value.length <= 1) return;
  reportModalWinnerIdx.value = (reportModalWinnerIdx.value + 1) % reportModalWinners.value.length;
}

function closeArchiveReport(): void {
  reportModalDetail.value = null;
  reportModalWinnerIdx.value = 0;
}

async function saveArchiveManifesto(text: string): Promise<string> {
  const det = reportModalDetail.value;
  if (!props.token || !det) throw new Error('请先登录后再保存胜者宣言');
  const res = await apiUpdateMatchManifesto(props.token, det.match.id, text);
  const target = det.winners[reportModalWinnerIdx.value] ?? det.winners[0];
  if (target) {
    target.manifesto = res.manifesto;
    if (!target.motto) target.motto = res.manifesto;
  }
  if (reportModalWinnerIdx.value === 0) {
    det.match.winnerMotto = res.manifesto;
    const row = archiveMatches.value.find((m) => m.id === det.match.id);
    if (row) row.winnerMotto = res.manifesto;
  }
  return res.manifesto;
}

function syncWinnerView(): void {
  if ((winnerCmd.value === 'info' || winnerCmd.value === 'news') && winnerGnum.value > 0) {
    void loadMatchDetailById(winnerGnum.value);
  } else {
    matchDetail.value = null;
    void loadWinnersPage(archiveOffset.value);
  }
}

watch(
  [winnerCmd, winnerGnum],
  () => {
    syncWinnerView();
  },
  { immediate: true },
);
</script>
