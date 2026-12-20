package engine

import (
	"math"

	"dts2d/internal/config"
)

const (
	// BarrierMask bits exposed on ActorView for visual overheat ring & damage-control tick.
	BarrierBitPhys   uint8 = 1
	BarrierBitElem   uint8 = 2
	BarrierBitCap    uint8 = 4
	BarrierBitBroken uint8 = 8

	// DrainAuraMask bits exposed on ActorView for 7m proximity Three-Drains rings.
	DrainBitSkill uint8 = 1 // '+'
	DrainBitSoul  uint8 = 2 // '*'
	DrainBitMind  uint8 = 4 // '-'

	// DrainAuraRadiusM is the auto-active proximity aura radius for Three Drains (+ / * / -).
	DrainAuraRadiusM = 7.0

	// BarrierRapidWindowSec triggers an extra +5% overheat fail chance on back-to-back hits.
	BarrierRapidWindowSec = 3.0
	// BarrierDecayPerSec cools down unbroken barriers gradually while taking no hits.
	BarrierDecayPerSec = 1.0
	// BarrierOutOfCombatResetSec restores broken barriers after staying unhit for 5s.
	BarrierOutOfCombatResetSec = 5.0
)

// BarrierInput describes a single hit against a B (physical) or b (elemental) nullify barrier.
type BarrierInput struct {
	HasBarrier    bool
	AlreadyBroken bool
	CurHeatPct    float64
	MaxCapPct     float64 // 100.0 default, 5.0 for 便当盒 / 黑色奪魂曲
	RawDmg        float64
	LastHitAgo    float64
	HasPierce     bool // 'n' for B, 'y' for b
	HighExplosive bool // c5_higheg adds +50% pierce heat instead of silently bypassing
	RollPct       float64
}

// BarrierOutcome reports the deterministic result of evaluating a nullify barrier hit.
type BarrierOutcome struct {
	Nullified           bool
	Pierced             bool
	Broken              bool
	ExtraDurabilityLoss bool
	NextHeatPct         float64
	HeatAdded           float64
	FailChancePct       float64
}

// JudgeBarrierHit evaluates a B/b nullify barrier with progressive overheat and n/y 25% pierce.
// First unpierced hit starts at 0% fail chance (guaranteed block); first failed roll breaks the barrier.
// Pure predicate: mutates no state, acquires no locks, emits no side effects.
func JudgeBarrierHit(in BarrierInput) BarrierOutcome {
	if !in.HasBarrier {
		return BarrierOutcome{NextHeatPct: in.CurHeatPct}
	}
	maxCap := in.MaxCapPct
	if maxCap <= 0 {
		maxCap = 100.0
	}
	if in.AlreadyBroken {
		return BarrierOutcome{
			Nullified:   false,
			Broken:      true,
			NextHeatPct: math.Min(maxCap, in.CurHeatPct),
		}
	}

	pierceBoost := 0.0
	if in.HighExplosive {
		pierceBoost = 50.0
	} else if in.HasPierce {
		pierceBoost = 25.0
	}
	// Pre-hit heat determines fail probability (unpierced hit #1 at 0% is guaranteed to block).
	failChance := in.CurHeatPct + pierceBoost
	if failChance > maxCap {
		failChance = maxCap
	}
	if failChance < 0 {
		failChance = 0
	}

	rawDelta := in.RawDmg / 150.0
	if rawDelta < 2.0 {
		rawDelta = 2.0
	} else if rawDelta > 35.0 {
		rawDelta = 35.0
	}
	rapidBonus := 0.0
	if in.LastHitAgo >= 0 && in.LastHitAgo <= BarrierRapidWindowSec {
		rapidBonus = 5.0
	}
	heatAdd := rawDelta + rapidBonus
	if in.HighExplosive {
		heatAdd = math.Max(heatAdd, 50.0)
	} else if in.HasPierce {
		heatAdd = math.Max(heatAdd, 25.0)
	}
	nextHeat := math.Min(maxCap, in.CurHeatPct+heatAdd)

	failed := in.RollPct < failChance
	if failed {
		return BarrierOutcome{
			Nullified:           false,
			Pierced:             in.HasPierce || in.HighExplosive,
			Broken:              true,
			ExtraDurabilityLoss: true,
			NextHeatPct:         maxCap,
			HeatAdded:           heatAdd,
			FailChancePct:       failChance,
		}
	}
	return BarrierOutcome{
		Nullified:     true,
		Broken:        false,
		NextHeatPct:   nextHeat,
		HeatAdded:     heatAdd,
		FailChancePct: failChance,
	}
}

// JudgeBarrierDecay cools unbroken barriers by -1%/sec and resets broken barriers after 5s unhit.
// Pure predicate: mutates no state and acquires no locks.
func JudgeBarrierDecay(heatPct float64, broken bool, lastDamagedAgo, dt float64) (float64, bool) {
	if dt < 0 {
		dt = 0
	}
	if broken {
		if lastDamagedAgo >= BarrierOutOfCombatResetSec {
			return 0, false
		}
		return heatPct, true
	}
	if lastDamagedAgo >= BarrierOutOfCombatResetSec {
		return 0, false
	}
	if heatPct <= 0 {
		return 0, false
	}
	next := heatPct - BarrierDecayPerSec*dt
	if next < 0 {
		next = 0
	}
	return next, false
}

// JudgeCollectBarrierMask computes the compact ActorView.BarrierMask bitfield from defensive flags.
// Pure predicate: mutates no state and acquires no locks.
func JudgeCollectBarrierMask(defFlags []string, broken bool) uint8 {
	var mask uint8
	if hasFlagToken(defFlags, "B") {
		mask |= BarrierBitPhys
	}
	if hasFlagToken(defFlags, "b") {
		mask |= BarrierBitElem
	}
	if hasFlagToken(defFlags, "h") {
		mask |= BarrierBitCap
	}
	if mask != 0 && broken {
		mask |= BarrierBitBroken
	}
	return mask
}

// JudgeCollectDrainAuraMask computes the compact ActorView.DrainAuraMask bitfield from equipped flags.
// Pure predicate: mutates no state and acquires no locks.
func JudgeCollectDrainAuraMask(flags []string) uint8 {
	var mask uint8
	if hasFlagToken(flags, "+") {
		mask |= DrainBitSkill
	}
	if hasFlagToken(flags, "*") {
		mask |= DrainBitSoul
	}
	if hasFlagToken(flags, "-") {
		mask |= DrainBitMind
	}
	return mask
}

// JudgeDrainAuraActive reports whether a distance squared lies inside the proximity aura radius.
// Pure predicate: mutates no state and acquires no locks.
func JudgeDrainAuraActive(distSq, radiusM float64) bool {
	if radiusM <= 0 {
		return false
	}
	return distSq <= radiusM*radiusM
}

// JudgeArmorFlagsForCounterplay returns defensive counterplay flags (B/b/h/A/a).
// Fixes E-19 by including weapon-slot flags for Type 92 fireseeds while keeping durability strictly armor-only.
// Pure predicate: mutates no state and acquires no locks.
func JudgeArmorFlagsForCounterplay(isType92 bool, eq map[string]*config.ItemSpec) []string {
	if eq == nil {
		return nil
	}
	if isType92 {
		return collectFlagsFromSlots(eq, []string{"body", "head", "arm", "foot", "accessory", "weapon"})
	}
	return collectFlagsFromSlots(eq, []string{"body", "head", "arm", "foot", "accessory"})
}
