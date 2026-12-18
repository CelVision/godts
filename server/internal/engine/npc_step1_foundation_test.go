package engine

import (
	"path/filepath"
	"strings"
	"testing"

	"dts2d/internal/config"
)

func loadStep1TestWorld(t *testing.T, mode string) *SimWorld {
	t.Helper()
	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	return NewSimWorldWithMode(gd, 20261219, mode)
}

func TestJudgeAreCombatAlliesTable(t *testing.T) {
	cases := []struct {
		name     string
		aID      uint64
		aBot     bool
		aTeam    string
		aFaction string
		bID      uint64
		bBot     bool
		bTeam    string
		bFaction string
		want     bool
	}{
		{"same_actor_returns_false_for_explicit_self_rules", 1, false, "", "", 1, false, "", "", false},
		{"human_ffa_unaffiliated_hostile", 1, false, "", "", 2, false, "", "", false},
		{"human_same_team_allies", 1, false, "t1", "", 2, false, "t1", "", true},
		{"human_diff_team_hostile", 1, false, "t1", "", 2, false, "t2", "", false},
		{"bot_default_faction_allies", 10, true, "", "", 11, true, "", "", true},
		{"bot_explicit_npc_allies", 10, true, "", FactionNPC, 11, true, "", "", true},
		{"human_vs_bot_hostile", 1, false, "", "", 10, true, "", "", false},
		{"player_summon_same_team_allies", 1, false, "t9", "", 10, true, "t9", "summon", true},
		{"hostile_all_bot_vs_npc_hostile", 10, true, "", FactionHostileAll, 11, true, "", FactionNPC, false},
		{"hostile_all_vs_hostile_all_hostile", 10, true, "", FactionHostileAll, 11, true, "", FactionHostileAll, false},
		{"hostile_all_vs_player_hostile", 1, false, "", FactionPlayer, 10, true, "", FactionHostileAll, false},
		{"custom_same_faction_allies", 10, true, "", "scp", 11, true, "", "scp", true},
		{"custom_diff_faction_hostile", 10, true, "", "scp", 11, true, "", FactionNPC, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := JudgeAreCombatAllies(tc.aID, tc.aBot, tc.aTeam, tc.aFaction, tc.bID, tc.bBot, tc.bTeam, tc.bFaction)
			if got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestNPCFriendlyFireBlockedAndHostileAllAllowed(t *testing.T) {
	w := loadStep1TestWorld(t, "demo")
	w.mu.Lock()
	defer w.mu.Unlock()

	var botA, botB *Actor
	for _, a := range w.actors {
		if a.IsBot && a.Alive && a.MapID == 0 {
			if botA == nil {
				botA = a
			} else if botB == nil {
				botB = a
				break
			}
		}
	}
	if botA == nil || botB == nil {
		t.Fatalf("expected at least 2 NPCs on map 0")
	}

	// Default spawned bots share FactionNPC and must not damage or aggro each other.
	hpBefore := botB.HP
	out := w.ResolveCombatHit(botA, botB, CombatOpts{WeaponKey: "WK", DmgMult: 1.0, TrueDmg: 50, SourceLabel: "友伤测试"})
	if !out.Skipped {
		t.Fatalf("expected NPC->NPC combat hit to be skipped, got %+v", out)
	}
	if botB.HP != hpBefore {
		t.Fatalf("expected botB HP unchanged (%d), got %d", hpBefore, botB.HP)
	}
	if botB.NPC != nil && botB.NPC.AggroTargetID != 0 {
		t.Fatalf("expected botB AggroTargetID=0 after skipped ally hit, got %d", botB.NPC.AggroTargetID)
	}

	// Setting hostile_all overrides alliance cleanly for rogue/SCP templates.
	botA.Faction = FactionHostileAll
	outHostile := w.ResolveCombatHit(botA, botB, CombatOpts{WeaponKey: "WK", DmgMult: 1.0, TrueDmg: 30, SourceLabel: "敌对阵营测试"})
	if outHostile.Skipped || botB.HP >= hpBefore {
		t.Fatalf("expected hostile_all botA to damage botB, skipped=%v hp=%d->%d", outHostile.Skipped, hpBefore, botB.HP)
	}
}

func TestTrapKillHeroinePhase1EvolvesWithoutDeletionOrCorpse(t *testing.T) {
	w := loadStep1TestWorld(t, "quick")
	playerID := w.AddPlayerWithUser(901, "陷阱测试者", "m_0.gif", 4)
	w.mu.Lock()
	defer w.mu.Unlock()

	player := w.actors[playerID]
	z := w.zones[player.MapID]
	heroDef := w.findNpcDef(14, "风纪委员 静流")
	if heroDef == nil {
		t.Fatalf("missing Phase-1 heroine definition")
	}
	hero := w.spawnNpcFromDef(player.MapID, heroDef, player.X+1.0, player.Y)
	hero.HP = 100
	corpsesBefore := len(z.Corpses)
	killsBefore := player.Kills

	z.Traps[777001] = &Trap{
		ID:        777001,
		OwnerID:   player.ID,
		OwnerName: player.Name,
		Name:      "必杀测试地雷",
		Kind:      "TOc",
		Effect:    9999,
		X:         hero.X,
		Y:         hero.Y,
		RadiusM:   TrapTriggerRadiusM,
	}

	w.stepTrapsLocked(hero, z)

	// Must remain alive in w.actors as Phase-2 evolved heroine.
	live, ok := w.actors[hero.ID]
	if !ok || live == nil || !live.Alive {
		t.Fatalf("expected evolved Phase-2 heroine to remain alive in w.actors (ok=%v)", ok)
	}
	if !live.Evolved || live.NPC == nil || live.NPC.BossPhase != 2 {
		t.Fatalf("expected Evolved=true and BossPhase=2, got evolved=%v npc=%+v", live.Evolved, live.NPC)
	}
	if live.HP != 1280 || live.MaxHP != 1280 {
		t.Fatalf("expected Phase-2 HP=1280/1280, got %d/%d", live.HP, live.MaxHP)
	}
	if len(z.Corpses) != corpsesBefore {
		t.Fatalf("Phase-1 evolution must not spawn corpse: before=%d after=%d", corpsesBefore, len(z.Corpses))
	}
	if player.Kills != killsBefore {
		t.Fatalf("Phase-1 evolution must not credit kill: before=%d after=%d", killsBefore, player.Kills)
	}
	if live.NPC.AggroTargetID != player.ID || live.NPC.AggroTimer <= 0 {
		t.Fatalf("expected evolved heroine to aggro trap owner %d, got target=%d timer=%.2f", player.ID, live.NPC.AggroTargetID, live.NPC.AggroTimer)
	}
	if live.TrapImmuneLeft <= 0 {
		t.Fatalf("expected NPC TrapImmuneLeft > 0 after triggering trap")
	}
}

func TestTrapNonLethalSetsAggroAndGrantsImmunity(t *testing.T) {
	w := loadStep1TestWorld(t, "quick")
	playerID := w.AddPlayerWithUser(902, "引雷手", "f_0.gif", 3)
	w.mu.Lock()
	defer w.mu.Unlock()

	player := w.actors[playerID]
	z := w.zones[player.MapID]
	npcDef := w.npcDefsByType(90)[0]
	bot := w.spawnNpcFromDef(player.MapID, npcDef, player.X+1.5, player.Y)
	bot.HP = 500
	bot.MaxHP = 500

	// Two overlapping player traps: only one must trigger due to TrapImmuneLeft.
	trapsBefore := len(z.Traps)
	for i := 0; i < 2; i++ {
		tid := uint64(888000 + i)
		z.Traps[tid] = &Trap{
			ID:        tid,
			OwnerID:   player.ID,
			OwnerName: player.Name,
			Name:      "测试雷",
			Kind:      "TO8",
			Effect:    40,
			X:         bot.X,
			Y:         bot.Y,
			RadiusM:   TrapTriggerRadiusM,
		}
	}

	w.stepTrapsLocked(bot, z)
	if len(z.Traps) != trapsBefore+1 {
		t.Fatalf("expected exactly 1 trap consumed (before=%d after=%d)", trapsBefore+2, len(z.Traps))
	}
	if bot.TrapImmuneLeft <= 0 {
		t.Fatalf("expected bot.TrapImmuneLeft > 0 after trigger")
	}
	// Second immediate step must be blocked by TrapImmuneLeft.
	w.stepTrapsLocked(bot, z)
	if len(z.Traps) != trapsBefore+1 {
		t.Fatalf("second overlapping trap should be blocked by TrapImmuneLeft (want=%d got=%d)", trapsBefore+1, len(z.Traps))
	}

	// Ensure a non-evaded TO8 hit deterministically verifies aggro assignment.
	for attempt := 0; attempt < 30 && bot.HP == 500; attempt++ {
		bot.TrapImmuneLeft = 0
		tid := uint64(889000 + attempt)
		z.Traps[tid] = &Trap{
			ID:        tid,
			OwnerID:   player.ID,
			OwnerName: player.Name,
			Name:      "引仇雷",
			Kind:      "TO8",
			Effect:    40,
			X:         bot.X,
			Y:         bot.Y,
			RadiusM:   TrapTriggerRadiusM,
		}
		w.stepTrapsLocked(bot, z)
	}
	if bot.HP >= 500 {
		t.Fatalf("expected at least one TO8 trap to damage bot")
	}
	if bot.NPC.AggroTargetID != player.ID || bot.NPC.AggroTimer <= 0 {
		t.Fatalf("expected surviving NPC damaged by trap to aggro owner %d, got target=%d timer=%.2f", player.ID, bot.NPC.AggroTargetID, bot.NPC.AggroTimer)
	}
}

func TestTrapKillRedSetsStoryRdownFlag(t *testing.T) {
	w := loadStep1TestWorld(t, "quick")
	playerID := w.AddPlayerWithUser(903, "红杀猎人", "m_1.gif", 4)
	w.mu.Lock()
	defer w.mu.Unlock()

	player := w.actors[playerID]
	z := w.zones[player.MapID]
	redDef := w.findNpcDef(1, "红暮-自动托管")
	if redDef == nil {
		t.Fatalf("missing 红暮-自动托管")
	}
	red := w.spawnNpcFromDef(player.MapID, redDef, player.X+1.0, player.Y)
	red.HP = 50
	z.Traps[999001] = &Trap{
		ID:        999001,
		OwnerID:   player.ID,
		OwnerName: player.Name,
		Name:      "弑神雷",
		Kind:      "TOc",
		Effect:    9999,
		X:         red.X,
		Y:         red.Y,
		RadiusM:   TrapTriggerRadiusM,
	}

	w.stepTrapsLocked(red, z)

	if _, exists := w.actors[red.ID]; exists {
		t.Fatalf("expected defeated 红暮 to be removed from w.actors")
	}
	if !w.Match.RedDefeated || w.Match.RedDefeatedBy != player.Name {
		t.Fatalf("expected RedDefeated=true by %s, got %v/%s", player.Name, w.Match.RedDefeated, w.Match.RedDefeatedBy)
	}
	if player.Kills != 1 {
		t.Fatalf("expected player.Kills=1, got %d", player.Kills)
	}
	sawStory := false
	for _, ev := range w.newsFeed {
		if strings.Contains(ev.Text, "红暮") && (strings.Contains(ev.Text, "战况快报") || strings.Contains(ev.Kind, "story") || strings.Contains(ev.Kind, "kill")) {
			sawStory = true
			break
		}
	}
	if !sawStory {
		t.Fatalf("expected trap kill news for 红暮")
	}
	rDown, _ := w.bossDownStateFlagsLocked()
	if !rDown {
		t.Fatalf("expected bossDownStateFlagsLocked rDown=true after trap kill")
	}
}
