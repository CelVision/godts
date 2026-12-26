import type {
  AchievementsCatalog,
  AuthUser,
  ConfigCombatMathResponse,
  ConfigItemIconsResponse,
  ConfigItemsResponse,
  ConfigMapsResponse,
  ConfigNpcsResponse,
  DailyChallengeState,
  EntryRoomPreviewResponse,
  LobbyOverview,
  MailMessageItem,
  MapListEntry,
  MatchArchiveSummary,
  MatchDetailResponse,
  MessagesClaimResponse,
  MessagesListResponse,
  MessagesSendRequest,
  MyRoomSessionsResponse,
  PlayerProfileResponse,
  PlayerRoomReportResponse,
  RankResponse,
  RankTab,
  RegisterChallengeResponse,
  RoomAliveResponse,
  RoomGambleResponse,
  RoomSponsorResponse,
  RoomNewsSnapshot,
  RoomSummary,
  SessionStatusResponse,
  TitleSpec,
  TitlesCatalogResponse,
  UserRewardLog,
} from './types';

export async function loadSoundEffect(url: string): Promise<ArrayBuffer> {
  const response = await fetch(url);
  if (!response.ok) throw new Error('sfx fetch failed');
  return response.arrayBuffer();
}

async function requestJSON<T>(url: string, opts: RequestInit = {}, token?: string): Promise<T> {
  const headers = new Headers(opts.headers);
  if (opts.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }
  if (token) {
    headers.set('Authorization', `Bearer ${token}`);
  }
  const resp = await fetch(url, { ...opts, headers });
  const text = await resp.text();
  let parsed: any = {};
  if (text) {
    try {
      parsed = JSON.parse(text);
    } catch {
      parsed = {};
    }
  }
  if (!resp.ok) {
    throw new Error(parsed?.error || `HTTP ${resp.status}`);
  }
  return parsed as T;
}

export function apiRegisterChallenge(): Promise<RegisterChallengeResponse> {
  return requestJSON('/api/auth/register-challenge');
}

export function apiRegister(body: {
  username: string;
  password: string;
  displayName?: string;
  avatar?: string;
  challengeId?: string;
  challengeToken?: string;
  challengeAnswer?: string;
  turnstileToken?: string;
  website?: string;
}): Promise<{ token: string; user: AuthUser }> {
  return requestJSON('/api/auth/register', { method: 'POST', body: JSON.stringify(body) });
}

export function apiLogin(body: {
  username: string;
  password: string;
}): Promise<{ token: string; user: AuthUser; unreadMessages?: number }> {
  return requestJSON('/api/auth/login', { method: 'POST', body: JSON.stringify(body) });
}

export function apiMe(token: string): Promise<{ user: AuthUser; unreadMessages?: number }> {
  return requestJSON('/api/auth/me', {}, token);
}

export function apiLobbyOverview(): Promise<LobbyOverview> {
  return requestJSON('/api/lobby/overview');
}

export function apiRooms(): Promise<{ rooms: RoomSummary[] }> {
  return requestJSON('/api/rooms');
}

export function apiCreateRoom(
  token: string,
  body: { name: string; mode?: string; titlePerksEnabled?: boolean },
): Promise<{ room: RoomSummary }> {
  return requestJSON('/api/rooms', { method: 'POST', body: JSON.stringify(body) }, token);
}

export function apiCloseRoom(
  token: string,
  roomId: string,
): Promise<{ closed: string }> {
  return requestJSON(`/api/rooms/${encodeURIComponent(roomId)}/close`, { method: 'POST' }, token);
}

export function apiRoomMaps(roomId: string): Promise<{ room: RoomSummary; maps: MapListEntry[] }> {
  return requestJSON(`/api/rooms/${encodeURIComponent(roomId)}/maps`);
}

export function apiPrepareEntry(
  roomId: string,
  body: {
    ticketId?: string;
    sessionToken?: string;
    gender?: string;
    motto?: string;
    killMsg?: string;
    lastWord?: string;
  },
  token?: string,
): Promise<EntryRoomPreviewResponse> {
  return requestJSON(
    `/api/rooms/${encodeURIComponent(roomId)}/entry-prepare`,
    { method: 'POST', body: JSON.stringify(body) },
    token,
  );
}

export function apiSessionStatus(roomId: string, sessionToken: string, token?: string): Promise<SessionStatusResponse> {
  const qs = new URLSearchParams({ roomId });
  if (sessionToken) qs.set('sessionToken', sessionToken);
  return requestJSON(`/api/session/status?${qs.toString()}`, {}, token);
}

