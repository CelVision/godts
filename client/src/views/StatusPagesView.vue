<template>
  <div class="mx-auto space-y-4 pb-6" :class="isNeoUi && (mode === 'map' || mode === 'news' || mode === 'alive' || mode === 'winner' || mode === 'rank') ? '' : mode === 'winner' ? 'max-w-[1160px]' : 'max-w-[1040px]'">
    <!-- Unified 战场情报 Sub-Tabs + Auto-Detected Room Indicator (/map, /news, /alive) -->
    <template v-if="isIntelMode">
      <div v-if="isNeoUi" class="neo-dossier-intel-bar">
        <nav class="neo-dossier-intel-tabs" aria-label="战场情报子标签">
          <a
            href="/map"
            class="neo-dossier-intel-tab"
            :class="{ 'is-active': mode === 'map' }"
            @click.prevent="navigateTo('/map')"
          >战场地图</a>
          <a
            href="/news"
            class="neo-dossier-intel-tab"
            :class="{ 'is-active': mode === 'news' }"
            @click.prevent="navigateTo('/news')"
          >进行状况</a>
          <a
            href="/alive"
            class="neo-dossier-intel-tab"
            :class="{ 'is-active': mode === 'alive' }"
            @click.prevent="navigateTo('/alive')"
          >当前幸存</a>
        </nav>

        <div class="neo-dossier-intel-room" :class="{ 'is-quick': isQuickIntelRoom }">
          <span class="neo-dossier-intel-room-tag">
            {{ selectedRoom ? mapRoomModeBadge(selectedRoom.mode) : '大房间' }}
          </span>
          <strong class="text-[#1e1b18] truncate max-w-[260px]">
            {{ selectedRoom?.name || '公共大房间 · 常磐全图模式' }}
          </strong>
          <span class="text-[11px] font-mono text-[#6a6154]">({{ intelRoomSourceLabel }})</span>
        </div>
      </div>

      <div v-else class="space-y-2">
        <div class="overflow-x-auto">
          <table class="dts-table menutbl w-full min-w-[420px]">
            <tbody>
              <tr>
                <td class="b2">
                  <a href="/map" :class="{ 'is-active': mode === 'map' }" @click.prevent="navigateTo('/map')">
                    &gt;&gt; 战场地图
                  </a>
                </td>
                <td class="b2">
                  <a href="/news" :class="{ 'is-active': mode === 'news' }" @click.prevent="navigateTo('/news')">
                    &gt;&gt; 进行状况
                  </a>
                </td>
                <td class="b2">
                  <a href="/alive" :class="{ 'is-active': mode === 'alive' }" @click.prevent="navigateTo('/alive')">
                    &gt;&gt; 当前幸存
                  </a>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div class="flex flex-wrap items-center justify-center gap-2 text-xs grey">
          <span>当前观测房间:</span>
          <span class="clan b">[{{ selectedRoom ? mapRoomModeBadge(selectedRoom.mode) : '大房间' }}]</span>
          <span class="yellow b">{{ selectedRoom?.name || selectedRoomId }}</span>
          <span class="font-mono">({{ intelRoomSourceLabel }})</span>
        </div>
      </div>
    </template>

    <IntelMapTab
      v-if="mode === 'map'"
      :room-id="selectedRoomId"
      :room="selectedRoom"
      :room-source-label="intelRoomSourceLabel"
      :is-quick-room="isQuickIntelRoom"
      :refresh-key="refreshKey"
      @room-updated="syncRoomInList"
      @refresh-room="loadOverview(true)"
    />
    <IntelNewsTab
      v-else-if="mode === 'news'"
      :room-id="selectedRoomId"
      :room="selectedRoom"
      :room-source-label="intelRoomSourceLabel"
      :is-quick-room="isQuickIntelRoom"
      :refresh-key="refreshKey"
      @room-updated="syncRoomInList"
      @refresh-room="loadOverview(true)"
    />
    <IntelAliveTab
      v-else-if="mode === 'alive'"
      :room-id="selectedRoomId"
      :room="selectedRoom"
      :refresh-key="refreshKey"
      @room-updated="syncRoomInList"
      @refresh-room="loadOverview(true)"
    />
    <WinnerArchiveTab
      v-else-if="mode === 'winner'"
      :token="token"
      :user="user"
    />
    <RankLedgerTab v-else-if="mode === 'rank'" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import IntelAliveTab from '../components/status/IntelAliveTab.vue';
