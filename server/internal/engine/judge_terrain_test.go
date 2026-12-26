package engine

import (
	"math"
	"testing"

	"dts2d/internal/config"
)

func TestJudgeTerrainZoneRules(t *testing.T) {
	cases := []struct {
		kind     string
		spdMult  float64
		visMult  float64
		noSpawn  bool
		moveBlk  bool
		shotBlk  bool
		sightBlk bool
	}{
		{"water_wadeable", WaterWadeMoveSpeedMult, WaterWadeVisionMult, true, false, false, false},
		{"water_deep", 1.0, 1.0, true, true, false, false},
		{"void", 1.0, 1.0, true, true, false, false},
		{"grass", 1.0, 1.0, false, true, false, false},
	}
	for _, tc := range cases {
		if got := JudgeTerrainZoneMoveSpeedMult(tc.kind); math.Abs(got-tc.spdMult) > 1e-6 {
			t.Errorf("%s speed=%v want %v", tc.kind, got, tc.spdMult)
		}
		if got := JudgeTerrainZoneVisionMult(tc.kind); math.Abs(got-tc.visMult) > 1e-6 {
			t.Errorf("%s vision=%v want %v", tc.kind, got, tc.visMult)
		}
		if got := JudgeTerrainBlocksSpawn(tc.kind); got != tc.noSpawn {
			t.Errorf("%s noSpawn=%v want %v", tc.kind, got, tc.noSpawn)
		}
	}
}

func TestWaterZoneWadingAndDeepPoolPhysics(t *testing.T) {
	gd, err := config.LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	w := NewSimWorldWithMode(gd, 20261224, "demo")
	pid := w.AddPlayerWithUser(992, "wader", "m", 1)

	w.mu.Lock()
	a := w.actors[pid]
	a.MapID = 0
	a.X, a.Y = 20.0, 20.0
	z := w.zones[0]
	z.Obstacles = nil
	z.TerrainZones = []config.RectObstacle{
		{ID: "brook", Kind: "water_wadeable", Style: "brook", X: 18, Y: 18, W: 8, H: 8},
		{ID: "pool", Kind: "water_deep", Style: "pool", X: 40, Y: 40, W: 8, H: 8},
	}
	z.RebuildStaticCaches()

	if !actorInWater(z, a) {
		w.mu.Unlock()
		t.Fatalf("expected actor at (20,20) inside brook to be in water")
	}
	if spd := actorTerrainSpeedMult(z, a); math.Abs(spd-0.60) > 1e-6 {
		w.mu.Unlock()
		t.Fatalf("expected wading speed mult 0.60, got %v", spd)
	}
	if vis := actorTerrainVisionMult(z, a); math.Abs(vis-0.68) > 1e-6 {
		w.mu.Unlock()
		t.Fatalf("expected wading vision mult 0.68, got %v", vis)
	}
	if !pointInNoSpawnTerrain(z, 20, 20) || !pointInNoSpawnTerrain(z, 44, 44) {
		w.mu.Unlock()
		t.Fatalf("expected both wadeable and deep water to reject spawns")
	}
	if !circleHitsAnyObstacle(z, 44, 44, ActorRadius) {
		w.mu.Unlock()
		t.Fatalf("expected water_deep pool to block movement")
	}
	if segmentBlockedByObstacle(z, 36, 44, 1, 0, 16) || segmentBlockedByVisionWall(z, 36, 44, 52, 44) {
		w.mu.Unlock()
		t.Fatalf("expected water_deep pool to allow bullets and LOS")
	}
	w.mu.Unlock()

	snap, _, _ := w.BuildSnapshotFor(1, pid)
	if !snap.Self.InWater {
		t.Fatalf("expected snapshot self.inWater=true while wading")
	}
	stance := gd.CombatMath.Stances[stanceOrder[a.StanceIdx]]
	wantVision := JudgeVisionRangeM(stance.EnemyVisionM, WeatherVisionMult(w.Match.WeatherID)*WaterWadeVisionMult, w.actorVisionBonusM(a))
	if math.Abs(snap.Self.EnemyVisionM-wantVision) > 1e-6 {
		t.Fatalf("expected wading snapshot vision %.3f, got %.3f", wantVision, snap.Self.EnemyVisionM)
	}
	if len(snap.TerrainZones) != 2 {
		t.Fatalf("expected 2 terrainZones on static snapshot, got %d", len(snap.TerrainZones))
	}
}
