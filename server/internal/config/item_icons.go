package config

// ItemIconSpriteMeta overrides default weapon sprite anchor/angle metadata per icon asset.
type ItemIconSpriteMeta struct {
	NativeAngle    *float64 `json:"nativeAngle,omitempty"`
	AnchorX        *float64 `json:"anchorX,omitempty"`
	AnchorY        *float64 `json:"anchorY,omitempty"`
	LengthSpan     *float64 `json:"lengthSpan,omitempty"`
	GroundRotation *float64 `json:"groundRotation,omitempty"`
}

// ItemIconAsset defines one physical 128x128 transparent WebP icon shared 1:N across templateIds.
// Guns, heavy weapons, and bows may carry a companion WorldAsset (top-down view from a 2x1 sheet).
type ItemIconAsset struct {
	IconID           string              `json:"iconId"`
	Asset            string              `json:"asset"`
	WorldAsset       string              `json:"worldAsset,omitempty"`
	ViewLayout       string              `json:"viewLayout,omitempty"` // "solo" | "dual_side_top" | "grid_2x2"
	Resolution       int                 `json:"resolution,omitempty"`
	Status           string              `json:"status,omitempty"` // "draft" | "verified"
	SeriesID         string              `json:"seriesId,omitempty"`
	NpcOwnerIDs      []int               `json:"npcOwnerIds,omitempty"`
	NpcAvatarRef     string              `json:"npcAvatarRef,omitempty"`
	NetaSource       string              `json:"netaSource,omitempty"`
	AnglePolicy      string              `json:"anglePolicy,omitempty"` // "diag_45" | "horiz_0" | "exempt"
	ExpectedAngleDeg *float64            `json:"expectedAngleDeg,omitempty"`
	MeasuredAngleDeg *float64            `json:"measuredAngleDeg,omitempty"`
	CalibratedDeg    *float64            `json:"calibratedDeg,omitempty"`
	AngleStatus      string              `json:"angleStatus,omitempty"` // "pass" | "calibrated" | "warn" | "exempt"
	SpriteMeta       *ItemIconSpriteMeta `json:"spriteMeta,omitempty"`
	TemplateIDs      []string            `json:"templateIds"`
	OriginNames      []string            `json:"originNames,omitempty"`
}

// ItemIconsManifest is the authoritative registry stored in server/data/item_icons.json.
type ItemIconsManifest struct {
	Version string          `json:"version"`
	Items   []ItemIconAsset `json:"items"`
}

// ProjectileSpriteAsset defines one registered projectile sprite in server/data/projectile_sprites.json.
type ProjectileSpriteAsset struct {
	SpriteKey     string  `json:"spriteKey"`
	Group         string  `json:"group"` // "wb" | "wg" | "wf"
	Shape         string  `json:"shape"`
	Asset         string  `json:"asset"`
	Resolution    int     `json:"resolution,omitempty"`
	Tintable      bool    `json:"tintable"`
	NativeAngle   float64 `json:"nativeAngle"`
	Scale         float64 `json:"scale,omitempty"`
	SpinRadPerSec float64 `json:"spinRadPerSec,omitempty"`
	Status        string  `json:"status,omitempty"` // "draft" | "verified"
	Tier          string  `json:"tier,omitempty"`   // "A" | "B" | "C"
	Note          string  `json:"note,omitempty"`
}

// ProjectileSpritesManifest is stored in server/data/projectile_sprites.json.
type ProjectileSpritesManifest struct {
	Version string                  `json:"version"`
	Sprites []ProjectileSpriteAsset `json:"sprites"`
}

// NpcItemOwner records an NPC that equips a given item templateId.
type NpcItemOwner struct {
	NpcID  int    `json:"npcId"`
	Name   string `json:"name"`
	Avatar string `json:"avatar"`
	Slot   string `json:"slot"`
}
