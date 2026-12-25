package config

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ValidBiomeIDs enumerates the 7 canonical visual biome identifiers shared between server and client.
var ValidBiomeIDs = map[string]bool{
	"moonless":        true,
	"school_urban":    true,
	"snow_frost":      true,
	"wasteland_grave": true,
	"scifi_facility":  true,
	"daisy_forest":    true,
	"shrine_eastern":  true,
}

// ValidBiomeID reports whether id is one of the 7 supported battlefield biomes.
func ValidBiomeID(id string) bool {
	return ValidBiomeIDs[id]
}

// DeviceAnchor declares an interactive landmark/device slot placed inside a MapTemplate.
// Shared contract with #26 (interactive devices); runtime state machines land separately.
type DeviceAnchor struct {
	ID              string  `json:"id"`
	DeviceKind      string  `json:"deviceKind"`
	PrefabID        string  `json:"prefabId,omitempty"`
	X               float64 `json:"x"`
	Y               float64 `json:"y"`
	W               float64 `json:"w"`
	H               float64 `json:"h"`
	InteractRadiusM float64 `json:"interactRadiusM,omitempty"`
	CooldownS       float64 `json:"cooldownS,omitempty"`
	UnlockKey       string  `json:"unlockKey,omitempty"`
}

// SetpiecePlacement stamps a reusable SetpieceDef into a MapTemplate (expander lands in MP3).
type SetpiecePlacement struct {
	SetpieceID    string  `json:"setpieceId"`
	X             float64 `json:"x"`
	Y             float64 `json:"y"`
	Rot           int     `json:"rot,omitempty"`
	StyleOverride string  `json:"styleOverride,omitempty"`
}

// SetpieceDef defines a reusable building/landscape sub-prefab stored under server/data/setpieces/.
type SetpieceDef struct {
	SetpieceID  string              `json:"setpieceId"`
	Name        string              `json:"name"`
	Width       float64             `json:"width"`
	Height      float64             `json:"height"`
	Obstacles   []RectObstacle      `json:"obstacles,omitempty"`
	Bushes      []RectObstacle      `json:"bushes,omitempty"`
	Scenery     []SceneryProp       `json:"scenery,omitempty"`
	ChestPoints []Vec2              `json:"chestPoints,omitempty"`
	Devices     []DeviceAnchor      `json:"devices,omitempty"`
	Containers  []ContainerInstance `json:"containers,omitempty"`
}

// TemplatePoolEntry binds a MapSlot (map_XX.json) to a weighted candidate MapTemplate.
type TemplatePoolEntry struct {
	TemplateID string `json:"templateId"`
	Weight     int    `json:"weight"`
}

// An optional name binds a slot to a specific NPC independently of catalog order.
type NPCSpawnPoint struct {
	Vec2
	Name string `json:"name,omitempty"`
}

// MapTemplate is a completely self-contained independent MapPrefab stored at
// server/data/map_templates/<templateId>.json. Runtime loading never falls back to another template.
type MapTemplate struct {
	Baked            BakedColliders           `json:"-"`
	BushMasks        map[string]*BushMask     `json:"-"`
	SchemaVersion    int                      `json:"schemaVersion,omitempty"`
	TemplateID       string                   `json:"templateId"`
	SlotID           int                      `json:"slotId"`
	BranchID         int                      `json:"branchId"`
	Name             string                   `json:"name"`
	Description      string                   `json:"description,omitempty"`
	Tag              string                   `json:"tag,omitempty"`
	BG               string                   `json:"bg,omitempty"`
	Thumbnail        string                   `json:"thumbnail,omitempty"`
	BiomeID          string                   `json:"biomeId"`
	IsIndoor         bool                     `json:"isIndoor"`
	WeatherExposure  float64                  `json:"weatherExposure"`
	AllowEmptyLoot   bool                     `json:"allowEmptyLoot,omitempty"`
	NeedsAuthoring   bool                     `json:"_needsAuthoring,omitempty"`
	Flags            []string                 `json:"flags,omitempty"`
	Events           []string                 `json:"events,omitempty"`
	BaseFloor        *BaseFloorSpec           `json:"baseFloor,omitempty"`
	RoomFrames       []RoomFramePlacement     `json:"roomFrames,omitempty"`
	Buildings        []BuildingPlacement      `json:"buildings,omitempty"`
	OutdoorEntities  []OutdoorEntityPlacement `json:"outdoorEntities,omitempty"`
	LootRoleBindings map[string]string        `json:"lootRoleBindings,omitempty"`
	Entities         []SceneEntity            `json:"entities,omitempty"`
	ZoneRegions      []ZoneRegion             `json:"zoneRegions,omitempty"`
	Setpieces        []SetpiecePlacement      `json:"setpieces,omitempty"`
	Spatial          MapSpatial               `json:"spatial"`
	Devices          []DeviceAnchor           `json:"devices,omitempty"`
	Containers       []ContainerInstance      `json:"containers,omitempty"`
	LootPools        []LootPoolDef            `json:"lootPools,omitempty"`
	ItemSpawns       []MapItemSpawn           `json:"itemSpawns,omitempty"`
	NPCSpawns        map[int]int              `json:"npcSpawns,omitempty"`
	NPCSpawnPoints   map[int][]NPCSpawnPoint  `json:"npcSpawnPoints,omitempty"`
}

