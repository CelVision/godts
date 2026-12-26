package protocol

import (
	"encoding/json"

	"dts2d/internal/config"
)

// ChannelKind distinguishes the two logical WebSocket communication channels.
type ChannelKind uint8

const (
	ChannelFrame ChannelKind = 1 // 30Hz spatial state / input snapshots
	ChannelEvent ChannelKind = 2 // Event-driven inventory, UI, chat, teleport JSON
)

// Action flags packed inside InputFrame.ActionBit.
const (
	ActionAttack       uint32 = 1 << 0
	ActionActive       uint32 = 1 << 1
	ActionMobilityTap  uint32 = 1 << 2
	ActionHoldMobility uint32 = 1 << 3
	ActionHoldAttack   uint32 = 1 << 4
)

// InputFrame represents one client-predicted movement/action sample at 30Hz.
type InputFrame struct {
	Seq        uint32  `json:"seq"`
	ClientTick uint64  `json:"clientTick,omitempty"`
	MoveX      float64 `json:"moveX"`
	MoveY      float64 `json:"moveY"`
	AimYaw     float64 `json:"aimYaw"`
	AimDistM   float64 `json:"aimDistM"`
	ActionBit  uint32  `json:"actionBit"`
}

// EventEnvelope wraps low-frequency event messages on Channel 2 and WS multiplexing.
type EventEnvelope struct {
	Type    string          `json:"type"`
	Seq     uint64          `json:"seq,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// --- M1/M2.1 30Hz Snapshot DTOs ---

type NpcTierKillsView struct {
	Minion   int `json:"minion"`
	Hologram int `json:"hologram"`
	Artisan  int `json:"artisan"`
	Boss     int `json:"boss"`
	Special  int `json:"special"`
	Total    int `json:"total"`
}

type ReportTimelineEntry struct {
	ElapsedSec int    `json:"elapsedSec"`
	NewsType   string `json:"newsType,omitempty"`
	Text       string `json:"text"`
	IsFatal    bool   `json:"isFatal,omitempty"`
}

type ReportCommentLine struct {
	Who  string `json:"who"` // "e" | "p"
	Text string `json:"text"`
}

type InvestigationReportView struct {
	Kind             string                `json:"kind"` // "death" | "victory" | "dissolve"
	StateCode        int                   `json:"stateCode,omitempty"`
	EndingType       string                `json:"endingType,omitempty"`
	Headline         string                `json:"headline"`
	Narrative        string                `json:"narrative,omitempty"`
	KillerName       string                `json:"killerName,omitempty"`
	LastWord         string                `json:"lastWord,omitempty"`
	RoomID           string                `json:"roomId,omitempty"`
	MatchID          int64                 `json:"matchId,omitempty"`
	RoomMode         string                `json:"roomMode,omitempty"`
	ActorName        string                `json:"actorName"`
	Avatar           string                `json:"avatar"`
	ActiveTitleID    int                   `json:"activeTitleId,omitempty"`
	ActiveTitle      string                `json:"activeTitle,omitempty"`
	ActiveTitleCss   string                `json:"activeTitleCss,omitempty"`
	ClubName         string                `json:"clubName"`
	Level            int                   `json:"level"`
	FinalMapName     string                `json:"finalMapName"`
	WeatherName      string                `json:"weatherName"`
	SurvivalSec      int                   `json:"survivalSec"`
	MaxDamage        int                   `json:"maxDamage"`
	DamageDealt      int                   `json:"damageDealt"`
	DamageTaken      int                   `json:"damageTaken"`
	PlayerKills      int                   `json:"playerKills"`
	NpcKills         NpcTierKillsView      `json:"npcKills"`
	Money            int                   `json:"money"`
	Equipment        []EquipSlotView       `json:"equipment"`
	Bag              []BagItemView         `json:"bag"`
	Timeline         []ReportTimelineEntry `json:"timeline,omitempty"`
	Comments         []ReportCommentLine   `json:"comments,omitempty"` // death-only (【Ｅ】/【Ｐ】)
	Manifesto        string                `json:"manifesto,omitempty"`
	CanEditManifesto bool                  `json:"canEditManifesto,omitempty"`
}

type MatchEndingView struct {
	EndingType  string                   `json:"endingType"`
	MatchID     int64                    `json:"matchId,omitempty"`
	Title       string                   `json:"title"`
	WinMode     int                      `json:"winMode"`
	IsWinner    bool                     `json:"isWinner"`
	WinnerNames []string                 `json:"winnerNames,omitempty"`
	Reason      string                   `json:"reason,omitempty"`
	Pages       []config.StoryPage       `json:"pages,omitempty"`
	Report      *InvestigationReportView `json:"report,omitempty"`
}

type DeathReportView struct {
	StateCode  int                      `json:"stateCode,omitempty"`
	DeathCause string                   `json:"deathCause,omitempty"`
	KillerName string                   `json:"killerName,omitempty"`
	LastWord   string                   `json:"lastWord,omitempty"`
	Pages      []config.StoryPage       `json:"pages,omitempty"`
	Report     *InvestigationReportView `json:"report,omitempty"`
}

type EventStoryView struct {
	BadgeText   string             `json:"badgeText"`
	FinishLabel string             `json:"finishLabel,omitempty"`
	Pages       []config.StoryPage `json:"pages"`
}

// ItemPromptView is a one-shot foreground prompt raised by an item use.
// The payload is intentionally generic so hint notes and future alert items
// can share the same client modal without coupling the engine to UI details.
type ItemPromptView struct {
	PromptSeq  uint64 `json:"promptSeq"`
	Kind       string `json:"kind"` // "hint" | "notice" | "alert"
	Title      string `json:"title"`
	Body       string `json:"body"`
	DeviceName string `json:"deviceName,omitempty"`
}

// ZoneRegionView exposes compiled semantic regions (map-level + inherited L2/L3 + mirrored water)
// in full-zone inspection snapshots without inflating 30Hz gameplay snapshots.
type ZoneRegionView struct {
	ID     string        `json:"id"`
	Label  string        `json:"label,omitempty"`
	Shape  string        `json:"shape"`
	X      float64       `json:"x,omitempty"`
	Y      float64       `json:"y,omitempty"`
	W      float64       `json:"w,omitempty"`
	H      float64       `json:"h,omitempty"`
	CX     float64       `json:"cx,omitempty"`
	CY     float64       `json:"cy,omitempty"`
	R      float64       `json:"r,omitempty"`
	Points []config.Vec2 `json:"points,omitempty"`
	Tags   []string      `json:"tags,omitempty"`
}

type WorldSnapshot struct {
	Tick               uint64            `json:"tick"`
	RoomMode           string            `json:"roomMode"`
	MapID              int               `json:"mapId"`
	MapName            string            `json:"mapName"`
	TemplateID         string            `json:"templateId,omitempty"`
	BiomeID            string            `json:"biomeId,omitempty"`
	WeatherExposure    *float64          `json:"weatherExposure,omitempty"`
	IsIndoor           bool              `json:"isIndoor,omitempty"`
	Self               ActorView         `json:"self"`
	Actors             []ActorView       `json:"actors"`
	Items              []GroundItemView  `json:"items"`
	Traps              []TrapView        `json:"traps,omitempty"`
	RadarMarkers       []RadarMarkerView `json:"radarMarkers,omitempty"`
	Chests             []ChestView       `json:"chests"`
	NearChestID        uint64            `json:"nearChestId,omitempty"`
	Doors              []DoorView        `json:"doors,omitempty"`
	NearDoorID         string            `json:"nearDoorId,omitempty"`
	Devices            []DeviceView      `json:"devices,omitempty"`
	NearDeviceID       string            `json:"nearDeviceId,omitempty"`
	Corpses            []CorpseView      `json:"corpses"`
	NearCorpseID       uint64            `json:"nearCorpseId,omitempty"`
	StaticIncluded     bool              `json:"staticIncluded,omitempty"`
	MapsIncluded       bool              `json:"mapsIncluded,omitempty"`
	ShopStockIncluded  bool              `json:"shopStockIncluded,omitempty"`
	ShopStock          []int             `json:"shopStock,omitempty"`
	Obstacles          []ObstacleView    `json:"obstacles,omitempty"`
	Bushes             []ObstacleView    `json:"bushes,omitempty"`
	TerrainZones       []ObstacleView    `json:"terrainZones,omitempty"`
	ZoneRegions        []ZoneRegionView  `json:"zoneRegions,omitempty"`
	Scenery            []SceneryView     `json:"scenery,omitempty"`
	Projectiles        []ProjectileView  `json:"projectiles"`
	Mines              []MineView        `json:"mines"`
	Slashes            []SlashView       `json:"slashes"`
	Smokes             []SmokeView       `json:"smokes"`
	SoundPings         []SoundPingView   `json:"soundPings"`
	CombatFloats       []CombatFloatView `json:"combatFloats,omitempty"`
	Speeches           []SpeechEvent     `json:"speeches,omitempty"`
	Inventory          []BagItemView     `json:"inventory"`
	Teammates          []TeammateView    `json:"teammates,omitempty"`
	Maps               []MapListEntry    `json:"maps,omitempty"`
	AlivePlayers       int               `json:"alivePlayers"`
	MatchPhase         string            `json:"matchPhase"`
	RestrictStage      int               `json:"restrictStage"`
	MaxRestrictStages  int               `json:"maxRestrictStages"`
	NextRestrictSec    float64           `json:"nextRestrictSec"`
	WeatherID          int               `json:"weatherId"`
	WeatherName        string            `json:"weatherName"`
	BgmBooks           []string          `json:"bgmBooks,omitempty"`
	BgmReason          string            `json:"bgmReason,omitempty"`
	NextRestrictMapIDs []int             `json:"nextRestrictMapIds,omitempty"`
	EndingType         string            `json:"endingType,omitempty"`
	EndingReason       string            `json:"endingReason,omitempty"`
	WinMode            int               `json:"winMode,omitempty"`
	WinnerNames        []string          `json:"winnerNames,omitempty"`
	Ending             *MatchEndingView  `json:"ending,omitempty"`
	Death              *DeathReportView  `json:"death,omitempty"`
	ConsoleAPI         int               `json:"consoleApi,omitempty"`
	ConsoleAPIMax      int               `json:"consoleApiMax,omitempty"`
	EventStory         *EventStoryView   `json:"eventStory,omitempty"`
	RadarReport        *RadarReportView  `json:"radarReport,omitempty"`
	ItemPrompt         *ItemPromptView   `json:"itemPrompt,omitempty"`
	LastInputSq        uint32            `json:"lastInputSeq"`
	ServerTimeMs       int64             `json:"serverTimeMs,omitempty"`
}

type CorpseView struct {
	ID     uint64        `json:"id"`
	Name   string        `json:"name"`
	Avatar string        `json:"avatar"`
	X      float64       `json:"x"`
	Y      float64       `json:"y"`
	TTL    float64       `json:"ttl"`
	Money  int           `json:"money"`
	Items  []BagItemView `json:"items,omitempty"`
}

type MapListEntry struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	TemplateID     string `json:"templateId,omitempty"`
	BiomeID        string `json:"biomeId,omitempty"`
	Thumbnail      string `json:"thumbnail,omitempty"`
	Tag            string `json:"tag"`
	Description    string `json:"description"`
	GridCoord      string `json:"gridCoord,omitempty"`
	IsDeepZone     bool   `json:"isDeepZone"`
	Restricted     bool   `json:"restricted"`
	NextRestricted bool   `json:"nextRestricted,omitempty"`
	IsShop         bool   `json:"isShop"`
	NpcCount       int    `json:"npcCount"`
}

type EquipSlotView struct {
	Slot        string   `json:"slot"` // weapon/body/head/arm/foot/accessory
	TemplateID  string   `json:"templateId,omitempty"`
	IconID      string   `json:"iconId,omitempty"`
	ItemID      string   `json:"itemId,omitempty"`
	OriginName  string   `json:"originName,omitempty"`
	EnhanceLv   int      `json:"enhanceLv,omitempty"`
	BehaviorID  string   `json:"behaviorId,omitempty"`
	WeaponClass string   `json:"weaponClass,omitempty"`
	Name        string   `json:"name"`
	Kind        string   `json:"kind"`
	Effect      int      `json:"effect"`
	Stack       int      `json:"stack"`
	MaxStack    int      `json:"maxStack,omitempty"`
	Flags       []string `json:"flags,omitempty"`
}

type ActorView struct {
	EntryNo         int      `json:"entryNo,omitempty"`
	Gender          string   `json:"gender,omitempty"`
	ID              uint64   `json:"id"`
	Name            string   `json:"name"`
	ActiveTitle     string   `json:"activeTitle,omitempty"`
	ActiveTitleID   int      `json:"activeTitleId,omitempty"`
	ActiveTitleCss  string   `json:"activeTitleCss,omitempty"`
	IsBot           bool     `json:"isBot"`
	Tier            string   `json:"tier"` // "player" | "minion" | "hologram" | "artisan" | "boss"
	NpcType         int      `json:"npcType,omitempty"`
	NpcTypeName     string   `json:"npcTypeName,omitempty"`
	Level           int      `json:"level"`
	RadiusM         float64  `json:"radiusM"`
	Avatar          string   `json:"avatar"`
	ClubID          int      `json:"clubId"`
	ClubName        string   `json:"clubName"`
	ClubWeaponKey   string   `json:"clubWeaponKey"`
	ClubTier        string   `json:"clubTier,omitempty"`
	ClubTags        []string `json:"clubTags,omitempty"`
	TeamID          string   `json:"teamId,omitempty"`
	Relation        string   `json:"relation,omitempty"`    // "self" | "ally" | "friendly" | "neutral" | "hostile"
	Interactive     bool     `json:"interactive,omitempty"` // true when NPC supports talk/trade/quest interaction
	WeaponKey       string   `json:"weaponKey"`
	WeaponIconID    string   `json:"weaponIconId,omitempty"`
	WeaponModeIdx   int      `json:"weaponModeIdx,omitempty"`
	WeaponAltKey    string   `json:"weaponAltKey,omitempty"`
	WeaponClass     string   `json:"weaponClass,omitempty"`
	WeaponName      string   `json:"weaponName"`
	WeaponMatched   bool     `json:"weaponMatched"`
	OrbitVisual     string   `json:"orbitVisual,omitempty"`
	ScopeFogRadiusM float64  `json:"scopeFogRadiusM,omitempty"`
	WeaponEffect    int      `json:"weaponEffect,omitempty"`
	WeaponStack     int      `json:"weaponStack,omitempty"`
	WeaponMaxStack  int      `json:"weaponMaxStack,omitempty"`
	WeaponFlags     []string `json:"weaponFlags,omitempty"`
	OffhandKey      string   `json:"offhandKey,omitempty"`
	OffhandIconID   string   `json:"offhandIconId,omitempty"`
	OffhandName     string   `json:"offhandName,omitempty"`
	OffhandClass    string   `json:"offhandClass,omitempty"`
	OffhandEffect   int      `json:"offhandEffect,omitempty"`
	OffhandStack    int      `json:"offhandStack,omitempty"`
	OffhandMaxStack int      `json:"offhandMaxStack,omitempty"`
	OffhandFlags    []string `json:"offhandFlags,omitempty"`
	Stance          string   `json:"stance"`
	X               float64  `json:"x"`
	Y               float64  `json:"y"`
	AimYaw          float64  `json:"aimYaw"`

	// Authentic qualitative enemy intel (safe for all visible actors).
	HPState   string `json:"hpState"`
	SPState   string `json:"spState"`
	RageState string `json:"rageState"`
	WepeState string `json:"wepeState"`
	Injuries  string `json:"injuries"` // subset of "hbaf"
	Ailments  string `json:"ailments"` // subset of "puiew"

	// Numeric details strictly populated ONLY on Self (0/empty on Actors to prevent leaks).
	HP                int                `json:"hp"`
	MaxHP             int                `json:"maxHp"`
	SP                int                `json:"sp"`
	MaxSP             int                `json:"maxSp"`
	Att               int                `json:"att,omitempty"`
	Def               int                `json:"def,omitempty"`
	BaseAtt           int                `json:"baseAtt,omitempty"`
	BaseDef           int                `json:"baseDef,omitempty"`
	SS                int                `json:"ss"`
	MaxSS             int                `json:"maxSs"`
	SingCD            float64            `json:"singCd,omitempty"`
	RP                int                `json:"rp,omitempty"`
	Exp               int                `json:"exp,omitempty"`
	ExpNext           int                `json:"expNext,omitempty"`
	Rage              int                `json:"rage,omitempty"`
	Money             int                `json:"money,omitempty"`
	SkillPoints       int                `json:"skillPoints,omitempty"`
	Hacked            bool               `json:"hacked,omitempty"`
	ConsoleUnlocked   bool               `json:"consoleUnlocked,omitempty"`
	ConsoleNoButton   bool               `json:"consoleNoButton,omitempty"`
	ConsoleLastResult string             `json:"consoleLastResult,omitempty"`
	Proficiencies     map[string]int     `json:"proficiencies,omitempty"`
	Equipment         []EquipSlotView    `json:"equipment,omitempty"`
	SkillLevels       map[string]int     `json:"skillLevels,omitempty"`
	GrantedSkills     []string           `json:"grantedSkills,omitempty"`
	ArmedSkillID      string             `json:"armedSkillId,omitempty"`
	SkillCDs          map[string]float64 `json:"skillCds,omitempty"`
	SkillUses         map[string]int     `json:"skillUses,omitempty"`
	SkillChoices      map[string]string  `json:"skillChoices,omitempty"`
	EnchantStacks     map[string]int     `json:"enchantStacks,omitempty"`
	BuffTimers        map[string]float64 `json:"buffTimers,omitempty"`
	InShopMap         bool               `json:"inShopMap,omitempty"`
	TeleportPhase     string             `json:"teleportPhase,omitempty"` // "" | "casting" | "transition" | "materializing" | "ghost"
	TeleportLeft      float64            `json:"teleportLeft,omitempty"`
	TeleportTarget    string             `json:"teleportTarget,omitempty"`
	ChannelKind       string             `json:"channelKind,omitempty"`
	ChannelLabel      string             `json:"channelLabel,omitempty"`
	ChannelPct        float64            `json:"channelPct,omitempty"`
	ChannelLeft       float64            `json:"channelLeft,omitempty"`
	ChannelCanMove    bool               `json:"channelCanMove,omitempty"`
	RecoilFXKind      string             `json:"recoilFxKind,omitempty"` // "recoil_heavy" | "recoil_light"
	RecoilFXLeft      float64            `json:"recoilFxLeft,omitempty"`
	FireSlowLeft      float64            `json:"fireSlowLeft,omitempty"`
	GunSpreadDeg      float64            `json:"gunSpreadDeg,omitempty"`
	GunMaxSpreadDeg   float64            `json:"gunMaxSpreadDeg,omitempty"`
	GunButtReady      bool               `json:"gunButtReady,omitempty"`

	MagAmmo           int     `json:"magAmmo"`
	MagMax            int     `json:"magMax"`
	ReloadLeft        float64 `json:"reloadLeft"`
	Unreloadable      bool    `json:"unreloadable,omitempty"`
	RequiredAmmoKind  string  `json:"requiredAmmoKind,omitempty"`
	RequiredAmmoLabel string  `json:"requiredAmmoLabel,omitempty"`
	MobilityCD        float64 `json:"mobilityCd"`
	ActiveCD          float64 `json:"activeCd"`
	EnemyVisionM      float64 `json:"enemyVisionM"`
	ItemSenseM        float64 `json:"itemSenseM"`
	SectorBonusM      float64 `json:"sectorBonusM"`
	SectorHalfDeg     float64 `json:"sectorHalfDeg"`
	DetectRadiusM     float64 `json:"detectRadiusM"`
	TrapDetectRadiusM float64 `json:"trapDetectRadiusM"`
	SuperArmor        bool    `json:"superArmor"`
	Invulnerable      bool    `json:"invulnerable"`
	Stealth           bool    `json:"stealth"`
	CamoStealth       bool    `json:"camoStealth,omitempty"`
	BushRevealed      bool    `json:"bushRevealed,omitempty"`
	AttackWindup      bool    `json:"attackWindup,omitempty"`
	InWater           bool    `json:"inWater,omitempty"`
	Sprinting         bool    `json:"sprinting"`
	Dashing           bool    `json:"dashing,omitempty"`
	Rolling           bool    `json:"rolling,omitempty"`
	Charging          bool    `json:"charging,omitempty"`
	PhaseWindupPct    float64 `json:"phaseWindupPct,omitempty"`
	PhaseLeft         float64 `json:"phaseLeft,omitempty"`
	SpeedMps          float64 `json:"speedMps"`
	Deflecting        bool    `json:"deflecting"`
	Staggered         bool    `json:"staggered"`
	Stunned           bool    `json:"stunned"`
	Slowed            bool    `json:"slowed"`
	ShieldFlashLeft   float64 `json:"shieldFlashLeft,omitempty"`
	BarrierMask       uint8   `json:"barrierMask,omitempty"`    // 1=B(phys) 2=b(elem) 4=h(cap) 8=broken
	BarrierHeatPct    float64 `json:"barrierHeatPct,omitempty"` // 0..1 normalized overheat gauge
	DrainAuraMask     uint8   `json:"drainAuraMask,omitempty"`  // 1=+(skill) 2=*(soul) 4=-(mind)
	UnbrokenTalent    bool    `json:"unbrokenTalent"`
	AimingThrow       bool    `json:"aimingThrow,omitempty"`
	AimDistM          float64 `json:"aimDistM,omitempty"`
	AttackCharging    bool    `json:"attackCharging,omitempty"`
	AttackChargePct   float64 `json:"attackChargePct,omitempty"`
	BrickChaseLeft    float64 `json:"brickChaseLeft,omitempty"`
	ArmedMines        int     `json:"armedMines"`
	PendingMines      int     `json:"pendingMines"`
	MaxMines          int     `json:"maxMines"`
	Kills             int     `json:"kills"`
	Alive             bool    `json:"alive"`
	Disconnected      bool    `json:"disconnected,omitempty"`
}

type GroundItemView struct {
	ID          uint64   `json:"id"`
	TemplateID  string   `json:"templateId,omitempty"`
	IconID      string   `json:"iconId,omitempty"`
	ItemID      string   `json:"itemId,omitempty"`
	OriginName  string   `json:"originName,omitempty"`
	EnhanceLv   int      `json:"enhanceLv,omitempty"`
	BehaviorID  string   `json:"behaviorId,omitempty"`
	WeaponClass string   `json:"weaponClass,omitempty"`
	Name        string   `json:"name"`
	Kind        string   `json:"kind"`
	Effect      int      `json:"effect"`
	Stack       int      `json:"stack"`
	MaxStack    int      `json:"maxStack,omitempty"`
	Flags       []string `json:"flags,omitempty"`
	X           float64  `json:"x"`
	Y           float64  `json:"y"`
	Tier        string   `json:"tier"`
}

type TrapView struct {
	ID              uint64  `json:"id"`
	OwnerID         uint64  `json:"ownerId"`
	Name            string  `json:"name"`
	X               float64 `json:"x"`
	Y               float64 `json:"y"`
	RadiusM         float64 `json:"radiusM"`
	DiscoverRadiusM float64 `json:"discoverRadiusM"`
	IsNatural       bool    `json:"isNatural"`
}

type RadarMarkerView struct {
	ID      uint64  `json:"id"`
	Name    string  `json:"name"`
	Kind    string  `json:"kind"` // "player" | "npc" | "boss"
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	MapID   int     `json:"mapId"`
	MapName string  `json:"mapName"`
	IsBoss  bool    `json:"isBoss,omitempty"`
}

type RadarColumnView struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

type RadarMapRowView struct {
	MapID      int            `json:"mapId"`
	MapName    string         `json:"mapName"`
	GridCoord  string         `json:"gridCoord,omitempty"`
	IsCurrent  bool           `json:"isCurrent,omitempty"`
	Restricted bool           `json:"restricted,omitempty"`
	Masked     bool           `json:"masked,omitempty"`
	Counts     map[string]int `json:"counts,omitempty"`
	Total      int            `json:"total,omitempty"`
	OtherNote  string         `json:"otherNote,omitempty"`
}

type RadarReportView struct {
	ScanSeq    uint64            `json:"scanSeq"`
	DeviceName string            `json:"deviceName"`
	IsWide     bool              `json:"isWide"`
	ChargeLeft int               `json:"chargeLeft"`
	Hacked     bool              `json:"hacked,omitempty"`
	DuelMode   bool              `json:"duelMode,omitempty"`
	Columns    []RadarColumnView `json:"columns"`
	Rows       []RadarMapRowView `json:"rows"`
	Totals     map[string]int    `json:"totals,omitempty"`
	ScannedAt  int64             `json:"scannedAt"`
}

type ChestView struct {
	ReachDistanceM *float64      `json:"reachDistanceM,omitempty"`
	VisualW        float64       `json:"visualW,omitempty"`
	VisualH        float64       `json:"visualH,omitempty"`
	ID             uint64        `json:"id"`
	Tier           string        `json:"tier"` // "large" | "small" (legacy fallback)
	ContainerID    string        `json:"containerId,omitempty"`
	PrefabID       string        `json:"prefabId,omitempty"`
	Label          string        `json:"label,omitempty"`
	Verb           string        `json:"verb,omitempty"`
	InteractScript string        `json:"interactScript,omitempty"`
	SPCost         int           `json:"spCost,omitempty"`
	Capacity       int           `json:"capacity,omitempty"`
	Locked         bool          `json:"locked,omitempty"`
	Dormant        bool          `json:"dormant,omitempty"`
	UnlockStage    int           `json:"unlockStage,omitempty"`
	UnlockKey      string        `json:"unlockKey,omitempty"`
	SearchSec      float64       `json:"searchSec,omitempty"`
	SearchProgress float64       `json:"searchProgress,omitempty"`
	Solid          bool          `json:"solid,omitempty"`
	ColliderW      float64       `json:"colliderW,omitempty"`
	ColliderH      float64       `json:"colliderH,omitempty"`
	X              float64       `json:"x"`
	Y              float64       `json:"y"`
	Opened         bool          `json:"opened"`
	ItemCount      int           `json:"itemCount"`
	Items          []BagItemView `json:"items,omitempty"`
}

type DoorView struct {
	Points     []config.Vec2 `json:"points,omitempty"`
	ID         string        `json:"id"`
	DeviceID   string        `json:"deviceId,omitempty"`
	PrefabID   string        `json:"prefabId,omitempty"`
	DeviceKind string        `json:"deviceKind"` // "door_blast" | "door_iron" | "door_glass"
	Label      string        `json:"label,omitempty"`
	GroupTag   string        `json:"groupTag,omitempty"`
	X          float64       `json:"x"`
	Y          float64       `json:"y"`
	W          float64       `json:"w"`
	H          float64       `json:"h"`
	Open       bool          `json:"open"`
	Locked     bool          `json:"locked,omitempty"`
	UnlockKey  string        `json:"unlockKey,omitempty"`
}

type DeviceView struct {
	ID              string  `json:"id"`
	DeviceID        string  `json:"deviceId,omitempty"`
	PrefabID        string  `json:"prefabId,omitempty"`
	DeviceKind      string  `json:"deviceKind"`
	Label           string  `json:"label,omitempty"`
	Verb            string  `json:"verb,omitempty"`
	GroupTag        string  `json:"groupTag,omitempty"`
	State           string  `json:"state,omitempty"`
	X               float64 `json:"x"`
	Y               float64 `json:"y"`
	W               float64 `json:"w"`
	H               float64 `json:"h"`
	InteractRadiusM float64 `json:"interactRadiusM,omitempty"`
}

type ObstacleView struct {
	ID           string           `json:"id"`
	Kind         string           `json:"kind,omitempty"` // terrainZones: water_wadeable, water_deep, or void (dry, impassable).
	Style        string           `json:"style,omitempty"`
	X            float64          `json:"x"`
	Y            float64          `json:"y"`
	W            float64          `json:"w"`
	H            float64          `json:"h"`
	Points       []config.Vec2    `json:"points,omitempty"`       // Convex world-space outline, clockwise in screen coordinates. X/Y/W/H remain the bounds.
	VisionPoints *[]config.Vec2   `json:"visionPoints,omitempty"` // Omitted: use physics. Empty: no shadow. Otherwise: independent world-space polygon.
	BushMask     *config.BushMask `json:"bushMask,omitempty"`
	ShadowGroup  string           `json:"shadowGroup,omitempty"`
}

type SceneryView struct {
	ID    string  `json:"id"`
	Kind  string  `json:"kind"`
	Style string  `json:"style,omitempty"`
	Label string  `json:"label,omitempty"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	W     float64 `json:"w"`
	H     float64 `json:"h"`
}

