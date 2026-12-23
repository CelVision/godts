package config

import (
	"math"
	"testing"
)

func TestLoadAndExpandSetpieces(t *testing.T) {
	sps, err := LoadSetpieces("../../data")
	if err != nil {
		t.Fatalf("LoadSetpieces failed: %v", err)
	}
	gp, ok := sps["room_guard_post"]
	if !ok {
		t.Fatalf("expected room_guard_post setpiece in server/data/setpieces/")
	}
	if _, ok := sps["shrine_lantern_pair"]; !ok {
		t.Fatalf("expected shrine_lantern_pair setpiece in server/data/setpieces/")
	}

	exp90 := ExpandSetpiece(gp, SetpiecePlacement{SetpieceID: gp.SetpieceID, X: 20, Y: 30, Rot: 90, StyleOverride: "scifi_bulkhead"}, "t90_")
	if len(exp90.Obstacles) != len(gp.Obstacles) {
		t.Fatalf("obstacle count mismatch after expand")
	}
	if exp90.Obstacles[0].Style != "scifi_bulkhead" {
		t.Fatalf("expected styleOverride applied, got %q", exp90.Obstacles[0].Style)
	}
	// Verify rotation swapped dimensions for horizontal wall (10x1.5 -> 1.5x10).
	if math.Abs(exp90.Obstacles[0].W-1.5) > 1e-6 || math.Abs(exp90.Obstacles[0].H-10.0) > 1e-6 {
		t.Fatalf("expected rotated 90deg wall size (1.5,10.0), got (%.2f,%.2f)", exp90.Obstacles[0].W, exp90.Obstacles[0].H)
	}
	if len(exp90.ChestPoints) != len(gp.ChestPoints) || exp90.ChestPoints[0].X < 20 || exp90.ChestPoints[0].Y < 30 {
		t.Fatalf("expected translated chest point inside placed box, got %+v", exp90.ChestPoints)
	}
}
