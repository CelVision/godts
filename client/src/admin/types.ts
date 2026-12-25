import type { AuthUser, CatalogHealthReport, WorldSnapshot } from '../game/types';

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

export interface DevInspectMapSummary {
  templateId: string;
  slotId: number;
  branchId: number;
  name: string;
  biomeId: string;
  isIndoor: boolean;
  weatherExposure: number;
  liveInRoom: boolean;
  obstacles: number;
  bakedWalls: number;
  terrainZones: number;
  containers: number;
  doors: number;
  devices: number;
  issueCount: number;
}

export interface DevInspectMapsResponse {
  roomId: string;
  maps: DevInspectMapSummary[];
}

export interface DevInspectAuditIssue {
  severity: string;
  code: string;
  entityId?: string;
  message: string;
  x: number;
  y: number;
}

export interface DevInspectAuditSummary {
  walls: number;
  bakedWalls: number;
  covers: number;
  pillars: number;
  trees: number;
  bushes: number;
  canopies: number;
  terrainZones: number;
  containers: number;
  doors: number;
  devices: number;
  groundItems: number;
  hiddenItems: number;
  npcs: number;
  issues: DevInspectAuditIssue[];
}

export interface DevInspectMapResponse {
  roomId: string;
  template: Record<string, unknown> | null;
  snapshot: WorldSnapshot;
  audit: DevInspectAuditSummary;
  hasSavedClean: boolean;
  hasSavedOverlay: boolean;
}

export interface DevInspectScreenshotRequest {
  variant: 'clean' | 'overlay';
  dataUrl: string;
}

export interface DevInspectScreenshotResponse {
  ok: boolean;
  templateId: string;
  variant: string;
  path: string;
  bytes: number;
}

export interface Vec2 {
  x: number;
  y: number;
}

export type ZoneTag =
  | 'player_tp_safe'
  | 'no_player_tp'
  | 'npc_forbidden'
  | 'no_loot_spawn'
  | 'no_trap_spawn'
  | 'indoor_shelter'
  | 'full_lit_interior'
  | 'dark_room_roof'
  | 'water_deep'
  | 'water_wadeable';

export interface VisualSpec {
  asset: string;
  layer?: string;
  uv?: [number, number, number, number];
}

export interface RoofSpec {
  mode?: 'none' | 'dark_room_fade' | string;
  asset?: string;
}

export interface ShellColliderDef {
  id: string;
  shape: 'rect' | 'circle' | 'polygon';
  x?: number;
  y?: number;
  w?: number;
  h?: number;
  cx?: number;
  cy?: number;
  r?: number;
  points?: Vec2[];
  heightClass?: 'high' | 'low' | 'glass' | string;
  blocksMove: boolean;
  blocksBullets: boolean;
  blocksBlast: boolean;
  blocksVision: boolean;
  castsShadow: boolean;
}

export interface ShellDoorSlot {
  id: string;
  x: number;
  y: number;
  w: number;
  h: number;
  rotDeg?: number;
  defaultDevice?: string;
}

export interface ShellContainerSlot {
  id: string;
  x: number;
  y: number;
  rotDeg?: number;
  allowedTags?: string[];
}

export interface ZoneRegion {
  id: string;
  label?: string;
  shape: 'rect' | 'circle' | 'polygon';
  x?: number;
  y?: number;
  w?: number;
  h?: number;
  cx?: number;
  cy?: number;
  r?: number;
  points?: Vec2[];
  floorTileId?: string;
  tags?: string[];
}

export interface RoomShellDef {
  shellId: string;
  name: string;
  pxPerMeter?: number;
  worldW: number;
  worldH: number;
  visual: VisualSpec;
  roof?: RoofSpec;
  colliders?: ShellColliderDef[];
  doorSlots?: ShellDoorSlot[];
  containerSlots?: ShellContainerSlot[];
  interiorZone?: ZoneRegion | null;
  tags?: string[];
  notes?: string;
}

export interface BaseFloorSpec {
  asset: string;
  tileMeters: number;
  isFullMap?: boolean;
}

