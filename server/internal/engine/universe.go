package engine

import (
	"math/rand"
	"sort"
	"strings"

	"dts2d/internal/config"
)

// ActiveMapMeta represents a single active map slot bound to a concrete MapTemplate for a match.
type ActiveMapMeta struct {
	ID              int
	Name            string
	TemplateID      string
	BiomeID         string
	WeatherExposure float64
	HasExposure     bool
	IsIndoor        bool
	Thumbnail       string
	Tag             string
	Description     string
	GridCoord       string
	BranchIdx       int
	IsDeepZone      bool
	NoRandomDrop    bool
	NoRandomNPC     bool
	NoEscTP         bool
	Restricted      bool
	IsShop          bool
}

func pickMapTemplate(gd *config.GameData, m *config.MapDef, rng *rand.Rand) *config.MapTemplate {
	if gd == nil || !gd.MapTemplatesLoaded || m == nil || len(m.TemplatePool) == 0 {
		return nil
	}
	total := 0
	for _, pe := range m.TemplatePool {
		if pe.Weight > 0 && gd.MapTemplatesByID[pe.TemplateID] != nil {
			total += pe.Weight
		}
	}
	if total <= 0 {
		return nil
	}
	roll := 0
	if rng != nil {
		roll = rng.Intn(total)
	}
	acc := 0
	for _, pe := range m.TemplatePool {
		tmpl := gd.MapTemplatesByID[pe.TemplateID]
		if pe.Weight <= 0 || tmpl == nil {
			continue
		}
		acc += pe.Weight
		if roll < acc {
			return tmpl
		}
	}
	return nil
}

func parseMapFlags(flags []string) (isDeep, noRandDrop, noRandNpc, noEscTp bool) {
	for _, f := range flags {
		switch f {
		case "deepzone":
			isDeep = true
		case "norandom_drop":
			noRandDrop = true
		case "norandom_npc":
			noRandNpc = true
		case "noesc_tp":
			noEscTp = true
		}
	}
	return
}

func buildActiveMapMeta(gd *config.GameData, mid int, rng *rand.Rand) (ActiveMapMeta, bool) {
	m := gd.MapsByID[mid]
	if m == nil {
		return ActiveMapMeta{}, false
	}
	if tmpl := pickMapTemplate(gd, m, rng); tmpl != nil {
		isDeep, noRandDrop, noRandNpc, noEscTp := parseMapFlags(tmpl.Flags)
		tag := tmpl.Tag
		if tag == "" {
			tag = m.Tag
		}
		gridCoord := ""
		if len(m.Branches) > 0 {
			gridCoord = strings.TrimSpace(m.Branches[0].GridCoord)
		}
		return ActiveMapMeta{
			ID:              mid,
			Name:            tmpl.Name,
			TemplateID:      tmpl.TemplateID,
			BiomeID:         tmpl.BiomeID,
			WeatherExposure: tmpl.WeatherExposure,
			HasExposure:     true,
			IsIndoor:        tmpl.IsIndoor,
			Thumbnail:       tmpl.Thumbnail,
			Tag:             tag,
			Description:     tmpl.Description,
			GridCoord:       gridCoord,
			BranchIdx:       tmpl.BranchID,
			IsDeepZone:      isDeep,
			NoRandomDrop:    noRandDrop,
			NoRandomNPC:     noRandNpc,
			NoEscTP:         noEscTp,
			Restricted:      false,
			IsShop:          mid == 0 || tag == "shop",
		}, true
	}

	// Legacy branch fallback strictly for synthetic tests that do not load map_templates/.
	if len(m.Branches) == 0 {
		return ActiveMapMeta{}, false
	}
	brIdx := 0
	hasLock := false
	for _, f := range m.Branches[0].Flags {
		if f == "lockbranch" {
			hasLock = true
			break
		}
	}
	if !hasLock && len(m.Branches) > 1 && rng.Intn(100) >= 50 {
		b1 := m.Branches[1]
		if b1.Name != "" && (b1.Name != m.Branches[0].Name || len(b1.ItemSpawns) > 0) {
			brIdx = 1
		}
	}
	br := m.Branches[brIdx]
	isDeep, noRandDrop, noRandNpc, noEscTp := parseMapFlags(br.Flags)
	tag := br.Tag
	if tag == "" {
		tag = m.Tag
	}
	gridCoord := strings.TrimSpace(br.GridCoord)
	if gridCoord == "" && len(m.Branches) > 0 {
		gridCoord = strings.TrimSpace(m.Branches[0].GridCoord)
	}
	return ActiveMapMeta{
		ID:           mid,
		Name:         br.Name,
		BiomeID:      BiomeForMapID(mid),
		Tag:          tag,
		Description:  br.Description,
		GridCoord:    gridCoord,
		BranchIdx:    brIdx,
		IsDeepZone:   isDeep,
		NoRandomDrop: noRandDrop,
		NoRandomNPC:  noRandNpc,
		NoEscTP:      noEscTp,
		Restricted:   false,
		IsShop:       mid == 0 || tag == "shop",
	}, true
}

