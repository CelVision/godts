package engine

import (
	"math"
	"sort"
	"testing"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

func TestJudgeActorRelationAndAlliesStep2A(t *testing.T) {
	cases := []struct {
		name            string
		vID             uint64
		vBot            bool
		vTeam, vFaction string
		tID             uint64
		tBot            bool
		tTeam, tFaction string
		tDisp           string
		wantAlly        bool
		wantRelation    string
	}{
		{"self", 1, false, "", FactionPlayer, 1, false, "", FactionPlayer, "", false, RelationSelf},
		{"friendly_npc_to_player", 1, false, "", FactionPlayer, 10, true, "", FactionFriendly, DispositionPassive, true, RelationFriendly},
		{"friendly_npc_to_friendly_npc", 10, true, "", FactionFriendly, 11, true, "", FactionFriendly, DispositionPassive, true, RelationFriendly},
		{"neutral_npc_to_player_attackable_but_neutral_badge", 1, false, "", FactionPlayer, 10, true, "", FactionNeutral, DispositionDefensive, false, RelationNeutral},
		{"defensive_npc_to_player_neutral_badge", 1, false, "", FactionPlayer, 10, true, "", FactionNPC, DispositionDefensive, false, RelationNeutral},
		{"defensive_npc_to_same_faction_ally_badge", 10, true, "", FactionNPC, 11, true, "", FactionNPC, DispositionDefensive, true, RelationAlly},
		{"aggressive_npc_to_player_hostile", 1, false, "", FactionPlayer, 10, true, "", FactionNPC, DispositionAggressive, false, RelationHostile},
		{"hostile_all_to_player_hostile", 1, false, "", FactionPlayer, 10, true, "", FactionHostileAll, DispositionAggressive, false, RelationHostile},
		{"hostile_all_to_npc_hostile", 10, true, "", FactionNPC, 11, true, "", FactionHostileAll, DispositionAggressive, false, RelationHostile},
		{"player_summon_same_team_ally", 1, false, "party1", FactionPlayer, 10, true, "party1", "summon", DispositionAggressive, true, RelationAlly},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := JudgeAreCombatAllies(tc.vID, tc.vBot, tc.vTeam, tc.vFaction, tc.tID, tc.tBot, tc.tTeam, tc.tFaction); got != tc.wantAlly {
				t.Fatalf("JudgeAreCombatAllies = %v, want %v", got, tc.wantAlly)
			}
			if got := JudgeActorRelation(tc.vID, tc.vBot, tc.vTeam, tc.vFaction, tc.tID, tc.tBot, tc.tTeam, tc.tFaction, tc.tDisp); got != tc.wantRelation {
				t.Fatalf("JudgeActorRelation = %q, want %q", got, tc.wantRelation)
			}
		})
	}
}

func TestJudgeInFovConeAndEffectiveVisionRadii(t *testing.T) {
	fovCases := []struct {
		name        string
		yaw, tx, ty float64
		fovDeg      float64
		want        bool
	}{
		{"full_360_always_true", 0, 10, 20, 360, true},
		{"front_inside_90", 0, 15, 10, 90, true},
		{"behind_outside_90", 0, 5, 10, 90, false},
		{"edge_inside_120", 0, 15, 14, 120, true},
		{"wrap_around_pi_front", math.Pi, 5, 10.2, 60, true},
		{"wrap_around_pi_back", math.Pi, 15, 10, 60, false},
		{"point_blank_always_true", 0, 9.8, 10, 30, true},
	}
	for _, tc := range fovCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := JudgeInFovCone(10, 10, tc.yaw, tc.tx, tc.ty, tc.fovDeg); got != tc.want {
				t.Fatalf("JudgeInFovCone = %v, want %v", got, tc.want)
			}
		})
	}

	p0, a0 := JudgeEffectiveVisionRadii(10, 20, 0.5, 0.8, false)
	if math.Abs(p0-8.0) > 1e-6 || math.Abs(a0-16.0) > 1e-6 {
		t.Fatalf("weatherScaled=false got (%v,%v), want (8,16)", p0, a0)
	}
	p1, a1 := JudgeEffectiveVisionRadii(10, 20, 0.5, 0.8, true)
	if math.Abs(p1-4.0) > 1e-6 || math.Abs(a1-8.0) > 1e-6 {
		t.Fatalf("weatherScaled=true got (%v,%v), want (4,8)", p1, a1)
	}
	pMin, aMin := JudgeEffectiveVisionRadii(10, 20, 0.1, 1.0, true)
	if math.Abs(pMin-4.5) > 1e-6 || math.Abs(aMin-9.0) > 1e-6 {
		t.Fatalf("weatherMult clamp got (%v,%v), want (4.5,9)", pMin, aMin)
	}
}

