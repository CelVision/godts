package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"dts2d/internal/config"
	"dts2d/internal/engine"
)

type templateSpec struct {
	TemplateID      string
	BiomeID         string
	IsIndoor        bool
	WeatherExposure float64
	HasBiome        bool
	HasExposure     bool
}

var canonicalTemplateIDs = map[string]templateSpec{
	"0:0":  {TemplateID: "m00_moonless_shadow"},
	"1:0":  {TemplateID: "m01_terminus", BiomeID: "moonless", IsIndoor: true, WeatherExposure: 0.22, HasBiome: true, HasExposure: true},
	"1:1":  {TemplateID: "m01_trantor", BiomeID: "scifi_facility", IsIndoor: false, WeatherExposure: 1.0, HasBiome: true, HasExposure: true},
	"2:0":  {TemplateID: "m02_rf_school"},
	"2:1":  {TemplateID: "m02_empty_school", BiomeID: "school_urban", IsIndoor: false, WeatherExposure: 0.72, HasBiome: true, HasExposure: true},
	"3:0":  {TemplateID: "m03_snow_town"},
	"4:0":  {TemplateID: "m04_solaris"},
	"5:0":  {TemplateID: "m05_command"},
	"5:1":  {TemplateID: "m05_ruined_river", BiomeID: "wasteland_grave", IsIndoor: false, WeatherExposure: 1.0, HasBiome: true, HasExposure: true},
	"6:0":  {TemplateID: "m06_dream_manor"},
	"6:1":  {TemplateID: "m06_scarlet_manor", BiomeID: "shrine_eastern", IsIndoor: true, WeatherExposure: 0.22, HasBiome: true, HasExposure: true},
	"7:0":  {TemplateID: "m07_clear_pool"},
	"8:0":  {TemplateID: "m08_shiraho_shrine"},
	"9:0":  {TemplateID: "m09_graveyard"},
	"10:0": {TemplateID: "m10_mesklin"},
	"11:0": {TemplateID: "m11_anti_angel_hq"},
	"12:0": {TemplateID: "m12_summer_town"},
	"13:0": {TemplateID: "m13_trisolaris"},
	"14:0": {TemplateID: "m14_hikarizaka"},
	"14:1": {TemplateID: "m14_sumisora", BiomeID: "school_urban", IsIndoor: false, WeatherExposure: 0.72, HasBiome: true, HasExposure: true},
	"15:0": {TemplateID: "m15_moriya_shrine"},
	"16:0": {TemplateID: "m16_viridian_forest"},
	"17:0": {TemplateID: "m17_tokiwadai"},
	"18:0": {TemplateID: "m18_autumn_town"},
	"19:0": {TemplateID: "m19_pokecenter", BiomeID: "scifi_facility", IsIndoor: false, WeatherExposure: 1.0, HasBiome: true, HasExposure: true},
	"19:1": {TemplateID: "m19_snow_town", BiomeID: "snow_frost", IsIndoor: true, WeatherExposure: 0.22, HasBiome: true, HasExposure: true},
	"20:0": {TemplateID: "m20_spring_town"},
	"21:0": {TemplateID: "m21_st_gradius"},
	"22:0": {TemplateID: "m22_origin_tree"},
	"23:0": {TemplateID: "m23_fantasy_world"},
	"24:0": {TemplateID: "m24_eternal_world"},
	"25:0": {TemplateID: "m25_fairy_station"},
	"26:0": {TemplateID: "m26_keyblade_graveyard"},
	"27:0": {TemplateID: "m27_hanabishi_mall"},
	"28:0": {TemplateID: "m28_fargo_base"},
	"29:0": {TemplateID: "m29_kazamatsuri_forest"},
	"30:0": {TemplateID: "m30_angel_hangar"},
	"31:0": {TemplateID: "m31_wadamachi_lab"},
	"32:0": {TemplateID: "m32_scp_facility"},
	"32:1": {TemplateID: "m32_level_0", BiomeID: "moonless", IsIndoor: true, WeatherExposure: 0.22, HasBiome: true, HasExposure: true},
	"33:0": {TemplateID: "m33_daisy_hill"},
	"34:0": {TemplateID: "m34_valhalla"},
}

// Matches historical client/src/game/renderer/weatherProfiles.ts exposure defaults so single-branch maps stay visually identical.
var legacyIndoorExposure = map[int]bool{
	5: true, 6: true, 11: true, 19: true, 27: true, 28: true, 30: true, 31: true, 32: true, 34: true,
}

var legacySemiIndoorExposure = map[int]bool{
	2: true, 14: true, 17: true, 21: true,
}

func defaultExposureForMap(mapID int) (float64, bool) {
	if legacyIndoorExposure[mapID] {
		return 0.22, true
	}
	if legacySemiIndoorExposure[mapID] {
		return 0.72, false
	}
	return 1.0, false
}

