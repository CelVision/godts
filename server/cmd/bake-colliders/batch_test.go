package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"dts2d/internal/config"
)

func TestBatchMatchesCatalog(t *testing.T) {
	edits, err := batch("../../data", "../../../client/public", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range edits {
		t.Errorf("stale %s, run go run -C server ./cmd/bake-colliders -all -write", e.path)
	}
}

func TestSplitFootprint(t *testing.T) {
	for _, tc := range []struct {
		name string
		on   func(int, int) bool
	}{
		{"elbow", func(x, y int) bool { return x < 20 || y > 80 }},
		{"open passage", func(x, y int) bool { return x < 45 || x >= 55 }},
		{"cutout", func(x, y int) bool { return x < 30 || y < 30 || x > 70 || y > 70 }},
		{"opaque tile", func(x, y int) bool { return true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := testMask(tc.on)
			parts, iou, err := decompose(m)
			if err != nil || iou != 1 {
				t.Fatalf("decomposition IoU %.4f: %v", iou, err)
			}
			b := config.BakedColliders{"asset": parts}
			if err := b.Validate(tc.name); err != nil {
				t.Fatal(err)
			}
			obs := b.AppendBaked(nil, "asset", config.ExpandedVisualPart{PathID: "fixture"}, config.ShellColliderDef{}, false)
			if skinScore(m, obs) != 1 {
				t.Fatal("lost a pixel or filled an opening")
			}
		})
	}
}
func TestLayoutRotationCheck(t *testing.T) {
	s := scene{Items: []sprite{{URL: "a.png", CX: 5, CY: 7, W: 3, H: 2, RotDeg: 45}}}
	if s.match("a.png", 5, 7, 3, 2, -45) != nil || s.match("a.png", 5, 7, 3, 2, 45) == nil {
		t.Fatal("mismatched rotation accepted")
	}
	s.Items[0].UV = []float64{0, 0, .5, .5}
	if s.match("a.png", 5, 7, 3, 2, -45) == nil {
		t.Fatal("uncropped outline used on a crop")
	}
}

func TestAuthoredCollisionMask(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "prefabs", "collider_masks")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	write := func(path string, size int, opening bool) {
		t.Helper()
		img := image.NewAlpha(image.Rect(0, 0, size, size))
		for i := range img.Pix {
			if !opening || i%size != size/2 {
				img.Pix[i] = 255
			}
		}
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
	}
	v := config.ExpandedVisualPart{Asset: "/arch.png", AtomID: "gateway", W: 10, H: 5}
	write(filepath.Join(root, "arch.png"), 5, false)
	m, custom, err := collisionMask(root, root, v)
	if err != nil || custom || !m.solid[12] {
		t.Fatalf("missing optional layer: %v", err)
	}
	path := filepath.Join(dir, "gateway.png")
	write(path, 5, true)
	m, custom, err = collisionMask(root, root, v)
	if err != nil || !custom || m.solid[12] || !m.solid[11] || m.center(12) != (point{}) {
		t.Fatalf("gateway lost its opening or center: %v", err)
	}
	write(path, 4, true)
	if _, _, err = collisionMask(root, root, v); err == nil {
		t.Error("accepted cropped mask")
	}
	write(path, 5, false)
	if _, _, err = collisionMask(root, root, v); err == nil {
		t.Error("accepted opaque mask")
	}
}
