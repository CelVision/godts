<template>
  <!-- NEO DOSSIER MODE: Crimzonnews Telegraph Wire + Right Telemetry & Restricted Dossier -->
  <div v-if="isNeoUi" class="space-y-4 text-left">
    <!-- Press Masthead Strip -->
    <div class="neo-dossier-wire-masthead">
      <div class="flex items-start gap-3 flex-1 min-w-[260px]">
        <img
          src="/img/Crimzonnews.gif"
          alt="金龙通讯社进行状况"
          class="h-12 w-auto object-contain border border-[#23201c] bg-[#161412] shrink-0"
          @error="($event.target as HTMLImageElement).style.display = 'none'"
        />
        <div class="space-y-1 min-w-0">
          <div class="flex flex-wrap items-center gap-2">
            <span class="font-bold text-[14px] text-[#881337]" style="font-family: var(--dossier-font-head);">
              金龙通讯社 · 实时战局电文
            </span>
            <span
              v-if="newsData?.extra"
              class="neo-dossier-stamp !text-[11px] !py-0 !px-2"
              :class="'is-' + newsData.extra.stampTone"
            >
              {{ newsData.extra.stamp }}
            </span>
          </div>
          <p class="text-[12px] leading-relaxed text-[#166534] m-0">
            {{ newsData?.newsNotice || '“各位仍在努力奋战，真不错啊。就继续为了「我们」和「你们自己」战斗吧！以下是到现在为止的游戏状况。请各位再接再厉。”' }}
          </p>
        </div>
      </div>

      <div class="flex items-center gap-2 shrink-0">
        <label class="inline-flex items-center gap-1.5 text-[12px] text-[#4d463c] cursor-pointer select-none">
          <input v-model="autoRefreshNews" type="checkbox" class="accent-[#881337]" />
          <span>5秒自动同步</span>
        </label>
        <button type="button" class="neo-dossier-btn !h-8 !px-3" :disabled="loadingNews" @click="loadRoomNews(false)">
          {{ loadingNews ? '同步中...' : '立即同步' }}
        </button>
      </div>
    </div>

    <div class="neo-dossier-news-layout">
      <!-- Left: Editorial Telegraph Feed + Mode & Category Controls -->
      <div class="space-y-3 min-w-0">
        <!-- Mode Tabs (Legacy 3-Mode Parity) + Category Filter -->
        <div class="p-3 bg-[#f6f1e6] border-[1.5px] border-[#23201c] space-y-2.5">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex flex-wrap gap-1.5">
              <button
                type="button"
                class="dts-classic-btn"
                :class="{ 'dts-tab-active': newsQueryMode === 'last' }"
                @click="setNewsMode('last')"
              >
                最新 50 条战况 ({{ newsData?.counts?.news ?? 0 }})
              </button>
              <button
                type="button"
                class="dts-classic-btn"
                :class="{ 'dts-tab-active': newsQueryMode === 'all' }"
                @click="setNewsMode('all')"
              >
                全部战况电文 ({{ newsData?.counts?.news ?? 0 }})
              </button>
              <button
                type="button"
                class="dts-classic-btn"
                :class="{ 'dts-tab-active': newsQueryMode === 'chat' }"
                @click="setNewsMode('chat')"
              >
                公屏聊天与遗言 ({{ newsData?.counts?.chat ?? 0 }})
              </button>
            </div>

            <span class="font-mono text-[11px] text-[#5c5448]">
              匹配 {{ newsData?.totalCount ?? 0 }} · 显示 {{ filteredLiveNews.length }} 条
            </span>
          </div>

          <div v-if="newsQueryMode !== 'chat'" class="flex flex-wrap items-center gap-1.5 pt-2 border-t border-dashed border-[#c8bfad]">
            <span class="text-[11px] font-mono text-[#6a6154] mr-1">FILTER //</span>
            <button
              v-for="tab in newsTabs"
              :key="tab.key"
              type="button"
              class="dts-classic-btn !py-0.5 !px-2.5 !text-[11.5px]"
              :class="{ 'dts-tab-active': newsKindFilter === tab.key }"
              @click="setNewsKindFilter(tab.key)"
            >
              {{ tab.label }}
              <span v-if="newsTabCount(tab.key) !== null" class="opacity-80 font-mono ml-0.5">
                ({{ newsTabCount(tab.key) }})
              </span>
            </button>
          </div>
        </div>

        <!-- Date-Grouped Telegraph Feed -->
        <div class="neo-dossier-wire-feed">
          <div v-if="newsError" class="py-6 text-center text-[#b91c1c] font-bold text-[12.5px]">
            {{ newsError }}
          </div>
          <div v-else-if="!filteredLiveNews.length" class="py-10 text-center text-[#6a6154] text-[12.5px]">
            当前筛选条件下暂无战况电文。
          </div>
          <div v-else class="space-y-4">
            <div v-for="grp in groupedLiveNews" :key="grp.dayLabel">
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
      </div>

      <!-- Right: Clipped Room Telemetry + Legacy AreaInfo Restrictions -->
      <aside class="space-y-4">
        <section class="neo-dossier-idcard">
          <svg class="neo-dossier-clip-behind" viewBox="0 0 28 54" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
            <path d="M8 14 V40 C8 46 20 46 20 40 V10 C20 3 6 3 6 10 V28" stroke="#52525b" stroke-width="2.8" stroke-linecap="round" />
          </svg>
          <svg class="neo-dossier-clip-on" viewBox="0 0 28 54" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
            <defs>
              <linearGradient id="neo-dossier-news-clip-chrome" x1="0" y1="0" x2="1" y2="1">
                <stop offset="0%" stop-color="#f8fafc" />
                <stop offset="35%" stop-color="#9ca3af" />
                <stop offset="68%" stop-color="#f1f5f9" />
                <stop offset="100%" stop-color="#3f3f46" />
              </linearGradient>
            </defs>
            <path d="M6 17 V36 C6 41 18 41 18 36 V13 C18 9 11 9 11 13 V32" stroke="url(#neo-dossier-news-clip-chrome)" stroke-width="2.8" stroke-linecap="round" />
          </svg>
          <div class="neo-dossier-idcard-tag">TELEMETRY // LIVE MONITOR</div>

          <div class="mt-1 space-y-2.5">
            <div class="pl-9 space-y-1">
              <div class="text-[11px] font-mono text-[#6a6154]">当前观测战区（{{ roomSourceLabel }}）</div>
              <div class="flex flex-wrap items-center gap-1.5">
                <span class="neo-dossier-chip" :class="{ '!border-[#b45309] !bg-[#fef3c7] !text-[#92400e]': isQuickRoom }">
                  {{ room ? mapRoomModeBadge(room.mode) : '大房间' }}
                </span>
                <strong class="text-[13px] text-[#1e1b18] break-words">{{ room?.name || '公共大房间 · 常磐全图模式' }}</strong>
              </div>
            </div>

            <table v-if="newsData" class="neo-dossier-table">
              <tbody>
                <tr>
                  <th style="width: 84px;">当前时间</th>
                  <td class="font-mono text-[#166534]">{{ nowClockLabel }}</td>
                </tr>
                <tr>
                  <th>已进行</th>
                  <td class="font-mono">{{ formatHMSDuration(newsData.room.elapsedSec) }}</td>
                </tr>
                <tr>
                  <th>禁区阶段</th>
                  <td class="font-mono">
                    <strong class="text-[#9a3412]">{{ newsData.room.restrictStage }}/{{ newsData.room.maxRestrictStages }}禁</strong>
                    <span class="mx-1 text-[#766d60]">·</span>
                    <span>{{ newsData.room.phase === 'ended' ? '已结束' : `下禁 ${formatHMSDuration(newsData.room.nextRestrictSec)}` }}</span>
                  </td>
                </tr>
                <tr>
                  <th>当前天气</th>
                  <td class="font-bold text-[#0c4a6e]">{{ newsData.room.weatherName }}</td>
                </tr>
                <tr>
                  <th>参战人数</th>
                  <td class="font-mono">
                    存活 <strong class="text-[#166534]">{{ newsData.room.alivePlayers }}</strong>
                    / 激活 {{ newsData.room.validPlayers }}
                    / 死亡 <strong class="text-[#b91c1c]">{{ newsData.room.deadPlayers }}</strong>
                  </td>
                </tr>
              </tbody>
            </table>

            <div v-if="newsData && (newsData.duel || newsData.combo || newsData.hacked || newsData.room.phase === 'ended')" class="flex flex-wrap gap-1.5 pt-1">
              <span v-if="newsData.duel" class="neo-dossier-zone-red !m-0">死斗模式进行中</span>
              <span v-else-if="newsData.combo" class="neo-dossier-zone-amb !m-0">连斗阶段进行中</span>
              <span v-if="newsData.hacked" class="neo-dossier-chip !border-[#15803d] !text-[#15803d] !bg-[#dcfce7]">禁区已解除</span>
              <span v-if="newsData.room.phase === 'ended'" class="neo-dossier-zone-red !m-0">本局已于 {{ newsData.room.restrictStage }} 禁结束</span>
            </div>
          </div>
        </section>

        <!-- {template areainfo} Parity -->
        <section v-if="newsData" class="neo-dossier-sec !mb-0">
          <div class="neo-dossier-sec-title">
            <span class="neo-dossier-sec-mark">禁区推进通告</span>
          </div>
          <div class="space-y-2.5 text-[12px]">
            <div>
              <div class="text-[11px] font-bold text-[#166534] mb-1">现在的禁区是：</div>
              <div v-if="newsData.restrictedNames?.length">
                <span v-for="name in newsData.restrictedNames" :key="'r-' + name" class="neo-dossier-zone-red">{{ name }}</span>
              </div>
              <span v-else class="text-[#6a6154]">暂无禁区</span>
            </div>
            <div>
              <div class="text-[11px] font-bold text-[#166534] mb-1">下回的禁区是：</div>
              <template v-if="newsData.room.upcomingRestrictNames?.length">
                <div>
                  <span v-for="name in newsData.room.upcomingRestrictNames[0]" :key="'u-' + name" class="neo-dossier-zone-amb">{{ name }}</span>
                </div>
                <div v-if="newsData.room.upcomingRestrictNames.length > 1" class="text-[11px] text-[#6a6154] mt-1">
                  再下回：{{ newsData.room.upcomingRestrictNames[1]?.join('、') }}
                </div>
              </template>
              <span v-else class="text-[#6a6154]">无更多待封禁区域</span>
            </div>
          </div>
        </section>
      </aside>
    </div>
  </div>

  <!-- CLASSIC MODE: Original Dark Table + Legacy Crimzonnews Block (Preserved) -->
  <template v-else>
    <div class="subtitle">进行状况</div>

    <!-- Refresh Controls -->
    <div class="flex flex-wrap justify-center items-center gap-2 text-xs">
      <button type="button" class="dts-classic-btn" :disabled="loadingNews" @click="loadRoomNews(false)">
        {{ loadingNews ? '读取中...' : '立即刷新' }}
      </button>
      <label class="inline-flex items-center gap-1 cursor-pointer grey ml-1">
        <input v-model="autoRefreshNews" type="checkbox" />
        <span>5秒自动同步</span>
      </label>
    </div>

    <!-- Legacy Crimzonnews Header + Status Block -->
    <div class="dts-table w-full text-left">
      <div class="b3 p-3.5 text-left space-y-2.5">
        <div class="flex flex-wrap items-start gap-3">
          <img
            src="/img/Crimzonnews.gif"
            alt="进行状况播报"
            class="h-12 w-auto object-contain border border-[#3a4252] bg-[#0b0e14] shrink-0"
            @error="($event.target as HTMLImageElement).style.display = 'none'"
          />
          <div class="text-xs leading-relaxed flex-1 min-w-[220px] space-y-0.5">
            <div class="yellow b">金龙通讯社 · 进行状况</div>
            <div class="grey">{{ newsData?.newsNotice || '“各位仍在努力奋战，真不错啊。就继续为了「我们」和「你们自己」战斗吧！以下是到现在为止的游戏状况。请各位再接再厉。”' }}</div>
          </div>
        </div>

        <div
          v-if="newsData"
          class="p-2.5 border text-xs leading-relaxed space-y-1 bg-[#0b0e14] border-[#2c3342]"
        >
          <div class="flex flex-wrap items-center gap-x-4 gap-y-1">
            <span class="evergreen">当前时间：<b class="font-mono">{{ nowClockLabel }}</b></span>
            <span class="evergreen">房间进行：<b class="font-mono">{{ formatHMSDuration(newsData.room.elapsedSec) }}</b></span>
            <span class="evergreen">当前天气：<b class="clan">{{ newsData.room.weatherName }}</b></span>
            <span class="evergreen">
              禁区倒计时：<b class="yellow font-mono">{{ newsData.room.phase === 'ended' ? '本局已结束' : formatHMSDuration(newsData.room.nextRestrictSec) }}</b>
            </span>
            <span class="grey">
              存活 <b class="lime">{{ newsData.room.alivePlayers }}</b> / 激活 <b class="clan">{{ newsData.room.validPlayers }}</b> / 死亡 <b class="red">{{ newsData.room.deadPlayers }}</b>
            </span>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <span v-if="newsData.duel" class="red b">游戏已经进入死斗模式！</span>
            <span v-else-if="newsData.combo" class="yellow b">游戏已经进入连斗阶段！</span>
            <span v-if="newsData.hacked" class="evergreen b">（禁区已解除）</span>
            <span v-if="newsData.room.phase === 'ended'" class="red b">本局已于 {{ newsData.room.restrictStage }} 禁结束</span>
          </div>

          <!-- {template areainfo} Parity -->
          <div>
            <span class="evergreen b">现在的禁区是：</span>
            <span v-if="newsData.restrictedNames?.length" class="red">
              {{ newsData.restrictedNames.join(' ') }}
            </span>
            <span v-else class="grey">暂无禁区</span>
          </div>
          <div>
            <span class="evergreen b">下回的禁区是：</span>
            <template v-if="newsData.room.upcomingRestrictNames?.length">
              <span class="yellow">{{ newsData.room.upcomingRestrictNames[0]?.join(' ') }}</span>
              <span v-if="newsData.room.upcomingRestrictNames.length > 1" class="grey ml-2">
                （再下回：{{ newsData.room.upcomingRestrictNames[1]?.join(' ') }}）
              </span>
            </template>
            <span v-else class="grey">无更多待封禁区域</span>
          </div>
        </div>

        <!-- Legacy 3 Buttons + Category Sub-filter -->
        <div class="flex flex-wrap items-center justify-between gap-2 pt-1">
          <div class="flex flex-wrap gap-1.5">
            <button
              type="button"
              class="dts-classic-btn"
              :class="{ 'dts-tab-active b': newsQueryMode === 'last' }"
              @click="setNewsMode('last')"
            >
              显示最新的 50 条消息
            </button>
            <button
              type="button"
              class="dts-classic-btn"
              :class="{ 'dts-tab-active b': newsQueryMode === 'all' }"
              @click="setNewsMode('all')"
            >
              显示全部消息
            </button>
            <button
              type="button"
              class="dts-classic-btn"
              :class="{ 'dts-tab-active b': newsQueryMode === 'chat' }"
              @click="setNewsMode('chat')"
            >
              显示最新聊天记录
            </button>
          </div>

          <div v-if="newsQueryMode !== 'chat'" class="flex flex-wrap gap-1 text-[11px]">
            <button
              v-for="tab in newsTabs"
              :key="tab.key"
              type="button"
              class="dts-classic-btn"
              :class="{ 'dts-tab-active': newsKindFilter === tab.key }"
              @click="setNewsKindFilter(tab.key)"
            >
              {{ tab.label }}
            </button>
          </div>
        </div>

        <!-- Date-Grouped News Feed -->
        <div class="p-3 border max-h-[560px] overflow-y-auto text-xs leading-relaxed text-left bg-[#090c11] border-[#262c38]">
          <div v-if="newsError" class="red py-4 text-center">{{ newsError }}</div>
          <div v-else-if="!filteredLiveNews.length" class="grey py-6 text-center">
            当前分类下暂无战况记录。
          </div>
          <div v-else class="space-y-3">
            <div v-for="grp in groupedLiveNews" :key="grp.dayLabel" class="space-y-1">
              <div class="evergreen font-bold">{{ grp.dayLabel }}</div>
              <ul class="list-disc pl-5 space-y-0.5">
                <li v-for="ev in grp.items" :key="ev.seq">
                  <span class="font-mono text-slate-400">{{ formatNewsTimeHMS(ev.timestamp, ev.elapsedSec) }}，</span>
                  <span v-if="newsQueryMode === 'chat' || ev.channel === 'chat_public'" class="grey mr-1">[{{ newsKindBadgeLabel(ev) }}]</span>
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

        <div class="flex flex-wrap justify-between items-center text-[11px] grey pt-0.5">
          <span>共 {{ newsData?.totalCount ?? 0 }} 条匹配记录（当前显示 {{ filteredLiveNews.length }} 条）</span>
        </div>
      </div>
    </div>
  </template>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { apiRoomNews } from '../../game/api';
