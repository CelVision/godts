package main

import (
	"image"
	"image/color"
	"slices"
	"testing"
)

func TestAlphaBoundaries(t *testing.T) {
	// A non-square image with a nonzero origin checks XY scaling and half-pixel bias.
	img := image.NewAlpha(image.Rect(10, 20, 90, 60))
	for y := 20; y < 60; y++ {
		for x := 10; x < 90; x++ {
			a := uint8(127)
			if x >= 20 && x < 50 && y >= 25 && y < 55 {
				a = 128
			}
			img.SetAlpha(x, y, color.Alpha{A: a})
		}
	}
	m := alphaMask(img, 8, 2)
	want := []point{{X: -3, Y: -.75}, {X: 0, Y: -.75}, {X: 0, Y: .75}, {X: -3, Y: .75}}
	for i := 0; i < 2; i++ {
		got, err := fit("sprite", []*mask{m})
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("got %v, %v", got, err)
		}
	}
}

func testMask(on func(x, y int) bool) *mask {
	img := image.NewAlpha(image.Rect(0, 0, 100, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 100; x++ {
			if on(x, y) {
				img.SetAlpha(x, y, color.Alpha{A: 255})
			}
		}
	}
	return alphaMask(img, 10, 10)
}

func TestTransparentOpening(t *testing.T) {
	rim := func(x, y int) bool {
		return x >= 10 && x < 90 && y >= 10 && y < 90 && (x < 20 || x >= 80 || y < 20 || y >= 80)
	}
	m := testMask(rim)
	if _, err := fit("solid", []*mask{m}); err == nil {
		t.Fatal("filled the center of a ring")
	}
	if err := m.opening(12, 7); err != nil {
		t.Fatal(err)
	}
	got, err := fit("opening", []*mask{m})
	want := []point{{X: 9, Y: 4}, {X: 15, Y: 4}, {X: 15, Y: 10}, {X: 9, Y: 10}}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("got %v, %v", got, err)
	}
	leak := testMask(func(x, y int) bool { return rim(x, y) && x != 49 })
	if leak.opening(0, 0) == nil {
		t.Fatal("accepted an open rim")
	}
}

func TestRejectAmbiguousMasks(t *testing.T) {
	box := func(x, y int) bool { return x >= 10 && x < 90 && y >= 10 && y < 90 }
	for _, tc := range []struct {
		name string
		on   func(int, int) bool
	}{
		{"blank", func(x, y int) bool { return false }},
		{"opaque", func(x, y int) bool { return true }},
		{"disconnected", func(x, y int) bool { return box(x, y) || x == 8 && y == 50 }},
		{"concave", func(x, y int) bool { return box(x, y) && (x < 50 || y < 50) }},
		{"narrow doorway", func(x, y int) bool { return box(x, y) && (x != 50 || y < 70) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fit(tc.name, []*mask{testMask(tc.on)}); err == nil {
				t.Fatal("unsafe polygon accepted")
			}
		})
	}
}

func TestBakeM32MatchesCatalog(t *testing.T) {
	edits, err := bake("../../data", "../../../client/public")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range edits {
		t.Errorf("stale %s; run go run -C server ./cmd/bake-colliders -write from the repository root", e.path)
	}
}
