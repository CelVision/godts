package engine

// GameEventType identifies discrete gameplay events emitted by SimWorld for async achievement evaluation.
type GameEventType string

const (
	GameEventNPCKill         GameEventType = "npc_kill"
	GameEventPlayerKill      GameEventType = "player_kill"
	GameEventCraftItem       GameEventType = "craft_item"
	GameEventConsumeFood     GameEventType = "consume_food"
	GameEventEnhanceItem     GameEventType = "enhance_item"
	GameEventMobilePCHack    GameEventType = "mobile_pc_hack"
	GameEventCorpseSweep     GameEventType = "corpse_sweep"
	GameEventSing            GameEventType = "sing"
	GameEventDuelStart       GameEventType = "duel_start"
	GameEventSoloEscape      GameEventType = "solo_escape"
	GameEventMatchEnd        GameEventType = "match_end"
	GameEventAchievementHint GameEventType = "achievement_hint"
)

// MatchEndParticipant captures final per-player state at match settlement for achievement evaluation.
type MatchEndParticipant struct {
	UserID             int64
	ActorID            uint64
	Name               string
	TeamID             string
	Alive              bool
	IsWinner           bool
	UsedCraft          bool
	UsedTeam           bool
	KilledMinionOrSeed bool
}

// GameEvent is a lightweight immutable event emitted outside the simulation lock into an async consumer.
type GameEvent struct {
	Type     GameEventType
	RoomID   string
	RoomMode string

	// Acting player metadata
	UserID  int64
	ActorID uint64
	Name    string
	TeamID  string

	// Victim metadata (for npc_kill / player_kill)
	TargetUserID         int64
	TargetName           string
	TargetNpcType        int
	TargetTier           string
	TargetHasPlayerKill  bool
	TargetUsedMobilePC   bool
	TargetChangedWeather bool
	TargetUsedPoemOfRuin bool
	KillerJoinSimSec     float64
	TargetJoinSimSec     float64
	InDuelPhase          bool
	KillCause            string // "combat" | "poison" | "trap"

	// Craft / Consume / Enhance / Item action metadata
	ItemName         string
	ItemKind         string
	ItemFlags        []string
	Effect           int
	DeltaEffect      int
	EnhanceKind      string // "nail" | "whetstone" | "needle"
	IsPoisoned       bool
	SweepCount       int
	ElapsedFromJoin  float64
	ElapsedFromStart float64

	// Match end summary
	EndingType    string
	WinMode       int
	EndingReason  string
	Participants  []MatchEndParticipant
	AchievementID int
}

// SetRoomID records the owning room identifier on SimWorld for downstream event correlation.
func (w *SimWorld) SetRoomID(roomID string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.roomID = roomID
}

// SetEventSink registers a non-blocking callback invoked whenever SimWorld emits a GameEvent.
func (w *SimWorld) SetEventSink(fn func(GameEvent)) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.onGameEvent = fn
}

func (w *SimWorld) emitGameEventLocked(ev GameEvent) {
	if w.onGameEvent == nil {
		return
	}
	if ev.RoomID == "" {
		ev.RoomID = w.roomID
	}
	if ev.RoomMode == "" {
		ev.RoomMode = w.Mode
	}
	w.onGameEvent(ev)
}
