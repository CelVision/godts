import type {
  AdminCatalogItemEntry,
  AdminItemArtSummary,
  AdminOverview,
  AdminProjectilesCatalogResponse,
  AuthUser,
  CatalogHealthReport,
  DevLootRebalanceRequest,
  DevLootRebalanceResult,
  DevMapDetail,
  DevMapItemSpawn,
  DevMapSpatial,
  DevMapSummary,
  DevNpcDef,
  ItemSpec,
  ItemTemplate,
  MessagesSendRequest,
  RoomSummary,
  TitleSpec,
  UserRewardLog,
} from '../game/types';
import type {
  AdminAuditListResponse,
  AdminAuthLoginResponse,
  AdminAuthMeResponse,
  AdminAuthStatusResponse,
  AdminConfigFileContentResponse,
  AdminConfigRefsResponse,
  AdminConfigSaveResponse,
  AdminConfigsListResponse,
  AdminDbQueryResponse,
  AdminDbTableRowsResponse,
  AdminDbTablesResponse,
  AdminRoomActorSummary,
  AdminUserCreditsResponse,
  DevInspectMapResponse,
  DevInspectMapsResponse,
  DevInspectScreenshotResponse,
  DevAssetsListResponse,
  DevPrefabsResponse,
  DevRoomShellDeleteResponse,
  DevRoomShellSaveResponse,
  DevRoomShellsListResponse,
  DevTemplateSaveResponse,
  DevTemplatesListResponse,
  MapTemplateV2,
  RoomShellDef,
} from './types';

let unauthorizedHandler: (() => void) | null = null;

export function setAdminUnauthorizedHandler(fn: (() => void) | null): void {
  unauthorizedHandler = fn;
}

async function adminRequestJSON<T>(url: string, opts: RequestInit = {}, token?: string): Promise<T> {
  const headers = new Headers(opts.headers);
  if (opts.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }
  if (token) {
    headers.set('Authorization', `Bearer ${token}`);
  }
  const resp = await fetch(url, { ...opts, headers });
  const text = await resp.text();
  let parsed: any;
  try {
    parsed = text ? JSON.parse(text) : null;
  } catch {
    parsed = null;
  }
  if (resp.status === 401 && token && unauthorizedHandler) {
    unauthorizedHandler();
  }
  if (!resp.ok) {
    const msg = parsed?.error || `请求失败 (${resp.status})`;
    const err = new Error(msg) as Error & { status?: number; body?: any };
    err.status = resp.status;
    err.body = parsed;
    throw err;
  }
  return parsed as T;
}

export async function adminDownloadBlob(url: string, fallbackName: string, token: string): Promise<string> {
  const headers = new Headers({ Authorization: `Bearer ${token}` });
  const resp = await fetch(url, { method: 'POST', headers });
  if (resp.status === 401 && unauthorizedHandler) {
    unauthorizedHandler();
  }
  if (!resp.ok) {
    const txt = await resp.text();
    let msg = `下载失败 (${resp.status})`;
    try {
      const parsed = JSON.parse(txt);
      if (parsed?.error) msg = parsed.error;
    } catch {
      // ignore non-json error body
    }
    throw new Error(msg);
  }
  const disp = resp.headers.get('Content-Disposition') || '';
  const match = /filename="([^"]+)"/i.exec(disp);
  const filename = match?.[1] || fallbackName;
  const blob = await resp.blob();
  const objUrl = URL.createObjectURL(blob);
  try {
    const a = document.createElement('a');
    a.href = objUrl;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
  } finally {
    URL.revokeObjectURL(objUrl);
  }
  return filename;
}

// --- Admin Auth ---

export function apiAdminAuthStatus(): Promise<AdminAuthStatusResponse> {
  return adminRequestJSON('/api/admin/auth/status');
}

export function apiAdminAuthLogin(body: {
  username: string;
  password: string;
  accessKey?: string;
}): Promise<AdminAuthLoginResponse> {
  return adminRequestJSON('/api/admin/auth/login', {
    method: 'POST',
    body: JSON.stringify(body),
  });
}

export function apiAdminAuthMe(token: string): Promise<AdminAuthMeResponse> {
  return adminRequestJSON('/api/admin/auth/me', {}, token);
}

export function apiAdminAuthLogout(token: string): Promise<{ loggedOut: boolean }> {
  return adminRequestJSON('/api/admin/auth/logout', { method: 'POST' }, token);
}

