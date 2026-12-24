package engine

import (
	"math"
	"strings"
	"testing"

	"dts2d/internal/config"
)

func TestObstacleOutline(t *testing.T) {
	ob := config.RectObstacle{Kind: "wall", X: 0, Y: 8, W: 4, H: 4, Points: []config.Vec2{
		{X: 2, Y: 8}, {X: 4, Y: 10}, {X: 2, Y: 12}, {X: 0, Y: 10},
	}}
	z := &MapZone{Obstacles: []config.RectObstacle{ob}}
	for _, tc := range []struct {
		name         string
		x, y         float64
		point, actor bool
	}{
		{"center", 2, 10, true, true},
		{"on edge", 1, 9, true, true},
		{"empty corner", .25, 8.25, false, false},
		{"grazing edge", .75, 8.75, false, true},
		{"beyond tip", 4.4, 10.4, false, false},
		{"near tip", 4.2, 10.2, false, true},
		{"across seam", 89.8, 10, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := pointInsideObstacle(z, tc.x, tc.y); got != tc.point {
				t.Errorf("point hit = %v", got)
			}
			if got := circleHitsAnyObstacle(z, tc.x, tc.y, ActorRadius); got != tc.actor {
				t.Errorf("actor hit = %v", got)
			}
			x, y := resolveObstacleOverlap(z, tc.x, tc.y, ActorRadius)
			if circleHitsAnyObstacle(z, x, y, ActorRadius) || (!tc.actor && (x != tc.x || y != tc.y)) {
				t.Errorf("unexpected resolution to %f,%f", x, y)
			}
		})
	}
	for _, tc := range []struct {
		name                       string
		x, y, dx, dy, lo, hi, want float64
	}{
		{"miss corner", .1, 8.1, 1, 0, 0, 1, -1},
		{"real entry", 0, 9, 4, 0, 0, 1, .25},
		{"reverse", 4, 9, -4, 0, 0, 1, .25},
		{"parallel", 0, 8, 1, -1, 0, 1, -1},
		{"along edge", 0, 10, 2, -2, 0, 1, 0},
		{"clipped", 0, 9, 4, 0, 0, .2, -1},
		{"start inside", 2, 10, 1, 0, .01, .99, .01},
		{"across seam", 89, 9, 4, 0, 0, 1, .5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := segmentHitRectDistTorus(tc.x, tc.y, tc.dx, tc.dy, ob, tc.lo, tc.hi)
			if ok != (tc.want >= 0) || (ok && math.Abs(got-tc.want) > 1e-8) {
				t.Errorf("t=%v hit=%v, want %v", got, ok, tc.want)
			}
		})
	}
	ob.Points = nil
	if !diskHitsObstacle(.25, 8.25, ActorRadius, ob) || !segmentHitsRectTorus(.1, 8.1, 1, 0, ob, 0, 1) {
		t.Fatal("legacy rectangle lost a corner")
	}
}

