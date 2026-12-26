package engine

import (
	"math"
	"testing"

	"dts2d/internal/config"
)

func TestPhase1APurePredicates(t *testing.T) {
	t.Run("JudgeShopAvailability", func(t *testing.T) {
		cases := []struct {
			name      string
			entryArea int
			stage     int
			mode      string
			stock     int
			wantQty   int
			wantOK    bool
		}{
			{"demo bypasses area lock", 3, 0, "demo", -1, 1, true},
			{"locked before area", 2, 1, "quick", 5, 1, false},
			{"unlocked at area with stock", 2, 2, "quick", 5, 2, true},
			{"sold out", 0, 1, "standard", 0, 1, false},
			{"insufficient stock", 0, 1, "standard", 2, 3, false},
			{"unlimited stock", 0, 0, "standard", -1, 99, true},
		}
		for _, tc := range cases {
			msg := JudgeShopAvailability(tc.entryArea, tc.stage, tc.mode, tc.stock, tc.wantQty)
			gotOK := msg == ""
			if gotOK != tc.wantOK {
				t.Errorf("%s: got ok=%v (msg=%q), want %v", tc.name, gotOK, msg, tc.wantOK)
			}
		}
	})

	t.Run("JudgeModeDensityScale", func(t *testing.T) {
		if s := JudgeModeDensityScale("standard", 11); s != 1.0 {
			t.Fatalf("standard should stay 1.0, got %v", s)
		}
		if s := JudgeModeDensityScale("quick", 35); s != 1.0 {
			t.Fatalf("quick 35 maps should be 1.0, got %v", s)
		}
		if s := JudgeModeDensityScale("quick", 11); math.Abs(s-11.0/35.0) > 1e-6 {
			t.Fatalf("quick 11 maps expected %.4f, got %.4f", 11.0/35.0, s)
		}
		if s := JudgeModeDensityScale("quick", 2); s != 0.25 {
			t.Fatalf("quick floor expected 0.25, got %v", s)
		}
	})

	t.Run("JudgeNextRestrictedEnd", func(t *testing.T) {
		next, closed := JudgeNextRestrictedEnd(8, 3, 11)
		if next != 10 || closed {
			t.Fatalf("expected 8+3 on 11 maps to leave 1 final zone (10, false), got (%d, %v)", next, closed)
		}
		next2, closed2 := JudgeNextRestrictedEnd(10, 3, 11)
		if next2 != 11 || !closed2 {
			t.Fatalf("expected 10+3 on 11 maps to close all (11, true), got (%d, %v)", next2, closed2)
		}
		next3, closed3 := JudgeNextRestrictedEnd(2, 3, 11)
		if next3 != 5 || closed3 {
			t.Fatalf("expected 2+3 on 11 maps = (5, false), got (%d, %v)", next3, closed3)
		}
	})

	t.Run("JudgeAutoComboByDeaths", func(t *testing.T) {
		if JudgeAutoComboByDeaths("standard", MatchPhaseActive, 179) {
			t.Fatal("179 deaths should not trigger auto combo")
		}
		if !JudgeAutoComboByDeaths("standard", MatchPhaseActive, 180) {
			t.Fatal("180 deaths in standard active should trigger auto combo")
		}
		if JudgeAutoComboByDeaths("quick", MatchPhaseActive, 200) {
			t.Fatal("quick mode should not trigger standard 180-death auto combo")
		}
		if JudgeAutoComboByDeaths("standard", MatchPhaseCombo, 200) {
			t.Fatal("already combo should return false")
		}
	})

	t.Run("JudgeDuelRestrictInterval", func(t *testing.T) {
		if got := JudgeDuelRestrictInterval("standard", 600); got != 120 {
			t.Fatalf("expected standard duel cap 120, got %v", got)
		}
		if got := JudgeDuelRestrictInterval("quick", 600); got != 90 {
			t.Fatalf("expected quick duel cap 90, got %v", got)
		}
		if got := JudgeDuelRestrictInterval("quick", 45); got != 45 {
			t.Fatalf("expected shorter interval 45 kept, got %v", got)
		}
	})
}

