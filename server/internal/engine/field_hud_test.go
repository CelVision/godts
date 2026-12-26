package engine

import (
	"testing"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

func TestSelfIdentificationAndTreatment(t *testing.T) {
	w := NewSimWorld(loadCombatTestData(t))
	id := w.AddPlayer("治疗测试", "f_0.gif", 2)
	a := w.actors[id]
	wantNo := w.Match.ValidPlayers
	w.AddPlayer("第二人", "m_0.gif", 2)
	self, other := w.toActorView(a, true), w.toActorView(a, false)
	if self.EntryNo != wantNo || self.Gender != a.Player.Gender || self.Gender == "" || other.EntryNo != 0 || other.Gender != "" {
		t.Fatalf("entry details must remain stable and self-only: %d %q / %d %q", self.EntryNo, self.Gender, other.EntryNo, other.Gender)
	}
	a.SP, a.Injuries, a.Ailments = 400, "h", "p"
	w.HealInjury(id)
	w.HealInjury(id)
	if a.Injuries != "" || a.Ailments != "p" || a.SP != 350 {
		t.Fatal("bandaging must cost 50 SP once and leave ailments alone")
	}
	a.Inventory = []config.ItemSpec{{Name: "解毒剂", Kind: "Cp", Effect: 1, Stack: 1}}
	w.UseBagSlot(id, 2)
	if !a.Channel.Active {
		t.Fatal("medicine should still channel")
	}
	w.finishChannel(a)
	if a.Ailments != "" || a.SP != 350 || len(a.Inventory) != 0 {
		t.Fatal("medicine must consume the item, not stamina")
	}
}

func TestLootSelectionAcrossUpdates(t *testing.T) {
	w := NewSimWorld(loadCombatTestData(t))
	id := w.AddPlayer("整备", "f_0.gif", 2)
	a := w.actors[id]
	z := w.zones[a.MapID]
	item := config.ItemSpec{Name: "刀", Kind: "WK", Effect: 50, Stack: 9}
	old := config.ItemSpec{Name: "水", Kind: "HS", Effect: 20, Stack: 2}
	a.Inventory = []config.ItemSpec{old}
	ch := &Chest{ID: 881111, X: a.X, Y: a.Y, Opened: true, Items: []config.ItemSpec{item}}
	z.Chests = append(z.Chests, ch)
	p := protocol.LootPayload{ChestID: ch.ID, TargetSlot: 2,
		Source:      &protocol.LootExpectation{Name: item.Name, Kind: item.Kind, Effect: item.Effect, Stack: item.Stack},
		Destination: &protocol.LootExpectation{Name: old.Name, Kind: old.Kind, Effect: old.Effect, Stack: old.Stack}}
	ch.Items[0].Name = "已换掉"
	w.HandleLoot(id, "loot_chest", p)
	ch.Items[0].Name = item.Name
	a.Inventory[0].Stack++
	w.HandleLoot(id, "loot_chest", p)
	if ch.Items[0].Name != item.Name || a.Inventory[0].Name != old.Name {
		t.Fatal("changed source or destination must cancel a stale exchange")
	}
	a.Inventory[0].Stack--
	w.HandleLoot(id, "loot_chest", p)
	w.HandleLoot(id, "loot_chest", p)
	if ch.Items[0].Name != old.Name || a.Inventory[0].Name != item.Name {
		t.Fatal("a duplicate request must not exchange an item back")
	}
}

func TestJudgeLootUnchanged(t *testing.T) {
	v := &config.ItemSpec{Name: "刀", Kind: "WK", Stack: 10, Flags: []string{"e"}}
	x := &protocol.LootExpectation{Name: "刀", Kind: "WK", Stack: 10, Flags: []string{"e"}}
	for _, test := range []struct {
		name string
		dst  *config.ItemSpec
		p    protocol.LootPayload
		want bool
	}{
		{"legacy", v, protocol.LootPayload{}, true},
		{"empty", nil, protocol.LootPayload{RequireEmpty: true}, true},
		{"occupied", v, protocol.LootPayload{RequireEmpty: true}, false},
		{"missing", nil, protocol.LootPayload{Destination: x}, false},
		{"both", v, protocol.LootPayload{Source: x, Destination: x}, true},
		{"changed flags", v, protocol.LootPayload{Source: &protocol.LootExpectation{Name: "刀", Kind: "WK", Stack: 10}}, false},
	} {
		if JudgeLootUnchanged(v, test.dst, test.p) != test.want {
			t.Error(test.name)
		}
	}
}

func TestLootTransferGuards(t *testing.T) {
	w := NewSimWorld(loadCombatTestData(t))
	id := w.AddPlayer("交换", "m_0.gif", 2)
	a := w.actors[id]
	z := w.zones[a.MapID]
	held := config.ItemSpec{Name: "面包", Kind: "HH", Effect: 60, Stack: 3}
	a.Inventory = []config.ItemSpec{held, held, held, held, held, held}
	gi := &GroundItem{ID: w.allocID(), Item: held, X: a.X, Y: a.Y, Tier: "ground"}
	gi.Item.Meta = "other"
	w.addGroundItemLocked(z, gi)
	p := protocol.LootPayload{ItemID: gi.ID, TargetSlot: 2, RequireMerge: true}
	w.HandleLoot(id, "pickup_item", p)
	if z.Items[gi.ID] == nil || a.Inventory[0].Meta != "" || a.Inventory[0].Stack != 3 {
		t.Fatal("a failed merge preview must not replace an occupied slot")
	}
	gi.Item.Meta = ""
	w.HandleLoot(id, "pickup_item", p)
	if z.Items[gi.ID] != nil || a.Inventory[0].Stack != 6 {
		t.Fatal("a compatible stack should merge even with a full bag")
	}
	cp := &Corpse{ID: w.allocID(), Name: "测试", X: a.X, Y: a.Y, Money: 99,
		Items: []config.ItemSpec{{Name: "刀", Kind: "WK", Effect: 7, Stack: 12}}}
	z.Corpses[cp.ID] = cp
	before := len(z.Items)
	p = protocol.LootPayload{CorpseID: cp.ID}
	w.HandleLoot(id, "loot_corpse", p)
	if len(cp.Items) != 1 || len(z.Items) != before {
		t.Fatal("automatic pickup must leave the item on the corpse if no slot is free")
	}
	p.TargetSlot, p.RequireEmpty = 2, true
	w.HandleLoot(id, "loot_corpse", p)
	if len(cp.Items) != 1 || a.Inventory[0].Stack != 6 {
		t.Fatal("a newly occupied slot must never be overwritten")
	}
	p.RequireEmpty = false
	p.Destination = &protocol.LootExpectation{Name: held.Name, Kind: held.Kind, Effect: held.Effect, Stack: 6}
	w.HandleLoot(id, "loot_corpse", p)
	if len(cp.Items) != 0 || len(z.Items) != before+1 || a.Inventory[0].Name != "刀" {
		t.Fatal("an explicit corpse swap should put the old item at the player's feet")
	}
	money := a.Money
	p = protocol.LootPayload{CorpseID: cp.ID, ItemIdx: -1}
	w.HandleLoot(id, "loot_corpse", p)
	if z.Corpses[cp.ID] != nil || a.Money != money+99 {
		t.Fatal("money should remain collectible regardless of bag capacity")
	}
}
