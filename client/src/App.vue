<template>
  <!-- Full-viewport 2D real-time battlefield -->
  <GameArena
    v-if="currentPath === '/game'"
    :room-id="activeRoomId"
    :room-name="activeRoomName"
    :player-name="activePlayerName"
    :avatar="activeAvatar"
    :club-id="activeClubId"
    :ticket-id="activeTicketId"
    :spawn-map-id="activeSpawnMapId"
    :motto="activeMotto"
    :kill-msg="activeKillMsg"
    :last-word="activeLastWord"
    :token="token"
    :session-token="activeSessionToken"
    @session-ready="onSessionReady"
    @detach-lobby="onDetachToLobby"
    @exit-lobby="onExitLobby"
    @view-winners="onViewWinners"
    @re-entry="onOpenEntry(activeRoomId)"
  />

  <!-- Classic PHPDTS App Shell (Top Title, Navigation Bar, Main Page, Classic Footer) -->
  <AppShell
    v-else
    :path="currentPath"
    :user="user"
    :unread-messages="unreadMessages"
    :active-session="activeSession"
    :primary-report-session="primaryReportSession"
    @resume-game="onResumeGame"
    @view-report="onViewRoomReport"
  >
    <LobbyView
      v-if="currentPath === '/'"
      :token="token"
      :user="user"
      :player-name="activePlayerName"
      :avatar="activeAvatar"
      :club-id="activeClubId"
      :active-session="activeSession"
      :room-sessions="roomSessions"
      @auth-success="onAuthSuccess"
      @logout="onLogout"
      @select-entry-room="onOpenEntry"
      @resume-game="onResumeGame"
      @view-report="onViewRoomReport"
    />

    <EntryView
      v-else-if="currentPath === '/entry'"
      :token="token"
      :user="user"
      :initial-room-id="activeRoomId"
      :initial-name="activePlayerName"
      :initial-avatar="activeAvatar"
      :initial-club-id="activeClubId"
      :active-session="activeSession"
      :room-sessions="roomSessions"
      @enter-room="onEnterRoom"
      @resume-game="onResumeGame"
      @view-report="onViewRoomReport"
    />

    <RegisterView
      v-else-if="currentPath === '/register'"
      @auth-success="onAuthSuccess"
    />

    <ProfileView
      v-else-if="currentPath === '/profile'"
      :token="token"
      :user="user"
      @auth-success="onAuthSuccess"
    />

    <StatusPagesView
      v-else-if="currentPath === '/map'"
      mode="map"
    />
    <StatusPagesView
      v-else-if="currentPath === '/news'"
      mode="news"
    />
    <StatusPagesView
      v-else-if="currentPath === '/alive'"
      mode="alive"
    />
    <StatusPagesView
      v-else-if="currentPath === '/winner'"
      mode="winner"
      :token="token"
      :user="user"
    />
    <StatusPagesView
      v-else-if="currentPath === '/rank'"
      mode="rank"
    />
    <MessagesView
      v-else-if="currentPath === '/messages'"
      :token="token"
      :user="user"
      @unread-change="unreadMessages = $event"
      @balance-change="onMailBalanceChange"
    />

    <HelpView
      v-else-if="currentPath === '/help/intro'"
      section="intro"
    />
    <HelpView
      v-else-if="currentPath === '/help/mix'"
      section="mix"
    />
    <HelpView
      v-else-if="currentPath === '/help/map'"
      section="map"
    />
    <HelpView
      v-else-if="currentPath === '/help/npc'"
      section="npc"
    />
    <HelpView
      v-else-if="currentPath === '/help/items'"
      section="items"
    />
    <HelpView
      v-else-if="currentPath === '/help/calculator'"
      section="calculator"
    />

    <ExtraView
      v-else-if="currentPath === '/vnworld'"
      mode="vnworld"
    />
    <ExtraView
      v-else-if="currentPath === '/record'"
      mode="record"
    />
  </AppShell>

  <!-- Lobby Investigation Report Viewer (eliminated / escaped / ended participants) -->
  <InvestigationReportSheet
    v-if="lobbyReportView"
    :report="lobbyReportView"
    :allow-manifesto-edit="Boolean(token && lobbyReportView.matchId && lobbyReportView.canEditManifesto)"
    :save-manifesto-fn="submitLobbyManifesto"
  >
    <template #actions>
      <button type="button" class="dossier-btn" @click="lobbyReportView = null; navigateTo('/winner')">查看优胜榜</button>
      <button type="button" class="dossier-btn" @click="lobbyReportView = null">关闭</button>
    </template>
  </InvestigationReportSheet>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue';