func TestM32PrefabOutlines(t *testing.T) {
	gd := loadInternalTestData(t)
	w := &SimWorld{gd: gd}
	snap, _, tmpl, _, ok := w.BuildFullZoneInspectSnapshot("m32_scp_facility")
	if !ok {
		t.Fatal("missing M32")
	}
	z := w.buildReadOnlyInspectZoneLocked(tmpl)
	walls, pillars := 0, 0
	for _, ob := range snap.Obstacles {
		switch {
		case ob.Kind == "wall" && strings.HasSuffix(ob.ID, "/main/w_03") && len(ob.Points) >= 5:
			walls++
		case ob.Kind == "pillar" && len(ob.Points) >= 5:
			pillars++
		}
	}
	if walls != 4 || pillars != 8 || len(snap.TerrainZones) != 1 || len(snap.TerrainZones[0].Points) < 8 {
		t.Fatalf("snapshot walls=%d pillars=%d water=%+v", walls, pillars, snap.TerrainZones)
	}
	for _, tc := range []struct {
		name    string
		x, y    float64
		blocked bool
	}{
		{"NW inside corner", 30.5, 30.5, false},
		{"NW outside corner", 35.5, 35.5, false},
		{"NE inside corner", 59.5, 30.5, false},
		{"SW inside corner", 30.5, 59.5, false},
		{"SE inside corner", 59.5, 59.5, false},
		{"wall", 32.975, 32.975, true},
		{"pillar", 9.5, 9.5, true},
		{"pillar bevel", 11.05, 11.05, false},
		{"pillar flat side", 11.29, 9.5, true},
		{"pit corner", 14, 14, false},
		{"pit diagonal", 14.4, 14.4, true},
		{"pit center", 19, 19, true},
	} {
		if got := circleHitsAnyObstacle(z, tc.x, tc.y, ActorRadius); got != tc.blocked {
			t.Errorf("%s blocked=%v", tc.name, got)
		}
	}
	for _, tc := range []struct {
		x, y, x2, y2 float64
		hit          bool
	}{
		{29.6, 30.5, 32, 30.5, false},
		{34.6, 35.5, 36.4, 35.5, false},
		{30, 33, 36, 33, true},
		{32, 30.2, 38, 30.2, true},
		{30.2, 32, 30.2, 38, true},
		{10.73, 10.73, 11, 11, false},
		{10.84, 9, 10.84, 10, true},
		{17, 19, 21, 19, false},
	} {
		dx, dy := tc.x2-tc.x, tc.y2-tc.y
		dist := math.Hypot(dx, dy)
		_, bullet := segmentObstacleHitDist(z, tc.x, tc.y, dx/dist, dy/dist, dist)
		vision := segmentBlockedByVisionWall(z, tc.x, tc.y, tc.x2, tc.y2)
		blast := segmentBlockedByBlastWall(z, tc.x, tc.y, tc.x2, tc.y2)
		if bullet != tc.hit || vision != tc.hit || blast != tc.hit {
			t.Errorf("%+v bullet=%v vision=%v blast=%v", tc, bullet, vision, blast)
		}
	}
	edge := snap.TerrainZones[0].Points[0]
	for _, tc := range []struct {
		x, y  float64
		water bool
	}{{14, 14, false}, {19, 19, true}, {24.3, 19, true}, {24.4, 19, false}, {edge.X, edge.Y, true}, {24, 24, false}} {
		deep, _ := JudgePointInWaterRegion(z.ZoneRegions, tc.x, tc.y)
		if pointInNoSpawnTerrain(z, tc.x, tc.y) != tc.water || deep != tc.water || JudgeSpawnBlockedByZone(z.ZoneRegions, tc.x, tc.y, false) != tc.water {
			t.Errorf("inconsistent water or loot exclusion at %+v", tc)
		}
	}
	if !pointNearNoSpawnTerrain(z, 14.3, 14.3, .4) || pointNearNoSpawnTerrain(z, 14, 14, .4) {
		t.Error("padded spawn check missed diagonal shoreline")
	}
	a := &Actor{X: 31.5, Y: 31.5}
	for i := 0; i < 20; i++ {
		w.moveActorWithSlide(z, a, .1, 0)
		if circleHitsAnyObstacle(z, a.X, a.Y, ActorRadius) {
			t.Fatal("slide entered wall")
		}
	}
	if a.X < 32.4 || a.Y > 30.7 {
		t.Fatalf("stuck on diagonal: %f,%f", a.X, a.Y)
	}
	t.Logf("after 20 steps (+0.1, 0) from (31.5,31.5): (%.5f, %.5f)", a.X, a.Y)

	legacy := *tmpl
	legacy.Flags = nil
	old := w.buildReadOnlyInspectZoneLocked(&legacy)
	if !circleHitsAnyObstacle(old, 30.5, 30.5, ActorRadius) {
		t.Fatal("template without polygon flag did not use original bounds")
	}
}
