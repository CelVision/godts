package engine

import (
	"math"

	"dts2d/internal/config"
)

// Point and ray tests use clockwise screen-space convex outlines. A point on an
// edge belongs to the obstacle. A moving disk may touch it without penetrating.
func obstacleContains(x, y float64, ob config.RectObstacle) bool {
	if x < ob.X || x > ob.X+ob.W || y < ob.Y || y > ob.Y+ob.H {
		return false
	}
	if len(ob.Points) < 3 {
		return true
	}
	a := ob.Points[len(ob.Points)-1]
	for _, b := range ob.Points {
		if (b.X-a.X)*(y-a.Y)-(b.Y-a.Y)*(x-a.X) < -1e-9 {
			return false
		}
		a = b
	}
	return true
}

// Work in the nearest copy of the obstacle on the torus. No vertex copies.
func obstacleLocalPoint(x, y float64, ob config.RectObstacle) (float64, float64) {
	ox, oy := ob.X+ob.W*.5, ob.Y+ob.H*.5
	return ox + WrapDelta(x-ox, MapSize), oy + WrapDelta(y-oy, MapSize)
}

func diskHitsObstacle(x, y, r float64, ob config.RectObstacle) bool {
	if x <= ob.X-r || x >= ob.X+ob.W+r || y <= ob.Y-r || y >= ob.Y+ob.H+r {
		return false
	}
	if len(ob.Points) >= 3 {
		_, _, hit := polygonPush(x, y, r, ob.Points)
		return hit
	}
	dx := x - math.Max(ob.X, math.Min(x, ob.X+ob.W))
	dy := y - math.Max(ob.Y, math.Min(y, ob.Y+ob.H))
	return dx*dx+dy*dy < r*r
}

// polygonPush returns the minimum correction for a disk touching an edge or a
// vertex. Inside, use the nearest edge's outward normal, including at zero distance.
func polygonPush(x, y, r float64, pts []config.Vec2) (float64, float64, bool) {
	inside := true
	best := math.Inf(1)
	var nx, ny, ex, ey float64
	a := pts[len(pts)-1]
	for _, b := range pts {
		vx, vy := b.X-a.X, b.Y-a.Y
		px, py := x-a.X, y-a.Y
		len2 := vx*vx + vy*vy
		cross := vx*py - vy*px
		if cross < 0 {
			if cross*cross >= r*r*len2 {
				return 0, 0, false
			}
			inside = false
		}
		t := math.Max(0, math.Min(1, (px*vx+py*vy)/len2))
		dx, dy := px-t*vx, py-t*vy
		if d2 := dx*dx + dy*dy; d2 < best {
			best, nx, ny, ex, ey = d2, dx, dy, vy, -vx
		}
		a = b
	}
	if !inside && best >= r*r {
		return 0, 0, false
	}
	d := math.Sqrt(best)
	if inside || d < 1e-10 {
		scale := (r + d + 1e-4) / math.Hypot(ex, ey)
		return ex * scale, ey * scale, true
	}
	scale := (r - d + 1e-4) / d
	return nx * scale, ny * scale, true
}

// Clip the interval remaining after the bounds test to the interior half-plane
// of every edge. The first surviving t is the actual hit distance fraction.
func clipPolygonRay(x, y, dx, dy float64, pts []config.Vec2, lo, hi float64) (float64, bool) {
	a := pts[len(pts)-1]
	for _, b := range pts {
		vx, vy := b.X-a.X, b.Y-a.Y
		side := vx*(y-a.Y) - vy*(x-a.X)
		rate := vx*dy - vy*dx
		if math.Abs(rate) < 1e-9 {
			if side < -1e-9 {
				return 0, false
			}
		} else if rate > 0 {
			lo = math.Max(lo, -side/rate)
		} else {
			hi = math.Min(hi, -side/rate)
		}
		if lo > hi+1e-9 {
			return 0, false
		}
		a = b
	}
	return lo, true
}

func firstMoveBlocker(z *MapZone, cx, cy, r float64) *config.RectObstacle {
	if z == nil {
		return nil
	}
	for _, list := range [][]config.RectObstacle{z.Obstacles, z.ContainerColliders, z.DoorColliders, z.TerrainZones} {
		for i := range list {
			ob := &list[i]
			if !JudgeObstacleBlocksMove(*ob) {
				continue
			}
			x, y := obstacleLocalPoint(cx, cy, *ob)
			if diskHitsObstacle(x, y, r, *ob) {
				return ob
			}
		}
	}
	return nil
}

func circleHitsAnyObstacle(z *MapZone, cx, cy, r float64) bool {
	return firstMoveBlocker(z, cx, cy, r) != nil
}

func pointInsideObstacle(z *MapZone, px, py float64) bool {
	if z == nil {
		return false
	}
	for _, list := range [][]config.RectObstacle{z.Obstacles, z.ContainerColliders, z.DoorColliders, z.TerrainZones} {
		for _, ob := range list {
			if JudgeObstacleBlocksMove(ob) && obstacleContains(px, py, ob) {
				return true
			}
		}
	}
	return false
}
