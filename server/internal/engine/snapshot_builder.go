package engine

import (
	"math"
	"sort"
	"time"

	"dts2d/internal/protocol"
)

func (w *SimWorld) isZoneActiveLocked(mapID int) bool {
	if mapID >= 0 && mapID < len(w.activeZoneMask) {
		return w.activeZoneMask[mapID]
	}
	return w.activeZoneOverflow != nil && w.activeZoneOverflow[mapID]
}

func (w *SimWorld) syncZoneIndexLocked(rebuildGrid bool) {
	for _, z := range w.zones {
		if z == nil {
			continue
		}
		z.Actors = z.Actors[:0]
		z.AliveNpcCount = 0
		if rebuildGrid && z.gridPopulated {
			z.Grid.Clear()
			z.gridPopulated = false
		}
	}
	w.activeZoneMask = [64]bool{}
	if len(w.activeZoneOverflow) > 0 {
		clear(w.activeZoneOverflow)
	}
	w.humanActors = w.humanActors[:0]
	w.allHumans = w.allHumans[:0]
	w.aliveHumanCount = 0
	for _, a := range w.actors {
		if a == nil {
			continue
		}
		if !a.IsBot {
			w.allHumans = append(w.allHumans, a)
		}
		if !a.Alive {
			continue
		}
		if !a.IsBot {
			w.humanActors = append(w.humanActors, a)
			w.aliveHumanCount++
			if a.MapID >= 0 && a.MapID < len(w.activeZoneMask) {
				w.activeZoneMask[a.MapID] = true
			} else {
				if w.activeZoneOverflow == nil {
					w.activeZoneOverflow = make(map[int]bool)
				}
				w.activeZoneOverflow[a.MapID] = true
			}
		}
		if z := w.zones[a.MapID]; z != nil {
			z.Actors = append(z.Actors, a)
			if a.IsBot {
				z.AliveNpcCount++
			}
			if rebuildGrid {
				z.Grid.Insert(a.ID, a.X, a.Y)
				z.gridPopulated = true
			}
		}
	}
	w.humanActorsSynced = true
}

func (w *SimWorld) refreshMapsCacheLocked() []int {
	nextMapIDs := w.Match.NextRestrictMapIDs()
	var nextMask [64]bool
	var nextExtra map[int]bool
	for _, nid := range nextMapIDs {
		if nid >= 0 && nid < len(nextMask) {
			nextMask[nid] = true
		} else {
			if nextExtra == nil {
				nextExtra = make(map[int]bool)
			}
			nextExtra[nid] = true
		}
	}
	isNext := func(mid int) bool {
		if mid >= 0 && mid < len(nextMask) {
			return nextMask[mid]
		}
		return nextExtra != nil && nextExtra[mid]
	}

	dirty := len(w.mapsCache) != len(w.zoneOrder) ||
		w.mapsCacheStage != w.Match.RestrictStage ||
		w.mapsCacheRestrictCnt != w.Match.RestrictedCount ||
		w.mapsCacheHacked != w.Match.Hacked
	if !dirty {
		for i, mid := range w.zoneOrder {
			mz := w.zones[mid]
			if mz == nil {
				continue
			}
			c := w.mapsCache[i]
			if c.ID != mz.Meta.ID || c.Restricted != mz.Meta.Restricted || c.NextRestricted != isNext(mid) || c.NpcCount != mz.AliveNpcCount {
				dirty = true
				break
			}
		}
	}
	if !dirty {
		return nextMapIDs
	}

	if cap(w.mapsCache) < len(w.zoneOrder) {
		w.mapsCache = make([]protocol.MapListEntry, 0, len(w.zoneOrder))
	} else {
		w.mapsCache = w.mapsCache[:0]
	}
	for _, mid := range w.zoneOrder {
		mz := w.zones[mid]
		if mz == nil {
			continue
		}
		w.mapsCache = append(w.mapsCache, protocol.MapListEntry{
			ID:             mz.Meta.ID,
			Name:           mz.Meta.Name,
			TemplateID:     mz.Meta.TemplateID,
			BiomeID:        mz.Meta.BiomeID,
			Thumbnail:      mz.Meta.Thumbnail,
			Tag:            mz.Meta.Tag,
			Description:    mz.Meta.Description,
			GridCoord:      mz.Meta.GridCoord,
			IsDeepZone:     mz.Meta.IsDeepZone,
			Restricted:     mz.Meta.Restricted,
			NextRestricted: isNext(mid),
			IsShop:         mz.Meta.IsShop,
			NpcCount:       mz.AliveNpcCount,
		})
	}
	w.mapsCacheStage = w.Match.RestrictStage
	w.mapsCacheRestrictCnt = w.Match.RestrictedCount
	w.mapsCacheHacked = w.Match.Hacked
	w.mapsCacheVer++
	return nextMapIDs
}