export function apiMyRoomSessions(token?: string, roomTokens?: Record<string, string>): Promise<MyRoomSessionsResponse> {
  const qs = new URLSearchParams();
  if (roomTokens) {
    const pairs = Object.entries(roomTokens)
      .filter(([rid, tok]) => Boolean(rid && tok))
      .map(([rid, tok]) => `${rid}:${tok}`);
    if (pairs.length > 0) {
      qs.set('roomTokens', pairs.join(','));
    }
  }
  const suffix = qs.toString() ? `?${qs.toString()}` : '';
  return requestJSON(`/api/session/my-rooms${suffix}`, {}, token);
}

export function apiRoomMyReport(roomId: string, token?: string, sessionToken?: string): Promise<PlayerRoomReportResponse> {
  const qs = new URLSearchParams();
  if (sessionToken) qs.set('sessionToken', sessionToken);
  const suffix = qs.toString() ? `?${qs.toString()}` : '';
  return requestJSON(`/api/rooms/${encodeURIComponent(roomId)}/my-report${suffix}`, {}, token);
}

export function apiSessionLeave(roomId: string, sessionToken: string, token?: string): Promise<{ left: boolean; detached?: boolean }> {
  return requestJSON('/api/session/leave', {
    method: 'POST',
    body: JSON.stringify({ roomId, sessionToken }),
  }, token);
}

export function apiTitlesCatalog(): Promise<TitlesCatalogResponse> {
  return requestJSON('/api/config/titles');
}

export function apiAchievementsCatalog(token?: string): Promise<AchievementsCatalog> {
  return requestJSON('/api/config/achievements', {}, token);
}

export function apiProfileMe(token: string): Promise<PlayerProfileResponse> {
  return requestJSON('/api/profile/me', {}, token);
}

export function apiProfileByUsername(username: string, token?: string): Promise<PlayerProfileResponse> {
  return requestJSON(`/api/profile/${encodeURIComponent(username)}`, {}, token);
}

export function apiSaveProfile(
  token: string,
  body: {
    displayName?: string;
    avatar?: string;
    gender?: string;
    motto?: string;
    killMsg?: string;
    lastWord?: string;
    activeTitleId?: number;
    oldPassword?: string;
    newPassword?: string;
  },
): Promise<{ user: AuthUser; activeTitle: TitleSpec | null }> {
  return requestJSON('/api/profile', {
    method: 'PUT',
    body: JSON.stringify(body),
  }, token);
}

export function apiRefreshDailyChallenges(token: string): Promise<{ daily: DailyChallengeState }> {
  return requestJSON('/api/profile/daily/refresh', { method: 'POST' }, token);
}

export function apiExchangeCredits(
  token: string,
  direction: 'credits_to_qiegao' | 'qiegao_to_credits',
  amount: number,
): Promise<{
  user: AuthUser;
  credits: number;
  credits2: number;
  deltaCredits: number;
  deltaCredits2: number;
  message: string;
  rewardLogs: UserRewardLog[];
}> {
  return requestJSON('/api/profile/credits/exchange', {
    method: 'POST',
    body: JSON.stringify({ direction, amount }),
  }, token);
}

export function apiRoomNews(
  roomId: string,
  mode: 'last' | 'all' | 'chat' = 'last',
  opts?: number | { limit?: number; kind?: string; afterSeq?: number },
): Promise<RoomNewsSnapshot> {
  const qs = new URLSearchParams({ mode });
  if (typeof opts === 'number') {
    if (opts > 0) qs.set('limit', String(opts));
  } else if (opts) {
    if (opts.limit && opts.limit > 0) qs.set('limit', String(opts.limit));
    if (opts.kind && opts.kind !== 'all') qs.set('kind', opts.kind);
    if (opts.afterSeq && opts.afterSeq > 0) qs.set('afterSeq', String(opts.afterSeq));
  }
  return requestJSON(`/api/rooms/${encodeURIComponent(roomId)}/news?${qs.toString()}`);
}

export function apiMatchesArchive(
  limit = 15,
  offset = 0,
): Promise<{ matches: MatchArchiveSummary[]; total: number; limit: number; offset: number }> {
  return requestJSON(`/api/matches?limit=${encodeURIComponent(limit)}&offset=${encodeURIComponent(offset)}`);
}

export function apiMatchDetail(matchId: number): Promise<MatchDetailResponse> {
  return requestJSON(`/api/matches/${encodeURIComponent(matchId)}`);
}

// --- Portal Layer 2 APIs (/alive, /rank, /config/{maps,npcs,items,combat-math}, /messages) ---