func TestSplitMix64DeterminismAndDistinctSeeds(t *testing.T) {
	rtA1 := &NPCRuntime{DefID: 7, RngState: mixSeed64(101)}
	rtA2 := &NPCRuntime{DefID: 7, RngState: mixSeed64(101)}
	rtB := &NPCRuntime{DefID: 7, RngState: mixSeed64(102)}

	diffFound := false
	for i := 0; i < 8; i++ {
		v1 := npcRandFloat(rtA1, 101)
		v2 := npcRandFloat(rtA2, 101)
		v3 := npcRandFloat(rtB, 102)
		if v1 != v2 {
			t.Fatalf("step %d: identical seed diverged (%v != %v)", i, v1, v2)
		}
		if v1 < 0 || v1 >= 1 {
			t.Fatalf("step %d: float out of [0,1): %v", i, v1)
		}
		if v1 != v3 {
			diffFound = true
		}
	}
	if !diffFound {
		t.Fatalf("expected distinct NPC seeds to produce distinct sequences")
	}
}

func TestNPCFSMCombatAlertLosBreakAndReturn(t *testing.T) {
	w := loadStep1TestWorld(t, "demo")
	pID := w.AddPlayerWithUser(901, "fsm_tester", "m", 1)

	w.mu.Lock()
	defer w.mu.Unlock()

	p := w.actors[pID]
	p.MapID = 0
	p.StanceIdx = 1
	p.IsStealthing = false
	z := w.zones[0]
	if len(z.Bushes) == 0 {
		t.Fatalf("expected bushes on map 0")
	}
	bush := z.Bushes[0]
	bushCX := bush.X + bush.W*0.5
	bushCY := bush.Y + bush.H*0.5

	var bot *Actor
	for _, a := range w.actors {
		if a.IsBot && a.Alive && a.MapID == 0 {
			bot = a
			break
		}
	}
	if bot == nil || bot.NPC == nil {
		t.Fatalf("expected live bot on map 0")
	}
	guardProf := placeholderProfileGuard
	bot.NPC.Profile = &guardProf
	bot.NPC.ProfileID = guardProf.ID
	bot.NPC.Disposition = guardProf.Disposition
	bot.NPC.HomeX, bot.NPC.HomeY = bushCX, bush.Y+bush.H+8.0
	bot.X, bot.Y = bushCX, bush.Y+bush.H+3.0
	bot.NPC.DecisionCooldown = 0
	bot.NPC.State = NPCStateIdle

	// Visible right outside the bush -> enters combat and records last-seen position.
	p.X, p.Y = bushCX, bush.Y+bush.H+0.8
	w.humanActors = []*Actor{p}
	w.humanActorsSynced = true
	w.driveBot(bot)
	if bot.NPC.State != NPCStateCombat || !bot.NPC.HasLastSeen {
		t.Fatalf("expected combat with HasLastSeen=true, got state=%q hasLastSeen=%v", bot.NPC.State, bot.NPC.HasLastSeen)
	}
	savedX, savedY := bot.NPC.LastSeenX, bot.NPC.LastSeenY

	// Player ducks into the bush -> AggroTargetID clears immediately while keeping frozen LastSeenX/Y in alert.
	w.provokeNpcLocked(bot, p)
	bot.NPC.LastSeenX, bot.NPC.LastSeenY = savedX, savedY
	p.X, p.Y = bushCX, bushCY
	w.driveBot(bot)
	if bot.NPC.AggroTargetID != 0 || bot.NPC.AggroTimer != 0 {
		t.Fatalf("expected immediate aggro clear on bush LOS break, got target=%d timer=%v", bot.NPC.AggroTargetID, bot.NPC.AggroTimer)
	}
	if bot.NPC.State != NPCStateAlert || !bot.NPC.HasLastSeen || bot.NPC.LastSeenX != savedX || bot.NPC.LastSeenY != savedY {
		t.Fatalf("expected alert keeping frozen last-seen (%v,%v), got state=%q hasLastSeen=%v (%v,%v)",
			savedX, savedY, bot.NPC.State, bot.NPC.HasLastSeen, bot.NPC.LastSeenX, bot.NPC.LastSeenY)
	}

	// Expire alert memory -> guard transitions to return (walking home at 0.65x speed).
	bot.NPC.AlertLeft = 0.01
	w.driveBot(bot)
	if bot.NPC.State != NPCStateReturn {
		t.Fatalf("expected guard to transition alert->return after memory expires, got %q", bot.NPC.State)
	}
	w.driveBot(bot)
	moveSpd := math.Hypot(bot.LastInput.MoveX, bot.LastInput.MoveY)
	if moveSpd <= 0 || moveSpd > 0.70 {
		t.Fatalf("expected guard return move speed scaled near 0.65, got %v", moveSpd)
	}
}

