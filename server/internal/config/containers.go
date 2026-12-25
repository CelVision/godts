package config

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

// ContainerCollider optionally binds a physical AABB footprint centered on (container.X + OffsetX, container.Y + OffsetY).
type ContainerCollider struct {
	Solid         bool    `json:"solid"`
	HeightClass   string  `json:"heightClass,omitempty"` // "" | "low" | "high" | "glass" | "water_deep"
	BlocksVision  bool    `json:"blocksVision,omitempty"`
	BlocksBullets *bool   `json:"blocksBullets,omitempty"`
	BlocksBlast   *bool   `json:"blocksBlast,omitempty"`
	W             float64 `json:"w"`
	H             float64 `json:"h"`
	OffsetX       float64 `json:"offsetX,omitempty"`
	OffsetY       float64 `json:"offsetY,omitempty"`
}

// ValidHeightClass reports whether class is a recognized physical height classification.
func ValidHeightClass(class string) bool {
	switch class {
	case "", "low", "high", "glass", "water_deep", "water_wadeable":
		return true
	default:
		return false
	}
}

// EffectiveBlocksVision reports whether this container blocks sightlines/LOS.
func (c *ContainerCollider) EffectiveBlocksVision() bool {
	if c == nil || !c.Solid {
		return false
	}
	if c.BlocksVision {
		return true
	}
	return c.HeightClass == "high"
}

// EffectiveBlocksBullets reports whether this container blocks linear bullets/projectiles.
func (c *ContainerCollider) EffectiveBlocksBullets() bool {
	if c == nil || !c.Solid {
		return false
	}
	if c.BlocksBullets != nil {
		return *c.BlocksBullets
	}
	return c.HeightClass == "high" || c.HeightClass == "glass" || c.BlocksVision
}

// EffectiveBlocksBlast reports whether this container shields against blast waves.
func (c *ContainerCollider) EffectiveBlocksBlast() bool {
	if c == nil || !c.Solid {
		return false
	}
	if c.BlocksBlast != nil {
		return *c.BlocksBlast
	}
	return c.HeightClass == "high" || c.HeightClass == "glass" || c.BlocksVision
}

// ContainerPrefab declares a reusable loot container archetype stored in server/data/containers.json.
type ContainerPrefab struct {
	VisualW         float64            `json:"visualW,omitempty"`
	VisualH         float64            `json:"visualH,omitempty"`
	ContainerID     string             `json:"containerId"`
	Label           string             `json:"label"`
	Verb            string             `json:"verb,omitempty"`
	PrefabID        string             `json:"prefabId"`
	PoolTags        []string           `json:"poolTags,omitempty"`
	Scope           string             `json:"scope"` // "exclusive" | "global_random"
	DefaultCapacity int                `json:"defaultCapacity"`
	InteractScript  string             `json:"interactScript"` // "instant_free" | "instant_sp" | "channel_noisy" | "locked_key"
	SPCost          int                `json:"spCost,omitempty"`
	SearchSec       float64            `json:"searchSec,omitempty"`
	NoiseRadiusM    float64            `json:"noiseRadiusM,omitempty"`
	Restockable     bool               `json:"restockable,omitempty"`
	Collider        *ContainerCollider `json:"collider,omitempty"`
}

type ContainersCatalog struct {
	Version    string            `json:"version"`
	Containers []ContainerPrefab `json:"containers"`
}

// LootPoolEntry declares one finite-stock entry inside a LootPoolDef.
// Exactly one of Item (explicit item spec) or FromTag (tag-filtered catalog draw) is populated.
type LootPoolEntry struct {
	Item    ItemSpec `json:"item,omitempty"`
	FromTag string   `json:"fromTag,omitempty"`
	Count   int      `json:"count"`
}

// LootPoolDef declares a finite-stock loot pool drawn without replacement.
type LootPoolDef struct {
	PoolID          string          `json:"poolId"`
	Scope           string          `json:"scope"` // "exclusive" | "global_random"
	Tags            []string        `json:"tags,omitempty"`
	Stage           int             `json:"stage"`
	RefreshMode     string          `json:"refreshMode,omitempty"` // "initial" | "restock" | "unlock_on_stage"
	MaxPerContainer int             `json:"maxPerContainer,omitempty"`
	PreserveOrder   bool            `json:"preserveOrder,omitempty"`
	Entries         []LootPoolEntry `json:"entries"`
}

