package engine

import (
	"math"
	"strings"
	"testing"

	"dts2d/internal/config"
)

func TestModularSkillAndTitlePureJudges(t *testing.T) {
	t.Run("JudgeShieldAbsorb", func(t *testing.T) {
		abs, remSh, remDmg := JudgeShieldAbsorb(200, 120, false)
		if abs != 120 || remSh != 80 || remDmg != 0 {
			t.Fatalf("normal shield: got (%d,%d,%d)", abs, remSh, remDmg)
		}
		absE, remShE, remDmgE := JudgeShieldAbsorb(200, 120, true)
		if absE != 100 || remShE != 0 || remDmgE != 20 {
			t.Fatalf("electric 2x drain: expected (100,0,20), got (%d,%d,%d)", absE, remShE, remDmgE)
		}
	})

	t.Run("JudgeExtendedPassivesAndTriggers", func(t *testing.T) {
		if got := JudgeC8ExpertBonus(4); math.Abs(got-0.50) > 1e-6 {
			t.Fatalf("c8_expert lv4 expected 0.50, got %v", got)
		}
		hits, pct := JudgeC8InfiltProc(6)
		if hits != 3 || pct != 60 {
			t.Fatalf("c8_infilt lv6 expected (3,60), got (%d,%d)", hits, pct)
		}
		mult, ev := JudgeC10InsightBonus(4, 200, 100)
		if mult <= 1.2 || ev <= 15 {
			t.Fatalf("c10_insight lv4 advantage expected >1.2/>15, got (%v,%v)", mult, ev)
		}
		if q := JudgeC13QuickChance(4, true, true); q != 65 {
			t.Fatalf("c13_quick expected 65%%, got %d%%", q)
		}
		if JudgeRedMatchShieldMult("WK", "WG") != 0.20 || JudgeRedMatchShieldMult("WK", "WK") != 1.0 {
			t.Fatal("JudgeRedMatchShieldMult mismatch")
		}
		if !JudgeNpcSkillTriggerReady(config.SkillAITriggerDef{CDSec: 5, MinRangeM: 2, MaxRangeM: 15, HPPctMax: 0.8}, 0, 10, 0.5, 0) {
			t.Fatal("expected ready trigger")
		}
		if JudgeNpcSkillTriggerReady(config.SkillAITriggerDef{UseRage: true, RageCost: 40}, 0, 5, 1.0, 10) {
			t.Fatal("expected useRage trigger blocked at 10 rage")
		}
	})

	t.Run("JudgeTitles", func(t *testing.T) {
		plan := ParseTitleEntryBonus(map[string]any{
			"wk":      "[:+=:]50",
			"money":   3210,
			"wep":     "『寻星勇者』",
			"wepk":    "WK",
			"wepe":    90,
			"weps":    35,
			"wepsk":   "d",
			"clbpara": map[string]any{"cheater": 1},
		})
		if plan.ProfDeltas["WK"] != 50 || plan.MoneyDelta != 3210 || !plan.Cheater || plan.Equip["weapon"].Name != "『寻星勇者』" {
			t.Fatalf("unexpected parsed title plan: %+v", plan)
		}
		if got := JudgeTitleShopDiscountPrice(100, true); got != 95 {
			t.Fatalf("haggle discount expected 95, got %d", got)
		}
		if got := JudgeTitleCorpseLootSec(0.8, true); math.Abs(got-0.6) > 1e-6 {
			t.Fatalf("corpse speed expected 0.6, got %v", got)
		}
	})
}