func TestPhase1AVictoryZombieAndSharedTeam(t *testing.T) {
	// Active phase (before stop_entry/combo) must never conclude by survival count.
	decActive := JudgeSurvivalEnding(SurvivalJudgeInput{
		Mode:          "quick",
		Phase:         MatchPhaseActive,
		RestrictStage: 1,
		PeakPlayers:   1,
		ValidPlayers:  1,
		Candidates: []SurvivalCandidate{
			{ActorID: 1, UserID: 10, Name: "Solo", Alive: true},
		},
	})
	if decActive.ShouldEnd {
		t.Fatalf("active phase must not trigger survival ending, got %+v", decActive)
	}
	// Legacy parity: once in combo, sole survivor automatically wins end2 even when PeakPlayers == 1.
	decSoloWin := JudgeSurvivalEnding(SurvivalJudgeInput{
		Mode:          "quick",
		Phase:         MatchPhaseCombo,
		RestrictStage: 2,
		PeakPlayers:   1,
		ValidPlayers:  1,
		Candidates: []SurvivalCandidate{
			{ActorID: 1, UserID: 10, Name: "Solo", Alive: true},
		},
	})
	if !decSoloWin.ShouldEnd || decSoloWin.EndingType != "end2_last_survivor" || decSoloWin.WinMode != 2 || decSoloWin.WinnerID != 1 {
		t.Fatalf("expected sole survivor in combo to win end2_last_survivor, got %+v", decSoloWin)
	}
	// Dead solo room in combo closes with end1_all_dead.
	decDead := JudgeSurvivalEnding(SurvivalJudgeInput{
		Mode:          "quick",
		Phase:         MatchPhaseCombo,
		RestrictStage: 2,
		PeakPlayers:   1,
		ValidPlayers:  1,
		Candidates: []SurvivalCandidate{
			{ActorID: 1, UserID: 10, Name: "Solo", Alive: false, Eliminated: true},
		},
	})
	if !decDead.ShouldEnd || decDead.EndingType != "end1_all_dead" {
		t.Fatalf("expected dead solo room in combo to close as end1_all_dead, got %+v", decDead)
	}

	// Quick-mode combo shared team victory.
	decTeam := JudgeSurvivalEnding(SurvivalJudgeInput{
		Mode:                "quick",
		Phase:               MatchPhaseCombo,
		RestrictStage:       2,
		PeakPlayers:         2,
		ValidPlayers:        2,
		DisbandTeamsOnCombo: false,
		Candidates: []SurvivalCandidate{
			{ActorID: 1, UserID: 10, Name: "A", TeamID: "红队", Alive: true},
			{ActorID: 2, UserID: 20, Name: "B", TeamID: "红队", Alive: true},
		},
	})
	if !decTeam.ShouldEnd || decTeam.EndingType != "end2_last_survivor" || len(decTeam.WinnerIDs) != 2 {
		t.Fatalf("expected shared team victory with 2 WinnerIDs, got %+v", decTeam)
	}

	// If teams are disbanded on combo, same TeamID string must NOT force shared win.
	decDisband := JudgeSurvivalEnding(SurvivalJudgeInput{
		Mode:                "quick",
		Phase:               MatchPhaseCombo,
		RestrictStage:       2,
		PeakPlayers:         2,
		ValidPlayers:        2,
		DisbandTeamsOnCombo: true,
		Candidates: []SurvivalCandidate{
			{ActorID: 1, UserID: 10, Name: "A", TeamID: "红队", Alive: true},
			{ActorID: 2, UserID: 20, Name: "B", TeamID: "红队", Alive: true},
		},
	})
	if decDisband.ShouldEnd {
		t.Fatalf("disbanded teams must not trigger shared win, got %+v", decDisband)
	}
}

