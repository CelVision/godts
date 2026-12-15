import { ref, watch } from 'vue';
import { apiRooms } from './api';
import { activeSession } from './session';
import type { RoomSummary } from './types';

export type LobbyRoomMode = 'big' | 'quick';
export type IntelRoomSource = 'query' | 'session' | 'lobby_quick' | 'default_big';

interface StoredLobbyRoomCtx {
  mode: LobbyRoomMode;
  quickRoomId: string;
  quickRoomExited: boolean;
}

const LOBBY_ROOM_CTX_KEY = 'dts2d_lobby_room_ctx';

function loadLobbyRoomCtx(): StoredLobbyRoomCtx {
  try {
    const raw = sessionStorage.getItem(LOBBY_ROOM_CTX_KEY);
    if (!raw) {
      return { mode: 'big', quickRoomId: '', quickRoomExited: false };
    }
    const parsed = JSON.parse(raw) as Partial<StoredLobbyRoomCtx>;
    return {
      mode: parsed.mode === 'quick' ? 'quick' : 'big',
      quickRoomId: typeof parsed.quickRoomId === 'string' ? parsed.quickRoomId : '',
      quickRoomExited: Boolean(parsed.quickRoomExited),
    };
  } catch {
    return { mode: 'big', quickRoomId: '', quickRoomExited: false };
  }
}

const initialCtx = loadLobbyRoomCtx();

export const lobbyRoomMode = ref<LobbyRoomMode>(initialCtx.mode);
export const lobbyQuickRoomId = ref<string>(initialCtx.quickRoomId);
export const lobbyQuickRoomExited = ref<boolean>(initialCtx.quickRoomExited);

export const cachedRooms = ref<RoomSummary[]>([]);
export const cachedRoomsAt = ref<number>(0);
let inflightRoomsReq: Promise<RoomSummary[]> | null = null;

export function updateCachedRooms(list: RoomSummary[]): void {
  cachedRooms.value = list;
  cachedRoomsAt.value = Date.now();
}

export function upsertCachedRoom(rm: RoomSummary | undefined | null): void {
  if (!rm?.id) return;
  const idx = cachedRooms.value.findIndex((item) => item.id === rm.id);
  if (idx >= 0) {
    const next = [...cachedRooms.value];
    next[idx] = rm;
    cachedRooms.value = next;
  } else {
    cachedRooms.value = [...cachedRooms.value, rm];
  }
}

export async function ensureLobbyRooms(force = false, maxAgeMs = 15000): Promise<RoomSummary[]> {
  if (!force && cachedRooms.value.length > 0 && Date.now() - cachedRoomsAt.value < maxAgeMs) {
    return cachedRooms.value;
  }
  if (!inflightRoomsReq) {
    inflightRoomsReq = apiRooms()
      .then((res) => {
        const list = res.rooms ?? [];
        updateCachedRooms(list);
        return list;
      })
      .finally(() => {
        inflightRoomsReq = null;
      });
  }
  return inflightRoomsReq;
}

function persistLobbyRoomCtx(): void {
  try {
    const payload: StoredLobbyRoomCtx = {
      mode: lobbyRoomMode.value,
      quickRoomId: lobbyQuickRoomId.value,
      quickRoomExited: lobbyQuickRoomExited.value,
    };
    sessionStorage.setItem(LOBBY_ROOM_CTX_KEY, JSON.stringify(payload));
  } catch {
    // Ignore storage quota errors
  }
}

watch([lobbyRoomMode, lobbyQuickRoomId, lobbyQuickRoomExited], persistLobbyRoomCtx);

export function setLobbyRoomMode(mode: LobbyRoomMode): void {
  lobbyRoomMode.value = mode;
  persistLobbyRoomCtx();
}

export function selectLobbyQuickRoom(roomId: string): void {
  lobbyRoomMode.value = 'quick';
  lobbyQuickRoomId.value = roomId;
  lobbyQuickRoomExited.value = false;
  persistLobbyRoomCtx();
}

export function clearLobbyQuickRoom(markExited = true): void {
  lobbyQuickRoomId.value = '';
  lobbyQuickRoomExited.value = markExited;
  persistLobbyRoomCtx();
}

export function isStandardBigRoom(r: RoomSummary): boolean {
  return Boolean(r.permanent || r.mode === 'standard');
}

export function findBigRoom(rooms: RoomSummary[]): RoomSummary | null {
  return rooms.find(isStandardBigRoom) ?? rooms[0] ?? null;
}

export function resolveIntelRoom(
  rooms: RoomSummary[],
  explicitRoomParam?: string | null,
): { roomId: string; source: IntelRoomSource } {
  const cleanParam = (explicitRoomParam || '').trim();
  if (cleanParam && rooms.some((r) => r.id === cleanParam)) {
    return { roomId: cleanParam, source: 'query' };
  }

  const sessRoomId = activeSession.value?.roomId;
  if (sessRoomId && rooms.some((r) => r.id === sessRoomId)) {
    return { roomId: sessRoomId, source: 'session' };
  }

  if (lobbyRoomMode.value === 'quick' && !lobbyQuickRoomExited.value && lobbyQuickRoomId.value) {
    const hit = rooms.find((r) => r.id === lobbyQuickRoomId.value && !isStandardBigRoom(r));
    if (hit) {
      return { roomId: hit.id, source: 'lobby_quick' };
    }
  }

  return {
    roomId: findBigRoom(rooms)?.id ?? 'room-1',
    source: 'default_big',
  };
}