type ProjectileView struct {
	ID          uint64   `json:"id"`
	OwnerID     uint64   `json:"ownerId"`
	Kind        string   `json:"kind"` // "bullet" | "talisman" | "thrown" | "shotgun" | "gas" | "cannon" | "wf_orb" | "arrow"
	IconID      string   `json:"iconId,omitempty"`
	SpriteKey   string   `json:"spriteKey,omitempty"`
	SubPattern  string   `json:"subPattern,omitempty"`
	Shape       string   `json:"shape,omitempty"`
	Color       string   `json:"color,omitempty"`
	Colors      []string `json:"colors,omitempty"`
	RadiusM     float64  `json:"radiusM,omitempty"`
	X           float64  `json:"x"`
	Y           float64  `json:"y"`
	VX          float64  `json:"vx"`
	VY          float64  `json:"vy"`
	StartX      float64  `json:"startX,omitempty"`
	StartY      float64  `json:"startY,omitempty"`
	TargetX     float64  `json:"targetX,omitempty"`
	TargetY     float64  `json:"targetY,omitempty"`
	LandRadiusM float64  `json:"landRadiusM,omitempty"`
	Lobbed      bool     `json:"lobbed,omitempty"`
	ArcProgress float64  `json:"arcProgress,omitempty"`
}

