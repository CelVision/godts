package protocol

import "dts2d/internal/config"

// LobbyOverviewResponse serves the main lobby landing payload (/api/lobby/overview).
type LobbyOverviewResponse[R any, M any] struct {
	Version       string `json:"version"`
	AdminNotice   string `json:"adminNotice"`
	Rooms         []R    `json:"rooms"`
	RecentMatches []M    `json:"recentMatches"`
	OnlinePlayers int    `json:"onlinePlayers"`
	MaxSmallRooms int    `json:"maxSmallRooms"`
}

// RoomsListResponse lists active rooms (/api/rooms GET).
type RoomsListResponse[R any] struct {
	Rooms []R `json:"rooms"`
}

// RoomEnvelope wraps a single room summary (/api/rooms POST, admin room actions).
type RoomEnvelope[R any] struct {
	Room R `json:"room"`
}

// RoomMapsResponse serves real-time map status for a room (/api/rooms/{id}/maps).
type RoomMapsResponse[R any] struct {
	Room R              `json:"room"`
	Maps []MapListEntry `json:"maps"`
}

// ConfigSummaryResponse summarizes loaded static data counts (/api/config/summary).
type ConfigSummaryResponse struct {
	MapCount       int     `json:"mapCount"`
	NpcCount       int     `json:"npcCount"`
	RecipeCount    int     `json:"recipeCount"`
	ShopItemCount  int     `json:"shopItemCount"`
	ShopCategories int     `json:"shopCategories"`
	ClubCount      int     `json:"clubCount"`
	WeaponProfiles int     `json:"weaponProfiles"`
	TemplateCount  int     `json:"templateCount"`
	MapSizeMeters  float64 `json:"mapSizeMeters"`
	BaseSpeedMps   float64 `json:"baseSpeedMps"`
}

// LeaderboardEntryView represents one row in /api/rank.
type LeaderboardEntryView struct {
	Rank           int     `json:"rank"`
	UserID         int64   `json:"userId"`
	Username       string  `json:"username"`
	DisplayName    string  `json:"displayName"`
	Gender         string  `json:"gender"`
	Avatar         string  `json:"avatar"`
	ActiveTitleID  int     `json:"activeTitleId"`
	ActiveTitle    string  `json:"activeTitle"`
	ActiveTitleCss string  `json:"activeTitleCss,omitempty"`
	Motto          string  `json:"motto"`
	Credits        int     `json:"credits"`
	Credits2       int     `json:"credits2"`
	ValidGames     int     `json:"validGames"`
	WinGames       int     `json:"winGames"`
	WinRatePct     float64 `json:"winRatePct"`
	TotalKills     int     `json:"totalKills"`
	MaxDamage      int     `json:"maxDamage"`
	LastMatchID    int64   `json:"lastMatchId"`
}

// LeaderboardResponse serves paginated leaderboard data (/api/rank).
type LeaderboardResponse struct {
	Tab                string                 `json:"tab"`
	Query              string                 `json:"query"`
	Total              int                    `json:"total"`
	Limit              int                    `json:"limit"`
	Offset             int                    `json:"offset"`
	MinGamesForWinrate int                    `json:"minGamesForWinrate"`
	Items              []LeaderboardEntryView `json:"items"`
}

// MatchesArchiveResponse serves paginated historical matches (/api/matches).
type MatchesArchiveResponse[M any] struct {
	Matches []M `json:"matches"`
	Total   int `json:"total"`
	Limit   int `json:"limit"`
	Offset  int `json:"offset"`
}

// MatchDetailResponse serves archived match details (/api/matches/{id}).
type MatchDetailResponse[M any, W any, N any] struct {
	Match   M   `json:"match"`
	Winners []W `json:"winners"`
	News    []N `json:"news"`
}

// EncyclopediaMapsResponse serves /api/config/maps.
type EncyclopediaMapsResponse[E any] struct {
	Version string `json:"version"`
	Total   int    `json:"total"`
	Maps    []E    `json:"maps"`
}

// EncyclopediaNpcsResponse serves /api/config/npcs.
type EncyclopediaNpcsResponse[E any] struct {
	Version   string                    `json:"version"`
	Total     int                       `json:"total"`
	EvolveMap map[int]map[string]string `json:"evolveMap"`
	NPCs      []E                       `json:"npcs"`
}

