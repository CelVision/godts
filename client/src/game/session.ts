import { computed, ref } from 'vue';
import { apiMyRoomSessions } from './api';
import type { RoomParticipationStatus, SessionStatusResponse } from './types';

export interface ActiveBattleSession {
  roomId: string;
  roomName: string;
  sessionToken: string;
  playerName: string;
  avatar: string;
  clubId: number;
  status: RoomParticipationStatus;
  awayInLobby: boolean;
  alive: boolean;
  eliminated?: boolean;
  escaped?: boolean;
  canRejoin?: boolean;
  canViewReport?: boolean;
  roundNum?: number;
  mapName?: string;
  matchPhase?: string;
  deathCause?: string;
  endingType?: string;
  disconnectLeftSec: number;
}

const ROOM_SESSIONS_KEY = 'dts2d_room_sessions_v1';
const LEGACY_ACTIVE_KEY = 'dts2d_active_battle_session';
const ROOM_TOKEN_PREFIX = 'dts2d_sess_';

function readRoomSessionsMap(): Record<string, ActiveBattleSession> {
  const out: Record<string, ActiveBattleSession> = {};
  try {
    const raw = localStorage.getItem(ROOM_SESSIONS_KEY);
    if (raw) {
      const parsed = JSON.parse(raw) as Record<string, ActiveBattleSession>;
      if (parsed && typeof parsed === 'object') {
        for (const [rid, entry] of Object.entries(parsed)) {
          if (entry?.roomId && entry?.sessionToken) {
            out[rid] = {
              ...entry,
              status: entry.status || (entry.alive ? 'alive' : 'eliminated'),
              canRejoin: entry.canRejoin ?? entry.alive,
              canViewReport: entry.canViewReport ?? !entry.alive,
            };
          }
        }
      }
    }
    // Migrate legacy single-session storage from sessionStorage if present
    const legacyRaw = sessionStorage.getItem(LEGACY_ACTIVE_KEY);
    if (legacyRaw) {
      const legacy = JSON.parse(legacyRaw) as ActiveBattleSession;
      if (legacy?.roomId && legacy?.sessionToken && !out[legacy.roomId]) {
        out[legacy.roomId] = {
          ...legacy,
          status: legacy.status || (legacy.alive ? 'alive' : 'eliminated'),
          canRejoin: legacy.canRejoin ?? legacy.alive,
          canViewReport: legacy.canViewReport ?? !legacy.alive,
        };
      }
    }
  } catch {
    // Ignore storage access errors
  }
  return out;
}

function persistRoomSessions(map: Record<string, ActiveBattleSession>): void {
  try {
    localStorage.setItem(ROOM_SESSIONS_KEY, JSON.stringify(map));
    for (const [rid, entry] of Object.entries(map)) {
      if (entry.sessionToken) {
        localStorage.setItem(`${ROOM_TOKEN_PREFIX}${rid}`, entry.sessionToken);
      }
    }
  } catch {
    // Ignore storage quota errors
  }
}

export const roomSessions = ref<Record<string, ActiveBattleSession>>(readRoomSessionsMap());

export const activeSession = computed<ActiveBattleSession | null>(() => {
  const list = Object.values(roomSessions.value);
  return list.find((s) => s.status === 'alive' && s.alive) ?? null;
});

export const primaryReportSession = computed<ActiveBattleSession | null>(() => {
  if (activeSession.value) return null;
  const list = Object.values(roomSessions.value);
  return list.find((s) => s.canViewReport || s.status === 'eliminated' || s.status === 'escaped' || s.status === 'ended') ?? null;
});

export function getRoomSession(roomId?: string): ActiveBattleSession | null {
  if (!roomId) return null;
  return roomSessions.value[roomId] ?? null;
}

export function getStoredRoomToken(roomId?: string): string {
  if (!roomId) return '';
  const mem = roomSessions.value[roomId]?.sessionToken;
  if (mem) return mem;
  try {
    return localStorage.getItem(`${ROOM_TOKEN_PREFIX}${roomId}`) || sessionStorage.getItem(`${ROOM_TOKEN_PREFIX}${roomId}`) || '';
  } catch {
    return '';
  }
}

