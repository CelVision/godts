package engine

import (
	"testing"

	"dts2d/internal/config"
)

func TestJudgeZoneInspectAudit(t *testing.T) {
	hasCode := func(rep InspectAuditReport, code string) bool {
		for _, is := range rep.Issues {
			if is.Code == code {
				return true
			}
		}
		return false
	}

	t.Run("clean zone counts baked walls and entities", func(t *testing.T) {
		z := &MapZone{
			Obstacles: []config.RectObstacle{
				{ID: "w1", Kind: "wall", Style: "baked_wall", X: 10, Y: 10, W: 8, H: 1.5},
				{ID: "w2", Kind: "wall", Style: "scifi_bulkhead", X: 30, Y: 10, W: 8, H: 1.5},
				{ID: "c1", Kind: "cover", X: 40, Y: 40, W: 2, H: 2},
				{ID: "p1", Kind: "pillar", X: 50, Y: 50, W: 2, H: 2},
				{ID: "t1", Kind: "tree", X: 60, Y: 60, W: 2, H: 2},
			},
			Bushes:  []config.RectObstacle{{ID: "b1", Kind: "bush", X: 20, Y: 20, W: 4, H: 4}},
			Scenery: []config.SceneryProp{{ID: "cn1", Kind: "canopy", X: 22, Y: 22, W: 6, H: 6}},
			Chests:  []*Chest{{ID: 1, PrefabID: "prop.chest_small", Label: "木箱", X: 45, Y: 45}},
			Doors:   []*DoorRuntime{{ID: "d1", PrefabID: "prop.m32.scp_blast_door", X: 38, Y: 10, W: 2, H: 4}},
			Devices: []*DeviceRuntime{{ID: "dv1", PrefabID: "landmark.m32.scp294_main_machine", Label: "SCP-294", X: 70, Y: 70, W: 3, H: 3}},
			Items: map[uint64]*GroundItem{
				10: {ID: 10, Tier: "ground_hidden", X: 55, Y: 55, Item: config.ItemSpec{Name: "浮云"}},
			},
		}
		rep := JudgeZoneInspectAudit(z, nil)
		if rep.Walls != 2 || rep.BakedWalls != 1 || rep.Covers != 1 || rep.Pillars != 1 || rep.Trees != 1 {
			t.Fatalf("unexpected obstacle counts: %+v", rep)
		}
		if rep.Bushes != 1 || rep.Canopies != 1 || rep.Containers != 1 || rep.Doors != 1 || rep.Devices != 1 {
			t.Fatalf("unexpected entity counts: %+v", rep)
		}
		if rep.GroundItems != 1 || rep.HiddenItems != 1 {
			t.Fatalf("unexpected item counts: %+v", rep)
		}
		if len(rep.Issues) != 0 {
			t.Fatalf("expected 0 issues, got %+v", rep.Issues)
		}
	})

	t.Run("detects water, wall overlap, missing prefab, and out of bounds", func(t *testing.T) {
		z := &MapZone{
			Obstacles: []config.RectObstacle{
				{ID: "w_solid", Kind: "wall", X: 10, Y: 10, W: 10, H: 4},
				{ID: "w_oob", Kind: "wall", X: 88, Y: 10, W: 5, H: 2},
			},
			TerrainZones: []config.RectObstacle{
				{ID: "sea", Kind: "water_deep", X: 0, Y: 70, W: 90, H: 20},
				{ID: "pit", Kind: "void", X: 35, Y: 40, W: 12, H: 10},
			},
			Chests: []*Chest{
				{ID: 1, Label: "水里箱", PrefabID: "prop.chest_small", X: 20, Y: 80},
				{ID: 2, Label: "墙里箱", X: 15, Y: 12},
				{ID: 3, Label: "坑里箱", X: 40, Y: 42},
			},
			Devices: []*DeviceRuntime{
				{ID: "dv_wall", Label: "墙里终端", PrefabID: "landmark.m00.supply_terminal", X: 12, Y: 11, W: 2, H: 2},
			},
			Items: map[uint64]*GroundItem{
				1: {ID: 1, X: 30, Y: 75, Item: config.ItemSpec{Name: "湿道具"}},
				2: {ID: 2, X: 42, Y: 42, Item: config.ItemSpec{Name: "坑中道具"}},
			},
		}
		rep := JudgeZoneInspectAudit(z, nil)
		for _, want := range []string{"out_of_bounds", "chest_in_water", "container_in_wall", "missing_prefab", "device_in_wall", "item_in_water", "chest_in_void", "item_in_void"} {
			if !hasCode(rep, want) {
				t.Errorf("expected issue code %q in %+v", want, rep.Issues)
			}
		}
	})
}
