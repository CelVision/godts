package engine

import (
	"math"
	"strings"
	"testing"

	"dts2d/internal/config"
)

func TestWaterTemplatesTerrainZonesAndCanopies(t *testing.T) {
	gd, err := config.LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}

	cases := []struct {
		templateID string
		wantKind   string
		wantZones  int
		wantCanopy int
	}{
		{"m04_solaris", "water_wadeable", 32, 0},
		{"m07_clear_pool", "water_deep", 25, 0},
		{"m08_shiraho_shrine", "water_wadeable", 18, 4},
		{"m10_mesklin", "water_wadeable", 15, 0},
		{"m12_summer_town", "water_wadeable", 8, 8},
		{"m13_trisolaris", "water_wadeable", 1, 0},
		{"m15_moriya_shrine", "water_wadeable", 35, 3},
		{"m29_kazamatsuri_forest", "water_wadeable", 3, 6},
	}

	for _, tc := range cases {
		t.Run(tc.templateID, func(t *testing.T) {
			tmpl := gd.MapTemplatesByID[tc.templateID]
			if tmpl == nil {
				t.Fatalf("missing template %s", tc.templateID)
			}
			if len(tmpl.Spatial.TerrainZones) != tc.wantZones {
				t.Fatalf("expected %d terrainZones, got %d", tc.wantZones, len(tmpl.Spatial.TerrainZones))
			}
			for _, tz := range tmpl.Spatial.TerrainZones {
				if tz.Kind != tc.wantKind {
					t.Fatalf("zone %s expected kind %q, got %q", tz.ID, tc.wantKind, tz.Kind)
				}
				if tz.W <= 0 || tz.H <= 0 || tz.X < 0 || tz.Y < 0 || tz.X+tz.W > MapSize+1e-6 || tz.Y+tz.H > MapSize+1e-6 {
					t.Fatalf("zone %s out of bounds: %+v", tz.ID, tz)
				}
			}
			canopyCount := 0
			for _, sc := range tmpl.Spatial.Scenery {
				if sc.Kind == "canopy" {
					canopyCount++
				}
			}
			if gd.Prefabs != nil {
				for _, oe := range tmpl.OutdoorEntities {
					if atom := gd.Prefabs.Atoms[oe.AtomID]; atom != nil && atom.Category == "tree" && atom.Visual.Layer == "L4" {
						canopyCount++
					}
				}
			}
			if tc.wantCanopy == 0 {
				if canopyCount != 0 {
					t.Fatalf("expected 0 canopy entries, got %d", canopyCount)
				}
			} else if canopyCount < tc.wantCanopy {
				t.Fatalf("expected >= %d canopy entries, got %d", tc.wantCanopy, canopyCount)
			}
		})
	}
}

