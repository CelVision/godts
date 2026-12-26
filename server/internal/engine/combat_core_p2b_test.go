package engine

import (
	"math"
	"testing"

	"dts2d/internal/config"
)

func TestWBBowIndependentProfileAmmoAndCharge(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorld(gd)
	pid := w.AddPlayer("archer", "f_1.gif", 3)

	w.mu.Lock()
	a := w.actors[pid]
	z := w.zones[a.MapID]
	bow := &config.ItemSpec{Name: "复合弓", Kind: "WB", Effect: 360, Stack: 1, Flags: []string{"N", "c"}}
	_ = bow.Compile()
	a.Equipment["weapon"] = bow
	if got := w.equippedWeaponKey(a); got != "WB" {
		w.mu.Unlock()
		t.Fatalf("expected equippedWeaponKey WB, got %s", got)
	}
	if mk := mathKeyForWeapon("WB"); mk != "B" {
		w.mu.Unlock()
		t.Fatalf("expected mathKey B for WB, got %s", mk)
	}
	prof := w.weaponProfileForActor(a)
	if prof.Category != "bow" || prof.Delivery != "proj_bow_charge" || prof.ChargeMaxSec <= 0 {
		w.mu.Unlock()
		t.Fatalf("unexpected WB profile: %+v", prof)
	}
	// Fire full-charge arrow: stack drops to 0 (NOT shattered, NOT -1), pierces 1 target, silent (no gunshot ping).
	pingsBefore := len(z.SoundPings)
	w.triggerWBBowAttackLocked(z, a, prof, 1.0, false)
	if a.Equipment["weapon"] == nil || a.Equipment["weapon"].Name != "复合弓" {
		w.mu.Unlock()
		t.Fatalf("finite bow must NOT shatter when last arrow is fired")
	}
	if a.Equipment["weapon"].Stack != 0 {
		w.mu.Unlock()
		t.Fatalf("expected empty finite bow Stack=0, got %d", a.Equipment["weapon"].Stack)
	}
	if len(z.SoundPings) != pingsBefore {
		w.mu.Unlock()
		t.Fatalf("bow shot must not emit gunshot SoundPing")
	}
	var arrowProj *Projectile
	for _, pr := range z.Projectiles {
		if pr.OwnerID == a.ID && pr.WeaponKey == "WB" {
			arrowProj = pr
			break
		}
	}
	if arrowProj == nil || arrowProj.PierceRemaining != 1 || arrowProj.NoPierce {
		w.mu.Unlock()
		t.Fatalf("expected full-charge arrow to pierce 1 target, got %+v", arrowProj)
	}
	fullSpd := arrowProj.OrigSpeedMps

	// Reload all 4 GA arrow types and verify elemental flag imbue + clone isolation.
	origFlags := append([]string(nil), bow.Flags...)
	cases := []struct {
		name string
		flag string
		want string
	}{
		{"火焰箭", "u", "u"},
		{"蓄能箭", "c", "c"},
		{"毒箭", "p", "p"},
		{"爆裂箭", "d", "d"},
	}
	for _, tc := range cases {
		testBow := &config.ItemSpec{Name: "复合弓", Kind: "WB", Effect: 360, Stack: 0, Flags: append([]string(nil), origFlags...)}
		_ = testBow.Compile()
		a.Equipment["weapon"] = testBow
		arr := config.ItemSpec{Name: tc.name, Kind: "GA", Effect: 1, Stack: 3, Flags: []string{tc.flag}}
		_ = arr.Compile()
		w.setBagSlotLocked(a, 2, arr)
		if !w.startReloadLocked(a, -1) {
			w.mu.Unlock()
			t.Fatalf("expected startReloadLocked to accept %s", tc.name)
		}
		a.ReloadLeft = 0
		w.completeReloadLocked(a)
		if testBow.Stack != 3 {
			w.mu.Unlock()
			t.Fatalf("expected bow reloaded to 3 arrows with %s, got %d", tc.name, testBow.Stack)
		}
		if !hasFlagToken(testBow.Flags, tc.want) {
			w.mu.Unlock()
			t.Fatalf("expected bow imbued with flag %q from %s, got %v", tc.want, tc.name, testBow.Flags)
		}
	}
	// Verify empty bow without GA performs bow-bash melee without shattering.
	a.Equipment["weapon"] = &config.ItemSpec{Name: "复合弓", Kind: "WB", Effect: 360, Stack: 0, Flags: []string{"N"}}
	a.Inventory = make([]config.ItemSpec, 6)
	w.triggerWBBowAttackLocked(z, a, prof, 0.5, true)
	if a.Equipment["weapon"].Name != "复合弓" {
		w.mu.Unlock()
		t.Fatalf("bow bash must not destroy empty bow")
	}

	// Infinite bow (Stack=-1) fires repeatedly with lower tap speed vs full charge.
	infBow := &config.ItemSpec{Name: "英豪冠军 英弓王", Kind: "WB", Effect: 210, Stack: -1, Flags: []string{"d"}}
	_ = infBow.Compile()
	a.Equipment["weapon"] = infBow
	z.Projectiles = map[uint64]*Projectile{}
	w.triggerWBBowAttackLocked(z, a, prof, 0.35, true)
	var tapProj *Projectile
	for _, pr := range z.Projectiles {
		if pr.WeaponKey == "WB" {
			tapProj = pr
		}
	}
	if tapProj == nil || tapProj.OrigSpeedMps >= fullSpd {
		w.mu.Unlock()
		t.Fatalf("expected tap arrow speed < full charge (%f), got %+v", fullSpd, tapProj)
	}
	if infBow.Stack != -1 {
		w.mu.Unlock()
		t.Fatalf("infinite bow Stack must stay -1, got %d", infBow.Stack)
	}
	w.mu.Unlock()
}

