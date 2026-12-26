export interface EquipSlotView {
  slot: string;
  templateId?: string;
  iconId?: string;
  itemId?: string;
  originName?: string;
  enhanceLv?: number;
  behaviorId?: string;
  weaponClass?: string;
  name: string;
  kind: string;
  effect: number;
  stack: number;
  maxStack?: number;
  flags?: string[];
}

export interface ActorView {
  entryNo?: number;
  gender?: 'm' | 'f' | string;
  id: number;
  name: string;
  activeTitle?: string;
  activeTitleId?: number;
  activeTitleCss?: string;
  isBot: boolean;
  tier: string;
  npcType?: number;
  npcTypeName?: string;
  level: number;
  radiusM: number;
  avatar: string;
  clubId: number;
  clubName: string;
  clubWeaponKey: string;
  clubTier?: string;
  clubTags?: string[];
  teamId?: string;
  relation?: string;
  interactive?: boolean;
  weaponKey: string;
  weaponIconId?: string;
  weaponModeIdx?: number;
  weaponAltKey?: string;
  weaponClass?: string;
  weaponName: string;
  weaponMatched: boolean;
  orbitVisual?: string;
  scopeFogRadiusM?: number;
  weaponEffect?: number;
  weaponStack?: number;
  weaponMaxStack?: number;
  weaponFlags?: string[];
  offhandKey?: string;
  offhandIconId?: string;
  offhandName?: string;
  offhandClass?: string;
  offhandEffect?: number;
  offhandStack?: number;
  offhandMaxStack?: number;
  offhandFlags?: string[];
  stance: 'loot' | 'combat' | 'stealth_defend' | 'heal';
  x: number;
  y: number;
  aimYaw: number;

  hpState: string;
  spState: string;
  rageState: string;
  wepeState: string;
  injuries: string;
  ailments: string;

  hp: number;
  maxHp: number;
  sp: number;
  maxSp: number;
  att?: number;
  def?: number;
  baseAtt?: number;
  baseDef?: number;
  ss?: number;
  maxSs?: number;
  singCd?: number;
  rp?: number;
  exp?: number;
  expNext?: number;
  rage?: number;
  money?: number;
  skillPoints?: number;
  hacked?: boolean;
  consoleUnlocked?: boolean;
  consoleNoButton?: boolean;
  consoleLastResult?: string;
  proficiencies?: Record<string, number>;
  equipment?: EquipSlotView[];
  skillLevels?: Record<string, number>;
  grantedSkills?: string[];
  armedSkillId?: string;
  skillCds?: Record<string, number>;
  skillUses?: Record<string, number>;
  skillChoices?: Record<string, string>;
  enchantStacks?: Record<string, number>;
  buffTimers?: Record<string, number>;
  inShopMap?: boolean;
  teleportPhase?: '' | 'casting' | 'transition' | 'materializing' | 'ghost';
  teleportLeft?: number;
  teleportTarget?: string;
  channelKind?: string;
  channelLabel?: string;
  channelPct?: number;
  channelLeft?: number;
  channelCanMove?: boolean;
  recoilFxKind?: '' | 'recoil_heavy' | 'recoil_light';
  recoilFxLeft?: number;
  fireSlowLeft?: number;
  gunSpreadDeg?: number;
  gunMaxSpreadDeg?: number;
  gunButtReady?: boolean;

  magAmmo: number;
  magMax: number;
  reloadLeft: number;
  unreloadable?: boolean;
  requiredAmmoKind?: string;
  requiredAmmoLabel?: string;
  mobilityCd: number;
  activeCd: number;
  enemyVisionM: number;
  itemSenseM: number;
  sectorBonusM: number;
  sectorHalfDeg: number;
  detectRadiusM: number;
  trapDetectRadiusM?: number;
  superArmor: boolean;
  invulnerable: boolean;
  stealth: boolean;
  camoStealth?: boolean;
  bushRevealed?: boolean;
  attackWindup?: boolean;
  inWater?: boolean;
  sprinting: boolean;
  dashing?: boolean;
  rolling?: boolean;
  charging?: boolean;
  phaseWindupPct?: number;
  phaseLeft?: number;
  speedMps: number;
  deflecting: boolean;
  staggered: boolean;
  stunned: boolean;
  slowed: boolean;
  shieldFlashLeft?: number;
  barrierMask?: number;
  barrierHeatPct?: number;
  drainAuraMask?: number;
  unbrokenTalent: boolean;
  aimingThrow?: boolean;
  aimDistM?: number;
  attackCharging?: boolean;
  attackChargePct?: number;
  brickChaseLeft?: number;
  armedMines: number;
  pendingMines: number;
  maxMines: number;
  kills: number;
  alive: boolean;
  disconnected?: boolean;
}

export interface MapListEntry {
  id: number;
  name: string;
  templateId?: string;
  biomeId?: string;
  thumbnail?: string;
  tag: string;
  description: string;
  gridCoord?: string;
  isDeepZone: boolean;
  restricted: boolean;
  nextRestricted?: boolean;
  isShop: boolean;
  npcCount: number;
}

export type LootExpectation = Pick<BagItemView, 'name' | 'kind' | 'stack' | 'effect' | 'templateId' | 'enhanceLv' | 'flags'>;
export interface LootPayload {
  itemId?: number;
  chestId?: number;
  corpseId?: number;
  itemIdx?: number;
  targetSlot: number;
  source?: LootExpectation;
  destination?: LootExpectation;
  requireEmpty?: boolean;
  requireMerge?: boolean;
}

export interface GroundItemView {
  id: number;
  templateId?: string;
  iconId?: string;
  itemId?: string;
  originName?: string;
  enhanceLv?: number;
  behaviorId?: string;
  weaponClass?: string;
  name: string;
  kind: string;
  effect: number;
  stack: number;
  maxStack?: number;
  flags?: string[];
  x: number;
  y: number;
  tier: string;
}

export interface TrapView {
  id: number;
  ownerId: number;
  name: string;
  x: number;
  y: number;
  radiusM: number;
  discoverRadiusM: number;
  isNatural: boolean;
}

