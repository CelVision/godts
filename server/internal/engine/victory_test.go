package engine

import (
	"math/rand"
	"strings"
	"testing"

	"dts2d/internal/config"
)

func putBagItemForTest(a *Actor, gd *config.GameData, name, kind string) int {
	it := gd.NewItemBySpec(config.ItemSpec{Name: name, Kind: kind, Effect: 1, Stack: 1})
	return putSpecInBagForTest(a, it)
}

func putSpecInBagForTest(a *Actor, it config.ItemSpec) int {
	_ = it.Compile()
	for i := 0; i < MaxBagSlots && i < len(a.Inventory); i++ {
		if a.Inventory[i].Name == "" {
			a.Inventory[i] = it
			return i + 2
		}
	}
	if len(a.Inventory) < MaxBagSlots {
		a.Inventory = append(a.Inventory, it)
		return len(a.Inventory) + 1
	}
	a.Inventory[0] = it
	return 2
}

func TestSurvivalEndingRequiresTwoPeakPlayersAndRestrictStage(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 9101, "quick")

	var events []GameEvent
	w.SetEventSink(func(ev GameEvent) { events = append(events, ev) })

	// Single player enters: Stage 1 is still active (entry open) -> must NOT end.
	p1 := w.AddPlayerWithUser(101, "SoloRunner", "f_0.gif", 0)
	w.AdminAdvanceRestriction()
	if ms := w.MatchSnapshot(); ms.IsEnded() {
		t.Fatalf("active Stage 1 should not trigger survival ending, got %+v", ms)
	}

	// Second player enters and dies during active Stage 1 -> still entry open, wait for Stage 2 combo.
	p2 := w.AddPlayerWithUser(102, "SecondPlayer", "m_0.gif", 0)
	w.mu.Lock()
	a2 := w.actors[p2]
	a2.HP = 0
	a2.Alive = false
	a2.Player.Eliminated = true
	w.recountPlayersLocked()
	w.checkSurvivalEndingLocked()
	w.mu.Unlock()
	if ms := w.MatchSnapshot(); ms.IsEnded() {
		t.Fatalf("active Stage 1 with 1 survivor must wait until stop_entry/combo, got %+v", ms)
	}

	// Advance to Stage 2 (combo) -> sole survivor immediately wins end2 with 5-act story.
	w.AdminAdvanceRestriction()

	ms := w.MatchSnapshot()
	if !ms.IsEnded() || ms.EndingType != "end2_last_survivor" || ms.WinMode != 2 {
		t.Fatalf("expected end2_last_survivor (WinMode=2), got %+v", ms)
	}
	if len(ms.WinnerUserIDs) != 1 || ms.WinnerUserIDs[0] != 101 || ms.WinnerName != "SoloRunner" {
		t.Fatalf("expected SoloRunner(101) winner, got ids=%v name=%q", ms.WinnerUserIDs, ms.WinnerName)
	}
	snap1, _, ok1 := w.BuildSnapshotFor(1, p1)
	if !ok1 || snap1.Ending == nil || !snap1.Ending.IsWinner || len(snap1.Ending.Pages) != 5 {
		t.Fatalf("expected 5-act end2_winner story for p1, got %+v", snap1.Ending)
	}

	foundEnd := false
	for _, ev := range events {
		if ev.Type == GameEventMatchEnd && ev.EndingType == "end2_last_survivor" {
			foundEnd = true
		}
	}
	if !foundEnd {
		t.Fatalf("expected GameEventMatchEnd for end2_last_survivor")
	}
}

func TestSurvivalAllDeadAndSameTickIdempotency(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 9102, "quick")

	endEvents := 0
	w.SetEventSink(func(ev GameEvent) {
		if ev.Type == GameEventMatchEnd {
			endEvents++
		}
	})

	p1 := w.AddPlayerWithUser(201, "Alice", "f_0.gif", 0)
	p2 := w.AddPlayerWithUser(202, "Bob", "m_0.gif", 0)
	w.AdminAdvanceRestriction() // Stage 1 (active)
	w.AdminAdvanceRestriction() // Stage 2 (combo)

	w.mu.Lock()
	for _, id := range []uint64{p1, p2} {
		a := w.actors[id]
		a.HP = 0
		a.Alive = false
		a.Player.Eliminated = true
	}
	ok1 := w.checkSurvivalEndingLocked()
	ok2 := w.checkSurvivalEndingLocked()
	w.mu.Unlock()

	if !ok1 || ok2 {
		t.Fatalf("expected idempotent single match conclusion: ok1=%v ok2=%v", ok1, ok2)
	}
	ms := w.MatchSnapshot()
	if ms.EndingType != "end1_all_dead" || ms.WinMode != 1 || len(ms.WinnerUserIDs) != 0 {
		t.Fatalf("expected end1_all_dead with no winners, got %+v", ms)
	}
	if endEvents != 1 {
		t.Fatalf("expected exactly 1 GameEventMatchEnd, got %d", endEvents)
	}
}

