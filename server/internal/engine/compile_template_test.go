package engine

import (
	"testing"

	"dts2d/internal/config"
)

func TestCompileTemplateV2FourLevelExpandsWithoutDoorDuplication(t *testing.T) {
	atoms := map[string]*config.AtomDef{
		"wall.t.straight": {
			AtomID:   "wall.t.straight",
			Name:     "墙",
			Category: "wall",
			WorldW:   2.4,
			WorldH:   0.8,
			Visual:   config.AtomVisualSpec{Asset: "/assets/walls/w.png", Layer: "L2", PxPerM: 64},
			Physics:  config.AtomPhysicsSpec{Shape: "rect", HeightClass: "high", BlocksMove: true, BlocksBullets: true, BlocksBlast: true, W: 2.4, H: 0.8},
			Lighting: config.AtomLightingSpec{BlocksVision: true, CastsShadow: true},
		},
		"device.t.gate": {
			AtomID:   "device.t.gate",
			Name:     "门",
			Category: "door",
			WorldW:   2.4,
			WorldH:   0.8,
			Visual:   config.AtomVisualSpec{Asset: "/assets/devices/d.png", Layer: "L2", PxPerM: 64},
			Physics:  config.AtomPhysicsSpec{Shape: "rect", HeightClass: "high", BlocksMove: true, W: 2.4, H: 0.8},
			Lighting: config.AtomLightingSpec{BlocksVision: true, CastsShadow: true},
		},
		"prop.t.bush": {
			AtomID:   "prop.t.bush",
			Name:     "草丛",
			Category: "tree",
			WorldW:   3.0,
			WorldH:   3.0,
			Visual:   config.AtomVisualSpec{Asset: "/assets/props/b.png", Layer: "L2", PxPerM: 64},
			Physics:  config.AtomPhysicsSpec{Shape: "none"},
		},
		"prop.t.cover": {
			AtomID:   "prop.t.cover",
			Name:     "矮掩体",
			Category: "cover",
			WorldW:   3.2,
			WorldH:   1.2,
			Visual:   config.AtomVisualSpec{Asset: "/assets/props/c.png", Layer: "L2", PxPerM: 64},
			Physics:  config.AtomPhysicsSpec{Shape: "rect", HeightClass: "low", BlocksMove: true, W: 3.2, H: 1.2},
		},
	}
	rooms := map[string]*config.RoomDef{
		"room.t.box": {
			RoomID: "room.t.box",
			Name:   "测试室",
			GridW:  6.0,
			GridH:  4.0,
			Parts: []config.RoomPartPlacement{
				{ID: "w_n", AtomID: "wall.t.straight", X: 3.0, Y: 0.4, RotDeg: 0},
				{ID: "d_s", AtomID: "device.t.gate", X: 3.0, Y: 3.6, RotDeg: 0},
			},
			InteriorZone: &config.ZoneRegion{
				ID:    "inside",
				Shape: "rect",
				X:     0.8,
				Y:     0.8,
				W:     4.4,
				H:     2.4,
				Tags:  []string{"indoor_shelter"},
			},
		},
	}
	buildings := map[string]*config.BuildingDef{
		"bld.t.box": {
			BuildingID: "bld.t.box",
			Name:       "测试楼",
			WorldW:     6.0,
			WorldH:     4.0,
			Rooms:      []config.BuildingRoomPlacement{{ID: "main", RoomID: "room.t.box", X: 0, Y: 0, RotDeg: 0}},
		},
	}
	gd := &config.GameData{
		Prefabs: &config.PrefabCatalog{Atoms: atoms, Rooms: rooms, Buildings: buildings},
	}
	tmpl := &config.MapTemplate{
		TemplateID: "t_four_level",
		Buildings:  []config.BuildingPlacement{{ID: "b1", BuildingID: "bld.t.box", X: 20, Y: 10, RotDeg: 0}},
		OutdoorEntities: []config.OutdoorEntityPlacement{
			{ID: "bush1", AtomID: "prop.t.bush", X: 40, Y: 40},
			{ID: "cov1", AtomID: "prop.t.cover", X: 50, Y: 50},
		},
		ZoneRegions: []config.ZoneRegion{
			{ID: "safe", Shape: "circle", CX: 45, CY: 45, R: 8, Tags: []string{"player_tp_safe"}},
		},
	}
	z := &MapZone{}
	compileTemplateV2IntoZone(gd, z, tmpl)

	if len(z.Doors) != 1 || z.Doors[0].ID != "b1/main/d_s" {
		t.Fatalf("expected 1 door b1/main/d_s, got %+v", z.Doors)
	}
	// Static obstacles = 1 wall + 1 outdoor cover (door must NOT be duplicated as static wall!).
	if len(z.Obstacles) != 2 {
		t.Fatalf("expected 2 obstacles (wall + cover, no door dup), got %+v", z.Obstacles)
	}
	if len(z.Bushes) != 1 || z.Bushes[0].ID != "bush1" {
		t.Fatalf("expected 1 bush, got %+v", z.Bushes)
	}
	if len(z.ZoneRegions) != 2 {
		t.Fatalf("expected 2 zone regions (map safe + inherited room inside), got %+v", z.ZoneRegions)
	}
}

