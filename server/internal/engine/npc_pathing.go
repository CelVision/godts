package engine

import (
	"math"
)

const (
	navGridDim   = 30
	navCellSizeM = MapSize / float64(navGridDim) // 3.0m per cell on 90x90 torus map
	navMaxExpand = 128
)

func (z *MapZone) ensureNavGrid() []uint8 {
	if z == nil {
		return nil
	}
	if len(z.navGrid) == navGridDim*navGridDim && z.navGeoVer == z.GeoVersion {
		return z.navGrid
	}
	grid := z.navGrid
	if len(grid) != navGridDim*navGridDim {
		grid = make([]uint8, navGridDim*navGridDim)
	} else {
		for i := range grid {
			grid[i] = 0
		}
	}
	probeR := ActorRadius + 0.15
	for gy := 0; gy < navGridDim; gy++ {
		cy := (float64(gy) + 0.5) * navCellSizeM
		for gx := 0; gx < navGridDim; gx++ {
			cx := (float64(gx) + 0.5) * navCellSizeM
			if circleHitsAnyObstacle(z, cx, cy, probeR) {
				grid[gy*navGridDim+gx] = 1
			}
		}
	}
	z.navGrid = grid
	z.navGeoVer = z.GeoVersion
	return grid
}

func worldToNavCell(v float64) int {
	w := WrapCoord(v, MapSize)
	idx := int(w / navCellSizeM)
	if idx < 0 {
		return 0
	}
	if idx >= navGridDim {
		return navGridDim - 1
	}
	return idx
}

func navCellCenter(idx int) float64 {
	return (float64(idx) + 0.5) * navCellSizeM
}

// computeCornerWaypointLocked finds a short torus BFS corner waypoint around solid walls/doorways
// using stack-allocated ring buffers (zero per-tick heap allocation). Only invoked when direct LOS is blocked.
func (w *SimWorld) computeCornerWaypointLocked(z *MapZone, b *Actor, goalX, goalY, stepDt float64) (float64, float64, bool) {
	if z == nil || b == nil || b.NPC == nil || len(z.Obstacles) == 0 {
		return goalX, goalY, false
	}
	dx := WrapDelta(goalX-b.X, MapSize)
	dy := WrapDelta(goalY-b.Y, MapSize)
	dist := math.Hypot(dx, dy)
	if dist < 1.2 {
		return goalX, goalY, false
	}
	if !segmentBlockedByMoveObstacle(z, b.X, b.Y, dx/dist, dy/dist, dist-0.25) {
		delete(b.NPC.CustomVars, "pathTTL")
		return goalX, goalY, false
	}
	if b.NPC.CustomVars != nil {
		if ttl, ok := b.NPC.CustomVars["pathTTL"].(float64); ok && ttl > 0 {
			ttl -= stepDt
			b.NPC.CustomVars["pathTTL"] = ttl
			if px, okX := b.NPC.CustomVars["pathX"].(float64); okX {
				if py, okY := b.NPC.CustomVars["pathY"].(float64); okY {
					if math.Hypot(WrapDelta(px-b.X, MapSize), WrapDelta(py-b.Y, MapSize)) > 1.0 && ttl > 0 {
						return px, py, true
					}
				}
			}
		}
	}

	grid := z.ensureNavGrid()
	if len(grid) == 0 {
		return goalX, goalY, false
	}
	sx, sy := worldToNavCell(b.X), worldToNavCell(b.Y)
	tx, ty := worldToNavCell(goalX), worldToNavCell(goalY)
	startIdx := sy*navGridDim + sx
	goalIdx := ty*navGridDim + tx
	if startIdx == goalIdx {
		return goalX, goalY, false
	}

	var queue [navGridDim * navGridDim]int16
	var parent [navGridDim * navGridDim]int16
	var visited [navGridDim * navGridDim]bool
	for i := range parent {
		parent[i] = -1
	}

	head, tail := 0, 0
	queue[tail] = int16(startIdx)
	tail++
	visited[startIdx] = true

	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	found := false
	bestIdx := startIdx
	bestD2 := math.MaxFloat64
	expanded := 0

	for head < tail && expanded < navMaxExpand {
		cur := int(queue[head])
		head++
		expanded++
		cx, cy := cur%navGridDim, cur/navGridDim
		if cur == goalIdx {
			found = true
			bestIdx = cur
			break
		}
		for _, d := range dirs {
			nx := (cx + d[0] + navGridDim) % navGridDim
			ny := (cy + d[1] + navGridDim) % navGridDim
			nIdx := ny*navGridDim + nx
			if visited[nIdx] {
				continue
			}
			if grid[nIdx] != 0 && nIdx != goalIdx {
				continue
			}
			visited[nIdx] = true
			parent[nIdx] = int16(cur)
			queue[tail] = int16(nIdx)
			tail++
			ddx := WrapDelta(navCellCenter(nx)-goalX, MapSize)
			ddy := WrapDelta(navCellCenter(ny)-goalY, MapSize)
			if d2 := ddx*ddx + ddy*ddy; d2 < bestD2 {
				bestD2 = d2
				bestIdx = nIdx
			}
		}
	}
	if !found && bestIdx == startIdx {
		return goalX, goalY, false
	}

	step := bestIdx
	for int(parent[step]) != startIdx && parent[step] != -1 {
		step = int(parent[step])
	}
	wx := navCellCenter(step % navGridDim)
	wy := navCellCenter(step / navGridDim)
	if b.NPC.CustomVars == nil {
		b.NPC.CustomVars = make(map[string]any)
	}
	b.NPC.CustomVars["pathX"] = wx
	b.NPC.CustomVars["pathY"] = wy
	b.NPC.CustomVars["pathTTL"] = 0.65
	return wx, wy, true
}