export interface RadarMarkerView {
  id: number;
  name: string;
  kind: 'player' | 'npc' | 'boss' | string;
  x: number;
  y: number;
  mapId: number;
  mapName: string;
  isBoss?: boolean;
}

export interface RadarColumnView {
  key: string;
  label: string;
}

export interface RadarMapRowView {
  mapId: number;
  mapName: string;
  gridCoord?: string;
  isCurrent?: boolean;
  restricted?: boolean;
  masked?: boolean;
  counts?: Record<string, number>;
  total?: number;
  otherNote?: string;
}

export interface RadarReportView {
  scanSeq: number;
  deviceName: string;
  isWide: boolean;
  chargeLeft: number;
  hacked?: boolean;
  duelMode?: boolean;
  columns: RadarColumnView[];
  rows: RadarMapRowView[];
  totals?: Record<string, number>;
  scannedAt: number;
}

export interface ItemPromptView {
  promptSeq: number;
  kind: 'hint' | 'notice' | 'alert' | string;
  title: string;
  body: string;
  deviceName?: string;
}

export interface ChestView {
  reachDistanceM?: number;
  id: number;
  tier?: 'large' | 'small' | string;
  containerId?: string;
  prefabId?: string;
  label?: string;
  verb?: string;
  interactScript?: 'instant_free' | 'instant_sp' | 'channel_noisy' | 'locked_key' | string;
  spCost?: number;
  capacity?: number;
  locked?: boolean;
  dormant?: boolean;
  unlockStage?: number;
  unlockKey?: string;
  searchSec?: number;
  searchProgress?: number;
  solid?: boolean;
  colliderW?: number;
  colliderH?: number;
  visualW?: number;
  visualH?: number;
  x: number;
  y: number;
  opened: boolean;
  itemCount?: number;
  items?: BagItemView[];
}

export interface CorpseView {
  id: number;
  name: string;
  avatar: string;
  x: number;
  y: number;
  ttl: number;
  money: number;
  items?: BagItemView[];
}

export interface DoorView {
  points?: Array<{ x: number; y: number }>;
  id: string;
  deviceId?: string;
  prefabId?: string;
  deviceKind: 'door_blast' | 'door_iron' | 'door_glass' | string;
  label?: string;
  groupTag?: string;
  x: number;
  y: number;
  w: number;
  h: number;
  open: boolean;
  locked?: boolean;
  unlockKey?: string;
}

export interface DeviceView {
  id: string;
  deviceId?: string;
  prefabId?: string;
  deviceKind: string;
  label?: string;
  verb?: string;
  groupTag?: string;
  state?: string;
  x: number;
  y: number;
  w: number;
  h: number;
  interactRadiusM?: number;
}

export interface ObstacleView {
  id: string;
  points?: Array<{ x: number; y: number }>;
  /** Missing follows physics, [] is transparent, other polygons have their own world bounds. */
  visionPoints?: Array<{ x: number; y: number }>;
  /** Continuous sprite surface. Only its own projected shadow excludes this footprint. */
  shadowGroup?: string;
  bushMask?: { cols: number; rows: number; bits: string };
  /** In terrainZones, 'void' blocks movement and spawns without water effects or shadows. */
  kind?: string;
  style?: string;
  x: number;
  y: number;
  w: number;
  h: number;
}

export interface SceneryView {
  id: string;
  kind: string;
  style?: string;
  label?: string;
  x: number;
  y: number;
  w: number;
  h: number;
}

export interface ProjectileView {
  id: number;
  ownerId: number;
  kind: string;
  iconId?: string;
  spriteKey?: string;
  subPattern?: string;
  shape?: string;
  color?: string;
  colors?: string[];
  radiusM?: number;
  x: number;
  y: number;
  vx: number;
  vy: number;
  startX?: number;
  startY?: number;
  targetX?: number;
  targetY?: number;
  landRadiusM?: number;
  lobbed?: boolean;
  arcProgress?: number;
}

export interface MineView {
  id: number;
  ownerId: number;
  iconId?: string;
  elem?: string;
  x: number;
  y: number;
  armed: boolean;
  armPct: number;
  radiusM: number;
}

export interface SlashView {
  id: number;
  ownerId: number;
  kind: string;
  subKind?: string;
  weaponIconId?: string;
  comboStep?: number;
  elem?: string;
  color?: string;
  colors?: string[];
  x: number;
  y: number;
  yaw: number;
  minRadiusM?: number;
  radiusM: number;
  widthM?: number;
  arcDeg: number;
  ttl: number;
}

export interface SmokeView {
  id: number;
  x: number;
  y: number;
  radiusM: number;
  ttl: number;
}

export interface SoundPingView {
  id: number;
  kind: string;
  x: number;
  y: number;
  ttl: number;
}

export interface CombatFloatView {
  id: number;
  x: number;
  y: number;
  text: string;
  color: 'phys' | 'elem' | 'crit' | 'shield' | 'recoil' | 'heal' | string;
  tags?: string[];
  ttl: number;
}

export interface SpeechEvent {
  id: number;
  actorId: number;
  speaker: string;
  avatar?: string;
  kind: 'meet' | 'combat' | 'critical' | 'kill' | 'lastword' | string;
  color?: string;
  text: string;
  mapId: number;
  mapName?: string;
  x: number;
  y: number;
  durationS: number;
  global?: boolean;
}

export interface StoryLine {
  speaker?: string;
  color?: string;
  text: string;
}

export interface StoryPage {
  id: string;
  title?: string;
  image?: string;
  bannerTitle?: string;
  bannerSubtitle?: string;
  effect?: 'origin_wordcloud' | 'timeline_echo' | 'crimson_break' | 'glitch_hint' | 'epilogue' | string;
  wordCloud?: string[];
  lines: StoryLine[];
}

export interface EntryStoryBundle {
  liangliangWelcome?: string[];
  liangliangConfirm?: string[];
  openingClassic?: StoryPage[];
  openingModern?: StoryPage[];
}

export interface BagItemView {
  slot: number;
  templateId?: string;
  iconId?: string;
  itemId?: string;
  originName?: string;
  enhanceLv?: number;
  behaviorId?: string;
  weaponClass?: string;
  name: string;
  kind: string;
  effect: number;
  stack: number;
  maxStack?: number;
  flags?: string[];
  isEquipment: boolean;
  isAmmo?: boolean;
  needsTarget?: boolean;
  targetKind?: string;
}

