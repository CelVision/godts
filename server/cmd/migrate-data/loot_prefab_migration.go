package main

import (
	"fmt"
	"sort"
	"strings"

	"dts2d/internal/config"
)

type lootPrefabGroup struct {
	stage   int
	tier    string
	entries []config.LootPoolEntry
}

// migrateLootPrefabsData converts legacy fixed map drops into explicit staged pools.
// Direct ground anchors, hidden items, and traps remain in itemSpawns because they
// have placement semantics that a container pool must never absorb.
func migrateLootPrefabsData(dataDir string) error {
	gd, err := config.LoadAll(dataDir)
	if err != nil {
		return fmt.Errorf("load existing data %s: %w", dataDir, err)
	}
	if len(gd.MapTemplates) != 42 {
		return fmt.Errorf("expected 42 map templates, got %d", len(gd.MapTemplates))
	}

	for _, tmpl := range gd.MapTemplates {
		if tmpl == nil {
			continue
		}
		if tmpl.NeedsAuthoring {
			// Alternate branches deliberately retain their authored source rows
			// until #35 supplies their setpiece containers. Normalize the tier
			// explicitly so runtime no longer needs to infer rarity.
			for i := range tmpl.ItemSpawns {
				if !isDirectLootSpawn(tmpl.ItemSpawns[i]) {
					tmpl.ItemSpawns[i].SpawnTier = migrationSpawnTier(tmpl.ItemSpawns[i])
				}
			}
			if err := config.SaveMapTemplate(dataDir, gd, tmpl); err != nil {
				return fmt.Errorf("save authoring placeholder %s: %w", tmpl.TemplateID, err)
			}
			continue
		}
		groups := make(map[string]*lootPrefabGroup)
		direct := make([]config.MapItemSpawn, 0, len(tmpl.ItemSpawns))
		for _, sp := range tmpl.ItemSpawns {
			if sp.Count <= 0 {
				continue
			}
			if isDirectLootSpawn(sp) {
				direct = append(direct, sp)
				continue
			}
			tier := migrationSpawnTier(sp)
			stage := sp.AreaStage
			if stage == 99 {
				stage = 0
			}
			key := fmt.Sprintf("%d:%s", stage, tier)
			grp := groups[key]
			if grp == nil {
				grp = &lootPrefabGroup{stage: stage, tier: tier}
				groups[key] = grp
			}
			grp.entries = append(grp.entries, config.LootPoolEntry{Item: sp.Item, Count: sp.Count})
		}

		pools := make([]config.LootPoolDef, 0, len(groups))
		keys := make([]string, 0, len(groups))
		for key := range groups {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			grp := groups[key]
			poolID := fmt.Sprintf("maploot.%s.stage%d.%s", tmpl.TemplateID, grp.stage, grp.tier)
			pool := config.LootPoolDef{
				PoolID:        poolID,
				Scope:         "exclusive",
				Stage:         grp.stage,
				RefreshMode:   "initial",
				PreserveOrder: true,
				Entries:       grp.entries,
			}
			if grp.stage > 0 {
				pool.RefreshMode = "restock"
			}
			if len(tmpl.Containers) > 0 {
				pool.Tags = []string{fmt.Sprintf("m%02d", tmpl.SlotID)}
			} else if grp.tier == "large_chest" {
				pool.Tags = []string{"rare"}
			} else {
				pool.Tags = []string{"regular"}
			}
			pools = append(pools, pool)
		}

		tmpl.ItemSpawns = direct
		// Keep authored pools outside this migration namespace, but replace a
		// prior generated run so the command is deterministic and repeatable.
		preserved := make([]config.LootPoolDef, 0, len(tmpl.LootPools)+len(pools))
		for _, pool := range tmpl.LootPools {
			if !strings.HasPrefix(pool.PoolID, "maploot.") {
				preserved = append(preserved, pool)
			}
		}
		tmpl.LootPools = append(preserved, pools...)
		if err := config.SaveMapTemplate(dataDir, gd, tmpl); err != nil {
			return fmt.Errorf("save %s: %w", tmpl.TemplateID, err)
		}
	}

	return checkLootPrefabsData(dataDir)
}

func checkLootPrefabsData(dataDir string) error {
	gd, err := config.LoadAll(dataDir)
	if err != nil {
		return fmt.Errorf("reload migrated data: %w", err)
	}
	if len(gd.MapTemplates) != 42 {
		return fmt.Errorf("expected 42 map templates, got %d", len(gd.MapTemplates))
	}
	for _, tmpl := range gd.MapTemplates {
		if tmpl == nil {
			continue
		}
		for _, sp := range tmpl.ItemSpawns {
			if tmpl.NeedsAuthoring {
				if isDirectLootSpawn(sp) {
					continue
				}
				if sp.SpawnTier == "ground" || sp.SpawnTier == "chest" {
					return fmt.Errorf("authoring template %s retains implicit spawnTier %q", tmpl.TemplateID, sp.SpawnTier)
				}
				continue
			}
			if !isDirectLootSpawn(sp) {
				return fmt.Errorf("template %s retains container-bound itemSpawn %q", tmpl.TemplateID, sp.Item.TemplateID)
			}
		}
		if !tmpl.NeedsAuthoring && len(tmpl.LootPools) == 0 && !tmpl.AllowEmptyLoot && !tmpl.HasFlag("norandom_drop") {
			return fmt.Errorf("template %s has no migrated lootPools", tmpl.TemplateID)
		}
	}

	map99 := gd.MapsByID[99]
	if map99 == nil || len(map99.Branches) == 0 {
		return fmt.Errorf("map_99 branch 0 missing")
	}
	map99Entries, map99Count := 0, 0
	for _, sp := range map99.Branches[0].ItemSpawns {
		map99Entries++
		map99Count += sp.Count
	}
	globalEntries, globalCount := 0, 0
	for _, pool := range gd.GlobalLootPools {
		for _, entry := range pool.Entries {
			globalEntries++
			globalCount += entry.Count
		}
	}
	if map99Entries != globalEntries || map99Count != globalCount {
		return fmt.Errorf("map_99/global pool mismatch entries=%d/%d count=%d/%d", map99Entries, globalEntries, map99Count, globalCount)
	}
	return nil
}

func isDirectLootSpawn(sp config.MapItemSpawn) bool {
	if sp.SpawnTier == "ground_forced" || sp.SpawnTier == "ground_hidden" {
		return true
	}
	kind := strings.ToUpper(strings.TrimSpace(sp.Item.Kind))
	return strings.HasPrefix(kind, "TO") || strings.HasPrefix(strings.ToLower(sp.Item.TemplateID), "trp_to_")
}

// migrationSpawnTier is intentionally only used while materializing data. The
// runtime consumes the explicit result and never guesses from item rarity.
func migrationSpawnTier(sp config.MapItemSpawn) string {
	switch sp.SpawnTier {
	case "large_chest", "chest":
		return "large_chest"
	case "small_chest":
		return "small_chest"
	case "ground_forced":
		return "ground_forced"
	case "ground_hidden":
		return "ground_hidden"
	}
	kind := strings.ToUpper(strings.TrimSpace(sp.Item.Kind))
	if (strings.HasPrefix(kind, "W") || strings.HasPrefix(kind, "D")) && (sp.Count <= 2 || sp.Item.Effect >= 120) {
		return "large_chest"
	}
	return "small_chest"
}
