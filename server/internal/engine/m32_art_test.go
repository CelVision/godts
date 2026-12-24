package engine

import (
	"encoding/json"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// Compare server footprints to pixel centers in all 13 rendered instances.
// The floor is transparent inside the pit. Exclude the transparent exterior
// of the steel rim and include the adjoining straight walls in the wall crop.
func TestM32ArtworkOverlap(t *testing.T) {
	root := filepath.Join("..", "..", "..", "client", "public")
	data, err := os.ReadFile(filepath.Join(root, "assets", "scene_layouts", "m32_scp_facility.json"))
	if err != nil {
		t.Fatal(err)
	}
	var layout struct {
		Items []struct {
			URL                  string
			CX, CY, W, H, RotDeg float64
		}
	}
	if err := json.Unmarshal(data, &layout); err != nil {
		t.Fatal(err)
	}
	gd := loadInternalTestData(t)
	w := &SimWorld{gd: gd}
	z := w.buildReadOnlyInspectZoneLocked(gd.MapTemplatesByID["m32_scp_facility"])
	for _, tc := range []struct {
		asset   string
		count   int
		opening bool
		corner  int // -1 = bottom left, +1 = bottom right, before sprite rotation
	}{
		{"bld_m32_cell_nwse_skin.png", 2, false, 1},
		{"bld_m32_cell_nesw_skin.png", 2, false, -1},
		{"prop_m32_cover_pillar.png", 8, false, 0},
		{"prop_m32_octagonal_grate_pit.png", 1, true, 0},
	} {
		t.Run(tc.asset, func(t *testing.T) {
			samples := 0
			for _, it := range layout.Items {
				if filepath.Base(it.URL) != tc.asset {
					continue
				}
				samples++
				f, err := os.Open(filepath.Join(root, filepath.FromSlash(it.URL)))
				if err != nil {
					t.Fatal(err)
				}
				img, err := png.Decode(f)
				f.Close()
				if err != nil {
					t.Fatal(err)
				}
				width, height := img.Bounds().Dx(), img.Bounds().Dy()
				s, c := math.Sincos(-it.RotDeg * math.Pi / 180) // Pixi exactScenePass, center anchor
				intersection, union := 0, 0
				for j := 0; j < height; j++ {
					v := ((float64(j)+.5)/float64(height) - .5) * it.H
					if tc.corner != 0 && v < it.H/2-7.9 {
						continue
					}
					// Independently scan the convex opening from the centerline
					// to the first opaque pixel. The outer corners are also transparent.
					lo, hi := width/2, width/2
					if tc.opening {
						for lo > 0 {
							_, _, _, a := img.At(lo-1, j).RGBA()
							if a >= 0x8000 {
								break
							}
							lo--
						}
						for hi < width {
							_, _, _, a := img.At(hi, j).RGBA()
							if a >= 0x8000 {
								break
							}
							hi++
						}
						if lo == 0 || hi == width {
							lo, hi = 0, 0
						}
					}
					for i := 0; i < width; i++ {
						u := ((float64(i)+.5)/float64(width) - .5) * it.W
						if tc.corner != 0 && u*float64(tc.corner) < it.W/2-7.9 {
							continue
						}
						if tc.opening && (math.Abs(u) > 6.2 || math.Abs(v) > 6.2) {
							continue
						}
						x, y := it.CX+c*u-s*v, it.CY+s*u+c*v
						_, _, _, alpha := img.At(i, j).RGBA()
						artwork := alpha >= 0x8000
						if tc.opening {
							artwork = i >= lo && i < hi
						}
						blocked := pointInsideObstacle(z, x, y)
						if artwork || blocked {
							union++
						}
						if artwork && blocked {
							intersection++
						}
					}
				}
				if union == 0 {
					t.Fatal("empty artwork sample")
				}
				overlap := float64(intersection) / float64(union)
				t.Logf("center %.2f, %.2f artwork vs physics IoU %.2f%%", it.CX, it.CY, 100*overlap)
				if overlap < .96 {
					t.Errorf("misaligned footprint: intersection %d, union %d", intersection, union)
				}
			}
			if samples != tc.count {
				t.Fatalf("tested %d instances, expected %d", samples, tc.count)
			}
		})
	}
}