func TestFlagshipTemplatesLiveWorldContracts(t *testing.T) {
	gd, err := config.LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}

	// Find a standard-mode seed that selects m32_scp_facility on slot 32.
	var w *SimWorld
	for seed := int64(1); seed < 200; seed++ {
		cand := NewSimWorldWithMode(gd, seed, "standard")
		if cand.zones[32] != nil && cand.zones[32].Meta.TemplateID == "m32_scp_facility" {
			w = cand
			break
		}
	}
	if w == nil {
		t.Fatalf("failed to find seed loading m32_scp_facility on slot 32")
	}

	// 1) m32_scp_facility: weather-sealed, 4 closed containment doors, breach button opens all 4,
	//    SCP-294 vending host present, acid pit is water_deep, SW coffin is low cover, chests stay inside cells.
	z32 := w.zones[32]
	if !z32.Meta.IsIndoor || z32.Meta.WeatherExposure != 0.0 {
		t.Fatalf("m32_scp_facility expected indoor with weatherExposure=0.0, got indoor=%v exp=%v",
			z32.Meta.IsIndoor, z32.Meta.WeatherExposure)
	}
	if len(z32.Doors) != 4 {
		t.Fatalf("m32_scp_facility expected 4 blast doors, got %d", len(z32.Doors))
	}
	for _, dr := range z32.Doors {
		if dr.DeviceKind != "door_blast" || dr.GroupTag != "m32_containment" || dr.Open {
			t.Fatalf("m32 door %s unexpected state: %+v", dr.ID, dr)
		}
	}
	hasBtn, has294 := false, false
	for _, dev := range z32.Devices {
		if dev.ID == "m32_breach_button" && dev.DeviceKind == "landmark_button" {
			hasBtn = true
		}
		if dev.ID == "m32_scp294_host" && dev.DeviceKind == "landmark_vending" {
			has294 = true
		}
	}
	if !hasBtn || !has294 {
		t.Fatalf("m32_scp_facility expected breach button (%v) and SCP-294 host (%v)", hasBtn, has294)
	}
	foundAcidPit := false
	for _, tz := range z32.TerrainZones {
		if tz.ID == "m32_acid_pit" && tz.Kind == "water_deep" {
			foundAcidPit = true
		}
	}
	if !foundAcidPit {
		t.Fatalf("m32_scp_facility missing NW water_deep m32_acid_pit")
	}
	foundCoffin := false
	for _, ob := range z32.Obstacles {
		if ob.ID == "m32_sw_coffin" {
			foundCoffin = true
			if !JudgeObstacleBlocksMove(ob) || JudgeObstacleBlocksBullets(ob) || JudgeObstacleBlocksVision(ob) {
				t.Fatalf("m32_sw_coffin expected low cover blocking move only, got kind=%q", ob.Kind)
			}
		}
	}
	if !foundCoffin {
		t.Fatalf("m32_scp_facility missing m32_sw_coffin")
	}
	for _, cp := range z32.ChestAnchors {
		inCorridorX := cp.X >= 36.9 && cp.X <= 53.1
		inCorridorY := cp.Y >= 36.9 && cp.Y <= 53.1
		if inCorridorX || inCorridorY {
			t.Fatalf("m32_scp_facility chestPoint %+v leaked into central corridor/control zone", cp)
		}
	}

	pid := w.AddPlayerWithUser(992, "scp_tester", "m", 1)
	w.mu.Lock()
	a := w.actors[pid]
	a.MapID = 32
	a.X, a.Y = 45.0, 41.0
	w.zoneIndexDirty = true
	w.mu.Unlock()

	w.UseDevice(pid, "m32_breach_button")
	w.mu.Lock()
	for _, dr := range z32.Doors {
		if !dr.Open {
			w.mu.Unlock()
			t.Fatalf("expected breach button to open door %s", dr.ID)
		}
	}
	btnTriggered := false
	for _, dev := range z32.Devices {
		if dev.ID == "m32_breach_button" && dev.State == "triggered" {
			btnTriggered = true
		}
	}
	w.mu.Unlock()
	if !btnTriggered {
		t.Fatalf("expected m32_breach_button state=triggered")
	}

	// 2) m31_wadamachi_lab: thick 3.0m outer walls & unobstructed straight N<->S hall corridor.
	z31 := w.zones[31]
	if z31 == nil || z31.Meta.TemplateID != "m31_wadamachi_lab" {
		t.Fatalf("expected slot 31 to load m31_wadamachi_lab, got %v", z31)
	}
	// Check the six authored 3 m wall runs and the physical cross-section
	// through the center of each. One source pixel spans about 6.2 cm.
	thickWalls := 0
	for _, bp := range gd.MapTemplatesByID[z31.Meta.TemplateID].Buildings {
		ex, err := config.ExpandBuilding(gd.Prefabs, bp.ID, bp.BuildingID, bp.X, bp.Y, bp.RotDeg)
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range ex.VisualParts {
			if v.H != 3 || gd.Prefabs.Atoms[v.AtomID].Category != "wall" {
				continue
			}
			sn, cs := math.Sincos(v.RotDeg * math.Pi / 180)
			// The texture may offset the centerline. Measure the contiguous
			// blocked run on either side, with two pixels of edge tolerance.
			thickness := 0.0
			for _, sign := range []float64{-1, 1} {
				for step := 0; step < 200; step++ {
					d := sign * (float64(step) + .5) * .01
					covered := false
					for _, ob := range z31.Obstacles {
						base, _, _ := strings.Cut(ob.ID, "#")
						if base == v.PathID && ob.Kind == "wall" && obstacleContains(v.X-sn*d, v.Y+cs*d, ob) {
							covered = true
							break
						}
					}
					if !covered {
						break
					}
					thickness += .01
				}
			}
			if math.Abs(thickness-3) > .125 {
				t.Fatalf("m31 %s physical thickness %.2f m", v.PathID, thickness)
			}
			thickWalls++
		}
	}
	if thickWalls < 6 {
		t.Fatalf("m31_wadamachi_lab expected >=6 thick 3.0m outer wall segments, got %d", thickWalls)
	}
	if segmentBlockedByMoveObstacle(z31, 45.0, 1.0, 0.0, 1.0, 88.0) {
		t.Fatalf("m31_wadamachi_lab straight N<->S walkway at x=45.0 is blocked")
	}

	// 3) m34_valhalla: zero walls, zero chestPoints, zero chests, central shrine, 8 pillars, 8 low braziers, 4 veils.
	z34 := w.zones[34]
	if z34 == nil || z34.Meta.TemplateID != "m34_valhalla" {
		t.Fatalf("expected slot 34 to load m34_valhalla, got %v", z34)
	}
	if len(z34.ChestAnchors) != 0 || len(z34.Chests) != 0 {
		t.Fatalf("m34_valhalla expected 0 chest anchors/chests, got anchors=%d chests=%d",
			len(z34.ChestAnchors), len(z34.Chests))
	}
	walls, pillars, braziers := 0, 0, 0
	seen := map[string]string{}
	for _, ob := range z34.Obstacles {
		base, _, _ := strings.Cut(ob.ID, "#")
		if kind, ok := seen[base]; ok {
			if kind != ob.Kind {
				t.Fatalf("inconsistent collider kind for %s", base)
			}
			continue
		}
		seen[base] = ob.Kind
		switch ob.Kind {
		case "wall":
			walls++
		case "pillar":
			pillars++
		case "cover":
			braziers++
		}
	}
	if walls != 0 || pillars != 8 || braziers != 8 {
		t.Fatalf("m34_valhalla expected walls=0 pillars=8 braziers=8, got walls=%d pillars=%d braziers=%d",
			walls, pillars, braziers)
	}
	if len(z34.Bushes) != 4 {
		t.Fatalf("m34_valhalla expected 4 astral veil bushes, got %d", len(z34.Bushes))
	}
	if len(z34.Devices) != 1 || z34.Devices[0].ID != "m34_central_shrine" {
		t.Fatalf("m34_valhalla expected single m34_central_shrine device, got %+v", z34.Devices)
	}
}

