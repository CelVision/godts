package engine

import (
	"math"

	"dts2d/internal/config"
)

// Wall spans exist only during the expansion of a single building. Transparent
// texture padding and cuts between baked convex pieces aren't openings.
type wallSpan struct {
	owner          int
	x0, y0, x1, y1 float64
}

func addWallSpan(spans []wallSpan, obs []config.RectObstacle, start int, col config.ShellColliderDef) []wallSpan {
	if col.Shape != "rect" && col.Shape != "polygon" {
		return spans
	}
	empty := []config.Vec2{}
	for i := start; i < len(obs); i++ {
		obs[i].VisionPoints = &empty
	}
	if !col.BlocksVision {
		return spans
	}
	if col.Shape == "polygon" {
		// Keep the rotated corners (including M32's chamfer), never their AABB.
		outline := append([]config.Vec2(nil), col.Points...)
		obs[start].VisionPoints = &outline
		return spans
	}
	return append(spans, wallSpan{start, col.X, col.Y, col.X + col.W, col.Y + col.H})
}

// Several room kits reuse a narrower square corner post. Grow it only when
// its center and the adjacent wall end match a flush, full-thickness joint.
func fitCornerPosts(spans []wallSpan) {
	const eps = 1e-7
	for i, s := range spans {
		if math.Abs((s.x1-s.x0)-(s.y1-s.y0)) > eps {
			continue
		}
		x, y := (s.x0+s.x1)/2, (s.y0+s.y1)/2
		for _, b := range spans {
			r := min(b.x1-b.x0, b.y1-b.y0) / 2
			if r <= (s.x1-s.x0)/2+eps {
				continue
			}
			flushX := math.Abs(x-(b.x0+b.x1)/2) < eps && math.Abs(max(b.y0-y, y-b.y1)-r) < eps
			flushY := math.Abs(y-(b.y0+b.y1)/2) < eps && math.Abs(max(b.x0-x, x-b.x1)-r) < eps
			if flushX || flushY {
				spans[i] = wallSpan{s.owner, x - r, y - r, x + r, y + r}
				break
			}
		}
	}
}

// Match the ends of collinear walls to the actual door collider, including
// rotated door leaves. Only fill sub-radius trim outside the opening.
func fitWallJambs(obs []config.RectObstacle, d config.ShellDoorSlot) {
	sn, cs := math.Sincos(d.RotDeg * math.Pi / 180)
	cx, cy := d.X+d.W/2, d.Y+d.H/2
	for _, ob := range obs {
		if ob.VisionPoints == nil {
			continue
		}
		p := *ob.VisionPoints
		for i, a := range p {
			j := (i + 1) % len(p)
			b := p[j]
			length := math.Hypot(b.X-a.X, b.Y-a.Y)
			nx, ny := (b.Y-a.Y)/length, (a.X-b.X)/length
			if math.Abs(nx*sn-ny*cs) > 1e-5 {
				continue
			}
			dx, dy := cx-(a.X+b.X)/2, cy-(a.Y+b.Y)/2
			if math.Abs(dx*ny-dy*nx) > .002 { // millimeter precision in the part placements
				continue
			}
			extent := (math.Abs(nx)*d.W + math.Abs(ny)*d.H) / 2
			if len(d.Points) == 4 {
				extent = math.Abs((d.Points[0].X-cx)*nx + (d.Points[0].Y-cy)*ny)
			}
			gap := dx*nx + dy*ny - extent
			if gap > 0 && gap <= ActorRadius {
				p[i] = config.Vec2{X: a.X + nx*gap, Y: a.Y + ny*gap}
				p[j] = config.Vec2{X: b.X + nx*gap, Y: b.Y + ny*gap}
			}
		}
	}
}

// Only join flush faces with equal thickness. Never bridge positive gaps
// between nominal endpoints, even when a door isn't visible to this viewer.
func (s wallSpan) joins(b wallSpan) bool {
	const eps = 1e-7 // floating point noise from room transforms
	horizontal := math.Abs(s.y0-b.y0) < eps && math.Abs(s.y1-b.y1) < eps &&
		s.x0 <= b.x1+eps && b.x0 <= s.x1+eps
	vertical := math.Abs(s.x0-b.x0) < eps && math.Abs(s.x1-b.x1) < eps &&
		s.y0 <= b.y1+eps && b.y0 <= s.y1+eps
	return horizontal || vertical
}

func applyWallSpans(obs []config.RectObstacle, spans []wallSpan) {
	fitCornerPosts(spans)
	for len(spans) > 0 {
		s := spans[0]
		spans = spans[1:]
		for i := 0; i < len(spans); {
			b := spans[i]
			if !s.joins(b) {
				i++
				continue
			}
			s.x0, s.y0 = min(s.x0, b.x0), min(s.y0, b.y0)
			s.x1, s.y1 = max(s.x1, b.x1), max(s.y1, b.y1)
			spans = append(spans[:i], spans[i+1:]...)
			i = 0 // a previously disjoint span may now touch this end
		}
		obs[s.owner].VisionPoints = &[]config.Vec2{
			{X: s.x0, Y: s.y0}, {X: s.x1, Y: s.y0},
			{X: s.x1, Y: s.y1}, {X: s.x0, Y: s.y1},
		}
	}
}