import {
  formatHMSDuration,
  formatNewsTimeHMS,
  groupNewsEventsByDay,
  newsDossierToneClass,
  newsKindBadgeLabel,
  newsKindColorClass,
} from '../../game/archiveMeta';
import type { MatchNewsEntry, RoomNewsSnapshot, RoomSummary } from '../../game/types';
import { isNeoUi } from '../../game/uiTheme';
import { mapRoomModeBadge } from './statusHelpers';

const props = defineProps<{
  roomId: string;
  room: RoomSummary | null;
  roomSourceLabel: string;
  isQuickRoom: boolean;
  refreshKey: number;
}>();

const emit = defineEmits<{
  (e: 'room-updated', room: RoomSummary): void;
  (e: 'refresh-room'): void;
}>();

const newsQueryMode = ref<'last' | 'all' | 'chat'>('last');
const newsKindFilter = ref<string>('all');
const autoRefreshNews = ref<boolean>(true);
const newsData = ref<RoomNewsSnapshot | null>(null);
const loadingNews = ref(false);
const newsError = ref('');
const nowClockMs = ref(Date.now());
const recoveringRoom = ref(false);
let newsPollTimer: number | null = null;
let clockTimer: number | null = null;

const newsTabs = [
  { key: 'all', label: '全部分类' },
  { key: 'area', label: '禁区推进' },
  { key: 'kill', label: '击杀/阵亡' },
  { key: 'item', label: '合成与道具' },
  { key: 'entry', label: '入场/组队' },
];

