package engine

import (
	"testing"

	"dts2d/internal/config"
)

func TestSlot1WeaponDragSwapAndDrop(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 9801, "standard")
	pid := w.AddPlayerWithUser(401, "DragTester", "f_0.gif", 0)
	a := w.actors[pid]

	// Equip a WK primary weapon into slot [1]
	blade := gd.NewItemBySpec(config.ItemSpec{Name: "青龙偃月刀", Kind: "WK", Effect: 120, Stack: 40})
	a.Equipment["weapon"] = &blade
	w.resetWeaponRuntimeLocked(a, "WK")

	// Place non-weapon in slot [3], gun in slot [4], leave slot [5] empty
	putBagItem(a, 1, gd.NewItemBySpec(config.ItemSpec{Name: "矿泉水", Kind: "HS", Effect: 50, Stack: 2})) // slot 3
	gun := gd.NewItemBySpec(config.ItemSpec{Name: "测试步枪", Kind: "WG", Effect: 95, Stack: 3})           // slot 4 (partially empty mag)
	putBagItem(a, 2, gun)

	// 1. Drag [1] -> empty slot [5]: must land in exact slot [5] and reset [1] to WN
	w.SwapBagSlots(pid, 1, 5)
	if a.Equipment["weapon"].Kind != "WN" {
		t.Fatalf("expected [1] reset to WN after dragging to empty slot 5, got %s (%s)", a.Equipment["weapon"].Name, a.Equipment["weapon"].Kind)
	}
	if ptr, ok := w.bagSlotPtrLocked(a, 5); !ok || ptr.Name != "青龙偃月刀" {
		t.Fatalf("expected 青龙偃月刀 in exact slot [5], got ok=%v item=%+v", ok, ptr)
	}

	// 2. Drag [5] -> [1]: equips back into [1] and clears [5]
	w.SwapBagSlots(pid, 5, 1)
	if a.Equipment["weapon"].Name != "青龙偃月刀" {
		t.Fatalf("expected 青龙偃月刀 re-equipped into [1], got %s", a.Equipment["weapon"].Name)
	}
	if _, ok := w.bagSlotPtrLocked(a, 5); ok {
		t.Fatalf("expected slot [5] cleared after dragging weapon into [1]")
	}

	// 3. Drag [1] -> weapon slot [4]: swaps [1] and [4]
	w.SwapBagSlots(pid, 1, 4)
	if a.Equipment["weapon"].Name != "测试步枪" {
		t.Fatalf("expected 测试步枪 in [1] after swap with [4], got %s", a.Equipment["weapon"].Name)
	}
	if ptr, ok := w.bagSlotPtrLocked(a, 4); !ok || ptr.Name != "青龙偃月刀" {
		t.Fatalf("expected 青龙偃月刀 moved to [4] after swap, got ok=%v item=%+v", ok, ptr)
	}

	// 4. Drag [1] -> non-weapon slot [3]: must reject safely without modifying either slot
	w.SwapBagSlots(pid, 1, 3)
	if a.Equipment["weapon"].Name != "测试步枪" {
		t.Fatalf("expected [1] unchanged after invalid swap with non-weapon [3], got %s", a.Equipment["weapon"].Name)
	}
	if ptr, ok := w.bagSlotPtrLocked(a, 3); !ok || ptr.Name != "矿泉水" {
		t.Fatalf("expected [3] 矿泉水 unchanged after invalid swap, got ok=%v item=%+v", ok, ptr)
	}

	// 5. Drag compatible ammo from [6] -> [1]: begins reload
	rule := gunAmmoRuleForItem(a.Equipment["weapon"])
	if !rule.IsGun || !rule.CanReload || a.MagAmmo >= rule.ReloadCap {
		t.Fatalf("expected reloadable gun with room in magazine, rule=%+v mag=%d", rule, a.MagAmmo)
	}
	putBagItem(a, 4, gd.NewItemBySpec(config.ItemSpec{Name: "测试子弹", Kind: rule.AllowedKind, Effect: 1, Stack: 12})) // slot 6
	w.SwapBagSlots(pid, 6, 1)
	if a.ReloadLeft <= 0 {
		t.Fatalf("expected dragging compatible ammo [6] -> [1] to start reload, ReloadLeft=%v", a.ReloadLeft)
	}

	// 6. Drop slot [1] onto map: drops equipped weapon onto ground and resets [1] to WN
	z := w.zones[a.MapID]
	beforeGround := len(z.Items)
	w.DropBagSlot(pid, 1)
	if a.Equipment["weapon"].Kind != "WN" {
		t.Fatalf("expected [1] reset to WN after DropBagSlot(1), got %s", a.Equipment["weapon"].Kind)
	}
	if len(z.Items) != beforeGround+1 {
		t.Fatalf("expected ground item count +1 after DropBagSlot(1), before=%d after=%d", beforeGround, len(z.Items))
	}
	foundDropped := false
	for _, gi := range z.Items {
		if gi != nil && gi.Item.Name == "测试步枪" {
			foundDropped = true
			break
		}
	}
	if !foundDropped {
		t.Fatalf("expected dropped weapon 测试步枪 on ground")
	}
}

