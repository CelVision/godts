package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestMapTemplatesIntegrity(t *testing.T) {
	gd, err := LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll(../../data) failed: %v", err)
	}
	if !gd.MapTemplatesLoaded {
		t.Fatalf("expected MapTemplatesLoaded=true")
	}
	if len(gd.MapTemplates) != 42 {
		t.Fatalf("expected 42 independent map templates, got %d", len(gd.MapTemplates))
	}

	dualSlots := map[int]bool{1: true, 2: true, 5: true, 6: true, 14: true, 19: true, 32: true}
	playableCount := 0
	for _, m := range gd.Maps {
		if m.ID == 99 {
			continue
		}
		playableCount++
		for bi, br := range m.Branches {
			if bi > 0 && br.Name == "" {
				t.Fatalf("map %d retains empty placeholder branch %d", m.ID, bi)
			}
		}
		if dualSlots[m.ID] {
			if len(m.TemplatePool) != 2 {
				t.Fatalf("dual-branch map %d expected 2 templatePool entries, got %d", m.ID, len(m.TemplatePool))
			}
			for _, pe := range m.TemplatePool {
				if pe.Weight != 50 {
					t.Fatalf("dual-branch map %d entry %s expected weight 50, got %d", m.ID, pe.TemplateID, pe.Weight)
				}
			}
		} else {
			if len(m.TemplatePool) != 1 || m.TemplatePool[0].Weight != 100 {
				t.Fatalf("single-branch map %d unexpected templatePool: %+v", m.ID, m.TemplatePool)
			}
		}
	}
	if playableCount != 35 {
		t.Fatalf("expected 35 playable slots, got %d", playableCount)
	}

	m07 := gd.MapTemplatesByID["m07_clear_pool"]
	if m07 == nil || m07.SchemaVersion != 2 || len(m07.Buildings) != 3 || len(m07.OutdoorEntities) == 0 || len(m07.Spatial.TerrainZones) != 25 || len(m07.Containers) != 4 {
		t.Fatalf("m07_clear_pool v2 4-quadrant pool layout mismatch: %+v", m07)
	}
	m32b1 := gd.MapTemplatesByID["m32_level_0"]
	if m32b1 == nil || len(m32b1.ItemSpawns) != 1 || m32b1.ItemSpawns[0].Item.TemplateID != "con_hs_439e9c11" {
		t.Fatalf("m32_level_0 original itemSpawn was not preserved: %+v", m32b1)
	}
	m34 := gd.MapTemplatesByID["m34_valhalla"]
	if m34 == nil || !m34.AllowEmptyLoot || len(m34.ItemSpawns) != 0 {
		t.Fatalf("m34_valhalla expected allowEmptyLoot=true and 0 itemSpawns: %+v", m34)
	}

	authoringCount := 0
	for _, tmpl := range gd.MapTemplates {
		if err := ValidateMapTemplate(tmpl); err != nil {
			t.Fatalf("template %s failed validation: %v", tmpl.TemplateID, err)
		}
		if tmpl.BranchID > 0 {
			if !tmpl.NeedsAuthoring {
				t.Fatalf("alternate template %s expected _needsAuthoring=true", tmpl.TemplateID)
			}
			authoringCount++
		}
	}
	if authoringCount != 7 {
		t.Fatalf("expected 7 alternate templates flagged _needsAuthoring, got %d", authoringCount)
	}
}