func TestEndingKeyTeamSharedVictory(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 9103, "quick")

	p1 := w.AddPlayerWithUser(301, "KeyHolder", "f_0.gif", 0)
	p2 := w.AddPlayerWithUser(302, "Teammate", "m_0.gif", 0)
	_ = w.AddPlayerWithUser(303, "Outsider", "f_1.gif", 0)

	w.CreateTeam(p1, "TeamAlpha", "1234")
	w.JoinTeam(p2, "TeamAlpha", "1234")

	w.mu.Lock()
	slot := putBagItemForTest(w.actors[p1], gd, "游戏解除钥匙", "Y")
	w.mu.Unlock()

	w.UseBagSlot(p1, slot)

	ms := w.MatchSnapshot()
	if !ms.IsEnded() || ms.EndingType != "end3_key_unlock" || ms.WinMode != 3 {
		t.Fatalf("expected end3_key_unlock, got %+v", ms)
	}
	if len(ms.WinnerUserIDs) != 2 || ms.WinnerUserIDs[0] != 301 || ms.WinnerUserIDs[1] != 302 {
		t.Fatalf("expected shared team winners [301, 302], got %v (%v)", ms.WinnerUserIDs, ms.WinnerNames)
	}
}

func TestStrangeButtonOutcomes(t *testing.T) {
	gd := loadInternalTestData(t)
	findSeedForBucket := func(minVal, maxVal int) int64 {
		for s := int64(1); s < 500; s++ {
			r := rand.New(rand.NewSource(s))
			v := r.Intn(10) + 1
			if v >= minVal && v <= maxVal {
				return s
			}
		}
		t.Fatalf("no seed found for bucket [%d,%d]", minVal, maxVal)
		return 0
	}

	// 1. Nuke bucket (5..7)
	{
		w := NewSimWorldWithMode(gd, 9104, "quick")
		p1 := w.AddPlayerWithUser(401, "Detonator", "f_0.gif", 0)
		p2 := w.AddPlayerWithUser(402, "Bystander", "m_0.gif", 0)
		w.mu.Lock()
		slot := putBagItemForTest(w.actors[p1], gd, "奇怪的按钮", "Z")
		w.rng = rand.New(rand.NewSource(findSeedForBucket(5, 7)))
		w.mu.Unlock()

		w.UseBagSlot(p1, slot)
		ms := w.MatchSnapshot()
		if !ms.IsEnded() || ms.EndingType != "end5_nuke_detonate" || ms.WinMode != 5 {
			t.Fatalf("expected end5_nuke_detonate, got %+v", ms)
		}
		if len(ms.WinnerUserIDs) != 1 || ms.WinnerUserIDs[0] != 401 {
			t.Fatalf("expected detonator 401 winner, got %v", ms.WinnerUserIDs)
		}
		if w.actors[p2].Alive {
			t.Fatalf("expected bystander to be killed by nuke")
		}
	}

	// 2. Self-destruct bucket (8..10) -> kills detonator and triggers end2 for survivor in Stage 2 combo
	{
		w := NewSimWorldWithMode(gd, 9105, "quick")
		p1 := w.AddPlayerWithUser(403, "Unlucky", "f_0.gif", 0)
		_ = w.AddPlayerWithUser(404, "LuckySurvivor", "m_0.gif", 0)
		w.AdminAdvanceRestriction() // Stage 1 (active)
		w.AdminAdvanceRestriction() // Stage 2 (combo)
		w.mu.Lock()
		slot := putBagItemForTest(w.actors[p1], gd, "奇怪的按钮", "Z")
		w.rng = rand.New(rand.NewSource(findSeedForBucket(8, 10)))
		w.mu.Unlock()

		w.UseBagSlot(p1, slot)
		ms := w.MatchSnapshot()
		if !ms.IsEnded() || ms.EndingType != "end2_last_survivor" || ms.WinnerName != "LuckySurvivor" {
			t.Fatalf("expected end2 for LuckySurvivor after self-destruct, got %+v", ms)
		}
	}

	// 3. Fizzle bucket (1..4) -> consumes button, match continues
	{
		w := NewSimWorldWithMode(gd, 9106, "quick")
		p1 := w.AddPlayerWithUser(405, "Tester", "f_0.gif", 0)
		w.mu.Lock()
		slot := putBagItemForTest(w.actors[p1], gd, "奇怪的按钮", "Z")
		w.rng = rand.New(rand.NewSource(findSeedForBucket(1, 4)))
		w.mu.Unlock()

		w.UseBagSlot(p1, slot)
		if ms := w.MatchSnapshot(); ms.IsEnded() {
			t.Fatalf("fizzle outcome should not end match, got %+v", ms)
		}
	}
}