function collectAllStoredRoomTokens(): Record<string, string> {
  const out: Record<string, string> = {};
  for (const [rid, entry] of Object.entries(roomSessions.value)) {
    if (rid && entry?.sessionToken) {
      out[rid] = entry.sessionToken;
    }
  }
  try {
    for (let i = 0; i < localStorage.length; i += 1) {
      const k = localStorage.key(i);
      if (k && k.startsWith(ROOM_TOKEN_PREFIX)) {
        const rid = k.slice(ROOM_TOKEN_PREFIX.length);
        const val = localStorage.getItem(k) || '';
        if (rid && val && !out[rid]) out[rid] = val;
      }
    }
    for (let i = 0; i < sessionStorage.length; i += 1) {
      const k = sessionStorage.key(i);
      if (k && k.startsWith(ROOM_TOKEN_PREFIX)) {
        const rid = k.slice(ROOM_TOKEN_PREFIX.length);
        const val = sessionStorage.getItem(k) || '';
        if (rid && val && !out[rid]) out[rid] = val;
      }
    }
  } catch {
    // Ignore storage access errors
  }
  return out;
}

function mapStatusDTO(st: SessionStatusResponse, prev?: ActiveBattleSession): ActiveBattleSession {
  const status: RoomParticipationStatus = st.status || (st.matchPhase === 'ended' ? 'ended' : st.escaped ? 'escaped' : st.alive ? 'alive' : 'eliminated');
  return {
    roomId: st.roomId || prev?.roomId || '',
    roomName: st.roomName || prev?.roomName || '',
    sessionToken: st.sessionToken || prev?.sessionToken || '',
    playerName: st.actorName || prev?.playerName || '',
    avatar: st.avatar || prev?.avatar || 'f_0.gif',
    clubId: st.clubId ?? prev?.clubId ?? 0,
    status,
    awayInLobby: Boolean(st.awayInLobby),
    alive: Boolean(st.alive),
    eliminated: Boolean(st.eliminated),
    escaped: Boolean(st.escaped),
    canRejoin: st.canRejoin ?? status === 'alive',
    canViewReport: st.canViewReport ?? (status === 'eliminated' || status === 'escaped' || status === 'ended'),
    roundNum: st.roundNum ?? prev?.roundNum,
    mapName: st.mapName || prev?.mapName,
    matchPhase: st.matchPhase || prev?.matchPhase,
    deathCause: st.deathCause || prev?.deathCause,
    endingType: st.endingType || prev?.endingType,
    disconnectLeftSec: Math.max(0, Math.round(st.disconnectLeftSec || 0)),
  };
}

export function saveActiveSession(next: Partial<ActiveBattleSession> & { roomId: string; sessionToken: string }): void {
  const prev = roomSessions.value[next.roomId];
  const alive = next.alive ?? prev?.alive ?? true;
  const status: RoomParticipationStatus = next.status || prev?.status || (alive ? 'alive' : 'eliminated');
  const merged: ActiveBattleSession = {
    roomId: next.roomId,
    roomName: next.roomName ?? prev?.roomName ?? next.roomId,
    sessionToken: next.sessionToken,
    playerName: next.playerName ?? prev?.playerName ?? '',
    avatar: next.avatar ?? prev?.avatar ?? 'f_0.gif',
    clubId: next.clubId ?? prev?.clubId ?? 0,
    status,
    awayInLobby: next.awayInLobby ?? prev?.awayInLobby ?? false,
    alive,
    eliminated: next.eliminated ?? prev?.eliminated,
    escaped: next.escaped ?? prev?.escaped,
    canRejoin: next.canRejoin ?? status === 'alive',
    canViewReport: next.canViewReport ?? (status === 'eliminated' || status === 'escaped' || status === 'ended'),
    roundNum: next.roundNum ?? prev?.roundNum,
    mapName: next.mapName ?? prev?.mapName,
    matchPhase: next.matchPhase ?? prev?.matchPhase,
    deathCause: next.deathCause ?? prev?.deathCause,
    endingType: next.endingType ?? prev?.endingType,
    disconnectLeftSec: next.disconnectLeftSec ?? prev?.disconnectLeftSec ?? 1200,
  };
  const nextMap = { ...roomSessions.value, [next.roomId]: merged };
  roomSessions.value = nextMap;
  persistRoomSessions(nextMap);
}

