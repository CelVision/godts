package engine

import (
	"math"
	"strconv"

	"dts2d/internal/config"
)

func obstacleBlocksVision(ob config.RectObstacle) bool {
	return JudgeObstacleBlocksVision(ob)
}

func obstacleBlocksBlast(ob config.RectObstacle) bool {
	return JudgeObstacleBlocksBlast(ob)
}

// segmentHitRectDistTorus tests the directed torus segment (x1,y1) -> (x1+dx, y1+dy)
// over parameter t in [tMin, tMax] against the bounds, then the optional polygon,
// returning the entry parameter t and whether an intersection occurred.
func segmentHitRectDistTorus(x1, y1, dx, dy float64, ob config.RectObstacle, tMin, tMax float64) (float64, bool) {
	if ob.W <= 0 || ob.H <= 0 {
		return 0, false
	}
	cx := WrapDelta(ob.X+ob.W*0.5-x1, MapSize)
	cy := WrapDelta(ob.Y+ob.H*0.5-y1, MapSize)
	halfW := ob.W * 0.5
	halfH := ob.H * 0.5
	rx0, rx1 := cx-halfW, cx+halfW
	ry0, ry1 := cy-halfH, cy+halfH

	const eps = 1e-9
	if math.Abs(dx) < eps {
		if 0 < rx0 || 0 > rx1 {
			return 0, false
		}
	} else {
		invX := 1.0 / dx
		tx0 := rx0 * invX
		tx1 := rx1 * invX
		if tx0 > tx1 {
			tx0, tx1 = tx1, tx0
		}
		if tx0 > tMin {
			tMin = tx0
		}
		if tx1 < tMax {
			tMax = tx1
		}
		if tMin > tMax {
			return 0, false
		}
	}

	if math.Abs(dy) < eps {
		if 0 < ry0 || 0 > ry1 {
			return 0, false
		}
	} else {
		invY := 1.0 / dy
		ty0 := ry0 * invY
		ty1 := ry1 * invY
		if ty0 > ty1 {
			ty0, ty1 = ty1, ty0
		}
		if ty0 > tMin {
			tMin = ty0
		}
		if ty1 < tMax {
			tMax = ty1
		}
		if tMin > tMax {
			return 0, false
		}
	}

	if tMin > tMax {
		return 0, false
	}
	if len(ob.Points) >= 3 {
		return clipPolygonRay(ob.X+halfW-cx, ob.Y+halfH-cy, dx, dy, ob.Points, tMin, tMax)
	}
	return tMin, true
}

// segmentHitsRectTorus tests the directed torus segment (x1,y1) -> (x1+dx, y1+dy)
// over parameter t in [tMin, tMax] against the obstacle outline.
func segmentHitsRectTorus(x1, y1, dx, dy float64, ob config.RectObstacle, tMin, tMax float64) bool {
	_, ok := segmentHitRectDistTorus(x1, y1, dx, dy, ob, tMin, tMax)
	return ok
}

func (z *MapZone) ensureStaticCaches() {
	if z == nil {
		return
	}
	var head *config.RectObstacle
	if len(z.Obstacles) > 0 {
		head = &z.Obstacles[0]
	}
	if !z.visionWallsReady || z.visionWallsGeoVer != z.GeoVersion || z.visionWallsSrcLen != len(z.Obstacles) || z.visionWallsSrcPtr != head {
		z.RebuildStaticCaches()
	}
}

func (z *MapZone) visionWalls() []config.RectObstacle {
	if z == nil {
		return nil
	}
	z.ensureStaticCaches()
	return z.VisionWalls
}

func (z *MapZone) bulletWalls() []config.RectObstacle {
	if z == nil {
		return nil
	}
	z.ensureStaticCaches()
	return z.BulletWalls
}

func (z *MapZone) blastWalls() []config.RectObstacle {
	if z == nil {
		return nil
	}
	z.ensureStaticCaches()
	return z.BlastWalls
}

func segmentBlockedByVisionWall(z *MapZone, x1, y1, x2, y2 float64) bool {
	return segmentBlockedByVisionWallExcept(z, x1, y1, x2, y2, "")
}

func segmentBlockedByVisionWallExcept(z *MapZone, x1, y1, x2, y2 float64, ignoreID string) bool {
	walls := z.visionWalls()
	if len(walls) == 0 {
		return false
	}
	dx := WrapDelta(x2-x1, MapSize)
	dy := WrapDelta(y2-y1, MapSize)
	if dx*dx+dy*dy < 1e-6 {
		return false
	}
	for _, ob := range walls {
		if ignoreID != "" && ob.ID == ignoreID {
			continue
		}
		if segmentHitsRectTorus(x1, y1, dx, dy, ob, 0.01, 0.99) {
			return true
		}
	}
	return false
}

// chestBlockedByVisionWall checks LOS to a chest while ignoring the chest's own tall collider.
func chestBlockedByVisionWall(z *MapZone, x1, y1 float64, ch *Chest) bool {
	if ch == nil {
		return true
	}
	dx, dy := chestContactDelta(x1, y1, ch)
	return segmentBlockedByVisionWallExcept(z, x1, y1, x1+dx, y1+dy, "ctr_"+strconv.FormatUint(ch.ID, 10))
}

func segmentBlockedByBlastWall(z *MapZone, x1, y1, x2, y2 float64) bool {
	walls := z.blastWalls()
	if len(walls) == 0 {
		return false
	}
	dx := WrapDelta(x2-x1, MapSize)
	dy := WrapDelta(y2-y1, MapSize)
	if dx*dx+dy*dy < 1e-6 {
		return false
	}
	for _, ob := range walls {
		if segmentHitsRectTorus(x1, y1, dx, dy, ob, 0.01, 0.99) {
			return true
		}
	}
	return false
}
