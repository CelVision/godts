package engine

import (
	"math"
	"strings"
)

// JudgeSoftSeparation computes a gentle torus-aware push vector separating actor A from B
// when their centers fall within minDist meters.
// Pure predicate: mutates no state and acquires no locks.
func JudgeSoftSeparation(ax, ay, bx, by, minDist, mapSize float64) (dx, dy float64, overlapped bool) {
	if minDist <= 0 || mapSize <= 0 {
		return 0, 0, false
	}
	rx := WrapDelta(ax-bx, mapSize)
	ry := WrapDelta(ay-by, mapSize)
	distSq := rx*rx + ry*ry
	if distSq >= minDist*minDist {
		return 0, 0, false
	}
	if distSq < 1e-8 {
		// Exact overlap fallback: push along +X gently to avoid NaN normal.
		return minDist * 0.25, 0, true
	}
	dist := math.Sqrt(distSq)
	pen := (minDist - dist) * 0.5
	return (rx / dist) * pen, (ry / dist) * pen, true
}

// JudgeKnockbackImpulse returns the impulse speed (m/s) and duration (s) imparted by a hit.
// Super-armored targets ignore knockback; bosses take heavily damped knockback.
// Pure predicate: mutates no state and acquires no locks.
func JudgeKnockbackImpulse(wepKey, weaponClass string, dmgRatio float64, targetSuperArmored, targetIsBoss bool) (speedMps, durSec float64) {
	if targetSuperArmored {
		return 0, 0
	}
	wk := strings.ToUpper(strings.TrimSpace(wepKey))
	wc := strings.ToLower(strings.TrimSpace(weaponClass))

	switch {
	case wk == "WD" || wc == "wg_cannon":
		speedMps, durSec = 6.5, 0.16
	case wc == "wp_heavy_club" || wc == "wj_heavy":
		speedMps, durSec = 5.4, 0.15
	case wc == "wg_shotgun":
		speedMps, durSec = 4.6, 0.12
	case wk == "WP":
		speedMps, durSec = 3.8, 0.12
	case wk == "WK" || wk == "WB" || wk == "WC":
		speedMps, durSec = 2.6, 0.10
	case wk == "WG" || wk == "WF":
		speedMps, durSec = 1.9, 0.08
	default:
		speedMps, durSec = 2.0, 0.08
	}

	if dmgRatio > 0.15 {
		scale := 1.0 + math.Min(0.45, (dmgRatio-0.15)*0.9)
		speedMps *= scale
	}
	if targetIsBoss {
		speedMps *= 0.35
		durSec *= 0.65
	}
	if speedMps < 0.2 || durSec < 0.02 {
		return 0, 0
	}
	return speedMps, durSec
}
