package main

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"dts2d/internal/config"
)

type point = config.Vec2

// Pixel corners span [0,width] x [0,height]. Always sample opacity at centers.
type mask struct {
	width, height  int
	solid          []bool
	project        func(x, y float64) point
	pitch          float64
	bandLo, bandHi float64 // measured faces, only for composite walls
}

func readMask(public, asset string, w, h float64) (*mask, error) {
	return loadTexture(public, asset, w, h, false)
}

func loadTexture(public, asset string, w, h float64, allowOpaque bool) (*mask, error) {
	name := filepath.FromSlash(strings.TrimPrefix(asset, "/"))
	if !filepath.IsLocal(name) || w <= 0 || h <= 0 {
		return nil, fmt.Errorf("invalid texture %q or size", asset)
	}
	f, err := os.Open(filepath.Join(public, name))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, err
	}
	m := alphaMask(img, w, h)
	if (!allowOpaque && !slices.Contains(m.solid, false)) || !slices.Contains(m.solid, true) {
		return nil, fmt.Errorf("%s has no alpha boundary", asset)
	}
	return m, nil
}

func alphaMask(img image.Image, w, h float64) *mask {
	b := img.Bounds()
	dx, dy := w/float64(b.Dx()), h/float64(b.Dy())
	m := &mask{width: b.Dx(), height: b.Dy(), solid: make([]bool, b.Dx()*b.Dy()), pitch: max(dx, dy)}
	m.project = func(x, y float64) point { return point{X: x*dx - w/2, Y: y*dy - h/2} }
	for i := range m.solid {
		_, _, _, a := img.At(b.Min.X+i%m.width, b.Min.Y+i/m.width).RGBA()
		m.solid[i] = a >= 0x8000
	}
	return m
}

func (m *mask) center(i int) point {
	return m.project(float64(i%m.width)+.5, float64(i/m.width)+.5)
}

// Use 4-connected pixels so transparent pixels outside the rim are never
// mistaken for the pit. An opening that leaks to the image border is unsafe.
func (m *mask) component(start int) []bool {
	seen := make([]bool, len(m.solid))
	seen[start] = true
	queue := []int{start}
	for len(queue) > 0 {
		i := queue[0]
		queue = queue[1:]
		for _, j := range []int{i - 1, i + 1, i - m.width, i + m.width} {
			if j < 0 || j >= len(seen) || seen[j] || m.solid[j] != m.solid[start] {
				continue
			}
			if j/m.width != i/m.width && j%m.width != i%m.width {
				continue
			}
			seen[j] = true
			queue = append(queue, j)
		}
	}
	return seen
}

func (m *mask) opening(cx, cy float64) error {
	seed := (m.height/2)*m.width + m.width/2
	if m.solid[seed] {
		return fmt.Errorf("expected a transparent center")
	}
	hole := m.component(seed)
	for i, on := range hole {
		if on && (i < m.width || i >= len(hole)-m.width || i%m.width == 0 || i%m.width == m.width-1) {
			return fmt.Errorf("center opening reaches the exterior")
		}
	}
	m.solid = hole
	local := m.project
	m.project = func(x, y float64) point {
		p := local(x, y)
		return point{X: p.X + cx, Y: p.Y + cy}
	}
	return nil
}

