package engine

import (
	"testing"

	"dts2d/internal/config"
)

func TestJudgeZonesPredicates(t *testing.T) {
	regions := []config.ZoneRegion{
		{ID: "tp", Shape: "rect", X: 40, Y: 40, W: 10, H: 10, Tags: []string{"player_tp_safe", "no_trap_spawn", "npc_forbidden"}},
		{ID: "pool", Shape: "circle", CX: 20, CY: 20, R: 6, Tags: []string{"water_deep", "no_loot_spawn", "no_trap_spawn", "npc_forbidden"}},
		{ID: "hall", Shape: "polygon", Points: []config.Vec2{{X: 60, Y: 60}, {X: 80, Y: 60}, {X: 80, Y: 75}, {X: 65, Y: 80}, {X: 60, Y: 70}}, Tags: []string{"indoor_shelter", "full_lit_interior"}},
	}

	if !JudgePlayerSafeTP(regions, 45, 45) {
		t.Error("expected (45,45) to be player_tp_safe")
	}
	if !JudgeNpcForbidden(regions, 45, 45) {
		t.Error("expected (45,45) to be npc_forbidden")
	}
	if !JudgeSpawnBlockedByZone(regions, 45, 45, true) {
		t.Error("expected trap blocked in player_tp_safe/no_trap_spawn")
	}
	if JudgeSpawnBlockedByZone(regions, 45, 45, false) {
		t.Error("expected normal loot allowed in tp zone unless tagged no_loot_spawn")
	}

	if !JudgeSpawnBlockedByZone(regions, 20, 20, false) || !JudgeSpawnBlockedByZone(regions, 20, 20, true) {
		t.Error("expected loot and trap blocked inside circular water_deep")
	}
	if JudgeSpawnBlockedByZone(regions, 28, 20, false) {
		t.Error("expected point outside circle radius to be dry")
	}

	if exp := JudgeZoneWeatherExposure(0.9, regions, 70, 68); exp != 0 {
		t.Errorf("expected indoor_shelter exposure 0, got %v", exp)
	}
	if exp := JudgeZoneWeatherExposure(0.9, regions, 10, 10); exp != 0.9 {
		t.Errorf("expected outdoor exposure 0.9, got %v", exp)
	}
	if !JudgePointHasZoneTag(regions, 70, 68, "full_lit_interior") {
		t.Error("expected polygon interior to carry full_lit_interior")
	}

	// Table-driven coverage for no_player_tp, water overrides, chest blocking, and JudgeHasAnyZoneTag.
	ext := []config.ZoneRegion{
		{ID: "safe_with_override", Shape: "rect", X: 10, Y: 10, W: 10, H: 10, Tags: []string{"player_tp_safe", "no_trap_spawn"}},
		{ID: "cell_lock", Shape: "rect", X: 15, Y: 15, W: 10, H: 10, Tags: []string{"no_player_tp", "indoor_shelter"}},
		{ID: "shallow", Shape: "rect", X: 30, Y: 30, W: 10, H: 10, Tags: []string{"water_wadeable", "no_loot_spawn"}},
	}
	cases := []struct {
		name        string
		px, py      float64
		wantSafeTP  bool
		wantNoTP    bool
		wantNoNPC   bool
		wantNoChest bool
	}{
		{"safe_only", 12, 12, true, false, false, true},
		{"safe_overridden_by_no_player_tp", 17, 17, false, true, false, true},
		{"locked_cell_only", 22, 22, false, true, false, true},
		{"wadeable_water", 35, 35, false, true, true, true},
		{"open_ground", 55, 55, false, false, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := JudgePlayerSafeTP(ext, tc.px, tc.py); got != tc.wantSafeTP {
				t.Errorf("JudgePlayerSafeTP = %v, want %v", got, tc.wantSafeTP)
			}
			if got := JudgePlayerTPForbidden(ext, tc.px, tc.py); got != tc.wantNoTP {
				t.Errorf("JudgePlayerTPForbidden = %v, want %v", got, tc.wantNoTP)
			}
			if got := JudgeNpcForbidden(ext, tc.px, tc.py); got != tc.wantNoNPC {
				t.Errorf("JudgeNpcForbidden = %v, want %v", got, tc.wantNoNPC)
			}
			if got := JudgeSmallChestBlockedByZone(ext, tc.px, tc.py); got != tc.wantNoChest {
				t.Errorf("JudgeSmallChestBlockedByZone = %v, want %v", got, tc.wantNoChest)
			}
		})
	}
	if !JudgeHasAnyZoneTag(ext, "no_player_tp") || JudgeHasAnyZoneTag(ext, "dark_room_roof") {
		t.Error("JudgeHasAnyZoneTag returned unexpected result")
	}
}
