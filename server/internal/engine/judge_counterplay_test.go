package engine

import (
	"math"
	"testing"

	"dts2d/internal/config"
)

func TestJudgeBarrierHitProgressiveOverheatAndPierce(t *testing.T) {
	cases := []struct {
		name      string
		in        BarrierInput
		wantNull  bool
		wantBreak bool
		wantExtra bool
		minNext   float64
		maxNext   float64
	}{
		{
			name:     "first_unpierced_hit_always_blocks_at_0_pct",
			in:       BarrierInput{HasBarrier: true, CurHeatPct: 0, MaxCapPct: 100, RawDmg: 750, LastHitAgo: 10, RollPct: 0},
			wantNull: true, minNext: 5.0, maxNext: 5.0,
		},
		{
			name:     "rapid_hit_adds_5pct_window_bonus",
			in:       BarrierInput{HasBarrier: true, CurHeatPct: 5, MaxCapPct: 100, RawDmg: 750, LastHitAgo: 1.5, RollPct: 50},
			wantNull: true, minNext: 15.0, maxNext: 15.0,
		},
		{
			name:      "overheat_failure_breaks_barrier_with_extra_durability_loss",
			in:        BarrierInput{HasBarrier: true, CurHeatPct: 40, MaxCapPct: 100, RawDmg: 600, LastHitAgo: 5, RollPct: 39.9},
			wantNull:  false,
			wantBreak: true,
			wantExtra: true,
			minNext:   100, maxNext: 100,
		},
		{
			name:     "bento_5pct_cap_clamps_heat",
			in:       BarrierInput{HasBarrier: true, CurHeatPct: 3, MaxCapPct: 5, RawDmg: 9000, LastHitAgo: 0.5, RollPct: 99},
			wantNull: true, minNext: 5.0, maxNext: 5.0,
		},
		{
			name:     "pierce_starts_at_25pct_and_adds_25pct_per_hit",
			in:       BarrierInput{HasBarrier: true, CurHeatPct: 0, MaxCapPct: 100, RawDmg: 100, LastHitAgo: 10, HasPierce: true, RollPct: 80},
			wantNull: true, minNext: 25.0, maxNext: 25.0,
		},
		{
			name:      "pierce_4th_hit_at_75_plus_25_is_guaranteed_break",
			in:        BarrierInput{HasBarrier: true, CurHeatPct: 75, MaxCapPct: 100, RawDmg: 100, LastHitAgo: 10, HasPierce: true, RollPct: 99.9},
			wantNull:  false,
			wantBreak: true,
			wantExtra: true,
			minNext:   100, maxNext: 100,
		},
		{
			name:     "high_explosive_adds_50pct_instead_of_silent_bypass",
			in:       BarrierInput{HasBarrier: true, CurHeatPct: 0, MaxCapPct: 100, RawDmg: 200, LastHitAgo: 10, HighExplosive: true, RollPct: 60},
			wantNull: true, minNext: 50.0, maxNext: 50.0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := JudgeBarrierHit(tc.in)
			if got.Nullified != tc.wantNull || got.Broken != tc.wantBreak || got.ExtraDurabilityLoss != tc.wantExtra {
				t.Fatalf("got %+v, want null=%v break=%v extra=%v", got, tc.wantNull, tc.wantBreak, tc.wantExtra)
			}
			if got.NextHeatPct < tc.minNext-1e-6 || got.NextHeatPct > tc.maxNext+1e-6 {
				t.Fatalf("nextHeat=%v not in [%v,%v]", got.NextHeatPct, tc.minNext, tc.maxNext)
			}
		})
	}
}

