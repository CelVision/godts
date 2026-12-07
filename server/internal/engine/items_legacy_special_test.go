package engine

import (
	"math"
	"strings"
	"testing"

	"dts2d/internal/config"
)

func putBagItem(a *Actor, bagIdx int, it config.ItemSpec) int {
	_ = it.Compile()
	for len(a.Inventory) <= bagIdx {
		a.Inventory = append(a.Inventory, config.ItemSpec{})
	}
	a.Inventory[bagIdx] = it
	return bagIdx + 2
}

func TestFireseedDataCapsOverhealAndPoisoned(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 8801, "standard")
	pid := w.AddPlayerWithUser(101, "FireTester", "f_0.gif", 0)

	w.mu.Lock()
	a := w.actors[pid]
	a.MaxHP, a.HP = 500, 400
	a.MaxSP, a.SP = 400, 350
	a.BaseDef = 30
	w.mu.Unlock()

	// 1. 🎆H rank 1 (◆愈合数据 eff=5 -> small overheal test with large eff=300 first)
	slotH := putBagItem(a, 0, w.gd.NewItemBySpec(config.ItemSpec{Name: "◆愈合数据", Kind: "🎆H", Effect: 300, Stack: -1}))
	w.UseBagSlotWithTarget(pid, slotH, 0, "")
	if a.HP != 700 || a.SP != 400 {
		t.Fatalf("expected ◆愈合数据 overheal HP=700 SP=400, got HP=%d SP=%d", a.HP, a.SP)
	}
	// Eating normal HH food must NOT clamp overhealed HP back down to MaxHP
	slotFood := putBagItem(a, 1, w.gd.NewItemBySpec(config.ItemSpec{Name: "面包", Kind: "HH", Effect: 100, Stack: 1}))
	w.UseBagSlotWithTarget(pid, slotFood, 0, "")
	for tick := uint64(1); tick <= 30; tick++ {
		w.Step(tick)
	}
	if a.HP != 700 {
		t.Fatalf("expected normal HH food to preserve overhealed HP=700, got %d", a.HP)
	}

	// Second rank-1 🎆H would exceed cap 500 + round(500*0.51)=755 -> fills remaining 55 then next call refuses & keeps stack=1
	w.UseBagSlotWithTarget(pid, slotH, 0, "")
	if a.HP != 755 {
		t.Fatalf("expected second ◆愈合数据 to cap at 755, got %d", a.HP)
	}
	slotHFinite := putBagItem(a, 2, w.gd.NewItemBySpec(config.ItemSpec{Name: "◆愈合数据", Kind: "🎆H", Effect: 100, Stack: 1}))
	w.UseBagSlotWithTarget(pid, slotHFinite, 0, "")
	if a.Inventory[slotHFinite-2].Name == "" {
		t.Fatalf("expected saturated 🎆H not to consume finite stack")
	}

	// 2. 🎆V cap at rank 1 (201) vs rank 5 unlimited (☼)
	slotV1 := putBagItem(a, 3, w.gd.NewItemBySpec(config.ItemSpec{Name: "◆熟练数据", Kind: "🎆V", Effect: 150, Stack: 2}))
	w.UseBagSlotWithTarget(pid, slotV1, 0, "")
	w.UseBagSlotWithTarget(pid, slotV1, 0, "") // +150 -> 300 >= 201 rejected, 1 stack kept
	if a.Inventory[slotV1-2].Stack != 1 {
		t.Fatalf("expected second rank-1 🎆V call to stop at cap and leave stack=1, got %d", a.Inventory[slotV1-2].Stack)
	}
	slotV5 := putBagItem(a, 4, w.gd.NewItemBySpec(config.ItemSpec{Name: "☼埋火·无尽的知识", Kind: "🎆V", Effect: 1000, Stack: -1}))
	wpBefore := a.Proficiencies["WP"]
	w.UseBagSlotWithTarget(pid, slotV5, 0, "")
	if a.Proficiencies["WP"] != wpBefore+1000 {
		t.Fatalf("expected rank-5 ☼ 🎆V +1000 proficiency, got %d -> %d", wpBefore, a.Proficiencies["WP"])
	}

	// 3. 🎆O (MaxHP) & 🎆D (BaseDef) rank-5
	slotO5 := putBagItem(a, 0, w.gd.NewItemBySpec(config.ItemSpec{Name: "☼永火·不灭的意志", Kind: "🎆O", Effect: 1000, Stack: -1}))
	slotD5 := putBagItem(a, 1, w.gd.NewItemBySpec(config.ItemSpec{Name: "☼残火·无畏的观念", Kind: "🎆D", Effect: 1000, Stack: -1}))
	w.UseBagSlotWithTarget(pid, slotO5, 0, "")
	w.UseBagSlotWithTarget(pid, slotD5, 0, "")
	if a.MaxHP != 1500 || a.BaseDef != 1030 {
		t.Fatalf("expected MaxHP=1500 BaseDef=1030, got MaxHP=%d BaseDef=%d", a.MaxHP, a.BaseDef)
	}

	// 4. P🎆 poisoned fireseed burns up immediately
	slotPF := putBagItem(a, 2, w.gd.NewItemBySpec(config.ItemSpec{Name: "◆有毒余烬", Kind: "P🎆", Effect: 50, Stack: 1}))
	w.UseBagSlotWithTarget(pid, slotPF, 0, "")
	if a.Inventory[slotPF-2].Name != "" {
		t.Fatalf("expected P🎆 poisoned fireseed to vanish on use")
	}

	// 5. 🎆B Fireseed Box draws from randomFS (could go into bag, auto-equip accessory, etc.)
	a.Inventory = nil
	slotBox := putBagItem(a, 0, w.gd.NewItemBySpec(config.ItemSpec{Name: "✦ЦВЙΨХЩΗЖФ✦", Kind: "🎆B", Effect: 1, Stack: 1}))
	w.UseBagSlotWithTarget(pid, slotBox, 0, "")
	gotBoxReward := (a.Inventory[0].Name != "" && a.Inventory[0].Name != "✦ЦВЙΨХЩΗЖФ✦") ||
		(a.Equipment["accessory"] != nil && a.Equipment["accessory"].Name != "")
	if !gotBoxReward {
		t.Fatalf("expected 🎆B box to draw and grant a randomFS item, bag0=%+v acc=%+v", a.Inventory[0], a.Equipment["accessory"])
	}
}