func TestAll35TemplatesRolloutInvariants(t *testing.T) {
	gd, err := config.LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	b0Count := 0
	for _, tmpl := range gd.MapTemplates {
		if tmpl.BranchID != 0 {
			continue
		}
		b0Count++
		if tmpl.SlotID == 34 {
			if len(tmpl.Containers) != 0 {
				t.Fatalf("m34_valhalla must have 0 containers, got %d", len(tmpl.Containers))
			}
			continue
		}
		if len(tmpl.Containers) == 0 {
			t.Fatalf("template %s expected authored containers[]", tmpl.TemplateID)
		}
		for _, c := range tmpl.Containers {
			if gd.ContainersByID[c.ContainerID] == nil {
				t.Fatalf("template %s references unknown containerId %q", tmpl.TemplateID, c.ContainerID)
			}
		}
		for _, d := range tmpl.Devices {
			if gd.DevicesByID[d.DeviceKind] == nil {
				t.Fatalf("template %s references unknown deviceKind %q", tmpl.TemplateID, d.DeviceKind)
			}
		}
	}
	if b0Count != 35 {
		t.Fatalf("expected 35 b0 templates, got %d", b0Count)
	}

	// Verify m14 south twin side stairs are open and walkable north<->south (dual-branch slot 14 is 50/50).
	var w *SimWorld
	for seed := int64(1); seed < 200; seed++ {
		cand := NewSimWorldWithMode(gd, seed, "standard")
		if cand.zones[14] != nil && cand.zones[14].Meta.TemplateID == "m14_hikarizaka" {
			w = cand
			break
		}
	}
	if w == nil {
		t.Fatalf("failed to find seed loading m14_hikarizaka on slot 14")
	}
	z14 := w.zones[14]
	if segmentBlockedByMoveObstacle(z14, 34.7, 50.0, 0.0, 1.0, 26.0) {
		t.Fatalf("m14 west side stair (x=34.7) is blocked")
	}
	if segmentBlockedByMoveObstacle(z14, 55.2, 50.0, 0.0, 1.0, 26.0) {
		t.Fatalf("m14 east side stair (x=55.2) is blocked")
	}
	// Verify m07 containers strictly stay outside water_deep pools.
	z07 := w.zones[7]
	if z07 == nil {
		t.Fatalf("expected slot 7 in standard mode")
	}
	for _, ch := range z07.Chests {
		if tz, ok := terrainZoneAt(z07, ch.X, ch.Y); ok && tz.Kind == "water_deep" {
			t.Fatalf("m07 chest %s spawned inside water_deep %s at (%.1f, %.1f)", ch.InstanceID, tz.ID, ch.X, ch.Y)
		}
	}
}

func TestNoLootChestOrTrapInWater(t *testing.T) {
	gd, err := config.LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	w := NewSimWorldWithMode(gd, 20261223, "standard")
	waterSlots := []int{4, 7, 8, 10, 12, 13, 15, 29}
	for _, mid := range waterSlots {
		z := w.zones[mid]
		if z == nil || len(z.TerrainZones) == 0 {
			continue
		}
		for _, gi := range z.Items {
			if gi != nil && pointInNoSpawnTerrain(z, gi.X, gi.Y) {
				t.Fatalf("map %d (%s) ground item %s spawned inside water at (%.2f, %.2f)",
					mid, z.Meta.TemplateID, gi.Item.Name, gi.X, gi.Y)
			}
		}
		for _, ch := range z.Chests {
			if ch != nil && pointInNoSpawnTerrain(z, ch.X, ch.Y) {
				t.Fatalf("map %d (%s) chest %s spawned inside water at (%.2f, %.2f)",
					mid, z.Meta.TemplateID, ch.InstanceID, ch.X, ch.Y)
			}
		}
		for _, tr := range z.Traps {
			if tr != nil && pointInNoSpawnTerrain(z, tr.X, tr.Y) {
				t.Fatalf("map %d (%s) trap %d spawned inside water at (%.2f, %.2f)",
					mid, z.Meta.TemplateID, tr.ID, tr.X, tr.Y)
			}
		}
	}
}