type GlobalLootPoolsFile struct {
	Version string        `json:"version"`
	Pools   []LootPoolDef `json:"pools"`
}

// ContainerInstance stamps a ContainerPrefab onto a SetpieceDef or MapTemplate with optional overrides.
type ContainerInstance struct {
	InstanceID             string     `json:"instanceId"`
	ContainerID            string     `json:"containerId"`
	Label                  string     `json:"label,omitempty"`
	X                      float64    `json:"x"`
	Y                      float64    `json:"y"`
	Rot                    int        `json:"rot,omitempty"`
	CapacityOverride       int        `json:"capacityOverride,omitempty"`
	PoolRef                string     `json:"poolRef,omitempty"`
	UnlockStage            int        `json:"unlockStage,omitempty"`
	InteractScriptOverride string     `json:"interactScriptOverride,omitempty"`
	SPCostOverride         *int       `json:"spCostOverride,omitempty"`
	SearchSecOverride      *float64   `json:"searchSecOverride,omitempty"`
	UnlockKey              string     `json:"unlockKey,omitempty"`
	RestockableOverride    *bool      `json:"restockableOverride,omitempty"`
	FixedItems             []ItemSpec `json:"fixedItems,omitempty"`
}

// ItemPoolSourceRef records reverse provenance from an ItemTemplate to every LootPoolDef referencing it.
type ItemPoolSourceRef struct {
	Source string `json:"source"`
	PoolID string `json:"poolId"`
	Scope  string `json:"scope"`
	Stage  int    `json:"stage"`
	Count  int    `json:"count"`
}

// ValidInteractScript reports whether script is one of the 4 supported container interaction scripts.
func ValidInteractScript(script string) bool {
	switch script {
	case "instant_free", "instant_sp", "channel_noisy", "locked_key":
		return true
	default:
		return false
	}
}

// ValidLootScope reports whether scope is a valid container/pool scope.
func ValidLootScope(scope string) bool {
	return scope == "exclusive" || scope == "global_random"
}

// ValidRefreshMode reports whether mode is a valid stage refresh mode.
func ValidRefreshMode(mode string) bool {
	switch mode {
	case "", "initial", "restock", "unlock_on_stage":
		return true
	default:
		return false
	}
}

// ValidateContainerPrefab validates a single ContainerPrefab definition.
func ValidateContainerPrefab(c *ContainerPrefab) error {
	if c == nil {
		return fmt.Errorf("nil container prefab")
	}
	id := strings.TrimSpace(c.ContainerID)
	if id == "" {
		return fmt.Errorf("container prefab missing containerId")
	}
	if strings.TrimSpace(c.Label) == "" {
		return fmt.Errorf("container prefab %q missing label", id)
	}
	if strings.TrimSpace(c.PrefabID) == "" {
		return fmt.Errorf("container prefab %q missing prefabId", id)
	}
	if !ValidLootScope(c.Scope) {
		return fmt.Errorf("container prefab %q has invalid scope %q", id, c.Scope)
	}
	if c.DefaultCapacity <= 0 {
		return fmt.Errorf("container prefab %q defaultCapacity %d must be > 0", id, c.DefaultCapacity)
	}
	if !ValidInteractScript(c.InteractScript) {
		return fmt.Errorf("container prefab %q has invalid interactScript %q", id, c.InteractScript)
	}
	if c.SPCost < 0 {
		return fmt.Errorf("container prefab %q spCost %d must be >= 0", id, c.SPCost)
	}
	if math.IsNaN(c.SearchSec) || math.IsInf(c.SearchSec, 0) || c.SearchSec < 0 {
		return fmt.Errorf("container prefab %q invalid searchSec %v", id, c.SearchSec)
	}
	if math.IsNaN(c.NoiseRadiusM) || math.IsInf(c.NoiseRadiusM, 0) || c.NoiseRadiusM < 0 {
		return fmt.Errorf("container prefab %q invalid noiseRadiusM %v", id, c.NoiseRadiusM)
	}
	if c.VisualW != 0 || c.VisualH != 0 {
		if c.VisualW <= 0 || c.VisualH <= 0 || c.Collider == nil || !c.Collider.Solid || c.Collider.W > c.VisualW || c.Collider.H > c.VisualH {
			return fmt.Errorf("container prefab %q invalid visual size or footprint", id)
		}
	}
	if c.Collider != nil {
		if !ValidHeightClass(c.Collider.HeightClass) {
			return fmt.Errorf("container prefab %q has invalid collider heightClass %q", id, c.Collider.HeightClass)
		}
		if c.Collider.W <= 0 || c.Collider.H <= 0 {
			return fmt.Errorf("container prefab %q collider size %vx%v must be > 0", id, c.Collider.W, c.Collider.H)
		}
	}
	return nil
}

