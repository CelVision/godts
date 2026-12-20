package engine

import (
	"math"
	"testing"

	"dts2d/internal/config"
)

func TestActorViewLiveCombatAttDefReflectsStanceWeatherEquip(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 20261219, "demo")
	pid := w.AddPlayer("statHudTester", "m_1.gif", 2)
	a := w.actors[pid]
	a.MapID = 2 // neutral map modifier lookup
	a.BaseAtt = 100
	a.BaseDef = 100
	a.Equipment["weapon"] = &config.ItemSpec{Name: "测试长刀", Kind: "WK", Effect: 50, Stack: 20}
	a.Equipment["body"] = &config.ItemSpec{Name: "测试护甲", Kind: "DB", Effect: 40, Stack: 20}
	a.StanceIdx = 0       // loot: att -50%, def +25% (legacy pose=3 + tactic=2)
	w.Match.WeatherID = 2 // weatherAttackModifier[2]=0, weatherDefendModifier[2]=0

	w.mu.Lock()
	vLoot := w.toActorView(a, true)
	wantAttLoot := int(math.Round(w.computeBaseAttackForCombat(a, 50, "WK", false)))
	wantDefLoot := int(math.Round(w.computeBaseDefForCombat(a, false)))
	w.mu.Unlock()

	if vLoot.Att != wantAttLoot || vLoot.Def != wantDefLoot {
		t.Fatalf("loot view att/def = (%d,%d), want combat (%d,%d)", vLoot.Att, vLoot.Def, wantAttLoot, wantDefLoot)
	}

	// Changing stance updates live Att/Def (combat: att +15%, def +0%)
	a.StanceIdx = 1
	w.mu.Lock()
	vCombat := w.toActorView(a, true)
	w.mu.Unlock()
	if vCombat.Att <= vLoot.Att || vCombat.Def >= vLoot.Def {
		t.Fatalf("expected combat stance att/def (%d,%d) higher att / lower def vs loot (%d,%d)", vCombat.Att, vCombat.Def, vLoot.Att, vLoot.Def)
	}

	// Changing weather updates live Att/Def
	w.Match.WeatherID = 10 // weatherAttackModifier[10]=+30, weatherDefendModifier[10]=-50
	w.mu.Lock()
	vStorm := w.toActorView(a, true)
	w.mu.Unlock()
	if vStorm.Att <= vCombat.Att || vStorm.Def >= vCombat.Def {
		t.Fatalf("expected weather 10 att/def (%d,%d) higher att / lower def vs neutral (%d,%d)", vStorm.Att, vStorm.Def, vCombat.Att, vCombat.Def)
	}

	// Equipping stronger armor & switching weapon kind (WG uses 1x wepe vs WK 2x wepe) updates live Att/Def
	a.Equipment["weapon"] = &config.ItemSpec{Name: "测试步枪", Kind: "WG", Effect: 50, Stack: 12}
	a.Equipment["body"] = &config.ItemSpec{Name: "重甲", Kind: "DB", Effect: 140, Stack: 20}
	w.mu.Lock()
	vEquip := w.toActorView(a, true)
	w.mu.Unlock()
	if vEquip.Att >= vStorm.Att || vEquip.Def <= vStorm.Def {
		t.Fatalf("expected WG+heavy armor att/def (%d,%d) lower att / higher def vs WK+light (%d,%d)", vEquip.Att, vEquip.Def, vStorm.Att, vStorm.Def)
	}
}