import AppShell from './components/AppShell.vue';
import GameArena from './components/GameArena.vue';
import LobbyView from './components/LobbyView.vue';
import InvestigationReportSheet from './components/report/InvestigationReportSheet.vue';
import { apiMe, apiMessagesUnreadCount, apiRoomMyReport, apiUpdateMatchManifesto } from './game/api';
import { getConfigItemIcons, invalidateAchievementsCatalogCache } from './game/configCache';
import {
  activeSession,
  clearAllLocalSessions,
  getRoomSession,
  getStoredRoomToken,
  primaryReportSession,
  refreshAllRoomSessions,
  roomSessions,
  saveActiveSession,
} from './game/session';
import type { AuthUser, InvestigationReportView } from './game/types';
import { currentPath, navigateTo } from './router';
import EntryView from './views/EntryView.vue';
import ExtraView from './views/ExtraView.vue';
import HelpView from './views/HelpView.vue';
import MessagesView from './views/MessagesView.vue';
import ProfileView from './views/ProfileView.vue';
import RegisterView from './views/RegisterView.vue';
import StatusPagesView from './views/StatusPagesView.vue';

const TOKEN_STORAGE_KEY = 'dts2d_auth_token';

const token = ref<string>(localStorage.getItem(TOKEN_STORAGE_KEY) || '');
const user = ref<AuthUser | null>(null);
const unreadMessages = ref(0);

const activeRoomId = ref('room-1');
const activeRoomName = ref('1号快速房 · 无月之影');
const activePlayerName = ref('常磐参战者');
const activeAvatar = ref('f_0.gif');
const activeClubId = ref(0);
const activeTicketId = ref('');
const activeSpawnMapId = ref(0);
const activeMotto = ref('');
const activeKillMsg = ref('');
const activeLastWord = ref('');
const activeSessionToken = ref('');
const lobbyReportView = ref<InvestigationReportView | null>(null);

let sessionPollTimer: number | null = null;
let sessionTickTimer: number | null = null;

function onAuthSuccess(newToken: string, newUser: AuthUser, unreadCount?: number): void {
  token.value = newToken;
  user.value = newUser;
  activePlayerName.value = newUser.displayName || newUser.username;
  activeAvatar.value = newUser.avatar || 'f_0.gif';
  localStorage.setItem(TOKEN_STORAGE_KEY, newToken);
  invalidateAchievementsCatalogCache();
  void refreshAllRoomSessions(newToken);
  if (typeof unreadCount === 'number') {
    unreadMessages.value = unreadCount;
    return;
  }
  void apiMessagesUnreadCount(newToken)
    .then((res) => {
      unreadMessages.value = res.unreadCount ?? 0;
    })
    .catch(() => {});
}

function onMailBalanceChange(payload: { credits: number; credits2: number }): void {
  if (!user.value) return;
  user.value = {
    ...user.value,
    credits: payload.credits,
    credits2: payload.credits2,
  };
}

function onLogout(): void {
  token.value = '';
  user.value = null;
  unreadMessages.value = 0;
  activeSessionToken.value = '';
  lobbyReportView.value = null;
  clearAllLocalSessions();
  localStorage.removeItem(TOKEN_STORAGE_KEY);
  invalidateAchievementsCatalogCache();
  if (currentPath.value === '/profile' || currentPath.value === '/messages') {
    navigateTo('/');
  }
}

function onSessionReady(payload: {
  roomId: string;
  roomName: string;
  sessionToken: string;
  playerName: string;
  avatar: string;
  clubId: number;
}): void {
  activeSessionToken.value = payload.sessionToken;
  saveActiveSession({
    ...payload,
    status: 'alive',
    awayInLobby: false,
    alive: true,
    canRejoin: true,
    canViewReport: false,
    disconnectLeftSec: 1200,
  });
}

function onOpenEntry(roomId: string): void {
  const targetId = roomId || activeRoomId.value;
  const existing = getRoomSession(targetId);
  if (existing && existing.status === 'alive' && existing.alive) {
    onResumeGame(targetId);
    return;
  }
  if (existing && existing.canViewReport) {
    void onViewRoomReport(targetId);
    return;
  }
  if (targetId) {
    activeRoomId.value = targetId;
  }
  activeTicketId.value = '';
  activeSpawnMapId.value = 0;
  activeSessionToken.value = getStoredRoomToken(targetId);
  navigateTo('/entry');
}