// ValidateLootPoolDef validates one LootPoolDef, resolves explicit ItemSpecs, checks fromTag matches,
// and appends reverse provenance entries to gd.PoolSourcesByItem.
func ValidateLootPoolDef(gd *GameData, source string, pool *LootPoolDef) error {
	if pool == nil {
		return fmt.Errorf("%s: nil loot pool", source)
	}
	pid := strings.TrimSpace(pool.PoolID)
	if pid == "" {
		return fmt.Errorf("%s: loot pool missing poolId", source)
	}
	if !ValidLootScope(pool.Scope) {
		return fmt.Errorf("%s pool %q has invalid scope %q", source, pid, pool.Scope)
	}
	if pool.Stage < 0 {
		return fmt.Errorf("%s pool %q has negative stage %d", source, pid, pool.Stage)
	}
	if !ValidRefreshMode(pool.RefreshMode) {
		return fmt.Errorf("%s pool %q has invalid refreshMode %q", source, pid, pool.RefreshMode)
	}
	if pool.MaxPerContainer < 0 {
		return fmt.Errorf("%s pool %q has negative maxPerContainer %d", source, pid, pool.MaxPerContainer)
	}
	for ei := range pool.Entries {
		ent := &pool.Entries[ei]
		if ent.Count <= 0 {
			return fmt.Errorf("%s pool %q entry %d count %d must be > 0", source, pid, ei, ent.Count)
		}
		hasTag := strings.TrimSpace(ent.FromTag) != ""
		hasItem := strings.TrimSpace(ent.Item.TemplateID) != "" || strings.TrimSpace(ent.Item.Name) != ""
		if hasTag == hasItem {
			return fmt.Errorf("%s pool %q entry %d must specify exactly one of item or fromTag", source, pid, ei)
		}
		if hasTag {
			if gd != nil && gd.CatalogLoaded {
				matches := gd.TemplatesByTag[strings.TrimSpace(ent.FromTag)]
				if len(matches) == 0 {
					return fmt.Errorf("%s pool %q entry %d fromTag %q matches 0 item templates", source, pid, ei, ent.FromTag)
				}
				for _, tmpl := range matches {
					gd.PoolSourcesByItem[tmpl.TemplateID] = append(gd.PoolSourcesByItem[tmpl.TemplateID], ItemPoolSourceRef{
						Source: source,
						PoolID: pid,
						Scope:  pool.Scope,
						Stage:  pool.Stage,
						Count:  ent.Count,
					})
				}
			}
			continue
		}
		if gd != nil {
			detail := fmt.Sprintf("pool=%s entry=%d stage=%d", pid, ei, pool.Stage)
			if err := gd.ResolveItemSpec(&ent.Item, source, detail); err != nil {
				return fmt.Errorf("%s pool %q entry %d: %w", source, pid, ei, err)
			}
			if ent.Item.TemplateID != "" {
				gd.PoolSourcesByItem[ent.Item.TemplateID] = append(gd.PoolSourcesByItem[ent.Item.TemplateID], ItemPoolSourceRef{
					Source: source,
					PoolID: pid,
					Scope:  pool.Scope,
					Stage:  pool.Stage,
					Count:  ent.Count,
				})
			}
		}
	}
	return nil
}

