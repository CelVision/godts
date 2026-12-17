package engine

import (
	"math"
	"strings"
	"testing"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

func TestJudgeMultiHitDecayTable(t *testing.T) {
	cases := []struct {
		hit      int
		wantStep float64
		wantCum  float64
	}{
		{0, 1.0, 1.0},
		{1, 1.0, 1.0},
		{2, 1.0, 2.0},
		{3, 0.8, 2.8},
		{4, 0.6, 3.4},
		{5, 0.6, 4.0},
		{6, 0.6, 4.6},
	}
	for _, tc := range cases {
		step, cum := JudgeMultiHitDecay(tc.hit)
		if math.Abs(step-tc.wantStep) > 1e-9 || math.Abs(cum-tc.wantCum) > 1e-9 {
			t.Fatalf("JudgeMultiHitDecay(%d) = (%.2f, %.2f), want (%.2f, %.2f)",
				tc.hit, step, cum, tc.wantStep, tc.wantCum)
		}
	}
}

func TestMultiHitActualLandedCountAndDecay(t *testing.T) {
	gd := loadLOSTestData(t)
	w := NewSimWorld(gd)
	z := w.zones[0]
	z.Obstacles = nil
	z.Bushes = nil
	z.RebuildStaticCaches()

	attID := w.AddPlayer("combo_att", "m_0.gif", 2)
	vic1ID := w.AddPlayer("combo_v1", "f_1.gif", 1)
	vic2ID := w.AddPlayer("combo_v2", "f_2.gif", 1)

	att := w.actors[attID]
	vic1 := w.actors[vic1ID]
	vic2 := w.actors[vic2ID]

	att.MapID, att.X, att.Y, att.AimYaw = 0, 30.0, 30.0, 0
	att.BaseAtt = 200
	att.Proficiencies["WK"] = 400 // total = 2 + 400/200 = 4 max segments
	att.Equipment["weapon"] = &config.ItemSpec{
		Name: "炽焰连击刀", Kind: "WK", Effect: 120, Stack: 60, Flags: []string{"r", "u"},
	}
	att.PhaseLeft, att.TeleportActive = 0, false

	setupTarget := func(tgt *Actor, x, y float64) {
		tgt.MapID, tgt.X, tgt.Y = 0, x, y
		tgt.MaxHP, tgt.HP = 80000, 80000
		tgt.BaseDef = 100
		tgt.Equipment = map[string]*config.ItemSpec{}
		tgt.Injuries, tgt.Ailments = "", ""
		tgt.PhaseLeft, tgt.TeleportActive = 0, false
	}
	// Start vic1 out of range for initial swing 0 (miss), then move into range for follow-up waves 1..3.
	setupTarget(vic1, 45.0, 45.0)
	setupTarget(vic2, 48.0, 48.0)

	w.Step(1)

	// Wave 0 misses vic1 completely while queued burst tracks up to 4 max hits.
	w.SetInput(attID, protocol.InputFrame{AimYaw: 0, ActionBit: protocol.ActionAttack})
	w.Step(2)
	if vic1.HP != 80000 || att.PendingBurstHits != 3 || att.BurstTracker == nil || att.BurstTracker.MaxHits != 4 {
		t.Fatalf("expected wave 0 miss with 3 pending follow-ups (MaxHits=4), got hp=%d pending=%d tracker=%+v",
			vic1.HP, att.PendingBurstHits, att.BurstTracker)
	}

	// Bring vic1 directly in front of attacker for follow-up waves 1..3 -> only 3 landed hits out of 4!
	vic1.X, vic1.Y = 31.0, 30.0
	for tick := uint64(3); tick <= 22; tick++ {
		w.SetInput(attID, protocol.InputFrame{AimYaw: 0})
		w.Step(tick)
	}
	if att.PendingBurstHits != 0 {
		t.Fatalf("expected burst queue drained, got PendingBurstHits=%d", att.PendingBurstHits)
	}
	if vic1.HP == 80000 {
		t.Fatalf("expected follow-up waves to damage vic1")
	}

	// Check directly via ResolveCombatHit with a shared BurstTracker:
	// 1) Repeated hit in same wave (e.g. shotgun pellets) does NOT advance combo segment.
	// 2) Missed wave leaves next landed hit at segment 1 (1.0x), then 2 (1.0x), 3 (0.8x), 4 (0.6x).
	// 3) Separate target starts at segment 1 independently.
	w.mu.Lock()
	bt := &BurstTracker{ID: w.allocID(), MaxHits: 4}
	// Spirit evade on wave 0 must NOT consume hit 1.
	vic2.ClubID = 9
	vic2.Equipment["weapon"] = &config.ItemSpec{Name: "测试灵符", Kind: "WF", Effect: 50, Stack: 20}
	vic2.SkillLevels["c9_spirit"] = 3
	// Deterministic decay progression on vic1 across waves 1, 2, 3, 4 (wave 0 skipped):
	o1 := w.ResolveCombatHit(att, vic1, CombatOpts{WeaponKey: "WK", DmgMult: 1.0, Burst: bt, BurstWave: 1, TrueDmg: 100})
	o1SameWave := w.ResolveCombatHit(att, vic1, CombatOpts{WeaponKey: "WK", DmgMult: 1.0, Burst: bt, BurstWave: 1, TrueDmg: 100})
	o2 := w.ResolveCombatHit(att, vic1, CombatOpts{WeaponKey: "WK", DmgMult: 1.0, Burst: bt, BurstWave: 2, TrueDmg: 100})
	o3 := w.ResolveCombatHit(att, vic1, CombatOpts{WeaponKey: "WK", DmgMult: 1.0, Burst: bt, BurstWave: 3, TrueDmg: 100})
	o4 := w.ResolveCombatHit(att, vic1, CombatOpts{WeaponKey: "WK", DmgMult: 1.0, Burst: bt, BurstWave: 4, TrueDmg: 100})
	oOther := w.ResolveCombatHit(att, vic2, CombatOpts{WeaponKey: "WK", DmgMult: 1.0, Burst: bt, BurstWave: 4, TrueDmg: 100})
	w.mu.Unlock()

	if o1.BurstHitNum != 1 || o1.BurstStepMult != 1.0 || o1.BurstCumMult != 1.0 {
		t.Fatalf("expected 1st landed hit = (1, 1.0, 1.0), got (%d, %.2f, %.2f)", o1.BurstHitNum, o1.BurstStepMult, o1.BurstCumMult)
	}
	if o1SameWave.BurstHitNum != 1 {
		t.Fatalf("expected same-wave sub-hit to stay at segment 1, got %d", o1SameWave.BurstHitNum)
	}
	if o2.BurstHitNum != 2 || o2.BurstStepMult != 1.0 || o2.BurstCumMult != 2.0 {
		t.Fatalf("expected 2nd landed hit = (2, 1.0, 2.0), got (%d, %.2f, %.2f)", o2.BurstHitNum, o2.BurstStepMult, o2.BurstCumMult)
	}
	if o3.BurstHitNum != 3 || math.Abs(o3.BurstStepMult-0.8) > 1e-6 || math.Abs(o3.BurstCumMult-2.8) > 1e-6 {
		t.Fatalf("expected 3rd landed hit = (3, 0.8, 2.8), got (%d, %.2f, %.2f)", o3.BurstHitNum, o3.BurstStepMult, o3.BurstCumMult)
	}
	if o4.BurstHitNum != 4 || math.Abs(o4.BurstStepMult-0.6) > 1e-6 || math.Abs(o4.BurstCumMult-3.4) > 1e-6 {
		t.Fatalf("expected 4th landed hit = (4, 0.6, 3.4), got (%d, %.2f, %.2f)", o4.BurstHitNum, o4.BurstStepMult, o4.BurstCumMult)
	}
	if o4.ElemDmg >= o1.ElemDmg {
		t.Fatalf("expected 4th hit elemental damage (0.6x) to decay below 1st hit: hit1=%d hit4=%d", o1.ElemDmg, o4.ElemDmg)
	}
	if !strings.Contains(o3.SummaryLog, "连击实中 3/4 段") || !strings.Contains(o4.SummaryLog, "总倍率 ×3.4") {
		t.Fatalf("expected SummaryLog to annotate landed hit count & cumulative multiplier, got o3=%q o4=%q", o3.SummaryLog, o4.SummaryLog)
	}
	if !oOther.Nullified && oOther.BurstHitNum != 1 {
		t.Fatalf("expected independent second target to start at hit 1, got %d", oOther.BurstHitNum)
	}
}

func TestMultiHitRageRefundOncePerBurst(t *testing.T) {
	gd := loadLOSTestData(t)
	w := NewSimWorld(gd)
	attID := w.AddPlayer("rage_att", "m_0.gif", 2)
	tgtID := w.AddPlayer("rage_tgt", "f_1.gif", 1)
	att := w.actors[attID]
	tgt := w.actors[tgtID]
	att.Equipment["weapon"] = &config.ItemSpec{
		Name: "蓄怒连斩刀", Kind: "WK", Effect: 100, Stack: 50, Flags: []string{"r", "c"},
	}
	att.Proficiencies["WK"] = 400
	tgt.MaxHP, tgt.HP = 50000, 50000
	tgt.PhaseLeft, tgt.TeleportActive = 0, false

	w.mu.Lock()
	bt := &BurstTracker{ID: w.allocID(), MaxHits: 4}
	att.Rage = 0
	w.ResolveCombatHit(att, tgt, CombatOpts{WeaponKey: "WK", ArmedSkill: "c2_raiding", Burst: bt, BurstWave: 0})
	rageAfterHit1 := att.Rage
	w.ResolveCombatHit(att, tgt, CombatOpts{WeaponKey: "WK", ArmedSkill: "c2_raiding", Burst: bt, BurstWave: 1})
	w.mu.Unlock()

	if !bt.RageRefunded {
		t.Fatalf("expected BurstTracker.RageRefunded=true after first skill strike")
	}
	// Hit 2 only adds regular hit rage (+3..+4), NOT another 70% (70) refund!
	if att.Rage-rageAfterHit1 >= 10 {
		t.Fatalf("expected 'c' skill rage refund NOT to trigger a second time inside same burst (afterHit1=%d afterHit2=%d)", rageAfterHit1, att.Rage)
	}
}

func TestJudgeShopPurchaseAndBuyShopItemQty(t *testing.T) {
	cases := []struct {
		name      string
		unitPrice int
		money     int
		reqQty    int
		mergeable bool
		wantQty   int
		wantCost  int
		wantErr   bool
	}{
		{"default_qty", 100, 500, 0, true, 1, 100, false},
		{"stackable_bulk", 13, 1000, 25, true, 25, 325, false},
		{"stackable_clamp_99", 1, 500, 200, true, 99, 99, false},
		{"single_clamp_20", 10, 500, 50, false, 20, 200, false},
		{"insufficient_money", 100, 250, 3, true, 3, 300, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			qty, cost, errMsg := JudgeShopPurchase(tc.unitPrice, tc.money, tc.reqQty, tc.mergeable)
			if qty != tc.wantQty || cost != tc.wantCost || (errMsg != "") != tc.wantErr {
				t.Fatalf("JudgeShopPurchase(%d,%d,%d,%v) = (%d,%d,%q), want (%d,%d,err=%v)",
					tc.unitPrice, tc.money, tc.reqQty, tc.mergeable, qty, cost, errMsg, tc.wantQty, tc.wantCost, tc.wantErr)
			}
		})
	}

	gd := loadLOSTestData(t)
	w := NewSimWorld(gd)
	shopMapID := -1
	for _, mid := range w.zoneOrder {
		if z := w.zones[mid]; z != nil && z.Meta.IsShop && !z.Meta.Restricted {
			shopMapID = mid
			break
		}
	}
	if shopMapID < 0 {
		t.Fatalf("expected at least one non-restricted shop zone")
	}

	// Find one stackable shop entry and one non-stackable entry.
	stackIdx, nonStackIdx := -1, -1
	for i, entry := range gd.Shops.Items {
		it := entry.Item.Clone()
		_ = it.Compile()
		m := mergeFamilyForItem(&it) != "" && it.Stack > 0
		if m && stackIdx < 0 {
			stackIdx = i
		}
		if !m && it.Stack > 0 && nonStackIdx < 0 {
			nonStackIdx = i
		}
	}
	if stackIdx < 0 || nonStackIdx < 0 {
		t.Fatalf("expected both stackable (%d) and non-stackable (%d) shop entries", stackIdx, nonStackIdx)
	}

	pid := w.AddPlayer("bulk_shopper", "f_0.gif", 1)
	p := w.actors[pid]
	p.MapID = shopMapID
	p.PhaseLeft, p.TeleportActive = 0, false
	z := w.zones[shopMapID]
	z.Items = make(map[uint64]*GroundItem)
	p.Inventory = nil

	// 1. Insufficient money for requested qty must reject immediately without opening channel.
	stackEntry := gd.Shops.Items[stackIdx]
	p.Money = stackEntry.Price * 2
	w.BuyShopItemQty(pid, stackIdx, 3)
	if p.Channel.Active {
		t.Fatalf("expected BuyShopItemQty to reject when money < 3 * price")
	}

	// 2. Stackable bulk purchase (qty = 5) combines stacks cleanly and deducts 5 * price.
	p.Money = stackEntry.Price*10 + 1000
	startMoney := p.Money
	w.BuyShopItemQty(pid, stackIdx, 5)
	if !p.Channel.Active || p.Channel.Quantity != 5 {
		t.Fatalf("expected active buy_shop channel qty=5, got %+v", p.Channel)
	}
	w.mu.Lock()
	w.finishChannel(p)
	w.mu.Unlock()
	if p.Money != startMoney-stackEntry.Price*5 {
		t.Fatalf("expected money deducted by %d, got %d -> %d", stackEntry.Price*5, startMoney, p.Money)
	}
	if len(p.Inventory) != 1 || p.Inventory[0].Stack != stackEntry.Item.Stack*5 {
		t.Fatalf("expected combined stack %d in inventory[0], got %+v", stackEntry.Item.Stack*5, p.Inventory)
	}

	// 3. Non-stackable bulk purchase (qty = 7 with 5 bag slots left) puts 5 in bag and drops 2 on ground.
	nonStackEntry := gd.Shops.Items[nonStackIdx]
	p.Money = nonStackEntry.Price*10 + 1000
	w.BuyShopItemQty(pid, nonStackIdx, 7)
	w.mu.Lock()
	w.finishChannel(p)
	w.mu.Unlock()
	if len(p.Inventory) != MaxBagSlots || len(z.Items) != 2 {
		t.Fatalf("expected full 6-slot bag (%d) + 2 overflow items on ground (%d)", len(p.Inventory), len(z.Items))
	}
}