// --- Rooms, Notice & Catalog Operations ---

export function apiAdminOverview(token: string): Promise<AdminOverview> {
  return adminRequestJSON('/api/admin/overview', {}, token);
}

export function apiAdminSetNotice(token: string, text: string): Promise<{ adminNotice: string }> {
  return adminRequestJSON('/api/admin/notice', { method: 'POST', body: JSON.stringify({ text }) }, token);
}

export function apiAdminCreateRoom(
  token: string,
  name: string,
  mode: 'quick' | 'demo',
): Promise<{ room: RoomSummary }> {
  return adminRequestJSON('/api/admin/rooms', {
    method: 'POST',
    body: JSON.stringify({ name, mode }),
  }, token);
}

export function apiAdminAdvanceRoom(token: string, roomId: string): Promise<{ room: RoomSummary }> {
  return adminRequestJSON(`/api/admin/rooms/${encodeURIComponent(roomId)}/advance`, { method: 'POST' }, token);
}

export function apiAdminResetRoom(token: string, roomId: string): Promise<{ room: RoomSummary }> {
  return adminRequestJSON(`/api/admin/rooms/${encodeURIComponent(roomId)}/reset`, { method: 'POST' }, token);
}

export function apiAdminAbortRoom(token: string, roomId: string): Promise<{ room: RoomSummary }> {
  return adminRequestJSON(`/api/admin/rooms/${encodeURIComponent(roomId)}/abort`, { method: 'POST' }, token);
}

export function apiAdminDeleteRoom(token: string, roomId: string): Promise<{ deleted: string }> {
  return adminRequestJSON(`/api/admin/rooms/${encodeURIComponent(roomId)}`, { method: 'DELETE' }, token);
}

export function apiAdminRoomActors(
  token: string,
  roomId: string,
): Promise<{ roomId: string; mode: string; actors: AdminRoomActorSummary[] }> {
  return adminRequestJSON(`/api/admin/rooms/${encodeURIComponent(roomId)}/actors`, {}, token);
}

export function apiAdminRoomGrantItem(
  token: string,
  roomId: string,
  body: {
    actorId?: number;
    templateId: string;
    effect?: number;
    stack?: number;
    flags?: string[];
    allowQuick?: boolean;
  },
): Promise<{ granted: ItemSpec; delivery: string }> {
  return adminRequestJSON(`/api/admin/rooms/${encodeURIComponent(roomId)}/grant-item`, {
    method: 'POST',
    body: JSON.stringify(body),
  }, token);
}

export function apiAdminCatalogHealth(token: string): Promise<{ health: CatalogHealthReport }> {
  return adminRequestJSON('/api/admin/catalog/health', {}, token);
}

export function apiAdminCatalogItems(
  token: string,
  params: {
    q?: string;
    category?: string;
    kind?: string;
    weaponClass?: string;
    behavior?: string;
    artStatus?: string;
    npcId?: number;
    seriesId?: string;
    deprecatedOnly?: boolean;
    limit?: number;
    offset?: number;
    sortBy?: string;
    sortDir?: 'asc' | 'desc';
  } = {},
): Promise<{
  total: number;
  offset: number;
  limit: number;
  summary?: AdminItemArtSummary;
  items: AdminCatalogItemEntry[];
}> {
  const qs = new URLSearchParams();
  if (params.q) qs.set('q', params.q);
  if (params.category) qs.set('category', params.category);
  if (params.kind) qs.set('kind', params.kind);
  if (params.weaponClass) qs.set('weaponClass', params.weaponClass);
  if (params.behavior) qs.set('behavior', params.behavior);
  if (params.artStatus) qs.set('artStatus', params.artStatus);
  if (params.npcId && params.npcId > 0) qs.set('npcId', String(params.npcId));
  if (params.seriesId) qs.set('seriesId', params.seriesId);
  if (params.deprecatedOnly) qs.set('deprecatedOnly', '1');
  if (params.limit !== undefined) qs.set('limit', String(params.limit));
  if (params.offset !== undefined) qs.set('offset', String(params.offset));
  if (params.sortBy) qs.set('sortBy', params.sortBy);
  if (params.sortDir) qs.set('sortDir', params.sortDir);
  return adminRequestJSON(`/api/admin/catalog/items?${qs.toString()}`, {}, token);
}

