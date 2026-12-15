<template>
  <!-- NEO DOSSIER MODE: Physical Square Electronic Radar Resting Over Report -->
  <div v-if="isNeoUi" class="neo-dossier-map-layout">
    <!-- Left: 3D Square Electronic Radar Terminal -->
    <div class="neo-dossier-radar-stage">
      <div class="neo-dossier-radar-screen">
        <div class="neo-dossier-radar-hud-top">
          <div class="flex items-center gap-2 min-w-0 truncate">
            <span class="text-[#4ade80] font-bold">● RADAR LIVE</span>
            <span class="text-slate-400 truncate">
              {{ room ? `${room.name} · ${room.restrictStage}禁 · ${room.weatherName}` : '等待遥测信号' }}
            </span>
          </div>
          <span class="text-[#5eead4] shrink-0">开放 {{ openRoomMapsCount }}/{{ roomMaps.length }}</span>
        </div>

        <div class="flex-1 min-h-0 relative flex items-center justify-center">
          <div v-if="loadingMaps" class="text-center text-[#86efac] font-mono text-xs">
            正在同步战区雷达阵列...
          </div>
          <ChessboardMap
            v-else-if="roomMaps.length > 0"
            :maps="roomMaps"
            :interactive="false"
            :square="true"
            :hide-chrome="true"
            :inspectable="true"
            @inspect="onInspectMap"
          />
          <div v-else class="text-center text-slate-400 font-mono text-xs">
            暂无雷达信号。
          </div>
        </div>

        <div class="neo-dossier-radar-hud-bot">
          <div class="flex items-center gap-2.5 truncate">
            <span class="inline-flex items-center gap-1 text-[#7dff7d]">
              <span class="inline-block w-2 h-2 bg-[#173628] border border-[#4ade80]/80"></span>安全区
            </span>
            <span class="inline-flex items-center gap-1 text-[#ffea33]">
              <span class="inline-block w-2 h-2 bg-[#4d3b07] border border-dashed border-amber-300"></span>下轮禁
            </span>
            <span class="inline-flex items-center gap-1 text-[#ff6b6b]">
              <span class="inline-block w-2 h-2 bg-[#380a10] border border-rose-500"></span>已禁
            </span>
          </div>
          <span class="text-slate-400 shrink-0 hidden sm:inline">悬停或点击方格锁定档案</span>
        </div>
      </div>

      <img
        class="neo-dossier-radar-bezel"
        src="/assets/ui/dossier/radar_terminal_frame.webp"
        alt=""
        aria-hidden="true"
      />
    </div>

    <!-- Right: Printed Archival Paper Report & Clipped Sector Card -->
    <aside class="space-y-4">
      <section class="neo-dossier-sec">
        <div class="neo-dossier-sec-title">
          <span class="neo-dossier-sec-mark">当前观测战区</span>
          <button type="button" class="neo-dossier-btn !h-7 !px-2.5" @click="emit('refresh-room')">
            刷新态势
          </button>
        </div>
        <div class="space-y-2.5">
          <div class="flex flex-wrap items-center gap-2 p-2 bg-[#fdfbf6] border border-[#23201c] text-[12px]">
            <span class="neo-dossier-chip" :class="{ '!border-[#b45309] !bg-[#fef3c7] !text-[#92400e]': isQuickRoom }">
              {{ room ? mapRoomModeBadge(room.mode) : '大房间' }}
            </span>
            <strong class="text-[#1e1b18] truncate flex-1 min-w-0">{{ room?.name || '公共大房间 · 常磐全图模式' }}</strong>
            <span class="text-[11px] font-mono text-[#6a6154]">{{ roomSourceLabel }}</span>
          </div>
          <table class="neo-dossier-table">
            <tbody>
              <tr>
                <th style="width: 88px;">禁区 / 天气</th>
                <td>
                  <strong class="font-mono text-[#9a3412]">
                    {{ room ? `${room.restrictStage}/${room.maxRestrictStages}禁` : '-' }}
                  </strong>
                  <span class="mx-1.5 text-[#766d60]">·</span>
                  <span class="text-[#1e1b18]">{{ room?.weatherName || '-' }}</span>
                </td>
              </tr>
              <tr>
                <th>区域封锁</th>
                <td class="font-mono">
                  已禁 <strong class="text-[#b91c1c]">{{ room?.restrictedCount ?? '-' }}</strong>
                  / {{ room?.totalMaps ?? '-' }} 区
                </td>
              </tr>
              <tr>
                <th>参战态势</th>
                <td class="font-mono">
                  存活 <strong class="text-[#166534]">{{ room?.alivePlayers ?? 0 }}</strong>
                  / 激活 {{ room?.validPlayers ?? 0 }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <section v-if="inspectedMap" class="neo-dossier-idcard">
        <svg class="neo-dossier-clip-behind" viewBox="0 0 28 54" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
          <path d="M8 14 V40 C8 46 20 46 20 40 V10 C20 3 6 3 6 10 V28" stroke="#52525b" stroke-width="2.8" stroke-linecap="round" />
        </svg>
        <svg class="neo-dossier-clip-on" viewBox="0 0 28 54" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
          <defs>
            <linearGradient id="neo-dossier-map-clip-chrome" x1="0" y1="0" x2="1" y2="1">
              <stop offset="0%" stop-color="#f8fafc" />
              <stop offset="35%" stop-color="#9ca3af" />
              <stop offset="68%" stop-color="#f1f5f9" />
              <stop offset="100%" stop-color="#3f3f46" />
            </linearGradient>
          </defs>
          <path d="M6 17 V36 C6 41 18 41 18 36 V13 C18 9 11 9 11 13 V32" stroke="url(#neo-dossier-map-clip-chrome)" stroke-width="2.8" stroke-linecap="round" />
        </svg>
        <div class="neo-dossier-idcard-tag">SECTOR // {{ inspectedMap.gridCoord || `#${inspectedMap.id}` }}</div>

        <div class="flex items-start gap-3 mt-2.5">
          <img
            :src="`/img/location/${inspectedMap.id}.jpg`"
            :alt="inspectedMap.name"
            class="w-24 h-16 object-cover border-[1.5px] border-[#23201c] bg-[#ece5d6] shrink-0"
          />
          <div class="min-w-0 flex-1 space-y-1">
            <div class="font-bold text-[15px] text-[#1e1b18] truncate" style="font-family: var(--dossier-font-head);">
              [{{ inspectedMap.id }}] {{ inspectedMap.name }}
            </div>
            <div class="flex flex-wrap items-center gap-1">
              <span v-if="inspectedMap.restricted" class="neo-dossier-zone-red !m-0">已封闭禁区</span>
              <span v-else-if="inspectedMap.nextRestricted" class="neo-dossier-zone-amb !m-0">下轮预告禁区</span>
              <span v-else class="neo-dossier-chip !border-[#166534] !text-[#166534] !bg-[#dcfce7]">开放安全区</span>
              <span v-if="inspectedMap.isShop" class="neo-dossier-chip">商店</span>
              <span v-if="inspectedMap.id === 34" class="neo-dossier-chip">英灵殿</span>
            </div>
          </div>
        </div>

        <p class="mt-2.5 mb-2 text-[12px] leading-relaxed text-[#1e1b18] border-t border-dashed border-[#c6beae] pt-2">
          {{ inspectedMap.description || '暂无该区域的详细地形记录。' }}
        </p>

        <div class="flex items-center justify-between text-[11px] font-mono text-[#4d463c] pt-1 border-t border-[#d4cbb9]">
          <span>坐标网格：{{ inspectedMap.gridCoord || '-' }}</span>
          <span>活动 NPC：{{ inspectedMap.npcCount }}</span>
        </div>
      </section>

      <section class="neo-dossier-sec !mb-0">
        <div class="neo-dossier-sec-title">
          <span class="neo-dossier-sec-mark">禁区态势摘要</span>
        </div>
        <div class="space-y-2 text-[12px]">
          <div>
            <div class="text-[11px] text-[#766d60] mb-1">已封闭禁区：</div>
            <div v-if="restrictedRoomMaps.length">
              <span v-for="m in restrictedRoomMaps" :key="m.id" class="neo-dossier-zone-red">{{ m.name }}</span>
            </div>
            <span v-else class="text-[#766d60]">暂无已封闭区域</span>
          </div>
          <div>
            <div class="text-[11px] text-[#766d60] mb-1">下轮预告禁区：</div>
            <template v-if="upcomingRoomMaps.length">
              <div>
                <span v-for="m in upcomingRoomMaps" :key="m.id" class="neo-dossier-zone-amb">{{ m.name }}</span>
              </div>
            </template>
            <span v-else class="text-[#766d60]">无待封闭预告</span>
          </div>
        </div>
      </section>
    </aside>
  </div>

  <!-- CLASSIC MODE: Original Map Table (Preserved) -->
  <template v-else>
    <div class="subtitle">虚拟幻境 · 实时地图封禁与分布状态</div>

    <div class="flex flex-wrap justify-center items-center gap-2 text-xs">
      <button type="button" class="dts-classic-btn" @click="emit('refresh-room')">刷新状态</button>
    </div>

    <div class="overflow-x-auto">
      <table class="dts-table w-full">
        <tbody>
          <tr>
            <td class="b1">
              房间概况: <span class="yellow">{{ room?.name || roomId }}</span>
              <span class="clan ml-2">{{ room ? `${room.restrictStage}/${room.maxRestrictStages}禁 · ${room.weatherName}` : '' }}</span>
              <span class="grey ml-2">({{ room ? `${room.restrictedCount}/${room.totalMaps} 区封闭` : '-' }})</span>
            </td>
          </tr>
          <tr>
            <td class="b3 p-3 text-left">
              <div v-if="loadingMaps" class="py-6 text-center yellow text-xs">正在读取实时棋盘地图分布...</div>
              <ChessboardMap v-else-if="roomMaps.length > 0" :maps="roomMaps" :interactive="false" :compact="false" />
              <div v-else class="py-6 text-center grey text-xs">暂无地图分布数据。</div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </template>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import ChessboardMap from '../ChessboardMap.vue';
import { apiRoomMaps } from '../../game/api';
import type { MapListEntry, RoomSummary } from '../../game/types';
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

const roomMaps = ref<MapListEntry[]>([]);
const loadingMaps = ref(false);
const inspectedMap = ref<MapListEntry | null>(null);
const recoveringRoom = ref(false);

const openRoomMapsCount = computed(() => roomMaps.value.filter((m) => !m.restricted).length);
const restrictedRoomMaps = computed(() => roomMaps.value.filter((m) => m.restricted));
const upcomingRoomMaps = computed(() => roomMaps.value.filter((m) => !m.restricted && m.nextRestricted));

function onInspectMap(m: MapListEntry | null): void {
  inspectedMap.value = m;
}

async function loadRoomMaps(): Promise<void> {
  if (!props.roomId) return;
  loadingMaps.value = true;
  try {
    const res = await apiRoomMaps(props.roomId);
    recoveringRoom.value = false;
    if (res.room?.id) {
      emit('room-updated', res.room);
    }
    roomMaps.value = res.maps ?? [];
  } catch {
    if (!recoveringRoom.value && props.isQuickRoom) {
      recoveringRoom.value = true;
      emit('refresh-room');
      return;
    }
    roomMaps.value = [];
  } finally {
    loadingMaps.value = false;
  }
}

watch(
  [() => props.roomId, () => props.refreshKey],
  ([nextId], [prevId]) => {
    if (nextId !== prevId) {
      inspectedMap.value = null;
      recoveringRoom.value = false;
    }
    if (nextId) {
      void loadRoomMaps();
    }
  },
  { immediate: true },
);
</script>