// HasFlag reports whether flag is present in the template's Flags slice.
func (t *MapTemplate) HasFlag(flag string) bool {
	if t == nil {
		return false
	}
	for _, f := range t.Flags {
		if f == flag {
			return true
		}
	}
	return false
}

const mapBoundEps = 0.01

// ValidateMapTemplate checks hard invariants for a single MapTemplate.
// It does not mutate state; item reference resolution is performed separately in loadMapTemplates.
func ValidateMapTemplate(t *MapTemplate) error {
	if t == nil {
		return fmt.Errorf("nil map template")
	}
	tid := strings.TrimSpace(t.TemplateID)
	if tid == "" {
		return fmt.Errorf("map template missing templateId")
	}
	if strings.TrimSpace(t.Name) == "" {
		return fmt.Errorf("map template %q missing name", tid)
	}
	if !ValidBiomeID(t.BiomeID) {
		return fmt.Errorf("map template %q has invalid biomeId %q", tid, t.BiomeID)
	}
	if math.IsNaN(t.WeatherExposure) || math.IsInf(t.WeatherExposure, 0) || t.WeatherExposure < 0 || t.WeatherExposure > 1 {
		return fmt.Errorf("map template %q weatherExposure %v out of [0,1]", tid, t.WeatherExposure)
	}
	if t.Spatial.Width != 90 || t.Spatial.Height != 90 {
		return fmt.Errorf("map template %q spatial bounds %vx%v != 90x90", tid, t.Spatial.Width, t.Spatial.Height)
	}
	checkRect := func(group, id string, x, y, w, h float64) error {
		if w <= 0 || h <= 0 {
			return fmt.Errorf("map template %q %s %q has non-positive size %vx%v", tid, group, id, w, h)
		}
		if x < -mapBoundEps || y < -mapBoundEps || x+w > 90+mapBoundEps || y+h > 90+mapBoundEps {
			return fmt.Errorf("map template %q %s %q out of [0,90] bounds: x=%v y=%v w=%v h=%v", tid, group, id, x, y, w, h)
		}
		return nil
	}
	for _, list := range [][]RectObstacle{t.Spatial.Obstacles, t.Spatial.TerrainZones} {
		for _, ob := range list {
			if len(ob.Points) == 0 {
				continue
			}
			if err := checkRect("outline", ob.ID, ob.X, ob.Y, ob.W, ob.H); err != nil {
				return err
			}
			if !validColliderOutline(ob.Points) {
				return fmt.Errorf("map template %q invalid convex outline %q", tid, ob.ID)
			}
			for _, pt := range ob.Points {
				if pt.X < ob.X-1e-8 || pt.Y < ob.Y-1e-8 || pt.X > ob.X+ob.W+1e-8 || pt.Y > ob.Y+ob.H+1e-8 {
					return fmt.Errorf("map template %q point outside bounds of %q", tid, ob.ID)
				}
			}
		}
	}
	for _, o := range t.Spatial.Obstacles {
		if err := checkRect("obstacle", o.ID, o.X, o.Y, o.W, o.H); err != nil {
			return err
		}
	}
	for _, b := range t.Spatial.Bushes {
		if err := checkRect("bush", b.ID, b.X, b.Y, b.W, b.H); err != nil {
			return err
		}
	}
	for _, sc := range t.Spatial.Scenery {
		if err := checkRect("scenery", sc.ID, sc.X, sc.Y, sc.W, sc.H); err != nil {
			return err
		}
	}
	for i, cp := range t.Spatial.ChestPoints {
		if cp.X < -mapBoundEps || cp.Y < -mapBoundEps || cp.X > 90+mapBoundEps || cp.Y > 90+mapBoundEps {
			return fmt.Errorf("map template %q chestPoint[%d] out of [0,90] bounds: (%v,%v)", tid, i, cp.X, cp.Y)
		}
	}
	for typeID, points := range t.NPCSpawnPoints {
		if typeID <= 0 || len(points) > t.NPCSpawns[typeID] {
			return fmt.Errorf("map template %q npcSpawnPoints[%d] inconsistent with npcSpawns", tid, typeID)
		}
		for i, pt := range points {
			if !(pt.X >= 0 && pt.X < t.Spatial.Width && pt.Y >= 0 && pt.Y < t.Spatial.Height) {
				return fmt.Errorf("map template %q npcSpawnPoints[%d][%d] out of bounds: (%v,%v)", tid, typeID, i, pt.X, pt.Y)
			}
		}
	}
	for _, d := range t.Devices {
		if strings.TrimSpace(d.ID) == "" || strings.TrimSpace(d.DeviceKind) == "" {
			return fmt.Errorf("map template %q device missing id or deviceKind", tid)
		}
		if err := checkRect("device", d.ID, d.X, d.Y, d.W, d.H); err != nil {
			return err
		}
	}
	for i := range t.ZoneRegions {
		if err := ValidateZoneRegion("map template "+tid, &t.ZoneRegions[i]); err != nil {
			return err
		}
	}
	for i, rf := range t.RoomFrames {
		if strings.TrimSpace(rf.ID) == "" || strings.TrimSpace(rf.ShellID) == "" {
			return fmt.Errorf("map template %q roomFrame[%d] missing id or shellId", tid, i)
		}
	}
	for i, ent := range t.Entities {
		if strings.TrimSpace(ent.ID) == "" || strings.TrimSpace(ent.PrefabID) == "" {
			return fmt.Errorf("map template %q entity[%d] missing id or prefabId", tid, i)
		}
		for _, tg := range ent.Tags {
			if !ValidZoneTag(tg) {
				return fmt.Errorf("map template %q entity %q unknown tag %q", tid, ent.ID, tg)
			}
		}
	}
	if len(t.ItemSpawns) == 0 && len(t.LootPools) == 0 && !t.AllowEmptyLoot && !t.HasFlag("norandom_drop") {
		return fmt.Errorf("map template %q has empty itemSpawns and lootPools without allowEmptyLoot or norandom_drop flag", tid)
	}
	return nil
}