export interface RoomFramePlacement {
  id: string;
  shellId: string;
  x: number;
  y: number;
  rotDeg?: number;
}

export interface SceneEntity {
  id: string;
  prefabId: string;
  x: number;
  y: number;
  w?: number;
  h?: number;
  rotDeg?: number;
  asset?: string;
  layer?: string;
  heightClass?: string;
  blocksMove?: boolean;
  blocksBullets?: boolean;
  blocksBlast?: boolean;
  blocksVision?: boolean;
  castsShadow?: boolean;
  animKind?: string;
  tags?: string[];
}

export interface DevTemplateSummary {
  templateId: string;
  slotId: number;
  branchId: number;
  name: string;
  biomeId: string;
  isIndoor: boolean;
  weatherExposure: number;
  obstacles: number;
  terrainZones: number;
  devices: number;
  containers: number;
  needsAuthoring?: boolean;
  schemaVersion?: number;
  roomFrames?: number;
  buildings?: number;
  outdoorEntities?: number;
  zoneRegions?: number;
}

export interface DevTemplatesListResponse {
  templates: DevTemplateSummary[];
}

export interface DevTemplateSaveResponse {
  ok: boolean;
  templateId: string;
}

export interface BuildingPlacement {
  id: string;
  buildingId: string;
  x: number;
  y: number;
  rotDeg?: number;
}

export interface OutdoorEntityPlacement {
  id: string;
  atomId: string;
  x: number;
  y: number;
  rotDeg?: number;
  tags?: string[];
}

export interface MapTemplateV2 {
  schemaVersion?: number;
  templateId: string;
  slotId: number;
  branchId: number;
  name: string;
  description?: string;
  tag?: string;
  bg?: string;
  thumbnail?: string;
  biomeId: string;
  isIndoor: boolean;
  weatherExposure: number;
  allowEmptyLoot?: boolean;
  _needsAuthoring?: boolean;
  flags?: string[];
  events?: string[];
  baseFloor?: BaseFloorSpec;
  roomFrames?: RoomFramePlacement[];
  buildings?: BuildingPlacement[];
  outdoorEntities?: OutdoorEntityPlacement[];
  entities?: SceneEntity[];
  zoneRegions?: ZoneRegion[];
  spatial: Record<string, unknown>;
  devices?: Array<Record<string, unknown>>;
  containers?: Array<Record<string, unknown>>;
  lootPools?: Array<Record<string, unknown>>;
  itemSpawns?: Array<Record<string, unknown>>;
  npcSpawns?: Record<string, number>;
  npcSpawnPoints?: Record<string, Array<Vec2 & { name?: string }>>;
  [key: string]: unknown;
}

export interface DevRoomShellsListResponse {
  shells: RoomShellDef[];
}

export interface DevRoomShellSaveResponse {
  ok: boolean;
  shellId: string;
  shell: RoomShellDef | null;
}

export interface DevRoomShellDeleteResponse {
  deleted: string;
}

export interface DevRoomShellDeleteConflictResponse {
  error: string;
  referencedBy: string[];
}

export interface DevAssetEntry {
  path: string;
  category: string;
  name: string;
  sizeBytes: number;
}

export interface DevAssetsListResponse {
  assets: DevAssetEntry[];
}

export interface DevPrefabAtomSummary {
  atomId: string;
  name: string;
  category: string;
  worldW: number;
  worldH: number;
  layer?: string;
  asset?: string;
}

export interface DevPrefabRoomSummary {
  roomId: string;
  name: string;
  gridW: number;
  gridH: number;
  parts: number;
}

export interface DevPrefabBuildingSummary {
  buildingId: string;
  name: string;
  worldW: number;
  worldH: number;
  rooms: number;
  skinEnabled?: boolean;
  skinAsset?: string;
  iouScore?: number;
}

export interface DevPrefabsResponse {
  atoms: DevPrefabAtomSummary[];
  rooms: DevPrefabRoomSummary[];
  buildings: DevPrefabBuildingSummary[];
}