func TestWideAndLocalRadarSpeciesReportModal(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 9802, "standard")
	pid := w.AddPlayerWithUser(402, "Scanner", "m_0.gif", 0)
	a := w.actors[pid]

	// Advance to Stage 1 so Type 2 / 11 / 13 NPCs exist across open maps
	w.AdminAdvanceRestriction()

	// Use 广域生命探测器 (wide radar)
	wideRadar := gd.NewItemBySpec(config.ItemSpec{
		Name:   "广域生命探测器",
		Kind:   "ER",
		Effect: 3,
		Stack:  1,
		Meta:   "2",
		Params: &config.ItemParams{ScanWide: true},
	})
	wideSlot := putBagItem(a, 0, wideRadar)
	// Ensure weather is not Ion Storm (14) so scan never scrambles in test
	w.Match.WeatherID = 1
	w.UseBagSlot(pid, wideSlot)

	snap1, _, _ := w.BuildSnapshotFor(10, pid)
	rep := snap1.RadarReport
	if rep == nil {
		t.Fatalf("expected wide radar report delivered in snapshot")
	}
	if !rep.IsWide || rep.ScanSeq != 1 || rep.ChargeLeft != 2 {
		t.Fatalf("unexpected wide radar header: %+v", rep)
	}
	if len(rep.Rows) != len(w.zoneOrder) {
		t.Fatalf("expected %d map rows, got %d", len(w.zoneOrder), len(rep.Rows))
	}
	seenCurrent, seenRestricted := false, false
	for _, row := range rep.Rows {
		if row.IsCurrent {
			seenCurrent = true
			if row.Masked {
				t.Fatalf("current map must never be masked")
			}
			if row.Counts["0"] < 1 {
				t.Fatalf("expected current map player count >= 1, got %+v", row.Counts)
			}
		}
		if row.Restricted {
			seenRestricted = true
			if len(row.Counts) != 0 {
				t.Fatalf("restricted map %s should not expose counts: %+v", row.MapName, row.Counts)
			}
		}
	}
	if !seenCurrent || !seenRestricted {
		t.Fatalf("expected both current (%v) and restricted (%v) rows in standard radar report", seenCurrent, seenRestricted)
	}
	if rep.Totals["2"] != 8 || rep.Totals["11"] != 6 || rep.Totals["13"] != 3 {
		t.Fatalf("expected wide radar totals Type2=8 Type11=6 Type13=3, got %+v", rep.Totals)
	}

	// Second snapshot must clear one-shot radarReport
	snap2, _, _ := w.BuildSnapshotFor(11, pid)
	if snap2.RadarReport != nil {
		t.Fatalf("expected RadarReport cleared after one snapshot delivery")
	}

	// Use ordinary 生命探测器 (local-only radar): remote open maps must be Masked (？)
	localRadar := gd.NewItemBySpec(config.ItemSpec{
		Name:   "生命探测器",
		Kind:   "ER",
		Effect: 2,
		Stack:  1,
	})
	localSlot := putBagItem(a, 1, localRadar)
	w.UseBagSlot(pid, localSlot)

	snap3, _, _ := w.BuildSnapshotFor(12, pid)
	repLocal := snap3.RadarReport
	if repLocal == nil || repLocal.IsWide || repLocal.ScanSeq != 2 || repLocal.ChargeLeft != 1 {
		t.Fatalf("unexpected local radar report: %+v", repLocal)
	}
	maskedRemoteOpen := 0
	for _, row := range repLocal.Rows {
		if row.IsCurrent {
			if row.Masked || row.Counts["0"] < 1 {
				t.Fatalf("local radar current row invalid: %+v", row)
			}
		} else if !row.Restricted {
			if !row.Masked {
				t.Fatalf("expected remote open map %s to be masked for non-wide radar", row.MapName)
			}
			maskedRemoteOpen++
		}
	}
	if maskedRemoteOpen == 0 {
		t.Fatalf("expected at least one masked remote open map in local radar report")
	}
}

