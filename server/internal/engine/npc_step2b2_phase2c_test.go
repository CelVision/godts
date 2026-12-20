package engine

import (
	"testing"

	"dts2d/internal/config"
)

func TestCornerPathingNavigatesAroundWall(t *testing.T) {
	w := loadStep1TestWorld(t, "demo")
	w.mu.Lock()
	defer w.mu.Unlock()

	z := w.zones[0]
	origObs := z.Obstacles
	defer func() { z.Obstacles = origObs; z.RebuildStaticCaches() }()
	// Vertical wall blocking direct line from (35,40) to (47,40).
	z.Obstacles = []config.RectObstacle{
		{ID: "l_wall", Kind: "wall", X: 40.0, Y: 34.0, W: 1.5, H: 12.0},
	}
	z.RebuildStaticCaches()

	bot := w.spawnNpcFromDef(0, w.npcDefsByType(90)[0], 35.0, 40.0)
	wx, wy, detoured := w.computeCornerWaypointLocked(z, bot, 47.0, 40.0, Dt)
	if !detoured {
		t.Fatalf("expected corner pathing detour around blocking wall")
	}
	if wx == 47.0 && wy == 40.0 {
		t.Fatalf("expected waypoint distinct from blocked goal")
	}
}

func TestSurvivorMobWaveOrbsAndAcousticPing(t *testing.T) {
	w := loadStep1TestWorld(t, "demo")
	pID := w.AddPlayerWithUser(1240, "wave_farmer", "m", 1)

	w.mu.Lock()
	defer w.mu.Unlock()

	z := w.zones[0]
	z.Obstacles = nil
	p := w.actors[pID]
	p.MapID = 0
	p.X, p.Y = 40.0, 40.0
	p.Exp = 0
	p.Money = 0

	pingsBefore := len(z.SoundPings)
	spawned := w.TriggerMobWaveLocked(0, 5, 42.0, 40.0)
	if spawned != 5 {
		t.Fatalf("expected 5 wave minions spawned, got %d", spawned)
	}
	if len(z.SoundPings) != pingsBefore+1 || z.SoundPings[len(z.SoundPings)-1].Kind != "horde_noise" {
		t.Fatalf("expected horde_noise ping on wave spawn")
	}

	// Kill one wave mob -> skips corpse spam and drops magnetic xp_orb + gold_orb.
	var waveMob *Actor
	for _, a := range w.actors {
		if a.IsBot && isWaveMobActor(a) {
			waveMob = a
			break
		}
	}
	if waveMob == nil {
		t.Fatalf("expected spawned wave mob")
	}
	waveMob.X, waveMob.Y = 41.2, 40.0
	corpsesBefore := len(z.Corpses)
	waveMob.HP = 0
	w.resolveActorFatalLocked(ActorFatalRequest{Target: waveMob, Killer: p, Cause: "combat", DeathCode: "death20", GrantKill: true})
	if len(z.Corpses) != corpsesBefore {
		t.Fatalf("expected wave mob to skip corpse spam")
	}
	xpCount, goldCount := 0, 0
	for _, gi := range z.Items {
		if gi.Tier == OrbTierXP {
			xpCount++
		} else if gi.Tier == OrbTierGold {
			goldCount++
		}
	}
	if xpCount == 0 || goldCount == 0 {
		t.Fatalf("expected xp_orb and gold_orb dropped, got xp=%d gold=%d", xpCount, goldCount)
	}

	w.syncZoneIndexLocked(true)
	for i := 0; i < 15; i++ {
		w.stepMagneticOrbsLocked(z)
	}
	if p.Exp <= 0 || p.Money <= 0 {
		t.Fatalf("expected magnetic orbs absorbed into Exp/Money, got exp=%d money=%d", p.Exp, p.Money)
	}

	// Regular (non-wave) minion NPC must spawn a corpse carrying its real Money and MUST NOT drop XP/gold orbs.
	normalDefs := w.npcDefsByType(90)
	if len(normalDefs) == 0 {
		t.Fatalf("expected T90 minion definitions")
	}
	normalNpc := w.spawnNpcFromDef(0, normalDefs[0], 43.0, 40.0)
	if normalNpc == nil {
		t.Fatalf("expected normal T90 minion spawned")
	}
	xpBefore, goldBefore := 0, 0
	for _, gi := range z.Items {
		if gi.Tier == OrbTierXP {
			xpBefore++
		} else if gi.Tier == OrbTierGold {
			goldBefore++
		}
	}
	corpsesBefore = len(z.Corpses)
	normalNpc.HP = 0
	w.resolveActorFatalLocked(ActorFatalRequest{Target: normalNpc, Killer: p, Cause: "combat", DeathCode: "death20", GrantKill: true})
	if len(z.Corpses) != corpsesBefore+1 {
		t.Fatalf("expected normal NPC kill to spawn corpse (%d -> %d)", corpsesBefore, len(z.Corpses))
	}
	xpAfter, goldAfter := 0, 0
	for _, gi := range z.Items {
		if gi.Tier == OrbTierXP {
			xpAfter++
		} else if gi.Tier == OrbTierGold {
			goldAfter++
		}
	}
	if xpAfter != xpBefore || goldAfter != goldBefore {
		t.Fatalf("normal NPC must not drop conflicting xp/gold orbs (xp %d->%d, gold %d->%d)", xpBefore, xpAfter, goldBefore, goldAfter)
	}
}

