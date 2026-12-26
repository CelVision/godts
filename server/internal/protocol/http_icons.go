package protocol

import "dts2d/internal/config"

// PublicItemIconEntry is the lightweight visual descriptor served by GET /api/config/item-icons.
type PublicItemIconEntry struct {
	Asset      string                     `json:"asset"`
	WorldAsset string                     `json:"worldAsset,omitempty"`
	ViewLayout string                     `json:"viewLayout,omitempty"`
	Resolution int                        `json:"resolution,omitempty"`
	SpriteMeta *config.ItemIconSpriteMeta `json:"spriteMeta,omitempty"`
}

// PublicProjectileSpriteEntry is served by GET /api/config/item-icons for PixiJS projectile rendering.
type PublicProjectileSpriteEntry struct {
	Asset         string  `json:"asset"`
	Group         string  `json:"group"`
	Shape         string  `json:"shape"`
	Tintable      bool    `json:"tintable"`
	NativeAngle   float64 `json:"nativeAngle"`
	Scale         float64 `json:"scale,omitempty"`
	SpinRadPerSec float64 `json:"spinRadPerSec,omitempty"`
}

// ConfigItemIconsResponse is the public icon/projectile manifest consumed by client lazy-loaders.
type ConfigItemIconsResponse struct {
	Version        string                                 `json:"version"`
	Icons          map[string]PublicItemIconEntry         `json:"icons"`
	TemplateToIcon map[string]string                      `json:"templateToIcon"`
	NameToIcon     map[string]string                      `json:"nameToIcon"`
	Projectiles    map[string]PublicProjectileSpriteEntry `json:"projectiles"`
}

// AdminItemCodexMeta enriches each catalog row in the Developer Workshop codex table.
type AdminItemCodexMeta struct {
	Category            string                `json:"category"`
	IconID              string                `json:"iconId,omitempty"`
	Asset               string                `json:"asset,omitempty"`
	WorldAsset          string                `json:"worldAsset,omitempty"`
	ViewLayout          string                `json:"viewLayout,omitempty"`
	Resolution          int                   `json:"resolution,omitempty"`
	ArtStatus           string                `json:"artStatus"` // "custom" | "missing"
	SeriesID            string                `json:"seriesId,omitempty"`
	NetaSource          string                `json:"netaSource,omitempty"`
	AnglePolicy         string                `json:"anglePolicy,omitempty"`
	ExpectedAngleDeg    *float64              `json:"expectedAngleDeg,omitempty"`
	MeasuredAngleDeg    *float64              `json:"measuredAngleDeg,omitempty"`
	CalibratedDeg       *float64              `json:"calibratedDeg,omitempty"`
	AngleStatus         string                `json:"angleStatus,omitempty"`
	SharedTemplateCount int                   `json:"sharedTemplateCount,omitempty"`
	SharedTemplateIDs   []string              `json:"sharedTemplateIds,omitempty"`
	NpcOwners           []config.NpcItemOwner `json:"npcOwners,omitempty"`
	PoisonDisguiseOf    string                `json:"poisonDisguiseOf,omitempty"`
	BarrageShape        string                `json:"barrageShape,omitempty"`
}

// AdminCategoryArtStat tracks custom-art progress per catalog domain.
type AdminCategoryArtStat struct {
	Total  int `json:"total"`
	Mapped int `json:"mapped"`
}

// AdminNpcFilterOption powers the NPC dropdown filter in the Developer Workshop item codex.
type AdminNpcFilterOption struct {
	NpcID  int    `json:"npcId"`
	Name   string `json:"name"`
	Avatar string `json:"avatar"`
}

// AdminItemArtSummary aggregates full-catalog art completion stats returned with paginated codex queries.
type AdminItemArtSummary struct {
	TotalTemplates    int                             `json:"totalTemplates"`
	CustomMappedCount int                             `json:"customMappedCount"`
	UniqueIconsCount  int                             `json:"uniqueIconsCount"`
	DualViewCount     int                             `json:"dualViewCount"`
	WarnAngleCount    int                             `json:"warnAngleCount"`
	ByCategory        map[string]AdminCategoryArtStat `json:"byCategory"`
	NpcOptions        []AdminNpcFilterOption          `json:"npcOptions"`
}

// AdminCatalogCodexResponse is returned by GET /api/admin/catalog/items.
type AdminCatalogCodexResponse[T any] struct {
	Total   int                 `json:"total"`
	Offset  int                 `json:"offset"`
	Limit   int                 `json:"limit"`
	Summary AdminItemArtSummary `json:"summary"`
	Items   []T                 `json:"items"`
}

// AdminBarrageShapeSummary summarizes each registered WF barrage.shape found in weapons.json.
type AdminBarrageShapeSummary struct {
	Shape     string   `json:"shape"`
	Tier      string   `json:"tier"` // "A" | "B" | "C"
	Count     int      `json:"count"`
	Examples  []string `json:"examples"`
	SpriteKey string   `json:"spriteKey,omitempty"`
	Asset     string   `json:"asset,omitempty"`
	Tintable  bool     `json:"tintable,omitempty"`
}

// AdminProjectilesCatalogResponse is returned by GET /api/admin/catalog/projectiles.
type AdminProjectilesCatalogResponse struct {
	Version       string                         `json:"version"`
	Sprites       []config.ProjectileSpriteAsset `json:"sprites"`
	BarrageShapes []AdminBarrageShapeSummary     `json:"barrageShapes"`
}