func TestDuelCardEvacuatesNPCsAndHaltsSpawns(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 9107, "quick")

	var duelEvents int
	w.SetEventSink(func(ev GameEvent) {
		if ev.Type == GameEventDuelStart {
			duelEvents++
		}
	})

	p1 := w.AddPlayerWithUser(501, "DuelistA", "f_0.gif", 0)
	_ = w.AddPlayerWithUser(502, "DuelistB", "m_0.gif", 0)

	w.mu.Lock()
	slot := putBagItemForTest(w.actors[p1], gd, "杏仁豆腐的ID卡", "Z")
	w.mu.Unlock()

	// Should reject before StopEntry/Combo (Stage 0 and Stage 1 in quick mode)
	w.UseBagSlot(p1, slot)
	if ms := w.MatchSnapshot(); ms.Phase == MatchPhaseDuel {
		t.Fatalf("duel mode should require Stage >= 2 in quick mode")
	}
	w.AdminAdvanceRestriction() // Stage 1 (still active)
	w.UseBagSlot(p1, slot)
	if ms := w.MatchSnapshot(); ms.Phase == MatchPhaseDuel {
		t.Fatalf("duel mode should reject Stage 1 active phase in quick mode")
	}

	// Advance to Stage 2 (combo) and activate
	w.AdminAdvanceRestriction()
	w.UseBagSlot(p1, slot)

	ms := w.MatchSnapshot()
	if ms.Phase != MatchPhaseDuel || !ms.DuelStarted {
		t.Fatalf("expected MatchPhaseDuel active, got %+v", ms)
	}
	if duelEvents != 1 {
		t.Fatalf("expected 1 GameEventDuelStart, got %d", duelEvents)
	}
	w.mu.Lock()
	for _, a := range w.actors {
		if a.IsBot {
			w.mu.Unlock()
			t.Fatalf("expected all NPCs evacuated in duel mode, still found %s", a.Name)
		}
	}
	w.mu.Unlock()

	// Advancing restriction to Stage 2 during Duel should NOT spawn any NPCs
	w.AdminAdvanceRestriction()
	w.mu.Lock()
	for _, a := range w.actors {
		if a.IsBot {
			w.mu.Unlock()
			t.Fatalf("expected duel mode Stage 2 to spawn no NPCs, still found %s", a.Name)
		}
	}
	w.mu.Unlock()
	if ms2 := w.MatchSnapshot(); ms2.Phase != MatchPhaseDuel {
		t.Fatalf("expected phase to remain MatchPhaseDuel on Stage 2, got %s", ms2.Phase)
	}
}

