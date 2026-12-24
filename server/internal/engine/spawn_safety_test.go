package engine

import (
	"testing"

	"dts2d/internal/config"
)

func TestSpawnSafetyAcrossAll35Maps(t *testing.T) {
	gd, err := config.LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	w := NewSimWorldWithSeed(gd, 20261224)

	var templates []string
	for _, tmpl := range gd.MapTemplates {
		if tmpl.BranchID == 0 {
			templates = append(templates, tmpl.TemplateID)
		}
	}
	if len(templates) != 35 {
		t.Fatalf("expected 35 b0 templates, got %d", len(templates))
	}

	waterMapSet := map[string]bool{
		"m04_solaris":            true,
		"m07_clear_pool":         true,
		"m08_shiraho_shrine":     true,
		"m10_mesklin":            true,
		"m12_summer_town":        true,
		"m13_trisolaris":         true,
		"m15_moriya_shrine":      true,
		"m29_kazamatsuri_forest": true,
		"m32_scp_facility":       true,
	}
	chestCheckSet := map[string]bool{
		"m00_moonless_shadow": true,
		"m07_clear_pool":      true,
		"m12_summer_town":     true,
		"m32_scp_facility":    true,
	}

	for _, tid := range templates {
		tmpl := gd.MapTemplatesByID[tid]
		z := w.buildReadOnlyInspectZoneLocked(tmpl)
		if z == nil {
			t.Fatalf("failed to build zone for %s", tid)
		}
		tpTrials := 100
		if tid == "m32_scp_facility" {
			tpTrials = 200
		}
		for i := 0; i < tpTrials; i++ {
			x, y := w.findSafeTeleportSpawn(z)
			if JudgeArrivalInHazard(z.Meta.ID, z.Devices, x, y) {
				t.Fatalf("%s TP trial %d landed inside a fixed hazard at (%.2f,%.2f)", tid, i, x, y)
			}
			if circleHitsAnyObstacle(z, x, y, ActorRadius) {
				t.Fatalf("%s TP trial %d landed inside obstacle at (%.2f,%.2f)", tid, i, x, y)
			}
			if pointInNoSpawnTerrain(z, x, y) {
				t.Fatalf("%s TP trial %d landed inside water at (%.2f,%.2f)", tid, i, x, y)
			}
			if JudgePlayerTPForbidden(z.ZoneRegions, x, y) {
				t.Fatalf("%s TP trial %d landed inside forbidden TP zone at (%.2f,%.2f)", tid, i, x, y)
			}
			if tid == "m32_scp_facility" {
				inNW := x < 36.9 && y < 36.9
				inNE := x > 53.1 && y < 36.9
				inSW := x < 36.9 && y > 53.1
				inSE := x > 53.1 && y > 53.1
				if inNW || inNE || inSW || inSE {
					t.Fatalf("m32_scp_facility TP trial %d leaked into locked SCP cell at (%.2f,%.2f)", i, x, y)
				}
			}
		}

		if waterMapSet[tid] {
			for i := 0; i < 80; i++ {
				x, y := w.FindOpenActorSpawn(z)
				if pointInNoSpawnTerrain(z, x, y) {
					t.Fatalf("%s NPC trial %d landed in water at (%.2f,%.2f)", tid, i, x, y)
				}
				if JudgeNpcForbidden(z.ZoneRegions, x, y) {
					t.Fatalf("%s NPC trial %d landed in npc_forbidden at (%.2f,%.2f)", tid, i, x, y)
				}
			}
		}

		if chestCheckSet[tid] {
			for i := 0; i < 40; i++ {
				x, y := w.findSafeSmallChestPos(z)
				if JudgeSmallChestBlockedByZone(z.ZoneRegions, x, y) {
					t.Fatalf("%s chest trial %d landed in blocked zone at (%.2f,%.2f)", tid, i, x, y)
				}
			}
		}

		if tid == "m07_clear_pool" || tid == "m12_summer_town" || tid == "m29_kazamatsuri_forest" || tid == "m32_scp_facility" {
			for i := 0; i < 40; i++ {
				tx, ty := w.findSafeTrapSpawn(z)
				if pointInNoSpawnTerrain(z, tx, ty) || JudgeSpawnBlockedByZone(z.ZoneRegions, tx, ty, true) {
					t.Fatalf("%s trap trial %d landed in forbidden/water zone at (%.2f,%.2f)", tid, i, tx, ty)
				}
				hx, hy := w.findHiddenLootSpawnLocked(z, config.ItemSpec{Name: "test"})
				if pointInNoSpawnTerrain(z, hx, hy) || JudgeSpawnBlockedByZone(z.ZoneRegions, hx, hy, false) {
					t.Fatalf("%s hidden loot trial %d landed in forbidden/water zone at (%.2f,%.2f)", tid, i, hx, hy)
				}
			}
		}
	}
}