export interface NpcTierKillsView {
  minion: number;
  hologram: number;
  artisan: number;
  boss: number;
  special: number;
  total: number;
}

export interface ReportTimelineEntry {
  elapsedSec: number;
  newsType?: string;
  text: string;
  isFatal?: boolean;
}

export interface ReportCommentLine {
  who: 'e' | 'p' | string;
  text: string;
}

export interface InvestigationReportView {
  kind: 'death' | 'victory' | 'dissolve' | string;
  stateCode?: number;
  endingType?: string;
  headline: string;
  narrative?: string;
  killerName?: string;
  lastWord?: string;
  roomId?: string;
  matchId?: number;
  roomMode?: string;
  actorName: string;
  avatar: string;
  activeTitleId?: number;
  activeTitle?: string;
  activeTitleCss?: string;
  clubName: string;
  level: number;
  finalMapName: string;
  weatherName: string;
  survivalSec: number;
  maxDamage: number;
  damageDealt: number;
  damageTaken: number;
  playerKills: number;
  npcKills: NpcTierKillsView;
  money: number;
  equipment: EquipSlotView[];
  bag: BagItemView[];
  timeline?: ReportTimelineEntry[];
  comments?: ReportCommentLine[];
  manifesto?: string;
  canEditManifesto?: boolean;
}

export interface MatchEndingView {
  endingType: string;
  matchId?: number;
  title: string;
  winMode: number;
  isWinner: boolean;
  winnerNames?: string[];
  reason?: string;
  pages?: StoryPage[];
  report?: InvestigationReportView;
}

export interface DeathReportView {
  stateCode?: number;
  deathCause?: string;
  killerName?: string;
  lastWord?: string;
  pages?: StoryPage[];
  report?: InvestigationReportView;
}

export interface EventStoryView {
  badgeText: string;
  finishLabel?: string;
  pages: StoryPage[];
}

export interface ZoneRegionView {
  id: string;
  label?: string;
  shape: 'rect' | 'circle' | 'polygon' | string;
  x?: number;
  y?: number;
  w?: number;
  h?: number;
  cx?: number;
  cy?: number;
  r?: number;
  points?: Array<{ x: number; y: number }>;
  tags?: string[];
}

export interface WorldSnapshot {
  tick: number;
  roomMode?: 'quick' | 'demo' | string;
  mapId: number;
  mapName: string;
  templateId?: string;
  biomeId?: string;
  weatherExposure?: number;
  isIndoor?: boolean;
  self: ActorView;
  actors?: ActorView[];
  items?: GroundItemView[];
  traps?: TrapView[];
  radarMarkers?: RadarMarkerView[];
  chests?: ChestView[];
  nearChestId?: number;
  doors?: DoorView[];
  nearDoorId?: string;
  devices?: DeviceView[];
  nearDeviceId?: string;
  corpses?: CorpseView[];
  nearCorpseId?: number;
  staticIncluded?: boolean;
  mapsIncluded?: boolean;
  shopStockIncluded?: boolean;
  shopStock?: number[];
  obstacles?: ObstacleView[];
  bushes?: ObstacleView[];
  terrainZones?: ObstacleView[];
  zoneRegions?: ZoneRegionView[];
  scenery?: SceneryView[];
  projectiles?: ProjectileView[];
  mines?: MineView[];
  slashes?: SlashView[];
  smokes?: SmokeView[];
  soundPings?: SoundPingView[];
  combatFloats?: CombatFloatView[];
  speeches?: SpeechEvent[];
  inventory?: BagItemView[];
  teammates?: TeammateView[];
  maps?: MapListEntry[];
  alivePlayers?: number;
  matchPhase: string;
  restrictStage: number;
  maxRestrictStages: number;
  nextRestrictSec: number;
  weatherId: number;
  weatherName: string;
  bgmBooks?: string[];
  bgmReason?: string;
  nextRestrictMapIds?: number[];
  endingType?: string;
  endingReason?: string;
  winMode?: number;
  winnerNames?: string[];
  ending?: MatchEndingView;
  death?: DeathReportView;
  consoleApi?: number;
  consoleApiMax?: number;
  eventStory?: EventStoryView;
  radarReport?: RadarReportView;
  itemPrompt?: ItemPromptView;
  lastInputSeq: number;
  serverTimeMs?: number;
}

export interface ItemSpec {
  templateId?: string;
  itemId?: string;
  originName?: string;
  enhanceLv?: number;
  name: string;
  kind: string;
  effect: number;
  stack: number;
  flags?: string[];
  meta?: string;
}

export interface ItemParams {
  weatherId?: number;
  scanWide?: boolean;
  learnSkillId?: string;
  songKey?: string;
  isFruit?: boolean;
  presetPoisonId?: string;
  trapLevel?: string;
  dynamicOnly?: boolean;
  starterOnly?: boolean;
  needsTarget?: boolean;
  targetKind?: string;
  legacyMeta?: string;
}

export interface ItemTemplate {
  templateId: string;
  iconId?: string;
  name: string;
  kind: string;
  effect: number;
  stack: number;
  flags?: string[];
  meta?: string;
  behaviorId: string;
  params?: ItemParams;
  tags?: string[];
  deprecated?: boolean;
  weaponClass?: string;
  barrage?: {
    preset: string;
    subPattern?: string;
    shape?: string;
    colors?: string[];
  };
}

export interface ItemIconSpriteMeta {
  nativeAngle?: number;
  anchorX?: number;
  anchorY?: number;
  lengthSpan?: number;
  groundRotation?: number;
}

export interface PublicItemIconEntry {
  asset: string;
  worldAsset?: string;
  viewLayout?: string;
  resolution?: number;
  spriteMeta?: ItemIconSpriteMeta;
}

export interface PublicProjectileSpriteEntry {
  asset: string;
  group: string;
  shape: string;
  tintable: boolean;
  nativeAngle: number;
  scale?: number;
  spinRadPerSec?: number;
}

