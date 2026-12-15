package protocol

import "dts2d/internal/config"

// AdminOverviewResponse serves GET /api/admin/overview.
type AdminOverviewResponse[R any, U any, M any] struct {
	AdminNotice   string `json:"adminNotice"`
	Rooms         []R    `json:"rooms"`
	Users         []U    `json:"users"`
	RecentMatches []M    `json:"recentMatches"`
}

// AdminNoticeResponse serves POST /api/admin/notice.
type AdminNoticeResponse struct {
	AdminNotice string `json:"adminNotice"`
}

// AdminRoomActorsResponse serves GET /api/admin/rooms/{id}/actors.
type AdminRoomActorsResponse[A any] struct {
	RoomID string `json:"roomId"`
	Mode   string `json:"mode"`
	Actors []A    `json:"actors"`
}

// AdminGrantItemResponse serves POST /api/admin/rooms/{id}/grant-item.
type AdminGrantItemResponse struct {
	Granted  config.ItemSpec `json:"granted"`
	Delivery string          `json:"delivery"`
}

// AdminUserResponse serves admin user update endpoints.
type AdminUserResponse[U any] struct {
	User U `json:"user"`
}

// AdminCatalogHealthResponse serves GET /api/admin/catalog/health.
type AdminCatalogHealthResponse struct {
	Health config.CatalogHealthReport `json:"health"`
}

// AdminCatalogItemsResponse serves GET /api/admin/catalog/items.
type AdminCatalogItemsResponse[E any] struct {
	Total  int `json:"total"`
	Offset int `json:"offset"`
	Limit  int `json:"limit"`
	Items  []E `json:"items"`
}

// AdminCatalogValidateResponse serves POST /api/admin/catalog/validate.
type AdminCatalogValidateResponse struct {
	Ok     bool                        `json:"ok"`
	Health *config.CatalogHealthReport `json:"health,omitempty"`
	Error  string                      `json:"error,omitempty"`
}

// AdminCatalogReloadErrorResponse reports catalog validation failure on reload.
type AdminCatalogReloadErrorResponse struct {
	Error  string                     `json:"error"`
	Health config.CatalogHealthReport `json:"health"`
}

// AdminCatalogReloadResponse serves POST /api/admin/catalog/reload.
type AdminCatalogReloadResponse struct {
	Reloaded bool                       `json:"reloaded"`
	Health   config.CatalogHealthReport `json:"health"`
}

// DevMapsListResponse serves GET /api/dev/maps.
type DevMapsListResponse[S any] struct {
	Maps []S `json:"maps"`
}

// DevMapDetailResponse serves GET /api/dev/maps/{id}.
type DevMapDetailResponse[B any, R any] struct {
	Map              *config.MapDef    `json:"map"`
	BranchIdx        int               `json:"branchIdx"`
	Biome            B                 `json:"biome"`
	HasCustomSpatial bool              `json:"hasCustomSpatial"`
	EffectiveSpatial config.MapSpatial `json:"effectiveSpatial"`
	DefaultSpatial   config.MapSpatial `json:"defaultSpatial"`
	ResolvedSpawns   []R               `json:"resolvedSpawns"`
}

// DevSpatialSaveResponse serves PUT/POST /api/dev/maps/{id}/spatial*.
type DevSpatialSaveResponse struct {
	Saved            bool              `json:"saved"`
	HasCustomSpatial bool              `json:"hasCustomSpatial"`
	EffectiveSpatial config.MapSpatial `json:"effectiveSpatial"`
}

// DevSpawnsSaveResponse serves PUT /api/dev/maps/{id}/spawns.
type DevSpawnsSaveResponse[R any] struct {
	Saved          bool        `json:"saved"`
	ResolvedSpawns []R         `json:"resolvedSpawns"`
	NpcSpawns      map[int]int `json:"npcSpawns"`
}

// DevRebalanceLootResponse serves POST /api/dev/maps/{id}/rebalance-loot.
type DevRebalanceLootResponse[St any, R any] struct {
	BeforeStats   St   `json:"beforeStats"`
	AfterStats    St   `json:"afterStats"`
	PreviewSpawns []R  `json:"previewSpawns"`
	Saved         bool `json:"saved"`
}

// DevNpcsListResponse serves GET /api/dev/npcs.
type DevNpcsListResponse struct {
	NPCs      []config.NpcDef           `json:"npcs"`
	Total     int                       `json:"total"`
	EvolveMap map[int]map[string]string `json:"evolveMap"`
}

// DevNpcMutationResponse serves POST/PUT /api/dev/npcs*.
type DevNpcMutationResponse struct {
	NPC   *config.NpcDef `json:"npc"`
	Saved bool           `json:"saved"`
}

// DevItemMutationResponse serves POST/PUT /api/dev/items*.
type DevItemMutationResponse struct {
	Template *config.ItemTemplate `json:"template"`
	Category string               `json:"category"`
	Saved    bool                 `json:"saved"`
}

// DevItemDeleteConflictResponse serves 409 responses on DELETE /api/dev/items/{id}.
type DevItemDeleteConflictResponse struct {
	Error     string                `json:"error"`
	WhereUsed []config.ItemUsageRef `json:"whereUsed"`
}