export function apiAdminCatalogProjectiles(token: string): Promise<AdminProjectilesCatalogResponse> {
  return adminRequestJSON('/api/admin/catalog/projectiles', {}, token);
}

export function apiAdminCatalogValidate(
  token: string,
): Promise<{ ok: boolean; health?: CatalogHealthReport; error?: string }> {
  return adminRequestJSON('/api/admin/catalog/validate', { method: 'POST' }, token);
}

export function apiAdminCatalogReload(
  token: string,
): Promise<{ reloaded: boolean; health: CatalogHealthReport }> {
  return adminRequestJSON('/api/admin/catalog/reload', { method: 'POST' }, token);
}

// --- Users, Rewards & Admin Mail ---

export function apiAdminSetUserRole(
  token: string,
  userId: number,
  role: 'admin' | 'player',
): Promise<{ user: AuthUser }> {
  return adminRequestJSON(`/api/admin/users/${userId}/role`, {
    method: 'POST',
    body: JSON.stringify({ role }),
  }, token);
}

export function apiAdminAdjustUserCredits(
  token: string,
  userId: number,
  body: { deltaCredits: number; deltaCredits2: number; note?: string },
): Promise<AdminUserCreditsResponse> {
  return adminRequestJSON(`/api/admin/users/${userId}/credits`, {
    method: 'POST',
    body: JSON.stringify(body),
  }, token);
}

export function apiAdminResetUserPassword(
  token: string,
  userId: number,
  newPassword: string,
): Promise<{ userId: number; updated: boolean }> {
  return adminRequestJSON(`/api/admin/users/${userId}/password`, {
    method: 'POST',
    body: JSON.stringify({ newPassword }),
  }, token);
}

export function apiAdminSendMessage(
  token: string,
  body: MessagesSendRequest,
): Promise<{ sentCount: number; broadcastAll?: boolean }> {
  return adminRequestJSON('/api/admin/messages/send', {
    method: 'POST',
    body: JSON.stringify(body),
  }, token);
}

export function apiAdminSettleRewards(
  token: string,
  body: {
    username?: string;
    achId?: number;
    progress?: number;
    stage?: number;
    titleId?: number;
    source?: string;
  },
): Promise<{ user: AuthUser; rewardLogs: UserRewardLog[]; unlockedTitles: Array<{ titleId: number }>; title?: TitleSpec }> {
  return adminRequestJSON('/api/admin/rewards/settle', {
    method: 'POST',
    body: JSON.stringify(body),
  }, token);
}

// --- Visual DB Explorer & Config Center & Audit/Backup ---

export function apiAdminDbTables(token: string): Promise<AdminDbTablesResponse> {
  return adminRequestJSON('/api/admin/db/tables', {}, token);
}

export function apiAdminDbTableRows(
  token: string,
  table: string,
  params: { q?: string; limit?: number; offset?: number } = {},
): Promise<AdminDbTableRowsResponse> {
  const qs = new URLSearchParams();
  if (params.q) qs.set('q', params.q);
  if (params.limit !== undefined) qs.set('limit', String(params.limit));
  if (params.offset !== undefined) qs.set('offset', String(params.offset));
  const suffix = qs.toString() ? `?${qs.toString()}` : '';
  return adminRequestJSON(`/api/admin/db/tables/${encodeURIComponent(table)}${suffix}`, {}, token);
}

export function apiAdminDbQuery(token: string, sql: string): Promise<AdminDbQueryResponse> {
  return adminRequestJSON('/api/admin/db/query', {
    method: 'POST',
    body: JSON.stringify({ sql }),
  }, token);
}

export function apiAdminConfigsList(token: string): Promise<AdminConfigsListResponse> {
  return adminRequestJSON('/api/admin/configs', {}, token);
}

export function apiAdminConfigRefs(token: string): Promise<AdminConfigRefsResponse> {
  return adminRequestJSON('/api/admin/configs/refs', {}, token);
}

export function apiAdminConfigGetFile(token: string, path: string): Promise<AdminConfigFileContentResponse> {
  const qs = new URLSearchParams({ path });
  return adminRequestJSON(`/api/admin/configs/file?${qs.toString()}`, {}, token);
}

export function apiAdminConfigSaveFile(
  token: string,
  body: { path: string; content: string; expectedSha256?: string },
): Promise<AdminConfigSaveResponse> {
  return adminRequestJSON('/api/admin/configs/file', {
    method: 'PUT',
    body: JSON.stringify(body),
  }, token);
}

