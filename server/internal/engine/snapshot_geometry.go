package engine

import "dts2d/internal/protocol"

// Both inspection and play share the same immutable static outlines.
func appendStaticGeometry(snap *protocol.WorldSnapshot, z *MapZone) {
	snap.Obstacles = make([]protocol.ObstacleView, 0, len(z.Obstacles))
	for _, ob := range z.Obstacles {
		snap.Obstacles = append(snap.Obstacles, protocol.ObstacleView(ob))
	}
	snap.Bushes = make([]protocol.ObstacleView, 0, len(z.Bushes))
	for _, bu := range z.Bushes {
		snap.Bushes = append(snap.Bushes, protocol.ObstacleView(bu))
	}
	snap.Scenery = make([]protocol.SceneryView, 0, len(z.Scenery))
	for _, sc := range z.Scenery {
		snap.Scenery = append(snap.Scenery, protocol.SceneryView{ID: sc.ID, Kind: sc.Kind, Style: sc.Style, Label: sc.Label, X: sc.X, Y: sc.Y, W: sc.W, H: sc.H})
	}
	if len(z.TerrainZones) > 0 {
		snap.TerrainZones = make([]protocol.ObstacleView, 0, len(z.TerrainZones))
		for _, tz := range z.TerrainZones {
			snap.TerrainZones = append(snap.TerrainZones, protocol.ObstacleView(tz))
		}
	}
}