func TestModularSkillsLeakageCrossWeaponEvolutionAndExclusives(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 20261219, "quick")
	z := w.zones[w.zoneOrder[0]]

	// 1. Zero bot passive leakage: T90 holding WP must NOT gain c1_def.
	minionDef := &config.NpcDef{
		ID: 9901, TypeID: 90, Name: "测试杂兵", Club: 0,
		Stats:     config.NpcStats{HP: 300, MaxHP: 300, Att: 30, Def: 20, Level: 20},
		AIProfile: config.NpcAIProfile{Tier: "minion"},
		Equipment: config.NpcEquipment{Weapon: &config.ItemSpec{Name: "重锤", Kind: "WP", Effect: 500, Stack: 50}},
	}
	minion := w.spawnNpcFromDef(z.Meta.ID, minionDef, 10, 10)
	if minion.ClubID != 0 || minion.HasSkill("c1_def") || calcClub1WeaponDef(minion) != 0 {
		t.Fatalf("expected T90 WP minion to have zero club passive leakage, club=%d c1_def=%v bonus=%d",
			minion.ClubID, minion.HasSkill("c1_def"), calcClub1WeaponDef(minion))
	}

	// 2. Cross-weapon NPC skill fix: ■ (Club 9, c9_spirit Lv3) holding WP still owns c9_spirit.
	glitchDef := w.findNpcDef(4, "■")
	if glitchDef != nil {
		glitch := w.spawnNpcFromDef(z.Meta.ID, glitchDef, 12, 12)
		if glitch.ClubID != 9 || !glitch.HasSkill("c9_spirit") || glitch.SkillLevel("c9_spirit") != 3 {
			t.Fatalf("expected ■ to keep Club=9 and c9_spirit Lv3, got club=%d has=%v lv=%d",
				glitch.ClubID, glitch.HasSkill("c9_spirit"), glitch.SkillLevel("c9_spirit"))
		}
	}

	// 3. Evolution reloads skills: 讲解员 梦美 -> 战斗模式 梦美 gains c4_sniper + c4_break.
	yumemiDef := w.findNpcDef(14, "讲解员 梦美")
	if yumemiDef != nil {
		yumemi := w.spawnNpcFromDef(z.Meta.ID, yumemiDef, 14, 14)
		if !w.tryEvolveNpcWithKiller(yumemi, "tester") {
			t.Fatal("expected 讲解员 梦美 to evolve")
		}
		if !yumemi.HasSkill("c4_sniper") || !yumemi.HasSkill("c4_break") {
			t.Fatalf("expected evolved 战斗模式 梦美 to load c4_sniper & c4_break, got %+v", yumemi.Skills.GrantedList)
		}
	}

	// 4. Runtime shield absorption, red match shield, stealth mine trail & NPC AI skill driver.
	pid := w.AddPlayer("skillTester", "m_1.gif", 4)
	p := w.actors[pid]
	p.MapID = z.Meta.ID
	p.X, p.Y = 20, 20
	p.Equipment["weapon"] = &config.ItemSpec{Name: "测试步枪", Kind: "WG", Effect: 120, Stack: 30}

	bossDef := &config.NpcDef{
		ID: 9902, TypeID: 19, Name: "测试双模Boss", Club: 98,
		Stats:     config.NpcStats{HP: 5000, MaxHP: 5000, Att: 100, Def: 80, Level: 50},
		AIProfile: config.NpcAIProfile{Tier: "boss"},
		Equipment: config.NpcEquipment{Weapon: &config.ItemSpec{Name: "太刀", Kind: "WK", Effect: 120, Stack: -1}},
		Inventory: []config.ItemSpec{{Name: "备用步枪", Kind: "WG", Effect: 140, Stack: 30}},
		Skills: []config.NpcSkillGrant{
			{ID: "buff_shield", Params: map[string]any{"svar": 300}},
			{ID: "npc_red_match_shield"},
			{ID: "npc_blue_minewall"},
			{ID: "npc_stealth_mine_trail"},
			{ID: "npc_direct_death_shot"},
			{ID: "npc_wep_swap"},
		},
	}
	boss := w.spawnNpcFromDef(z.Meta.ID, bossDef, 26, 20)
	if boss.ShieldHP() != 300 || !boss.HasSkill("npc_red_match_shield") {
		t.Fatalf("expected boss shield=300 and npc_red_match_shield, got sh=%d", boss.ShieldHP())
	}

	// Mismatched weapon (WG vs WK) triggers 80% cut tag AND emits defensive smoke cloud once (10s CD).
	smokesBefore := len(z.Smokes)
	outMis := w.ResolveCombatHit(p, boss, CombatOpts{WeaponKey: "WG", DmgMult: 1.0})
	foundTag := false
	for _, tg := range outMis.Tags {
		if strings.Contains(tg, "护盾抗性-80%") {
			foundTag = true
			break
		}
	}
	if !foundTag {
		t.Fatalf("expected npc_red_match_shield tag on mismatched weapon, got tags=%+v", outMis.Tags)
	}
	if len(z.Smokes) != smokesBefore+1 {
		t.Fatalf("expected npc_stealth_mine_trail to emit 1 smoke cloud on first hit, before=%d after=%d", smokesBefore, len(z.Smokes))
	}
	// Second immediate hit must respect 10s CD (no extra smoke cloud).
	w.provokeNpcLocked(boss, p)
	if len(z.Smokes) != smokesBefore+1 {
		t.Fatalf("expected npc_stealth_mine_trail smoke 10s CD to block immediate repeat, got %d", len(z.Smokes)-smokesBefore)
	}

	// E-10 fix: wg_roll grants true dodge i-frames; wp_brawler_guard grants windup stun immunity.
	p.RollLeft = 0.20
	outRoll := w.ResolveCombatHit(boss, p, CombatOpts{WeaponKey: "WK", DmgMult: 1.0})
	if !outRoll.Nullified {
		t.Fatalf("expected wg_roll i-frames to nullify hit, got %+v", outRoll)
	}
	p.RollLeft = 0
	p1 := w.AddPlayer("brawler", "m_1.gif", 1)
	brawler := w.actors[p1]
	brawler.AttackWindup = 0.2
	if !isActorSuperArmored(brawler) {
		t.Fatal("expected wp_brawler_guard super armor active during AttackWindup")
	}

	// NPC AI driver starts telegraph windup with warn_kanji for npc_direct_death_shot.
	boss.Skills.Entries["npc_blue_minewall"].CDLeft = 99
	boss.Skills.Entries["npc_wep_swap"].CDLeft = 99
	boss.Skills.Entries["npc_stealth_mine_trail"].CDLeft = 99
	slashesBefore := len(z.Slashes)
	if !w.stepNpcSkillDriverLocked(z, boss, p, Dt) {
		t.Fatal("expected stepNpcSkillDriverLocked to start npc_direct_death_shot windup")
	}
	sawWarn := false
	for _, sl := range z.Slashes[slashesBefore:] {
		if sl.Kind == "warn_kanji" {
			sawWarn = true
			break
		}
	}
	if !sawWarn {
		t.Fatal("expected npc_direct_death_shot telegraph to emit warn_kanji")
	}

	// Weapon swap picks WG rifle over WK sword when target has K defense.
	p.Equipment["body"] = &config.ItemSpec{Name: "抗斩甲", Kind: "DB", Effect: 50, Stack: 50, Flags: []string{"K"}}
	w.executeNpcWeaponSwapLocked(boss, p)
	if boss.Equipment["weapon"] == nil || boss.Equipment["weapon"].Kind != "WG" {
		t.Fatalf("expected npc_wep_swap to swap to WG rifle avoiding K def, got %+v", boss.Equipment["weapon"])
	}
}

