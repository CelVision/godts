package engine

import (
	"encoding/json"
	"strings"
	"testing"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

func TestWallVisionAcrossBakedSeams(t *testing.T) {
	gd := loadInternalTestData(t)
	w := &SimWorld{gd: gd}
	for _, tc := range []struct {
		template       string
		x1, y1, x2, y2 float64
		blocked        bool
	}{
		{"m20_spring_town", 21.31, 4, 21.31, 11, true},      // transparent padding
		{"m12_summer_town", 5.075, 14, 5.075, 21, true},     // narrow corner post
		{"m15_moriya_shrine", 57.32, 9, 57.32, 14, true},    // 15cm corner seam
		{"m08_shiraho_shrine", 32.35, 4, 32.35, 8, true},    // 10cm corner seam
		{"m03_snow_town", 70.6, 21, 70.6, 28, true},         // door trim
		{"m00_moonless_shadow", 45, 6, 45, 89, true},        // wrap north
		{"m00_moonless_shadow", 45, 17, 45, 24, true},       // closed gate
		{"m19_pokecenter", 45, 3, 45, 89, false},            // glass
		{"m20_spring_town", 29, 31, 29, 35, false},          // bars
		{"m32_scp_facility", 32, 30.2, 38, 30.2, true},      // chamfer join
		{"m32_scp_facility", 34.6, 35.5, 36.4, 35.5, false}, // outside chamfer
	} {
		z := w.buildReadOnlyInspectZoneLocked(gd.MapTemplatesByID[tc.template])
		for _, reverse := range []bool{false, true} {
			if got := segmentBlockedByVisionWall(z, tc.x1, tc.y1, tc.x2, tc.y2); got != tc.blocked {
				t.Errorf("%s reverse=%t at (%g, %g) -> (%g, %g): blocked=%t", tc.template, reverse, tc.x1, tc.y1, tc.x2, tc.y2, got)
			}
			tc.x1, tc.y1, tc.x2, tc.y2 = tc.x2, tc.y2, tc.x1, tc.y1
		}
	}
}

func TestWallVisionPreservesPhysicsAndOpenings(t *testing.T) {
	z := &MapZone{}
	var spans []wallSpan
	for _, part := range []struct {
		id     string
		x      float64
		opaque bool
	}{{"left", 1, true}, {"right", 5, true}, {"middle", 3, true}, {"window", 7, false}, {"end", 9, true}} {
		col := config.ShellColliderDef{ID: part.id, Shape: "rect", X: part.x, Y: 4, W: 2, H: 1, BlocksVision: part.opaque}
		ob := config.ShellColliderBoundingRect(col)
		ob.X, ob.W = ob.X+.1, ob.W-.2
		z.Obstacles = append(z.Obstacles, ob)
		spans = addWallSpan(spans, z.Obstacles, len(z.Obstacles)-1, col)
	}
	applyWallSpans(z.Obstacles, spans)
	z.RebuildStaticCaches()
	if len(z.VisionWalls) != 2 || z.VisionWalls[0].W != 6 || len(z.BulletWalls) != 5 || len(z.BlastWalls) != 5 {
		t.Fatalf("unexpected compiled walls: %+v", z.VisionWalls)
	}
	if !segmentBlockedByVisionWall(z, 3, 2, 3, 6) || segmentBlockedByVisionWall(z, 8, 2, 8, 6) {
		t.Fatal("joint leaked or window was sealed")
	}
	if segmentBlockedByObstacle(z, 3, 2, 0, 1, 4) || segmentBlockedByBlastWall(z, 3, 2, 3, 6) || circleHitsAnyObstacle(z, 3, 4.5, .05) {
		t.Fatal("vision override changed the physical gap")
	}
	var snap protocol.WorldSnapshot
	appendStaticGeometry(&snap, z)
	data, err := json.Marshal(snap.Obstacles)
	if err != nil || !strings.Contains(string(data), `"visionPoints":[]`) {
		t.Fatalf("explicitly transparent pieces must survive serialization: %s %v", data, err)
	}
	if pts := snap.Obstacles[0].VisionPoints; pts == nil || len(*pts) != 4 || (*pts)[1].X != 7 {
		t.Fatal("missing continuous shadow in static snapshot")
	}
}