func (w *SimWorld) BuildSnapshotFor(tickNum, viewerID uint64) (protocol.WorldSnapshot, []protocol.LogEventPayload, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.zoneIndexDirty || w.zoneIndexTick != w.currentTick {
		w.syncZoneIndexLocked(false)
		w.zoneIndexTick = w.currentTick
		w.zoneIndexDirty = false
	}
	nextMapIDs := w.refreshMapsCacheLocked()
	return w.buildSnapshotLocked(tickNum, viewerID, nextMapIDs, nil)
}

// BuildSnapshotsForSubscribers builds delta-aware snapshots for all subscribers under a single lock acquisition.
func (w *SimWorld) BuildSnapshotsForSubscribers(tickNum uint64, subs []*Subscriber) []SubscriberSnapshot {
	if len(subs) == 0 {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.zoneIndexDirty || w.zoneIndexTick != w.currentTick {
		w.syncZoneIndexLocked(false)
		w.zoneIndexTick = w.currentTick
		w.zoneIndexDirty = false
	}
	nextMapIDs := w.refreshMapsCacheLocked()
	out := make([]SubscriberSnapshot, 0, len(subs))
	for _, sub := range subs {
		if sub == nil {
			continue
		}
		snap, logs, ok := w.buildSnapshotLocked(tickNum, sub.ActorID, nextMapIDs, &sub.snapCursor)
		if !ok {
			continue
		}
		out = append(out, SubscriberSnapshot{
			Sub:  sub,
			Snap: snap,
			Logs: logs,
		})
	}
	return out
}

func (w *SimWorld) buildSnapshotLocked(tickNum, viewerID uint64, nextMapIDs []int, cursor *SnapshotCursor) (protocol.WorldSnapshot, []protocol.LogEventPayload, bool) {
	viewer, ok := w.actors[viewerID]
	if !ok {
		return protocol.WorldSnapshot{}, nil, false
	}
	z := w.zones[viewer.MapID]
	if z == nil {
		return protocol.WorldSnapshot{}, nil, false
	}

	stance := w.gd.CombatMath.Stances[stanceOrder[viewer.StanceIdx]]

	ackSeq := viewer.LastInput.Seq
	if viewer.LastQueuedSeq > 0 {
		ackSeq = viewer.ProcessedInputSeq
	}
	snap := protocol.WorldSnapshot{
		Tick:               tickNum,
		RoomMode:           w.Mode,
		MapID:              z.Meta.ID,
		MapName:            z.Meta.Name,
		TemplateID:         z.Meta.TemplateID,
		BiomeID:            z.Meta.BiomeID,
		IsIndoor:           z.Meta.IsIndoor,
		Self:               w.toActorView(viewer, true),
		MatchPhase:         string(w.Match.Phase),
		RestrictStage:      w.Match.RestrictStage,
		MaxRestrictStages:  w.Match.Rules.MaxRestrictStages,
		NextRestrictSec:    w.Match.RestrictSec,
		WeatherID:          w.Match.WeatherID,
		WeatherName:        WeatherName(w.Match.WeatherID),
		NextRestrictMapIDs: nextMapIDs,
		EndingType:         w.Match.EndingType,
		EndingReason:       w.Match.EndingReason,
		WinMode:            w.Match.WinMode,
		WinnerNames:        append([]string(nil), w.Match.WinnerNames...),
		Ending:             w.buildEndingViewForLocked(viewer),
		Death:              w.buildDeathViewForLocked(viewer),
		ConsoleAPI:         w.Match.ConsoleAPI,
		ConsoleAPIMax:      w.Match.ConsoleAPIMax,
		LastInputSq:        ackSeq,
		ServerTimeMs:       time.Now().UnixMilli(),
	}
	if z.Meta.HasExposure {
		exp := z.Meta.WeatherExposure
		snap.WeatherExposure = &exp
	}
	if viewer.Player != nil && viewer.Player.PendingEventStory != nil {
		snap.EventStory = viewer.Player.PendingEventStory
		viewer.Player.PendingEventStory = nil
	}
	if viewer.Player != nil && viewer.Player.PendingRadarReport != nil {
		snap.RadarReport = viewer.Player.PendingRadarReport
		viewer.Player.PendingRadarReport = nil
	}
	if viewer.Player != nil && viewer.Player.RadarLeftSec > 0 && len(viewer.Player.RadarMarkers) > 0 {
		snap.RadarMarkers = append([]protocol.RadarMarkerView(nil), viewer.Player.RadarMarkers...)
	}

	for _, a := range z.Actors {
		if a.ID == viewer.ID || !a.Alive || a.MapID != viewer.MapID {
			continue
		}
		if w.canSeeActor(viewer, a) {
			snap.Actors = append(snap.Actors, w.toActorViewFor(viewer, a, false))
		}
	}
	sort.Slice(snap.Actors, func(i, j int) bool { return snap.Actors[i].ID < snap.Actors[j].ID })
	snap.BgmBooks, snap.BgmReason = w.resolveViewerBGM(viewer, z.Meta.Name, snap.Actors)

	itemSenseR := w.actorItemSenseM(viewer, stance.ItemSenseM)
	senseR2 := itemSenseR * itemSenseR
	var itemBuf [32]uint64
	candItemIDs := z.ItemGrid.QueryRadiusInto(viewer.X, viewer.Y, itemSenseR, itemBuf[:0])
	for _, gid := range candItemIDs {
		gi := z.Items[gid]
		if gi == nil {
			continue
		}
		if TorusDistSq(viewer.X, viewer.Y, gi.X, gi.Y, MapSize) <= senseR2 && !segmentBlockedByVisionWall(z, viewer.X, viewer.Y, gi.X, gi.Y) {
			if JudgeGroundItemIsHidden(gi.Tier) {
				// Rule #11: never leak hidden item identity over WS before pickup.
				snap.Items = append(snap.Items, protocol.GroundItemView{
					ID:    gi.ID,
					Name:  JudgeHiddenItemDisplayName(gi.Tier, gi.Item.Name),
					Kind:  "X",
					Stack: 1,
					X:     gi.X,
					Y:     gi.Y,
					Tier:  gi.Tier,
				})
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
	}
	sort.Slice(snap.Items, func(i, j int) bool { return snap.Items[i].ID < snap.Items[j].ID })

	trapDiscR := w.actorTrapDiscoverRadius(viewer)
	trapDiscR2 := trapDiscR * trapDiscR
	for _, tr := range z.Traps {
		sameTeam := viewer.TeamID != "" && tr.OwnerID != 0 && w.actors[tr.OwnerID] != nil && w.actors[tr.OwnerID].TeamID == viewer.TeamID
		if tr.OwnerID == viewer.ID || sameTeam || (TorusDistSq(viewer.X, viewer.Y, tr.X, tr.Y, MapSize) <= trapDiscR2 && !segmentBlockedByVisionWall(z, viewer.X, viewer.Y, tr.X, tr.Y)) {
			snap.Traps = append(snap.Traps, protocol.TrapView{
				ID:              tr.ID,
				OwnerID:         tr.OwnerID,
				Name:            tr.Name,
				X:               tr.X,
				Y:               tr.Y,
				RadiusM:         tr.RadiusM,
				DiscoverRadiusM: trapDiscR,
				IsNatural:       tr.OwnerID == 0,
			})
		}
	}
	sort.Slice(snap.Traps, func(i, j int) bool { return snap.Traps[i].ID < snap.Traps[j].ID })

	nearChestD2 := ChestOpenRadius * ChestOpenRadius
	var dormantNearID uint64
	dormantNearD2 := ChestOpenRadius * ChestOpenRadius
	for _, ch := range z.Chests {
		if chestBlockedByVisionWall(z, viewer.X, viewer.Y, ch) {
			continue
		}
		tier := ch.Tier
		if tier == "" {
			tier = "large"
		}
		var progress float64
		if viewer.ChannelChestID == ch.ID && viewer.ChannelTotalSec > 0 && viewer.ChannelLeftSec > 0 {
			progress = 1.0 - viewer.ChannelLeftSec/viewer.ChannelTotalSec
			if progress < 0 {
				progress = 0
			} else if progress > 1 {
				progress = 1
			}
		}
		isDormant := JudgeContainerDormant(ch.Dormant, ch.UnlockStage, w.Match.RestrictStage)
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
			Dormant:        isDormant,
			UnlockStage:    ch.UnlockStage,
			UnlockKey:      ch.UnlockKey,
			SearchSec:      ch.SearchSec,
			SearchProgress: progress,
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
		d2 := TorusDistSq(viewer.X, viewer.Y, ch.X, ch.Y, MapSize)
		if !isDormant && ch.Opened && d2 <= ChestOpenRadius*ChestOpenRadius && len(ch.Items) > 0 {
			for ii, it := range ch.Items {
				cv.Items = append(cv.Items, w.buildBagItemView(ii, it))
			}
		}
		if isDormant {
			if d2 <= dormantNearD2 {
				dormantNearD2 = d2
				dormantNearID = ch.ID
			}
		} else if d2 <= nearChestD2 && (!ch.Opened || len(ch.Items) > 0) {
			nearChestD2 = d2
			snap.NearChestID = ch.ID
		}
		snap.Chests = append(snap.Chests, cv)
	}
	if snap.NearChestID == 0 && dormantNearID != 0 {
		snap.NearChestID = dormantNearID
	}

	nearDoorD2 := math.MaxFloat64
	for _, dr := range z.Doors {
		if dr == nil {
			continue
		}
		cx, cy := doorCenter(dr)
		if doorBlockedByVisionWall(z, viewer.X, viewer.Y, dr) {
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
		d2 := TorusDistSq(viewer.X, viewer.Y, cx, cy, MapSize)
		if d2 <= doorInteractRadiusSq(dr) && d2 < nearDoorD2 {
			nearDoorD2 = d2
			snap.NearDoorID = dr.ID
		}
	}
	sort.Slice(snap.Doors, func(i, j int) bool { return snap.Doors[i].ID < snap.Doors[j].ID })

	nearDevD2 := math.MaxFloat64
	for _, dev := range z.Devices {
		if dev == nil {
			continue
		}
		cx, cy := deviceCenter(dev)
		if segmentBlockedByVisionWall(z, viewer.X, viewer.Y, cx, cy) {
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
		if dev.DeviceKind != "trap_hazard" && dev.DeviceKind != "defense_node" {
			d2 := TorusDistSq(viewer.X, viewer.Y, cx, cy, MapSize)
			if d2 <= deviceInteractRadiusSq(dev) && d2 < nearDevD2 {
				nearDevD2 = d2
				snap.NearDeviceID = dev.ID
			}
		}
	}
	sort.Slice(snap.Devices, func(i, j int) bool { return snap.Devices[i].ID < snap.Devices[j].ID })
	nearCorpseD2 := CorpseInteractRadius * CorpseInteractRadius
	corpseVisR := math.Max(stance.EnemyVisionM, stance.ItemSenseM)
	for _, cp := range z.Corpses {
		d2 := TorusDistSq(viewer.X, viewer.Y, cp.X, cp.Y, MapSize)
		if d2 <= corpseVisR*corpseVisR && !segmentBlockedByVisionWall(z, viewer.X, viewer.Y, cp.X, cp.Y) {
			cv := protocol.CorpseView{
				ID:     cp.ID,
				Name:   cp.Name,
				Avatar: cp.Avatar,
				X:      cp.X,
				Y:      cp.Y,
				TTL:    cp.TTL,
				Money:  cp.Money,
			}
			for ii, it := range cp.Items {
				cv.Items = append(cv.Items, w.buildBagItemView(ii, it))
			}
			snap.Corpses = append(snap.Corpses, cv)
			if d2 <= nearCorpseD2 {
				nearCorpseD2 = d2
				snap.NearCorpseID = cp.ID
			}
		}
	}
	sort.Slice(snap.Corpses, func(i, j int) bool { return snap.Corpses[i].ID < snap.Corpses[j].ID })

	// Ensure GeoVersion reflects direct test mutations on z.Obstacles.
	_ = z.visionWalls()
	if cursor == nil || !cursor.Initialized || cursor.MapID != z.Meta.ID || cursor.MapGeoVer != z.GeoVersion {
		snap.StaticIncluded = true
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
		if cursor != nil {
			cursor.MapID = z.Meta.ID
			cursor.MapGeoVer = z.GeoVersion
		}
	}

	maxVisR := stance.EnemyVisionM*WeatherVisionMult(w.Match.WeatherID)*actorTerrainVisionMult(z, viewer) + w.actorVisionBonusM(viewer)
	if viewer.ClubID == 4 && w.isClubWeaponMatched(viewer) {
		maxVisR += 7.5
	}
	for _, p := range z.Projectiles {
		isOverheadLob := p.Lobbed && p.Kind != "cannon"
		visible := p.OwnerID == viewer.ID
		if !visible {
			if isOverheadLob {
				visible = TorusDistSq(viewer.X, viewer.Y, p.X, p.Y, MapSize) <= maxVisR*maxVisR ||
					TorusDistSq(viewer.X, viewer.Y, p.TargetX, p.TargetY, MapSize) <= maxVisR*maxVisR
			} else {
				visible = TorusDistSq(viewer.X, viewer.Y, p.X, p.Y, MapSize) <= maxVisR*maxVisR && !segmentBlockedByVisionWall(z, viewer.X, viewer.Y, p.X, p.Y)
			}
		}
		if visible {
			pv := protocol.ProjectileView{
				ID: p.ID, OwnerID: p.OwnerID, Kind: p.Kind, SubPattern: p.SubPattern,
				Shape: p.Shape, Color: p.Color, Colors: p.Colors, RadiusM: p.RadiusM,
				X: p.X, Y: p.Y, VX: p.VX, VY: p.VY,
				TargetX: p.TargetX, TargetY: p.TargetY, LandRadiusM: p.LandRadiusM,
			}
			if isOverheadLob {
				pv.Lobbed = true
				pv.StartX = p.StartX
				pv.StartY = p.StartY
				maxFlight := p.MaxRangeM
				if maxFlight <= 0 {
					maxFlight = p.DistM
				}
				if maxFlight > 0 {
					pv.ArcProgress = clampFloat(1.0-p.DistLeft/maxFlight, 0, 1)
				}
			}
			snap.Projectiles = append(snap.Projectiles, pv)
		}
	}
	for _, m := range z.Mines {
		if m.OwnerID == viewer.ID || (TorusDistSq(viewer.X, viewer.Y, m.X, m.Y, MapSize) <= senseR2 && !segmentBlockedByVisionWall(z, viewer.X, viewer.Y, m.X, m.Y)) {
			pct := 1.0
			if m.ArmTotal > 0 {
				pct = 1.0 - m.ArmLeft/m.ArmTotal
			}
			if pct < 0 {
				pct = 0
			} else if pct > 1 {
				pct = 1
			}
			snap.Mines = append(snap.Mines, protocol.MineView{
				ID: m.ID, OwnerID: m.OwnerID, Elem: m.ElemEx, X: m.X, Y: m.Y, Armed: m.ArmLeft == 0, ArmPct: pct, RadiusM: m.RadiusM,
			})
		}
	}
	for _, s := range z.Slashes {
		if s.OwnerID != viewer.ID {
			rVis := maxVisR + s.RadiusM + 1.0
			if TorusDistSq(viewer.X, viewer.Y, s.X, s.Y, MapSize) > rVis*rVis || segmentBlockedByVisionWall(z, viewer.X, viewer.Y, s.X, s.Y) {
				continue
			}
		}
		snap.Slashes = append(snap.Slashes, protocol.SlashView{
			ID: s.ID, OwnerID: s.OwnerID, Kind: s.Kind, SubKind: s.SubKind, ComboStep: s.ComboStep, Elem: s.Elem, Color: s.Color, Colors: s.Colors,
			X: s.X, Y: s.Y, Yaw: s.Yaw, MinRadiusM: s.MinRadiusM, RadiusM: s.RadiusM, WidthM: s.WidthM, ArcDeg: s.ArcDeg, TTL: s.TTL,
		})
	}
	for _, sm := range z.Smokes {
		rVis := maxVisR + sm.RadiusM + 1.0
		if TorusDistSq(viewer.X, viewer.Y, sm.X, sm.Y, MapSize) > rVis*rVis || segmentBlockedByVisionWall(z, viewer.X, viewer.Y, sm.X, sm.Y) {
			continue
		}
		snap.Smokes = append(snap.Smokes, protocol.SmokeView{ID: sm.ID, X: sm.X, Y: sm.Y, RadiusM: sm.RadiusM, TTL: sm.TTL})
	}
	for _, sp := range z.SoundPings {
		snap.SoundPings = append(snap.SoundPings, protocol.SoundPingView{ID: sp.ID, Kind: sp.Kind, X: sp.X, Y: sp.Y, TTL: sp.TTL})
	}
	floatVisR2 := (maxVisR + 2.0) * (maxVisR + 2.0)
	for _, f := range z.Floats {
		if TorusDistSq(viewer.X, viewer.Y, f.X, f.Y, MapSize) > floatVisR2 || segmentBlockedByVisionWall(z, viewer.X, viewer.Y, f.X, f.Y) {
			continue
		}
		snap.CombatFloats = append(snap.CombatFloats, protocol.CombatFloatView{
			ID: f.ID, X: f.X, Y: f.Y, Text: f.Text, Tags: f.Tags, Color: f.Color, TTL: f.TTL,
		})
	}
	for i, it := range viewer.Inventory {
		if it.Name == "" {
			continue
		}
		snap.Inventory = append(snap.Inventory, w.buildBagItemView(i+2, it))
	}
	if viewer.TeamID != "" {
		for _, a := range w.allHumans {
			if a.ID != viewer.ID && !a.IsBot && a.TeamID == viewer.TeamID {
				mName := ""
				if mz := w.zones[a.MapID]; mz != nil {
					mName = mz.Meta.Name
				}
				snap.Teammates = append(snap.Teammates, protocol.TeammateView{
					ID:           a.ID,
					Name:         a.Name,
					Avatar:       a.Avatar,
					MapID:        a.MapID,
					MapName:      mName,
					X:            a.X,
					Y:            a.Y,
					HP:           a.HP,
					MaxHP:        a.MaxHP,
					WeaponKey:    w.equippedWeaponKey(a),
					Alive:        a.Alive,
					Disconnected: a.Player != nil && a.Player.Disconnected,
				})
			}
		}
		sort.Slice(snap.Teammates, func(i, j int) bool { return snap.Teammates[i].ID < snap.Teammates[j].ID })
	}

	// Live summary of maps & room-wide alive player count (per-map player counts omitted intentionally)
	snap.AlivePlayers = w.aliveHumanCount

	if cursor == nil || !cursor.Initialized || cursor.MapsVer != w.mapsCacheVer {
		snap.MapsIncluded = true
		snap.Maps = append([]protocol.MapListEntry(nil), w.mapsCache...)
		if cursor != nil {
			cursor.MapsVer = w.mapsCacheVer
		}
	}
	if w.gd != nil && len(w.gd.Shops.Items) > 0 && (cursor == nil || !cursor.Initialized || cursor.ShopStockVer != w.Match.ShopStockVer) {
		stockArr := make([]int, len(w.gd.Shops.Items))
		for i := range stockArr {
			stockArr[i] = w.shopStockLeftLocked(i)
		}
		snap.ShopStockIncluded = true
		snap.ShopStock = stockArr
		if cursor != nil {
			cursor.ShopStockVer = w.Match.ShopStockVer
		}
	}
	if cursor != nil {
		cursor.Initialized = true
	}

	if viewer.Player != nil && len(viewer.Player.PendingSpeeches) > 0 {
		snap.Speeches = append([]protocol.SpeechEvent(nil), viewer.Player.PendingSpeeches...)
		viewer.Player.PendingSpeeches = nil
	}

	evLogs := append([]protocol.LogEventPayload(nil), w.logs[viewerID]...)
	w.logs[viewerID] = nil

	return snap, evLogs, true
}