func TestCompoundWeaponAllFamiliesAndWDGAmmo(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorld(gd)
	pid := w.AddPlayer("dual", "m_1.gif", 4)

	cases := []struct {
		kind  string
		want0 string
		want1 string
	}{
		{"WKP", "WK", "WP"},
		{"WGK", "WG", "WK"},
		{"WFK", "WF", "WK"},
		{"WCP", "WC", "WP"},
		{"WDG", "WD", "WG"},
		{"WCF", "WC", "WF"},
	}
	for _, tc := range cases {
		w.mu.Lock()
		a := w.actors[pid]
		a.WeaponModeIdx = 0
		a.Equipment["weapon"] = &config.ItemSpec{Name: "复合测试_" + tc.kind, Kind: tc.kind, Effect: 180, Stack: 6}
		_ = a.Equipment["weapon"].Compile()
		if got := w.equippedWeaponKey(a); got != tc.want0 {
			w.mu.Unlock()
			t.Fatalf("%s mode 0: got key %s, want %s", tc.kind, got, tc.want0)
		}
		if wc := w.weaponClassForActor(a); wc == "w_compound" {
			w.mu.Unlock()
			t.Fatalf("%s mode 0 must resolve real subclass, not w_compound", tc.kind)
		}
		if tc.kind == "WDG" {
			if cnt := weaponAmmoCount(a.Equipment["weapon"]); cnt != 6 {
				w.mu.Unlock()
				t.Fatalf("WDG weaponAmmoCount got %d, want 6", cnt)
			}
		}
		w.mu.Unlock()

		if !w.ToggleCompoundWeaponMode(pid, 1) {
			t.Fatalf("ToggleCompoundWeaponMode failed for %s", tc.kind)
		}
		w.mu.Lock()
		if got := w.equippedWeaponKey(a); got != tc.want1 {
			w.mu.Unlock()
			t.Fatalf("%s mode 1: got key %s, want %s", tc.kind, got, tc.want1)
		}
		if wc := w.weaponClassForActor(a); wc == "w_compound" {
			w.mu.Unlock()
			t.Fatalf("%s mode 1 must resolve real subclass, not w_compound", tc.kind)
		}
		w.mu.Unlock()
	}
}

