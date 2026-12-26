package engine

import "strings"

// JudgeProjectileSpriteKey returns the canonical registered projectile spriteKey for a projectile.
// Thrown WC weapons return "" because they directly render the weapon's own IconID sprite.
func JudgeProjectileSpriteKey(kind, weaponKey, shape, arrowElem string) string {
	k := strings.TrimSpace(kind)
	wk := strings.ToUpper(strings.TrimSpace(weaponKey))
	sh := strings.TrimSpace(shape)

	if k == "thrown" || wk == "WC" {
		return ""
	}
	if k == "arrow" || wk == "WB" {
		switch strings.TrimSpace(arrowElem) {
		case "u":
			return "proj_wb_arrow_fire"
		case "p":
			return "proj_wb_arrow_poison"
		case "d":
			return "proj_wb_arrow_blast"
		case "e":
			return "proj_wb_arrow_charge"
		default:
			return "proj_wb_arrow"
		}
	}
	switch {
	case k == "cannon" || sh == "cannon":
		return "proj_wg_cannon"
	case k == "shotgun" || sh == "pellet" || sh == "shotgun":
		return "proj_wg_pellet"
	case k == "gas" || sh == "gas":
		return "proj_wg_gas"
	case k == "bullet" && (wk == "WG" || wk == "WJ" || wk == ""):
		return "proj_wg_bullet"
	}
	if wk == "WF" || k == "wf_orb" || k == "talisman" {
		if sh != "" {
			return "proj_wf_" + sh
		}
		return "proj_wf_talisman"
	}
	return ""
}