func loadMapTemplates(dataDir string, gd *GameData) error {
	dir := filepath.Join(dataDir, "map_templates")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			for i := range gd.Maps {
				if gd.Maps[i].ID != 99 && len(gd.Maps[i].TemplatePool) > 0 {
					return fmt.Errorf("map %d defines templatePool but %s does not exist", gd.Maps[i].ID, dir)
				}
			}
			return nil
		}
		return fmt.Errorf("read map_templates dir: %w", err)
	}

	var files []string
	for _, ent := range entries {
		if !ent.IsDir() && strings.HasSuffix(ent.Name(), ".json") {
			files = append(files, ent.Name())
		}
	}
	sort.Strings(files)

	gd.MapTemplates = make([]*MapTemplate, 0, len(files))
	for _, name := range files {
		full := filepath.Join(dir, name)
		var tmpl MapTemplate
		if err := readJSON(full, &tmpl); err != nil {
			return fmt.Errorf("load %s: %w", full, err)
		}
		stem := strings.TrimSuffix(name, ".json")
		if tmpl.TemplateID != stem {
			return fmt.Errorf("map template file %s has mismatched templateId %q", name, tmpl.TemplateID)
		}
		if _, dup := gd.MapTemplatesByID[tmpl.TemplateID]; dup {
			return fmt.Errorf("duplicate map templateId %q", tmpl.TemplateID)
		}
		if err := tmpl.loadColliders(dataDir); err != nil {
			return fmt.Errorf("load map colliders: %w", err)
		}
		if err := tmpl.loadBushMasks(dataDir); err != nil {
			return fmt.Errorf("load bush masks: %w", err)
		}
		if err := ValidateMapTemplate(&tmpl); err != nil {
			return err
		}
		for ii := range tmpl.ItemSpawns {
			detail := fmt.Sprintf("spawn=%d stage=%d", ii, tmpl.ItemSpawns[ii].AreaStage)
			if err := gd.ResolveItemSpec(&tmpl.ItemSpawns[ii].Item, "map_template:"+tmpl.TemplateID, detail); err != nil {
				return fmt.Errorf("resolve map template %q item %d: %w", tmpl.TemplateID, ii, err)
			}
		}
		localPools := make(map[string]*LootPoolDef, len(tmpl.LootPools))
		for pi := range tmpl.LootPools {
			lp := &tmpl.LootPools[pi]
			if err := ValidateLootPoolDef(gd, "map_template:"+tmpl.TemplateID, lp); err != nil {
				return err
			}
			if _, dup := localPools[lp.PoolID]; dup {
				return fmt.Errorf("map template %q duplicates loot pool %q", tmpl.TemplateID, lp.PoolID)
			}
			localPools[lp.PoolID] = lp
		}
		seenInst := make(map[string]bool, len(tmpl.Containers))
		for ci := range tmpl.Containers {
			inst := &tmpl.Containers[ci]
			if err := ValidateContainerInstance(gd, "map_template:"+tmpl.TemplateID, inst, localPools); err != nil {
				return err
			}
			if seenInst[inst.InstanceID] {
				return fmt.Errorf("map template %q duplicates container instanceId %q", tmpl.TemplateID, inst.InstanceID)
			}
			seenInst[inst.InstanceID] = true
		}
		ptr := &tmpl
		gd.MapTemplates = append(gd.MapTemplates, ptr)
		gd.MapTemplatesByID[tmpl.TemplateID] = ptr
	}
	gd.MapTemplatesLoaded = len(gd.MapTemplates) > 0

	// Validate every playable MapSlot's templatePool when templates are loaded.
	if gd.MapTemplatesLoaded {
		// Validate RoomFrame and L4 Building/OutdoorEntity references across all templates.
		for _, tmpl := range gd.MapTemplates {
			for _, rf := range tmpl.RoomFrames {
				if gd.RoomShellsByID[rf.ShellID] == nil {
					return fmt.Errorf("map template %q roomFrame %q references missing room shell %q", tmpl.TemplateID, rf.ID, rf.ShellID)
				}
			}
			if gd.Prefabs != nil {
				for _, bp := range tmpl.Buildings {
					if !isRightAngle(bp.RotDeg) {
						return fmt.Errorf("map template %q building %q rotDeg %d must be multiple of 90", tmpl.TemplateID, bp.ID, bp.RotDeg)
					}
					if gd.Prefabs.Buildings[bp.BuildingID] == nil {
						return fmt.Errorf("map template %q building %q references missing buildingId %q", tmpl.TemplateID, bp.ID, bp.BuildingID)
					}
				}
				for _, oe := range tmpl.OutdoorEntities {
					if gd.Prefabs.Atoms[oe.AtomID] == nil {
						return fmt.Errorf("map template %q outdoorEntity %q references missing atomId %q", tmpl.TemplateID, oe.ID, oe.AtomID)
					}
					for _, tg := range oe.Tags {
						if !ValidZoneTag(tg) {
							return fmt.Errorf("map template %q outdoorEntity %q unknown tag %q", tmpl.TemplateID, oe.ID, tg)
						}
					}
				}
			}
		}
		for i := range gd.Maps {
			m := &gd.Maps[i]
			if m.ID == 99 {
				continue
			}
			if len(m.TemplatePool) == 0 {
				return fmt.Errorf("map slot %d (%s) has empty templatePool", m.ID, m.Name)
			}
			seen := make(map[string]bool, len(m.TemplatePool))
			totalWeight := 0
			for _, pe := range m.TemplatePool {
				if pe.Weight <= 0 {
					return fmt.Errorf("map slot %d templatePool entry %q has non-positive weight %d", m.ID, pe.TemplateID, pe.Weight)
				}
				if seen[pe.TemplateID] {
					return fmt.Errorf("map slot %d templatePool duplicates %q", m.ID, pe.TemplateID)
				}
				seen[pe.TemplateID] = true
				tmpl := gd.MapTemplatesByID[pe.TemplateID]
				if tmpl == nil {
					return fmt.Errorf("map slot %d references missing map template %q", m.ID, pe.TemplateID)
				}
				if tmpl.SlotID != m.ID {
					return fmt.Errorf("map slot %d references template %q owned by slot %d", m.ID, pe.TemplateID, tmpl.SlotID)
				}
				totalWeight += pe.Weight
			}
			if totalWeight <= 0 {
				return fmt.Errorf("map slot %d templatePool has zero total weight", m.ID)
			}
		}
	}
	return nil
}

