package engine

import (
	"math"
	"testing"

	"dts2d/internal/config"
)

func TestBakedDoorClearance(t *testing.T) {
	gd := loadInternalTestData(t)
	w := &SimWorld{gd: gd}
	checked := 0
	for _, m := range gd.MapTemplates {
		if m.BranchID != 0 {
			continue
		}
		if len(m.Baked) == 0 {
			t.Errorf("%s has no baked assets", m.TemplateID)
			continue
		}
		z := w.buildReadOnlyInspectZoneLocked(m)
		// A diagonal door's bounding rectangle alone doesn't identify the normal.
		angles := map[string]float64{}
		for _, bp := range m.Buildings {
			ex, err := config.ExpandBuilding(gd.Prefabs, bp.ID, bp.BuildingID, bp.X, bp.Y, bp.RotDeg)
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range ex.Doors {
				angles[d.ID] = d.RotDeg
			}
		}
		checkSight := func(d *DoorRuntime) {
			cx, cy := doorCenter(d)
			angle, known := angles[d.ID]
			if !known && d.H > d.W {
				angle = 90
			}
			sn, cs := math.Sincos(angle * math.Pi / 180)
			wantOpaque := !d.Open && d.DeviceKind != "door_iron" && d.DeviceKind != "door_glass"
			if segmentBlockedByVisionWall(z, cx-sn*1.5, cy+cs*1.5, cx+sn*1.5, cy-cs*1.5) != wantOpaque {
				t.Errorf("%s %s: incorrect visibility for %s open=%t", m.TemplateID, d.ID, d.DeviceKind, d.Open)
			}
			if !d.Open {
				return
			}
			checked++
			for i := -15; i <= 15; i++ {
				offset := float64(i) / 10
				if hit := firstMoveBlocker(z, cx-sn*offset, cy+cs*offset, ActorRadius); hit != nil {
					t.Errorf("%s %s: open passage blocked by %s at %.1f m", m.TemplateID, d.ID, hit.ID, offset)
					break
				}
			}
		}
		// Opposing perimeter gates on M19 are neighbors across the map seam.
		for _, open := range []bool{false, true} {
			for _, d := range z.Doors {
				d.Open = open
			}
			z.RebuildStaticCaches()
			for _, d := range z.Doors {
				checkSight(d)
			}
		}
	}
	// M05 has six bridges. Its former north and south pit doors are solid walls.
	if checked < 104 {
		t.Errorf("only %d doors inspected", checked)
	}
}

func TestBakedGraveyard(t *testing.T) {
	gd := loadInternalTestData(t)
	w := &SimWorld{gd: gd}
	m := gd.MapTemplatesByID["m09_graveyard"]
	z := w.buildReadOnlyInspectZoneLocked(m)
	// For the clockwise image coordinate system the first sarcophagus runs
	// up and right. Its old top-left AABB corner must be walkable.
	for _, tc := range []struct {
		x, y    float64
		blocked bool
	}{
		{46, 19.5, false}, {48, 21, true}, {49.7, 19.7, true}, {50, 22.5, false}, {15.5, 38.5, true},
	} {
		if got := circleHitsAnyObstacle(z, tc.x, tc.y, ActorRadius); got != tc.blocked {
			t.Errorf("at %.1f %.1f got %t", tc.x, tc.y, got)
		}
	}
	for _, tc := range []struct {
		x, y float64
		high bool
	}{{48, 21, false}, {15.5, 38.5, true}} {
		_, bullet := segmentObstacleHitDist(z, tc.x-3.5, tc.y, 1, 0, 7)
		vision := segmentBlockedByVisionWall(z, tc.x-3.5, tc.y, tc.x+3.5, tc.y)
		if bullet != tc.high || vision != tc.high {
			t.Errorf("at %.1f %.1f bullet=%v vision=%v", tc.x, tc.y, bullet, vision)
		}
	}
}
