package engine

// Scene furniture is reachable from its nearest edge. Small supply boxes and
// unsupported prefabs keep their existing center-based interaction radius.
func chestContactDelta(x, y float64, ch *Chest) (float64, float64) {
	c := ch.Collider
	if ch.VisualW <= 0 || ch.VisualH <= 0 || c == nil || !c.Solid {
		return WrapDelta(ch.X-x, MapSize), WrapDelta(ch.Y-y, MapSize)
	}
	dx := WrapDelta(ch.X+c.OffsetX-x, MapSize)
	dy := WrapDelta(ch.Y+c.OffsetY-y, MapSize)
	return dx - clampFloat(dx, -c.W*.5, c.W*.5), dy - clampFloat(dy, -c.H*.5, c.H*.5)
}

func chestDistanceSq(x, y float64, ch *Chest) float64 {
	dx, dy := chestContactDelta(x, y, ch)
	return dx*dx + dy*dy
}
