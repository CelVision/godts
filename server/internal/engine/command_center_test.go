package engine

import (
	"math"
	"testing"
)

func TestSceneM05Perimeter(t *testing.T) {
	w := &SimWorld{gd: loadInternalTestData(t)}
	z := w.buildReadOnlyInspectZoneLocked(w.gd.MapTemplatesByID["m05_command"])
	// Rotate the north approach around the center. Check the physical seam
	// separately from the walls set back from it on the floor plan.
	for side := range 4 {
		rotate := func(x, y float64) (float64, float64) {
			for range side {
				x, y = MapSize-y, x
			}
			return x, y
		}
		for i := range 1800 {
			u := float64(i) / 20
			x, y := rotate(u, 0)
			offset := math.Abs(u - MapCenter)
			// 11.6 m between the returns, less a player radius on each side.
			// Ignore the last 5 cm of texture trim at each jamb.
			if math.Abs(offset-5.35) > .05 && circleHitsAnyObstacle(z, x, y, ActorRadius) != (offset > 5.35) {
				t.Fatalf("side %d: incorrect seam at %.2f,%.2f", side, x, y)
			}
			if u < 4.5 || u > 85.5 || math.Abs(offset-5.8) <= .06 {
				continue
			}
			sx, sy := rotate(u, 5)
			ex, ey := rotate(u, 85)
			dx, dy := WrapDelta(ex-sx, MapSize)/10, WrapDelta(ey-sy, MapSize)/10
			want := offset > 5.8
			if segmentBlockedByVisionWall(z, sx, sy, ex, ey) != want ||
				segmentBlockedByObstacle(z, sx, sy, dx, dy, 10) != want {
				t.Fatalf("side %d: discontinuous wall at %.2f,%.2f", side, x, y)
			}
		}
		for _, u := range []float64{40, 45, 50} {
			sx, sy := rotate(u, 6)
			ex, ey := rotate(u, 84)
			a := &Actor{X: sx, Y: sy}
			for range 120 {
				w.moveActorWithSlide(z, a, WrapDelta(ex-sx, MapSize)/120, WrapDelta(ey-sy, MapSize)/120)
			}
			if TorusDistSq(a.X, a.Y, ex, ey, MapSize) > 1e-6 {
				t.Fatalf("side %d: stopped at %g,%g crossing at %g", side, a.X, a.Y, u)
			}
		}
	}
}

func TestSceneM05BridgesAndPits(t *testing.T) {
	w := &SimWorld{gd: loadInternalTestData(t)}
	z := w.buildReadOnlyInspectZoneLocked(w.gd.MapTemplatesByID["m05_command"])
	for _, d := range z.Doors {
		d.Open = true
	}
	z.RebuildStaticCaches()
	for _, sx := range []float64{1, -1} {
		for _, sy := range []float64{1, -1} {
			mirror := func(x, y float64) (float64, float64) {
				return 45 + sx*(x-45), 45 + sy*(y-45)
			}
			for _, p := range [][2]float64{
				{45, 21}, {32, 20}, {35, 27}, {21, 34}, {26, 40}, {28, 36},
				{1, 1}, {1, 25}, {36, 1}, {12, 1}, {25.6, 15.75},
			} {
				x, y := mirror(p[0], p[1])
				deep, wade := JudgePointInWaterRegion(z.ZoneRegions, x, y)
				if deep || wade || !circleHitsAnyObstacle(z, x, y, ActorRadius) ||
					!pointInNoSpawnTerrain(z, x, y) || !JudgePlayerTPForbidden(z.ZoneRegions, x, y) ||
					!JudgeNpcForbidden(z.ZoneRegions, x, y) || !JudgeSpawnBlockedByZone(z.ZoneRegions, x, y, false) ||
					!JudgeSpawnBlockedByZone(z.ZoneRegions, x, y, true) {
					t.Errorf("unsafe void at %g,%g", x, y)
				}
			}
			// Sweep the entire passage between the two doors of each diagonal
			// bridge, both horizontal bridges and each darkroom's other exits.
			for _, path := range [][4]float64{
				{16, 16, 37, 37}, {8, 45, 31, 45},
				{16, 10.8, 45, 10.8}, {10.8, 17, 10.8, 45},
				{27, 24, 30, 27}, {24, 27, 27, 30},
			} {
				for i := range 301 {
					u := float64(i) / 300
					x, y := mirror(path[0]+u*(path[2]-path[0]), path[1]+u*(path[3]-path[1]))
					if hit := firstMoveBlocker(z, x, y, ActorRadius); hit != nil {
						t.Errorf("passage blocked by %s at %g,%g", hit.ID, x, y)
						break
					}
				}
			}
		}
	}
	// The same line across open air stops pathfinding but permits sight and shots.
	if !segmentBlockedByMoveObstacle(z, 11, 34, 1, 0, 18) ||
		segmentBlockedByVisionWall(z, 11, 34, 29, 34) || segmentBlockedByObstacle(z, 11, 34, 1, 0, 18) {
		t.Error("incorrect path or combat ray across the northwest pit")
	}
	for _, dy := range []float64{-1, 1} {
		if !segmentBlockedByVisionWall(z, 45, 45, 45, 45+dy*24) ||
			!segmentBlockedByObstacle(z, 45, 45, 0, dy, 24) {
			t.Error("missing bulkhead facing the pit")
		}
	}
}