export interface ConfigItemIconsResponse {
  version: string;
  icons: Record<string, PublicItemIconEntry>;
  templateToIcon: Record<string, string>;
  nameToIcon: Record<string, string>;
  projectiles: Record<string, PublicProjectileSpriteEntry>;
}

export interface NpcItemOwner {
  npcId: number;
  name: string;
  avatar: string;
  slot: string;
}

export interface AdminItemCodexMeta {
  category: string;
  iconId?: string;
  asset?: string;
  worldAsset?: string;
  viewLayout?: string;
  resolution?: number;
  artStatus: 'custom' | 'missing' | string;
  seriesId?: string;
  netaSource?: string;
  anglePolicy?: string;
  expectedAngleDeg?: number;
  measuredAngleDeg?: number;
  calibratedDeg?: number;
  angleStatus?: string;
  sharedTemplateCount?: number;
  sharedTemplateIds?: string[];
  npcOwners?: NpcItemOwner[];
  poisonDisguiseOf?: string;
  barrageShape?: string;
}

export interface AdminCategoryArtStat {
  total: number;
  mapped: number;
}

export interface AdminNpcFilterOption {
  npcId: number;
  name: string;
  avatar: string;
}

export interface AdminItemArtSummary {
  totalTemplates: number;
  customMappedCount: number;
  uniqueIconsCount: number;
  dualViewCount: number;
  warnAngleCount: number;
  byCategory: Record<string, AdminCategoryArtStat>;
  npcOptions: AdminNpcFilterOption[];
}

export interface ProjectileSpriteAsset {
  spriteKey: string;
  group: string;
  shape: string;
  asset: string;
  resolution?: number;
  tintable: boolean;
  nativeAngle: number;
  scale?: number;
  spinRadPerSec?: number;
  status?: string;
  tier?: string;
  note?: string;
}

export interface AdminBarrageShapeSummary {
  shape: string;
  tier: string;
  count: number;
  examples: string[];
  spriteKey?: string;
  asset?: string;
  tintable?: boolean;
}

export interface AdminProjectilesCatalogResponse {
  version: string;
  sprites: ProjectileSpriteAsset[];
  barrageShapes: AdminBarrageShapeSummary[];
}

export interface ItemUsageRef {
  source: string;
  detail?: string;
}

export interface AdminCatalogItemEntry {
  template: ItemTemplate;
  whereUsedCount: number;
  whereUsed?: ItemUsageRef[];
  codex?: AdminItemCodexMeta;
}

export interface CatalogHealthReport {
  templateCount: number;
  categoryCounts: Record<string, number>;
  deprecatedTemplates?: string[];
  deprecatedStillUsed?: string[];
  unusedTemplates?: string[];
  unresolvedIngredients?: string[];
  unresolvedRefs?: string[];
}

export interface RecipeDef {
  class: string;
  stuff: string[];
  result: ItemSpec;
}

export interface SynchroRecipeDef {
  result: ItemSpec;
  star: number;
  reqTuner?: string;
  reqMaterials?: string[];
}

export interface OverlayRecipeDef {
  result: ItemSpec;
  star: number;
  materialCount: number;
}

export interface WepChangeRecipeDef {
  fromTemplateId?: string;
  from?: string;
  result: ItemSpec;
  reversible: boolean;
}

export interface SpecialCraftCatalog {
  version?: string;
  synchro: SynchroRecipeDef[];
  overlay: OverlayRecipeDef[];
  wepchange: WepChangeRecipeDef[];
}

export interface ShopCatalog {
  categories: Array<{ kind: number; name: string }>;
  items: Array<{
    kind: number;
    num: number;
    price: number;
    area: number;
    item: ItemSpec;
  }>;
}

export interface ClubTreeSkill {
  id: string;
  name: string;
  description: string;
  kind: 'passive' | 'battle' | 'active' | 'switch';
  slotKey?: string;
  unlockLevel?: number;
  maxLevel?: number;
  costs?: number[];
  rageCost?: number;
  cooldownSec?: number;
  maxUses?: number;
  mutexWith?: string;
  prereqDesc?: string;
  switchChoices?: string[];
}

export interface ClubInfoSummary {
  id: number;
  name: string;
  tier?: 'base' | 'advanced' | 'special' | string;
  selectable?: boolean;
  tags?: string[];
  prerequisiteClubIds?: number[];
  summary?: string;
  primaryWeaponKey: string;
  countersTarget: string;
  mobility: {
    id: string;
    name: string;
    type: string;
    cooldownSec?: number;
    staminaCost?: number;
    holdToSustain?: boolean;
  };
  passive: { id: string; name: string; description: string };
  active?: { id: string; name: string; description?: string; cooldownSec?: number; staminaCost?: number } | null;
  skillTree?: ClubTreeSkill[];
}

export interface TeammateView {
  id: number;
  name: string;
  avatar: string;
  mapId: number;
  mapName: string;
  x: number;
  y: number;
  hp: number;
  maxHp: number;
  weaponKey: string;
  alive: boolean;
  disconnected?: boolean;
}

export interface LogEntry {
  channel:
    | 'combat'
    | 'loot'
    | 'system'
    | 'dialogue'
    | 'lastword'
    | 'chat_public'
    | 'chat_team'
    | 'chat_story'
    | 'chat_lastword'
    | 'chat_notice'
    | 'chat_system'
    | 'achievement'
    | 'broadcast';
  sender?: string;
  teamId?: string;
  text: string;
  ts: string;
}

export interface AuthUser {
  id: number;
  username: string;
  displayName: string;
  role: 'admin' | 'player';
  avatar: string;
  gender?: 'f' | 'm' | string;
  motto?: string;
  killMsg?: string;
  lastWord?: string;
  activeTitleId?: number;
  credits?: number;
  credits2?: number;
  createdAt: string;
}

export interface TitleSpec {
  id: number;
  name: string;
  rarity: 'grey' | 'lime' | 'clan' | 'magenta' | 'orange' | 'rainbow' | string;
  cssClass?: string;
  flavor?: string;
  unlockDesc?: string;
  entryRewardDesc?: string;
  tooltip?: string;
  img?: string;
  entryBonus?: Record<string, unknown>;
}

