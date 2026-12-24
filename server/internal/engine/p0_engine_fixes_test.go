package engine

import (
	"math"
	"testing"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

func TestP0E01SweptProjectileCollisionAndDeflect(t *testing.T) {
	gd := loadLOSTestData(t)
	w := NewSimWorld(gd)
	z := w.zones[0]
	z.Chests = nil
	z.Doors = nil
	z.Obstacles = []config.RectObstacle{
		{ID: "thin_wall", Kind: "wall", Style: "urban_wall", X: 44.6, Y: 40, W: 0.8, H: 10},
	}
	z.Bushes = nil
	z.Smokes = nil
	z.RebuildStaticCaches()

	attID := w.AddPlayer("sniper", "m_0.gif", 4)
	tgtID := w.AddPlayer("behind", "f_1.gif", 1)
	att := w.actors[attID]
	tgt := w.actors[tgtID]
	att.MapID, att.X, att.Y = 0, 42.0, 45.0
	tgt.MapID, tgt.X, tgt.Y, tgt.HP, tgt.MaxHP = 0, 46.5, 45.0, 5000, 5000
	tgt.PhaseLeft, tgt.TeleportActive = 0, false
	w.Step(1)

	// 1. High-speed bullet (2.52m/tick) crossing a 0.8m wall must collide against wall and NOT tunnel through to target.
	w.mu.Lock()
	wallShotID := w.allocID()
	z.Projectiles[wallShotID] = &Projectile{
		ID: wallShotID, OwnerID: attID, Kind: "bullet", WeaponKey: "WG", DmgMult: 1.5,
		X: 43.2, Y: 45.0, VX: 75.6, VY: 0, RadiusM: 0.14, DistLeft: 12.0, MaxRangeM: 12.0,
	}
	w.stepProjectiles(z)
	w.mu.Unlock()
	if tgt.HP != 5000 {
		t.Fatalf("expected swept wall collision to block bullet before target (hp=%d)", tgt.HP)
	}
	if z.Projectiles[wallShotID] != nil {
		t.Fatalf("expected wall-colliding bullet to be destroyed in same tick")
	}

	// 2. Without wall, high-speed bullet (>2*ActorRadius per tick) crossing through target center must hit via swept circle check.
	z.Obstacles = nil
	z.RebuildStaticCaches()
	w.mu.Lock()
	openShotID := w.allocID()
	z.Projectiles[openShotID] = &Projectile{
		ID: openShotID, OwnerID: attID, Kind: "bullet", WeaponKey: "WG", DmgMult: 1.5,
		X: 45.2, Y: 45.0, VX: 75.6, VY: 0, RadiusM: 0.14, DistLeft: 12.0, MaxRangeM: 12.0,
	}
	w.stepProjectiles(z)
	w.mu.Unlock()
	if tgt.HP >= 5000 {
		t.Fatalf("expected high-speed swept bullet to hit target without tunneling (hp=%d)", tgt.HP)
	}

	// 3. Deflect slash updates BaseYaw on reflected curved projectiles and skips overhead lobbed throws.
	w.mu.Lock()
	tgt.AimYaw = math.Pi // facing west toward incoming projectile
	tgt.DeflectLeft = 0.5
	z.Slashes = append(z.Slashes, SlashFX{
		ID: w.allocID(), OwnerID: tgtID, Kind: "deflect", X: tgt.X, Y: tgt.Y, Yaw: tgt.AimYaw, RadiusM: 2.6, ArcDeg: 140, TTL: 0.3,
	})
	curveID := w.allocID()
	z.Projectiles[curveID] = &Projectile{
		ID: curveID, OwnerID: attID, Kind: "wf_orb", WeaponKey: "WF", DmgMult: 1.0, SubPattern: "curve",
		X: 45.2, Y: 45.0, VX: 30.0, VY: 0, BaseYaw: 0, OrigSpeedMps: 30.0, DistLeft: 10.0, MaxRangeM: 10.0, RadiusM: 0.2,
	}
	lobID := w.allocID()
	z.Projectiles[lobID] = &Projectile{
		ID: lobID, OwnerID: attID, Kind: "thrown", WeaponKey: "WC", DmgMult: 1.0, Lobbed: true,
		X: 45.2, Y: 45.0, VX: 30.0, VY: 0, DistLeft: 10.0, MaxRangeM: 10.0, RadiusM: 0.2,
	}
	w.stepProjectiles(z)
	w.mu.Unlock()
	cp := z.Projectiles[curveID]
	if cp == nil || cp.OwnerID != tgtID || math.Abs(math.Abs(cp.BaseYaw)-math.Pi) > 0.25 {
		t.Fatalf("expected curved projectile deflect to update OwnerID and BaseYaw near pi, got %+v", cp)
	}
	lp := z.Projectiles[lobID]
	if lp != nil && lp.OwnerID == tgtID {
		t.Fatalf("expected overhead lobbed projectile NOT to be deflected")
	}
}

func TestP0E02BushStealthVsCamoStealth(t *testing.T) {
	gd := loadLOSTestData(t)
	w := NewSimWorld(gd)
	z := w.zones[0]
	z.Bushes = []config.RectObstacle{{ID: "test_bush", Kind: "bush", X: 40, Y: 40, W: 6, H: 6}}

	pID := w.AddPlayer("bush_tester", "f_0.gif", 5)
	a := w.actors[pID]
	a.MapID, a.X, a.Y = 0, 43.0, 43.0
	a.IsStealthing = false
	a.AttackWindup = 0.2

	w.mu.Lock()
	vBush := w.toActorView(a, true)
	w.mu.Unlock()
	if !vBush.Stealth || vBush.CamoStealth {
		t.Fatalf("expected bush stealth without camo skill to set Stealth=true CamoStealth=false, got stealth=%v camo=%v", vBush.Stealth, vBush.CamoStealth)
	}
	if !vBush.AttackWindup {
		t.Fatalf("expected AttackWindup=true when actor AttackWindup > 0")
	}

	a.IsStealthing = true
	w.mu.Lock()
	vCamo := w.toActorView(a, true)
	w.mu.Unlock()
	if !vCamo.CamoStealth {
		t.Fatalf("expected CamoStealth=true when IsStealthing is active")
	}
}

func TestP0E03LagCompTracerAndBeamRewind(t *testing.T) {
	gd := loadLOSTestData(t)
	w := NewSimWorld(gd)
	z := w.zones[0]
	z.Obstacles = nil
	z.Bushes = nil
	z.RebuildStaticCaches()

	attID := w.AddPlayer("beam_att", "f_0.gif", 9)
	tgtID := w.AddPlayer("beam_tgt", "m_1.gif", 1)
	att := w.actors[attID]
	tgt := w.actors[tgtID]
	att.MapID, att.X, att.Y, att.AimYaw = 0, 40.0, 45.0, 0
	tgt.MapID, tgt.X, tgt.Y, tgt.HP, tgt.MaxHP = 0, 44.0, 45.0, 5000, 5000
	tgt.PhaseLeft, tgt.TeleportActive = 0, false

	// Record target at y=45 on ticks 1..3, then move far south away from y=45 on ticks 4..7.
	for i := uint64(1); i <= 3; i++ {
		w.Step(i)
	}
	for i := uint64(4); i <= 7; i++ {
		w.SetInput(tgtID, protocol.InputFrame{MoveY: 1, ActionBit: protocol.ActionMobilityTap})
		w.Step(i)
	}

	// Rewind to tick 3 (delta=4 <= MaxRewindTicks): beam strike must hit rewound position at y=45 and lag-comp bullet must spawn a tracer.
	w.mu.Lock()
	att.LastInput.ClientTick = 3
	w.fireBeamStrikeLocked(z, att, att.X, att.Y, 0, 8.0, 0.5, "laser", "#38bdf8", nil, CombatOpts{WeaponKey: "WF", DmgMult: 1.0, SourceLabel: "光束测试"}, nil)
	hpAfterBeam := tgt.HP
	hitTracer := w.tryLagCompBulletHit(z, att, 0, 36.0, 8.0, CombatOpts{WeaponKey: "WG", DmgMult: 1.0, SourceLabel: "弹迹测试"})
	foundTracer := false
	for _, s := range z.Slashes {
		if s.Kind == "beam" && s.SubKind == "tracer" && s.OwnerID == attID {
			foundTracer = true
			break
		}
	}
	w.mu.Unlock()

	if hpAfterBeam >= 5000 {
		t.Fatalf("expected rewound beam strike to hit target's tick-3 position (hp=%d)", hpAfterBeam)
	}
	if !hitTracer || !foundTracer {
		t.Fatalf("expected lag-comp bullet hit to emit tracer SlashFX (hit=%v tracer=%v)", hitTracer, foundTracer)
	}
}

func TestP0E04WallSlideClampingAndTrapCatchup(t *testing.T) {
	gd := loadLOSTestData(t)
	w := NewSimWorld(gd)
	z := w.zones[0]
	z.Chests = nil
	z.Doors = nil
	z.Obstacles = []config.RectObstacle{
		{ID: "slide_wall", Kind: "wall", Style: "urban_wall", X: 44.0, Y: 40.0, W: 2.0, H: 10.0},
	}
	z.RebuildStaticCaches()

	pID := w.AddPlayer("slider", "f_0.gif", 1)
	a := w.actors[pID]
	a.MapID = 0
	a.RadiusM = ActorRadius
	// Start 0.05m west of wall face (44.0 - 0.45 - 0.05 = 43.50) and move diagonally (+0.30, +0.30).
	a.X, a.Y = 43.50, 45.0

	w.moveActorWithSlide(z, a, 0.30, 0.30)
	if a.X <= 43.505 || a.X >= 44.0-ActorRadius+1e-6 {
		t.Fatalf("expected binary-search wall clamp to advance close to %.3f, got X=%.4f", 44.0-ActorRadius, a.X)
	}
	if math.Abs(a.Y-45.30) > 1e-6 {
		t.Fatalf("expected unobstructed Y axis slide to reach 45.30, got Y=%.4f", a.Y)
	}

	// Overlapping obstacle must be pushed out before movement.
	a.X, a.Y = 44.2, 45.0
	w.moveActorWithSlide(z, a, -0.1, 0)
	if circleHitsAnyObstacle(z, a.X, a.Y, a.RadiusM) {
		t.Fatalf("expected resolveObstacleOverlap to free embedded actor, got (%.3f, %.3f)", a.X, a.Y)
	}

	// Catch-up movement must also step onto zone traps.
	z.Obstacles = nil
	z.RebuildStaticCaches()
	trapID := w.allocID()
	z.Traps[trapID] = &Trap{
		ID: trapID, Name: "捕兽夹", Effect: 40, X: 30.0, Y: 30.0, RadiusM: 1.5,
	}
	a.X, a.Y = 29.5, 30.0
	a.HP, a.MaxHP = 1000, 1000
	catchIn := protocol.InputFrame{MoveX: 1}
	a.LastInput = catchIn
	w.mu.Lock()
	// Exercise a live hit, independent of random draws during map placement.
	// The first two rolls for this seed pass the dud and evasion checks.
	w.rng.Seed(1)
	w.stepCatchupMoveLocked(a, catchIn)
	w.mu.Unlock()
	if len(z.Traps) != 0 || a.HP >= 1000 {
		t.Fatalf("expected stepCatchupMoveLocked to trigger ground trap (traps=%d hp=%d)", len(z.Traps), a.HP)
	}
}

func TestP0E05SmokeRayLOSAndFxAOI(t *testing.T) {
	gd := loadLOSTestData(t)
	w := NewSimWorld(gd)
	z := w.zones[0]
	z.Chests = nil
	z.Doors = nil
	z.Obstacles = []config.RectObstacle{
		{ID: "aoi_wall", Kind: "wall", Style: "urban_wall", X: 47.0, Y: 38.0, W: 1.2, H: 14.0},
	}
	z.Bushes = nil
	z.RebuildStaticCaches()

	vID := w.AddPlayer("viewer", "f_0.gif", 1)
	eID := w.AddPlayer("enemy", "m_1.gif", 1)
	viewer := w.actors[vID]
	enemy := w.actors[eID]
	viewer.MapID, viewer.X, viewer.Y = 0, 40.0, 45.0
	enemy.MapID, enemy.X, enemy.Y = 0, 46.0, 45.0
	enemy.PhaseLeft, enemy.TeleportActive, enemy.IsStealthing = 0, false, false

	// Smoke sits strictly between viewer (40,45) and enemy (46,45); neither stands inside it.
	z.Smokes = []SmokeCloud{{ID: w.allocID(), X: 43.0, Y: 45.0, RadiusM: 1.8, TTL: 5.0}}
	w.mu.Lock()
	hidden := w.isHiddenFrom(enemy, viewer, TorusDistSq(viewer.X, viewer.Y, enemy.X, enemy.Y, MapSize))
	w.mu.Unlock()
	if !hidden {
		t.Fatalf("expected intervening smoke cloud to block line of sight between viewer and enemy")
	}

	// FX/floats behind solid wall (x=47..48.2) or outside vision radius must be filtered out for viewer.
	z.Smokes = []SmokeCloud{{ID: 101, X: 51.0, Y: 45.0, RadiusM: 1.5, TTL: 4.0}}
	z.Slashes = []SlashFX{
		{ID: 201, OwnerID: vID, Kind: "slash", X: 40.0, Y: 45.0, RadiusM: 2.0, TTL: 0.2},
		{ID: 202, OwnerID: eID, Kind: "slash", X: 51.0, Y: 45.0, RadiusM: 2.0, TTL: 0.2},
	}
	z.Floats = []CombatFloat{{ID: 301, X: 51.0, Y: 45.0, Text: "-999", Color: "phys", TTL: 0.5}}

	snap, _, ok := w.BuildSnapshotFor(1, vID)
	if !ok {
		t.Fatalf("BuildSnapshotFor failed")
	}
	if len(snap.Smokes) != 0 || len(snap.CombatFloats) != 0 {
		t.Fatalf("expected behind-wall smokes and floats to be occluded, got smokes=%d floats=%d", len(snap.Smokes), len(snap.CombatFloats))
	}
	if len(snap.Slashes) != 1 || snap.Slashes[0].ID != 201 {
		t.Fatalf("expected only viewer-visible slashes in snapshot, got %+v", snap.Slashes)
	}
}

func TestP0E08HotPathVisionWallsAndDeadNPCAndEndedFast(t *testing.T) {
	gd := loadLOSTestData(t)
	w := NewSimWorld(gd)
	z := w.zones[0]
	z.Chests = nil
	z.Doors = nil
	z.Obstacles = []config.RectObstacle{
		{ID: "cache_wall", Kind: "wall", Style: "urban_wall", X: 35, Y: 35, W: 2, H: 4},
	}
	z.RebuildStaticCaches()
	ver1 := z.GeoVersion
	walls := z.visionWalls()
	if len(walls) != 1 || z.GeoVersion != ver1 || z.visionWallsGeoVer != ver1 {
		t.Fatalf("expected cached visionWalls without GeoVersion churn (len=%d ver1=%d cur=%d cacheVer=%d)", len(walls), ver1, z.GeoVersion, z.visionWallsGeoVer)
	}

	// Killing an NPC via combat must remove it from w.actors immediately.
	attID := w.AddPlayer("npc_slayer", "f_0.gif", 1)
	att := w.actors[attID]
	var npc *Actor
	for _, act := range w.actors {
		if act != nil && act.IsBot && act.Alive && act.NpcType != 14 {
			npc = act
			if act.MapID == att.MapID {
				break
			}
		}
	}
	if npc == nil {
		t.Fatalf("failed to obtain NPC for death cleanup test")
	}
	npcID := npc.ID
	npc.MapID = att.MapID
	npc.X, npc.Y = WrapCoord(att.X+1.0, MapSize), att.Y
	npc.HP = 1
	npc.MaxHP = 100
	w.mu.Lock()
	w.ResolveCombatHit(att, npc, CombatOpts{WeaponKey: "WK", DmgMult: 1.0, TrueDmg: 50, SourceLabel: "清理测试"})
	_, stillPresent := w.actors[npcID]
	dirty := w.zoneIndexDirty
	w.mu.Unlock()
	if stillPresent {
		t.Fatalf("expected combat-killed NPC %d to be deleted from w.actors", npcID)
	}
	if !dirty {
		t.Fatalf("expected zoneIndexDirty=true after deleting killed NPC")
	}

	// IsEndedFast toggles true on tryConcludeMatchLocked and resets to false on AdminResetMatchFresh.
	if w.IsEndedFast() {
		t.Fatalf("expected IsEndedFast=false on fresh world")
	}
	w.AdminAbortMatch("P0 fast flag check")
	if !w.IsEndedFast() {
		t.Fatalf("expected IsEndedFast=true after AdminAbortMatch")
	}
	w.AdminResetMatchFresh()
	if w.IsEndedFast() {
		t.Fatalf("expected IsEndedFast=false after AdminResetMatchFresh")
	}
}
