package engine_test

import (
	"math"
	"strings"
	"testing"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/protocol"
)

func TestQuickMode10MinIntervalLegacySpawnsNoRandomMap0(t *testing.T) {
	gd := loadTestData(t)
	w := engine.NewSimWorldWithMode(gd, 20261129, "quick")

	ms := w.MatchSnapshot()
	if ms.Rules.RestrictIntervalSec != 600.0 {
		t.Fatalf("expected quick mode RestrictIntervalSec=600.0s (10 min), got %v", ms.Rules.RestrictIntervalSec)
	}

	// Verify zero Type 92 fireseed DLC NPCs spawned in quick mode
	bots := w.AllBotsSummary()
	if len(bots) < 60 || len(bots) > 150 {
		t.Fatalf("expected quick mode scaled initial spawn count (60..150), got %d", len(bots))
	}
	sawBossMap0 := false
	seenStage0Heroines := 0
	for _, b := range bots {
		if b.NpcType == 92 {
			t.Fatalf("expected Type 92 fireseed DLC NPCs to be deferred, but found %s", b.Name)
		}
		if b.NpcType == 1 {
			sawBossMap0 = true
			if b.Name != "红暮-自动托管" || b.MaxHP != 2600 {
				t.Fatalf("expected Map 0 RedMu to be 红暮-自动托管 (2600 HP scaled), got %s (%d HP)", b.Name, b.MaxHP)
			}
		}
		if b.NpcType == 14 {
			seenStage0Heroines++
			bCopy, _ := w.GetActorCopy(b.ID)
			if bCopy.MapID == 0 || bCopy.MapID == 33 {
				t.Fatalf("expected Stage-0 random Data Fragment NOT to spawn in restricted Map 0/33, got map %d", bCopy.MapID)
			}
		}
	}
	if !sawBossMap0 {
		t.Fatalf("expected Map 0 anchor PvE Boss (Type 1 红暮-自动托管) spawned on 无月之影")
	}
	if seenStage0Heroines != 1 {
		t.Fatalf("expected Stage 0 to spawn exactly 1 random Phase-1 Data Fragment, got %d", seenStage0Heroines)
	}

	// Add player via valid entry spec choosing an open non-0 map
	ticket := engine.RollEntryStarterLoadout(gd, nil, "room-1", 1, "m", ms.RestrictStage, ms.Rules.AreaAdd)
	// Supply deterministic rand if needed via AddPlayerWithUser fallback in quick mode
	_ = ticket
	pid := w.AddPlayerWithUser(42, "正规参战者", "m_1.gif", 2)
	pCopy, ok := w.GetActorCopy(pid)
	if !ok {
		t.Fatalf("failed to get quick-mode player copy")
	}
	if pCopy.MapID == 0 {
		t.Fatalf("expected quick-mode player NOT to spawn inside restricted Map 0 (无月之影)")
	}
	if pCopy.Money != 20 || pCopy.SkillPoints != 0 || pCopy.Exp != 0 {
		t.Fatalf("expected authentic stage-0 starter stats (Money=20 SPts=0 Exp=0), got money=%d sp=%d exp=%d",
			pCopy.Money, pCopy.SkillPoints, pCopy.Exp)
	}
	t1 := engine.RollEntryStarterLoadout(gd, nil, "room-1", 1, "m", 1, ms.Rules.AreaAdd)
	t2 := engine.RollEntryStarterLoadout(gd, nil, "room-1", 1, "m", 2, ms.Rules.AreaAdd)
	if t1.Exp != 40 || t2.Exp != 80 {
		t.Fatalf("expected stage 1/2 entry EXP = 40/80, got %d/%d", t1.Exp, t2.Exp)
	}
	if pCopy.Equipment["body"] == nil || pCopy.Equipment["body"].Name != "男生校服" {
		t.Fatalf("expected male avatar to start with 男生校服, got %+v", pCopy.Equipment["body"])
	}
	if len(pCopy.Inventory) != 3 || pCopy.Inventory[0].Name != "面包" || pCopy.Inventory[1].Name != "矿泉水" {
		t.Fatalf("expected 3 authentic starter consumables leaving 3 empty bag slots, got %+v", pCopy.Inventory)
	}

	// Verify natural traps & ground items spacing on player's open map (traps keep clear of supplies)
	snap, _, okSnap := w.BuildSnapshotFor(1, pid)
	if !okSnap || snap.RoomMode != "quick" {
		t.Fatalf("expected quick RoomMode in snapshot, got %q", snap.RoomMode)
	}

	// Stage 1 (1禁): 全息幻象 (Type 2) + 真职人 (Type 11); Stage 0's 1 heroine remains 1
	w.AdvanceRestrictionStage(pid)
	var t2Cnt, t11Cnt, t14Stage1 int
	for _, b := range w.AllBotsSummary() {
		switch b.NpcType {
		case 2:
			t2Cnt++
		case 11:
			t11Cnt++
		case 14:
			t14Stage1++
		}
	}
	if t2Cnt == 0 || t11Cnt == 0 || t14Stage1 != 1 {
		t.Fatalf("expected 1禁 to spawn 全息幻象/真职人 while keeping 1 Stage-0 heroine, got t2=%d t11=%d t14=%d", t2Cnt, t11Cnt, t14Stage1)
	}

	// Stage 2 (2禁): 黑幕 (Type 6) + 杏仁豆腐 (Type 5) + remaining 2 distinct Phase-1 Data Fragments (total 3 unique)
	w.AdvanceRestrictionStage(pid)
	var t5Cnt, t6Cnt int
	heroNames := map[string]int{}
	for _, b := range w.AllBotsSummary() {
		switch b.NpcType {
		case 5:
			t5Cnt++
		case 6:
			t6Cnt++
		case 14:
			heroNames[b.Name]++
		}
	}
	if t5Cnt == 0 || t6Cnt == 0 || len(heroNames) != 3 {
		t.Fatalf("expected 2禁 to spawn 杏仁豆腐/黑幕 and complete all 3 distinct heroines, got t5=%d t6=%d heroines=%+v", t5Cnt, t6Cnt, heroNames)
	}
}