export function clearActiveSession(roomId?: string): void {
  if (!roomId) {
    clearAllLocalSessions();
    return;
  }
  const nextMap = { ...roomSessions.value };
  delete nextMap[roomId];
  roomSessions.value = nextMap;
  try {
    localStorage.setItem(ROOM_SESSIONS_KEY, JSON.stringify(nextMap));
    localStorage.removeItem(`${ROOM_TOKEN_PREFIX}${roomId}`);
    sessionStorage.removeItem(`${ROOM_TOKEN_PREFIX}${roomId}`);
    sessionStorage.removeItem(LEGACY_ACTIVE_KEY);
  } catch {
    // Ignore storage quota errors
  }
}

export function clearAllLocalSessions(): void {
  roomSessions.value = {};
  try {
    localStorage.removeItem(ROOM_SESSIONS_KEY);
    sessionStorage.removeItem(LEGACY_ACTIVE_KEY);
    const localKeys: string[] = [];
    for (let i = 0; i < localStorage.length; i += 1) {
      const k = localStorage.key(i);
      if (k && k.startsWith(ROOM_TOKEN_PREFIX)) localKeys.push(k);
    }
    for (const k of localKeys) localStorage.removeItem(k);
    const sessKeys: string[] = [];
    for (let i = 0; i < sessionStorage.length; i += 1) {
      const k = sessionStorage.key(i);
      if (k && k.startsWith(ROOM_TOKEN_PREFIX)) sessKeys.push(k);
    }
    for (const k of sessKeys) sessionStorage.removeItem(k);
  } catch {
    // Ignore storage access errors
  }
}

export async function refreshAllRoomSessions(authToken?: string): Promise<Record<string, ActiveBattleSession>> {
  const tokens = collectAllStoredRoomTokens();
  if (!authToken && Object.keys(tokens).length === 0) {
    return roomSessions.value;
  }
  try {
    const res = await apiMyRoomSessions(authToken, tokens);
    const nextMap: Record<string, ActiveBattleSession> = {};
    for (const st of res.sessions ?? []) {
      if (!st?.active || !st.roomId) continue;
      nextMap[st.roomId] = mapStatusDTO(st, roomSessions.value[st.roomId]);
    }
    // Remove stale localStorage tokens for rooms that no longer have this player (e.g. new round / destroyed room)
    for (const rid of Object.keys(tokens)) {
      if (!nextMap[rid]) {
        try {
          localStorage.removeItem(`${ROOM_TOKEN_PREFIX}${rid}`);
          sessionStorage.removeItem(`${ROOM_TOKEN_PREFIX}${rid}`);
        } catch {
          // ignore
        }
      }
    }
    try {
      sessionStorage.removeItem(LEGACY_ACTIVE_KEY);
    } catch {
      // ignore
    }
    roomSessions.value = nextMap;
    persistRoomSessions(nextMap);
    return nextMap;
  } catch {
    return roomSessions.value;
  }
}

export async function refreshActiveSession(authToken?: string): Promise<ActiveBattleSession | null> {
  await refreshAllRoomSessions(authToken);
  return activeSession.value;
}

export function formatAfkCountdown(sec: number): string {
  const s = Math.max(0, Math.floor(sec || 0));
  const mm = String(Math.floor(s / 60)).padStart(2, '0');
  const ss = String(s % 60).padStart(2, '0');
  return `${mm}:${ss}`;
}