func TestSummonKeysWarpGatherAndRelocateHeroines(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 8802, "standard")
	pid := w.AddPlayerWithUser(102, "Summoner", "m_0.gif", 0)
	a := w.actors[pid]

	countAliveType := func(tid int) int {
		n := 0
		for _, act := range w.actors {
			if act != nil && act.IsBot && act.Alive && act.NpcType == tid {
				n++
			}
		}
		return n
	}

	before2 := countAliveType(2)
	s1 := putBagItem(a, 0, w.gd.NewItemBySpec(config.ItemSpec{Name: "✦钥匙碎片", Kind: "Y", Effect: 1, Stack: 1}))
	w.UseBagSlotWithTarget(pid, s1, 0, "")
	if got := countAliveType(2) - before2; got != 16 {
		t.Fatalf("expected ✦钥匙碎片 to summon 16 type-2 holograms, got +%d", got)
	}

	before11, before13 := countAliveType(11), countAliveType(13)
	s2 := putBagItem(a, 0, w.gd.NewItemBySpec(config.ItemSpec{Name: "✦NPC钥匙·一阶段", Kind: "Y", Effect: 1, Stack: 1}))
	w.UseBagSlotWithTarget(pid, s2, 0, "")
	if countAliveType(11)-before11 != 6 || countAliveType(13)-before13 != 3 {
		t.Fatalf("expected ✦NPC钥匙·一阶段 to summon +6(type11) & +3(type13)")
	}

	before5, before6 := countAliveType(5), countAliveType(6)
	s3 := putBagItem(a, 0, w.gd.NewItemBySpec(config.ItemSpec{Name: "✦✦NPC钥匙·二阶段", Kind: "Z", Effect: 1, Stack: 1}))
	w.UseBagSlotWithTarget(pid, s3, 0, "")
	if countAliveType(5)-before5 != 4 || countAliveType(6)-before6 != 1 {
		t.Fatalf("expected ✦✦NPC钥匙·二阶段 to summon +4(type5) & +1(type6)")
	}

	before92 := countAliveType(92)
	s4 := putBagItem(a, 0, w.gd.NewItemBySpec(config.ItemSpec{Name: "✦种火钥匙", Kind: "Y", Effect: 1, Stack: 1}))
	w.UseBagSlotWithTarget(pid, s4, 0, "")
	if got := countAliveType(92) - before92; got != 25 {
		t.Fatalf("expected ✦种火钥匙 to summon +25 type-92 fireseeds, got +%d", got)
	}

	// Gather all alive type-92 fireseeds onto player's map
	sGather := putBagItem(a, 0, w.gd.NewItemBySpec(config.ItemSpec{Name: "✦种火聚集装置✦", Kind: "Y", Effect: 1, Stack: 1}))
	w.UseBagSlotWithTarget(pid, sGather, 0, "")
	for _, act := range w.actors {
		if act.IsBot && act.Alive && act.NpcType == 92 && act.MapID != a.MapID {
			t.Fatalf("expected all fireseeds gathered to map %d, found one on map %d", a.MapID, act.MapID)
		}
	}

	// Warp all fireseeds to canonical target (0, 22, 23, 24, or 28)
	sWarp := putBagItem(a, 0, w.gd.NewItemBySpec(config.ItemSpec{Name: "✦种火定点移位装置✦", Kind: "Y", Effect: 1, Stack: 1}))
	w.UseBagSlotWithTarget(pid, sWarp, 0, "")
	allowed := map[int]bool{0: true, 22: true, 23: true, 24: true, 28: true}
	var warpedMap int = -1
	for _, act := range w.actors {
		if act.IsBot && act.Alive && act.NpcType == 92 {
			if warpedMap == -1 {
				warpedMap = act.MapID
			}
			if act.MapID != warpedMap || !allowed[act.MapID] {
				t.Fatalf("expected all fireseeds warped together to one of {0,22,23,24,28}, got %d (vs %d)", act.MapID, warpedMap)
			}
		}
	}

	// 电掣召唤仪 spawns 1 type-89
	before89 := countAliveType(89)
	sDian := putBagItem(a, 0, w.gd.NewItemBySpec(config.ItemSpec{Name: "电掣召唤仪", Kind: "Z", Effect: 1, Stack: 1}))
	w.UseBagSlotWithTarget(pid, sDian, 0, "")
	if countAliveType(89)-before89 != 1 {
		t.Fatalf("expected 电掣召唤仪 to summon +1 type-89 NPC")
	}

	// 群青多面体 relocates all alive type-14 heroines
	defs14 := w.npcDefsByType(14)
	if len(defs14) == 0 {
		t.Fatalf("expected type-14 defs")
	}
	hNpc := w.spawnNpcFromDef(1, defs14[0], 45, 45)
	oldMap := hNpc.MapID
	sPoly := putBagItem(a, 0, w.gd.NewItemBySpec(config.ItemSpec{Name: "群青多面体", Kind: "Z", Effect: 1, Stack: 1}))
	w.UseBagSlotWithTarget(pid, sPoly, 0, "")
	if hNpc.MapID == oldMap {
		t.Fatalf("expected 群青多面体 to relocate type-14 heroine away from map %d", oldMap)
	}
}

