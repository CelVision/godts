import type { AuthUser, CatalogHealthReport } from '../game/types';

export interface AdminAuthStatusResponse {
  accessKeyRequired: boolean;
  adminAddrMode: string;
}

export interface AdminAuthLoginResponse {
  token: string;
  expiresAt: string;
  user: AuthUser;
  accessKeyRequired: boolean;
}

export interface AdminAuthMeResponse {
  user: AuthUser;
  expiresAt: string;
  accessKeyRequired: boolean;
}

export interface AdminDbColumnInfo {
  name: string;
  type: string;
  notNull: boolean;
  primaryKey: boolean;
  redacted: boolean;
}

export interface AdminDbTableSummary {
  name: string;
  rowCount: number;
  columns: AdminDbColumnInfo[];
}

export interface AdminDbTablesResponse {
  tables: AdminDbTableSummary[];
}

export interface AdminDbTableRowsResponse {
  table: string;
  total: number;
  limit: number;
  offset: number;
  columns: string[];
  rows: unknown[][];
}

export interface AdminDbQueryResponse {
  columns: string[];
  rows: unknown[][];
  rowCount: number;
  truncated: boolean;
  durationMs: number;
}

export interface AdminConfigFileSummary {
  path: string;
  category: string;
  sizeBytes: number;
  modifiedAt: string;
}

export interface AdminConfigsListResponse {
  dataDir: string;
  files: AdminConfigFileSummary[];
}

export interface AdminConfigFileContentResponse {
  path: string;
  category: string;
  content: string;
  sha256: string;
  sizeBytes: number;
  modifiedAt: string;
}

export interface AdminConfigSaveResponse {
  saved: boolean;
  path: string;
  sha256: string;
  reloaded: boolean;
  health: CatalogHealthReport;
}

export interface AdminConfigRefItem {
  templateId: string;
  name: string;
  kind: string;
  effect: number;
  stack: number;
}

export interface AdminConfigRefNpc {
  id: number;
  name: string;
  typeId: number;
  tier: string;
}

export interface AdminConfigRefMap {
  id: number;
  name: string;
}

export interface SkillAITriggerDef {
  policy?: string;
  cdSec?: number;
  minRangeM?: number;
  maxRangeM?: number;
  hpPctMax?: number;
  weight?: number;
  telegraphKind?: string;
  windupSec?: number;
  useRage?: boolean;
  rageCost?: number;
  ignoreResource?: boolean;
  warnKanji?: boolean;
}

export interface NpcSkillGrant {
  id: string;
  level?: number;
  choice?: string;
  active?: boolean;
  params?: Record<string, unknown>;
  aiOverride?: SkillAITriggerDef;
}

export interface AdminConfigRefSkill {
  id: string;
  name: string;
  scope: string;
  kind: string;
  diyAllowed: boolean;
  maxLevel?: number;
  desc: string;
  defaultAiTrigger?: SkillAITriggerDef;
}

export interface AdminConfigRefsResponse {
  items: Record<string, AdminConfigRefItem>;
  npcs: Record<string, AdminConfigRefNpc>;
  maps: Record<string, AdminConfigRefMap>;
  skills?: Record<string, AdminConfigRefSkill>;
}

export interface AdminAuditLog {
  id: number;
  adminUserId: number;
  adminName: string;
  action: string;
  target: string;
  detailJson: string;
  remoteAddr: string;
  status: string;
  createdAt: string;
}

export interface AdminAuditListResponse {
  total: number;
  limit: number;
  offset: number;
  items: AdminAuditLog[];
}

export interface AdminRoomActorSummary {
  actorId: number;
  userId: number;
  name: string;
  alive: boolean;
  mapId: number;
  mapName: string;
  clubId: number;
  weaponName: string;
  weaponTemplateId?: string;
}

export interface AdminUserCreditsResponse {
  user: AuthUser;
  deltaCredits: number;
  deltaCredits2: number;
}