// DrawStandardModeMaps loads all 35 canonical playable maps (0..34, excluding pool 99) for Permanent Big Room matches.
func DrawStandardModeMaps(gd *config.GameData, rng *rand.Rand) []ActiveMapMeta {
	ids := make([]int, 0, len(gd.Maps))
	for _, m := range gd.Maps {
		if m.ID == 99 {
			continue
		}
		ids = append(ids, m.ID)
	}
	sort.Ints(ids)
	out := make([]ActiveMapMeta, 0, len(ids))
	for _, mid := range ids {
		if meta, ok := buildActiveMapMeta(gd, mid, rng); ok {
			out = append(out, meta)
		}
	}
	return out
}

// DrawQuickModeMaps mirrors PHPDTS rs_game_active_maps() while ensuring both
// permanent anchor maps (0 无月之影, 33 雏菊之丘) + 9 tag-drawn maps = 11 maps.
func DrawQuickModeMaps(gd *config.GameData, rng *rand.Rand) []ActiveMapMeta {
	picked := make([]int, 0, 11)
	seen := make(map[int]bool, 12)

	entryID := 0
	excludeMap := map[int]bool{34: true}
	var pickRules map[string]int
	if gd.SpawnRules.GameMapsMode != nil {
		entryID = gd.SpawnRules.GameMapsMode.Entry
		for _, ex := range gd.SpawnRules.GameMapsMode.Exclude {
			excludeMap[ex] = true
		}
		pickRules = gd.SpawnRules.GameMapsMode.Pick
	}

	picked = append(picked, entryID)
	seen[entryID] = true

	// Fixed secondary anchor map (33 雏菊之丘) if present so Quick Mode has 2 fixed + 9 random = 11 maps.
	if _, ok := gd.MapsByID[33]; ok && !seen[33] && !excludeMap[33] {
		picked = append(picked, 33)
		seen[33] = true
	}

	// Build tag pools from remaining playable maps (excluding 99, entry, 33, excluded).
	pools := make(map[string][]int)
	for _, m := range gd.Maps {
		if m.ID == 99 || seen[m.ID] || excludeMap[m.ID] {
			continue
		}
		if m.Tag != "" {
			pools[m.Tag] = append(pools[m.Tag], m.ID)
		}
	}

	tagOrder := make([]string, 0, len(pickRules))
	for t := range pickRules {
		tagOrder = append(tagOrder, t)
	}
	sort.Strings(tagOrder)

	for _, tag := range tagOrder {
		want := pickRules[tag]
		pool := append([]int(nil), pools[tag]...)
		rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
		for i := 0; i < want && i < len(pool); i++ {
			id := pool[i]
			if !seen[id] {
				seen[id] = true
				picked = append(picked, id)
			}
		}
	}

	out := make([]ActiveMapMeta, 0, len(picked))
	for _, mid := range picked {
		if meta, ok := buildActiveMapMeta(gd, mid, rng); ok {
			out = append(out, meta)
		}
	}
	return out
}

// SplitMapLootForMeta separates Stage-0/99 rare/high-value items from common ground drops
// reading strictly from the bound MapTemplate when loaded (zero cross-branch fallback).
func SplitMapLootForMeta(gd *config.GameData, meta ActiveMapMeta) (chestLoot []config.ItemSpec, groundLoot []config.ItemSpec) {
	if gd != nil && gd.MapTemplatesLoaded {
		if tmpl := gd.MapTemplatesByID[meta.TemplateID]; tmpl != nil {
			return splitLootSpawns(gd, tmpl.ItemSpawns)
		}
		return splitLootSpawns(gd, nil)
	}
	return SplitMapLoot(gd, gd.MapsByID[meta.ID], meta.BranchIdx)
}

// SplitMapLoot separates Stage-0/99 rare/high-value items (for fixed chests) from common ground drops.
func SplitMapLoot(gd *config.GameData, m *config.MapDef, branchIdx int) (chestLoot []config.ItemSpec, groundLoot []config.ItemSpec) {
	var spawns []config.MapItemSpawn
	if m != nil && branchIdx >= 0 && branchIdx < len(m.Branches) {
		spawns = m.Branches[branchIdx].ItemSpawns
		if len(spawns) == 0 && len(m.Branches) > 0 && (gd == nil || !gd.MapTemplatesLoaded) {
			spawns = m.Branches[0].ItemSpawns
		}
	}
	return splitLootSpawns(gd, spawns)
}

