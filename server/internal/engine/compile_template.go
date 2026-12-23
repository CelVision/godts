package engine

import (
	"dts2d/internal/config"
)

// compileTemplateV2IntoZone expands Schema v2 RoomFrames, L4 Buildings, L4 OutdoorEntities,
// Entities, and ZoneRegions onto z after legacy Spatial slices are copied. Pure relative to SimWorld globals.
func compileTemplateV2IntoZone(gd *config.GameData, z *MapZone, tmpl *config.MapTemplate) {
	if gd == nil || z == nil || tmpl == nil {
		return
	}
	if len(tmpl.ZoneRegions) > 0 {
		z.ZoneRegions = append(z.ZoneRegions, tmpl.ZoneRegions...)
	}
	// Mirror water terrainZones into ZoneRegions so judge_zones.go enforces them uniformly.
	for _, tz := range tmpl.Spatial.TerrainZones {
		var tags []string
		switch tz.Kind {
		case "water_deep":
			tags = []string{"water_deep", "no_loot_spawn", "no_trap_spawn", "npc_forbidden", "no_player_tp"}
		case "water_wadeable":
			tags = []string{"water_wadeable", "no_loot_spawn", "no_trap_spawn", "no_player_tp"}
		default:
			continue
		}
		z.ZoneRegions = append(z.ZoneRegions, config.ZoneRegion{
			ID:    "tz_" + tz.ID,
			Shape: "rect",
			X:     tz.X,
			Y:     tz.Y,
			W:     tz.W,
			H:     tz.H,
			Tags:  tags,
		})
	}
	if gd.Prefabs != nil {
		for _, bp := range tmpl.Buildings {
			exp, err := config.ExpandBuilding(gd.Prefabs, bp.ID, bp.BuildingID, bp.X, bp.Y, bp.RotDeg)
			if err != nil {
				continue
			}
			bldName := bp.BuildingID
			if bld := gd.Prefabs.Buildings[bp.BuildingID]; bld != nil && bld.Name != "" {
				bldName = bld.Name
			}
			for _, col := range exp.Obstacles {
				if !col.BlocksMove && !col.BlocksBullets && !col.BlocksVision && !col.BlocksBlast {
					continue
				}
				z.Obstacles = append(z.Obstacles, config.ShellColliderBoundingRect(col))
			}
			if len(exp.InteriorZones) > 0 {
				z.ZoneRegions = append(z.ZoneRegions, exp.InteriorZones...)
			}
			for _, ds := range exp.Doors {
				if ds.DefaultDevice == "" {
					continue
				}
				z.Doors = append(z.Doors, &DoorRuntime{
					ID:              ds.ID,
					PrefabID:        ds.DefaultDevice,
					DeviceKind:      ds.DefaultDevice,
					Label:           bldName + "门",
					X:               ds.X,
					Y:               ds.Y,
					W:               ds.W,
					H:               ds.H,
					InteractRadiusM: DefaultDoorInteractRadiusM,
				})
			}
		}
		for _, oe := range tmpl.OutdoorEntities {
			col, bush, _, err := config.ExpandOutdoorEntity(gd.Prefabs, oe)
			if err != nil {
				continue
			}
			if bush != nil {
				z.Bushes = append(z.Bushes, *bush)
			}
			if col != nil {
				z.Obstacles = append(z.Obstacles, config.ShellColliderBoundingRect(*col))
			}
		}
	}
	for _, rf := range tmpl.RoomFrames {
		shell := gd.RoomShellsByID[rf.ShellID]
		if shell == nil {
			continue
		}
		exp := config.ExpandRoomFrame(*shell, rf)
		for _, col := range exp.Colliders {
			if !col.BlocksMove && !col.BlocksBullets && !col.BlocksVision && !col.BlocksBlast {
				continue
			}
			z.Obstacles = append(z.Obstacles, config.ShellColliderBoundingRect(col))
		}
		if exp.InteriorZone != nil {
			z.ZoneRegions = append(z.ZoneRegions, *exp.InteriorZone)
		}
		for _, ds := range exp.DoorSlots {
			if ds.DefaultDevice == "" {
				continue
			}
			z.Doors = append(z.Doors, &DoorRuntime{
				ID:              ds.ID,
				PrefabID:        ds.DefaultDevice,
				DeviceKind:      ds.DefaultDevice,
				Label:           shell.Name + "门",
				X:               ds.X,
				Y:               ds.Y,
				W:               ds.W,
				H:               ds.H,
				InteractRadiusM: DefaultDoorInteractRadiusM,
			})
		}
	}
	for _, ent := range tmpl.Entities {
		blocksMove := false
		heightClass := ent.HeightClass
		if ent.BlocksMove != nil {
			blocksMove = *ent.BlocksMove
		} else if pref := gd.MapPropsByID[ent.PrefabID]; pref != nil {
			blocksMove = pref.Collider.BlocksMove
			if heightClass == "" {
				heightClass = pref.Collider.HeightClass
			}
		}
		if !blocksMove {
			continue
		}
		w, h := ent.W, ent.H
		if w <= 0 || h <= 0 {
			if pref := gd.MapPropsByID[ent.PrefabID]; pref != nil && pref.Collider.W > 0 && pref.Collider.H > 0 {
				w, h = pref.Collider.W, pref.Collider.H
			}
		}
		if w <= 0 || h <= 0 {
			continue
		}
		kind := "cover"
		if heightClass == "high" {
			kind = "wall"
		}
		z.Obstacles = append(z.Obstacles, config.RectObstacle{
			ID:    ent.ID,
			Kind:  kind,
			Style: "v2_entity",
			X:     ent.X - w*0.5,
			Y:     ent.Y - h*0.5,
			W:     w,
			H:     h,
		})
	}
}
