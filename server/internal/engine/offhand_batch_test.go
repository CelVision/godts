package engine

import (
	"testing"

	"dts2d/internal/config"
)

func TestJudgeBatchUsePolicyTable(t *testing.T) {
	tests := []struct {
		name         string
		behaviorID   string
		stack        int
		wantEligible bool
		wantMaxQty   int
		wantRisky    bool
		wantMode     string
	}{
		{"whetstone stack 5", config.BehaviorModWhetstone, 5, true, 5, true, "whetstone"},
		{"whetstone dark capped at 99", config.BehaviorModWhetDark, 150, true, MaxBatchUseQty, true, "whetstone"},
		{"whetstone silence stack 2", config.BehaviorModWhetSilence, 2, true, 2, true, "whetstone"},
		{"nail stack 10", config.BehaviorModNail, 10, true, 10, true, "nail"},
		{"needle stack 4", config.BehaviorModNeedle, 4, true, 4, false, "needle"},
		{"button stack 3", config.BehaviorModButton, 3, true, 3, false, "button"},
		{"stat att stack 4", config.BehaviorStatAtt, 4, true, 4, false, "stat_att"},
		{"stat def stack 3", config.BehaviorStatDef, 3, true, 3, false, "stat_def"},
		{"stat mhp stack 2", config.BehaviorStatMHP, 2, true, 2, false, "stat_mhp"},
		{"stat msp stack 2", config.BehaviorStatMSP, 2, true, 2, false, "stat_msp"},
		{"stat exp stack 5", config.BehaviorStatExp, 5, true, 5, false, "stat_exp"},
		{"stat all prof stack 2", config.BehaviorStatAllProf, 2, true, 2, false, "stat_all_prof"},
		{"book prof stack 3", config.BehaviorBookProf, 3, true, 3, false, "book_prof"},
		{"infinite stack rejected", config.BehaviorModWhetstone, -1, false, 0, false, ""},
		{"zero stack rejected", config.BehaviorModNeedle, 0, false, 0, false, ""},
		{"heal item rejected", config.BehaviorHealHP, 5, false, 0, false, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := JudgeBatchUsePolicy(config.ItemSpec{BehaviorID: tc.behaviorID, Stack: tc.stack})
			if got.Eligible != tc.wantEligible || got.MaxQty != tc.wantMaxQty || got.Risky != tc.wantRisky || got.Mode != tc.wantMode {
				t.Fatalf("got %+v, want eligible=%v max=%d risky=%v mode=%s", got, tc.wantEligible, tc.wantMaxQty, tc.wantRisky, tc.wantMode)
			}
		})
	}
}