func TestNPCProvokeBeyondLeashAndDefensivePassiveDispositions(t *testing.T) {
	w := loadStep1TestWorld(t, "demo")
	pID := w.AddPlayerWithUser(902, "sniper_tester", "m", 1)

	w.mu.Lock()
	defer w.mu.Unlock()

	p := w.actors[pID]
	p.MapID = 0
	p.StanceIdx = 1
	p.IsStealthing = false
	z := w.zones[0]
	origObs := z.Obstacles
	z.Obstacles = nil
	defer func() { z.Obstacles = origObs }()

	var bot *Actor
	for _, a := range w.actors {
		if a.IsBot && a.Alive && a.MapID == 0 {
			bot = a
			break
		}
	}
	if bot == nil || bot.NPC == nil {
		t.Fatalf("expected live bot on map 0")
	}
	patrolProf := placeholderProfilePatrol
	bot.NPC.Profile = &patrolProf
	bot.NPC.ProfileID = patrolProf.ID
	bot.NPC.Disposition = DispositionAggressive
	bot.X, bot.Y = 40.0, 40.0
	bot.NPC.State = NPCStateIdle

	// Player is 14m away (beyond normal 8.5m minion leash, inside 8.5*1.9=16.15m provoked leash).
	p.X, p.Y = 54.0, 40.0
	w.humanActors = []*Actor{p}
	w.humanActorsSynced = true
	w.provokeNpcLocked(bot, p)
	if bot.NPC.ProvokeBonusLeft <= 0 || bot.NPC.State != NPCStateAlert {
		t.Fatalf("expected provoke to grant bonus chase & alert state, got bonus=%v state=%q", bot.NPC.ProvokeBonusLeft, bot.NPC.State)
	}
	w.driveBot(bot)
	if bot.NPC.State != NPCStateCombat {
		t.Fatalf("expected provoked bot to chase target at 14m via expanded leash, got state=%q", bot.NPC.State)
	}

	// Defensive NPC does not auto-aggro at point-blank until provoked.
	bot.NPC.AggroTargetID = 0
	bot.NPC.AggroTimer = 0
	bot.NPC.ProvokeBonusLeft = 0
	bot.NPC.HasLastSeen = false
	bot.NPC.AlertLeft = 0
	bot.NPC.State = NPCStateIdle
	bot.NPC.Disposition = DispositionDefensive
	bot.NPC.DecisionCooldown = 0
	p.X, p.Y = 42.0, 40.0
	w.driveBot(bot)
	if bot.NPC.State == NPCStateCombat {
		t.Fatalf("expected defensive NPC NOT to auto-aggro unprovoked player")
	}
	w.provokeNpcLocked(bot, p)
	w.driveBot(bot)
	if bot.NPC.State != NPCStateCombat {
		t.Fatalf("expected defensive NPC to engage once provoked, got state=%q", bot.NPC.State)
	}

	// Passive NPC ignores aggro even after being hit.
	bot.NPC.AggroTargetID = 0
	bot.NPC.AggroTimer = 0
	bot.NPC.ProvokeBonusLeft = 0
	bot.NPC.HasLastSeen = false
	bot.NPC.AlertLeft = 0
	bot.NPC.State = NPCStateIdle
	bot.NPC.Disposition = DispositionPassive
	w.provokeNpcLocked(bot, p)
	if bot.NPC.AggroTargetID != 0 || bot.NPC.ProvokeBonusLeft != 0 {
		t.Fatalf("expected passive NPC to ignore provoke, got target=%d bonus=%v", bot.NPC.AggroTargetID, bot.NPC.ProvokeBonusLeft)
	}
	w.driveBot(bot)
	if bot.NPC.State == NPCStateCombat {
		t.Fatalf("expected passive NPC to stay out of combat")
	}
}

