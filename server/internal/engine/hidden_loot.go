package engine

import "dts2d/internal/config"

const MinHiddenLootSpacingM = 10.0

// findHiddenLootSpawnLocked selects a valid ground_hidden spot obeying Rule #11:
// >= 10m from existing hidden items, dry ground only, clear of walls and chests.
func (w *SimWorld) findHiddenLootSpawnLocked(z *MapZone, _ config.ItemSpec) (float64, float64) {
	if z == nil {
		return MapCenter, MapCenter
	}
	minD2 := MinHiddenLootSpacingM * MinHiddenLootSpacingM
	for try := 0; try < 120; try++ {
		x := 6.0 + w.rng.Float64()*(MapSize-12.0)
		y := 6.0 + w.rng.Float64()*(MapSize-12.0)
		if circleHitsAnyObstacle(z, x, y, 0.9) || pointInNoSpawnTerrain(z, x, y) || JudgeSpawnBlockedByZone(z.ZoneRegions, x, y, false) {
			continue
		}
		tooClose := false
		for _, ch := range z.Chests {
			if ch != nil && TorusDistSq(x, y, ch.X, ch.Y, MapSize) < 2.4*2.4 {
				tooClose = true
				break
			}
		}
		if tooClose {
			continue
		}
		for _, gi := range z.Items {
			if gi != nil && JudgeGroundItemIsHidden(gi.Tier) && TorusDistSq(x, y, gi.X, gi.Y, MapSize) < minD2 {
				tooClose = true
				break
			}
		}
		if !tooClose {
			return x, y
		}
	}
	return w.findSafeLootSpawn(z)
}

// anchorHiddenSCPCloudLocked pins m32_scp_facility's hidden floating cloud (浮云 / itm_fy_02b82330)
// directly beneath a random alive Type-88 SCP's feet so players must kite the SCP to claim it.
func (w *SimWorld) anchorHiddenSCPCloudLocked() {
	z := w.zones[32]
	if z == nil || z.Meta.TemplateID != "m32_scp_facility" {
		return
	}
	var scps []*Actor
	for _, a := range w.actors {
		if a != nil && a.Alive && a.IsBot && a.NpcType == 88 && a.MapID == 32 {
			scps = append(scps, a)
		}
	}
	if len(scps) == 0 {
		return
	}
	chosen := scps[w.rng.Intn(len(scps))]
	for _, gi := range z.Items {
		if gi != nil && gi.Item.TemplateID == "itm_fy_02b82330" {
			gi.Tier = "ground_hidden"
			z.ItemGrid.Remove(gi.ID, gi.X, gi.Y)
			gi.X = chosen.X
			gi.Y = chosen.Y
			z.ItemGrid.Insert(gi.ID, gi.X, gi.Y)
			return
		}
	}
}