type writableMapTemplate struct {
	SchemaVersion    int                      `json:"schemaVersion,omitempty"`
	TemplateID       string                   `json:"templateId"`
	SlotID           int                      `json:"slotId"`
	BranchID         int                      `json:"branchId"`
	Name             string                   `json:"name"`
	Description      string                   `json:"description,omitempty"`
	Tag              string                   `json:"tag,omitempty"`
	BG               string                   `json:"bg,omitempty"`
	Thumbnail        string                   `json:"thumbnail,omitempty"`
	BiomeID          string                   `json:"biomeId"`
	IsIndoor         bool                     `json:"isIndoor"`
	WeatherExposure  float64                  `json:"weatherExposure"`
	AllowEmptyLoot   bool                     `json:"allowEmptyLoot,omitempty"`
	NeedsAuthoring   bool                     `json:"_needsAuthoring,omitempty"`
	Flags            []string                 `json:"flags,omitempty"`
	Events           []string                 `json:"events,omitempty"`
	BaseFloor        *BaseFloorSpec           `json:"baseFloor,omitempty"`
	RoomFrames       []RoomFramePlacement     `json:"roomFrames,omitempty"`
	Buildings        []BuildingPlacement      `json:"buildings,omitempty"`
	OutdoorEntities  []OutdoorEntityPlacement `json:"outdoorEntities,omitempty"`
	LootRoleBindings map[string]string        `json:"lootRoleBindings,omitempty"`
	Entities         []SceneEntity            `json:"entities,omitempty"`
	ZoneRegions      []ZoneRegion             `json:"zoneRegions,omitempty"`
	Setpieces        []SetpiecePlacement      `json:"setpieces,omitempty"`
	Spatial          MapSpatial               `json:"spatial"`
	Devices          []DeviceAnchor           `json:"devices,omitempty"`
	Containers       []ContainerInstance      `json:"containers,omitempty"`
	LootPools        []LootPoolDef            `json:"lootPools,omitempty"`
	ItemSpawns       []writableMapItemSpawn   `json:"itemSpawns,omitempty"`
	NPCSpawns        map[int]int              `json:"npcSpawns,omitempty"`
	NPCSpawnPoints   map[int][]NPCSpawnPoint  `json:"npcSpawnPoints,omitempty"`
}