func TestEnd3FullLegacyEnforcerQuestChain(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 9108, "quick")

	var endEv *GameEvent
	w.SetEventSink(func(ev GameEvent) {
		if ev.Type == GameEventMatchEnd {
			cp := ev
			endEv = &cp
		}
	})

	p1 := w.AddPlayerWithUser(601, "KeyHero", "f_0.gif", 0)
	p2 := w.AddPlayerWithUser(602, "Spectator", "m_0.gif", 0)

	// 1. Verify 红暮-自动托管 exists and carries 挑战者之印
	w.mu.Lock()
	var autoRed *Actor
	for _, a := range w.actors {
		if a.IsBot && a.Name == "红暮-自动托管" {
			autoRed = a
			break
		}
	}
	if autoRed == nil {
		w.mu.Unlock()
		t.Fatalf("expected 红暮-自动托管 spawned at match init")
	}
	var sealItem config.ItemSpec
	for _, it := range autoRed.Inventory {
		if it.Name == "挑战者之印" {
			sealItem = it.Clone()
			break
		}
	}
	if sealItem.Name != "挑战者之印" || sealItem.BehaviorID != config.BehaviorStorySummonEnforcers {
		w.mu.Unlock()
		t.Fatalf("expected 红暮-自动托管 to carry 挑战者之印 (story_summon_enforcers), got %+v", sealItem)
	}
	sealSlot := putSpecInBagForTest(w.actors[p1], sealItem)
	w.mu.Unlock()

	// 2. Use 挑战者之印 -> spawns all 3 Phantom Enforcers (typeId=7, boss tier, carrying 社员专用的ID卡)
	w.UseBagSlot(p1, sealSlot)

	w.mu.Lock()
	var enforcers []*Actor
	for _, a := range w.actors {
		if a.IsBot && a.NpcType == 7 {
			enforcers = append(enforcers, a)
		}
	}
	if len(enforcers) != 3 {
		w.mu.Unlock()
		t.Fatalf("expected 3 Phantom Enforcers spawned, got %d", len(enforcers))
	}
	var idCards []config.ItemSpec
	for _, enf := range enforcers {
		if enf.Tier != "boss" {
			w.mu.Unlock()
			t.Fatalf("expected enforcer %s to have boss tier, got %q", enf.Name, enf.Tier)
		}
		for _, it := range enf.Inventory {
			if it.Name == "社员专用的ID卡" {
				idCards = append(idCards, it.Clone())
			}
		}
	}
	if len(idCards) != 3 {
		w.mu.Unlock()
		t.Fatalf("expected 3 社员专用的ID卡 drops across enforcers, got %d", len(idCards))
	}

	// 3. Collect all 3 社员专用的ID卡 in 3 distinct bag slots (non-stacking)
	w.actors[p1].Inventory = nil
	s1 := putSpecInBagForTest(w.actors[p1], idCards[0])
	s2 := putSpecInBagForTest(w.actors[p1], idCards[1])
	s3 := putSpecInBagForTest(w.actors[p1], idCards[2])
	w.mu.Unlock()

	// 4. Craft 游戏解除钥匙 from 3x 社员专用的ID卡
	w.CraftMix(p1, []int{s1, s2, s3}, "", "")

	snap1Mid, _, _ := w.BuildSnapshotFor(1, p1)
	keySlot := 0
	for _, bag := range snap1Mid.Inventory {
		if bag.Name == "游戏解除钥匙" {
			keySlot = bag.Slot
			break
		}
	}
	if keySlot == 0 {
		t.Fatalf("expected crafted 游戏解除钥匙 in p1 bag, got inv=%+v", snap1Mid.Inventory)
	}

	// 5. Use crafted 游戏解除钥匙 -> end3_key_unlock + flags=["v"] + dual-perspective ending stories!
	w.UseBagSlot(p1, keySlot)

	ms := w.MatchSnapshot()
	if !ms.IsEnded() || ms.EndingType != "end3_key_unlock" || ms.WinMode != 3 {
		t.Fatalf("expected end3_key_unlock, got %+v", ms)
	}
	if endEv == nil || len(endEv.ItemFlags) == 0 || endEv.ItemFlags[0] != "v" {
		t.Fatalf("expected GameEventMatchEnd ItemFlags=[v] (for #100), got %+v", endEv)
	}

	snapWin, _, _ := w.BuildSnapshotFor(2, p1)
	snapOther, _, _ := w.BuildSnapshotFor(2, p2)
	if snapWin.Ending == nil || !snapWin.Ending.IsWinner || len(snapWin.Ending.Pages) != 6 {
		t.Fatalf("expected 6-act end3_winner pages for KeyHero, got %+v", snapWin.Ending)
	}
	if !strings.Contains(snapWin.Ending.Pages[4].Lines[4].Text, "KeyHero") {
		t.Fatalf("expected winner name interpolated into end3 story, got %q", snapWin.Ending.Pages[4].Lines[4].Text)
	}
	if snapOther.Ending == nil || snapOther.Ending.IsWinner || len(snapOther.Ending.Pages) != 1 {
		t.Fatalf("expected 1-act end3_other page for Spectator, got %+v", snapOther.Ending)
	}
}