function onEnterRoom(payload: {
  roomId: string;
  roomName: string;
  playerName: string;
  avatar: string;
  clubId: number;
  ticketId?: string;
  spawnMapId?: number;
  motto?: string;
  killMsg?: string;
  lastWord?: string;
}): void {
  activeRoomId.value = payload.roomId;
  activeRoomName.value = payload.roomName;
  activePlayerName.value = payload.playerName;
  activeAvatar.value = payload.avatar;
  activeClubId.value = payload.clubId;
  activeTicketId.value = payload.ticketId || '';
  activeSpawnMapId.value = payload.spawnMapId || 0;
  activeMotto.value = payload.motto || '';
  activeKillMsg.value = payload.killMsg || '';
  activeLastWord.value = payload.lastWord || '';
  activeSessionToken.value = getStoredRoomToken(payload.roomId);
  navigateTo('/game');
}

function onResumeGame(roomId?: string): void {
  const s = (roomId ? getRoomSession(roomId) : null) ?? activeSession.value;
  if (!s) return;
  activeRoomId.value = s.roomId;
  activeRoomName.value = s.roomName;
  activePlayerName.value = s.playerName || activePlayerName.value;
  activeAvatar.value = s.avatar || activeAvatar.value;
  activeClubId.value = s.clubId;
  activeTicketId.value = '';
  activeSpawnMapId.value = 0;
  activeSessionToken.value = s.sessionToken || getStoredRoomToken(s.roomId);
  navigateTo('/game');
}

async function onViewRoomReport(roomId: string): Promise<void> {
  const sess = getRoomSession(roomId);
  const tok = sess?.sessionToken || getStoredRoomToken(roomId);
  try {
    const res = await apiRoomMyReport(roomId, token.value, tok);
    if (res?.report) {
      lobbyReportView.value = res.report;
    }
  } catch {
    // Refresh session cache if report is no longer available (e.g. room restarted to next round)
    await refreshAllRoomSessions(token.value);
  }
}

async function submitLobbyManifesto(text: string): Promise<string> {
  const rep = lobbyReportView.value;
  if (!token.value || !rep?.matchId) {
    throw new Error('当前对局档案尚未就绪，请稍后在历史优胜榜填写。');
  }
  const res = await apiUpdateMatchManifesto(token.value, rep.matchId, text);
  if (lobbyReportView.value) {
    lobbyReportView.value = { ...lobbyReportView.value, manifesto: res.manifesto };
  }
  return res.manifesto;
}

async function onDetachToLobby(payload?: {
  roomId: string;
  roomName: string;
  sessionToken: string;
  playerName: string;
  avatar: string;
  clubId: number;
  mapName?: string;
}): Promise<void> {
  if (payload?.sessionToken) {
    saveActiveSession({
      roomId: payload.roomId,
      roomName: payload.roomName,
      sessionToken: payload.sessionToken,
      playerName: payload.playerName,
      avatar: payload.avatar,
      clubId: payload.clubId,
      mapName: payload.mapName,
      status: 'alive',
      awayInLobby: true,
      alive: true,
      canRejoin: true,
      canViewReport: false,
      disconnectLeftSec: 1200,
    });
  }
  navigateTo('/');
  await refreshAllRoomSessions(token.value);
}

async function onExitLobby(): Promise<void> {
  navigateTo('/');
  await refreshAllRoomSessions(token.value);
}

async function onViewWinners(): Promise<void> {
  navigateTo('/winner');
  await refreshAllRoomSessions(token.value);
}

watch(
  () => currentPath.value,
  (nextPath) => {
    if (nextPath !== '/game') {
      void refreshAllRoomSessions(token.value);
    }
  },
);

onMounted(async () => {
  void getConfigItemIcons().catch(() => undefined);
  sessionPollTimer = window.setInterval(() => {
    if (currentPath.value !== '/game') {
      void refreshAllRoomSessions(token.value);
    }
  }, 5000);
  sessionTickTimer = window.setInterval(() => {
    if (currentPath.value !== '/game') {
      for (const s of Object.values(roomSessions.value)) {
        if (s.status === 'alive' && s.awayInLobby && s.disconnectLeftSec > 0) {
          s.disconnectLeftSec -= 1;
        }
      }
    }
  }, 1000);

  if (token.value) {
    try {
      const res = await apiMe(token.value);
      user.value = res.user;
      unreadMessages.value = res.unreadMessages ?? 0;
      activePlayerName.value = res.user.displayName || res.user.username;
      activeAvatar.value = res.user.avatar || 'f_0.gif';
    } catch {
      onLogout();
    }
  }
  await refreshAllRoomSessions(token.value);
});

onBeforeUnmount(() => {
  if (sessionPollTimer !== null) clearInterval(sessionPollTimer);
  if (sessionTickTimer !== null) clearInterval(sessionTickTimer);
});
</script>