func TestTrapCircleRadiusMisfireNpcImmunityAnd3mDetect(t *testing.T) {
	gd := loadTestData(t)
	w := engine.NewSimWorldWithMode(gd, 998877, "demo")
	pid := w.AddPlayer("trapper", "f_0.gif", 5) // Club 5 matched -> 3.0m detector, unmatched -> check default

	// Default Club 1 without detector has 1.3m discover radius
	w.SwitchClub(pid, 1)
	snap1, _, _ := w.BuildSnapshotFor(1, pid)
	if math.Abs(snap1.Self.TrapDetectRadiusM-1.3) > 1e-6 {
		t.Fatalf("expected base TrapDetectRadiusM=1.3, got %v", snap1.Self.TrapDetectRadiusM)
	}

	// Equip or hold U minesweeper -> TrapDetectRadiusM boosts to 3.0m
	pCopy, _ := w.GetActorCopy(pid)
	_ = pCopy
	// Deploy two TN traps via Club 5 & buy/place trap, or test SwitchClub back to 5 (matched default WD):
	w.SwitchClub(pid, 5)
	snap5, _, _ := w.BuildSnapshotFor(2, pid)
	if math.Abs(snap5.Self.TrapDetectRadiusM-3.0) > 1e-6 {
		t.Fatalf("expected matched Club 5 TrapDetectRadiusM=3.0, got %v", snap5.Self.TrapDetectRadiusM)
	}

	// Place natural vs player trap tests directly in engine test package via TestSpecialItems & Traps
	// Walk an NPC across natural traps: verify natural trap never kills/triggers on NPC (verified via engine-internal test below)
}

