package engine

import (
	"math"
	"strings"
	"testing"
)

func TestAITemplatesCatalogBindingAndCoverage(t *testing.T) {
	w := loadStep1TestWorld(t, "demo")
	if len(w.gd.AITemplates.Templates) < 20 {
		t.Fatalf("expected loaded ai_templates.json catalog, got %d templates", len(w.gd.AITemplates.Templates))
	}
	if got := NpcTypeName(24); got != "制作组" {
		t.Fatalf("expected NpcTypeName(24)=制作组, got %q", got)
	}

	cases := []struct {
		npcType  int
		name     string
		tier     string
		wantID   string
		wantFact string
		wantDisp string
		wantInt  bool
	}{
		{90, "数据残影-A", "minion", "base_fodder_roam", FactionNPC, DispositionDefensive, false},
		{91, "数据残影-？？？", "minion", "t91_disguised_flee", FactionNPC, DispositionDefensive, false},
		{92, "✦希望的焰火", "minion", "base_sentry_turret", FactionNPC, DispositionDefensive, false},
		{99, "迷之搬运工", "artisan", "base_courier_orbit", FactionNeutral, DispositionPassive, false},
		{2, "幻影斗将神 S.A.S", "hologram", "base_elite_crab", FactionNPC, DispositionAggressive, false},
		{5, "冴月 麟", "artisan", "hunter_assassin_wk", FactionNPC, DispositionAggressive, false},
		{5, "某四面", "artisan", "hunter_sapper_wd", FactionNPC, DispositionAggressive, false},
		{11, "便当盒", "artisan", "mascot_bento_overheat", FactionNeutral, DispositionPassive, false},
		{13, "妖精幻象-拉普尼", "hologram", "base_roaming_aura_neutral", FactionNeutral, DispositionDefensive, false},
		{14, "风纪委员 静流", "boss", "boss_heroine_phase1", FactionNPC, DispositionDefensive, false},
		{14, "守卫者 静流", "boss", "boss_heroine_phase2", FactionNPC, DispositionAggressive, false},
		{9, "思念体-蓝凝", "boss", "mascot_doll_interactive", FactionNeutral, DispositionPassive, true},
		{21, "黑色奪魂曲", "special", "mascot_bento_overheat", FactionNeutral, DispositionPassive, false},
		{21, "BorisX", "special", "boss_valkyrie_base", FactionNPC, DispositionAggressive, false},
		{22, "冴月麟MK-II", "special", "boss_deity_dormant", FactionNPC, DispositionDefensive, false},
		{24, "OGAS", "special", "boss_barrage_gunner", FactionNPC, DispositionAggressive, false},
		{26, "mtkkk", "special", "mascot_singer_broadcast", FactionNeutral, DispositionPassive, false},
		{25, "肥宅", "artisan", "merc_fodder_friendly", FactionFriendly, DispositionAggressive, false},
		{25, "彩虹独角兽", "artisan", "merc_elite_friendly", FactionFriendly, DispositionAggressive, false},
		{25, "FV4202", "artisan", "merc_hunter_friendly", FactionFriendly, DispositionAggressive, false},
		{25, "Chuck Norris", "artisan", "merc_boss_friendly", FactionFriendly, DispositionAggressive, false},
		{88, "SCP-173", "boss", "scp_hazard_base", FactionHostileAll, DispositionAggressive, false},
		{89, "高中生·白神", "special", "echo_puzzle_base", FactionNeutral, DispositionDefensive, true},
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	for _, tc := range cases {
		prof := w.resolveBlueprintProfile(&Actor{IsBot: true, NpcType: tc.npcType, Name: tc.name, Tier: tc.tier})
		if prof.ID != tc.wantID || prof.Faction != tc.wantFact || prof.Disposition != tc.wantDisp || prof.Interactive != tc.wantInt {
			t.Fatalf("(%d:%s) got id=%q fact=%q disp=%q int=%v, want id=%q fact=%q disp=%q int=%v",
				tc.npcType, tc.name, prof.ID, prof.Faction, prof.Disposition, prof.Interactive,
				tc.wantID, tc.wantFact, tc.wantDisp, tc.wantInt)
		}
	}
}

func TestT99CourierOrbitsAndVanishesIntoSmokeOnFirstHit(t *testing.T) {
	w := loadStep1TestWorld(t, "demo")
	pID := w.AddPlayerWithUser(961, "courier_rec", "m", 1)

	w.mu.Lock()
	defer w.mu.Unlock()

	p := w.actors[pID]
	p.MapID = 0
	p.X, p.Y = 40.0, 40.0
	w.humanActors = []*Actor{p}
	w.humanActorsSynced = true
	z := w.zones[0]
	origObs := z.Obstacles
	z.Obstacles = nil
	defer func() { z.Obstacles = origObs }()

	defs99 := w.npcDefsByType(99)
	if len(defs99) == 0 {
		t.Fatalf("expected type 99 definition")
	}
	courier := w.spawnNpcFromDef(0, defs99[0], 43.0, 40.0)
	if courier.Faction != FactionNeutral || courier.NPC.Disposition != DispositionPassive {
		t.Fatalf("expected T99 neutral/passive, got %q/%q", courier.Faction, courier.NPC.Disposition)
	}

	// Harmlessly orbits around player at ~3.0m instead of running away or attacking.
	w.driveBot(courier)
	if courier.LastInput.ActionBit != 0 {
		t.Fatalf("expected T99 never to attack, got actionBit=%d", courier.LastInput.ActionBit)
	}
	if math.Abs(courier.LastInput.MoveY) <= 0.05 {
		t.Fatalf("expected T99 to orbit tangentially around player at 3m, got move=(%v,%v)", courier.LastInput.MoveX, courier.LastInput.MoveY)
	}

	// First hit (even lethal 1-shot via resolveActorFatalLocked) produces white smoke + ground drops, NO corpse.
	itemsBefore := len(z.Items)
	smokesBefore := len(z.Smokes)
	corpsesBefore := len(z.Corpses)
	killsBefore := p.Kills
	courier.HP = 0
	evolved := w.resolveActorFatalLocked(ActorFatalRequest{
		Target:    courier,
		Killer:    p,
		Cause:     "combat",
		DeathCode: "death20",
		GrantKill: true,
	})
	if evolved {
		t.Fatalf("unexpected evolution for T99")
	}
	if _, alive := w.actors[courier.ID]; alive {
		t.Fatalf("expected T99 removed from world after hit")
	}
	if len(z.Smokes) != smokesBefore+1 || len(z.Items) <= itemsBefore || len(z.Corpses) != corpsesBefore || p.Kills != killsBefore {
		t.Fatalf("expected 1 smoke, dropped items, 0 corpses, 0 kill credit; smokes=%d/%d items=%d/%d corpses=%d/%d kills=%d/%d",
			len(z.Smokes), smokesBefore, len(z.Items), itemsBefore, len(z.Corpses), corpsesBefore, p.Kills, killsBefore)
	}
}

func TestT25FriendlyMercenaryTargetsHostileNPCNotPlayerOrNeutral(t *testing.T) {
	w := loadStep1TestWorld(t, "demo")
	pID := w.AddPlayerWithUser(962, "merc_friend", "m", 1)

	w.mu.Lock()
	defer w.mu.Unlock()

	p := w.actors[pID]
	p.MapID = 0
	p.X, p.Y = 40.0, 40.0
	z := w.zones[0]
	z.Obstacles = nil

	var mercDef = w.findNpcDef(25, "Chuck Norris")
	var mascotDef = w.findNpcDef(11, "便当盒")
	var foeDef = w.npcDefsByType(90)[0]
	if mercDef == nil || mascotDef == nil || foeDef == nil {
		t.Fatalf("missing test NPC defs")
	}
	merc := w.spawnNpcFromDef(0, mercDef, 42.0, 40.0)
	mascot := w.spawnNpcFromDef(0, mascotDef, 44.0, 40.0)
	foe := w.spawnNpcFromDef(0, foeDef, 49.0, 40.0)
	w.syncZoneIndexLocked(true)

	if merc.Faction != FactionFriendly {
		t.Fatalf("expected mercenary FactionFriendly, got %q", merc.Faction)
	}
	if v := w.toActorViewFor(p, merc, false); v.Relation != RelationFriendly {
		t.Fatalf("expected mercenary relation=friendly to player, got %q", v.Relation)
	}

	// Merc must ignore player & neutral mascot and lock onto hostile FactionNPC foe.
	target := w.scanNpcTargetLocked(z, merc, w.resolveActorAIProfile(merc), merc.NPC.Disposition, 0)
	if target == nil || target.ID != foe.ID {
		t.Fatalf("expected mercenary to target hostile NPC %d (skipping player %d & mascot %d), got %+v",
			foe.ID, p.ID, mascot.ID, target)
	}
}

func TestValkyrieRepulsionSingerBroadcastAndHeroineEvolutionProfile(t *testing.T) {
	w := loadStep1TestWorld(t, "demo")
	pID := w.AddPlayerWithUser(963, "vh_listener", "m", 1)

	w.mu.Lock()
	defer w.mu.Unlock()

	z := w.zones[0]
	z.Obstacles = nil

	// 1. Two T21 valkyries repel each other horizontally.
	v1 := w.spawnNpcFromDef(0, w.findNpcDef(21, "BorisX"), 40.0, 40.0)
	v2 := w.spawnNpcFromDef(0, w.findNpcDef(21, "Renamon"), 45.0, 40.0)
	w.syncZoneIndexLocked(true)
	rx, _ := w.computeNpcSameTierRepelLocked(z, v1, w.resolveActorAIProfile(v1).Patrol.RepelSameTierRadiusM)
	if rx >= -0.05 {
		t.Fatalf("expected valkyrie v1 at x=40 to be repelled westward (-X) away from v2 at x=45, got rx=%v", rx)
	}
	_ = v2

	// 2. T26 mtkkk broadcasts singing lines while wandering.
	singer := w.spawnNpcFromDef(0, w.findNpcDef(26, "mtkkk"), 50.0, 50.0)
	singer.NPC.CustomVars["broadcastCD"] = 0.01
	prevLogs := len(w.logs[pID])
	w.driveBot(singer)
	heard := false
	for _, ev := range w.logs[pID][prevLogs:] {
		if ev.Sender == "mtkkk" && strings.Contains(ev.Text, "♪") {
			heard = true
			break
		}
	}
	if !heard {
		t.Fatalf("expected mtkkk wander broadcast chat, logs=%+v", w.logs[pID][prevLogs:])
	}

	// 3. T14 Phase-1 heroine evolves and switches blueprint profile to boss_heroine_phase2.
	hDef := w.findNpcDef(14, "风纪委员 静流")
	h := w.spawnNpcFromDef(0, hDef, 30.0, 30.0)
	if h.NPC.ProfileID != "boss_heroine_phase1" || h.NPC.Disposition != DispositionDefensive {
		t.Fatalf("expected Phase-1 heroine profile defensive, got %q/%q", h.NPC.ProfileID, h.NPC.Disposition)
	}
	if !w.tryEvolveHeroineWithKiller(h, "tester") {
		t.Fatalf("expected Phase-1 heroine evolution")
	}
	if h.NPC.ProfileID != "boss_heroine_phase2" || h.NPC.Disposition != DispositionAggressive {
		t.Fatalf("expected Phase-2 evolved heroine profile aggressive, got %q/%q", h.NPC.ProfileID, h.NPC.Disposition)
	}
}