export interface TitlesCatalogResponse {
  version: string;
  title2qiegao: number;
  titles: TitleSpec[];
}

export interface AchievementCategorySpec {
  key: string;
  name: string;
  desc: string;
}

export interface AchievementStageSpec {
  stage: number;
  name: string;
  desc: string;
  target: number;
  rewardTitleId?: number;
  rewardTitleName?: string;
  rewardCredits?: number;
  rewardCredits2?: number;
}

export interface AchievementSpec {
  id: number;
  category: string;
  name: string;
  maxStage?: number;
  completedName?: string;
  hidden?: boolean;
  daily?: boolean;
  countInCompletion: boolean;
  judgeReady: boolean;
  requestTemplates?: string[];
  lvlNames?: string[];
  icons?: string[];
  stages: AchievementStageSpec[];
}

export interface AchievementsCatalog {
  version: string;
  dailyRefreshHours: number;
  categories: AchievementCategorySpec[];
  diaryCategories: AchievementCategorySpec[];
  achievements: AchievementSpec[];
}

export interface UserCareerStats {
  totalMatches: number;
  wins: number;
  winRate: number;
  totalKills: number;
  totalDamage: number;
  maxDamage: number;
  totalSurvivalSec: number;
  favoriteClubId: number;
}

export interface UserMatchRecord {
  matchId: number;
  roomId: string;
  mode: string;
  endingType: string;
  clubId: number;
  kills: number;
  damageDealt: number;
  survivalSec: number;
  placement: number;
  isWinner: boolean;
  startedAt: string;
  endedAt?: string;
}

export interface UserAchievementRecord {
  userId: number;
  achId: number;
  stage: number;
  progressNum: number;
  progressJson?: string;
  completedAt?: string;
  updatedAt: string;
}

export interface UserTitleRecord {
  userId: number;
  titleId: number;
  source: string;
  unlockedAt: string;
}

export interface DailyChallengeState {
  activeIds: number[];
  refreshedAt: number;
  nextRefreshAt: number;
  cooldownSec: number;
  canRefresh: boolean;
}

export interface UserRewardLog {
  id: number;
  userId: number;
  kind: string;
  deltaCredits: number;
  deltaCredits2: number;
  titleId?: number;
  achId?: number;
  achStage?: number;
  note: string;
  createdAt: string;
}

export interface PlayerProfileResponse {
  user: AuthUser;
  isSelf: boolean;
  stats: UserCareerStats;
  recentMatches: UserMatchRecord[];
  activeTitle: TitleSpec | null;
  unlockedTitles: UserTitleRecord[];
  achievements: UserAchievementRecord[];
  daily: DailyChallengeState;
  title2qiegao?: number;
  rewardLogs?: UserRewardLog[];
}

export interface RoomSummary {
  id: string;
  name: string;
  mode: 'standard' | 'quick' | 'demo' | string;
  permanent?: boolean;
  ownerUserId?: number;
  roundNum?: number;
  phase: string;
  entryOpen?: boolean;
  autoEscape?: boolean;
  titlePerksEnabled?: boolean;
  restrictStage: number;
  maxRestrictStages: number;
  restrictIntervalSec?: number;
  areaAdd?: number;
  stopEntryStage?: number;
  comboStage?: number;
  nextRestrictSec: number;
  elapsedSec?: number;
  nextStartSec?: number;
  autoCloseSec?: number;
  weatherId?: number;
  weatherName: string;
  hacked?: boolean;
  restrictedCount: number;
  totalMaps: number;
  alivePlayers: number;
  validPlayers: number;
  deadPlayers: number;
  onlineSubscribers: number;
  highDamage?: number;
  highPlayer?: string;
  topPlayerKills?: number;
  topPlayerKiller?: string;
  redDefeated?: boolean;
  redDefeatedBy?: string;
  redDefeatedTarget?: string;
  redDefeatedMap?: string;
  endingType?: string;
  endingReason?: string;
  lastWinMode?: number;
  lastEndingType?: string;
  lastEndingTitle?: string;
  lastWinnerName?: string;
  lastHighDamage?: number;
  lastHighPlayer?: string;
  upcomingRestrictNames?: string[][];
  createdBy: string;
  createdAt: string;
}

export interface MatchRecord {
  id: number;
  roomId: string;
  mode: string;
  endingType: string;
  winnerUserId?: number;
  startedAt: string;
  endedAt?: string;
  summaryJson: string;
  winnerJson?: string;
  hasNewsLog?: boolean;
}

export interface MatchNewsEntry {
  seq: number;
  timestamp: number;
  elapsedSec: number;
  kind: string;
  newsType?: string;
  channel: string;
  sender?: string;
  mapId?: number;
  mapName?: string;
  text: string;
  lastWord?: string;
}

export interface RoomExtraHeadline {
  stamp: string;
  stampTone: 'preview' | 'brief' | 'extra' | 'urgent' | 'shock' | 'bombshell' | 'ended' | string;
  headline: string;
  lead: string;
  caption: string;
  seedInt: number;
  seedCode: string;
  weatherId: number;
  weatherName: string;
  focusMapId: number;
  focusMapName: string;
  restrictStage: number;
  restrictedCount: number;
  totalMaps: number;
  hacked?: boolean;
  phase: string;
  kills: number;
  alivePlayers: number;
  validPlayers: number;
  topPlayerKills?: number;
  topPlayerKiller?: string;
  redDefeated?: boolean;
  redDefeatedBy?: string;
  redDefeatedTarget?: string;
  redDefeatedMap?: string;
  latestEventKind?: string;
}

export interface RoomNewsSnapshot {
  room: RoomSummary;
  queryMode: 'last' | 'all' | 'chat';
  kindFilter?: string;
  latestSeq?: number;
  counts?: Record<string, number>;
  newsNotice?: string;
  restrictedNames: string[];
  hacked: boolean;
  combo: boolean;
  duel: boolean;
  extra?: RoomExtraHeadline;
  totalCount: number;
  events: MatchNewsEntry[];
}

export interface ArchivedItemSnapshot {
  slot: string;
  name: string;
  kind: string;
  kindLabel?: string;
  effect: number;
  stack: number;
  flags?: string[];
}