func TestDataDrivenMultiStageEvolutionAndBossSequences(t *testing.T) {
	w := loadStep1TestWorld(t, "demo")
	pID := w.AddPlayerWithUser(1241, "boss_tester", "m", 1)

	w.mu.Lock()
	defer w.mu.Unlock()

	z := w.zones[0]
	z.Obstacles = nil
	p := w.actors[pID]
	p.MapID = 0
	p.X, p.Y = 48.0, 40.0

	// 1. Dark Force larva evolves into Dark Force raid boss.
	dfLarva := w.findNpcDef(12, "Dark Force幼体")
	if dfLarva == nil {
		t.Fatalf("expected Dark Force幼体 def")
	}
	df := w.spawnNpcFromDef(0, dfLarva, 40.0, 40.0)
	if !w.tryEvolveNpcWithKiller(df, p.Name) {
		t.Fatalf("expected Dark Force larva evolution")
	}
	if df.Name != "Dark Force" || df.MaxHP < 20000 {
		t.Fatalf("unexpected Dark Force evolved state: name=%q maxHP=%d", df.Name, df.MaxHP)
	}

	// 2. Boss sequence flips to phase 2 at <=50% HP, emits telegraph, and spawns GroundHazard after windup.
	redDef := w.findNpcDef(1, "红暮-自动托管")
	red := w.spawnNpcFromDef(0, redDef, 40.0, 40.0)
	red.HP = red.MaxHP / 2
	prof := w.resolveActorAIProfile(red)
	w.syncZoneIndexLocked(true)

	slashesBefore := len(z.Slashes)
	if !w.stepBossSequenceLocked(z, red, p, prof, Dt) {
		t.Fatalf("expected crimson auto boss to initiate lobbed_volley sequence")
	}
	if red.NPC.BossPhase != 2 {
		t.Fatalf("expected BossPhase=2 at <=50%% HP, got %d", red.NPC.BossPhase)
	}
	if len(z.Slashes) <= slashesBefore {
		t.Fatalf("expected telegraph SlashFX emitted during windup")
	}
	// Advance past windup -> spawns burning ground hazard.
	w.stepBossSequenceLocked(z, red, p, prof, 1.0)
	if len(z.Hazards) == 0 {
		t.Fatalf("expected fire GroundHazard spawned after crimson_phlogiston_volley finishes windup")
	}
	w.stepGroundHazardsLocked(z)
}
