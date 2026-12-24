package main

import (
	"fmt"
	"math"
	"slices"

	"dts2d/internal/config"
)

// Prefix areas of the convex hull of occupied pixels. Sweep the two
// monotone chains of the hull and integrate the distance between them.
// Reversing the sweep gives suffix areas, so every possible horizontal and
// vertical split can be evaluated in linear time in the size of the mask.
type span struct{ lo, hi int }
type chain struct {
	pts  []point
	area float64
}

func (h *chain) add(p point) {
	integral := func(a, b point) float64 { return (a.Y + b.Y) * (b.X - a.X) * .5 }
	for n := len(h.pts); n >= 2; n-- {
		a, b := h.pts[n-2], h.pts[n-1]
		if cross(a, b, p) > 0 {
			break
		}
		h.area -= integral(a, b)
		h.pts = h.pts[:n-1]
	}
	if len(h.pts) > 0 {
		h.area += integral(h.pts[len(h.pts)-1], p)
	}
	h.pts = append(h.pts, p)
}

func prefix(rows []span) []float64 {
	var lower, upper chain
	areas := make([]float64, len(rows))
	for i, row := range rows {
		if row.hi > row.lo {
			for _, x := range []int{i, i + 1} {
				lower.add(point{X: float64(x), Y: float64(row.lo)})
				upper.add(point{X: float64(x), Y: -float64(row.hi)})
			}
		}
		areas[i] = -upper.area - lower.area
	}
	return areas
}

func (m *mask) cut() (*mask, *mask) {
	cols, rows := make([]span, m.width), make([]span, m.height)
	extend := func(r *span, x int) {
		if r.hi == 0 || r.lo > x {
			r.lo = x
		}
		r.hi = max(r.hi, x+1)
	}
	for i, on := range m.solid {
		if on {
			x, y := i%m.width, i/m.width
			extend(&cols[x], y)
			extend(&rows[y], x)
		}
	}
	best, at, axis := math.Inf(1), 0, 0
	for d, lines := range [][]span{cols, rows} {
		left := prefix(lines)
		slices.Reverse(lines)
		right := prefix(lines)
		for i := 1; i < len(lines); i++ {
			a, b := left[i-1], right[len(lines)-1-i]
			if a > 0 && b > 0 && a+b < best {
				best, at, axis = a+b, i, d
			}
		}
	}
	if at == 0 {
		return nil, nil
	}
	if axis == 0 {
		return m.crop(0, 0, at, m.height), m.crop(at, 0, m.width-at, m.height)
	}
	return m.crop(0, 0, m.width, at), m.crop(0, at, m.width, m.height-at)
}

func (m *mask) crop(x, y, w, h int) *mask {
	sub := &mask{width: w, height: h, solid: make([]bool, w*h), pitch: m.pitch}
	sub.project = func(u, v float64) point { return m.project(u+float64(x), v+float64(y)) }
	for i := 0; i < h; i++ {
		copy(sub.solid[i*w:(i+1)*w], m.solid[(y+i)*m.width+x:][:w])
	}
	return sub
}

type piece struct {
	source                          *mask
	poly                            []point
	hit, union, extra, deep, detail int
}

func fitPiece(m *mask) piece {
	p := piece{source: m}
	// Don't skew near-square corners by deleting a one-pixel bevel.
	tolerance := 1.15
	if m.width == m.height && m.width < 96 {
		tolerance = .6
	}
	poly, err := m.hull(tolerance)
	if err != nil {
		p.deep = len(m.solid)
		return p
	}
	p.poly = poly
	inv := make([]float64, len(poly))
	for i, a := range poly {
		b := poly[(i+1)%len(poly)]
		inv[i] = 1 / math.Hypot(b.X-a.X, b.Y-a.Y)
	}
	for i, on := range m.solid {
		q := m.center(i)
		d := math.Inf(1)
		for j, a := range poly {
			d = min(d, cross(a, poly[(j+1)%len(poly)], q)*inv[j])
			if d < 0 {
				break
			}
		}
		if d >= 0 || on {
			p.union++
		}
		if d >= 0 && on {
			p.hit++
		}
		if d >= 0 && !on {
			p.extra++
			// Ignore shallow surface detail under 10 cm on high-resolution art.
			if d > max(.1, 3*m.pitch) {
				if m.nearSolid(i) {
					p.detail++
				} else {
					p.deep++
				}
			}
		}
	}
	return p
}

// Cuts run on integer pixel boundaries. The pieces cannot overlap, so
// intersection and union add exactly. Check the union, not each small
// fragment in isolation. Never allow a convex hull to bridge a deep gap.
func decompose(m *mask) ([][]point, float64, error) {
	if !slices.Contains(m.solid, true) {
		return nil, 0, fmt.Errorf("empty texture")
	}
	pieces := []piece{fitPiece(m)}
	for {
		hit, union, worst, at, deep := 0, 0, 0, -1, 0
		for i, p := range pieces {
			hit += p.hit
			union += p.union
			depth := p.deep
			if len(pieces) < 10 && p.hit*100 < p.union*97 {
				depth += p.detail
			}
			deep += depth
			weight := p.extra + 1000*depth
			if weight > worst {
				worst, at = weight, i
			}
		}
		score := float64(hit) / float64(max(1, union))
		if deep == 0 && score >= .96 {
			out := make([][]point, len(pieces))
			for i, p := range pieces {
				out[i] = p.poly
			}
			return out, score, nil
		}
		if at < 0 || len(pieces) >= config.MaxColliderPieces {
			return nil, score, fmt.Errorf("IoU %.2f%%, %d deep mismatches at %d pieces", score*100, deep, len(pieces))
		}
		a, b := pieces[at].source.cut()
		if a == nil {
			return nil, score, fmt.Errorf("cannot isolate gap")
		}
		pieces[at] = fitPiece(a)
		pieces = append(pieces, fitPiece(b))
	}
}

// A pinhole or a hairline in the paint should not trigger repeated splits.
// Still count every pixel in the final IoU, including these tiny defects.
func (m *mask) nearSolid(i int) bool {
	x, y := i%m.width, i/m.width
	radius := int(math.Min(4, math.Floor(.10/m.pitch)))
	for j := max(0, y-radius); j <= min(m.height-1, y+radius); j++ {
		for k := max(0, x-radius); k <= min(m.width-1, x+radius); k++ {
			if m.solid[j*m.width+k] {
				return true
			}
		}
	}
	return false
}

func (m *mask) trim() *mask {
	x0, y0, x1, y1 := m.width, m.height, 0, 0
	for i, on := range m.solid {
		if on {
			x, y := i%m.width, i/m.width
			x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x+1), max(y1, y+1)
		}
	}
	return m.crop(x0, y0, x1-x0, y1-y0)
}