export function apiAdminAuditList(
  token: string,
  params: { action?: string; limit?: number; offset?: number } = {},
): Promise<AdminAuditListResponse> {
  const qs = new URLSearchParams();
  if (params.action) qs.set('action', params.action);
  if (params.limit !== undefined) qs.set('limit', String(params.limit));
  if (params.offset !== undefined) qs.set('offset', String(params.offset));
  const suffix = qs.toString() ? `?${qs.toString()}` : '';
  return adminRequestJSON(`/api/admin/audit${suffix}`, {}, token);
}

// --- Developer Studio APIs (/api/dev/*) ---

export function apiDevListMaps(token: string): Promise<{ maps: DevMapSummary[] }> {
  return adminRequestJSON('/api/dev/maps', {}, token);
}

export function apiDevGetMap(token: string, mapId: number, branchIdx = 0): Promise<DevMapDetail> {
  return adminRequestJSON(`/api/dev/maps/${mapId}?branch=${branchIdx}`, {}, token);
}

export function apiDevSaveMapSpatial(
  token: string,
  mapId: number,
  branchIdx: number,
  spatial: DevMapSpatial,
): Promise<{ saved: boolean; hasCustomSpatial: boolean; effectiveSpatial: DevMapSpatial }> {
  return adminRequestJSON(`/api/dev/maps/${mapId}/spatial`, {
    method: 'PUT',
    body: JSON.stringify({ branchIdx, spatial }),
  }, token);
}

export function apiDevApplyMapPreset(
  token: string,
  mapId: number,
  branchIdx: number,
  clear = false,
): Promise<{ saved: boolean; hasCustomSpatial: boolean; effectiveSpatial: DevMapSpatial }> {
  return adminRequestJSON(`/api/dev/maps/${mapId}/spatial/apply-preset`, {
    method: 'POST',
    body: JSON.stringify({ branchIdx, clear }),
  }, token);
}

export function apiDevSaveMapSpawns(
  token: string,
  mapId: number,
  payload: {
    branchIdx: number;
    itemSpawns: Array<{
      areaStage: number;
      count: number;
      spawnTier: string;
      templateId: string;
      flags?: string[];
      effect?: number;
      stack?: number;
    }>;
    npcSpawns?: Record<number, number>;
  },
): Promise<{ saved: boolean; resolvedSpawns: DevMapItemSpawn[]; npcSpawns: Record<string, number> }> {
  return adminRequestJSON(`/api/dev/maps/${mapId}/spawns`, {
    method: 'PUT',
    body: JSON.stringify(payload),
  }, token);
}

export function apiDevRebalanceMapLoot(
  token: string,
  mapId: number,
  payload: DevLootRebalanceRequest,
): Promise<DevLootRebalanceResult> {
  return adminRequestJSON(`/api/dev/maps/${mapId}/rebalance-loot`, {
    method: 'POST',
    body: JSON.stringify(payload),
  }, token);
}

export function apiDevListNpcs(
  token: string,
  params: { q?: string; tier?: string } = {},
): Promise<{ npcs: DevNpcDef[]; total: number }> {
  const qs = new URLSearchParams();
  if (params.q) qs.set('q', params.q);
  if (params.tier) qs.set('tier', params.tier);
  const qStr = qs.toString();
  return adminRequestJSON(`/api/dev/npcs${qStr ? `?${qStr}` : ''}`, {}, token);
}

export function apiDevCreateNpc(
  token: string,
  npc: Omit<DevNpcDef, 'id'> & { id?: number },
): Promise<{ npc: DevNpcDef; saved: boolean }> {
  return adminRequestJSON('/api/dev/npcs', {
    method: 'POST',
    body: JSON.stringify(npc),
  }, token);
}

export function apiDevUpdateNpc(
  token: string,
  npcId: number,
  npc: DevNpcDef,
): Promise<{ npc: DevNpcDef; saved: boolean }> {
  return adminRequestJSON(`/api/dev/npcs/${npcId}`, {
    method: 'PUT',
    body: JSON.stringify(npc),
  }, token);
}

export function apiDevDeleteNpc(token: string, npcId: number): Promise<{ deleted: number }> {
  return adminRequestJSON(`/api/dev/npcs/${npcId}`, { method: 'DELETE' }, token);
}

