package engine

import (
	"math"

	"dts2d/internal/config"
)

// JudgePointInPolygon returns true when (px, py) lies inside or on the edges of a simple polygon (ray-casting).
// Pure stateless geometry predicate.
func JudgePointInPolygon(px, py float64, pts []config.Vec2) bool {
	n := len(pts)
	if n < 3 {
		return false
	}
	inside := false
	j := n - 1
	for i := 0; i < n; i++ {
		xi, yi := pts[i].X, pts[i].Y
		xj, yj := pts[j].X, pts[j].Y
		if ((yi > py) != (yj > py)) && (px < (xj-xi)*(py-yi)/(yj-yi)+xi) {
			inside = !inside
		}
		j = i
	}
	return inside
}

// JudgePointInZoneRegion reports whether (px, py) lies inside zr (supports rect, circle, and polygon).
func JudgePointInZoneRegion(px, py float64, zr config.ZoneRegion) bool {
	switch zr.Shape {
	case "rect":
		return px >= zr.X && px <= zr.X+zr.W && py >= zr.Y && py <= zr.Y+zr.H
	case "circle":
		dx := px - zr.CX
		dy := py - zr.CY
		return dx*dx+dy*dy <= zr.R*zr.R
	case "polygon":
		// Mirrored terrain uses the same inclusive collision edge as movement.
		if zr.W > 0 && zr.H > 0 && (JudgeRegionHasTag(zr, "water_deep") || JudgeRegionHasTag(zr, "water_wadeable") || JudgeRegionHasTag(zr, "void")) {
			return obstacleContains(px, py, config.RectObstacle{X: zr.X, Y: zr.Y, W: zr.W, H: zr.H, Points: zr.Points})
		}
		return JudgePointInPolygon(px, py, zr.Points)
	default:
		return false
	}
}

// JudgeRegionHasTag reports whether zr carries semantic tag.
func JudgeRegionHasTag(zr config.ZoneRegion, tag string) bool {
	for _, t := range zr.Tags {
		if t == tag {
			return true
		}
	}
	return false
}

// JudgePointHasZoneTag checks whether any ZoneRegion covering (px, py) carries tag.
func JudgePointHasZoneTag(regions []config.ZoneRegion, px, py float64, tag string) bool {
	for i := range regions {
		if JudgeRegionHasTag(regions[i], tag) && JudgePointInZoneRegion(px, py, regions[i]) {
			return true
		}
	}
	return false
}

// JudgePointInWaterRegion reports whether (px, py) falls inside any water_deep or water_wadeable region.
func JudgePointInWaterRegion(regions []config.ZoneRegion, px, py float64) (deep, wadeable bool) {
	for i := range regions {
		isDeep := JudgeRegionHasTag(regions[i], "water_deep")
		isWadeable := JudgeRegionHasTag(regions[i], "water_wadeable")
		if (!isDeep && !isWadeable) || !JudgePointInZoneRegion(px, py, regions[i]) {
			continue
		}
		deep = deep || isDeep
		wadeable = wadeable || isWadeable
	}
	return deep, wadeable
}

// JudgeZoneWeatherExposure resolves dynamic weather exposure at (px, py) using indoor_shelter regions.
func JudgeZoneWeatherExposure(defaultExposure float64, regions []config.ZoneRegion, px, py float64) float64 {
	if JudgePointHasZoneTag(regions, px, py, "indoor_shelter") {
		return 0
	}
	return defaultExposure
}

// JudgeSpawnBlockedByZone reports whether ground loot or traps are forbidden at (px, py) by semantic regions.
func JudgeSpawnBlockedByZone(regions []config.ZoneRegion, px, py float64, isTrap bool) bool {
	if isTrap && JudgePointHasZoneTag(regions, px, py, "no_trap_spawn") {
		return true
	}
	if !isTrap && JudgePointHasZoneTag(regions, px, py, "no_loot_spawn") {
		return true
	}
	deep, wade := JudgePointInWaterRegion(regions, px, py)
	return deep || wade
}

// JudgeHasAnyZoneTag reports whether at least one ZoneRegion carries semantic tag.
func JudgeHasAnyZoneTag(regions []config.ZoneRegion, tag string) bool {
	for i := range regions {
		if JudgeRegionHasTag(regions[i], tag) {
			return true
		}
	}
	return false
}

// JudgePlayerTPForbidden reports whether players must not spawn, teleport, or evacuate into (px, py).
func JudgePlayerTPForbidden(regions []config.ZoneRegion, px, py float64) bool {
	deep, wade := JudgePointInWaterRegion(regions, px, py)
	if deep || wade {
		return true
	}
	return JudgePointHasZoneTag(regions, px, py, "no_player_tp")
}

// JudgeSmallChestBlockedByZone enforces Governance Rule 3.6: no fallback chest_supply in water,
// no_loot_spawn, player_tp_safe, or no_player_tp regions.
func JudgeSmallChestBlockedByZone(regions []config.ZoneRegion, px, py float64) bool {
	if JudgeSpawnBlockedByZone(regions, px, py, false) {
		return true
	}
	if JudgePointHasZoneTag(regions, px, py, "player_tp_safe") {
		return true
	}
	return JudgePointHasZoneTag(regions, px, py, "no_player_tp")
}

// JudgePlayerSafeTP reports whether (px, py) is inside an explicit player_tp_safe zone and not forbidden.
func JudgePlayerSafeTP(regions []config.ZoneRegion, px, py float64) bool {
	if JudgePlayerTPForbidden(regions, px, py) {
		return false
	}
	return JudgePointHasZoneTag(regions, px, py, "player_tp_safe")
}

// JudgeNpcForbidden reports whether NPCs must avoid (px, py).
func JudgeNpcForbidden(regions []config.ZoneRegion, px, py float64) bool {
	deep, wade := JudgePointInWaterRegion(regions, px, py)
	if deep || wade {
		return true
	}
	return JudgePointHasZoneTag(regions, px, py, "npc_forbidden")
}

// JudgeZoneRegionDistanceSq returns squared Euclidean distance from (px, py) to the center of a ZoneRegion.
func JudgeZoneRegionDistanceSq(px, py float64, zr config.ZoneRegion) float64 {
	var cx, cy float64
	switch zr.Shape {
	case "rect":
		cx, cy = zr.X+zr.W*0.5, zr.Y+zr.H*0.5
	case "circle":
		cx, cy = zr.CX, zr.CY
	case "polygon":
		if len(zr.Points) > 0 {
			for _, pt := range zr.Points {
				cx += pt.X
				cy += pt.Y
			}
			inv := 1.0 / float64(len(zr.Points))
			cx *= inv
			cy *= inv
		}
	}
	return math.Pow(px-cx, 2) + math.Pow(py-cy, 2)
}