func TestValidateMapTemplateRejectsInvalidDefinitions(t *testing.T) {
	validBase := func() *MapTemplate {
		return &MapTemplate{
			TemplateID:      "test_tpl",
			SlotID:          0,
			BranchID:        0,
			Name:            "测试图",
			BiomeID:         "moonless",
			WeatherExposure: 0.5,
			AllowEmptyLoot:  true,
			Spatial:         MapSpatial{Width: 90, Height: 90},
		}
	}

	cases := []struct {
		name   string
		mutate func(t *MapTemplate)
	}{
		{"empty_id", func(t *MapTemplate) { t.TemplateID = "" }},
		{"empty_name", func(t *MapTemplate) { t.Name = "   " }},
		{"bad_biome", func(t *MapTemplate) { t.BiomeID = "volcano" }},
		{"exposure_gt_1", func(t *MapTemplate) { t.WeatherExposure = 1.2 }},
		{"exposure_lt_0", func(t *MapTemplate) { t.WeatherExposure = -0.1 }},
		{"bad_spatial_size", func(t *MapTemplate) { t.Spatial.Width = 60 }},
		{"obstacle_zero_w", func(t *MapTemplate) {
			t.Spatial.Obstacles = []RectObstacle{{ID: "o1", Kind: "wall", X: 10, Y: 10, W: 0, H: 4}}
		}},
		{"terrain_outside_bounds", func(t *MapTemplate) {
			t.Spatial.TerrainZones = []RectObstacle{{ID: "pit", W: 2, H: 2, Points: []Vec2{{0, 0}, {3, 0}, {0, 1}}}}
		}},
		{"concave_collider", func(t *MapTemplate) {
			t.Spatial.Obstacles = []RectObstacle{{ID: "wall", W: 2, H: 2, Points: []Vec2{{0, 0}, {2, 0}, {1, 1}, {2, 2}, {0, 2}}}}
		}},
		{"reversed_collider", func(t *MapTemplate) {
			t.Spatial.Obstacles = []RectObstacle{{ID: "wall", W: 2, H: 2, Points: []Vec2{{0, 0}, {0, 2}, {2, 0}}}}
		}},
		{"obstacle_oob", func(t *MapTemplate) {
			t.Spatial.Obstacles = []RectObstacle{{ID: "o1", Kind: "wall", X: 88, Y: 10, W: 5, H: 4}}
		}},
		{"chest_oob", func(t *MapTemplate) {
			t.Spatial.ChestPoints = []Vec2{{X: 95, Y: 10}}
		}},
		{"too_many_npc_positions", func(t *MapTemplate) {
			t.NPCSpawnPoints = map[int][]NPCSpawnPoint{88: {{Name: "SCP-173"}}}
		}},
		{"npc_outside_bounds", func(t *MapTemplate) {
			t.NPCSpawns = map[int]int{88: 1}
			t.NPCSpawnPoints = map[int][]NPCSpawnPoint{88: {{Vec2: Vec2{X: 90, Y: 12}}}}
		}},
		{"device_missing_kind", func(t *MapTemplate) {
			t.Devices = []DeviceAnchor{{ID: "d1", X: 10, Y: 10, W: 2, H: 2}}
		}},
		{"empty_loot_disallowed", func(t *MapTemplate) {
			t.AllowEmptyLoot = false
			t.ItemSpawns = nil
			t.Flags = nil
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := validBase()
			tc.mutate(tmpl)
			if err := ValidateMapTemplate(tmpl); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	// Verify loadMapTemplates rejects a slot referencing a missing templateId.
	tmp := t.TempDir()
	tplDir := filepath.Join(tmp, "map_templates")
	if err := os.MkdirAll(tplDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteJSONFileAtomic(filepath.Join(tplDir, "m00_ok.json"), validBase()); err == nil {
		// Fix filename/templateId match so only slot reference fails.
		tpl := validBase()
		tpl.TemplateID = "m00_ok"
		if err := WriteJSONFileAtomic(filepath.Join(tplDir, "m00_ok.json"), tpl); err != nil {
			t.Fatal(err)
		}
	}
	gd := &GameData{
		MapTemplatesByID: make(map[string]*MapTemplate),
		Maps: []MapDef{
			{ID: 0, Name: "无月之影", TemplatePool: []TemplatePoolEntry{{TemplateID: "m00_missing", Weight: 100}}},
		},
	}
	if err := loadMapTemplates(tmp, gd); err == nil {
		t.Fatalf("expected loadMapTemplates error for missing template reference")
	}
}

func TestNamedNPCSpawnPointsRoundTrip(t *testing.T) {
	gd, err := LoadAll("../../data")
	if err != nil {
		t.Fatal(err)
	}
	tmpl := gd.MapTemplatesByID["m32_scp_facility"]
	dir := t.TempDir()
	if err := SaveMapTemplate(dir, gd, tmpl); err != nil {
		t.Fatal(err)
	}
	var saved MapTemplate
	if err := readJSON(filepath.Join(dir, "map_templates", tmpl.TemplateID+".json"), &saved); err != nil {
		t.Fatal(err)
	}
	points := saved.NPCSpawnPoints[88]
	if len(points) != 4 || !slices.Equal(points, tmpl.NPCSpawnPoints[88]) {
		t.Fatalf("saved SCP points changed: %+v", points)
	}
	points[0].Name = "红暮-自动托管"
	if err := SaveMapTemplate(dir, gd, &saved); err == nil {
		t.Fatal("accepted NPC from different type")
	}
}