export function apiDevCreateItem(
  token: string,
  tmpl: Partial<ItemTemplate> & { name: string; kind: string; effect: number; stack: number },
): Promise<{ template: ItemTemplate; category: string; saved: boolean }> {
  return adminRequestJSON('/api/dev/items', {
    method: 'POST',
    body: JSON.stringify(tmpl),
  }, token);
}

export function apiDevUpdateItem(
  token: string,
  templateId: string,
  tmpl: ItemTemplate,
): Promise<{ template: ItemTemplate; category: string; saved: boolean }> {
  return adminRequestJSON(`/api/dev/items/${encodeURIComponent(templateId)}`, {
    method: 'PUT',
    body: JSON.stringify(tmpl),
  }, token);
}

export function apiDevDeleteItem(
  token: string,
  templateId: string,
  force = false,
): Promise<{ deleted: string }> {
  return adminRequestJSON(
    `/api/dev/items/${encodeURIComponent(templateId)}${force ? '?force=true' : ''}`,
    { method: 'DELETE' },
    token,
  );
}

export function apiDevInspectMaps(token: string, roomId?: string): Promise<DevInspectMapsResponse> {
  const qs = roomId ? `?room=${encodeURIComponent(roomId)}` : '';
  return adminRequestJSON(`/api/dev/inspect/maps${qs}`, {}, token);
}

export function apiDevInspectMap(token: string, templateId: string, roomId?: string): Promise<DevInspectMapResponse> {
  const qs = roomId ? `?room=${encodeURIComponent(roomId)}` : '';
  return adminRequestJSON(`/api/dev/inspect/map/${encodeURIComponent(templateId)}${qs}`, {}, token);
}

export function apiDevSaveInspectScreenshot(
  token: string,
  templateId: string,
  variant: 'clean' | 'overlay',
  dataUrl: string,
): Promise<DevInspectScreenshotResponse> {
  return adminRequestJSON(
    `/api/dev/inspect/map/${encodeURIComponent(templateId)}/screenshot`,
    {
      method: 'POST',
      body: JSON.stringify({ variant, dataUrl }),
    },
    token,
  );
}

export function apiDevTemplates(token: string): Promise<DevTemplatesListResponse> {
  return adminRequestJSON('/api/dev/templates', {}, token);
}

export function apiDevGetTemplate(token: string, templateId: string): Promise<MapTemplateV2> {
  return adminRequestJSON(`/api/dev/templates/${encodeURIComponent(templateId)}`, {}, token);
}

export function apiDevSaveTemplate(
  token: string,
  templateId: string,
  tmpl: MapTemplateV2,
): Promise<DevTemplateSaveResponse> {
  return adminRequestJSON(
    `/api/dev/templates/${encodeURIComponent(templateId)}`,
    {
      method: 'PUT',
      body: JSON.stringify(tmpl),
    },
    token,
  );
}

export function apiDevRoomShells(token: string): Promise<DevRoomShellsListResponse> {
  return adminRequestJSON('/api/dev/room-shells', {}, token);
}

export function apiDevGetRoomShell(token: string, shellId: string): Promise<RoomShellDef> {
  return adminRequestJSON(`/api/dev/room-shells/${encodeURIComponent(shellId)}`, {}, token);
}

export function apiDevSaveRoomShell(
  token: string,
  shellId: string,
  shell: RoomShellDef,
): Promise<DevRoomShellSaveResponse> {
  return adminRequestJSON(
    `/api/dev/room-shells/${encodeURIComponent(shellId)}`,
    {
      method: 'PUT',
      body: JSON.stringify(shell),
    },
    token,
  );
}

export function apiDevDeleteRoomShell(token: string, shellId: string): Promise<DevRoomShellDeleteResponse> {
  return adminRequestJSON(
    `/api/dev/room-shells/${encodeURIComponent(shellId)}`,
    { method: 'DELETE' },
    token,
  );
}

export function apiDevAssetsList(token: string, category?: string): Promise<DevAssetsListResponse> {
  const qs = category ? `?category=${encodeURIComponent(category)}` : '';
  return adminRequestJSON(`/api/dev/assets/list${qs}`, {}, token);
}

export function apiDevPrefabs(token: string): Promise<DevPrefabsResponse> {
  return adminRequestJSON('/api/dev/prefabs', {}, token);
}