func TestPhase1AMinesweeperShopStockPoolsAndAutoRedLock(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 20261219, "quick")
	pid := w.AddPlayer("tester", "m_1.gif", 5)
	p := w.actors[pid]
	z := w.zones[p.MapID]
	if z == nil {
		t.Fatal("missing player zone")
	}

	// 1. Minesweeper condition (outside 3.0m circle fallback): tr.Effect <= sweeper.Effect clears cleanly; > sweeper.Effect does not.
	z.Traps = make(map[uint64]*Trap)
	p.Inventory = []config.ItemSpec{{Name: "扫雷仪", Kind: "U", Effect: 100, Stack: 2}}
	farX := WrapCoord(p.X+10.0, MapSize)
	strongTrap := &Trap{
		ID:      990001,
		Name:    "强雷",
		Kind:    "TO",
		Effect:  150,
		X:       farX,
		Y:       p.Y,
		RadiusM: TrapTriggerRadiusM,
	}
	z.Traps[strongTrap.ID] = strongTrap
	w.useMinesweeperLocked(p, 0, &p.Inventory[0])
	if z.Traps[strongTrap.ID] == nil {
		t.Fatal("expected minesweeper (100) NOT to clear trap with effect 150")
	}

	weakTrap := &Trap{
		ID:      990002,
		Name:    "弱雷",
		Kind:    "TO",
		Effect:  100,
		X:       farX,
		Y:       p.Y,
		RadiusM: TrapTriggerRadiusM,
	}
	z.Traps[weakTrap.ID] = weakTrap
	w.useMinesweeperLocked(p, 0, &p.Inventory[0])
	if z.Traps[weakTrap.ID] != nil {
		t.Fatal("expected minesweeper (100) to clear weak trap with effect <= 100")
	}
	if z.Traps[strongTrap.ID] == nil {
		t.Fatal("expected strong trap (150) to remain untouched when weak trap cleared")
	}

	// 2. randomequip pool uses "itemhigh" key and yields non-empty loot items.
	tp, ok := gd.LootPools.TieredPools["randomequip"]
	if !ok || len(tp.Tiers["itemhigh"]) == 0 {
		t.Fatal("expected randomequip.itemhigh loot pool entries in test data")
	}
	picked, ok := w.drawFromPoolLocked(tp.Tiers["itemhigh"])
	if !ok || picked.Name == "" {
		t.Fatal("expected drawFromPoolLocked(randomequip.itemhigh) to return a real item")
	}

	// 3. randomFSW (🎆C) code path draws from selfjoke/jokeonothers/superjoke tiers when populated.
	// Note: legacy and server/data/loot_pools.json keep randomFSW tiers empty by default; verify structurally and via injected pool entry.
	fswPool, ok := gd.LootPools.TieredPools["randomFSW"]
	if !ok || len(fswPool.Tiers) == 0 {
		t.Fatal("expected randomFSW loot pool structure in test data")
	}
	origSelf := fswPool.Tiers["selfjoke"]
	origJoke := fswPool.Tiers["jokeonothers"]
	origSuper := fswPool.Tiers["superjoke"]
	sampleItem := config.ItemSpec{Name: "测试整蛊香蕉皮", Kind: "Y", Effect: 1, Stack: 1}
	fswPool.Tiers["selfjoke"] = []config.ItemSpec{sampleItem}
	fswPool.Tiers["jokeonothers"] = []config.ItemSpec{sampleItem}
	fswPool.Tiers["superjoke"] = []config.ItemSpec{sampleItem}
	gd.LootPools.TieredPools["randomFSW"] = fswPool
	defer func() {
		fswPool.Tiers["selfjoke"] = origSelf
		fswPool.Tiers["jokeonothers"] = origJoke
		fswPool.Tiers["superjoke"] = origSuper
		gd.LootPools.TieredPools["randomFSW"] = fswPool
	}()
	p.Inventory = []config.ItemSpec{{Name: "测试恶搞礼盒", Kind: "🎆C", Effect: 1, Stack: 1}}
	w.useFireseedBoxLocked(p, 2, &p.Inventory[0])
	foundJoke := false
	for _, it := range p.Inventory {
		if it.Name == sampleItem.Name {
			foundJoke = true
			break
		}
	}
	if !foundJoke {
		t.Fatalf("expected randomFSW box to grant drawn item %q, got inventory=%+v", sampleItem.Name, p.Inventory)
	}

	// 4. Shop stock & area lock enforced in BuyShopItemQty and finishChannel.
	shopMapID := -1
	for _, mid := range w.zoneOrder {
		if sz := w.zones[mid]; sz != nil && sz.Meta.IsShop {
			shopMapID = mid
			sz.Meta.Restricted = false
			break
		}
	}
	if shopMapID >= 0 {
		p.MapID = shopMapID
		p.X, p.Y = w.FindOpenActorSpawn(w.zones[shopMapID])
	}
	lockedIdx := -1
	limitedIdx := -1
	for i, si := range gd.Shops.Items {
		if si.Area > 0 && lockedIdx < 0 {
			lockedIdx = i
		}
		if si.Area == 0 && si.Num > 0 && limitedIdx < 0 {
			limitedIdx = i
		}
	}
	p.Money = 999999
	p.Inventory = nil
	if lockedIdx >= 0 {
		p.Channel = ChannelState{}
		w.BuyShopItemQty(pid, lockedIdx, 1)
		if p.Channel.Active {
			t.Fatalf("expected stage-locked shop item idx=%d (area=%d) NOT to start buy channel at stage 0", lockedIdx, gd.Shops.Items[lockedIdx].Area)
		}
	}
	if limitedIdx >= 0 {
		orig := w.Match.ShopStock[limitedIdx]
		p.Channel = ChannelState{}
		w.BuyShopItemQty(pid, limitedIdx, 1)
		if !p.Channel.Active || p.Channel.Kind != "buy_shop" {
			t.Fatalf("expected buying 1 limited item (stock=%d) to open buy_shop channel", orig)
		}
		w.finishChannel(p)
		if w.Match.ShopStock[limitedIdx] != orig-1 {
			t.Fatalf("expected shop stock decremented %d -> %d, got %d", orig, orig-1, w.Match.ShopStock[limitedIdx])
		}
	}

	// 5. Auto-Red destroyed lock prevents 破灭之诗 from summoning true 红暮.
	for id, npc := range w.actors {
		if npc != nil && npc.IsBot && npc.Name == "红暮-自动托管" {
			delete(w.actors, id)
		}
	}
	w.zoneIndexDirty = true
	w.Match.RedDefeated = true
	p.Inventory = []config.ItemSpec{{Name: "破灭之诗", Kind: "Y", Effect: 1, Stack: 1}}
	w.usePoemOfRuinLocked(p, 0, &p.Inventory[0])
	for _, npc := range w.actors {
		if npc != nil && npc.IsBot && npc.Name == "红暮" {
			t.Fatal("expected real 红暮 NOT to spawn when 红暮-自动托管 was already destroyed")
		}
	}
}