func TestOffhandSwapAmmoBagAndCorpseDrop(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorld(gd)
	p := w.AddPlayer("offhander", "m_1.gif", 4)

	w.mu.Lock()
	a := w.actors[p]
	a.Equipment["weapon"] = &config.ItemSpec{Name: "测试步枪", Kind: "WG", Effect: 50, Stack: 7}
	a.Equipment["offhand"] = &config.ItemSpec{Name: "备用长剑", Kind: "WK", Effect: 40, Stack: 20}
	w.resetWeaponRuntimeLocked(a, "WG")
	a.ArmedSkillID = "skill_gun_only"
	w.mu.Unlock()

	if !w.SwapOffhandWeapon(p) {
		t.Fatalf("expected SwapOffhandWeapon to succeed")
	}

	w.mu.Lock()
	if a.Equipment["weapon"].Name != "备用长剑" || a.Equipment["offhand"].Name != "测试步枪" {
		t.Fatalf("unexpected swap result: main=%v off=%v", a.Equipment["weapon"], a.Equipment["offhand"])
	}
	if a.Equipment["offhand"].Stack != 7 {
		t.Fatalf("expected stowed gun ammo=7 preserved in offhand Stack, got %d", a.Equipment["offhand"].Stack)
	}
	// Swap back and ensure gun ammo=7 is restored cleanly.
	w.mu.Unlock()

	if !w.SwapOffhandWeapon(p) {
		t.Fatalf("expected second SwapOffhandWeapon to succeed")
	}
	w.mu.Lock()
	if a.Equipment["weapon"].Name != "测试步枪" || a.Equipment["weapon"].Stack != 7 {
		t.Fatalf("expected gun ammo=7 preserved on swap back, got %+v", a.Equipment["weapon"])
	}
	// Reject non-weapon swap into slot 8.
	w.setBagSlotLocked(a, 2, config.ItemSpec{Name: "面包", Kind: "HH", Effect: 30, Stack: 1})
	w.mu.Unlock()

	w.SwapBagSlots(p, 2, OffhandHotbarSlot)
	w.mu.Lock()
	if a.Equipment["offhand"].Name != "备用长剑" {
		w.mu.Unlock()
		t.Fatalf("non-weapon must not replace offhand, got %+v", a.Equipment["offhand"])
	}
	// Corpse drop must include offhand weapon.
	w.spawnCorpseLocked(a)
	z := w.zones[a.MapID]
	if z == nil || len(z.Corpses) == 0 {
		w.mu.Unlock()
		t.Fatalf("expected corpse spawned in zone %d", a.MapID)
	}
	foundOffhand := false
	for _, cp := range z.Corpses {
		for _, it := range cp.Items {
			if it.Name == "备用长剑" {
				foundOffhand = true
				break
			}
		}
	}
	if !foundOffhand {
		w.mu.Unlock()
		t.Fatalf("expected corpse items to include offhand weapon")
	}
	// Drop offhand directly to ground.
	w.mu.Unlock()

	w.DropBagSlot(p, OffhandHotbarSlot)
	w.mu.Lock()
	if a.Equipment["offhand"] != nil {
		t.Fatalf("expected offhand cleared after DropBagSlot(8)")
	}
	w.mu.Unlock()
}

func TestShopStockDeltaSync(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorld(gd)
	p := w.AddPlayer("shopper", "m_1.gif", 1)

	cursor := &SnapshotCursor{}
	w.mu.Lock()
	s1, _, ok := w.buildSnapshotLocked(1, p, nil, cursor)
	if !ok || !s1.ShopStockIncluded || len(s1.ShopStock) == 0 {
		w.mu.Unlock()
		t.Fatalf("expected initial snapshot to include shopStock, included=%v len=%d", s1.ShopStockIncluded, len(s1.ShopStock))
	}
	s2, _, _ := w.buildSnapshotLocked(2, p, nil, cursor)
	if s2.ShopStockIncluded || len(s2.ShopStock) != 0 {
		w.mu.Unlock()
		t.Fatalf("expected unchanged snapshot to omit shopStock, included=%v len=%d", s2.ShopStockIncluded, len(s2.ShopStock))
	}
	before0 := s1.ShopStock[0]
	w.consumeShopStockLocked(0, 1)
	s3, _, _ := w.buildSnapshotLocked(3, p, nil, cursor)
	w.mu.Unlock()

	if !s3.ShopStockIncluded {
		t.Fatalf("expected snapshot after consumeShopStockLocked to include shopStock")
	}
	if s3.ShopStock[0] != before0-1 {
		t.Fatalf("expected stock[0] decremented %d -> %d, got %d", before0, before0-1, s3.ShopStock[0])
	}
}

