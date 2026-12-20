<template>
  <div v-if="!isNeoUi" class="subtitle">幸存者一览</div>

  <!-- Controls Toolbar -->
  <div :class="isNeoUi ? 'neo-dossier-toolbar text-left' : 'flex flex-wrap justify-center items-center gap-2 text-xs'">
    <div class="flex flex-wrap items-center gap-2 text-xs">
      <button
        type="button"
        class="dts-classic-btn"
        :class="{ 'dts-tab-active': aliveQueryMode === 'last' }"
        @click="setAliveMode('last')"
      >
        显示前 50 名
      </button>
      <button
        type="button"
        class="dts-classic-btn"
        :class="{ 'dts-tab-active': aliveQueryMode === 'all' }"
        @click="setAliveMode('all')"
      >
        显示全部幸存者
      </button>
    </div>

    <div class="flex flex-wrap items-center gap-2 text-xs">
      <label :class="isNeoUi ? 'inline-flex items-center gap-1.5 text-[#4d463c] cursor-pointer select-none' : 'inline-flex items-center gap-1 cursor-pointer grey'">
        <input v-model="autoRefreshAlive" type="checkbox" class="accent-[#881337]" />
        <span>5秒自动同步</span>
      </label>
      <button
        type="button"
        :class="isNeoUi ? 'neo-dossier-btn !h-7 !px-3' : 'dts-classic-btn'"
        :disabled="loadingAlive"
        @click="loadRoomAlive"
      >
        {{ loadingAlive ? '同步中...' : '刷新名单' }}
      </button>
    </div>
  </div>

  <!-- Room Summary + Phase Tags -->
  <div
    v-if="aliveData"
    :class="isNeoUi ? 'p-2.5 bg-[#f6f1e6] border-[1.5px] border-[#23201c] flex flex-wrap items-center justify-between gap-2 text-xs' : 'p-2.5 border border-[#2c3342] bg-[#0b0e14] flex flex-wrap items-center justify-between gap-2 text-xs'"
  >
    <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
      <span>
        房间 <strong class="yellow">{{ aliveData.room.name }}</strong>
        <span class="grey ml-1">({{ roomModeChineseLabel(aliveData.room.mode) }})</span>
      </span>
      <span>
        当前存活 <strong class="lime font-mono">{{ aliveData.totalAlive }}</strong> 人
        <span class="grey mx-1">/</span>
        已激活 <strong class="clan font-mono">{{ aliveData.room.validPlayers }}</strong>
        <span class="grey mx-1">/</span>
        死亡 <strong class="red font-mono">{{ aliveData.room.deadPlayers }}</strong>
      </span>
      <span class="font-mono grey">
        {{ aliveData.room.restrictStage }}/{{ aliveData.room.maxRestrictStages }}禁 · {{ aliveData.room.weatherName }}
      </span>
    </div>

    <div v-if="aliveData.duel || aliveData.combo" class="flex flex-wrap items-center gap-1.5">
      <span v-if="aliveData.duel" :class="isNeoUi ? 'neo-dossier-zone-red !m-0' : 'red b'">死斗模式 · 队伍已隐藏</span>
      <span v-else-if="aliveData.combo" :class="isNeoUi ? 'neo-dossier-zone-amb !m-0' : 'yellow b'">连斗阶段 · 队伍已隐藏</span>
    </div>
  </div>

  <!-- 切糕刚不灵 & 切糕点外卖 -->
  <AliveQiegaoPanel
    v-if="aliveData?.gamble"
    :room-id="roomId"
    :room="aliveData.room"
    :players="aliveData.players"
    :gamble="aliveData.gamble"
    :sponsor-open="aliveData.sponsorOpen"
    @refresh-alive="loadRoomAlive"
  />

  <!-- Survivors Table -->
  <div :class="isNeoUi ? 'neo-dossier-ledger-wrap' : 'overflow-x-auto'">
    <table class="dts-table w-full text-xs">
      <thead>
        <tr>
          <td class="b1 whitespace-nowrap" style="width: 44px;">#</td>
          <td class="b1 whitespace-nowrap" style="width: 76px;">头像</td>
          <td class="b1 whitespace-nowrap">参展者 / 性别 / 状态</td>
          <td class="b1 whitespace-nowrap">头衔</td>
          <td class="b1 whitespace-nowrap">等级 / 社团</td>
          <td class="b1 whitespace-nowrap">击杀</td>
          <td class="b1 whitespace-nowrap">当前金钱</td>
          <td v-if="!aliveData?.teamsHidden" class="b1 whitespace-nowrap">所属队伍</td>
          <td class="b1 whitespace-nowrap">存活时长</td>
          <td class="b1 whitespace-nowrap">生涯胜率</td>
          <td class="b1 min-w-[160px]">口头禅 / 留言</td>
        </tr>
      </thead>
      <tbody>
        <tr v-if="aliveError">
          <td class="b3 red py-6" :colspan="aliveData?.teamsHidden ? 10 : 11">{{ aliveError }}</td>
        </tr>
        <tr v-else-if="loadingAlive && !aliveData">
          <td class="b3 yellow py-8" colspan="11">正在同步当前幸存者名单...</td>
        </tr>
        <tr v-else-if="!(aliveData?.players?.length)">
          <td class="b3 grey py-8" :colspan="aliveData?.teamsHidden ? 10 : 11">
            当前房间暂无存活参战者。
          </td>
        </tr>
        <tr v-for="(p, idx) in aliveData?.players ?? []" :key="p.actorId">
          <td class="b2 font-mono whitespace-nowrap">{{ idx + 1 }}</td>
          <td class="b3 text-center">
            <img
              :src="`/img/${p.avatar || (p.gender === 'm' ? 'm_0.gif' : 'f_0.gif')}`"
              :alt="p.displayName"
              class="w-[64px] min-w-[64px] h-[38px] object-cover mx-auto border border-[#495264] bg-[#090c11]"
            />
          </td>
          <td class="b3 text-left whitespace-nowrap">
            <div class="flex flex-wrap items-center gap-1.5">
              <button
                v-if="p.username || p.userId"
                type="button"
                class="evergreen b underline hover:opacity-80 cursor-pointer"
                @click="openPlayerProfile(p.username || p.displayName)"
              >{{ p.displayName }}</button>
              <span v-else class="b text-slate-100">{{ p.displayName }}</span>
              <span class="grey text-[11px]">({{ p.gender === 'm' ? '男' : '女' }})</span>
              <span :class="afkStateBadgeClass(p.afkState)">{{ afkStateLabel(p.afkState) }}</span>
            </div>
          </td>
          <td class="b3 whitespace-nowrap">
            <TitleBadge
              v-if="p.activeTitle || p.activeTitleId"
              :title-id="p.activeTitleId"
              :name="p.activeTitle"
              :css-class="p.activeTitleCss"
            />
            <span v-else class="grey">参展者</span>
          </td>
          <td class="b3 whitespace-nowrap">
            <span class="font-mono yellow b">Lv.{{ p.level }}</span>
            <span class="grey ml-1.5">{{ p.clubName || '无社团' }}</span>
          </td>
          <td class="b3 font-mono red b whitespace-nowrap">{{ p.kills }}</td>
          <td class="b3 font-mono gold whitespace-nowrap">{{ p.money }} 元</td>
          <td v-if="!aliveData?.teamsHidden" class="b3 whitespace-nowrap">
            <span v-if="p.teamName" class="clan">{{ p.teamName }}</span>
            <span v-else class="grey">无</span>
          </td>
          <td class="b3 font-mono whitespace-nowrap">{{ formatHMSDuration(p.survivalSec) }}</td>
          <td class="b3 font-mono whitespace-nowrap">
            <template v-if="p.validGames > 0">
              <span class="lime">{{ p.winRatePct.toFixed(1) }}%</span>
              <span class="grey text-[11px] ml-1">({{ p.winGames }}/{{ p.validGames }})</span>
            </template>
            <span v-else class="grey">-</span>
          </td>
          <td class="b3 text-left max-w-[260px]">
            <span v-if="p.motto" class="text-slate-100 break-words">{{ p.motto }}</span>
            <span v-else class="grey">-</span>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { apiRoomAlive } from '../../game/api';
