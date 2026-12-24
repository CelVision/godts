package main

import (
	"fmt"
	"math"
	"slices"

	"dts2d/internal/config"
)

// A whole-building texture includes open doors, corridors and interior voids.
// Associate each solid pixel with its nearest nominal wall segment in the
// unrotated building. Include one pixel of overlap at joins to avoid cracks.
type segment struct {
	v      config.ExpandedVisualPart
	c, s   float64
	pixels *mask
}

func (seg segment) local(x, y float64) point {
	u, v := x-seg.v.X, y-seg.v.Y
	return point{X: u*seg.c + v*seg.s, Y: v*seg.c - u*seg.s}
}

func (s scene) skin(public string, cat *config.PrefabCatalog, b *config.BuildingDef, out config.BakedColliders) error {
	ex, err := config.ExpandBuilding(cat, "local", b.BuildingID, 0, 0, 0)
	if err != nil {
		return err
	}
	m, err := readMask(public, b.BuildingSkin.Asset, b.WorldW, b.WorldH)
	if err != nil {
		return err
	}
	project := m.project
	m.project = func(x, y float64) point {
		p := project(x, y)
		return point{X: p.X + b.WorldW/2, Y: p.Y + b.WorldH/2}
	}
	var segments []segment
	for _, v := range staticParts(ex) {
		sn, cs := math.Sincos(v.RotDeg * math.Pi / 180)
		seg := segment{v: v, c: cs, s: sn}
		sub := *m
		sub.solid = make([]bool, len(m.solid))
		sub.project = func(x, y float64) point { p := m.project(x, y); return seg.local(p.X, p.Y) }
		seg.pixels = &sub
		segments = append(segments, seg)
	}
	dist := make([]float64, len(segments))
	for i, on := range m.solid {
		if !on {
			continue
		}
		p := m.center(i)
		best := math.Inf(1)
		for j, seg := range segments {
			q := seg.local(p.X, p.Y)
			dist[j] = math.Hypot(max(0, math.Abs(q.X)-seg.v.W/2), q.Y)
			best = min(best, dist[j])
		}
		for j, d := range dist {
			if d <= best+m.pitch {
				segments[j].pixels.solid[i] = true
			}
		}
	}
	fit := config.BakedColliders{}
	var walls []config.RectObstacle
	for _, seg := range segments {
		key := config.BuildingColliderKey(b, seg.v)
		if seg.v.AtomID == wallID {
			// M32 already shares a verified chamfer across two skins.
			fit[key] = [][]point{cat.Atoms[wallID].Physics.Points}
		} else {
			if !slices.Contains(seg.pixels.solid, true) {
				return fmt.Errorf("missing skin pixels for %s", key)
			}
			sample := seg.pixels.trim()
			poly, err := sample.hull(1.5)
			if err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
			fit[key] = [][]point{poly}
			if _, err := sample.check(poly); err != nil {
				parts, _, err := decompose(sample)
				if err != nil {
					return fmt.Errorf("%s: %w", key, err)
				}
				fit[key] = parts
			}
		}
		walls = fit.AppendBaked(walls, key, seg.v, config.ShellColliderDef{}, false)
		if seg.v.AtomID == wallID {
			delete(fit, key)
		}
	}
	iou := skinScore(m, walls)
	if iou < .96 {
		fmt.Printf("%s KEEP %s skin IoU %.4f\n", s.TemplateID, b.BuildingID, iou)
		return nil
	}
	for k, p := range fit {
		out[k] = p
	}
	fmt.Printf("%s SKIN %s %d %.5f\n", s.TemplateID, b.BuildingID, len(fit), iou)
	return nil
}

// Test the union of all wall pieces against the original full resolution PNG.
func skinScore(m *mask, walls []config.RectObstacle) float64 {
	hit, union := 0, 0
	for i, on := range m.solid {
		p := m.center(i)
		inside := false
		for _, w := range walls {
			if p.X < w.X || p.Y < w.Y || p.X > w.X+w.W || p.Y > w.Y+w.H {
				continue
			}
			inside = true
			for j, a := range w.Points {
				if cross(a, w.Points[(j+1)%len(w.Points)], p) < -1e-9 {
					inside = false
					break
				}
			}
			if inside {
				break
			}
		}
		if on || inside {
			union++
		}
		if on && inside {
			hit++
		}
	}
	return float64(hit) / float64(max(1, union))
}
