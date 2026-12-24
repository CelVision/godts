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
	// Opt in per template while other maps still rely on their original bounds.
	precise := tmpl.HasFlag("polygon_colliders")
	addCollider := func(col config.ShellColliderDef) {
		ob := config.ShellColliderBoundingRect(col)
		if precise && col.Shape == "polygon" {
			ob.Points = col.Points
		}
		z.Obstacles = append(z.Obstacles, ob)
	}
	if len(tmpl.ZoneRegions) > 0 {
		z.ZoneRegions = append(z.ZoneRegions, tmpl.ZoneRegions...)
	}
	// Mirror terrain into semantic regions for spawn and teleport checks.
	for _, tz := range tmpl.Spatial.TerrainZones {
		var tags []string
		switch tz.Kind {
		case "water_deep", "void":
			tags = []string{tz.Kind, "no_loot_spawn", "no_trap_spawn", "npc_forbidden", "no_player_tp"}
		case "water_wadeable":
			tags = []string{"water_wadeable", "no_loot_spawn", "no_trap_spawn", "no_player_tp"}
		default:
			continue
		}
		shape := "rect"
		if len(tz.Points) >= 3 {
			shape = "polygon"
		}
		z.ZoneRegions = append(z.ZoneRegions, config.ZoneRegion{
			ID:     "tz_" + tz.ID,
			Shape:  shape,
			Points: tz.Points,
			X:      tz.X,
			Y:      tz.Y,
			W:      tz.W,
			H:      tz.H,
			Tags:   tags,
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
			placements := make(map[string]config.ExpandedVisualPart, len(exp.VisualParts))
			for _, v := range exp.VisualParts {
				placements[v.PathID] = v
			}
			var spans []wallSpan
			buildingStart := len(z.Obstacles)
			for _, col := range exp.Obstacles {
				if !col.BlocksMove && !col.BlocksBullets && !col.BlocksVision && !col.BlocksBlast {
					continue
				}
				v := placements[col.ID]
				key := config.BuildingColliderKey(gd.Prefabs.Buildings[bp.BuildingID], v)
				start := len(z.Obstacles)
				if len(tmpl.Baked[key]) > 0 {
					z.Obstacles = tmpl.Baked.AppendBaked(z.Obstacles, key, v, col, false)
				} else {
					addCollider(col)
				}
				atom := gd.Prefabs.Atoms[v.AtomID]
				if atom.Category == "wall" || atom.Category == "window" {
					spans = addWallSpan(spans, z.Obstacles, start, col)
				}
			}
			applyWallSpans(z.Obstacles, spans)
			if len(exp.InteriorZones) > 0 {
				z.ZoneRegions = append(z.ZoneRegions, exp.InteriorZones...)
			}
			for _, ds := range exp.Doors {
				if ds.DefaultDevice == "" {
					continue
				}
				kind := ds.DefaultDevice
				if atom := gd.Prefabs.Atoms[ds.DefaultDevice]; atom != nil && atom.Device != nil && isSwitchableDoorKind(atom.Device.DeviceKind) {
					kind = atom.Device.DeviceKind
				}
				if JudgeDoorObstacleKind(kind, false) == "door_closed" {
					fitWallJambs(z.Obstacles[buildingStart:], ds)
				}
				z.Doors = append(z.Doors, &DoorRuntime{
					ID:              ds.ID,
					Points:          ds.Points,
					PrefabID:        ds.DefaultDevice,
					DeviceKind:      kind,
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
			col, bush, v, err := config.ExpandOutdoorEntity(gd.Prefabs, oe)
			if err != nil {
				continue
			}
			if bush != nil {
				bush.BushMask = tmpl.BushMasks[oe.ID]
				z.Bushes = append(z.Bushes, *bush)
			}
			start := len(z.Obstacles)
			if col != nil && len(tmpl.Baked[oe.AtomID]) > 0 {
				z.Obstacles = tmpl.Baked.AppendBaked(z.Obstacles, oe.AtomID, *v, *col, true)
			} else if col != nil {
				addCollider(*col)
			}
			// Several outdoor sprites may form one surface across a torus seam.
			// Only the renderer uses this group. LOS still tests every piece.
			if col != nil && col.BlocksVision {
				group := oe.ShadowGroup
				if group == "" && len(z.Obstacles)-start > 1 {
					group = oe.ID
				}
				for j := start; j < len(z.Obstacles); j++ {
					z.Obstacles[j].ShadowGroup = group
				}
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
			addCollider(col)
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
				Points:          ds.Points,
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