export function apiRoomAlive(
  roomId: string,
  mode: 'last' | 'all' = 'last',
): Promise<RoomAliveResponse> {
  return requestJSON(`/api/rooms/${encodeURIComponent(roomId)}/alive?mode=${encodeURIComponent(mode)}`);
}

export function apiRoomGamble(
  roomId: string,
  targetActorId: number,
  amount: number,
): Promise<RoomGambleResponse> {
  return requestJSON(`/api/rooms/${encodeURIComponent(roomId)}/alive/gamble`, {
    method: 'POST',
    body: JSON.stringify({ targetActorId, amount }),
  });
}

export function apiRoomSponsor(
  roomId: string,
  targetActorId: number,
  shopIndex: number,
): Promise<RoomSponsorResponse> {
  return requestJSON(`/api/rooms/${encodeURIComponent(roomId)}/alive/sponsor`, {
    method: 'POST',
    body: JSON.stringify({ targetActorId, shopIndex }),
  });
}

export function apiLeaderboard(
  params: { tab?: RankTab; q?: string; limit?: number; offset?: number } = {},
): Promise<RankResponse> {
  const qs = new URLSearchParams();
  if (params.tab) qs.set('tab', params.tab);
  if (params.q) qs.set('q', params.q);
  if (params.limit !== undefined) qs.set('limit', String(params.limit));
  if (params.offset !== undefined) qs.set('offset', String(params.offset));
  const query = qs.toString();
  return requestJSON(`/api/rank${query ? `?${query}` : ''}`);
}

export function apiConfigMaps(): Promise<ConfigMapsResponse> {
  return requestJSON('/api/config/maps');
}

export function apiConfigNpcs(): Promise<ConfigNpcsResponse> {
  return requestJSON('/api/config/npcs');
}

export function apiConfigItems(): Promise<ConfigItemsResponse> {
  return requestJSON('/api/config/items');
}

export function apiConfigItemIcons(): Promise<ConfigItemIconsResponse> {
  return requestJSON('/api/config/item-icons');
}

export function apiConfigCombatMath(): Promise<ConfigCombatMathResponse> {
  return requestJSON('/api/config/combat-math');
}

export function apiMessagesList(
  token: string,
  box: 'inbox' | 'trash' = 'inbox',
  limit = 50,
  offset = 0,
): Promise<MessagesListResponse> {
  const qs = new URLSearchParams({
    box,
    limit: String(limit),
    offset: String(offset),
  });
  return requestJSON(`/api/messages?${qs.toString()}`, {}, token);
}

export function apiMessagesUnreadCount(token: string): Promise<{ unreadCount: number }> {
  return requestJSON('/api/messages/unread-count', {}, token);
}

export function apiSendMessage(
  token: string,
  body: MessagesSendRequest,
): Promise<{ sentCount: number; broadcastAll?: boolean; message?: MailMessageItem }> {
  return requestJSON('/api/messages/send', {
    method: 'POST',
    body: JSON.stringify(body),
  }, token);
}

export function apiMarkMessagesRead(
  token: string,
  body: { ids?: number[]; all?: boolean },
): Promise<{ updatedCount: number; unreadCount: number }> {
  return requestJSON('/api/messages/read', {
    method: 'POST',
    body: JSON.stringify(body),
  }, token);
}

export function apiClaimMessages(
  token: string,
  body: { ids?: number[]; all?: boolean },
): Promise<MessagesClaimResponse> {
  return requestJSON('/api/messages/claim', {
    method: 'POST',
    body: JSON.stringify(body),
  }, token);
}

export function apiDeleteMessages(
  token: string,
  body: { box: 'inbox' | 'trash'; ids?: number[]; clearAll?: boolean },
): Promise<{ deletedCount: number; unreadCount: number }> {
  return requestJSON('/api/messages/delete', {
    method: 'POST',
    body: JSON.stringify(body),
  }, token);
}

export function apiRecoverMessages(
  token: string,
  ids: number[],
): Promise<{ recoveredCount: number; costQiegao: number; userCredits2: number; unreadCount: number }> {
  return requestJSON('/api/messages/recover', {
    method: 'POST',
    body: JSON.stringify({ ids }),
  }, token);
}

export function apiUpdateMatchManifesto(
  token: string,
  matchId: number,
  text: string,
): Promise<{ matchId: number; manifesto: string }> {
  return requestJSON(`/api/matches/${matchId}/manifesto`, {
    method: 'POST',
    body: JSON.stringify({ text }),
  }, token);
}
