package engine

import (
	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

// MatchPhase tracks the lifecycle state of a room's match (mirroring legacy $gamestate).
type MatchPhase string

const (
	MatchPhaseActive    MatchPhase = "active"     // 0禁 / 1禁（正常激活期）
	MatchPhaseStopEntry MatchPhase = "stop_entry" // 停激活阶段（允许存活胜负判定）
	MatchPhaseCombo     MatchPhase = "combo"      // 2禁+ 连斗（禁止组队，允许存活胜负判定）
	MatchPhaseDuel      MatchPhase = "duel"       // 死斗模式（杏仁豆腐ID卡：清退NPC，纯粹PvP终局）
	MatchPhaseEnded     MatchPhase = "ended"      // 对局结束（全图禁区封闭或胜负已定）
)

// MatchRules configures the map restriction cadence and ending thresholds for a match mode.
type MatchRules struct {
	Mode                  string
	InitialRestricted     int
	AreaAdd               int
	MaxRestrictStages     int
	StopEntryStage        int
	ComboStage            int
	ValidLimit            int
	ComboLimit            int
	DeathLimit            int
	DeathDeno             int
	DeathNume             int
	DisbandTeamsOnCombo   bool
	DisableAreaEscOnCombo bool
	RestrictIntervalSec   float64
	TitlePerksEnabled     bool
}

// StandardModeRules returns the canonical 35-map Permanent Public Big Room rule set:
// 1 initial restricted zone (Map 0 无月之影) + 3 added per 30-min stage,
// entering Stop-Entry & Combo at Stage 3 (disbands all teams, disables auto-escape, closes entry).
func StandardModeRules() MatchRules {
	return MatchRules{
		Mode:                  "standard",
		InitialRestricted:     1,
		AreaAdd:               3,
		MaxRestrictStages:     12,
		StopEntryStage:        3,
		ComboStage:            3,
		ValidLimit:            LegacyValidLimit,
		ComboLimit:            LegacyComboLimit,
		DeathLimit:            LegacyDeathLimit,
		DeathDeno:             LegacyDeathDeno,
		DeathNume:             LegacyDeathNume,
		DisbandTeamsOnCombo:   true,
		DisableAreaEscOnCombo: true,
		RestrictIntervalSec:   1800.0,
		TitlePerksEnabled:     true,
	}
}

// QuickModeRules returns the canonical 11-map Small Room Quick Mode rule set:
// 2 initial restricted zones + 3 added per 10-min stage * 3 stages = 11 total -> forced ending.
func QuickModeRules() MatchRules {
	return MatchRules{
		Mode:                  "quick",
		InitialRestricted:     2,
		AreaAdd:               3,
		MaxRestrictStages:     4, // 0禁:9开 -> 1禁:6开 -> 2禁:3开 -> 3禁:1开决赛圈 -> 4禁:全封闭
		StopEntryStage:        2,
		ComboStage:            2,
		ValidLimit:            LegacyValidLimit,
		ComboLimit:            LegacyComboLimit,
		DisbandTeamsOnCombo:   false,
		DisableAreaEscOnCombo: false,
		RestrictIntervalSec:   600.0,
		TitlePerksEnabled:     true,
	}
}

// DemoModeRules returns the isolated developer sandbox rule set (accelerated cadence + dev cheats allowed).
func DemoModeRules() MatchRules {
	return MatchRules{
		Mode:                  "demo",
		InitialRestricted:     2,
		AreaAdd:               3,
		MaxRestrictStages:     3,
		StopEntryStage:        0,
		ComboStage:            2,
		DisbandTeamsOnCombo:   false,
		DisableAreaEscOnCombo: false,
		RestrictIntervalSec:   240.0,
		TitlePerksEnabled:     true,
	}
}

// MatchState holds all match-global variables cleanly separated from per-Actor state.
type MatchState struct {
	Rules           MatchRules
	Phase           MatchPhase
	RestrictStage   int
	RestrictSec     float64
	AreaOrder       []int // Ordered list of map IDs for progressive restriction
	RestrictedCount int   // Number of maps currently closed from the head of AreaOrder
	WeatherID       int
	Hacked          bool
	HackLeftSec     float64

	ValidPlayers        int
	AlivePlayers        int
	DeadPlayers         int
	PeakPlayers         int
	TotalDeaths         int
	ComboDeathThreshold int

	HighDamage        int
	HighPlayer        string
	TopPlayerKills    int
	TopPlayerKiller   string
	RedDefeated       bool
	RedDefeatedBy     string
	RedDefeatedTarget string
	RedDefeatedMap    string

	WinMode         int // 0=进行中, 1=全灭/全禁死, 2=最后幸存, 3=锁定解除, 4=无参战者, 5=核爆全灭, 6=GM中止, 7=幻境解离
	MatchDBID       int64
	EndingType      string
	EndingReason    string
	WinnerName      string
	WinnerIDs       []uint64
	WinnerNames     []string
	WinnerUserIDs   []int64
	StartedAtSimSec float64
	DuelStarted     bool
	ConsoleAPI      int
	ConsoleAPIMax   int

	Teams        map[string]string // teamName -> password
	ShopStock    map[int]int       // shopIdx -> remaining stock (<0 unlimited)
	ShopStockVer uint64
	Vars         map[string]any // Extensible global event flags (mirroring legacy $gamevars)
}

func (m *MatchState) IsEnded() bool {
	return m.Phase == MatchPhaseEnded
}

// EntryOpen reports whether new players are allowed to register and enter the match.
func (m *MatchState) EntryOpen() bool {
	if m.IsEnded() {
		return false
	}
	if m.Rules.Mode == "demo" {
		return true
	}
	if m.Phase != MatchPhaseActive {
		return false
	}
	if m.Rules.StopEntryStage > 0 && m.RestrictStage >= m.Rules.StopEntryStage {
		return false
	}
	return true
}

// AutoEscapeEnabled reports whether players caught in newly restricted maps are automatically evacuated.
func (m *MatchState) AutoEscapeEnabled() bool {
	if m.IsEnded() {
		return false
	}
	if m.Rules.DisableAreaEscOnCombo && (m.Phase == MatchPhaseCombo || m.Phase == MatchPhaseDuel) {
		return false
	}
	return true
}

func (m *MatchState) NextRestrictMapIDs() []int {
	if m.IsEnded() || m.RestrictedCount >= len(m.AreaOrder) {
		return nil
	}
	end := m.RestrictedCount + m.Rules.AreaAdd
	if end > len(m.AreaOrder) {
		end = len(m.AreaOrder)
	}
	out := make([]int, end-m.RestrictedCount)
	copy(out, m.AreaOrder[m.RestrictedCount:end])
	return out
}

// NextRestrictWaves returns up to `waves` upcoming batches of map IDs scheduled for restriction.
func (m *MatchState) NextRestrictWaves(waves int) [][]int {
	if m.IsEnded() || waves <= 0 || m.Rules.AreaAdd <= 0 || m.RestrictedCount >= len(m.AreaOrder) {
		return nil
	}
	var out [][]int
	cursor := m.RestrictedCount
	for w := 0; w < waves && cursor < len(m.AreaOrder); w++ {
		end := cursor + m.Rules.AreaAdd
		if end > len(m.AreaOrder) {
			end = len(m.AreaOrder)
		}
		batch := make([]int, end-cursor)
		copy(batch, m.AreaOrder[cursor:end])
		out = append(out, batch)
		cursor = end
	}
	return out
}

func (m *MatchState) SetVar(key string, val any) {
	if m.Vars == nil {
		m.Vars = make(map[string]any)
	}
	m.Vars[key] = val
}

func (m *MatchState) GetFlag(key string) bool {
	if m.Vars == nil {
		return false
	}
	v, ok := m.Vars[key].(bool)
	return ok && v
}

// PlayerRuntime isolates human-player session/match counters and extensible clbpara vars.
type PlayerRuntime struct {
	UserID             int64
	SessionToken       string
	Gender             string // "m" | "f"
	Motto              string
	KillMsg            string
	LastWord           string
	DeathStateCode     int
	DeathCause         string
	KillerName         string
	DeathLastWord      string
	FinalMapID         int
	FinalMapName       string
	FinalWeatherName   string
	Manifesto          string
	ActiveTitleID      int
	ActiveTitle        string
	ActiveTitleCss     string
	TitleEntryApplied  bool
	TitleCheater       bool
	EntryNo            int
	JoinSimSec         float64
	UsedCraft          bool
	UsedTeam           bool
	UsedMobilePC       bool
	ChangedWeather     bool
	HasPlayerKill      bool
	KilledMinionOrSeed bool
	UsedPoemOfRuin     bool
	KilledN14          bool
	LootedN14Corpse    bool
	AteWeiqi           bool
	AteJelly           bool
	LastBearTargetID   uint64
	BearStreak         int
	Map2WeaponKillMask uint8
	PlayerKills        int
	Username           string
	CareerLoaded       bool
	CareerValidGames   int
	CareerWinGames     int
	CareerWinRatePct   float64
	Disconnected       bool
	AwayInLobby        bool
	DisconnectLeftSec  float64
	LastInputSimSec    float64
	LastInputAimYaw    float64
	LastInputAimDistM  float64
	HasLastInputAim    bool
	DamageDealt        int
	MaxDamage          int
	DamageTaken        int
	NpcKills           protocol.NpcTierKillsView
	SurvivalSec        float64
	Eliminated         bool
	Escaped            bool
	OpenedVol1Pack     bool
	RadarLeftSec       float64
	RadarMarkers       []protocol.RadarMarkerView
	RadarScanSeq       uint64
	PendingRadarReport *protocol.RadarReportView
	PromptSeq          uint64
	PendingItemPrompt  *protocol.ItemPromptView
	BgmCombatTag       string
	BgmCombatMapID     int
	BgmCombatLeft      float64
	WaveKillStreak     int
	WaveKillDecayLeft  float64
	BgmEventBook       []string
	BgmEventReason     string
	BgmEventLeft       float64
	PendingSpeeches    []protocol.SpeechEvent
	ConsoleUnlocked    bool
	ConsoleNoButton    bool
	ConsoleLastResult  string
	PendingEventStory  *protocol.EventStoryView
	CustomVars         map[string]any // Mirroring legacy player JSON clbpara
}

// Trap represents either a natural map hazard (TO*) or a player-deployed trap (TN*->TO*).
// Trigger radius is 0.5m (1.0m diameter); discovery radius is 1.3m (3.0m with trap detector).
type Trap struct {
	ID        uint64
	OwnerID   uint64 // 0 for natural map-spawned trap (NPCs never trigger natural traps)
	OwnerName string
	Name      string
	Kind      string
	Effect    int
	X, Y      float64
	RadiusM   float64
	Flags     []string
}

// EntryRollTicket holds server-rolled valid entry starter stats & gear before club/map choice.
type EntryRollTicket struct {
	TicketID  string            `json:"ticketId"`
	RoomID    string            `json:"roomId"`
	UserID    int64             `json:"userId"`
	Gender    string            `json:"gender"`
	Motto     string            `json:"motto,omitempty"`
	KillMsg   string            `json:"killMsg,omitempty"`
	LastWord  string            `json:"lastWord,omitempty"`
	BaseAtt   int               `json:"baseAtt"`
	BaseDef   int               `json:"baseDef"`
	MaxHP     int               `json:"maxHp"`
	MaxSP     int               `json:"maxSp"`
	Exp       int               `json:"exp"`
	Money     int               `json:"money"`
	Weapon    config.ItemSpec   `json:"weapon"`
	Body      config.ItemSpec   `json:"body"`
	Bag       []config.ItemSpec `json:"bag"`
	ExpiresAt int64             `json:"expiresAt"`
}

// EntryRoomPreviewDTO returns live room map state + rolled starter package for valid confirmation.
type EntryRoomPreviewDTO struct {
	Room         RoomSummary              `json:"room"`
	Ticket       EntryRollTicket          `json:"ticket"`
	Maps         []protocol.MapListEntry  `json:"maps"`
	Clubs        []config.ClubSpec        `json:"clubs"`
	StoryLines   []string                 `json:"storyLines"`
	EntryStories *config.EntryStoryBundle `json:"entryStories,omitempty"`
}

// NPCRuntime isolates AI/aggro/boss-choreography state from base Actor combat structs.
type NPCRuntime struct {
	TypeID           int
	DefID            int
	ProfileID        string
	Profile          *CompiledAIProfile
	Faction          string
	Disposition      string
	Interactive      bool
	State            string
	Evolved          bool
	BossPhase        int
	AggroTargetID    uint64
	AggroTimer       float64
	ProvokeBonusLeft float64
	LastSeenX        float64
	LastSeenY        float64
	HasLastSeen      bool
	AlertLeft        float64
	RngState         uint64
	DecisionCooldown float64
	HomeX, HomeY     float64
	HasIdleTarget    bool
	IdleTargetX      float64
	IdleTargetY      float64
	IdleTargetTTL    float64
	IdlePauseLeft    float64
	IdleScanYaw      float64
	CombatMoveMode   int // -1=retreat, 0=hold, 1=advance
	SmoothMoveX      float64
	SmoothMoveY      float64
	SteerAvoidDir    float64
	SteerAvoidLeft   float64
	LastX, LastY     float64
	StuckSec         float64
	HasLastPos       bool
	CustomVars       map[string]any
}

var starterWeatherPool = []int{0, 2, 3, 4, 7}

var weatherNames = map[int]string{
	0:  "晴天",
	1:  "大晴",
	2:  "多云",
	3:  "小雨",
	4:  "暴雨",
	5:  "台风",
	6:  "雷雨",
	7:  "下雪",
	8:  "起雾",
	9:  "浓雾",
	10: "瘴气",
	11: "龙卷风",
	12: "暴风雪",
	13: "冰雹",
	14: "离子暴",
	15: "辐射尘",
	16: "臭氧洞",
	17: "极光",
	18: "光玉雨",
}

func WeatherName(id int) string {
	if n, ok := weatherNames[id]; ok {
		return n
	}
	return "晴天"
}

func WeatherVisionMult(id int) float64 {
	switch id {
	case 9: // 浓雾
		return 0.62
	case 8: // 起雾
		return 0.78
	case 4, 5, 6, 12: // 暴雨/台风/雷雨/暴风雪
		return 0.85
	default:
		return 1.0
	}
}

func WeatherAttackFactor(gd *config.GameData, id int) float64 {
	if gd == nil || id < 0 || id >= len(gd.CombatMath.WeatherAttackModifier) {
		return 1.0
	}
	f := 1.0 + float64(gd.CombatMath.WeatherAttackModifier[id])/100.0
	if f < 0.01 {
		return 0.01
	}
	return f
}

func WeatherDefendFactor(gd *config.GameData, id int) float64 {
	if gd == nil || id < 0 || id >= len(gd.CombatMath.WeatherDefendModifier) {
		return 1.0
	}
	f := 1.0 + float64(gd.CombatMath.WeatherDefendModifier[id])/100.0
	if f < 0.01 {
		return 0.01
	}
	return f
}