func TestRealM00FourLevelInspectZeroErrors(t *testing.T) {
	gd, err := config.LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	w := NewSimWorld(gd)
	snap, audit, _, _, ok := w.BuildFullZoneInspectSnapshot("m00_moonless_shadow")
	if !ok {
		t.Fatalf("m00_moonless_shadow snapshot not found")
	}
	errCount, warnCount := 0, 0
	for _, iss := range audit.Issues {
		if iss.Severity == "error" {
			errCount++
		} else if iss.Severity == "warn" {
			warnCount++
		}
	}
	t.Logf("m00 inspect: obs=%d bushes=%d doors=%d chests=%d devices=%d errors=%d warns=%d issues=%+v",
		len(snap.Obstacles), len(snap.Bushes), len(snap.Doors), len(snap.Chests), len(snap.Devices), errCount, warnCount, audit.Issues)
	if errCount != 0 {
		t.Fatalf("expected 0 inspect audit errors on m00, got %d: %+v", errCount, audit.Issues)
	}
	if len(snap.Doors) != 1 || snap.Doors[0].ID != "bld_north_sanctum/main/door_s" {
		t.Fatalf("expected single door bld_north_sanctum/main/door_s, got %+v", snap.Doors)
	}
	if len(snap.Bushes) != 6 {
		t.Fatalf("expected 6 outdoor bushes, got %d", len(snap.Bushes))
	}
}

func TestRealM00ToM34FourLevelInspectZeroErrors(t *testing.T) {
	gd, err := config.LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	w := NewSimWorld(gd)
	targets := []string{
		"m00_moonless_shadow",
		"m01_terminus",
		"m02_rf_school",
		"m03_snow_town",
		"m04_solaris",
		"m05_command",
		"m06_dream_manor",
		"m07_clear_pool",
		"m08_shiraho_shrine",
		"m09_graveyard",
		"m10_mesklin",
		"m11_anti_angel_hq",
		"m12_summer_town",
		"m13_trisolaris",
		"m14_hikarizaka",
		"m15_moriya_shrine",
		"m16_viridian_forest",
		"m17_tokiwadai",
		"m18_autumn_town",
		"m19_pokecenter",
		"m20_spring_town",
		"m21_st_gradius",
		"m22_origin_tree",
		"m23_fantasy_world",
		"m24_eternal_world",
		"m25_fairy_station",
		"m26_keyblade_graveyard",
		"m27_hanabishi_mall",
		"m28_fargo_base",
		"m29_kazamatsuri_forest",
		"m30_angel_hangar",
		"m31_wadamachi_lab",
		"m32_scp_facility",
		"m33_daisy_hill",
		"m34_valhalla",
	}
	for _, tid := range targets {
		snap, audit, _, _, ok := w.BuildFullZoneInspectSnapshot(tid)
		if !ok {
			t.Fatalf("%s snapshot not found", tid)
		}
		errCount, warnCount := 0, 0
		for _, iss := range audit.Issues {
			if iss.Severity == "error" {
				errCount++
			} else if iss.Severity == "warn" {
				warnCount++
			}
		}
		t.Logf("%s: obs=%d bushes=%d doors=%d chests=%d devices=%d tz=%d errors=%d warns=%d issues=%+v",
			tid, len(snap.Obstacles), len(snap.Bushes), len(snap.Doors), len(snap.Chests), len(snap.Devices), len(snap.TerrainZones), errCount, warnCount, audit.Issues)
		if errCount != 0 {
			t.Errorf("%s expected 0 errors, got %d: %+v", tid, errCount, audit.Issues)
		}
	}
}