func splitLootSpawns(gd *config.GameData, spawns []config.MapItemSpawn) (chestLoot []config.ItemSpec, groundLoot []config.ItemSpec) {
	for _, sp := range spawns {
		if sp.AreaStage != 0 && sp.AreaStage != 99 {
			continue
		}
		if isRareChestItem(sp) {
			chestLoot = append(chestLoot, sp.Item)
		} else {
			groundLoot = append(groundLoot, sp.Item)
		}
	}
	// Supplement rare chest pool with high-tier items from randomequip.itemhigh if map spawns are sparse.
	if len(chestLoot) < 6 {
		if re, ok := gd.LootPools.TieredPools["randomequip"]; ok {
			if high, ok := re.Tiers["itemhigh"]; ok {
				for _, it := range high {
					chestLoot = append(chestLoot, it)
					if len(chestLoot) >= 12 {
						break
					}
				}
			}
		}
	}
	if len(groundLoot) < 10 {
		if pool, ok := gd.LootPools.FlatPools["stitem"]; ok {
			groundLoot = append(groundLoot, pool...)
		}
	}
	return chestLoot, groundLoot
}

func isRareChestItem(sp config.MapItemSpawn) bool {
	if sp.SpawnTier == "chest" || sp.SpawnTier == "large_chest" {
		return true
	}
	if sp.SpawnTier == "small_chest" || sp.SpawnTier == "ground_forced" {
		return false
	}
	if strings.HasPrefix(sp.Item.Kind, "W") || strings.HasPrefix(sp.Item.Kind, "D") {
		if sp.Count <= 2 || sp.Item.Effect >= 120 {
			return true
		}
	}
	return false
}

func classifyMapSpawnTier(sp config.MapItemSpawn) string {
	switch sp.SpawnTier {
	case "large_chest", "chest":
		return "large_chest"
	case "small_chest":
		return "small_chest"
	case "ground_forced":
		return "ground_forced"
	case "ground_hidden":
		return "ground_hidden"
	default:
		if isRareChestItem(sp) {
			return "large_chest"
		}
		return "small_chest"
	}
}

// --- Authentic PHPDTS Qualitative Intel Helpers (hide exact numbers from enemies) ---

func FormatHPState(hp, maxHp int) string {
	if hp <= 0 {
		return "已经死亡"
	}
	if maxHp <= 0 {
		return "并无大碍"
	}
	pct := float64(hp) / float64(maxHp)
	switch {
	case pct > 0.7:
		return "并无大碍"
	case pct > 0.3:
		return "伤痕累累"
	default:
		return "生命危险"
	}
}

func FormatSPState(sp, maxSp int) string {
	if maxSp <= 0 {
		return "精力充沛"
	}
	pct := float64(sp) / float64(maxSp)
	switch {
	case pct > 0.7:
		return "精力充沛"
	case pct > 0.3:
		return "略有疲惫"
	default:
		return "精疲力尽"
	}
}

func FormatRageState(rage int) string {
	switch {
	case rage >= 70:
		return "暴怒"
	case rage >= 30:
		return "愤怒"
	default:
		return "平静"
	}
}

func FormatWepeState(eff int) string {
	switch {
	case eff >= 1000:
		return "无敌神器"
	case eff >= 300:
		return "威力可观"
	case eff >= 80:
		return "略有威胁"
	default:
		return "不值一提"
	}
}

func IsEquipmentKind(kind string) bool {
	if kind == "" {
		return false
	}
	return strings.HasPrefix(kind, "W") ||
		strings.HasPrefix(kind, "D") ||
		strings.HasPrefix(kind, "A") ||
		strings.HasPrefix(kind, "ss")
}

func EquipSlotForKind(kind string) string {
	switch {
	case strings.HasPrefix(kind, "W"):
		return "weapon"
	case strings.HasPrefix(kind, "DB"):
		return "body"
	case strings.HasPrefix(kind, "DH"):
		return "head"
	case strings.HasPrefix(kind, "DA"):
		return "arm"
	case strings.HasPrefix(kind, "DF"):
		return "foot"
	case strings.HasPrefix(kind, "A") || strings.HasPrefix(kind, "ss"):
		return "accessory"
	default:
		return ""
	}
}

func ClubIDForWeaponKind(kind string) (int, bool) {
	switch {
	case strings.HasPrefix(kind, "WP") || strings.HasPrefix(kind, "WN"):
		return 1, true
	case strings.HasPrefix(kind, "WK"):
		return 2, true
	case strings.HasPrefix(kind, "WC") || strings.HasPrefix(kind, "WB"):
		return 3, true
	case strings.HasPrefix(kind, "WG") || strings.HasPrefix(kind, "WJ"):
		return 4, true
	case strings.HasPrefix(kind, "WD"):
		return 5, true
	case strings.HasPrefix(kind, "WF"):
		return 9, true
	default:
		return 0, false
	}
}