func exportMapTemplates(dataDir string) error {
	gd, err := config.LoadAll(dataDir)
	if err != nil {
		return fmt.Errorf("load existing data %s: %w", dataDir, err)
	}
	outDir := filepath.Join(dataDir, "map_templates")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", outDir, err)
	}

	locImgDir := filepath.Join(dataDir, "..", "..", "client", "public", "img", "location")
	resolveThumb := func(bg string, mapID int) string {
		if bg != "" {
			if _, err := os.Stat(filepath.Join(locImgDir, bg+".jpg")); err == nil {
				return "location/" + bg + ".jpg"
			}
		}
		if _, err := os.Stat(filepath.Join(locImgDir, fmt.Sprintf("%d.jpg", mapID))); err == nil {
			return fmt.Sprintf("location/%d.jpg", mapID)
		}
		return ""
	}

	exported := 0
	strippedPlaceholders := 0
	for i := range gd.Maps {
		m := &gd.Maps[i]
		if m.ID == 99 {
			continue
		}
		if len(m.Branches) == 0 {
			return fmt.Errorf("map %d has no branches", m.ID)
		}
		b0 := m.Branches[0]
		keptBranches := make([]config.MapBranch, 0, len(m.Branches))
		var namedBranches []int
		for bi, br := range m.Branches {
			if bi > 0 && br.Name == "" {
				strippedPlaceholders++
				continue
			}
			keptBranches = append(keptBranches, br)
			namedBranches = append(namedBranches, bi)
		}
		if len(namedBranches) != 1 && len(namedBranches) != 2 {
			return fmt.Errorf("map %d expected 1 or 2 named branches, got %d", m.ID, len(namedBranches))
		}

		pool := make([]config.TemplatePoolEntry, 0, len(namedBranches))
		weight := 100
		if len(namedBranches) == 2 {
			weight = 50
		}

		for _, bi := range namedBranches {
			br := m.Branches[bi]
			key := fmt.Sprintf("%d:%d", m.ID, bi)
			spec, ok := canonicalTemplateIDs[key]
			if !ok {
				return fmt.Errorf("missing canonical templateId mapping for %s (%s)", key, br.Name)
			}

			biome := engine.BiomeForMapID(m.ID)
			if spec.HasBiome {
				biome = spec.BiomeID
			}
			exposure, isIndoor := defaultExposureForMap(m.ID)
			if spec.HasExposure {
				exposure = spec.WeatherExposure
				isIndoor = spec.IsIndoor
			}

			sp := br.Spatial
			hasCustomSpatial := len(sp.Obstacles) > 0 || len(sp.Scenery) > 0 || len(sp.Bushes) > 0
			if !hasCustomSpatial {
				meta := engine.ActiveMapMeta{
					ID:        m.ID,
					Name:      br.Name,
					Tag:       br.Tag,
					BranchIdx: bi,
					BiomeID:   biome,
				}
				built := engine.BuildDefaultMapSpatialForBiome(meta, biome)
				built.Landmarks = sp.Landmarks
				if len(sp.ChestPoints) > 0 {
					built.ChestPoints = sp.ChestPoints
				}
				sp = built
			}
			if sp.Width <= 0 {
				sp.Width = 90
			}
			if sp.Height <= 0 {
				sp.Height = 90
			}

			items := append([]config.MapItemSpawn(nil), br.ItemSpawns...)
			needsAuthoring := bi > 0
			if len(items) == 0 && bi > 0 {
				items = append([]config.MapItemSpawn(nil), b0.ItemSpawns...)
				needsAuthoring = true
			}

			npcSpawns := make(map[int]int, len(br.NPCSpawns))
			for k, v := range br.NPCSpawns {
				npcSpawns[k] = v
			}
			if len(npcSpawns) == 0 {
				npcSpawns = nil
			}

			tag := br.Tag
			if tag == "" {
				tag = m.Tag
			}
			allowEmpty := m.ID == 34 || hasFlag(br.Flags, "norandom_drop")

			tmpl := &config.MapTemplate{
				TemplateID:      spec.TemplateID,
				SlotID:          m.ID,
				BranchID:        bi,
				Name:            br.Name,
				Description:     br.Description,
				Tag:             tag,
				BG:              br.BG,
				Thumbnail:       resolveThumb(br.BG, m.ID),
				BiomeID:         biome,
				IsIndoor:        isIndoor,
				WeatherExposure: exposure,
				AllowEmptyLoot:  allowEmpty,
				NeedsAuthoring:  needsAuthoring,
				Flags:           append([]string(nil), br.Flags...),
				Events:          append([]string(nil), br.Events...),
				Spatial:         sp,
				ItemSpawns:      items,
				NPCSpawns:       npcSpawns,
				NPCSpawnPoints:  br.NPCSpawnPoints,
			}
			if err := config.SaveMapTemplate(dataDir, gd, tmpl); err != nil {
				return fmt.Errorf("save map template %s: %w", spec.TemplateID, err)
			}
			pool = append(pool, config.TemplatePoolEntry{
				TemplateID: spec.TemplateID,
				Weight:     weight,
			})
			exported++
			log.Printf("exported %s (slot=%02d br=%d biome=%s in=%v exp=%.2f obs=%d sc=%d bu=%d items=%d needsAuthoring=%v)",
				tmpl.TemplateID, tmpl.SlotID, tmpl.BranchID, tmpl.BiomeID, tmpl.IsIndoor, tmpl.WeatherExposure,
				len(tmpl.Spatial.Obstacles), len(tmpl.Spatial.Scenery), len(tmpl.Spatial.Bushes),
				len(tmpl.ItemSpawns), tmpl.NeedsAuthoring)
		}

		m.Branches = keptBranches
		m.TemplatePool = pool
		if err := config.SaveMapDef(dataDir, gd, m); err != nil {
			return fmt.Errorf("update map slot %02d: %w", m.ID, err)
		}
	}

	log.Printf("export complete: %d independent map templates written, %d empty placeholder branch(es) stripped", exported, strippedPlaceholders)
	if _, err := config.LoadAll(dataDir); err != nil {
		return fmt.Errorf("post-export LoadAll verification failed: %w", err)
	}
	return nil
}

func hasFlag(flags []string, target string) bool {
	for _, f := range flags {
		if f == target {
			return true
		}
	}
	return false
}
