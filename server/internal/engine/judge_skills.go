package engine

import (
	"math"
	"strings"

	"dts2d/internal/config"
)

// SkillSource tracks where an ActorSkillInstance originated so updates/evolutions revoke cleanly.
type SkillSource string

const (
	SkillSourceClub   SkillSource = "club"
	SkillSourceNpcKit SkillSource = "npc_kit"
	SkillSourceTitle  SkillSource = "title"
	SkillSourceBook   SkillSource = "book"
	SkillSourceBuff   SkillSource = "buff"
	SkillSourceEquip  SkillSource = "equip"
)

func baseWeaponClass(kind string) string {
	k := strings.ToUpper(strings.TrimSpace(kind))
	if k == "" {
		return "WN"
	}
	switch {
	case strings.HasPrefix(k, "WP"), strings.HasPrefix(k, "WN"):
		return "WP"
	case strings.HasPrefix(k, "WK"):
		return "WK"
	case strings.HasPrefix(k, "WC"), strings.HasPrefix(k, "WB"):
		return "WC"
	case strings.HasPrefix(k, "WG"), strings.HasPrefix(k, "WJ"):
		return "WG"
	case strings.HasPrefix(k, "WD"):
		return "WD"
	case strings.HasPrefix(k, "WF"):
		return "WF"
	default:
		if len(k) >= 2 {
			return k[:2]
		}
		return k
	}
}

// JudgeSkillWeaponMatch reports whether a skill module applies for the equipped weapon key.
// If def has no WeaponKinds restriction, returns true. NPCs may ignore weapon restriction for club-granted
// cross-weapon passives like c9_spirit.
// Pure predicate: mutates no state and acquires no locks.
func JudgeSkillWeaponMatch(def *config.SkillModuleDef, wepKey string, isBot bool) bool {
	if def == nil || len(def.WeaponKinds) == 0 {
		return true
	}
	wk := strings.ToUpper(strings.TrimSpace(wepKey))
	for _, allowed := range def.WeaponKinds {
		ak := strings.ToUpper(strings.TrimSpace(allowed))
		if ak == "" || ak == wk {
			return true
		}
		if (ak == "WN" && wk == "WP") || (ak == "WP" && wk == "WN") {
			return true
		}
		if (ak == "WB" && wk == "WC") || (ak == "WC" && wk == "WB") {
			return true
		}
		if (ak == "WJ" && wk == "WG") || (ak == "WG" && wk == "WJ") {
			return true
		}
	}
	return isBot && def.ID == "c9_spirit"
}

// JudgeSkillAvailableForOwner enforces scope ownership rules between players and NPCs.
// Pure predicate: mutates no state and acquires no locks.
func JudgeSkillAvailableForOwner(def *config.SkillModuleDef, isBot bool, source SkillSource) bool {
	if def == nil {
		return false
	}
	if isBot {
		return def.Scope != config.SkillScopePlayerOnly && def.Scope != config.SkillScopeTitleOnly
	}
	if def.Scope == config.SkillScopeNpcOnly {
		return false
	}
	if def.Scope == config.SkillScopeTitleOnly && source != SkillSourceTitle {
		return false
	}
	return true
}

// JudgeShieldAbsorb computes energy shield damage absorption (electric 'e' hits deplete shield 2x faster).
// Pure predicate: mutates no state and acquires no locks.
func JudgeShieldAbsorb(shieldHP, rawDmg int, hasElectric bool) (absorbed, remainingShield, remainingDmg int) {
	if shieldHP <= 0 || rawDmg <= 0 {
		return 0, maxInt(0, shieldHP), maxInt(0, rawDmg)
	}
	mult := 1
	if hasElectric {
		mult = 2
	}
	drain := rawDmg * mult
	if drain <= shieldHP {
		return rawDmg, shieldHP - drain, 0
	}
	absorbed = (shieldHP + mult - 1) / mult
	if absorbed > rawDmg {
		absorbed = rawDmg
	}
	return absorbed, 0, rawDmg - absorbed
}

