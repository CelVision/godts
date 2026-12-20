package engine

import (
	"math"
	"testing"

	"dts2d/internal/config"
)

func TestDualBranchMapTemplateDirectLoading(t *testing.T) {
	gd, err := config.LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}

	seen := make(map[string]ActiveMapMeta)
	for seed := int64(100); seed < 300 && len(seen) < 14; seed++ {
		w := NewSimWorldWithMode(gd, seed, "standard")
		for _, mid := range []int{1, 2, 5, 6, 14, 19, 32} {
			z := w.zones[mid]
			if z == nil {
				t.Fatalf("standard mode seed %d missing map %d", seed, mid)
			}
			if _, ok := seen[z.Meta.TemplateID]; !ok {
				seen[z.Meta.TemplateID] = z.Meta
			}
			// Verify map 32 branch isolation for fixed NPC spawns (Type 88 SCP only on m32_scp_facility).
			if mid == 32 {
				scpCount := 0
				for _, a := range w.actors {
					if a.IsBot && a.NpcType == 88 && a.MapID == 32 {
						scpCount++
					}
				}
				if z.Meta.TemplateID == "m32_scp_facility" && scpCount != 4 {
					t.Fatalf("m32_scp_facility expected 4 Type-88 SCPs, got %d", scpCount)
				}
				if z.Meta.TemplateID == "m32_level_0" && scpCount != 0 {
					t.Fatalf("m32_level_0 must not leak m32_scp_facility NPCs, got %d", scpCount)
				}
			}
		}
	}

	expect := map[string]struct {
		biome    string
		isIndoor bool
		exposure float64
	}{
		"m01_terminus":      {"moonless", true, 0.22},
		"m01_trantor":       {"scifi_facility", false, 1.0},
		"m02_rf_school":     {"school_urban", false, 0.72},
		"m02_empty_school":  {"school_urban", false, 0.72},
		"m05_command":       {"scifi_facility", true, 0.22},
		"m05_ruined_river":  {"wasteland_grave", false, 1.0},
		"m06_dream_manor":   {"daisy_forest", true, 0.22},
		"m06_scarlet_manor": {"shrine_eastern", true, 0.22},
		"m14_hikarizaka":    {"school_urban", false, 0.72},
		"m14_sumisora":      {"school_urban", false, 0.72},
		"m19_pokecenter":    {"scifi_facility", false, 1.0},
		"m19_snow_town":     {"snow_frost", true, 0.22},
		"m32_scp_facility":  {"scifi_facility", true, 0.22},
		"m32_level_0":       {"moonless", true, 0.22},
	}
	for id, want := range expect {
		got, ok := seen[id]
		if !ok {
			t.Fatalf("dual-branch template %s was never selected across sampled seeds", id)
		}
		if got.BiomeID != want.biome || got.IsIndoor != want.isIndoor || math.Abs(got.WeatherExposure-want.exposure) > 1e-6 || !got.HasExposure {
			t.Fatalf("template %s mismatch: got biome=%s indoor=%v exp=%v has=%v, want %+v",
				id, got.BiomeID, got.IsIndoor, got.WeatherExposure, got.HasExposure, want)
		}
	}

	// Verify WorldSnapshot and MapListEntry propagate template contract fields.
	w := NewSimWorldWithMode(gd, 777, "standard")
	pid := w.AddPlayer("tpl-probe", "探针", 1)
	if pid == 0 {
		t.Fatalf("failed to add probe player")
	}
	w.mu.Lock()
	w.actors[pid].MapID = 19
	w.zoneIndexDirty = true
	w.mu.Unlock()
	snap, _, ok := w.BuildSnapshotFor(1, pid)
	if !ok {
		t.Fatalf("BuildSnapshotFor failed")
	}
	wantMeta := w.zones[19].Meta
	if snap.TemplateID != wantMeta.TemplateID || snap.BiomeID != wantMeta.BiomeID || snap.WeatherExposure == nil || math.Abs(*snap.WeatherExposure-wantMeta.WeatherExposure) > 1e-6 || snap.IsIndoor != wantMeta.IsIndoor {
		t.Fatalf("snapshot missing/mismatched template contract: snap=(%s,%s,%v,%v) want=(%s,%s,%v,%v)",
			snap.TemplateID, snap.BiomeID, snap.WeatherExposure, snap.IsIndoor,
			wantMeta.TemplateID, wantMeta.BiomeID, wantMeta.WeatherExposure, wantMeta.IsIndoor)
	}
	foundMap19 := false
	for _, entry := range snap.Maps {
		if entry.ID == 19 {
			foundMap19 = true
			if entry.TemplateID != wantMeta.TemplateID || entry.BiomeID != wantMeta.BiomeID || entry.Thumbnail == "" {
				t.Fatalf("MapListEntry 19 missing template metadata: %+v", entry)
			}
		}
	}
	if !foundMap19 {
		t.Fatalf("expected map 19 in snapshot.Maps")
	}

	// Verify SplitMapLootForMeta never falls back to Branch 0 when the bound template has no itemSpawns.
	gdClone := *gd
	gdClone.LootPools = config.LootPoolsCatalog{}
	gdClone.MapTemplatesByID = make(map[string]*config.MapTemplate, len(gd.MapTemplatesByID))
	for k, v := range gd.MapTemplatesByID {
		cp := *v
		gdClone.MapTemplatesByID[k] = &cp
	}
	gdClone.MapTemplatesByID["m19_snow_town"].ItemSpawns = nil
	gdClone.MapTemplatesByID["m19_snow_town"].AllowEmptyLoot = true
	chest, ground := SplitMapLootForMeta(&gdClone, seen["m19_snow_town"])
	if len(chest) != 0 || len(ground) != 0 {
		t.Fatalf("m19_snow_town leaked Branch 0 items via fallback: chest=%d ground=%d", len(chest), len(ground))
	}

	// Verify SplitMapLootForMeta supplements sparse chests from randomequip.itemhigh (not typoed "itmhigh").
	gdClone.LootPools = gd.LootPools
	chestSup, _ := SplitMapLootForMeta(&gdClone, seen["m19_snow_town"])
	if len(chestSup) == 0 {
		t.Fatalf("expected SplitMapLootForMeta to supplement sparse chests from randomequip.itemhigh")
	}
}