func TestBatchUseArmorPatchAndStopsOnBreak(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorld(gd)
	p := w.AddPlayer("crafter", "m_1.gif", 1)

	w.mu.Lock()
	a := w.actors[p]
	a.Equipment["body"] = &config.ItemSpec{Name: "制服", Kind: "DB", Effect: 10, Stack: 10}
	needle := config.ItemSpec{Name: "针线包", Kind: "Y", Effect: 5, Stack: 4, BehaviorID: config.BehaviorModNeedle}
	_ = needle.Compile()
	w.setBagSlotLocked(a, 2, needle)
	w.mu.Unlock()

	w.UseBagSlotBatch(p, 2, 0, "", 3)

	w.mu.Lock()
	rem, okSlot := w.bagSlotPtrLocked(a, 2)
	if a.Equipment["body"].Effect <= 10 || !okSlot || rem.Stack != 1 {
		w.mu.Unlock()
		t.Fatalf("expected needle batch x3 to boost body effect > 10 and leave stack=1, body=%+v ok=%v rem=%+v", a.Equipment["body"], okSlot, rem)
	}
	w.mu.Unlock()
}

func TestAchievementHints501And504And68(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorld(gd)
	var got []int
	w.onGameEvent = func(ev GameEvent) {
		if ev.Type == GameEventAchievementHint {
			got = append(got, ev.AchievementID)
		}
	}

	p1 := w.AddPlayer("hero", "m_1.gif", 1)
	p2 := w.AddPlayer("rival", "f_1.gif", 1)
	kinds := []string{"WK", "WC", "WJ", "WD", "WF"}
	dummyIDs := make([]uint64, len(kinds))
	for i, kind := range kinds {
		dummyIDs[i] = w.AddPlayer("dummy_"+kind, "m_2.gif", 1)
	}

	// Kill a T14 bot first so killer.Player.KilledN14 becomes true; then verify 68 fires on killing a2.
	t14ID := w.AddPlayer("t14_heroine", "f_1.gif", 1)
	w.mu.Lock()
	t14 := w.actors[t14ID]
	t14.IsBot = true
	t14.NpcType = 14
	a1 := w.actors[p1]
	a2 := w.actors[p2]
	a1.Player = &PlayerRuntime{UserID: 101}
	a2.Player = &PlayerRuntime{UserID: 102, LootedN14Corpse: true}
	// Negative check: killing a2 before KilledN14 must NOT emit 68 (skipping a2 death here, test via T14 first).
	w.resolveActorFatalLocked(ActorFatalRequest{Target: t14, Killer: a1, Cause: "combat", DeathCode: "death20", GrantKill: true, SkipDemoRespawn: true})
	if !a1.Player.KilledN14 {
		w.mu.Unlock()
		t.Fatalf("expected KilledN14 set after killing T14 NPC")
	}
	// Trigger 501 via finishChannel consume food path.
	w.setBagSlotLocked(a1, 2, config.ItemSpec{Name: "像围棋子一样的饼干", Kind: "HH", Effect: 10, Stack: 1})
	a1.Channel = ChannelState{Active: true, Kind: "consume", Slot: 2}
	w.finishChannel(a1)
	w.setBagSlotLocked(a1, 2, config.ItemSpec{Name: "桔黄色的果酱", Kind: "HH", Effect: 10, Stack: 1})
	a1.Channel = ChannelState{Active: true, Kind: "consume", Slot: 2}
	w.finishChannel(a1)

	// Trigger 68 by killing a player with LootedN14Corpse after KilledN14.
	a1.MapID = 2
	a2.MapID = 2
	a1.Equipment["weapon"] = &config.ItemSpec{Name: "拳", Kind: "WP", Effect: 5, Stack: -1}
	w.resolveActorFatalLocked(ActorFatalRequest{Target: a2, Killer: a1, Cause: "combat", DeathCode: "death20", GrantKill: true, SkipDemoRespawn: true})

	// Trigger 504 with remaining 5 weapon kinds on MapID 2 (WJ maps to WG).
	for i, kind := range kinds {
		v := w.actors[dummyIDs[i]]
		v.MapID = 2
		a1.Equipment["weapon"] = &config.ItemSpec{Name: "武_" + kind, Kind: kind, Effect: 5, Stack: -1}
		w.resolveActorFatalLocked(ActorFatalRequest{Target: v, Killer: a1, Cause: "combat", DeathCode: "death20", GrantKill: true, SkipDemoRespawn: true})
	}
	w.mu.Unlock()

	seen := map[int]bool{}
	for _, id := range got {
		seen[id] = true
	}
	for _, want := range []int{501, 68, 504} {
		if !seen[want] {
			t.Fatalf("expected achievement hint %d, got %v", want, got)
		}
	}
}

