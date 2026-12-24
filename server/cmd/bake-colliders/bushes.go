package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"dts2d/internal/config"
)

// Supersample 8 cm cells in world space. The inverse of the renderer's
// -rotDeg maps each sub-sample back onto the original PNG.
func bushMask(m *mask, v config.ExpandedVisualPart, b config.RectObstacle) (*config.BushMask, error) {
	cols, rows := int(math.Ceil(b.W/.08)), int(math.Ceil(b.H/.08))
	if cols < 1 || rows < 1 || cols > 2048 || rows > 2048 {
		return nil, fmt.Errorf("%s: invalid mask dimensions", v.PathID)
	}
	out := &config.BushMask{Cols: cols, Rows: rows, Bits: make([]byte, (cols*rows+7)/8)}
	sn, cs := math.Sincos(v.RotDeg * math.Pi / 180)
	const n = 4
	filled := 0
	for i := 0; i < cols*rows; i++ {
		hits := 0
		for j := 0; j < n*n; j++ {
			x := ((float64((i%cols)*n+j%n)+.5)/float64(cols*n) - .5) * b.W
			y := ((float64((i/cols)*n+j/n)+.5)/float64(rows*n) - .5) * b.H
			u := (cs*x-sn*y)/v.W + .5
			w := (sn*x+cs*y)/v.H + .5
			if u >= 0 && u < 1 && w >= 0 && w < 1 && m.solid[int(w*float64(m.height))*m.width+int(u*float64(m.width))] {
				hits++
			}
		}
		if hits >= n*n/2 {
			out.Bits[i/8] |= 1 << uint(i%8)
			filled++
		}
	}
	if filled == 0 {
		return nil, fmt.Errorf("%s: empty hiding zone", v.PathID)
	}
	return out, nil
}

func (s scene) bakeBushes(data, public string, cat *config.PrefabCatalog, t *config.MapTemplate) ([]edit, error) {
	out := map[string]*config.BushMask{}
	textures := map[string]*mask{}
	for _, p := range t.OutdoorEntities {
		_, b, v, err := config.ExpandOutdoorEntity(cat, p)
		if err != nil {
			return nil, err
		}
		if b == nil {
			continue
		}
		if err := s.match(v.Asset, v.X, v.Y, v.W, v.H, -v.RotDeg); err != nil {
			return nil, err
		}
		found := false
		for _, it := range s.Items {
			if it.URL == v.Asset && math.Abs(it.CX-v.X) <= .001 && math.Abs(it.CY-v.Y) <= .001 && it.Layer == "bush" {
				found = true
				break
			}
		}
		if !found || out[p.ID] != nil {
			return nil, fmt.Errorf("%s: missing or duplicate bush %s", s.TemplateID, p.ID)
		}
		m := textures[v.Asset]
		if m == nil {
			m, err = loadTexture(public, v.Asset, v.W, v.H, true)
			if err != nil {
				return nil, err
			}
			textures[v.Asset] = m
		}
		out[p.ID], err = bushMask(m, *v, *b)
		if err != nil {
			return nil, err
		}
	}
	if len(out) == 0 && len(t.BushMasks) == 0 {
		return nil, nil
	}
	fmt.Printf("%s BUSH %d masks\n", t.TemplateID, len(out))
	raw, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return nil, err
	}
	raw = append(raw, '\n')
	path := filepath.Join(data, "prefabs", "bush_masks", t.TemplateID+".json")
	old, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if bytes.Equal(raw, old) {
		return nil, nil
	}
	return []edit{{path, raw}}, nil
}