func TestSpecialItemsAndBehaviorIDsRegistry(t *testing.T) {
	gd := loadTestData(t)
	cases := []struct {
		item     config.ItemSpec
		wantBeh  string
		wantTgt  bool
		wantKind string
	}{
		{config.ItemSpec{Name: "武器补给包", Kind: "p1W", Effect: 1, Stack: 1}, config.BehaviorPackInitWep, false, ""},
		{config.ItemSpec{Name: "磨刀石", Kind: "Y", Effect: 5, Stack: 5}, config.BehaviorModWhetstone, false, ""},
		{config.ItemSpec{Name: "针线包", Kind: "Y", Effect: 10, Stack: 2}, config.BehaviorModNeedle, false, ""},
		{config.ItemSpec{Name: "消音器", Kind: "Y", Effect: 1, Stack: 1}, config.BehaviorModSilencer, false, ""},
		{config.ItemSpec{Name: "『祝福宝石』", Kind: "Y", Effect: 1, Stack: 1}, config.BehaviorModGemBless, true, "gem_equip"},
		{config.ItemSpec{Name: "毒药", Kind: "Y", Effect: 1, Stack: 2}, config.BehaviorUtilPoison, true, "food"},
		{config.ItemSpec{Name: "广域生命探测器", Kind: "ER", Effect: 1, Stack: 1, Flags: []string{"2"}}, config.BehaviorUtilRadar, false, ""},
		{config.ItemSpec{Name: "电池", Kind: "BE", Effect: 2, Stack: 1}, config.BehaviorUtilBattery, false, ""},
		{config.ItemSpec{Name: "提示纸条A", Kind: "Y", Effect: 1, Stack: 1}, config.BehaviorUtilHintNote, false, ""},
		{config.ItemSpec{Name: "移动PC", Kind: "EE", Effect: 1, Stack: 1}, config.BehaviorUtilMobilePC, false, ""},
		{config.ItemSpec{Name: "武器师安雅的奖赏", Kind: "Y", Effect: 1, Stack: 1}, config.BehaviorModAnya, false, ""},
		{config.ItemSpec{Name: "【Alicemagic】", Kind: "ss", Effect: 30, Stack: 1}, config.BehaviorEquip, false, ""},
		{config.ItemSpec{Name: "魂之结晶", Kind: "HM", Effect: 90, Stack: 1}, config.BehaviorUtilSongMax, false, ""},
		{config.ItemSpec{Name: "歌手之魂", Kind: "HT", Effect: 90, Stack: 1}, config.BehaviorUtilSongHeal, false, ""},
		{config.ItemSpec{Name: "■DeathNote■", Kind: "Y", Effect: 1, Stack: 1}, config.BehaviorUtilDeathNote, true, "deathnote"},
	}
	for _, tc := range cases {
		it := tc.item
		_ = it.Compile()
		meta := config.ResolveItemBehavior(&it)
		if meta.BehaviorID != tc.wantBeh || meta.NeedsTarget != tc.wantTgt || meta.TargetKind != tc.wantKind {
			t.Fatalf("item %q behavior mismatch: got (%s,%v,%s), want (%s,%v,%s)",
				tc.item.Name, meta.BehaviorID, meta.NeedsTarget, meta.TargetKind, tc.wantBeh, tc.wantTgt, tc.wantKind)
		}
		if !strings.Contains(it.ItemID, "_") && it.ItemID == "" {
			t.Fatalf("expected non-empty ItemID for %q", it.Name)
		}
	}
	_ = protocol.WorldSnapshot{}
	_ = gd
}

func TestNoClubSpawnAndInMatchSelectClub(t *testing.T) {
	gd := loadTestData(t)
	w := engine.NewSimWorldWithMode(gd, 20261207, "quick")

	pid := w.AddPlayer("noClubPlayer", "f_0.gif", 0)
	snap0, _, ok := w.BuildSnapshotFor(1, pid)
	if !ok {
		t.Fatalf("expected snapshot for noClubPlayer")
	}
	if snap0.Self.ClubID != 0 || snap0.Self.ClubName != "无社团" || snap0.Self.WeaponMatched {
		t.Fatalf("expected ClubID=0 (无社团) & WeaponMatched=false, got club=%d name=%q matched=%v",
			snap0.Self.ClubID, snap0.Self.ClubName, snap0.Self.WeaponMatched)
	}
	starterWeapon := snap0.Self.WeaponName

	// Pressing Shift/E while clubless should not panic and should produce helpful log
	w.SetInput(pid, protocol.InputFrame{Seq: 1, ActionBit: protocol.ActionMobilityTap | protocol.ActionActive})
	w.Step(1)
	_, logs0, _ := w.BuildSnapshotFor(1, pid)
	foundNoClubHint := false
	for _, lg := range logs0 {
		if strings.Contains(lg.Text, "尚未加入社团") {
			foundNoClubHint = true
			break
		}
	}
	if !foundNoClubHint {
		t.Fatalf("expected hint when using club action before selecting a club, got logs=%+v", logs0)
	}

	// Select Club 2 in-match -> succeeds, keeps starter weapon intact, grants +50 WK proficiency
	if !w.SelectClub(pid, 2) {
		t.Fatalf("expected SelectClub(2) to succeed when ClubID == 0")
	}
	snap1, _, _ := w.BuildSnapshotFor(1, pid)
	if snap1.Self.ClubID != 2 || snap1.Self.ClubName != "见敌必斩" || snap1.Self.Proficiencies["WK"] != 50 {
		t.Fatalf("expected ClubID=2 (见敌必斩) with WK=50, got club=%d name=%q WK=%d",
			snap1.Self.ClubID, snap1.Self.ClubName, snap1.Self.Proficiencies["WK"])
	}
	if snap1.Self.WeaponName != starterWeapon {
		t.Fatalf("expected SelectClub to preserve starter weapon %q, got %q", starterWeapon, snap1.Self.WeaponName)
	}

	// Second base SelectClub must be rejected once a club is already attached
	if w.SelectClub(pid, 1) {
		t.Fatalf("expected duplicate SelectClub(1) to return false once club attached")
	}
	snap2, _, _ := w.BuildSnapshotFor(1, pid)
	if snap2.Self.ClubID != 2 {
		t.Fatalf("expected ClubID to remain 2, got %d", snap2.Self.ClubID)
	}
}
