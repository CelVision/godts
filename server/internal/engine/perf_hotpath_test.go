package engine

import (
	"math"
	"testing"

	"dts2d/internal/config"
)

func TestSnapshotDeltaOmissionAndRefresh(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 20261215, "quick")

	p1 := w.AddPlayer("delta_viewer", "f_0.gif", 2)
	sub := &Subscriber{ActorID: p1}
	subs := []*Subscriber{sub}

	// Frame 1: Initial snapshot must emit both static geometry and map list.
	batch1 := w.BuildSnapshotsForSubscribers(1, subs)
	if len(batch1) != 1 {
		t.Fatalf("expected 1 snapshot, got %d", len(batch1))
	}
	s1 := batch1[0].Snap
	if !s1.StaticIncluded || !s1.MapsIncluded {
		t.Fatalf("expected StaticIncluded=true and MapsIncluded=true on frame 1, got static=%v maps=%v", s1.StaticIncluded, s1.MapsIncluded)
	}
	if len(s1.Maps) == 0 {
		t.Fatalf("expected non-empty initial maps list")
	}

	// Frame 2: Unchanged map and world state should omit static terrain and maps list.
	batch2 := w.BuildSnapshotsForSubscribers(2, subs)
	s2 := batch2[0].Snap
	if s2.StaticIncluded || s2.MapsIncluded {
		t.Fatalf("expected StaticIncluded=false and MapsIncluded=false on unchanged frame 2, got static=%v maps=%v", s2.StaticIncluded, s2.MapsIncluded)
	}
	if len(s2.Obstacles) != 0 || len(s2.Bushes) != 0 || len(s2.Scenery) != 0 || len(s2.Maps) != 0 {
		t.Fatalf("expected omitted slices on unchanged frame 2")
	}

	// Change zone geometry on current map -> next frame must refresh StaticIncluded.
	w.mu.Lock()
	curMapID := w.actors[p1].MapID
	z := w.zones[curMapID]
	z.Obstacles = append(z.Obstacles, config.RectObstacle{ID: "extra_wall", Kind: "wall", Style: "urban_wall", X: 10, Y: 10, W: 2, H: 2})
	z.RebuildStaticCaches()
	w.mu.Unlock()

	batch3 := w.BuildSnapshotsForSubscribers(3, subs)
	s3 := batch3[0].Snap
	if !s3.StaticIncluded || len(s3.Obstacles) != len(z.Obstacles) {
		t.Fatalf("expected StaticIncluded=true after zone obstacle change, got static=%v obs=%d", s3.StaticIncluded, len(s3.Obstacles))
	}
	if s3.MapsIncluded {
		t.Fatalf("expected MapsIncluded=false when only local obstacles changed")
	}

	// Switch viewer to another open map -> must trigger StaticIncluded=true again.
	otherMapID := -1
	for _, mid := range w.zoneOrder {
		if mid != curMapID && !w.zones[mid].Meta.Restricted {
			otherMapID = mid
			break
		}
	}
	if otherMapID >= 0 {
		w.mu.Lock()
		w.actors[p1].MapID = otherMapID
		w.mu.Unlock()
		batch4 := w.BuildSnapshotsForSubscribers(4, subs)
		if !batch4[0].Snap.StaticIncluded || batch4[0].Snap.MapID != otherMapID {
			t.Fatalf("expected StaticIncluded=true on map switch to %d, got static=%v mapId=%d", otherMapID, batch4[0].Snap.StaticIncluded, batch4[0].Snap.MapID)
		}
	}

	// Trigger restriction advance -> MapsIncluded must turn true.
	w.mu.Lock()
	w.advanceRestrictionStageLocked(true)
	w.mu.Unlock()
	batch5 := w.BuildSnapshotsForSubscribers(5, subs)
	if !batch5[0].Snap.MapsIncluded || len(batch5[0].Snap.Maps) == 0 {
		t.Fatalf("expected MapsIncluded=true after restriction stage advance")
	}
}