func TestCycleNormSilencerWNComboAndVulnMult(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorld(gd)
	p1 := w.AddPlayer("att", "m_1.gif", 4)
	p2 := w.AddPlayer("def", "f_1.gif", 1)

	w.mu.Lock()
	a := w.actors[p1]
	b := w.actors[p2]
	z := w.zones[a.MapID]
	b.MapID = a.MapID
	b.X, b.Y = a.X+2, a.Y

	// 1. Subclass cycle norm: wk_claw (0.15s) < wk_default (0.30s)
	a.Equipment["weapon"] = &config.ItemSpec{Name: "快爪", Kind: "WK", WeaponClass: "wk_claw", Effect: 30, Stack: -1}
	clawNorm := w.weaponCycleNormForActor(a, "WK")
	a.Equipment["weapon"] = &config.ItemSpec{Name: "长刀", Kind: "WK", WeaponClass: "wk_default", Effect: 30, Stack: -1}
	defNorm := w.weaponCycleNormForActor(a, "WK")
	if clawNorm >= defNorm {
		w.mu.Unlock()
		t.Fatalf("expected wk_claw cycleNorm (%f) < wk_default (%f)", clawNorm, defNorm)
	}

	// 2. Silencer 'S' suppresses gunshot SoundPings.
	a.Equipment["weapon"] = &config.ItemSpec{Name: "消音手枪", Kind: "WG", WeaponClass: "wg_semi", Effect: 40, Stack: 10, Flags: []string{"S"}}
	pingsBefore := len(z.SoundPings)
	w.emitGunshotPingLocked(z, a, 2.0)
	if len(z.SoundPings) != pingsBefore {
		w.mu.Unlock()
		t.Fatalf("silenced gun must not emit gunshot SoundPing")
	}
	a.Equipment["weapon"].Flags = nil
	w.emitGunshotPingLocked(z, a, 2.0)
	if len(z.SoundPings) != pingsBefore+1 {
		w.mu.Unlock()
		t.Fatalf("unsilenced gun must emit gunshot SoundPing")
	}

	// 3. WN combo window preserves ComboStep across ticks until ComboWindowSec expires.
	a.Equipment["weapon"] = &config.ItemSpec{Name: "空手", Kind: "WN", WeaponClass: "wn_unarmed", Effect: 10, Stack: -1}
	a.ComboStep = 0
	a.ComboResetT = 0
	w.finishDelayedAttack(z, a)
	if a.ComboStep != 1 || a.ComboResetT <= 0 {
		w.mu.Unlock()
		t.Fatalf("expected WN step=1 and positive ComboResetT, got step=%d reset=%f", a.ComboStep, a.ComboResetT)
	}
	w.tickCooldowns(a)
	if a.ComboStep != 1 {
		w.mu.Unlock()
		t.Fatalf("expected WN ComboStep preserved across 1 tick, got %d", a.ComboStep)
	}

	// 4. WJ VulnMult amplifies incoming damage on heavy-weapon wielders.
	a.BaseAtt = 500
	a.Proficiencies["WK"] = 300
	b.BaseDef = 50
	a.Equipment["weapon"] = &config.ItemSpec{Name: "木刀", Kind: "WK", WeaponClass: "wk_default", Effect: 200, Stack: -1}
	b.HP, b.MaxHP, b.Injuries, b.Ailments, b.Rage = 5000, 5000, "", "", 0
	b.Equipment = map[string]*config.ItemSpec{
		"weapon": {Name: "普通手枪", Kind: "WG", WeaponClass: "wg_semi", Effect: 20, Stack: 10},
	}
	w.rng.Seed(42)
	resBase := w.ResolveCombatHit(a, b, CombatOpts{WeaponKey: "WK"})
	b.HP, b.MaxHP, b.Injuries, b.Ailments, b.Rage = 5000, 5000, "", "", 0
	b.Equipment = map[string]*config.ItemSpec{
		"weapon": {Name: "重炮", Kind: "WJ", WeaponClass: "wj_heavy", Effect: 20, Stack: 3},
	}
	w.rng.Seed(42)
	resHeavy := w.ResolveCombatHit(a, b, CombatOpts{WeaponKey: "WK"})
	w.mu.Unlock()

	ratio := float64(resHeavy.FinalDmg) / math.Max(1, float64(resBase.FinalDmg))
	if resBase.FinalDmg <= 10 || ratio < 1.2 || ratio > 1.4 {
		t.Fatalf("expected WJ VulnMult ~1.3x incoming damage, got base=%d heavy=%d ratio=%.2f tags=%v", resBase.FinalDmg, resHeavy.FinalDmg, ratio, resHeavy.Tags)
	}
	foundTag := false
	for _, tg := range resHeavy.Tags {
		if tg == "重武破绽" {
			foundTag = true
			break
		}
	}
	if !foundTag {
		t.Fatalf("expected 重武破绽 tag on WJ defender hit, got %v", resHeavy.Tags)
	}
}