type MineView struct {
	ID      uint64  `json:"id"`
	OwnerID uint64  `json:"ownerId"`
	IconID  string  `json:"iconId,omitempty"`
	Elem    string  `json:"elem,omitempty"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	Armed   bool    `json:"armed"`
	ArmPct  float64 `json:"armPct"`
	RadiusM float64 `json:"radiusM"`
}

type SlashView struct {
	ID           uint64   `json:"id"`
	OwnerID      uint64   `json:"ownerId"`
	Kind         string   `json:"kind"` // "WK" | "WP" | "WN" | "gunbutt" | "deflect" | "explosion" | "mini_explosion" | "beam" | "wf_wave" | "WC_land"
	SubKind      string   `json:"subKind,omitempty"`
	WeaponIconID string   `json:"weaponIconId,omitempty"`
	ComboStep    int      `json:"comboStep,omitempty"`
	Elem         string   `json:"elem,omitempty"`
	Color        string   `json:"color,omitempty"`
	Colors       []string `json:"colors,omitempty"`
	X            float64  `json:"x"`
	Y            float64  `json:"y"`
	Yaw          float64  `json:"yaw"`
	MinRadiusM   float64  `json:"minRadiusM,omitempty"`
	RadiusM      float64  `json:"radiusM"`
	WidthM       float64  `json:"widthM,omitempty"`
	ArcDeg       float64  `json:"arcDeg"`
	TTL          float64  `json:"ttl"`
}

type SmokeView struct {
	ID      uint64  `json:"id"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	RadiusM float64 `json:"radiusM"`
	TTL     float64 `json:"ttl"`
}