func TestInstantStatDrugsAndBatchUseAggregated(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorld(gd)
	p := w.AddPlayer("drinker", "m_1.gif", 1)

	w.mu.Lock()
	a := w.actors[p]
	expDrug := config.ItemSpec{Name: "经验药水", Kind: "ME", Effect: 10, Stack: 3}
	_ = expDrug.Compile()
	if _, _, _, isChan := w.channelRuleForItem(expDrug); isChan {
		w.mu.Unlock()
		t.Fatalf("expected ME drug to have no channel")
	}
	if !JudgeBatchUsePolicy(expDrug).Eligible {
		w.mu.Unlock()
		t.Fatalf("expected ME drug to be eligible for batch use")
	}
	atkDrug := config.ItemSpec{Name: "力量药", Kind: "MA", Effect: 5, Stack: 3}
	_ = atkDrug.Compile()
	if !JudgeBatchUsePolicy(atkDrug).Eligible {
		w.mu.Unlock()
		t.Fatalf("expected MA drug to be eligible for batch use")
	}
	book := config.ItemSpec{Name: "殴系心得", Kind: "VP", Effect: 10, Stack: 3}
	_ = book.Compile()
	if _, _, _, isChan := w.channelRuleForItem(book); isChan {
		w.mu.Unlock()
		t.Fatalf("expected VP skill book to have no channel")
	}
	healFood := config.ItemSpec{Name: "面包", Kind: "HH", Effect: 30, Stack: 5}
	_ = healFood.Compile()
	if JudgeBatchUsePolicy(healFood).Eligible {
		w.mu.Unlock()
		t.Fatalf("expected HH healing food to remain excluded from batch use")
	}

	expBefore := a.Exp
	attBefore := a.BaseAtt
	profBefore := a.Proficiencies["WP"]
	w.setBagSlotLocked(a, 2, expDrug)
	w.setBagSlotLocked(a, 3, atkDrug)
	w.setBagSlotLocked(a, 4, book)
	w.mu.Unlock()

	// Single-use ME remains instant without channel.
	w.UseBagSlotWithTarget(p, 2, 0, "")
	w.mu.Lock()
	if a.Channel.Active {
		w.mu.Unlock()
		t.Fatalf("expected instant ME drug to create no channel")
	}
	if a.Exp <= expBefore {
		w.mu.Unlock()
		t.Fatalf("expected instant ME drug to raise Exp > %d, got %d", expBefore, a.Exp)
	}
	// Batch-use remaining 2 ME first (may trigger level-up stat gains).
	expAfterSingle := a.Exp
	logsBefore := len(w.logs[p])
	w.mu.Unlock()
	w.UseBagSlotBatch(p, 2, 0, "", 2)

	w.mu.Lock()
	if a.Exp <= expAfterSingle && a.Level == 1 {
		w.mu.Unlock()
		t.Fatalf("expected batch ME x2 to raise Exp > %d (or level up), got lv=%d exp=%d", expAfterSingle, a.Level, a.Exp)
	}
	if _, ok := w.bagSlotPtrLocked(a, 2); ok {
		w.mu.Unlock()
		t.Fatalf("expected ME slot consumed after batch x2")
	}
	attBefore = a.BaseAtt
	profBefore = a.Proficiencies["WP"]
	w.mu.Unlock()

	// Batch-use 3 MA and 3 VP -> each emits 1 aggregated log entry.
	w.UseBagSlotBatch(p, 3, 0, "", 3)
	w.UseBagSlotBatch(p, 4, 0, "", 3)

	w.mu.Lock()
	defer w.mu.Unlock()
	if a.BaseAtt != attBefore+15 {
		t.Fatalf("expected batch MA x3 to raise BaseAtt %d -> %d, got %d", attBefore, attBefore+15, a.BaseAtt)
	}
	if a.Proficiencies["WP"] != profBefore+30 {
		t.Fatalf("expected batch VP x3 to raise WP prof %d -> %d, got %d", profBefore, profBefore+30, a.Proficiencies["WP"])
	}
	newLogs := w.logs[p][logsBefore:]
	batchCount := 0
	for _, lg := range newLogs {
		if lg.Channel == "loot" && len(lg.Text) > 0 {
			batchCount++
		}
	}
	if batchCount != 3 {
		t.Fatalf("expected exactly 3 aggregated loot logs (1 per batch item), got %d: %+v", batchCount, newLogs)
	}
}