// EncyclopediaItemsResponse serves /api/config/items.
type EncyclopediaItemsResponse[E any, S any, L any] struct {
	Total         int `json:"total"`
	Items         []E `json:"items"`
	SourcesByName S   `json:"sourcesByName"`
	FlagLabels    L   `json:"flagLabels"`
}

// CombatMathConstants exposes server combat constants alongside formulas (/api/config/combat-math).
type CombatMathConstants struct {
	RollVarianceMin     float64 `json:"rollVarianceMin"`
	RollVarianceMax     float64 `json:"rollVarianceMax"`
	MinHitRatio         float64 `json:"minHitRatio"`
	MaxHitRatio         float64 `json:"maxHitRatio"`
	UnarmedSkillScale   float64 `json:"unarmedSkillScale"`
	GunButtWepe         int     `json:"gunButtWepe"`
	Club1WeaponDefRatio float64 `json:"club1WeaponDefRatio"`
	Club1WeaponDefCap   int     `json:"club1WeaponDefCap"`
	LegacyBaseExp       int     `json:"legacyBaseExp"`
}

// CombatMathResponse serves /api/config/combat-math.
type CombatMathResponse[W any, P any] struct {
	CombatMath     config.CombatMath   `json:"combatMath"`
	Weathers       []W                 `json:"weathers"`
	WeaponProfiles []P                 `json:"weaponProfiles"`
	Constants      CombatMathConstants `json:"constants"`
}

// RoomGambleTargetStat summarizes aggregate bets placed on one alive participant.
type RoomGambleTargetStat struct {
	ActorID     uint64 `json:"actorId"`
	UserID      int64  `json:"userId,omitempty"`
	DisplayName string `json:"displayName"`
	TotalStake  int    `json:"totalStake"`
	BettorCount int    `json:"bettorCount"`
}

// RoomGambleSummary embeds 切糕刚不灵 state inside GET /api/rooms/{id}/alive.
type RoomGambleSummary struct {
	Allowed         bool                   `json:"allowed"`
	Open            bool                   `json:"open"`
	Reason          string                 `json:"reason,omitempty"`
	CurrentOdds     float64                `json:"currentOdds"`
	TotalPool       int                    `json:"totalPool"`
	PerBetCap       int                    `json:"perBetCap"`
	UserStakeCap    int                    `json:"userStakeCap"`
	MyCredits2      int                    `json:"myCredits2"`
	MyTotalStake    int                    `json:"myTotalStake"`
	MyTargetActorID uint64                 `json:"myTargetActorId,omitempty"`
	MyTargetName    string                 `json:"myTargetName,omitempty"`
	MyLockedOdds    float64                `json:"myLockedOdds,omitempty"`
	Targets         []RoomGambleTargetStat `json:"targets"`
}

// RoomGambleRequest places a qiegao bet via POST /api/rooms/{id}/alive/gamble.
type RoomGambleRequest struct {
	TargetActorID uint64 `json:"targetActorId"`
	Amount        int    `json:"amount"`
}

// RoomGambleResponse confirms a placed bet and returns updated pool state.
type RoomGambleResponse struct {
	TargetActorID uint64            `json:"targetActorId"`
	TargetName    string            `json:"targetName"`
	Amount        int               `json:"amount"`
	LockedOdds    float64           `json:"lockedOdds"`
	NewCredits2   int               `json:"newCredits2"`
	Summary       RoomGambleSummary `json:"summary"`
}

// RoomSponsorRequest dispatches a sponsored courier via POST /api/rooms/{id}/alive/sponsor.
type RoomSponsorRequest struct {
	TargetActorID uint64 `json:"targetActorId"`
	ShopIndex     int    `json:"shopIndex"`
}

// RoomSponsorResponse confirms a dispatched courier delivery.
type RoomSponsorResponse struct {
	TargetActorID uint64 `json:"targetActorId"`
	TargetName    string `json:"targetName"`
	ItemName      string `json:"itemName"`
	CostQiegao    int    `json:"costQiegao"`
	NewCredits2   int    `json:"newCredits2"`
}