func TestNPCRequireClearShotSuppressesAttackThroughCover(t *testing.T) {
	w := loadStep1TestWorld(t, "demo")
	pID := w.AddPlayerWithUser(903, "cover_tester", "m", 1)

	w.mu.Lock()
	defer w.mu.Unlock()

	z := w.zones[0]
	origObs := z.Obstacles
	defer func() { z.Obstacles = origObs }()
	// Place a transparent bulletproof glass barrier between bot and target so LOS stays clear
	// while RequireClearShot must still suppress gun shots through it.
	z.Obstacles = []config.RectObstacle{
		{ID: "test_cover", Kind: "door_glass_closed", X: 44.0, Y: 39.0, W: 1.5, H: 2.0},
	}

	p := w.actors[pID]
	p.MapID = 0
	p.StanceIdx = 1
	p.IsStealthing = false
	p.X, p.Y = 48.0, 40.0

	var bot *Actor
	for _, a := range w.actors {
		if a.IsBot && a.Alive && a.MapID == 0 {
			bot = a
			break
		}
	}
	if bot == nil || bot.NPC == nil {
		t.Fatalf("expected live bot on map 0")
	}
	// Equip a ranged gun so AtkRange easily covers 8m.
	rifle := &config.ItemSpec{Kind: "WG", Name: "Test Rifle", Effect: 50, Stack: 30}
	_ = rifle.Compile()
	bot.Equipment["weapon"] = rifle
	bot.X, bot.Y = 40.0, 40.0
	bot.BotThinkTimer = 0
	bot.AttackCD = 0
	bot.NPC.DecisionCooldown = 0
	bot.NPC.Disposition = DispositionAggressive
	w.humanActors = []*Actor{p}
	w.humanActorsSynced = true
	w.provokeNpcLocked(bot, p)
	w.driveBot(bot)
	if (bot.LastInput.ActionBit & protocol.ActionAttack) != 0 {
		t.Fatalf("expected RequireClearShot to suppress gun attack through cover crate")
	}

	// Remove cover crate -> bot shoots immediately.
	z.Obstacles = nil
	bot.BotThinkTimer = 0
	bot.AttackCD = 0
	w.driveBot(bot)
	if (bot.LastInput.ActionBit & protocol.ActionAttack) == 0 {
		t.Fatalf("expected bot to fire once cover obstacle is removed")
	}
}