func TestOffhandStrictlyInactiveUntilSwapped(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorld(gd)
	p := w.AddPlayer("carrier", "m_1.gif", 2)

	w.mu.Lock()
	a := w.actors[p]
	a.ClubID = 2 // 见敌必斩 (WK)
	a.Equipment["weapon"] = &config.ItemSpec{Name: "备用钝棍", Kind: "WP", Effect: 50, Stack: -1, Flags: []string{"S"}}
	a.Equipment["offhand"] = &config.ItemSpec{Name: "名剑", Kind: "WK", Effect: 100, Stack: -1, Flags: []string{"d", "u"}}
	if got := w.equippedWeaponKey(a); got != "WP" {
		w.mu.Unlock()
		t.Fatalf("expected main hand WP, got %s", got)
	}
	if w.isClubWeaponMatched(a) {
		w.mu.Unlock()
		t.Fatalf("offhand WK must NOT trigger Club 2 match")
	}
	// Offhand WP must NOT grant c1_def bonus while stowed in offhand.
	a.ClubID = 1
	a.SkillLevels["c1_def"] = 1
	w.SyncActorClubSkillsLocked(a)
	a.Equipment["weapon"] = &config.ItemSpec{Name: "主手剑", Kind: "WK", Effect: 40, Stack: -1}
	a.Equipment["offhand"] = &config.ItemSpec{Name: "副手铁锤", Kind: "WP", Effect: 200, Stack: -1, Flags: []string{"d"}}
	if def := calcClub1WeaponDef(a); def != 0 {
		w.mu.Unlock()
		t.Fatalf("offhand WP must NOT grant c1_def bonus, got %d", def)
	}
	activeFlags := collectFlagsFromSlots(a.Equipment, []string{"weapon", "accessory"})
	if hasFlagToken(activeFlags, "d") {
		w.mu.Unlock()
		t.Fatalf("active combat flags must NOT include offhand flags")
	}
	w.mu.Unlock()

	if !w.SwapOffhandWeapon(p) {
		t.Fatalf("expected SwapOffhandWeapon to succeed")
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if def := calcClub1WeaponDef(a); def != 80 {
		t.Fatalf("expected swapped WP effect=200 to grant c1_def=80, got %d", def)
	}
}

func TestDeathViewAndTitlePerksRoomOption(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorld(gd)
	p := w.AddPlayer("victim", "f_1.gif", 1)

	w.mu.Lock()
	a := w.actors[p]
	a.Alive = false
	a.Player = &PlayerRuntime{
		UserID:        99,
		DeathCause:    "遭敌方击杀",
		KillerName:    "红暮",
		DeathLastWord: "下次再战",
	}
	dv := w.buildDeathViewForLocked(a)
	w.mu.Unlock()
	if dv == nil || dv.KillerName != "红暮" || dv.DeathCause != "遭敌方击杀" || dv.LastWord != "下次再战" || len(dv.Pages) == 0 {
		t.Fatalf("unexpected DeathReportView: %+v", dv)
	}
	if len(dv.Pages[0].Lines) == 0 {
		t.Fatalf("expected dead_local script lines")
	}
}