// The wall is part of a building skin. Measure its thickness on the middle
// half of the run, away from junctions. Extend that band into the adjacent
// straight walls to close both seams, keeping only visible skin pixels.
func (m *mask) wall(b *config.BuildingDef, part config.ExpandedVisualPart) error {
	local := m.project
	s, c := math.Sincos(part.RotDeg * math.Pi / 180)
	m.project = func(x, y float64) point {
		p := local(x, y)
		u, v := p.X+b.WorldW/2-part.X, p.Y+b.WorldH/2-part.Y
		return point{X: c*u + s*v, Y: c*v - s*u}
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for i, on := range m.solid {
		if !on {
			continue
		}
		p := m.center(i)
		if math.Abs(p.X) < part.W/4 && math.Abs(p.Y) < part.H {
			lo, hi = min(lo, p.Y), max(hi, p.Y)
		}
	}
	m.bandLo, m.bandHi = lo, hi
	if lo >= 0 || hi <= 0 || hi-lo < part.H/2 || hi-lo > part.H*1.5 {
		return fmt.Errorf("no reliable wall band at %s", part.PathID)
	}
	for i, on := range m.solid {
		if !on {
			continue
		}
		p := m.center(i)
		m.solid[i] = math.Abs(p.X) <= (part.W+part.H)/2 && p.Y >= lo-1e-8 && p.Y <= hi+1e-8
	}
	return nil
}

func cross(a, b, p point) float64 {
	return (b.X-a.X)*(p.Y-a.Y) - (b.Y-a.Y)*(p.X-a.X)
}

// Only the outermost pixel corners on each scanline can be hull vertices.
// The hull is a candidate, never accepted without checking the original mask.
func (m *mask) outline() ([]point, error) {
	first := slices.Index(m.solid, true)
	if first < 0 || !slices.Contains(m.solid, false) {
		return nil, fmt.Errorf("no outline")
	}
	return m.hull(1.5)
}

func (m *mask) hull(tolerance float64) ([]point, error) {
	var pts []point
	for y := 0; y < m.height; y++ {
		row := m.solid[y*m.width : (y+1)*m.width]
		left := slices.Index(row, true)
		if left < 0 {
			continue
		}
		right := m.width
		for !row[right-1] {
			right--
		}
		for _, x := range []int{left, right} {
			pts = append(pts, point{X: float64(x), Y: float64(y)}, point{X: float64(x), Y: float64(y + 1)})
		}
	}
	sort.Slice(pts, func(i, j int) bool {
		a, b := pts[i], pts[j]
		return a.X < b.X || (a.X == b.X && a.Y < b.Y)
	})
	pts = slices.Compact(pts)
	half := func() []point {
		var chain []point
		for _, p := range pts {
			for len(chain) >= 2 && cross(chain[len(chain)-2], chain[len(chain)-1], p) <= 0 {
				chain = chain[:len(chain)-1]
			}
			chain = append(chain, p)
		}
		return chain[:len(chain)-1]
	}
	hull := half()
	slices.Reverse(pts)
	hull = append(hull, half()...)
	// Stop before simplifying a thin four-sided strip into a triangle.
	for len(hull) > 3 {
		best, idx := tolerance, -1
		for i, p := range hull {
			a, b := hull[(i+len(hull)-1)%len(hull)], hull[(i+1)%len(hull)]
			d := cross(a, p, b) / math.Hypot(b.X-a.X, b.Y-a.Y)
			if d < best && (len(hull) > 4 || d < .5) {
				best, idx = d, i
			}
		}
		if idx < 0 {
			break
		}
		hull = slices.Delete(hull, idx, idx+1)
	}
	if len(hull) > 24 {
		return nil, fmt.Errorf("complex outline (%d vertices)", len(hull))
	}
	for i, p := range hull {
		q := m.project(p.X, p.Y)
		hull[i] = point{X: round(q.X), Y: round(q.Y)}
	}
	return hull, nil
}

func round(v float64) float64 { return math.Round(v*10000) / 10000 }

// IoU alone can hide a narrow door in a large wall. Also reject any deep
// mismatch, even a single pixel several samples away from the inferred edge.
func (m *mask) check(poly []point) (float64, error) {
	first := slices.Index(m.solid, true)
	if first < 0 || !slices.Equal(m.component(first), m.solid) {
		return 0, fmt.Errorf("expected a single connected component")
	}
	hit, union := 0, 0
	inv := make([]float64, len(poly))
	for i, a := range poly {
		b := poly[(i+1)%len(poly)]
		inv[i] = 1 / math.Hypot(b.X-a.X, b.Y-a.Y)
	}
	for i, on := range m.solid {
		p := m.center(i)
		d := math.Inf(1)
		for j, a := range poly {
			d = min(d, cross(a, poly[(j+1)%len(poly)], p)*inv[j])
			if !on && d < 0 {
				break
			}
		}
		inside := d >= 0
		if on != inside && math.Abs(d) > 3*m.pitch {
			return 0, fmt.Errorf("deep gap or protrusion at pixel (%d,%d)", i%m.width, i/m.width)
		}
		if inside || on {
			union++
		}
		if inside && on {
			hit++
		}
	}
	if union == 0 {
		return 0, fmt.Errorf("empty footprint")
	}
	iou := float64(hit) / float64(union)
	if iou < .96 {
		return iou, fmt.Errorf("IoU %.2f%% below 96%%", iou*100)
	}
	return iou, nil
}

// Intersect the wall with a measured face without skewing the end caps.
func clipFace(poly []point, y float64, keepAboveY bool) []point {
	var out []point
	for i, a := range poly {
		b := poly[(i+1)%len(poly)]
		if a.Y == y || (a.Y > y) == keepAboveY {
			out = append(out, a)
		}
		if (a.Y-y)*(b.Y-y) < 0 {
			x := a.X + (y-a.Y)*(b.X-a.X)/(b.Y-a.Y)
			out = append(out, point{X: round(x), Y: y})
		}
	}
	return out
}