import IntelMapTab from '../components/status/IntelMapTab.vue';
import IntelNewsTab from '../components/status/IntelNewsTab.vue';
import RankLedgerTab from '../components/status/RankLedgerTab.vue';
import WinnerArchiveTab from '../components/status/WinnerArchiveTab.vue';
import { mapRoomModeBadge } from '../components/status/statusHelpers';
import {
  ensureLobbyRooms,
  lobbyQuickRoomExited,
  lobbyQuickRoomId,
  lobbyRoomMode,
  resolveIntelRoom,
  upsertCachedRoom,
  type IntelRoomSource,
} from '../game/lobbyRoom';
import { activeSession } from '../game/session';
import type { AuthUser, RoomSummary } from '../game/types';
import { isNeoUi } from '../game/uiTheme';
import { navigateTo, routeSearch } from '../router';

const props = defineProps<{
  mode: 'map' | 'news' | 'alive' | 'winner' | 'rank';
  token?: string;
  user?: AuthUser | null;
}>();

const rooms = ref<RoomSummary[]>([]);
const selectedRoomId = ref('');
const intelRoomSource = ref<IntelRoomSource>('default_big');
const refreshKey = ref(0);

const isIntelMode = computed(() => props.mode === 'map' || props.mode === 'news' || props.mode === 'alive');
const intelRoomSourceLabel = computed(() => {
  switch (intelRoomSource.value) {
    case 'session': return '对局中';
    case 'lobby_quick': return '当前小房间';
    case 'query': return '指定房间';
    default: return '默认大房间';
  }
});

const selectedRoom = computed(() => rooms.value.find((r) => r.id === selectedRoomId.value) ?? rooms.value[0] ?? null);
const isQuickIntelRoom = computed(() =>
  Boolean(selectedRoom.value && selectedRoom.value.mode !== 'standard' && !selectedRoom.value.permanent),
);

function syncRoomInList(nextRoom: RoomSummary | undefined | null): void {
  if (!nextRoom?.id) return;
  upsertCachedRoom(nextRoom);
  const idx = rooms.value.findIndex((r) => r.id === nextRoom.id);
  if (idx >= 0) {
    const next = [...rooms.value];
    next[idx] = nextRoom;
    rooms.value = next;
  } else {
    rooms.value = [...rooms.value, nextRoom];
  }
}

async function loadOverview(forceRooms = false): Promise<void> {
  if (!isIntelMode.value) return;
  try {
    rooms.value = await ensureLobbyRooms(forceRooms);
    const params = new URLSearchParams(routeSearch.value || '');
    const roomParam = params.get('room');
    const resolved = resolveIntelRoom(rooms.value, roomParam);
    const sameRoom = resolved.roomId === selectedRoomId.value;
    selectedRoomId.value = resolved.roomId;
    intelRoomSource.value = resolved.source;
    if (forceRooms && sameRoom) {
      refreshKey.value++;
    }
  } catch {
    // ignore transient error
  }
}

watch(
  [() => activeSession.value?.roomId, lobbyRoomMode, lobbyQuickRoomId, lobbyQuickRoomExited, routeSearch],
  () => {
    if (!isIntelMode.value || rooms.value.length === 0) return;
    const params = new URLSearchParams(routeSearch.value || '');
    const roomParam = params.get('room');
    const resolved = resolveIntelRoom(rooms.value, roomParam);
    selectedRoomId.value = resolved.roomId;
    intelRoomSource.value = resolved.source;
  },
);

watch(() => props.mode, (next) => {
  if (next === 'map' || next === 'news' || next === 'alive') {
    void loadOverview();
  }
});

onMounted(() => {
  if (isIntelMode.value) {
    void loadOverview();
  }
});
</script>
