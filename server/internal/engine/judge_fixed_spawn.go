package engine

import (
	"math"

	"dts2d/internal/config"
)

// Only called at wave creation. The zone actor index isn't populated yet.
func fixedNPCSpawn(z *MapZone, p config.Vec2, actors map[uint64]*Actor) (float64, float64, bool) {
	const clearance = .75 // includes the largest initial boss radius (0.70 m)
	clear := func(x, y float64) bool {
		if x < 0 || x >= MapSize || y < 0 || y >= MapSize ||
			circleHitsAnyObstacle(z, x, y, clearance) || pointNearNoSpawnTerrain(z, x, y, clearance) ||
			JudgeNpcForbidden(z.ZoneRegions, x, y) || JudgeArrivalInHazard(z.Meta.ID, z.Devices, x, y) {
			return false
		}
		for _, tr := range z.Traps {
			if TorusDistSq(x, y, tr.X, tr.Y, MapSize) < 2.5*2.5 {
				return false
			}
		}
		for _, a := range actors {
			if a.Alive && a.MapID == z.Meta.ID {
				gap := clearance + actorCollisionRadius(a)
				if TorusDistSq(x, y, a.X, a.Y, MapSize) < gap*gap {
					return false
				}
			}
		}
		return true
	}
	if clear(p.X, p.Y) {
		return p.X, p.Y, true
	}
	// A blocked anchor can shift locally without moving to a different landmark.
	for r := .5; r <= 5; r += .5 {
		for i := 0; i < 24; i++ {
			sn, cs := math.Sincos(float64(i) * math.Pi / 12)
			x, y := p.X+r*cs, p.Y+r*sn
			if clear(x, y) {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}
