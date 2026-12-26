package engine

import (
	"math/rand"
	"strconv"
	"sync"
	"sync/atomic"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

const (
	Dt                   = 1.0 / 30.0
	ActorRadius          = 0.45
	ChestOpenRadius      = 2.6
	CorpseInteractRadius = 2.5
	ItemPickupRadius     = 2.5
	MaxBagSlots          = 6
)

var stanceOrder = []string{"loot", "combat", "stealth_defend", "heal"}

// SessionStatusInfo summarizes a player's live room/AFK session state for lobby resume checks.
type SessionStatusInfo struct {
	Active            bool                   `json:"active"`
	RoomID            string                 `json:"roomId,omitempty"`
	RoomName          string                 `json:"roomName,omitempty"`
	SessionToken      string                 `json:"sessionToken,omitempty"`
	Status            RoomParticipationState `json:"status,omitempty"`
	ActorID           uint64                 `json:"actorId,omitempty"`
	ActorName         string                 `json:"actorName,omitempty"`
	Alive             bool                   `json:"alive"`
	Eliminated        bool                   `json:"eliminated,omitempty"`
	Escaped           bool                   `json:"escaped,omitempty"`
	CanRejoin         bool                   `json:"canRejoin"`
	CanViewReport     bool                   `json:"canViewReport"`
	ClubID            int                    `json:"clubId,omitempty"`
	Avatar            string                 `json:"avatar,omitempty"`
	RoundNum          int                    `json:"roundNum,omitempty"`
	MapID             int                    `json:"mapId,omitempty"`
	MapName           string                 `json:"mapName,omitempty"`
	MatchPhase        string                 `json:"matchPhase,omitempty"`
	DeathCause        string                 `json:"deathCause,omitempty"`
	EndingType        string                 `json:"endingType,omitempty"`
	Disconnected      bool                   `json:"disconnected"`
	AwayInLobby       bool                   `json:"awayInLobby"`
	DisconnectLeftSec float64                `json:"disconnectLeftSec"`
}

// PlayerRoomReport packages an eliminated, escaped, or ended participant's archival report for lobby viewing.
type PlayerRoomReport struct {
	RoomID   string                            `json:"roomId"`
	RoomName string                            `json:"roomName"`
	RoundNum int                               `json:"roundNum"`
	Status   RoomParticipationState            `json:"status"`
	Report   *protocol.InvestigationReportView `json:"report"`
	Ending   *protocol.MatchEndingView         `json:"ending,omitempty"`
	Death    *protocol.DeathReportView         `json:"death,omitempty"`
}

// ChannelState tracks unified timed channeling (supply consumption, corpse looting, shop buy).
type ChannelState struct {
	Active        bool
	Kind          string // "consume" | "loot_corpse" | "buy_shop"
	Label         string
	TotalSec      float64
	LeftSec       float64
	MoveCancels   bool
	DamageCancels bool
	Slot          int
	CorpseID      uint64
	ItemIdx       int
	TargetSlot    int
	Quantity      int
}

// BurstTracker tracks per-target landed hits and cumulative damage across a single 'r' multi-hit burst.
type BurstTracker struct {
	ID             uint64
	MaxHits        int
	TargetHits     map[uint64]int
	TargetLastWave map[uint64]int
	TargetTotalDmg map[uint64]int
	RageRefunded   bool
}

// ResolveHit records a landed wave hit against targetID, deduplicating multiple pellets in the same wave.
func (bt *BurstTracker) ResolveHit(targetID uint64, waveIdx int) (hitNum int, stepMult, cumMult float64, isNewHit bool) {
	if bt == nil || bt.MaxHits <= 1 {
		return 1, 1.0, 1.0, true
	}
	if bt.TargetHits == nil {
		bt.TargetHits = make(map[uint64]int, 4)
		bt.TargetLastWave = make(map[uint64]int, 4)
	}
	if cur, seen := bt.TargetHits[targetID]; seen && bt.TargetLastWave[targetID] == waveIdx {
		s, c := JudgeMultiHitDecay(cur)
		return cur, s, c, false
	}
	next := bt.TargetHits[targetID] + 1
	bt.TargetHits[targetID] = next
	bt.TargetLastWave[targetID] = waveIdx
	s, c := JudgeMultiHitDecay(next)
	return next, s, c, true
}

// RecordDamage accumulates total damage dealt to targetID across this burst and returns the new sum.
func (bt *BurstTracker) RecordDamage(targetID uint64, dmg int) int {
	if bt == nil || dmg <= 0 {
		return dmg
	}
	if bt.TargetTotalDmg == nil {
		bt.TargetTotalDmg = make(map[uint64]int, 4)
	}
	bt.TargetTotalDmg[targetID] += dmg
	return bt.TargetTotalDmg[targetID]
}

// Actor represents a connected player or live AI bot inside one of the 11 active 60m x 60m maps.
type Actor struct {
	ID             uint64
	MapID          int
	Name           string
	IsBot          bool
	Tier           string // "player" | "minion" | "hologram" | "artisan" | "boss"
	Player         *PlayerRuntime
	NPC            *NPCRuntime
	NpcType        int
	NpcDefID       int
	Evolved        bool
	Level          int
	RadiusM        float64
	SpeedMult      float64
	Avatar         string
	ClubID         int
	TeamID         string
	Faction        string
	TrapImmuneLeft float64
	StanceIdx      int
	X, Y           float64
	AimYaw         float64

	HP, MaxHP         int
	SP, MaxSP         int
	BaseAtt           int
	BaseDef           int
	SS                int
	MaxSS             int
	SingCD            float64
	RP                int
	Rage              int
	Money             int
	SkillPoints       int
	Exp               int
	Proficiencies     map[string]int
	SkillLevels       map[string]int
	SkillPointsSpent  map[string]int
	SkillCDs          map[string]float64
	SkillUses         map[string]int
	SkillChoices      map[string]string
	EnchantStacks     map[string]int
	BuffTimers        map[string]float64
	Skills            *ActorSkillSet
	ArmedSkillID      string
	PendingAtkSkill   string
	HitExpAt          map[uint64]float64
	WhiffExpAt        float64
	IceheartCDLeft    float64
	StationarySec     float64
	ActiveSwings      []ActiveMeleeSweep
	Equipment         map[string]*config.ItemSpec
	Injuries          string // subset of "hbaf"
	Ailments          string // subset of "puiew"
	DotAccum          float64
	LastDamagedAgo    float64
	BarrierHeatPct    float64
	BarrierBroken     bool
	BarrierLastHitAgo float64
	HealRegenAccum    float64
	StaminaMoveAccum  float64

	MagAmmo        int
	MagMax         int
	ReloadLeft     float64
	ReloadAmmoSlot int

	ChannelChestID  uint64
	ChannelLeftSec  float64
	ChannelTotalSec float64
	ChannelStartX   float64
	ChannelStartY   float64

	WasHoldingAttack bool
	IsAimingThrow    bool
	AimDistM         float64
	IsAtkCharging    bool
	AtkChargeElapsed float64
	BrickChaseLeft   float64
	WfComboToggle    int
	WeaponModeIdx    int
	BurstDelivery    string
	BurstWepClass    string
	BurstRangeM      float64

	MobilityCD       float64
	ActiveCD         float64
	AttackCD         float64
	AttackWindup     float64
	PendingAtkCmd    string // "attack" | "stun"
	PendingBurstHits int
	BurstTimer       float64
	BurstAimYaw      float64
	BurstWepKey      string
	BurstArmedSkill  string
	BurstTracker     *BurstTracker
	BurstWaveSeq     int
	BurstFatigueMult float64
	BurstWfSpFactor  float64
	ComboStep        int
	ComboResetT      float64
	ShieldFlashLeft  float64
	FireSlowLeft     float64
	RecoilFXKind     string
	RecoilFXLeft     float64

	// Club-specific mobility state
	DashLeft           float64
	DashVX, DashVY     float64
	ChargeElapsed      float64
	IsCharging         bool
	StaggerLeft        float64
	PhaseWindup        float64
	PhaseLeft          float64
	SprintAccel        float64
	IsSprinting        bool
	CurrentSpeed       float64
	RollLeft           float64
	RollVX, RollVY     float64
	IsStealthing       bool
	RevealedTimer      float64
	BushRevealLeft     float64
	DeflectLeft        float64
	StunLeft           float64
	SlowLeft           float64
	RespawnLeft        float64
	Alive              bool
	Kills              int
	UnbrokenTalent     bool
	BotPatrolAngle     float64
	BotThinkTimer      float64
	BotStrafeDir       float64
	BotStrafeTimer     float64
	DialogueMet        bool
	DialogueHalfHP     bool
	LastSpeechSec      float64
	LastCritSpeechSec  float64
	LastRangeSpeechSec float64

	// 3s + 1s Cross-map Teleport State Machine
	TeleportTargetID int
	TeleportLeft     float64 // counts down 4.0 -> 0.0 (4..3 cast, 3..2 transition, 2..1 materialize, 1..0 ghost)
	TeleportActive   bool
	TeleportMoved    bool
	Channel          ChannelState

	LastInput         protocol.InputFrame
	InputQueue        []protocol.InputFrame
	LastQueuedSeq     uint32
	ProcessedInputSeq uint32
	Inventory         []config.ItemSpec
}

type GroundItem struct {
	ID   uint64
	Item config.ItemSpec
	X, Y float64
	Tier string
}

type Chest struct {
	VisualW, VisualH float64
	ID               uint64
	InstanceID       string
	ContainerID      string
	Tier             string // "large" | "small" (legacy fallback)
	Label            string
	Verb             string
	PrefabID         string
	InteractScript   string // "instant_free" | "instant_sp" | "channel_noisy" | "locked_key"
	SPCost           int
	Capacity         int
	SearchSec        float64
	NoiseRadiusM     float64
	Locked           bool
	UnlockKey        string
	Dormant          bool
	UnlockStage      int
	Restockable      bool
	PoolRef          string
	PoolTags         []string
	Scope            string // "exclusive" | "global_random"
	Collider         *config.ContainerCollider
	X, Y             float64
	Opened           bool
	Items            []config.ItemSpec
}

type Corpse struct {
	ID      uint64
	Name    string
	Avatar  string
	NpcType int
	X, Y    float64
	TTL     float64
	Money   int
	Items   []config.ItemSpec
}

type ActiveMeleeSweep struct {
	ID        uint64
	Kind      string
	Shape     string // "" | "sector" | "rect" | "whip"
	Yaw       float64
	MinRangeM float64
	RangeM    float64
	WidthM    float64
	ArcDeg    float64
	DashBackM float64
	Opts      CombatOpts
	StunSec   float64
	TTL       float64
	HitIDs    map[uint64]bool
}

type Projectile struct {
	ID              uint64
	OwnerID         uint64
	Kind            string // "bullet" | "talisman" | "thrown"
	WeaponKey       string
	IconID          string
	SpriteKey       string
	DmgMult         float64
	WfSpFactor      float64
	X, Y            float64
	StartX, StartY  float64
	VX, VY          float64
	TargetX         float64
	TargetY         float64
	LandRadiusM     float64
	Lobbed          bool
	Damage          int
	SubPattern      string
	Shape           string
	Color           string
	Colors          []string
	RadiusM         float64
	SpeedCurve      string
	OrigSpeedMps    float64
	TraveledM       float64
	MaxRangeM       float64
	BaseYaw         float64
	AgeSec          float64
	CurvePhase      float64
	NoPierce        bool
	SkipMiniBlastFX bool
	EndBlastRadiusM float64
	SharedHitIDs    map[uint64]bool
	TrueDamage      int
	SlowSec         float64
	Ailment         string // optional "p" | "u" | "i"
	HomingDeg       float64
	DistLeft        float64
	ArmedSkill      string
	DistM           float64
	PierceObstacles bool
	PierceRemaining int
	HitIDs          map[uint64]bool
	Burst           *BurstTracker
	BurstWave       int
}

type Mine struct {
	ID            uint64
	OwnerID       uint64
	WeaponKey     string
	IconID        string
	DmgMult       float64
	X, Y          float64
	PlantedAt     float64
	ArmLeft       float64
	ArmTotal      float64
	RadiusM       float64
	Damage        int
	HighExplosive bool
	DoubleBlast   bool
	StealthBonus  float64
	FromCaution   bool
	ElemEx        string
	BurstWaves    int
}

type SlashFX struct {
	ID           uint64
	OwnerID      uint64
	Kind         string
	SubKind      string
	WeaponIconID string
	ComboStep    int
	Elem         string
	Color        string
	Colors       []string
	X, Y         float64
	Yaw          float64
	MinRadiusM   float64
	RadiusM      float64
	WidthM       float64
	ArcDeg       float64
	TTL          float64
}

type SmokeCloud struct {
	ID      uint64
	X, Y    float64
	RadiusM float64
	TTL     float64
}

type SoundPing struct {
	ID   uint64
	Kind string
	X, Y float64
	TTL  float64
}

// DoorRuntime tracks a live switchable blast, iron, or glass door inside a MapZone.
type DoorRuntime struct {
	Points          []config.Vec2
	ID              string
	DeviceID        string
	PrefabID        string
	DeviceKind      string // "door_blast" | "door_iron" | "door_glass"
	Label           string
	GroupTag        string
	X, Y, W, H      float64
	InteractRadiusM float64
	Open            bool
	Locked          bool
	UnlockKey       string
}

// DeviceRuntime tracks an interactive landmark device, button, terminal, trap, or defense node inside a MapZone.
type DeviceRuntime struct {
	ID              string
	DeviceID        string
	PrefabID        string
	DeviceKind      string
	Label           string
	Verb            string
	GroupTag        string
	State           string // "idle" | "active" | "triggered" | "armed"
	X, Y, W, H      float64
	InteractRadiusM float64
	CooldownS       float64
	NextReadySec    float64
	UnlockKey       string
}

// MapZone isolates physics, chests, ground loot, traps, projectiles, mines, and grid per map ID.
type MapZone struct {
	Meta                ActiveMapMeta
	Grid                SpatialGrid
	ItemGrid            SpatialGrid
	Actors              []*Actor
	AliveNpcCount       int
	gridPopulated       bool
	GeoVersion          uint64
	VisionWalls         []config.RectObstacle
	BulletWalls         []config.RectObstacle
	BlastWalls          []config.RectObstacle
	visionWallsReady    bool
	visionWallsGeoVer   uint64
	visionWallsSrcPtr   *config.RectObstacle
	visionWallsSrcLen   int
	navGrid             []uint8
	navGeoVer           uint64
	Obstacles           []config.RectObstacle
	TerrainZones        []config.RectObstacle
	ZoneRegions         []config.ZoneRegion
	LastEventSec        float64
	ContainerColliders  []config.RectObstacle
	DoorColliders       []config.RectObstacle
	Doors               []*DoorRuntime
	Devices             []*DeviceRuntime
	Bushes              []config.RectObstacle
	Scenery             []config.SceneryProp
	ChestAnchors        []config.Vec2
	Chests              []*Chest
	Corpses             map[uint64]*Corpse
	Items               map[uint64]*GroundItem
	Traps               map[uint64]*Trap
	Projectiles         map[uint64]*Projectile
	Mines               map[uint64]*Mine
	Slashes             []SlashFX
	Smokes              []SmokeCloud
	SoundPings          []SoundPing
	Floats              []CombatFloat
	PendingBlasts       []PendingBlastWave
	PendingBarrageShots []PendingBarrageShot
	Hazards             []GroundHazard
}

// RebuildStaticCaches extracts vision/bullet/blast blockers, container colliders, and door colliders, and bumps GeoVersion.
func (z *MapZone) RebuildStaticCaches() {
	if z == nil {
		return
	}
	vWalls := z.VisionWalls[:0]
	bWalls := z.BulletWalls[:0]
	blWalls := z.BlastWalls[:0]
	appendIfBlock := func(ob config.RectObstacle) {
		if JudgeObstacleBlocksVision(ob) {
			vWalls = append(vWalls, JudgeVisionOutline(ob))
		}
		if JudgeObstacleBlocksBullets(ob) {
			bWalls = append(bWalls, ob)
		}
		if JudgeObstacleBlocksBlast(ob) {
			blWalls = append(blWalls, ob)
		}
	}
	for _, ob := range z.Obstacles {
		appendIfBlock(ob)
	}
	colls := z.ContainerColliders[:0]
	for _, ch := range z.Chests {
		if ch == nil {
			continue
		}
		kind := JudgeContainerColliderKind(ch.Collider)
		if kind == "" {
			continue
		}
		ob := config.RectObstacle{
			ID:   "ctr_" + strconv.FormatUint(ch.ID, 10),
			Kind: kind,
			X:    ch.X + ch.Collider.OffsetX - ch.Collider.W*0.5,
			Y:    ch.Y + ch.Collider.OffsetY - ch.Collider.H*0.5,
			W:    ch.Collider.W,
			H:    ch.Collider.H,
		}
		colls = append(colls, ob)
		appendIfBlock(ob)
	}
	doorColls := z.DoorColliders[:0]
	for _, dr := range z.Doors {
		if dr == nil || dr.W <= 0 || dr.H <= 0 {
			continue
		}
		ob := config.RectObstacle{
			ID:     "door_" + dr.ID,
			Points: dr.Points,
			Kind:   JudgeDoorObstacleKind(dr.DeviceKind, dr.Open),
			X:      dr.X,
			Y:      dr.Y,
			W:      dr.W,
			H:      dr.H,
		}
		doorColls = append(doorColls, ob)
		appendIfBlock(ob)
	}
	z.ContainerColliders = colls
	z.DoorColliders = doorColls
	z.VisionWalls = vWalls
	z.BulletWalls = bWalls
	z.BlastWalls = blWalls
	z.visionWallsSrcLen = len(z.Obstacles)
	if len(z.Obstacles) > 0 {
		z.visionWallsSrcPtr = &z.Obstacles[0]
	} else {
		z.visionWallsSrcPtr = nil
	}
	z.visionWallsReady = true
	z.GeoVersion++
	z.visionWallsGeoVer = z.GeoVersion
}

// SnapshotCursor tracks per-subscriber static geometry and map-list versions to omit unchanged payloads.
type SnapshotCursor struct {
	MapID        int
	MapGeoVer    uint64
	MapsVer      uint64
	ShopStockVer uint64
	Initialized  bool
}

// SubscriberSnapshot bundles a viewer snapshot and pending discrete logs outside SimWorld lock.
type SubscriberSnapshot struct {
	Sub  *Subscriber
	Snap protocol.WorldSnapshot
	Logs []protocol.LogEventPayload
}

// SimWorld encapsulates the mutable 30Hz authoritative simulation across all active maps.
type SimWorld struct {
	mu                   sync.Mutex
	Mode                 string // "quick" | "demo"
	roomID               string
	onGameEvent          func(GameEvent)
	gd                   *config.GameData
	aiProfiles           map[string]*CompiledAIProfile
	rng                  *rand.Rand
	nextID               uint64
	currentTick          uint64
	zoneIndexTick        uint64
	zoneIndexDirty       bool
	endedFast            atomic.Bool
	SimTimeSec           float64
	history              *PositionHistory
	expiredActors        []uint64
	humanActors          []*Actor
	allHumans            []*Actor
	aliveHumanCount      int
	humanActorsSynced    bool
	activeZoneMask       [64]bool
	activeZoneOverflow   map[int]bool
	mapsCache            []protocol.MapListEntry
	mapsCacheVer         uint64
	mapsCacheStage       int
	mapsCacheRestrictCnt int
	mapsCacheHacked      bool
	zones                map[int]*MapZone
	zoneOrder            []int
	actors               map[uint64]*Actor
	logs                 map[uint64][]protocol.LogEventPayload
	roundNum             int
	newsSeq              uint64
	newsFeed             []MatchNewsEntry
	Match                MatchState
}
