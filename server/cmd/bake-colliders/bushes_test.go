package main

import (
	"testing"

	"dts2d/internal/config"
)

func TestBushBakeUsesLayoutRotation(t *testing.T) {
	// Only the left half of the source is opaque. The game applies
	// -rotDeg in screen coordinates, so +90 in the manifest fills the bottom.
	m := testMask(func(x, y int) bool { return x < 50 })
	for _, tc := range []struct {
		angle float64
		want  byte
	}{{0, 5}, {90, 12}, {180, 10}, {270, 3}} {
		b, err := bushMask(m, config.ExpandedVisualPart{W: .16, H: .16, RotDeg: tc.angle}, config.RectObstacle{W: .16, H: .16})
		if err != nil || b.Cols != 2 || b.Rows != 2 || b.Bits[0] != tc.want {
			t.Fatalf("angle %g: mask %+v, err %v", tc.angle, b, err)
		}
	}
}
