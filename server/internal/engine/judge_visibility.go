package engine

import (
	"math"

	"dts2d/internal/config"
)

// The mask is already rotated into the world bounds. All leaves of a single
// placement share one hiding zone, even across the torus seam.
func bushContains(b *config.RectObstacle, x, y float64) bool {
	dx := WrapDelta(x-(b.X+b.W*.5), MapSize) + b.W*.5
	dy := WrapDelta(y-(b.Y+b.H*.5), MapSize) + b.H*.5
	if dx < 0 || dx > b.W || dy < 0 || dy > b.H {
		return false
	}
	m := b.BushMask
	if m == nil {
		return true
	}
	col := min(int(dx*float64(m.Cols)/b.W), m.Cols-1)
	row := min(int(dy*float64(m.Rows)/b.H), m.Rows-1)
	i := row*m.Cols + col
	return m.Bits[i/8]&(1<<uint(i%8)) != 0
}

func bushIndexAt(z *MapZone, x, y float64) int {
	if z == nil {
		return -1
	}
	for i := range z.Bushes {
		if bushContains(&z.Bushes[i], x, y) {
			return i
		}
	}
	return -1
}

func actorInBush(z *MapZone, a *Actor) bool {
	if z == nil || a == nil {
		return false
	}
	return bushIndexAt(z, a.X, a.Y) >= 0
}

func actorInSmokeOrBush(z *MapZone, a *Actor) bool {
	if z == nil || a == nil {
		return false
	}
	if bushIndexAt(z, a.X, a.Y) >= 0 {
		return true
	}
	for _, sm := range z.Smokes {
		if TorusDistSq(a.X, a.Y, sm.X, sm.Y, MapSize) <= sm.RadiusM*sm.RadiusM {
			return true
		}
	}
	return false
}

// JudgeStealthHidden reports whether Club-5 active stealth hides a target at distance squared distSq.
// Pure predicate: mutates no state and acquires no locks.
func JudgeStealthHidden(isStealthing bool, revealedTimer float64, distSq, revealRadiusM float64) bool {
	if !isStealthing || revealedTimer > 0 {
		return false
	}
	if revealRadiusM <= 0 {
		revealRadiusM = 2.5
	}
	return distSq > revealRadiusM*revealRadiusM
}

// JudgeVisionRangeM computes final circular sight radius after weather multiplier and passive bonuses.
func JudgeVisionRangeM(baseVisionM, weatherMult, bonusM float64) float64 {
	return baseVisionM*weatherMult + bonusM
}

func (w *SimWorld) isHiddenFrom(target, viewer *Actor, d2 float64) bool {
	if target.ID == viewer.ID {
		return false
	}
	if target.PhaseLeft > 0 {
		if viewer != nil && viewer.IsBot {
			return true
		}
		// Completely invisible to enemy players until the final 0.5s pre-reveal spectral ghost window.
		if target.PhaseLeft > 0.5 {
			return true
		}
	}
	if viewer != nil && viewer.IsBot && isTeleportInvuln(target) {
		return true
	}
	detR := 2.5
	if w.gd != nil {
		if club, ok := w.gd.ClubsByID[5]; ok && club.Mobility.DetectRadiusM > 0 {
			detR = club.Mobility.DetectRadiusM
		}
	}
	if JudgeStealthHidden(target.IsStealthing, target.RevealedTimer, d2, detR) {
		return true
	}
	z := w.zones[viewer.MapID]
	if z != nil {
		if target.BushRevealLeft <= 0 {
			tb := bushIndexAt(z, target.X, target.Y)
			if tb >= 0 && !bushContains(&z.Bushes[tb], viewer.X, viewer.Y) {
				return true
			}
		}
		for _, sm := range z.Smokes {
			targetInSmoke := TorusDistSq(target.X, target.Y, sm.X, sm.Y, MapSize) <= sm.RadiusM*sm.RadiusM
			viewerInSmoke := TorusDistSq(viewer.X, viewer.Y, sm.X, sm.Y, MapSize) <= sm.RadiusM*sm.RadiusM
			if !viewerInSmoke {
				if targetInSmoke {
					return true
				}
				dx := WrapDelta(target.X-viewer.X, MapSize)
				dy := WrapDelta(target.Y-viewer.Y, MapSize)
				dist := math.Hypot(dx, dy)
				if dist > 1e-6 {
					if _, hit := segmentCircleHitTorus(viewer.X, viewer.Y, dx/dist, dy/dist, dist, sm.X, sm.Y, sm.RadiusM); hit {
						return true
					}
				}
			}
		}
		if segmentBlockedByVisionWall(z, viewer.X, viewer.Y, target.X, target.Y) {
			return true
		}
	}
	return false
}

func (w *SimWorld) actorVisionBonusM(a *Actor) float64 {
	if a == nil {
		return 0
	}
	b := 0.0
	if a.ClubID == 3 && w.isClubWeaponMatched(a) && a.Level >= 9 {
		b += 1.5 // c3_hawkeye 枭眼
	}
	if a.ClubID == 5 && a.Level >= 3 && a.SkillChoices != nil && a.SkillChoices["c5_focus"] == "1" {
		b += 1.8 // c5_focus 索敌
	}
	return b
}

func (w *SimWorld) actorItemSenseM(a *Actor, base float64) float64 {
	r := base
	if a != nil && actorHasSkill(a, "c5_focus", 5) && a.Level >= 3 && a.SkillChoice("c5_focus", "0") == "2" {
		r += 3.0 // c5_focus 探物
	}
	if a != nil && !a.IsBot && a.HasSkill("title_sense_boost") {
		r += 2.0 // 头衔独占：寻星嗅觉
	}
	return r
}

func (w *SimWorld) canSeeActor(viewer, target *Actor) bool {
	if viewer.ID == target.ID {
		return true
	}
	if viewer.MapID != target.MapID {
		return false
	}
	if areTeammates(viewer, target) {
		return true
	}
	dx := WrapDelta(target.X-viewer.X, MapSize)
	dy := WrapDelta(target.Y-viewer.Y, MapSize)
	d2 := dx*dx + dy*dy
	if w.isHiddenFrom(target, viewer, d2) {
		return false
	}
	stance := w.gd.CombatMath.Stances[stanceOrder[viewer.StanceIdx]]
	r := JudgeVisionRangeM(stance.EnemyVisionM, WeatherVisionMult(w.Match.WeatherID)*actorTerrainVisionMult(w.zones[viewer.MapID], viewer), w.actorVisionBonusM(viewer))
	if d2 <= r*r {
		return true
	}
	if scopeR := w.actorScopeFogRadiusLocked(viewer); scopeR > 0 && viewer.LastInput.AimDistM > 0 {
		maxDist := w.weaponProfileForActor(viewer).RangeM
		if maxDist < 21.0 {
			maxDist = 21.0
		}
		d := clampFloat(viewer.LastInput.AimDistM, 0, maxDist)
		cx := WrapCoord(viewer.X+math.Cos(viewer.AimYaw)*d, MapSize)
		cy := WrapCoord(viewer.Y+math.Sin(viewer.AimYaw)*d, MapSize)
		if TorusDistSq(target.X, target.Y, cx, cy, MapSize) <= scopeR*scopeR {
			return true
		}
	}
	if viewer.ClubID == 4 && w.isClubWeaponMatched(viewer) {
		bonusR := r + 7.5
		if d2 <= bonusR*bonusR {
			ang := math.Atan2(dy, dx)
			if math.Abs(normalizeAngle(ang-viewer.AimYaw)) <= (28.0 * math.Pi / 180.0) {
				return true
			}
		}
	}
	return false
}
