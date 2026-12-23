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

// DevInspectMapSummary summarizes one MapTemplate for GET /api/dev/inspect/maps.
type DevInspectMapSummary struct {
	TemplateID      string  `json:"templateId"`
	SlotID          int     `json:"slotId"`
	BranchID        int     `json:"branchId"`
	Name            string  `json:"name"`
	BiomeID         string  `json:"biomeId"`
	IsIndoor        bool    `json:"isIndoor"`
	WeatherExposure float64 `json:"weatherExposure"`
	LiveInRoom      bool    `json:"liveInRoom"`
	Obstacles       int     `json:"obstacles"`
	BakedWalls      int     `json:"bakedWalls"`
	TerrainZones    int     `json:"terrainZones"`
	Containers      int     `json:"containers"`
	Doors           int     `json:"doors"`
	Devices         int     `json:"devices"`
	IssueCount      int     `json:"issueCount"`
}

// DevInspectMapsResponse serves GET /api/dev/inspect/maps.
type DevInspectMapsResponse struct {
	RoomID string                 `json:"roomId"`
	Maps   []DevInspectMapSummary `json:"maps"`
}

// DevInspectAuditIssue reports one concrete structural anomaly on a map zone.
type DevInspectAuditIssue struct {
	Severity string  `json:"severity"`
	Code     string  `json:"code"`
	EntityID string  `json:"entityId,omitempty"`
	Message  string  `json:"message"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
}

// DevInspectAuditSummary aggregates entity counts and audit issues for an inspected map.
type DevInspectAuditSummary struct {
	Walls        int                    `json:"walls"`
	BakedWalls   int                    `json:"bakedWalls"`
	Covers       int                    `json:"covers"`
	Pillars      int                    `json:"pillars"`
	Trees        int                    `json:"trees"`
	Bushes       int                    `json:"bushes"`
	Canopies     int                    `json:"canopies"`
	TerrainZones int                    `json:"terrainZones"`
	Containers   int                    `json:"containers"`
	Doors        int                    `json:"doors"`
	Devices      int                    `json:"devices"`
	GroundItems  int                    `json:"groundItems"`
	HiddenItems  int                    `json:"hiddenItems"`
	NPCs         int                    `json:"npcs"`
	Issues       []DevInspectAuditIssue `json:"issues"`
}

// DevInspectMapResponse serves GET /api/dev/inspect/map/{templateId}.
type DevInspectMapResponse struct {
	RoomID          string                 `json:"roomId"`
	Template        *config.MapTemplate    `json:"template"`
	Snapshot        WorldSnapshot          `json:"snapshot"`
	Audit           DevInspectAuditSummary `json:"audit"`
	HasSavedClean   bool                   `json:"hasSavedClean"`
	HasSavedOverlay bool                   `json:"hasSavedOverlay"`
}

// DevInspectScreenshotRequest carries a rendered PNG data URL for POST /api/dev/inspect/map/{templateId}/screenshot.
type DevInspectScreenshotRequest struct {
	Variant string `json:"variant"`
	DataURL string `json:"dataUrl"`
}

// DevInspectScreenshotResponse confirms persistence of an inspection PNG screenshot.
type DevInspectScreenshotResponse struct {
	OK         bool   `json:"ok"`
	TemplateID string `json:"templateId"`
	Variant    string `json:"variant"`
	Path       string `json:"path"`
	Bytes      int    `json:"bytes"`
}

// DevRoomShellsListResponse serves GET /api/dev/room-shells.
type DevRoomShellsListResponse struct {
	Shells []config.RoomShellDef `json:"shells"`
}

// DevRoomShellSaveResponse serves PUT /api/dev/room-shells/{shellId}.
type DevRoomShellSaveResponse struct {
	OK      bool                 `json:"ok"`
	ShellID string               `json:"shellId"`
	Shell   *config.RoomShellDef `json:"shell"`
}

// DevRoomShellDeleteResponse serves DELETE /api/dev/room-shells/{shellId}.
type DevRoomShellDeleteResponse struct {
	Deleted string `json:"deleted"`
}

// DevRoomShellDeleteConflictResponse serves 409 responses on DELETE /api/dev/room-shells/{shellId}.
type DevRoomShellDeleteConflictResponse struct {
	Error        string   `json:"error"`
	ReferencedBy []string `json:"referencedBy"`
}

// DevAssetEntry describes one selectable runtime PNG asset under webDir/assets/<category>/.
type DevAssetEntry struct {
	Path      string `json:"path"`
	Category  string `json:"category"`
	Name      string `json:"name"`
	SizeBytes int64  `json:"sizeBytes"`
}

// DevPrefabAtomSummary summarizes one L1 prefab atom for GET /api/dev/prefabs.
type DevPrefabAtomSummary struct {
	AtomID   string  `json:"atomId"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	WorldW   float64 `json:"worldW"`
	WorldH   float64 `json:"worldH"`
	Layer    string  `json:"layer,omitempty"`
	Asset    string  `json:"asset,omitempty"`
}

// DevPrefabRoomSummary summarizes one L2 prefab room for GET /api/dev/prefabs.
type DevPrefabRoomSummary struct {
	RoomID string  `json:"roomId"`
	Name   string  `json:"name"`
	GridW  float64 `json:"gridW"`
	GridH  float64 `json:"gridH"`
	Parts  int     `json:"parts"`
}

// DevPrefabBuildingSummary summarizes one L3 prefab building for GET /api/dev/prefabs.
type DevPrefabBuildingSummary struct {
	BuildingID  string  `json:"buildingId"`
	Name        string  `json:"name"`
	WorldW      float64 `json:"worldW"`
	WorldH      float64 `json:"worldH"`
	Rooms       int     `json:"rooms"`
	SkinEnabled bool    `json:"skinEnabled,omitempty"`
	SkinAsset   string  `json:"skinAsset,omitempty"`
	IoUScore    float64 `json:"iouScore,omitempty"`
}

// DevPrefabsResponse serves GET /api/dev/prefabs.
type DevPrefabsResponse struct {
	Atoms     []DevPrefabAtomSummary     `json:"atoms"`
	Rooms     []DevPrefabRoomSummary     `json:"rooms"`
	Buildings []DevPrefabBuildingSummary `json:"buildings"`
}

// DevAssetsListResponse serves GET /api/dev/assets/list.
type DevAssetsListResponse struct {
	Assets []DevAssetEntry `json:"assets"`
}