func TestSpatialGridProjectilesHomingAndLob(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 20261215, "demo")
	w.Step(1)

	attID := w.AddPlayer("proj_att", "f_0.gif", 4)
	tgtID := w.AddPlayer("proj_tgt", "m_0.gif", 1)

	w.mu.Lock()
	att := w.actors[attID]
	tgt := w.actors[tgtID]
	tgt.MapID = att.MapID
	z := w.zones[att.MapID]
	z.Obstacles = nil
	z.RebuildStaticCaches()
	att.X, att.Y = 40.0, 40.0
	tgt.X, tgt.Y = 44.0, 40.2
	tgt.HP, tgt.MaxHP = 500, 500
	tgt.DeflectLeft = 0

	// 1) Homing projectile steers toward nearby target found via z.Grid
	pHom := &Projectile{
		ID:        w.allocID(),
		OwnerID:   attID,
		WeaponKey: "WC",
		X:         41.0,
		Y:         40.0,
		VX:        12.0,
		VY:        0.0,
		DistLeft:  10.0,
		HomingDeg: 180.0,
	}
	found := w.findHomingTarget(z, pHom)
	w.mu.Unlock()

	w.Step(2)
	w.mu.Lock()
	foundAfterStep := w.findHomingTarget(z, pHom)
	if foundAfterStep == nil && found == nil {
		w.mu.Unlock()
		t.Fatalf("expected spatial grid homing search to locate target")
	}

	// 2) Straight projectile hits target via z.Grid.QueryRadiusInto
	hpBefore := tgt.HP
	pID := w.allocID()
	z.Projectiles[pID] = &Projectile{
		ID:        pID,
		OwnerID:   attID,
		WeaponKey: "WG",
		X:         43.5,
		Y:         40.2,
		VX:        15.0,
		VY:        0.0,
		RadiusM:   0.25,
		DistLeft:  6.0,
		DmgMult:   1.0,
	}
	w.mu.Unlock()
	w.Step(3)
	if tgt.HP >= hpBefore {
		t.Fatalf("expected grid-queried projectile to hit target (before=%d after=%d)", hpBefore, tgt.HP)
	}

	// 3) Lobbed explosion damages targets within radius via z.Grid.QueryRadiusInto
	w.mu.Lock()
	hpBeforeLob := tgt.HP
	pLob := &Projectile{
		ID:        w.allocID(),
		OwnerID:   attID,
		WeaponKey: "WC",
		Kind:      "lob",
		Lobbed:    true,
		X:         tgt.X + 1.1,
		Y:         tgt.Y,
		TargetX:   tgt.X + 1.1,
		TargetY:   tgt.Y,
		RadiusM:   2.0,
		DmgMult:   1.0,
	}
	w.detonateLobImpact(z, pLob)
	w.mu.Unlock()
	if tgt.HP >= hpBeforeLob {
		t.Fatalf("expected grid-queried lob blast to hit target (before=%d after=%d)", hpBeforeLob, tgt.HP)
	}
}

func TestPositionHistoryRingReuseAndActiveZones(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 20261215, "quick")

	// With zero human players, Step() skips recording history altogether.
	w.Step(1)
	if f := w.history.frames[1%HistoryRingSize]; f.tick == 1 && len(f.actors) > 0 {
		t.Fatalf("expected empty history frame when no human players exist, got %d actors", len(f.actors))
	}

	p1 := w.AddPlayer("hist_p1", "f_0.gif", 2)
	p2 := w.AddPlayer("hist_p2", "m_1.gif", 1)
	w.Step(2)
	if _, ok := w.history.Lookup(2, p1); !ok {
		t.Fatalf("expected active-zone human p1 recorded at tick 2")
	}

	// Move p2 into an empty zone then kill p2, wrap ring buffer by HistoryRingSize ticks -> dead/stale actor must not linger.
	w.mu.Lock()
	w.actors[p2].Alive = false
	w.mu.Unlock()
	stepTick := uint64(2 + HistoryRingSize)
	w.Step(stepTick)
	if _, ok := w.history.Lookup(stepTick, p2); ok {
		t.Fatalf("expected ring buffer slot reuse to clear eliminated actor p2")
	}
}

func TestAnalyticSegmentBlockedByObstacle(t *testing.T) {
	z := &MapZone{
		Obstacles: []config.RectObstacle{
			{ID: "thin_wall", Kind: "cover", X: 45.0, Y: 40.0, W: 0.1, H: 10.0},
			{ID: "seam_wall", Kind: "wall", X: 0.5, Y: 40.0, W: 1.0, H: 10.0},
		},
	}
	// Thin 0.1m obstacle that a coarse step sampler might skip must be caught analytically.
	if !segmentBlockedByObstacle(z, 43.0, 45.0, 1.0, 0.0, 5.0) {
		t.Fatalf("expected analytic slab test to detect 0.1m thin wall")
	}
	// Clear parallel ray above wall must not be blocked.
	if segmentBlockedByObstacle(z, 43.0, 38.0, 1.0, 0.0, 5.0) {
		t.Fatalf("expected ray outside obstacle bounds to pass")
	}
	// Torus wrap across x=90 -> x=2 must hit seam_wall at x=[0.5, 1.5].
	if !segmentBlockedByObstacle(z, 88.5, 45.0, 1.0, 0.0, 4.0) {
		t.Fatalf("expected torus-wrapped ray to hit seam_wall near x=1.0")
	}
}

func BenchmarkSimStepStandard35Maps(b *testing.B) {
	gd, err := config.LoadAll("../../data")
	if err != nil {
		b.Fatalf("LoadAll failed: %v", err)
	}
	w := NewSimWorldWithMode(gd, 20261215, "standard")
	for i := 0; i < 12; i++ {
		w.AddPlayer("bench_p", "f_0.gif", (i%6)+1)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w.Step(uint64(i + 1))
	}
}

func BenchmarkBuildSnapshotsDelta20Players(b *testing.B) {
	gd, err := config.LoadAll("../../data")
	if err != nil {
		b.Fatalf("LoadAll failed: %v", err)
	}
	w := NewSimWorldWithMode(gd, 20261215, "standard")
	subs := make([]*Subscriber, 0, 20)
	for i := 0; i < 20; i++ {
		pid := w.AddPlayer("snap_p", "f_0.gif", (i%6)+1)
		subs = append(subs, &Subscriber{ActorID: pid})
	}
	w.Step(1)
	// Prime frame 1 so steady-state ticks use delta static/maps omission.
	_ = w.BuildSnapshotsForSubscribers(1, subs)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = w.BuildSnapshotsForSubscribers(uint64(math.Max(2, float64(i+2))), subs)
	}
}