func TestNaturalRestrictionTimerStage1AndStage2NpcSpawns(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 9803, "standard")
	_ = w.AddPlayerWithUser(403, "Watcher", "f_0.gif", 0)

	// Trigger Stage 1 (1禁) naturally via SimWorld.Step countdown
	w.Match.RestrictSec = Dt * 2
	var tick uint64 = 1
	for i := 0; i < 4; i++ {
		w.Step(tick)
		tick++
	}
	if w.Match.RestrictStage != 1 {
		t.Fatalf("expected natural timer to advance RestrictStage to 1, got %d", w.Match.RestrictStage)
	}

	type2Maps := make(map[int]int)
	type11Maps := make(map[int]int)
	type13Maps := make(map[int]int)
	c2, c11, c13 := 0, 0, 0
	for _, a := range w.actors {
		if !a.IsBot || !a.Alive {
			continue
		}
		mz := w.zones[a.MapID]
		switch a.NpcType {
		case 2:
			c2++
			type2Maps[a.MapID]++
			if mz == nil || mz.Meta.NoRandomNPC || mz.Meta.IsDeepZone || mz.Meta.Restricted {
				t.Fatalf("1禁 全息幻象 %s spawned on invalid map %d (%v)", a.Name, a.MapID, mz)
			}
		case 11:
			c11++
			type11Maps[a.MapID]++
			if mz == nil || mz.Meta.NoRandomNPC || mz.Meta.IsDeepZone || mz.Meta.Restricted {
				t.Fatalf("1禁 真职人 %s spawned on invalid map %d (%v)", a.Name, a.MapID, mz)
			}
		case 13:
			c13++
			type13Maps[a.MapID]++
			if mz == nil || mz.Meta.NoRandomNPC || mz.Meta.Restricted {
				t.Fatalf("1禁 妖精幻象 %s spawned on invalid map %d (%v)", a.Name, a.MapID, mz)
			}
		}
	}
	if c2 != 8 || c11 != 6 || c13 != 3 {
		t.Fatalf("expected 1禁 natural spawns 全息幻象=8 真职人=6 妖精幻象=3, got %d/%d/%d", c2, c11, c13)
	}
	// Verify natural scatter across open maps (not deterministically clumped on indices 0..7)
	maxMapID := 0
	for mid := range type2Maps {
		if mid > maxMapID {
			maxMapID = mid
		}
	}
	for mid := range type11Maps {
		if mid > maxMapID {
			maxMapID = mid
		}
	}
	if maxMapID <= 10 {
		t.Fatalf("expected 1禁 NPCs scattered across full 35-map arena (maxMapID > 10), got type2=%v type11=%v", type2Maps, type11Maps)
	}

	// Trigger Stage 2 (2禁) naturally via SimWorld.Step countdown
	w.Match.RestrictSec = Dt * 2
	for i := 0; i < 4; i++ {
		w.Step(tick)
		tick++
	}
	if w.Match.RestrictStage != 2 {
		t.Fatalf("expected natural timer to advance RestrictStage to 2, got %d", w.Match.RestrictStage)
	}

	c5, c6 := 0, 0
	for _, a := range w.actors {
		if !a.IsBot || !a.Alive {
			continue
		}
		mz := w.zones[a.MapID]
		switch a.NpcType {
		case 5:
			c5++
			if mz == nil || mz.Meta.NoRandomNPC || mz.Meta.IsDeepZone || mz.Meta.Restricted {
				t.Fatalf("2禁 杏仁豆腐 %s spawned on invalid map %d (%v)", a.Name, a.MapID, mz)
			}
		case 6:
			c6++
			if mz == nil || mz.Meta.NoRandomNPC || mz.Meta.IsDeepZone || mz.Meta.Restricted {
				t.Fatalf("2禁 黑幕 %s spawned on invalid map %d (%v)", a.Name, a.MapID, mz)
			}
		}
	}
	if c5 != 4 || c6 != 2 {
		t.Fatalf("expected 2禁 natural spawns 杏仁豆腐=4 黑幕=2, got %d/%d", c5, c6)
	}
}