// NPC definitions are loaded after templates, so bind named slots separately.
func validateSpawnNames(gd *GameData, t *MapTemplate) error {
	for typeID, points := range t.NPCSpawnPoints {
		for _, p := range points {
			if p.Name == "" {
				continue
			}
			matches := 0
			if gd != nil {
				for i := range gd.NPCs.NPCs {
					d := &gd.NPCs.NPCs[i]
					if d.TypeID == typeID && d.Name == p.Name {
						matches++
					}
				}
			}
			if matches != 1 {
				return fmt.Errorf("map template %q npcSpawnPoints[%d] name %q matches %d NPCs", t.TemplateID, typeID, p.Name, matches)
			}
		}
	}
	return nil
}

// SaveMapTemplate persists an independent MapTemplate JSON file while keeping item catalog references compact.
func SaveMapTemplate(dataDir string, gd *GameData, t *MapTemplate) error {
	if err := ValidateMapTemplate(t); err != nil {
		return err
	}
	if err := validateSpawnNames(gd, t); err != nil {
		return err
	}
	out := writableMapTemplate{
		SchemaVersion:    t.SchemaVersion,
		TemplateID:       t.TemplateID,
		SlotID:           t.SlotID,
		BranchID:         t.BranchID,
		Name:             t.Name,
		Description:      t.Description,
		Tag:              t.Tag,
		BG:               t.BG,
		Thumbnail:        t.Thumbnail,
		BiomeID:          t.BiomeID,
		IsIndoor:         t.IsIndoor,
		WeatherExposure:  t.WeatherExposure,
		AllowEmptyLoot:   t.AllowEmptyLoot,
		NeedsAuthoring:   t.NeedsAuthoring,
		Flags:            t.Flags,
		Events:           t.Events,
		BaseFloor:        t.BaseFloor,
		RoomFrames:       t.RoomFrames,
		Buildings:        t.Buildings,
		OutdoorEntities:  t.OutdoorEntities,
		LootRoleBindings: t.LootRoleBindings,
		Entities:         t.Entities,
		ZoneRegions:      t.ZoneRegions,
		Setpieces:        t.Setpieces,
		Spatial:          t.Spatial,
		Devices:          t.Devices,
		Containers:       t.Containers,
		LootPools:        t.LootPools,
		NPCSpawns:        t.NPCSpawns,
		NPCSpawnPoints:   t.NPCSpawnPoints,
	}
	if len(t.ItemSpawns) > 0 {
		out.ItemSpawns = make([]writableMapItemSpawn, len(t.ItemSpawns))
		for si, sp := range t.ItemSpawns {
			out.ItemSpawns[si] = writableMapItemSpawn{
				AreaStage: sp.AreaStage,
				Count:     sp.Count,
				SpawnTier: sp.SpawnTier,
				Item:      toWritableItemSpec(gd, sp.Item),
			}
		}
	}
	return WriteJSONFileAtomic(filepath.Join(dataDir, "map_templates", t.TemplateID+".json"), out)
}