func TestNPCThrottleIdleZonesClockParityAndSteerTTL(t *testing.T) {
	wFull := loadStep1TestWorld(t, "standard")
	if len(wFull.zones) <= 15 {
		t.Fatalf("expected standard mode to have >15 zones to exercise throttleIdleZones, got %d", len(wFull.zones))
	}

	var idleBot, activeBot *Actor
	wFull.mu.Lock()
	var zoneA, zoneB int
	for _, mid := range wFull.zoneOrder {
		if zoneA == 0 {
			zoneA = mid
		} else if zoneB == 0 && mid != zoneA {
			zoneB = mid
			break
		}
	}
	candidates := make([]*Actor, 0, 16)
	for _, a := range wFull.actors {
		if a.IsBot && a.Alive && a.NPC != nil && a.NpcType == 90 {
			candidates = append(candidates, a)
		}
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].ID < candidates[j].ID })
	if len(candidates) >= 2 {
		idleBot = candidates[0]
		idleBot.MapID = zoneA
		activeBot = candidates[1]
		activeBot.MapID = zoneB
	}
	if idleBot == nil || activeBot == nil {
		wFull.mu.Unlock()
		t.Fatalf("expected two T90 bots for throttle parity test")
	}
	// Clear obstacles in both test zones and place identical patrol targets so distance is deterministic.
	wFull.zones[zoneA].Obstacles = nil
	wFull.zones[zoneB].Obstacles = nil
	patrolProf := placeholderProfilePatrol
	for _, b := range []*Actor{idleBot, activeBot} {
		b.Equipment = make(map[string]*config.ItemSpec)
		b.StanceIdx = 0
		b.NPC.AggroTargetID = 0
		b.Faction = FactionNPC
		b.NPC.CustomVars = nil
		b.NPC.Profile = &patrolProf
		b.NPC.ProfileID = patrolProf.ID
		b.NPC.State = NPCStateIdle
		b.NPC.IdlePauseLeft = 0
		b.NPC.HasIdleTarget = true
		b.NPC.IdleTargetTTL = 30.0
		b.NPC.SmoothMoveX, b.NPC.SmoothMoveY = 0, 0
		b.SpeedMult = 1.0
		b.X, b.Y = 20.0, 20.0
		b.NPC.IdleTargetX, b.NPC.IdleTargetY = 60.0, 20.0
	}
	wFull.zoneIndexDirty = true
	wFull.mu.Unlock()

	// Add a passive human observer into zoneB so zoneB runs at 30Hz while zoneA is throttled to 3Hz.
	obsID := wFull.AddPlayerWithUser(904, "zone_obs", "m", 1)
	wFull.mu.Lock()
	wFull.actors[obsID].MapID = zoneB
	wFull.actors[obsID].X, wFull.actors[obsID].Y = 80.0, 80.0
	wFull.zoneIndexDirty = true
	wFull.mu.Unlock()

	for tick := uint64(1); tick <= 30; tick++ {
		wFull.Step(tick)
	}

	wFull.mu.Lock()
	idleDist := WrapDelta(idleBot.X-20.0, MapSize)
	activeDist := WrapDelta(activeBot.X-20.0, MapSize)
	// Test IdleTargetTTL expiration and SteerAvoidDir/Left persistence directly.
	idleBot.NPC.HasIdleTarget = true
	idleBot.NPC.IdleTargetTTL = 0.01
	idleBot.NPC.IdlePauseLeft = 0
	_, _, _ = wFull.computeNpcIdleMoveLocked(wFull.zones[zoneA], idleBot, &patrolProf, Dt)
	if !idleBot.NPC.HasIdleTarget || idleBot.NPC.IdleTargetTTL <= 1.0 {
		wFull.mu.Unlock()
		t.Fatalf("expected expired IdleTargetTTL to pick a fresh waypoint with reset TTL, got has=%v ttl=%v", idleBot.NPC.HasIdleTarget, idleBot.NPC.IdleTargetTTL)
	}
	wFull.zones[zoneA].Obstacles = []config.RectObstacle{{ID: "wall", Kind: "wall", X: idleBot.X + 0.8, Y: idleBot.Y - 1.5, W: 0.6, H: 3.0}}
	idleBot.NPC.SteerAvoidDir = 0
	idleBot.NPC.SteerAvoidLeft = 0
	wFull.steerAroundObstaclesLocked(wFull.zones[zoneA], idleBot, 1.0, 0.0, Dt)
	if idleBot.NPC.SteerAvoidDir == 0 || idleBot.NPC.SteerAvoidLeft <= 0 {
		wFull.mu.Unlock()
		t.Fatalf("expected SteerAvoidDir/Left to persist when steering around obstacle, got dir=%v left=%v", idleBot.NPC.SteerAvoidDir, idleBot.NPC.SteerAvoidLeft)
	}
	wFull.mu.Unlock()

	if idleDist <= 0.5 || activeDist <= 0.5 {
		t.Fatalf("expected both bots to advance significantly over 30 ticks: idle=%v active=%v", idleDist, activeDist)
	}
	ratio := idleDist / activeDist
	if ratio < 0.70 || ratio > 1.30 {
		t.Fatalf("expected throttled idle bot distance to match active bot clock within 30%%, got idle=%v active=%v ratio=%v", idleDist, activeDist, ratio)
	}
}

func TestToActorViewForRelationAndInteractive(t *testing.T) {
	w := loadStep1TestWorld(t, "demo")
	pID := w.AddPlayerWithUser(905, "view_tester", "m", 1)

	w.mu.Lock()
	defer w.mu.Unlock()

	viewer := w.actors[pID]
	var bot *Actor
	for _, a := range w.actors {
		if a.IsBot && a.Alive && a.MapID == 0 {
			bot = a
			break
		}
	}
	if bot == nil || bot.NPC == nil {
		t.Fatalf("expected bot on map 0")
	}

	bot.Faction = FactionFriendly
	bot.NPC.Disposition = DispositionPassive
	bot.NPC.Interactive = true
	v := w.toActorViewFor(viewer, bot, false)
	if v.Relation != RelationFriendly || !v.Interactive {
		t.Fatalf("expected relation=friendly interactive=true, got relation=%q interactive=%v", v.Relation, v.Interactive)
	}

	bot.Faction = FactionNPC
	bot.NPC.Disposition = DispositionAggressive
	bot.NPC.Interactive = false
	v2 := w.toActorViewFor(viewer, bot, false)
	if v2.Relation != RelationHostile || v2.Interactive {
		t.Fatalf("expected relation=hostile interactive=false, got relation=%q interactive=%v", v2.Relation, v2.Interactive)
	}
}
