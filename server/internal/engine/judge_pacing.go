package engine

import (
	"fmt"
	"math"
)

// JudgeShopAvailability validates stage lock ('area') and remaining stock ('num') for a shop entry.
// stock < 0 represents unlimited stock.
// Pure predicate: mutates no state and acquires no locks.
func JudgeShopAvailability(entryArea, restrictStage int, mode string, stock, wantQty int) string {
	if mode != "demo" && entryArea > restrictStage {
		return fmt.Sprintf("该商品需进入第 %d 禁后才开放购买。", entryArea)
	}
	if stock >= 0 && wantQty > stock {
		if stock == 0 {
			return "该商品已售罄。"
		}
		return fmt.Sprintf("商品库存不足（剩余 %d 件）。", stock)
	}
	return ""
}

// JudgeModeDensityScale scales quick-mode map_99 loot and Type 90 mob density proportionally to map count.
// Pure predicate: mutates no state and acquires no locks.
func JudgeModeDensityScale(mode string, totalMaps int) float64 {
	if mode != "quick" || totalMaps <= 0 || totalMaps >= 35 {
		return 1.0
	}
	s := float64(totalMaps) / 35.0
	if s < 0.25 {
		return 0.25
	}
	return s
}

// JudgeNextRestrictedEnd computes the next restricted count while guaranteeing a 1-map final showdown stage
// before closing the very last open zone.
// Pure predicate: mutates no state and acquires no locks.
func JudgeNextRestrictedEnd(curRestricted, areaAdd, totalMaps int) (nextEnd int, allClosed bool) {
	if totalMaps <= 0 || curRestricted >= totalMaps {
		return totalMaps, true
	}
	if areaAdd <= 0 {
		areaAdd = 1
	}
	cand := curRestricted + areaAdd
	if cand >= totalMaps {
		if totalMaps-curRestricted > 1 {
			return totalMaps - 1, false
		}
		return totalMaps, true
	}
	return cand, false
}

const (
	LegacyValidLimit = 300
	LegacyComboLimit = 50
	LegacyDeathLimit = 160
	LegacyDeathDeno  = 20
	LegacyDeathNume  = 20
)

// JudgeLegacyComboDeathThreshold computes legacy PHPDTS dynamic combo death threshold:
// deathlimit + ceil(validPlayers / deathdeno) * deathnume.
// Pure predicate: mutates no state and acquires no locks.
func JudgeLegacyComboDeathThreshold(deathLimit, deathDeno, deathNume, validPlayers int) int {
	if deathLimit <= 0 {
		return 0
	}
	if deathDeno <= 0 || deathNume <= 0 || validPlayers <= 0 {
		return deathLimit
	}
	return deathLimit + ((validPlayers+deathDeno-1)/deathDeno)*deathNume
}

// JudgeLegacyDeathComboStep mirrors legacy advance_gamestate() death-count combo evaluation.
// Returns enterCombo=true when totalDeaths >= real threshold, or updated=true when combonum rises (comboupdate).
// Pure predicate: mutates no state and acquires no locks.
func JudgeLegacyDeathComboStep(mode string, phase MatchPhase, totalDeaths, validPlayers, currentThreshold, deathLimit, deathDeno, deathNume int) (enterCombo bool, nextThreshold int, updated bool) {
	if mode != "standard" || (phase != MatchPhaseActive && phase != MatchPhaseStopEntry) || deathLimit <= 0 {
		return false, currentThreshold, false
	}
	if currentThreshold <= 0 {
		currentThreshold = deathLimit
	}
	if totalDeaths < currentThreshold {
		return false, currentThreshold, false
	}
	real := JudgeLegacyComboDeathThreshold(deathLimit, deathDeno, deathNume, validPlayers)
	if totalDeaths >= real {
		return true, real, false
	}
	return false, real, real != currentThreshold
}

// JudgeAutoComboByDeaths triggers automatic combo phase in standard 35-map rooms at 180 cumulative deaths.
// Pure predicate: mutates no state and acquires no locks.
func JudgeAutoComboByDeaths(mode string, phase MatchPhase, totalDeaths int) bool {
	return mode == "standard" && (phase == MatchPhaseActive || phase == MatchPhaseStopEntry) && totalDeaths >= 180
}

// JudgeDuelRestrictInterval accelerates restriction countdowns once Duel mode is active.
// Pure predicate: mutates no state and acquires no locks.
func JudgeDuelRestrictInterval(mode string, baseSec float64) float64 {
	capSec := 120.0
	if mode == "quick" {
		capSec = 90.0
	}
	if baseSec <= 0 {
		return capSec
	}
	return math.Min(baseSec, capSec)
}