type SoundPingView struct {
	ID   uint64  `json:"id"`
	Kind string  `json:"kind"` // "gunshot" | "explosion" | "deflect"
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	TTL  float64 `json:"ttl"`
}

type CombatFloatView struct {
	ID    uint64   `json:"id"`
	X     float64  `json:"x"`
	Y     float64  `json:"y"`
	Text  string   `json:"text"`
	Color string   `json:"color"` // "phys" | "elem" | "crit" | "shield" | "recoil" | "heal"
	Tags  []string `json:"tags,omitempty"`
	TTL   float64  `json:"ttl"`
}

type SpeechEvent struct {
	ID        uint64  `json:"id"`
	ActorID   uint64  `json:"actorId"`
	Speaker   string  `json:"speaker"`
	Avatar    string  `json:"avatar,omitempty"`
	Kind      string  `json:"kind"` // "meet" | "combat" | "critical" | "kill" | "lastword"
	Color     string  `json:"color,omitempty"`
	Text      string  `json:"text"`
	MapID     int     `json:"mapId"`
	MapName   string  `json:"mapName,omitempty"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	DurationS float64 `json:"durationS"`
	Global    bool    `json:"global,omitempty"`
}

type BagItemView struct {
	Slot        int      `json:"slot"` // 2..7
	TemplateID  string   `json:"templateId,omitempty"`
	IconID      string   `json:"iconId,omitempty"`
	ItemID      string   `json:"itemId,omitempty"`
	OriginName  string   `json:"originName,omitempty"`
	EnhanceLv   int      `json:"enhanceLv,omitempty"`
	BehaviorID  string   `json:"behaviorId,omitempty"`
	WeaponClass string   `json:"weaponClass,omitempty"`
	Name        string   `json:"name"`
	Kind        string   `json:"kind"`
	Effect      int      `json:"effect"`
	Stack       int      `json:"stack"`
	MaxStack    int      `json:"maxStack,omitempty"`
	Flags       []string `json:"flags,omitempty"`
	IsEquipment bool     `json:"isEquipment"`
	IsAmmo      bool     `json:"isAmmo,omitempty"`
	NeedsTarget bool     `json:"needsTarget,omitempty"`
	TargetKind  string   `json:"targetKind,omitempty"`
}

type TeammateView struct {
	ID           uint64  `json:"id"`
	Name         string  `json:"name"`
	Avatar       string  `json:"avatar"`
	MapID        int     `json:"mapId"`
	MapName      string  `json:"mapName"`
	X            float64 `json:"x"`
	Y            float64 `json:"y"`
	HP           int     `json:"hp"`
	MaxHP        int     `json:"maxHp"`
	WeaponKey    string  `json:"weaponKey"`
	Alive        bool    `json:"alive"`
	Disconnected bool    `json:"disconnected,omitempty"`
}

type LogEventPayload struct {
	Channel string `json:"channel"` // "combat" | "loot" | "system" | "chat_public" | "chat_team" | "broadcast" | "achievement"
	Sender  string `json:"sender,omitempty"`
	TeamID  string `json:"teamId,omitempty"`
	Text    string `json:"text"`
}

type UseSlotPayload struct {
	Slot       int    `json:"slot"`
	TargetSlot int    `json:"targetSlot,omitempty"`
	TextArg    string `json:"textArg,omitempty"`
	Quantity   int    `json:"quantity,omitempty"`
}

type BuyItemPayload struct {
	ItemIdx  int `json:"itemIdx"`
	Quantity int `json:"quantity,omitempty"`
}

type UseDeathNotePayload struct {
	Slot       int    `json:"slot"`
	TargetName string `json:"targetName"`
	Gender     string `json:"gender"`
	Avatar     string `json:"avatar"`
	DeathCause string `json:"deathCause,omitempty"`
}