func TestSCP294H173RngBlessingEscapeAndPoisonTraps(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 8803, "standard")
	p1 := w.AddPlayerWithUser(201, "TestSubject", "f_0.gif", 0)
	_ = w.AddPlayerWithUser(202, "Bystander", "m_0.gif", 0) // keep PeakPlayers>=2
	a := w.actors[p1]
	a.MaxHP, a.HP = 800, 800
	a.MaxSP, a.SP = 800, 800
	a.BaseAtt, a.BaseDef = 100, 100
	a.Level, a.Exp = 5, 120

	// 1. SCP-294 ErulTron resets Lv & Exp and applies 0.8x BaseAtt/BaseDef + scp294_mutated
	sErul := putBagItem(a, 0, w.gd.NewItemBySpec(config.ItemSpec{Name: "溶剂SCP-294_PT_ErulTron", Kind: "Y", Effect: 1, Stack: 1}))
	w.UseBagSlotWithTarget(p1, sErul, 0, "")
	if a.Level != 0 || a.Exp != 0 || a.BaseAtt != 80 || a.BaseDef != 80 || !customVarBool(a, "scp294_mutated") {
		t.Fatalf("unexpected ErulTron stats: lv=%d exp=%d att=%d def=%d mut=%v", a.Level, a.Exp, a.BaseAtt, a.BaseDef, customVarBool(a, "scp294_mutated"))
	}

	// 2. 随机数之神的庇佑 triggers L5 awakening
	sRng := putBagItem(a, 0, w.gd.NewItemBySpec(config.ItemSpec{Name: "随机数之神的庇佑", Kind: "Z", Effect: 1, Stack: 1}))
	w.UseBagSlotWithTarget(p1, sRng, 0, "")
	if a.BaseAtt != 13337 || a.BaseDef != 13337 || a.Proficiencies["WF"] != 8010 {
		t.Fatalf("expected L5 stats att/def=13337 prof=8010, got att=%d def=%d wf=%d", a.BaseAtt, a.BaseDef, a.Proficiencies["WF"])
	}

	// 3. PM2 poison food deals 2x damage
	a.HP = 500
	sPM2 := putBagItem(a, 1, w.gd.NewItemBySpec(config.ItemSpec{Name: "■饱含篝酱怨念的音波搅拌特制篝酱■", Kind: "PM2", Effect: 120, Stack: 1}))
	w.UseBagSlotWithTarget(p1, sPM2, 0, "")
	for tick := uint64(1); tick <= 30; tick++ {
		w.Step(tick)
	}
	if a.HP != 260 {
		t.Fatalf("expected PM2 effect=120 to deal 240 poison dmg (500->260), got HP=%d", a.HP)
	}

	// 4. kind=T trap deploys as map trap
	sT := putBagItem(a, 2, w.gd.NewItemBySpec(config.ItemSpec{Name: "❀矢车菊的回忆❀", Kind: "T", Effect: 1000, Stack: 1}))
	trapsBefore := len(w.zones[a.MapID].Traps)
	w.UseBagSlotWithTarget(p1, sT, 0, "")
	if len(w.zones[a.MapID].Traps) != trapsBefore+1 {
		t.Fatalf("expected kind=T item to deploy map trap, before=%d after=%d", trapsBefore, len(w.zones[a.MapID].Traps))
	}

	// 5. ZA escape trigger scatters all 3 XA fragments
	sZA := putBagItem(a, 3, w.gd.NewItemBySpec(config.ItemSpec{Name: "→【单兵撤退按钮】←", Kind: "ZA", Effect: 1, Stack: 1}))
	w.UseBagSlotWithTarget(p1, sZA, 0, "")
	foundFrags := map[string]bool{}
	for _, z := range w.zones {
		for _, gi := range z.Items {
			if strings.HasPrefix(gi.Item.Name, "［") {
				foundFrags[gi.Item.Name] = true
			}
		}
	}
	for _, need := range []string{"［ＩＮＮＯＣＥＮＣＥ］", "［ＤＩＬＩＧＥＮＣＥ］", "［ＣＯＮＳＣＩＥＮＣＥ］"} {
		if !foundFrags[need] {
			t.Fatalf("expected ZA trigger to spawn fragment %q on map, found=%v", need, foundFrags)
		}
	}

	// 6. 😂我太酷啦！😂 scatters gifts/traps without leaving a corpse and kills user
	p3 := w.AddPlayerWithUser(203, "CoolBoom", "m_1.gif", 0)
	a3 := w.actors[p3]
	a3.MaxHP, a3.HP = 400, 400
	a3.Exp = 100 // round(100/20)=5 drops
	coolSlot := putBagItem(a3, 0, w.gd.NewItemBySpec(config.ItemSpec{Name: "😂我太酷啦！😂", Kind: "Y", Effect: 1, Stack: 1}))
	corpsesBefore := len(w.zones[a3.MapID].Corpses)
	w.UseBagSlotWithTarget(p3, coolSlot, 0, "")
	if a3.Alive {
		t.Fatalf("expected 😂我太酷啦！😂 self-destruct to eliminate user")
	}
	if len(w.zones[a3.MapID].Corpses) != corpsesBefore {
		t.Fatalf("expected 😂我太酷啦！😂 not to leave a corpse")
	}
	drops := 0
	targetDropName := "CoolBoom的存在意义"
	for _, z := range w.zones {
		for _, gi := range z.Items {
			if gi.Item.Name == targetDropName {
				drops++
			}
		}
		for _, tr := range z.Traps {
			if tr.Name == targetDropName {
				drops++
			}
		}
	}
	if drops != int(math.Round(float64(a3.Exp)/20.0)) {
		t.Fatalf("expected 5 CoolBoom的存在意义 drops/traps, got %d", drops)
	}

	// 7. 【E.S.C.A.P.E】 emits GameEventSoloEscape & extracts survivor without corpse
	var evs []GameEvent
	w.SetEventSink(func(ev GameEvent) {
		evs = append(evs, ev)
	})
	p4 := w.AddPlayerWithUser(204, "Escaper", "f_1.gif", 0)
	a4 := w.actors[p4]
	escSlot := putBagItem(a4, 0, w.gd.NewItemBySpec(config.ItemSpec{Name: "【E.S.C.A.P.E】", Kind: "Y", Effect: 1, Stack: 1}))
	corpses4 := len(w.zones[a4.MapID].Corpses)
	w.UseBagSlotWithTarget(p4, escSlot, 0, "")
	if a4.Alive {
		t.Fatalf("expected 【E.S.C.A.P.E】 to extract Escaper from battlefield")
	}
	if len(w.zones[a4.MapID].Corpses) != corpses4 {
		t.Fatalf("expected 【E.S.C.A.P.E】 not to spawn a corpse")
	}
	gotSoloEv := false
	for _, ev := range evs {
		if ev.Type == GameEventSoloEscape && ev.UserID == 204 {
			gotSoloEv = true
			break
		}
	}
	if !gotSoloEv {
		t.Fatalf("expected GameEventSoloEscape emitted for Escaper, got %+v", evs)
	}

	// 8. H173 fatal overdose eliminates normal user cleanly
	w2 := NewSimWorldWithMode(gd, 8804, "standard")
	pH := w2.AddPlayerWithUser(205, "InjectVictim", "f_2.gif", 0)
	_ = w2.AddPlayerWithUser(206, "Other", "m_2.gif", 0)
	aH := w2.actors[pH]
	hSlot := putBagItem(aH, 0, w2.gd.NewItemBySpec(config.ItemSpec{Name: "装有H173的注射器", Kind: "Y", Effect: 1, Stack: 1}))
	w2.UseBagSlotWithTarget(pH, hSlot, 0, "")
	if aH.Alive {
		t.Fatalf("expected H173 syringe without L5 to kill InjectVictim cleanly")
	}
}
