export interface EquipSlotView {
  slot: string;
  templateId?: string;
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
  id: number;
  name: string;
  activeTitle?: string;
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
  weaponKey: string;
  weaponClass?: string;
  weaponName: string;
  weaponMatched: boolean;
  orbitVisual?: string;
  scopeFogRadiusM?: number;
  weaponEffect?: number;
  weaponStack?: number;
  weaponMaxStack?: number;
  weaponFlags?: string[];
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
  bushRevealed?: boolean;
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
  tag: string;
  description: string;
  gridCoord?: string;
  isDeepZone: boolean;
  restricted: boolean;
  nextRestricted?: boolean;
  isShop: boolean;
  playerCount: number;
  npcCount: number;
}

export interface GroundItemView {
  id: number;
  templateId?: string;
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

export interface ChestView {
  id: number;
  tier?: 'large' | 'small' | string;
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

export interface ObstacleView {
  id: string;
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

export interface MatchEndingView {
  endingType: string;
  title: string;
  winMode: number;
  isWinner: boolean;
  winnerNames?: string[];
  reason?: string;
  pages?: StoryPage[];
}

export interface EventStoryView {
  badgeText: string;
  finishLabel?: string;
  pages: StoryPage[];
}

export interface WorldSnapshot {
  tick: number;
  roomMode?: 'quick' | 'demo' | string;
  mapId: number;
  mapName: string;
  self: ActorView;
  actors?: ActorView[];
  items?: GroundItemView[];
  traps?: TrapView[];
  radarMarkers?: RadarMarkerView[];
  chests?: ChestView[];
  nearChestId?: number;
  corpses?: CorpseView[];
  nearCorpseId?: number;
  obstacles?: ObstacleView[];
  bushes?: ObstacleView[];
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
  consoleApi?: number;
  consoleApiMax?: number;
  eventStory?: EventStoryView;
  radarReport?: RadarReportView;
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
}

export interface ItemUsageRef {
  source: string;
  detail?: string;
}

export interface AdminCatalogItemEntry {
  template: ItemTemplate;
  whereUsedCount: number;
  whereUsed?: ItemUsageRef[];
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
  weatherName: string;
  restrictedCount: number;
  totalMaps: number;
  alivePlayers: number;
  validPlayers: number;
  deadPlayers: number;
  onlineSubscribers: number;
  highDamage?: number;
  highPlayer?: string;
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
  channel: string;
  sender?: string;
  mapId?: number;
  mapName?: string;
  text: string;
}

export interface RoomNewsSnapshot {
  room: RoomSummary;
  queryMode: 'last' | 'all' | 'chat';
  restrictedNames: string[];
  hacked: boolean;
  combo: boolean;
  duel: boolean;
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
  damageDealt: number;
  survivalSec: number;
  stanceIdx: number;
  injuries?: string;
  ailments?: string;
  mapId: number;
  mapName: string;
  motto?: string;
  proficiencies: Record<string, number>;
  weaponName: string;
  weaponEffect: number;
  weaponStack: number;
  equipment: ArchivedItemSnapshot[];
  bag: ArchivedItemSnapshot[];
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
  winnerTitleCss?: string;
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

export interface SessionStatusResponse {
  active: boolean;
  roomId?: string;
  roomName?: string;
  actorId?: number;
  actorName?: string;
  alive: boolean;
  mapId?: number;
  mapName?: string;
  matchPhase?: string;
  disconnected: boolean;
  awayInLobby: boolean;
  disconnectLeftSec: number;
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
  evolveTo?: string;
  probability?: number;
}