function newsTabCount(key: string): number | null {
  const c = newsData.value?.counts;
  if (!c) return null;
  if (key === 'all') return c.news ?? null;
  return c[key] ?? 0;
}

const nowClockLabel = computed(() => {
  const d = new Date(nowClockMs.value);
  return `${d.getMonth() + 1}月${d.getDate()}日 ${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}:${String(d.getSeconds()).padStart(2, '0')}`;
});

const filteredLiveNews = computed<MatchNewsEntry[]>(() => {
  const evs = newsData.value?.events ?? [];
  if (newsQueryMode.value === 'chat' || newsKindFilter.value === 'all') {
    return evs;
  }
  return evs.filter((e) => {
    if (newsKindFilter.value === 'entry') return e.kind === 'entry' || e.kind === 'team';
    if (newsKindFilter.value === 'item') return e.kind === 'item' || e.kind === 'story' || e.kind === 'notice';
    if (newsKindFilter.value === 'kill') return e.kind === 'kill' || e.kind === 'combat' || e.kind === 'ending';
    return e.kind === newsKindFilter.value;
  });
});

const groupedLiveNews = computed(() => groupNewsEventsByDay(filteredLiveNews.value));

async function loadRoomNews(incremental = false): Promise<void> {
  if (!props.roomId) return;
  const prev = newsData.value;
  const prevSeq = prev?.latestSeq ?? 0;
  const canIncremental =
    incremental &&
    prev !== null &&
    prev.room?.id === props.roomId &&
    prevSeq > 0 &&
    prev.queryMode === newsQueryMode.value &&
    (newsQueryMode.value === 'chat' || (prev.kindFilter || 'all') === newsKindFilter.value);

  if (!canIncremental) {
    loadingNews.value = true;
  }
  newsError.value = '';
  try {
    const delta = await apiRoomNews(props.roomId, newsQueryMode.value, {
      kind: newsQueryMode.value === 'chat' ? undefined : newsKindFilter.value,
      afterSeq: canIncremental ? prevSeq : undefined,
    });
    recoveringRoom.value = false;
    if (delta.room?.id) {
      emit('room-updated', delta.room);
    }

    if (canIncremental && prev) {
      if ((delta.latestSeq ?? 0) < prevSeq) {
        loadingNews.value = false;
        return loadRoomNews(false);
      }
      const cap = newsQueryMode.value === 'chat' ? 80 : newsQueryMode.value === 'all' ? 1000 : 50;
      const seen = new Set<number>();
      const merged: MatchNewsEntry[] = [];
      let newlyAdded = 0;
      for (const ev of delta.events ?? []) {
        if (seen.has(ev.seq)) continue;
        seen.add(ev.seq);
        merged.push(ev);
        if (!prev.events.some((pe) => pe.seq === ev.seq)) {
          newlyAdded++;
        }
      }
      for (const ev of prev.events ?? []) {
        if (seen.has(ev.seq)) continue;
        seen.add(ev.seq);
        merged.push(ev);
      }
      merged.sort((a, b) => b.seq - a.seq);
      const counts = delta.counts;
      let totalCount = prev.totalCount + newlyAdded;
      if (counts) {
        if (newsQueryMode.value === 'chat' && typeof counts.chat === 'number') {
          totalCount = counts.chat;
        } else if (newsQueryMode.value !== 'chat') {
          if (newsKindFilter.value === 'all' && typeof counts.news === 'number') {
            totalCount = counts.news;
          } else if (typeof counts[newsKindFilter.value] === 'number') {
            totalCount = counts[newsKindFilter.value];
          }
        }
      }
      newsData.value = {
        ...delta,
        totalCount,
        events: merged.slice(0, cap),
      };
    } else {
      newsData.value = delta;
    }
  } catch (e: any) {
    if (!recoveringRoom.value && props.isQuickRoom) {
      recoveringRoom.value = true;
      emit('refresh-room');
      return;
    }
    newsError.value = e?.message || '读取进行状况失败';
  } finally {
    loadingNews.value = false;
  }
}

function setNewsMode(nextMode: 'last' | 'all' | 'chat'): void {
  newsQueryMode.value = nextMode;
  void loadRoomNews(false);
}

function setNewsKindFilter(nextKind: string): void {
  newsKindFilter.value = nextKind;
  void loadRoomNews(false);
}

watch(
  [() => props.roomId, () => props.refreshKey],
  ([nextId], [prevId]) => {
    if (nextId !== prevId) {
      recoveringRoom.value = false;
    }
    if (nextId) {
      void loadRoomNews(false);
    }
  },
  { immediate: true },
);

onMounted(() => {
  clockTimer = window.setInterval(() => {
    nowClockMs.value = Date.now();
  }, 1000);

  newsPollTimer = window.setInterval(() => {
    if (autoRefreshNews.value && props.roomId) {
      void loadRoomNews(true);
    }
  }, 5000);
});

onBeforeUnmount(() => {
  if (newsPollTimer !== null) {
    window.clearInterval(newsPollTimer);
    newsPollTimer = null;
  }
  if (clockTimer !== null) {
    window.clearInterval(clockTimer);
    clockTimer = null;
  }
});
</script>
