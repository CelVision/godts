package engine

import "dts2d/internal/config"

const (
	// WaterWadeMoveSpeedMult applies Rule #8 shallow-water wading slowdown (x0.60 speed).
	WaterWadeMoveSpeedMult = 0.60
	// WaterWadeVisionMult applies Rule #8 shallow-water vision reduction (x0.68 sight range).
	WaterWadeVisionMult = 0.68
)

// JudgeTerrainZoneMoveSpeedMult returns the movement multiplier for a terrain zone kind.
func JudgeTerrainZoneMoveSpeedMult(kind string) float64 {
	if kind == "water_wadeable" {
		return WaterWadeMoveSpeedMult
	}
	return 1.0
}

// JudgeTerrainZoneVisionMult returns the vision multiplier for a terrain zone kind.
func JudgeTerrainZoneVisionMult(kind string) float64 {
	if kind == "water_wadeable" {
		return WaterWadeVisionMult
	}
	return 1.0
}

// JudgeTerrainBlocksSpawn reports whether items, chests, or actors may spawn inside a terrain zone.
func JudgeTerrainBlocksSpawn(kind string) bool {
	return kind == "water_wadeable" || kind == "water_deep" || kind == "void"
}

func terrainZoneAt(z *MapZone, x, y float64) (config.RectObstacle, bool) {
	if z == nil || len(z.TerrainZones) == 0 {
		return config.RectObstacle{}, false
	}
	for _, tz := range z.TerrainZones {
		if tz.W <= 0 || tz.H <= 0 {
			continue
		}
		if obstacleContains(x, y, tz) {
			return tz, true
		}
	}
	return config.RectObstacle{}, false
}

func actorInWater(z *MapZone, a *Actor) bool {
	if z == nil || a == nil {
		return false
	}
	tz, ok := terrainZoneAt(z, a.X, a.Y)
	return ok && tz.Kind == "water_wadeable"
}

func actorTerrainSpeedMult(z *MapZone, a *Actor) float64 {
	if z == nil || a == nil {
		return 1.0
	}
	tz, ok := terrainZoneAt(z, a.X, a.Y)
	if !ok {
		return 1.0
	}
	return JudgeTerrainZoneMoveSpeedMult(tz.Kind)
}

func actorTerrainVisionMult(z *MapZone, a *Actor) float64 {
	if z == nil || a == nil {
		return 1.0
	}
	tz, ok := terrainZoneAt(z, a.X, a.Y)
	if !ok {
		return 1.0
	}
	return JudgeTerrainZoneVisionMult(tz.Kind)
}

func pointInNoSpawnTerrain(z *MapZone, x, y float64) bool {
	tz, ok := terrainZoneAt(z, x, y)
	return ok && JudgeTerrainBlocksSpawn(tz.Kind)
}

// pointNearNoSpawnTerrain checks center and 4 compass offsets at pad meters so items/chests/traps
// never spawn inside water or half-submerged on a feathered shoreline.
func pointNearNoSpawnTerrain(z *MapZone, x, y, pad float64) bool {
	if pointInNoSpawnTerrain(z, x, y) {
		return true
	}
	if pad <= 0 || z == nil || len(z.TerrainZones) == 0 {
		return false
	}
	// Compass samples alone miss the diagonal shoreline near a chamfer.
	for _, tz := range z.TerrainZones {
		if len(tz.Points) < 3 || !JudgeTerrainBlocksSpawn(tz.Kind) {
			continue
		}
		rx, ry := obstacleLocalPoint(x, y, tz)
		if diskHitsObstacle(rx, ry, pad, tz) {
			return true
		}
	}
	return pointInNoSpawnTerrain(z, WrapCoord(x+pad, MapSize), y) ||
		pointInNoSpawnTerrain(z, WrapCoord(x-pad, MapSize), y) ||
		pointInNoSpawnTerrain(z, x, WrapCoord(y+pad, MapSize)) ||
		pointInNoSpawnTerrain(z, x, WrapCoord(y-pad, MapSize))
}