// JudgeC7ShieldParams returns shield HP and cooldown for Club 7 c7_shield passive.
// Pure predicate: mutates no state and acquires no locks.
func JudgeC7ShieldParams(lv int) (shieldHP int, hpPctGate float64, cdSec float64) {
	lv = clampInt(lv, 0, 5)
	hpTbl := []int{110, 160, 210, 260, 310, 355}
	gateTbl := []float64{0.35, 0.42, 0.50, 0.58, 0.65, 0.70}
	cdTbl := []float64{150, 125, 105, 85, 65, 45}
	return hpTbl[lv], gateTbl[lv], cdTbl[lv]
}

// JudgeC8ExpertBonus returns elemental damage multiplier bonus for c8_expert (Lv0..4 -> +10%..50%).
// Pure predicate: mutates no state and acquires no locks.
func JudgeC8ExpertBonus(lv int) float64 {
	lv = clampInt(lv, 0, 4)
	return 0.10 + 0.10*float64(lv)
}

// JudgeC8InfiltProc returns extra poison hit count and poison infliction chance for c8_infilt.
// Pure predicate: mutates no state and acquires no locks.
func JudgeC8InfiltProc(lv int) (extraHits int, poisonPct int) {
	lv = clampInt(lv, 0, 6)
	if lv <= 0 {
		return 0, 0
	}
	extraHits = 1
	if lv >= 3 {
		extraHits = 2
	}
	if lv >= 5 {
		extraHits = 3
	}
	return extraHits, lv * 10
}

// JudgeC10InsightBonus returns damage multiplier and evade bonus when self proficiency exceeds target's.
// Pure predicate: mutates no state and acquires no locks.
func JudgeC10InsightBonus(lv, selfProf, targetProf int) (dmgMult, evadeBonusPct float64) {
	if selfProf <= targetProf {
		return 1.0, 0
	}
	lv = clampInt(lv, 0, 4)
	dmgMult = 1.0 + float64(5+lv*5)/100.0
	evadeBonusPct = float64(3 + lv*4)
	return dmgMult, evadeBonusPct
}

// JudgeC13QuickChance returns follow-up strike probability (0..90%) for c13_quick.
// Pure predicate: mutates no state and acquires no locks.
func JudgeC13QuickChance(lv int, hasWingchun, hasDuelBuff bool) int {
	lv = clampInt(lv, 0, 4)
	pct := 10 + lv*5
	if hasWingchun {
		pct += 15
	}
	if hasDuelBuff {
		pct += 20
	}
	if pct > 90 {
		pct = 90
	}
	return pct
}

// JudgeRedMatchShieldMult reduces damage by 80% when attacker weapon class mismatches boss's held weapon class.
// Pure predicate: mutates no state and acquires no locks.
func JudgeRedMatchShieldMult(bossWepKey, attackerWepKey string) float64 {
	if baseWeaponClass(bossWepKey) == baseWeaponClass(attackerWepKey) {
		return 1.0
	}
	return 0.20
}

// JudgeNpcSkillTriggerReady checks whether an NPC skill meets its CD, range, HP, and optional rage gates.
// Pure predicate: mutates no state and acquires no locks.
func JudgeNpcSkillTriggerReady(trig config.SkillAITriggerDef, cdLeft, distM, hpPct float64, rage int) bool {
	if cdLeft > 0 {
		return false
	}
	if trig.MinRangeM > 0 && distM < trig.MinRangeM {
		return false
	}
	if trig.MaxRangeM > 0 && distM > trig.MaxRangeM {
		return false
	}
	if trig.HPPctMax > 0 && hpPct > trig.HPPctMax {
		return false
	}
	if trig.UseRage && trig.RageCost > 0 && rage < trig.RageCost {
		return false
	}
	if math.IsNaN(distM) || math.IsNaN(hpPct) {
		return false
	}
	return true
}