import { formatHMSDuration, roomModeChineseLabel } from '../../game/archiveMeta';
import type { RoomAliveResponse, RoomSummary } from '../../game/types';
import { isNeoUi } from '../../game/uiTheme';
import TitleBadge from '../TitleBadge.vue';
import AliveQiegaoPanel from './AliveQiegaoPanel.vue';
import { openPlayerProfile } from './statusHelpers';

const props = defineProps<{
  roomId: string;
  room: RoomSummary | null;
  refreshKey: number;
}>();

const emit = defineEmits<{
  (e: 'room-updated', room: RoomSummary): void;
  (e: 'refresh-room'): void;
}>();

const aliveQueryMode = ref<'last' | 'all'>('last');
const aliveData = ref<RoomAliveResponse | null>(null);
const loadingAlive = ref(false);
const aliveError = ref('');
const autoRefreshAlive = ref(true);
const recoveringRoom = ref(false);
let alivePollTimer: number | null = null;

const isQuickRoom = computed(() =>
  Boolean(props.room && props.room.mode !== 'standard' && !props.room.permanent),
);

function afkStateLabel(state: string): string {
  if (state === 'disconnected') return '离线重连';
  if (state === 'away') return '大厅暂离';
  return '在线';
}

function afkStateBadgeClass(state: string): string {
  if (isNeoUi.value) {
    if (state === 'disconnected') return 'neo-dossier-state-pill is-offline';
    if (state === 'away') return 'neo-dossier-state-pill is-away';
    return 'neo-dossier-state-pill is-online';
  }
  if (state === 'disconnected') return 'red text-[10px]';
  if (state === 'away') return 'yellow text-[10px]';
  return 'lime text-[10px]';
}

async function loadRoomAlive(): Promise<void> {
  if (!props.roomId) return;
  loadingAlive.value = true;
  aliveError.value = '';
  try {
    const res = await apiRoomAlive(props.roomId, aliveQueryMode.value);
    recoveringRoom.value = false;
    if (res.room?.id) {
      emit('room-updated', res.room);
    }
    aliveData.value = res;
  } catch (e: any) {
    if (!recoveringRoom.value && isQuickRoom.value) {
      recoveringRoom.value = true;
      emit('refresh-room');
      return;
    }
    aliveError.value = e?.message || '读取当前幸存者名单失败';
  } finally {
    loadingAlive.value = false;
  }
}

function setAliveMode(nextMode: 'last' | 'all'): void {
  aliveQueryMode.value = nextMode;
  void loadRoomAlive();
}

watch(
  [() => props.roomId, () => props.refreshKey],
  ([nextId], [prevId]) => {
    if (nextId !== prevId) {
      recoveringRoom.value = false;
    }
    if (nextId) {
      void loadRoomAlive();
    }
  },
  { immediate: true },
);

onMounted(() => {
  alivePollTimer = window.setInterval(() => {
    if (autoRefreshAlive.value && props.roomId) {
      void loadRoomAlive();
    }
  }, 5000);
});

onBeforeUnmount(() => {
  if (alivePollTimer !== null) {
    window.clearInterval(alivePollTimer);
    alivePollTimer = null;
  }
});
</script>