func TestAlternateEnd3RoutesPoemOfRuinAndRenameGuard(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 9109, "quick")

	p1 := w.AddPlayerWithUser(701, "Challenger", "f_0.gif", 0)
	_ = w.AddPlayerWithUser(702, "Victim", "m_0.gif", 0)

	// 1. 【我想要领略真正的红杀之力】 spawns type 19 红暮 & 蓝凝 carrying 冰炎钥匙·炎 / 冰
	var redKillSpec config.ItemSpec
	if tmpls := gd.TemplatesByName["【我想要领略真正的红杀之力】"]; len(tmpls) > 0 {
		redKillSpec = tmpls[0].NewInstance()
	}
	w.mu.Lock()
	rkSlot := putSpecInBagForTest(w.actors[p1], redKillSpec)
	w.mu.Unlock()
	w.UseBagSlot(p1, rkSlot)

	w.mu.Lock()
	var count19 int
	for _, a := range w.actors {
		if a.IsBot && a.NpcType == 19 {
			count19++
		}
	}
	w.mu.Unlock()
	if count19 < 2 {
		t.Fatalf("expected 红暮 & 蓝凝 (typeId=19) spawned, got %d", count19)
	}

	// 2. Rename anti-cheat guard: renaming an item to 社员专用的ID卡 punishes player
	var renameSpec config.ItemSpec
	if tmpls := gd.TemplatesByName["残响兵器"]; len(tmpls) > 0 {
		renameSpec = tmpls[0].NewInstance()
	}
	w.mu.Lock()
	rnSlot := putSpecInBagForTest(w.actors[p1], renameSpec)
	w.mu.Unlock()
	w.UseBagSlotWithTarget(p1, rnSlot, -1, "社员专用的ID卡")
	w.mu.Lock()
	if w.actors[p1].Alive {
		w.mu.Unlock()
		t.Fatalf("expected illegal rename to 社员专用的ID卡 to kill offender in quick mode")
	}
	// Reset for Poem of Ruin test
	w.mu.Unlock()
	w.AdminResetMatch()

	pPoem := w.AddPlayerWithUser(703, "Songstress", "f_1.gif", 0)
	var poemSpec config.ItemSpec
	if tmpls := gd.TemplatesByName["破灭之诗"]; len(tmpls) > 0 {
		poemSpec = tmpls[0].NewInstance()
	}
	w.mu.Lock()
	poemSlot := putSpecInBagForTest(w.actors[pPoem], poemSpec)
	w.mu.Unlock()
	w.UseBagSlot(pPoem, poemSlot)

	w.mu.Lock()
	defer w.mu.Unlock()
	var foundAutoRed, foundTrueRed, foundGlitch bool
	var glitchMap int
	for _, a := range w.actors {
		if !a.IsBot {
			continue
		}
		if a.Name == "红暮-自动托管" {
			foundAutoRed = true
		}
		if a.NpcType == 1 && a.Name == "红暮" {
			foundTrueRed = true
		}
		if a.NpcType == 4 {
			foundGlitch = true
			glitchMap = a.MapID
		}
	}
	if foundAutoRed || !foundTrueRed || !foundGlitch {
		t.Fatalf("expected 红暮-自动托管 replaced by true 红暮 & ■: auto=%v true=%v glitch=%v", foundAutoRed, foundTrueRed, foundGlitch)
	}
	if glitchMap != 33 {
		t.Fatalf("expected ■ spawned on Map 33 (雏菊之丘), got map=%d", glitchMap)
	}
	if !w.Match.Hacked || !w.actors[pPoem].Player.UsedPoemOfRuin {
		t.Fatalf("expected Hacked=true and UsedPoemOfRuin=true after 破灭之诗")
	}
	if w.Match.WeatherID != 17 {
		t.Fatalf("expected 破灭之诗 to change weather to 17 (极光), got %d", w.Match.WeatherID)
	}
	if !w.Match.GetFlag("nocoal") {
		t.Fatalf("expected nocoal=true after 破灭之诗")
	}
	if z0 := w.zones[0]; z0 != nil {
		for _, gi := range z0.Items {
			if gi != nil && gi.Item.EffectiveOriginName() == "煤气罐" {
				t.Fatalf("expected all Map 0 煤气罐 removed after 破灭之诗")
			}
		}
	}
	if !w.actors[pPoem].Player.ConsoleUnlocked || w.Match.ConsoleAPI != 3 || w.Match.ConsoleAPIMax != 3 {
		t.Fatalf("expected ConsoleUnlocked=true and 3/3 channels after 破灭之诗, unlocked=%v api=%d/%d",
			w.actors[pPoem].Player.ConsoleUnlocked, w.Match.ConsoleAPI, w.Match.ConsoleAPIMax)
	}
	if w.actors[pPoem].Player.PendingEventStory == nil || len(w.actors[pPoem].Player.PendingEventStory.Pages) != 6 {
		t.Fatalf("expected 6-page thiphase PendingEventStory queued on player")
	}
}