func TestJudgeBarrierDecayAndOutOfCombatReset(t *testing.T) {
	h, br := JudgeBarrierDecay(20, false, 1.0, 2.0)
	if br || math.Abs(h-18.0) > 1e-6 {
		t.Fatalf("expected unbroken decay to 18%%, got (%v,%v)", h, br)
	}
	h, br = JudgeBarrierDecay(100, true, 4.9, Dt)
	if !br || h != 100 {
		t.Fatalf("expected broken barrier to stay broken before 5s, got (%v,%v)", h, br)
	}
	h, br = JudgeBarrierDecay(100, true, 5.0, Dt)
	if br || h != 0 {
		t.Fatalf("expected broken barrier reset after 5s unhit, got (%v,%v)", h, br)
	}
}

func TestThreeDrainsProximityAuraIncludesThirdPartyFairy(t *testing.T) {
	w := loadStep1TestWorld(t, "demo")
	p1 := w.AddPlayerWithUser(1201, "duelist_a", "m", 1)
	p2 := w.AddPlayerWithUser(1202, "duelist_b", "m", 1)

	w.mu.Lock()
	defer w.mu.Unlock()

	z := w.zones[0]
	z.Obstacles = nil
	a := w.actors[p1]
	b := w.actors[p2]
	a.MapID, b.MapID = 0, 0
	a.X, a.Y = 40.0, 40.0
	b.X, b.Y = 42.0, 40.0

	// Spawn a T13 fairy carrying '+' (skill drain) within 7m of the duel.
	fairyDef := w.npcDefsByType(13)[0]
	fairy := w.spawnNpcFromDef(0, fairyDef, 45.0, 40.0)
	fairy.Equipment["body"] = &config.ItemSpec{Name: "技抽羽衣", Kind: "DB", Effect: 50, Stack: 20, Flags: []string{"+"}}
	_ = fairy.Equipment["body"].Compile()
	w.syncZoneIndexLocked(true)

	resClose := w.ResolveCombatHit(a, b, CombatOpts{WeaponKey: "WK", DmgMult: 1.0})
	if !resClose.SkillDrained {
		t.Fatalf("expected 3rd-party T13 '+' aura at 3m to apply SkillDrained, got tags=%v", resClose.Tags)
	}

	// Move fairy outside 7m -> aura no longer interferes.
	fairy.X, fairy.Y = 60.0, 40.0
	w.syncZoneIndexLocked(true)
	resFar := w.ResolveCombatHit(a, b, CombatOpts{WeaponKey: "WK", DmgMult: 1.0})
	if resFar.SkillDrained {
		t.Fatalf("expected T13 '+' aura outside 7m NOT to trigger SkillDrained")
	}
}

func TestType92StatsRestoredAndWeaponAccessoryFlagsCollected(t *testing.T) {
	w := loadStep1TestWorld(t, "demo")
	w.mu.Lock()
	defer w.mu.Unlock()

	seedDef := w.npcDefsByType(92)[0]
	seed := w.spawnNpcFromDef(0, seedDef, 35.0, 35.0)
	if seed.MaxHP != 17 || seed.BaseDef != 99999 {
		t.Fatalf("expected T92 restored stats 17 HP / 99999 DEF, got %d HP / %d DEF", seed.MaxHP, seed.BaseDef)
	}
	seed.Equipment["weapon"] = &config.ItemSpec{Name: "焰火护印", Kind: "WF", Effect: 10, Stack: -1, Flags: []string{"B", "b"}}
	_ = seed.Equipment["weapon"].Compile()
	flags := JudgeArmorFlagsForCounterplay(true, seed.Equipment)
	mask := JudgeCollectBarrierMask(flags, false)
	if mask&(BarrierBitPhys|BarrierBitElem) != (BarrierBitPhys | BarrierBitElem) {
		t.Fatalf("expected T92 weapon B/b flags collected, got mask=%d flags=%v", mask, flags)
	}
	nonSeedFlags := JudgeArmorFlagsForCounterplay(false, seed.Equipment)
	if hasFlagToken(nonSeedFlags, "B") && seed.Equipment["body"] == nil {
		t.Fatalf("non-T92 actor must not collect weapon B flag as armor barrier")
	}
}