func TestPhase1HeroineWeakenedStatsAndAggroRadius(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 9804, "standard")
	pid := w.AddPlayerWithUser(404, "Probe", "m_0.gif", 0)
	p := w.actors[pid]

	// Spawn a Phase-1 Data Fragment heroine (风纪委员 静流) on the player's current map
	def := w.findNpcDef(14, "风纪委员 静流")
	if def == nil {
		t.Fatalf("missing Phase-1 heroine def 风纪委员 静流")
	}
	h := w.spawnNpcFromDef(p.MapID, def, p.X, p.Y)
	if h.Evolved {
		t.Fatalf("expected Phase-1 heroine Evolved=false")
	}
	if h.SpeedMult != 0.50 {
		t.Fatalf("expected Phase-1 heroine SpeedMult=0.50, got %v", h.SpeedMult)
	}
	if got := npcAttackSpeedMult(h); got != 0.25 {
		t.Fatalf("expected Phase-1 heroine attack speed mult 0.25, got %v", got)
	}

	// Verify -30% aggro radius (3.85m passive instead of 5.5m): at 4.6m unprovoked she stays idle, at 3.2m she aggros
	// Also ensure player is in combat stance (not stealth) and not in a bush so isHiddenFrom does not mask aggro.
	p.StanceIdx = 1
	p.IsStealthing = false
	h.X = WrapCoord(p.X+4.6, MapSize)
	h.Y = p.Y
	h.BotThinkTimer = 0
	h.AttackCD = 0
	h.NPC.IdlePauseLeft = 1.0
	w.humanActors = []*Actor{p}
	w.driveBot(h)
	if h.NPC.IdlePauseLeft == 0 || h.LastInput.ActionBit != 0 {
		t.Fatalf("expected Phase-1 heroine NOT to aggro unprovoked player at 4.6m (>3.85m), idleLeft=%v input=%+v", h.NPC.IdlePauseLeft, h.LastInput)
	}

	h.X = WrapCoord(p.X+3.2, MapSize)
	h.Y = p.Y
	h.BotThinkTimer = 0
	h.AttackCD = 0
	h.NPC.IdlePauseLeft = 1.0
	w.driveBot(h)
	if h.NPC.IdlePauseLeft != 0 {
		t.Fatalf("expected Phase-1 heroine to engage player at 3.2m (<=3.85m), idleLeft=%v input=%+v", h.NPC.IdlePauseLeft, h.LastInput)
	}

	// Verify Phase-2 evolution restores full speed (1.0) and boss attack speed (0.50)
	if !w.tryEvolveHeroine(h) {
		t.Fatalf("expected tryEvolveHeroine to evolve Phase-1 heroine")
	}
	if !h.Evolved || h.SpeedMult != 1.0 || npcAttackSpeedMult(h) != 0.50 {
		t.Fatalf("expected Phase-2 heroine evolved=true speed=1.0 atkRate=0.50, got evolved=%v speed=%v rate=%v",
			h.Evolved, h.SpeedMult, npcAttackSpeedMult(h))
	}
}