export interface WinnerActorSnapshot {
  actorId: number;
  userId?: number;
  name: string;
  avatar: string;
  gender: 'm' | 'f' | string;
  activeTitle?: string;
  activeTitleId?: number;
  activeTitleCss?: string;
  clubId: number;
  clubName: string;
  teamId?: string;
  level: number;
  exp: number;
  hp: number;
  maxHp: number;
  sp: number;
  maxSp: number;
  ss: number;
  maxSs: number;
  att: number;
  def: number;
  baseAtt: number;
  baseDef: number;
  money: number;
  rage: number;
  rp: number;
  kills: number;
  playerKills?: number;
  npcKills?: NpcTierKillsView;
  damageDealt: number;
  damageTaken?: number;
  maxDamage?: number;
  survivalSec: number;
  stanceIdx: number;
  injuries?: string;
  ailments?: string;
  mapId: number;
  mapName: string;
  weatherName?: string;
  motto?: string;
  manifesto?: string;
  proficiencies: Record<string, number>;
  weaponName: string;
  weaponEffect: number;
  weaponStack: number;
  equipment: ArchivedItemSnapshot[];
  bag: ArchivedItemSnapshot[];
}

export interface WinnerTitleBrief {
  actorId: number;
  name: string;
  titleId?: number;
  title?: string;
  cssClass?: string;
}

export interface MatchArchiveSummary {
  id: number;
  roomId: string;
  roomName: string;
  roundNum: number;
  mode: string;
  endingType: string;
  endingTitle: string;
  endingReason: string;
  winMode: number;
  winnerUserId?: number;
  winnerName?: string;
  winnerNames?: string[];
  winnerTitle?: string;
  winnerTitleId?: number;
  winnerTitleCss?: string;
  winnerTitles?: WinnerTitleBrief[];
  winnerAvatar?: string;
  winnerMotto?: string;
  winnerWeapon?: string;
  participantCnt: number;
  durationSec: number;
  highDamage: number;
  highPlayer?: string;
  highKills: number;
  highKillPlayer?: string;
  hasWinnerInfo: boolean;
  hasNewsLog: boolean;
  startedAt: string;
  endedAt?: string;
}

export interface MatchDetailResponse {
  match: MatchArchiveSummary;
  winners: WinnerActorSnapshot[];
  news: MatchNewsEntry[];
}

export interface LobbyOverview {
  version: string;
  adminNotice: string;
  rooms: RoomSummary[];
  recentMatches: MatchRecord[] | null;
  onlinePlayers: number;
  maxSmallRooms?: number;
}

export interface AdminOverview {
  adminNotice: string;
  rooms: RoomSummary[];
  users: AuthUser[];
  recentMatches: MatchRecord[] | null;
}

export interface EntryRollTicket {
  ticketId: string;
  roomId: string;
  userId: number;
  gender: 'm' | 'f' | string;
  motto?: string;
  killMsg?: string;
  lastWord?: string;
  baseAtt: number;
  baseDef: number;
  maxHp: number;
  maxSp: number;
  exp: number;
  money: number;
  weapon: ItemSpec;
  body: ItemSpec;
  bag: ItemSpec[];
  expiresAt: number;
}

export interface EntryRoomPreviewResponse {
  room: RoomSummary;
  ticket: EntryRollTicket;
  maps: MapListEntry[];
  clubs: ClubInfoSummary[];
  storyLines: string[];
  entryStories?: EntryStoryBundle;
}

export type RoomParticipationStatus = 'none' | 'alive' | 'eliminated' | 'escaped' | 'ended';

export interface SessionStatusResponse {
  active: boolean;
  roomId?: string;
  roomName?: string;
  sessionToken?: string;
  status?: RoomParticipationStatus;
  actorId?: number;
  actorName?: string;
  alive: boolean;
  eliminated?: boolean;
  escaped?: boolean;
  canRejoin?: boolean;
  canViewReport?: boolean;
  clubId?: number;
  avatar?: string;
  roundNum?: number;
  mapId?: number;
  mapName?: string;
  matchPhase?: string;
  deathCause?: string;
  endingType?: string;
  disconnected: boolean;
  awayInLobby: boolean;
  disconnectLeftSec: number;
}

export interface MyRoomSessionsResponse {
  sessions: SessionStatusResponse[];
  primary?: SessionStatusResponse | null;
}

export interface PlayerRoomReportResponse {
  roomId: string;
  roomName: string;
  roundNum: number;
  status: RoomParticipationStatus;
  report: InvestigationReportView;
  ending?: MatchEndingView;
  death?: DeathReportView;
}

export interface AudioTrack {
  name: string;
  url: string;
  type: string;
}

export interface AudioCatalog {
  version?: string;
  defaultVolume: number;
  eventBgm: Record<string, string[]>;
  plsBgm: Record<string, string[]>;
  regularBgm: string[];
  bgmBook: Record<string, number[]>;
  bgmList: AudioTrack[];
}

export interface DevMapSpatial {
  width: number;
  height: number;
  landmarks?: Array<{ name: string; kind: string; x: number; y: number }>;
  chestPoints?: Array<{ x: number; y: number }>;
  obstacles?: ObstacleView[];
  bushes?: ObstacleView[];
  terrainZones?: ObstacleView[];
  zoneRegions?: ZoneRegionView[];
  scenery?: SceneryView[];
}

export interface DevMapItemSpawn {
  areaStage: number;
  count: number;
  spawnTier: 'ground' | 'chest' | 'large_chest' | 'small_chest' | 'ground_forced' | string;
  item: ItemSpec;
  computedTier?: string;
}

export interface DevMapBranch {
  branchId: number;
  name: string;
  gridCoord?: string;
  description?: string;
  bg?: string;
  events?: string[];
  isIndoor: boolean;
  flags?: string[];
  tag?: string;
  itemSpawns?: DevMapItemSpawn[];
  npcSpawns?: Record<string, number>;
  spatial: DevMapSpatial;
}

export interface DevMapSummary {
  id: number;
  name: string;
  tag?: string;
  biome: string;
  branchesCount: number;
  obstacleCount: number;
  bushCount: number;
  sceneryCount: number;
  chestPointCount: number;
  itemSpawnCount: number;
  npcSpawnCount: number;
  hasCustomSpatial: boolean;
}