// ValidateContainerInstance validates a container placement against containers.json, map bounds, and local poolRefs.
func ValidateContainerInstance(gd *GameData, source string, inst *ContainerInstance, localPools map[string]*LootPoolDef) error {
	if inst == nil {
		return fmt.Errorf("%s: nil container instance", source)
	}
	iid := strings.TrimSpace(inst.InstanceID)
	if iid == "" {
		return fmt.Errorf("%s: container instance missing instanceId", source)
	}
	if inst.X < -mapBoundEps || inst.Y < -mapBoundEps || inst.X > 90+mapBoundEps || inst.Y > 90+mapBoundEps {
		return fmt.Errorf("%s container %q position (%v,%v) out of [0,90]", source, iid, inst.X, inst.Y)
	}
	if inst.CapacityOverride < 0 {
		return fmt.Errorf("%s container %q negative capacityOverride %d", source, iid, inst.CapacityOverride)
	}
	if inst.UnlockStage < 0 {
		return fmt.Errorf("%s container %q negative unlockStage %d", source, iid, inst.UnlockStage)
	}
	if inst.InteractScriptOverride != "" && !ValidInteractScript(inst.InteractScriptOverride) {
		return fmt.Errorf("%s container %q invalid interactScriptOverride %q", source, iid, inst.InteractScriptOverride)
	}
	if inst.SPCostOverride != nil && *inst.SPCostOverride < 0 {
		return fmt.Errorf("%s container %q negative spCostOverride %d", source, iid, *inst.SPCostOverride)
	}
	if inst.SearchSecOverride != nil && (*inst.SearchSecOverride < 0 || math.IsNaN(*inst.SearchSecOverride)) {
		return fmt.Errorf("%s container %q invalid searchSecOverride %v", source, iid, *inst.SearchSecOverride)
	}

	var prefab *ContainerPrefab
	if gd != nil && len(gd.ContainersByID) > 0 {
		prefab = gd.ContainersByID[inst.ContainerID]
		if prefab == nil {
			return fmt.Errorf("%s container %q references unknown containerId %q", source, iid, inst.ContainerID)
		}
		if prefab.Collider != nil && prefab.Collider.Solid {
			cx := inst.X + prefab.Collider.OffsetX
			cy := inst.Y + prefab.Collider.OffsetY
			hw, hh := prefab.Collider.W*0.5, prefab.Collider.H*0.5
			if cx-hw < -mapBoundEps || cy-hh < -mapBoundEps || cx+hw > 90+mapBoundEps || cy+hh > 90+mapBoundEps {
				return fmt.Errorf("%s container %q collider out of [0,90] bounds at (%v,%v) %vx%v", source, iid, cx, cy, prefab.Collider.W, prefab.Collider.H)
			}
		}
	}

	if inst.PoolRef != "" {
		isLocal := localPools != nil && localPools[inst.PoolRef] != nil
		isGlobal := gd != nil && gd.GlobalLootPoolsByID != nil && gd.GlobalLootPoolsByID[inst.PoolRef] != nil
		if !isLocal && !isGlobal {
			return fmt.Errorf("%s container %q references missing poolRef %q", source, iid, inst.PoolRef)
		}
		if prefab != nil && prefab.Scope == "exclusive" && !isLocal {
			return fmt.Errorf("%s exclusive container %q cannot bind non-local poolRef %q", source, iid, inst.PoolRef)
		}
	}

	for fi := range inst.FixedItems {
		if gd != nil {
			detail := fmt.Sprintf("container=%s fixed=%d", iid, fi)
			if err := gd.ResolveItemSpec(&inst.FixedItems[fi], source, detail); err != nil {
				return fmt.Errorf("%s container %q fixedItem %d: %w", source, iid, fi, err)
			}
		}
	}
	return nil
}

func loadContainersCatalog(dataDir string, gd *GameData) error {
	path := filepath.Join(dataDir, "containers.json")
	if err := readJSON(path, &gd.Containers); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("load containers.json: %w", err)
	}
	for i := range gd.Containers.Containers {
		c := &gd.Containers.Containers[i]
		if err := ValidateContainerPrefab(c); err != nil {
			return err
		}
		if _, dup := gd.ContainersByID[c.ContainerID]; dup {
			return fmt.Errorf("duplicate containerId %q in containers.json", c.ContainerID)
		}
		gd.ContainersByID[c.ContainerID] = c
	}
	return nil
}

func loadGlobalLootPools(dataDir string, gd *GameData) error {
	path := filepath.Join(dataDir, "loot_pools_global.json")
	var doc GlobalLootPoolsFile
	if err := readJSON(path, &doc); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("load loot_pools_global.json: %w", err)
	}
	gd.GlobalLootPools = doc.Pools
	for i := range gd.GlobalLootPools {
		p := &gd.GlobalLootPools[i]
		if err := ValidateLootPoolDef(gd, "global_loot_pools", p); err != nil {
			return err
		}
		if _, dup := gd.GlobalLootPoolsByID[p.PoolID]; dup {
			return fmt.Errorf("duplicate global poolId %q", p.PoolID)
		}
		gd.GlobalLootPoolsByID[p.PoolID] = p
	}
	return nil
}
