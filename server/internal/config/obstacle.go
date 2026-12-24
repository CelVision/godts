package config

type Vec2 struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type RectObstacle struct {
	ID     string  `json:"id"`
	Kind   string  `json:"kind"` // "wall" | "cover" | "pillar" | "tree" | "fountain" | "bush"
	Style  string  `json:"style,omitempty"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	W      float64 `json:"w"`
	H      float64 `json:"h"`
	Points []Vec2  `json:"points,omitempty"` // Convex world-space outline, clockwise in screen coordinates. X/Y/W/H remain the bounds.
	// Compiled only. nil follows physics, [] casts no shadow, otherwise this
	// piece owns the continuous vision polygon of a structural wall.
	VisionPoints *[]Vec2   `json:"-"`
	BushMask     *BushMask `json:"-"`
	ShadowGroup  string    `json:"-"`
}

// All other vertices must lie strictly inside every directed edge. This
// excludes duplicate vertices, concavity and self-intersections at load time.
func validColliderOutline(pts []Vec2) bool {
	if len(pts) < 3 {
		return false
	}
	for i, a := range pts {
		j := (i + 1) % len(pts)
		b := pts[j]
		for k, p := range pts {
			if k != i && k != j && (b.X-a.X)*(p.Y-a.Y)-(b.Y-a.Y)*(p.X-a.X) <= 1e-9 {
				return false
			}
		}
	}
	return true
}