export interface DevMapDetail {
  map: {
    id: number;
    name: string;
    tag?: string;
    branches: DevMapBranch[];
  };
  branchIdx: number;
  biome: string;
  hasCustomSpatial: boolean;
  effectiveSpatial: DevMapSpatial;
  defaultSpatial: DevMapSpatial;
  resolvedSpawns: DevMapItemSpawn[];
}

export interface DevLootRebalanceStats {
  entries: number;
  totalCount: number;
  largeChestEntries: number;
  largeChestCount: number;
  smallChestEntries: number;
  smallChestCount: number;
  groundForcedEntries: number;
  groundForcedCount: number;
  avgEffect: number;
}

export interface DevLootRebalanceRequest {
  branchIdx: number;
  rareEffectMin: number;
  smallChestEffectMin: number;
  rareMaxCount: number;
  countScale: number;
  dryRun: boolean;
}

export interface DevLootRebalanceResult {
  beforeStats: DevLootRebalanceStats;
  afterStats: DevLootRebalanceStats;
  previewSpawns: DevMapItemSpawn[];
  saved: boolean;
}

export interface DevNpcDef {
  id: number;
  typeId: number;
  name: string;
  gender?: string;
  avatar: number;
  club: number;
  stats: {
    hp: number;
    maxHp: number;
    maxSp: number;
    att: number;
    def: number;
    level: number;
    skill: number;
    money: number;
    rage: number;
    rp: number;
    inf?: string;
    horizon?: number;
  };
  proficiencies: {
    wp: number;
    wk: number;
    wc: number;
    wg: number;
    wd: number;
    wf: number;
  };
  aiProfile: {
    tier: 'boss' | 'artisan' | 'hologram' | 'minion' | 'special' | string;
    pose: number;
    tactic: number;
    mode: number;
    helpCount?: number;
    description?: string;
  };
  equipment: {
    weapon?: ItemSpec;
    body?: ItemSpec;
    head?: ItemSpec;
    arm?: ItemSpec;
    foot?: ItemSpec;
    accessory?: ItemSpec;
  };
  inventory?: ItemSpec[];
  drops?: ItemSpec[];
  clubSkills?: Record<string, unknown>;
  skills?: Array<{
    id: string;
    level?: number;
    choice?: string;
    active?: boolean;
    params?: Record<string, unknown>;
    aiOverride?: {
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
    };
  }>;
  evolveTo?: string;
  probability?: number;
}

// --- Portal Layer 2 DTOs (/alive, /rank, /config/{maps,npcs,items,combat-math}, /messages) ---

export interface RoomAlivePlayer {
  actorId: number;
  userId?: number;
  username?: string;
  displayName: string;
  gender: 'm' | 'f' | string;
  avatar: string;
  activeTitle?: string;
  activeTitleId?: number;
  activeTitleCss?: string;
  level: number;
  kills: number;
  money: number;
  clubId: number;
  clubName: string;
  teamName?: string;
  motto?: string;
  afkState: 'online' | 'away' | 'disconnected' | string;
  survivalSec: number;
  validGames: number;
  winGames: number;
  winRatePct: number;
}

export interface RoomGambleTargetStat {
  actorId: number;
  userId?: number;
  displayName: string;
  totalStake: number;
  bettorCount: number;
}

export interface RoomGambleSummary {
  allowed: boolean;
  open: boolean;
  reason?: string;
  currentOdds: number;
  totalPool: number;
  perBetCap: number;
  userStakeCap: number;
  myCredits2: number;
  myTotalStake: number;
  myTargetActorId?: number;
  myTargetName?: string;
  myLockedOdds?: number;
  targets: RoomGambleTargetStat[];
}

export interface RoomGambleRequest {
  targetActorId: number;
  amount: number;
}

export interface RoomGambleResponse {
  targetActorId: number;
  targetName: string;
  amount: number;
  lockedOdds: number;
  newCredits2: number;
  summary: RoomGambleSummary;
}

export interface RoomSponsorRequest {
  targetActorId: number;
  shopIndex: number;
}

export interface RoomSponsorResponse {
  targetActorId: number;
  targetName: string;
  itemName: string;
  costQiegao: number;
  newCredits2: number;
}

export interface RoomAliveResponse {
  room: RoomSummary;
  queryMode: 'last' | 'all';
  totalAlive: number;
  teamsHidden: boolean;
  combo: boolean;
  duel: boolean;
  sponsorOpen?: boolean;
  gamble?: RoomGambleSummary;
  players: RoomAlivePlayer[];
}

export type RankTab = 'credits' | 'credits2' | 'winrate' | 'kills' | 'damage';

export interface LeaderboardEntry {
  rank: number;
  userId: number;
  username: string;
  displayName: string;
  gender: string;
  avatar: string;
  activeTitleId: number;
  activeTitle: string;
  activeTitleCss?: string;
  motto: string;
  credits: number;
  credits2: number;
  validGames: number;
  winGames: number;
  winRatePct: number;
  totalKills: number;
  maxDamage: number;
  lastMatchId: number;
}

export interface RankResponse {
  tab: RankTab;
  query: string;
  total: number;
  limit: number;
  offset: number;
  minGamesForWinrate: number;
  items: LeaderboardEntry[];
}

export interface ItemSourceRef {
  kind: 'map' | 'shop' | 'npc' | 'recipe' | 'special' | string;
  label: string;
  detail?: string;
}

export interface EncyclopediaItemSummary {
  templateId?: string;
  name: string;
  kind: string;
  kindLabel: string;
  weaponClass?: string;
  effect: number;
  stack: number;
  flags?: string[];
  meta?: string;
}

export interface EncyclopediaMapItemSpawn {
  areaStage: number;
  count: number;
  spawnTier: string;
  item: EncyclopediaItemSummary;
}

export interface EncyclopediaMapNpcSpawn {
  typeId: number;
  name: string;
  tier: string;
  stage: 'init' | 'add' | 'fixed' | string;
  count: number;
}