func TestAccountTitlesEntryBonusSkillsAndZBCards(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 20261220, "quick")

	// 1. Title ID 0 (参展者): equips 二次元漫展背包 + title_aura_banner.
	p0 := w.AddPlayer("t0", "f_0.gif", 0)
	w.ApplyPlayerTitle(p0, 0, true)
	a0 := w.actors[p0]
	if a0.Player.ActiveTitleID != 0 || !a0.HasSkill("title_aura_banner") {
		t.Fatalf("expected title 0 applied with title_aura_banner, id=%d", a0.Player.ActiveTitleID)
	}
	if a0.Equipment["body"] == nil || a0.Equipment["body"].Name != "二次元漫展背包" {
		t.Fatalf("expected 二次元漫展背包 from title 0 entryBonus, got %+v", a0.Equipment["body"])
	}

	// 2. Title ID 11 (寻星者): +50 WK, 『寻星勇者』, title_sense_boost (+2.0m item sense).
	p11 := w.AddPlayer("t11", "m_1.gif", 0)
	baseWK := w.actors[p11].Proficiencies["WK"]
	w.ApplyPlayerTitle(p11, 11, true)
	a11 := w.actors[p11]
	if a11.Proficiencies["WK"] != baseWK+50 || a11.Equipment["weapon"].Name != "『寻星勇者』" || !a11.HasSkill("title_sense_boost") {
		t.Fatalf("unexpected title 11 perks: WK=%d wep=%+v sense=%v", a11.Proficiencies["WK"], a11.Equipment["weapon"], a11.HasSkill("title_sense_boost"))
	}
	if r := w.actorItemSenseM(a11, 5.0); math.Abs(r-7.0) > 1e-6 {
		t.Fatalf("expected +2.0m item sense from title_sense_boost, got %v", r)
	}

	// 3. Title ID 69 (奇迹的篝火): grants title_dice_sight.
	p69 := w.AddPlayer("t69", "f_0.gif", 0)
	w.ApplyPlayerTitle(p69, 69, true)
	if !w.actors[p69].HasSkill("title_dice_sight") {
		t.Fatal("expected title 69 to grant title_dice_sight")
	}

	// 4. TitlePerksEnabled=false suppresses entryBonus while keeping title display.
	w.Match.Rules.TitlePerksEnabled = false
	pOff := w.AddPlayer("tOff", "f_0.gif", 0)
	baseWKOff := w.actors[pOff].Proficiencies["WK"]
	w.ApplyPlayerTitle(pOff, 11, true)
	if w.actors[pOff].Proficiencies["WK"] != baseWKOff {
		t.Fatal("expected TitlePerksEnabled=false to suppress entryBonus WK delta")
	}

	// 5. ZB club card mounts base club when ClubID == 0.
	pZB := w.AddPlayer("zbUser", "f_0.gif", 0)
	aZB := w.actors[pZB]
	card := config.ItemSpec{Name: "「街头霸王」称号卡", Kind: "ZB", Effect: 1, Stack: 1}
	_ = card.Compile()
	aZB.Inventory = []config.ItemSpec{card}
	w.UseBagSlotWithTarget(pZB, 2, 0, "")
	if aZB.ClubID != 1 || !aZB.HasSkill("c1_def") {
		t.Fatalf("expected ZB card to mount Club 1 and grant c1_def, club=%d has=%v", aZB.ClubID, aZB.HasSkill("c1_def"))
	}
}
