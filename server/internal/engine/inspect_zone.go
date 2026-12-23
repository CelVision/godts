package engine

import (
	"sort"
	"time"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

// BuildFullZoneInspectSnapshot builds an unoccluded full-90m battlefield snapshot and pure audit report
// for any loaded MapTemplate. If the template is active in this room, live entities (items, containers,
// doors, devices, traps, NPCs) are included without fog/LOS culling; otherwise a read-only ephemeral zone
// is synthesized from the template without mutating SimWorld IDs or live zones.
func (w *SimWorld) BuildFullZoneInspectSnapshot(templateID string) (protocol.WorldSnapshot, InspectAuditReport, *config.MapTemplate, bool, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.gd == nil {
		return protocol.WorldSnapshot{}, InspectAuditReport{}, nil, false, false
	}
	tmpl := w.gd.MapTemplatesByID[templateID]
	if tmpl == nil {
		return protocol.WorldSnapshot{}, InspectAuditReport{}, nil, false, false
	}

	var z *MapZone
	liveInRoom := false
	for _, mid := range w.zoneOrder {
		cand := w.zones[mid]
		if cand != nil && cand.Meta.TemplateID == templateID {
			z = cand
			liveInRoom = true
			break
		}
	}
	if z == nil {
		z = w.buildReadOnlyInspectZoneLocked(tmpl)
	}

	snap := protocol.WorldSnapshot{
		Tick:           w.currentTick,
		RoomMode:       w.Mode,
		MapID:          z.Meta.ID,
		MapName:        tmpl.Name,
		TemplateID:     tmpl.TemplateID,
		BiomeID:        tmpl.BiomeID,
		IsIndoor:       tmpl.IsIndoor,
		StaticIncluded: true,
		RestrictStage:  w.Match.RestrictStage,
		WeatherID:      0,
		WeatherName:    "晴天",
		ServerTimeMs:   time.Now().UnixMilli(),
		Self: protocol.ActorView{
			ID:           0,
			Name:         "INSPECTOR",
			X:            MapSize * 0.5,
			Y:            MapSize * 0.5,
			Alive:        true,
			EnemyVisionM: 120,
			ItemSenseM:   120,
		},
	}

	if tmpl.WeatherExposure >= 0 {
		exp := tmpl.WeatherExposure
		snap.WeatherExposure = &exp
	}

	snap.Obstacles = make([]protocol.ObstacleView, 0, len(z.Obstacles))
	for _, ob := range z.Obstacles {
		snap.Obstacles = append(snap.Obstacles, protocol.ObstacleView{ID: ob.ID, Kind: ob.Kind, Style: ob.Style, X: ob.X, Y: ob.Y, W: ob.W, H: ob.H})
	}
	snap.Bushes = make([]protocol.ObstacleView, 0, len(z.Bushes))
	for _, bu := range z.Bushes {
		snap.Bushes = append(snap.Bushes, protocol.ObstacleView{ID: bu.ID, Kind: bu.Kind, Style: bu.Style, X: bu.X, Y: bu.Y, W: bu.W, H: bu.H})
	}
	snap.Scenery = make([]protocol.SceneryView, 0, len(z.Scenery))
	for _, sc := range z.Scenery {
		snap.Scenery = append(snap.Scenery, protocol.SceneryView{ID: sc.ID, Kind: sc.Kind, Style: sc.Style, Label: sc.Label, X: sc.X, Y: sc.Y, W: sc.W, H: sc.H})
	}
	if len(z.TerrainZones) > 0 {
		snap.TerrainZones = make([]protocol.ObstacleView, 0, len(z.TerrainZones))
		for _, tz := range z.TerrainZones {
			snap.TerrainZones = append(snap.TerrainZones, protocol.ObstacleView{ID: tz.ID, Kind: tz.Kind, Style: tz.Style, X: tz.X, Y: tz.Y, W: tz.W, H: tz.H})
		}
	}
	if len(z.ZoneRegions) > 0 {
		snap.ZoneRegions = make([]protocol.ZoneRegionView, 0, len(z.ZoneRegions))
		for _, zr := range z.ZoneRegions {
			snap.ZoneRegions = append(snap.ZoneRegions, protocol.ZoneRegionView{
				ID:     zr.ID,
				Label:  zr.Label,
				Shape:  zr.Shape,
				X:      zr.X,
				Y:      zr.Y,
				W:      zr.W,
				H:      zr.H,
				CX:     zr.CX,
				CY:     zr.CY,
				R:      zr.R,
				Points: append([]config.Vec2(nil), zr.Points...),
				Tags:   append([]string(nil), zr.Tags...),
			})
		}
	}

	for _, ch := range z.Chests {
		if ch == nil {
			continue
		}
		tier := ch.Tier
		if tier == "" {
			tier = "large"
		}
		cv := protocol.ChestView{
			ID:             ch.ID,
			Tier:           tier,
			ContainerID:    ch.ContainerID,
			PrefabID:       ch.PrefabID,
			Label:          chestDisplayLabel(ch),
			Verb:           chestDisplayVerb(ch),
			InteractScript: ch.InteractScript,
			SPCost:         ch.SPCost,
			Capacity:       ch.Capacity,
			Locked:         ch.Locked,
			Dormant:        ch.Dormant,
			UnlockStage:    ch.UnlockStage,
			UnlockKey:      ch.UnlockKey,
			SearchSec:      ch.SearchSec,
			X:              ch.X,
			Y:              ch.Y,
			Opened:         ch.Opened,
			ItemCount:      len(ch.Items),
		}
		if ch.Collider != nil && ch.Collider.Solid && ch.Collider.W > 0 && ch.Collider.H > 0 {
			cv.Solid = true
			cv.ColliderW = ch.Collider.W
			cv.ColliderH = ch.Collider.H
		}
		snap.Chests = append(snap.Chests, cv)
	}

	for _, dr := range z.Doors {
		if dr == nil {
			continue
		}
		snap.Doors = append(snap.Doors, protocol.DoorView{
			ID:         dr.ID,
			DeviceID:   dr.DeviceID,
			PrefabID:   dr.PrefabID,
			DeviceKind: dr.DeviceKind,
			Label:      doorDisplayLabel(dr),
			GroupTag:   dr.GroupTag,
			X:          dr.X,
			Y:          dr.Y,
			W:          dr.W,
			H:          dr.H,
			Open:       dr.Open,
			Locked:     dr.Locked,
			UnlockKey:  dr.UnlockKey,
		})
	}
	sort.Slice(snap.Doors, func(i, j int) bool { return snap.Doors[i].ID < snap.Doors[j].ID })

	for _, dev := range z.Devices {
		if dev == nil {
			continue
		}
		snap.Devices = append(snap.Devices, protocol.DeviceView{
			ID:              dev.ID,
			DeviceID:        dev.DeviceID,
			PrefabID:        dev.PrefabID,
			DeviceKind:      dev.DeviceKind,
			Label:           dev.Label,
			Verb:            dev.Verb,
			GroupTag:        dev.GroupTag,
			State:           dev.State,
			X:               dev.X,
			Y:               dev.Y,
			W:               dev.W,
			H:               dev.H,
			InteractRadiusM: dev.InteractRadiusM,
		})
	}
	sort.Slice(snap.Devices, func(i, j int) bool { return snap.Devices[i].ID < snap.Devices[j].ID })

	// Reveal real names & tiers (including ground_hidden) for developer inspection.
	for _, gi := range z.Items {
		if gi == nil {
			continue
		}
		snap.Items = append(snap.Items, protocol.GroundItemView{
			ID:          gi.ID,
			TemplateID:  gi.Item.TemplateID,
			ItemID:      gi.Item.ItemID,
			OriginName:  gi.Item.OriginName,
			EnhanceLv:   gi.Item.EnhanceLv,
			BehaviorID:  gi.Item.BehaviorID,
			WeaponClass: weaponClassForItem(&gi.Item),
			Name:        gi.Item.Name,
			Kind:        gi.Item.Kind,
			Effect:      gi.Item.Effect,
			Stack:       gi.Item.Stack,
			MaxStack:    resolveItemMaxStack(w.gd, &gi.Item),
			Flags:       append([]string(nil), gi.Item.Flags...),
			X:           gi.X,
			Y:           gi.Y,
			Tier:        gi.Tier,
		})
	}
	sort.Slice(snap.Items, func(i, j int) bool { return snap.Items[i].ID < snap.Items[j].ID })

	for _, tr := range z.Traps {
		snap.Traps = append(snap.Traps, protocol.TrapView{
			ID:              tr.ID,
			OwnerID:         tr.OwnerID,
			Name:            tr.Name,
			X:               tr.X,
			Y:               tr.Y,
			RadiusM:         tr.RadiusM,
			DiscoverRadiusM: 99,
			IsNatural:       tr.OwnerID == 0,
		})
	}
	sort.Slice(snap.Traps, func(i, j int) bool { return snap.Traps[i].ID < snap.Traps[j].ID })

	if liveInRoom {
		for _, a := range z.Actors {
			if a == nil || !a.Alive {
				continue
			}
			snap.Actors = append(snap.Actors, w.toActorView(a, false))
		}
		sort.Slice(snap.Actors, func(i, j int) bool { return snap.Actors[i].ID < snap.Actors[j].ID })
	}

	audit := JudgeZoneInspectAudit(z, tmpl)
	return snap, audit, tmpl, liveInRoom, true
}

func (w *SimWorld) buildReadOnlyInspectZoneLocked(tmpl *config.MapTemplate) *MapZone {
	sp := tmpl.Spatial
	z := &MapZone{
		Meta: ActiveMapMeta{
			ID:              tmpl.SlotID,
			Name:            tmpl.Name,
			TemplateID:      tmpl.TemplateID,
			BiomeID:         tmpl.BiomeID,
			IsIndoor:        tmpl.IsIndoor,
			WeatherExposure: tmpl.WeatherExposure,
			HasExposure:     true,
		},
		Corpses:      make(map[uint64]*Corpse),
		Items:        make(map[uint64]*GroundItem),
		Traps:        make(map[uint64]*Trap),
		Projectiles:  make(map[uint64]*Projectile),
		Mines:        make(map[uint64]*Mine),
		Obstacles:    append([]config.RectObstacle(nil), sp.Obstacles...),
		TerrainZones: append([]config.RectObstacle(nil), sp.TerrainZones...),
		Bushes:       append([]config.RectObstacle(nil), sp.Bushes...),
		Scenery:      append([]config.SceneryProp(nil), sp.Scenery...),
		ChestAnchors: append([]config.Vec2(nil), sp.ChestPoints...),
	}
	compileTemplateV2IntoZone(w.gd, z, tmpl)
	for i := range tmpl.Containers {
		inst := &tmpl.Containers[i]
		ch := synthesizeReadOnlyChest(w.gd, uint64(9000000+i), inst)
		z.Chests = append(z.Chests, ch)
	}
	if len(tmpl.Devices) > 0 {
		w.spawnTemplateDevicesLocked(z, tmpl)
	} else {
		z.RebuildStaticCaches()
	}
	return z
}

func synthesizeReadOnlyChest(gd *config.GameData, syntheticID uint64, inst *config.ContainerInstance) *Chest {
	ch := &Chest{
		ID:          syntheticID,
		ContainerID: inst.ContainerID,
		InstanceID:  inst.InstanceID,
		Tier:        "small",
		X:           inst.X,
		Y:           inst.Y,
	}
	if inst.ContainerID == "chest_rare" || inst.ContainerID == "safe" {
		ch.Tier = "large"
	}
	if gd != nil && gd.ContainersByID != nil {
		if pref := gd.ContainersByID[inst.ContainerID]; pref != nil {
			ch.Label = pref.Label
			ch.Verb = pref.Verb
			ch.PrefabID = pref.PrefabID
			ch.InteractScript = pref.InteractScript
			ch.SPCost = pref.SPCost
			ch.Capacity = pref.DefaultCapacity
			ch.SearchSec = pref.SearchSec
			ch.Restockable = pref.Restockable
			if pref.Collider != nil {
				cp := *pref.Collider
				ch.Collider = &cp
			}
		}
	}
	if inst.Label != "" {
		ch.Label = inst.Label
	}
	if inst.CapacityOverride > 0 {
		ch.Capacity = inst.CapacityOverride
	}
	ch.UnlockStage = inst.UnlockStage
	ch.Dormant = inst.UnlockStage > 0
	if inst.UnlockKey != "" {
		ch.UnlockKey = inst.UnlockKey
	}
	if ch.InteractScript == "locked_key" {
		ch.Locked = true
	}
	if ch.Verb == "" {
		ch.Verb = "开启"
	}
	if ch.Capacity <= 0 {
		ch.Capacity = 8
	}
	return ch
}

// BuildFullZoneInspectSnapshot delegates full-lit inspection through the Room boundary.
func (r *Room) BuildFullZoneInspectSnapshot(templateID string) (protocol.WorldSnapshot, InspectAuditReport, *config.MapTemplate, bool, bool) {
	if r == nil || r.Sim == nil {
		return protocol.WorldSnapshot{}, InspectAuditReport{}, nil, false, false
	}
	return r.Sim.BuildFullZoneInspectSnapshot(templateID)
}