export interface EncyclopediaMapEntry {
  id: number;
  name: string;
  tag?: string;
  gridCoord?: string;
  description?: string;
  bgUrl?: string;
  isIndoor: boolean;
  hasShop: boolean;
  flags?: string[];
  events?: string[];
  attackMod: number;
  defendMod: number;
  findMod: number;
  hideMod: number;
  itemSpawns: EncyclopediaMapItemSpawn[];
  npcSpawns: EncyclopediaMapNpcSpawn[];
}

export interface ConfigMapsResponse {
  version: string;
  total: number;
  maps: EncyclopediaMapEntry[];
}

export interface EncyclopediaNpcEntry {
  id: number;
  typeId: number;
  name: string;
  gender?: string;
  avatar: number;
  avatarUrl: string;
  clubId: number;
  clubName: string;
  tier: string;
  description?: string;
  level: number;
  hp: number;
  maxHp: number;
  maxSp: number;
  att: number;
  def: number;
  armorDef: number;
  money: number;
  proficiencies: {
    wp: number;
    wk: number;
    wc: number;
    wg: number;
    wd: number;
    wf: number;
  };
  weapon?: EncyclopediaItemSummary;
  drops: EncyclopediaItemSummary[];
  evolveTo?: string;
  spawnSummary: string[];
  quotes?: {
    meet?: string;
    death?: string;
    kill?: string;
  };
}

export interface ConfigNpcsResponse {
  version: string;
  total: number;
  evolveMap?: Record<string, Record<string, string>>;
  npcs: EncyclopediaNpcEntry[];
}

export interface EncyclopediaItemEntry {
  templateId: string;
  name: string;
  kind: string;
  kindLabel: string;
  category: 'weapon' | 'armor' | 'accessory' | 'supply' | 'poison' | 'ammo' | 'trap' | 'special' | string;
  weaponClass?: string;
  effect: number;
  stack: number;
  flags?: string[];
  meta?: string;
  tags?: string[];
  sources: ItemSourceRef[];
}

export interface ConfigItemsResponse {
  total: number;
  items: EncyclopediaItemEntry[];
  sourcesByName: Record<string, ItemSourceRef[]>;
  flagLabels: Record<string, string>;
}

export interface CombatMathWeather {
  id: number;
  name: string;
  attMod: number;
  defMod: number;
  findMod: number;
  hideMod: number;
  activeMod: number;
  visionMult: number;
}

export interface CombatMathWeaponProfile {
  key: string;
  kind: string;
  name: string;
  category: string;
  rangeM: number;
  windupSec: number;
  activeSec: number;
  recoverySec: number;
  cycleNorm: number;
  staminaCost: number;
}

export interface CombatMathConstants {
  rollVarianceMin: number;
  rollVarianceMax: number;
  minHitRatio: number;
  maxHitRatio: number;
  unarmedSkillScale: number;
  gunButtWepe: number;
  club1WeaponDefRatio: number;
  club1WeaponDefCap: number;
  legacyBaseExp: number;
}

export interface ConfigCombatMathResponse {
  combatMath: {
    version?: string;
    hitrateObbs: Record<string, number>;
    hitrateMaxObbs: Record<string, number>;
    hitrateR: Record<string, number>;
    dmgFluc: Record<string, number>;
    skillDmg: Record<string, number>;
    defKind: Record<string, string>;
    exAttack?: string[];
    exDefKind: Record<string, string>;
    exGoodWep?: Record<string, string>;
    exBaseDmg: Record<string, number>;
    exMaxDmg: Record<string, number>;
    exWepDmg: Record<string, number>;
    exSkillDmg: Record<string, number>;
    exDmgFluc?: Record<string, number>;
    exInf?: Record<string, string>;
    exInfPunish?: Record<string, number>;
    plsAttackModifier: number[];
    plsDefendModifier: number[];
    infAttP: Record<string, number>;
    infDefP: Record<string, number>;
    infHtrP: Record<string, number>;
    stances: Record<string, {
      id: string;
      label: string;
      moveSpeedMult: number;
      attackMult: number;
      defenseMult: number;
    }>;
  };
  weathers: CombatMathWeather[];
  weaponProfiles: CombatMathWeaponProfile[];
  constants: CombatMathConstants;
}

export interface MessageEnclosureTitle {
  id: number;
  name: string;
  cssClass?: string;
}

export interface MessageEnclosureView {
  hasEnclosure: boolean;
  credits?: number;
  qiegao?: number;
  titles?: MessageEnclosureTitle[];
}

export interface MailMessageItem {
  id: number;
  origId?: number;
  senderUid: number;
  senderName: string;
  receiverId: number;
  title: string;
  content: string;
  enclosure: string;
  isRead: boolean;
  isClaimed: boolean;
  createdAt: string;
  deletedAt?: string;
  enclosureData: MessageEnclosureView;
}

export interface MessagesListResponse {
  box: 'inbox' | 'trash';
  total: number;
  unreadCount: number;
  recoverCostQiegao: number;
  items: MailMessageItem[];
}

export interface TitleGrantResult {
  titleId: number;
  titleName: string;
  newlyGranted: boolean;
  duplicateConverted: boolean;
  convertedQiegao?: number;
}

export interface MessagesClaimResponse {
  claimedCount: number;
  totalCredits: number;
  totalQiegao: number;
  grantedTitles: TitleGrantResult[];
  userCredits: number;
  userCredits2: number;
  unreadCount: number;
}

export interface MessagesSendRequest {
  toUsername?: string;
  title: string;
  content: string;
  asSystem?: boolean;
  broadcastAll?: boolean;
  enclosure?: {
    credits?: number;
    qiegao?: number;
    titleIds?: number[];
  };
}

export interface BuyItemPayload {
  itemIdx: number;
  quantity?: number;
}

export interface UseDeathNotePayload {
  slot: number;
  targetName: string;
  gender: 'm' | 'f' | string;
  avatar: string;
  deathCause?: string;
}

export interface RegisterChallengeResponse {
  enabled: boolean;
  mode: 'captcha' | 'turnstile' | 'none' | string;
  challengeId?: string;
  challengeToken?: string;
  imageDataUri?: string;
  prompt?: string;
  expiresInSec?: number;
  turnstileSiteKey?: string;
}
