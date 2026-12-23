package engine

import (
	"errors"
	"fmt"
	"math"

	"dts2d/internal/config"
)

const DefaultDoorInteractRadiusM = 2.6

func isSwitchableDoorKind(kind string) bool {
	return kind == "door_blast" || kind == "door_iron" || kind == "door_glass"
}

func doorDisplayLabel(dr *DoorRuntime) string {
	if dr == nil {
		return "门"
	}
	if dr.Label != "" {
		return dr.Label
	}
	switch dr.DeviceKind {
	case "door_iron":
		return "铁门"
	case "door_glass":
		return "玻璃门"
	default:
		return "防爆门"
	}
}

func doorCenter(dr *DoorRuntime) (float64, float64) {
	return dr.X + dr.W*0.5, dr.Y + dr.H*0.5
}

func doorInteractRadiusSq(dr *DoorRuntime) float64 {
	r := dr.InteractRadiusM
	if r <= 0 {
		r = DefaultDoorInteractRadiusM
	}
	return r * r
}

func deviceCenter(dev *DeviceRuntime) (float64, float64) {
	return dev.X + dev.W*0.5, dev.Y + dev.H*0.5
}

func deviceInteractRadiusSq(dev *DeviceRuntime) float64 {
	r := dev.InteractRadiusM
	if r <= 0 {
		r = DefaultDoorInteractRadiusM
	}
	return r * r
}

func doorBlockedByVisionWall(z *MapZone, x1, y1 float64, dr *DoorRuntime) bool {
	if dr == nil {
		return true
	}
	cx, cy := doorCenter(dr)
	return segmentBlockedByVisionWallExcept(z, x1, y1, cx, cy, "door_"+dr.ID)
}

func (w *SimWorld) spawnTemplateDevicesLocked(z *MapZone, tmpl *config.MapTemplate) {
	if z == nil || tmpl == nil || len(tmpl.Devices) == 0 {
		return
	}
	for _, anc := range tmpl.Devices {
		def := (*config.DeviceDef)(nil)
		if w.gd != nil && w.gd.DevicesByID != nil {
			def = w.gd.DevicesByID[anc.DeviceKind]
			if def == nil && anc.PrefabID != "" {
				for _, cand := range w.gd.DevicesByID {
					if cand.PrefabID == anc.PrefabID {
						def = cand
						break
					}
				}
			}
		}
		dkind := anc.DeviceKind
		label := ""
		verb := "使用"
		groupTag := ""
		prefabID := anc.PrefabID
		defState := "idle"
		rad := anc.InteractRadiusM
		if def != nil {
			dkind = def.DeviceKind
			label = def.Label
			if def.Verb != "" {
				verb = def.Verb
			}
			groupTag = def.GroupTag
			if prefabID == "" {
				prefabID = def.PrefabID
			}
			if def.DefaultState != "" {
				defState = def.DefaultState
			}
			if rad <= 0 {
				rad = def.InteractRadiusM
			}
		}
		if rad <= 0 {
			rad = DefaultDoorInteractRadiusM
		}
		if isSwitchableDoorKind(dkind) {
			dr := &DoorRuntime{
				ID: anc.ID,
				DeviceID: func() string {
					if def != nil {
						return def.DeviceID
					}
					return ""
				}(),
				PrefabID:        prefabID,
				DeviceKind:      dkind,
				Label:           label,
				GroupTag:        groupTag,
				X:               anc.X,
				Y:               anc.Y,
				W:               anc.W,
				H:               anc.H,
				InteractRadiusM: rad,
				Open:            defState == "open",
				Locked:          anc.UnlockKey != "",
				UnlockKey:       anc.UnlockKey,
			}
			z.Doors = append(z.Doors, dr)
			continue
		}
		z.Devices = append(z.Devices, &DeviceRuntime{
			ID: anc.ID,
			DeviceID: func() string {
				if def != nil {
					return def.DeviceID
				}
				return ""
			}(),
			PrefabID:        prefabID,
			DeviceKind:      dkind,
			Label:           label,
			Verb:            verb,
			GroupTag:        groupTag,
			State:           defState,
			X:               anc.X,
			Y:               anc.Y,
			W:               anc.W,
			H:               anc.H,
			InteractRadiusM: rad,
			CooldownS:       anc.CooldownS,
			UnlockKey:       anc.UnlockKey,
		})
	}
	z.RebuildStaticCaches()
}

// ToggleDoorLocked toggles a single switchable door (blast, iron, or glass) and immediately rebuilds static caches.
func ToggleDoorLocked(z *MapZone, doorID string, actor *Actor) (bool, error) {
	if z == nil {
		return false, errors.New("zone is nil")
	}
	for _, dr := range z.Doors {
		if dr == nil || dr.ID != doorID {
			continue
		}
		if !dr.Open && dr.Locked && dr.UnlockKey != "" && !actorHasUnlockKey(actor, dr.UnlockKey) {
			return false, errors.New("missing unlock key")
		}
		dr.Open = !dr.Open
		if dr.Open {
			dr.Locked = false
		}
		z.RebuildStaticCaches()
		return dr.Open, nil
	}
	return false, errors.New("door not found")
}

// SetDoorGroupOpenLocked opens or closes all doors matching groupTag (e.g. m32_containment red breach button).
func SetDoorGroupOpenLocked(z *MapZone, groupTag string, open bool) int {
	if z == nil || groupTag == "" {
		return 0
	}
	changed := 0
	for _, dr := range z.Doors {
		if dr == nil || dr.GroupTag != groupTag || dr.Open == open {
			continue
		}
		dr.Open = open
		if open {
			dr.Locked = false
		}
		changed++
	}
	if changed > 0 {
		z.RebuildStaticCaches()
	}
	return changed
}

// ToggleDoor handles a client toggle_door WS command with range, key, and LOS checks.
func (w *SimWorld) ToggleDoor(id uint64, doorID string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	z := w.zones[a.MapID]
	if z == nil {
		return
	}
	var target *DoorRuntime
	for _, dr := range z.Doors {
		if dr != nil && dr.ID == doorID {
			target = dr
			break
		}
	}
	if target == nil {
		return
	}
	cx, cy := doorCenter(target)
	if TorusDistSq(a.X, a.Y, cx, cy, MapSize) > doorInteractRadiusSq(target) || doorBlockedByVisionWall(z, a.X, a.Y, target) {
		w.pushLog(id, "system", fmt.Sprintf("距离「%s」过远或视线受阻。", doorDisplayLabel(target)))
		return
	}
	open, err := ToggleDoorLocked(z, target.ID, a)
	if err != nil {
		w.pushLog(id, "system", fmt.Sprintf("无法开启「%s」：需要「%s」。", doorDisplayLabel(target), target.UnlockKey))
		return
	}
	if open {
		w.pushLog(id, "system", fmt.Sprintf("已开启「%s」。", doorDisplayLabel(target)))
	} else {
		w.pushLog(id, "system", fmt.Sprintf("已关闭「%s」。", doorDisplayLabel(target)))
	}
}

// UseDevice handles a client use_device WS command (e.g. m32 breach master button unlocking all containment doors).
func (w *SimWorld) UseDevice(id uint64, deviceID string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	z := w.zones[a.MapID]
	if z == nil {
		return
	}
	var dev *DeviceRuntime
	for _, d := range z.Devices {
		if d != nil && d.ID == deviceID {
			dev = d
			break
		}
	}
	if dev == nil {
		return
	}
	cx, cy := deviceCenter(dev)
	if TorusDistSq(a.X, a.Y, cx, cy, MapSize) > deviceInteractRadiusSq(dev) || segmentBlockedByVisionWall(z, a.X, a.Y, cx, cy) {
		w.pushLog(id, "system", fmt.Sprintf("距离「%s」过远或视线受阻。", dev.Label))
		return
	}
	w.activateDeviceLocked(a, z, dev)
}

func (w *SimWorld) activateDeviceLocked(a *Actor, z *MapZone, dev *DeviceRuntime) {
	if dev.UnlockKey != "" && !actorHasUnlockKey(a, dev.UnlockKey) {
		w.pushLog(a.ID, "system", fmt.Sprintf("无法操作「%s」：需要「%s」。", dev.Label, dev.UnlockKey))
		return
	}
	if dev.DeviceKind == "landmark_button" && dev.GroupTag != "" {
		opened := SetDoorGroupOpenLocked(z, dev.GroupTag, true)
		dev.State = "triggered"
		if opened > 0 {
			w.pushLog(a.ID, "system", fmt.Sprintf("警报！「%s」已触发，联动开启了 %d 扇收容门禁！", dev.Label, opened))
		} else {
			w.pushLog(a.ID, "system", fmt.Sprintf("「%s」关联门禁已处于全开状态。", dev.Label))
		}
		return
	}
	w.executeDeviceScriptLocked(a, z, dev)
}

// tryInteractDoorOrDeviceLocked prioritizes the closest nearby switchable door or interactive device for [F].
func (w *SimWorld) tryInteractDoorOrDeviceLocked(a *Actor, z *MapZone) bool {
	bestD2 := math.MaxFloat64
	var bestDoor *DoorRuntime
	var bestDev *DeviceRuntime
	for _, dr := range z.Doors {
		if dr == nil {
			continue
		}
		cx, cy := doorCenter(dr)
		d2 := TorusDistSq(a.X, a.Y, cx, cy, MapSize)
		if d2 <= doorInteractRadiusSq(dr) && d2 < bestD2 && !doorBlockedByVisionWall(z, a.X, a.Y, dr) {
			bestD2 = d2
			bestDoor = dr
			bestDev = nil
		}
	}
	for _, dev := range z.Devices {
		if dev == nil || dev.DeviceKind == "trap_hazard" || dev.DeviceKind == "defense_node" {
			continue
		}
		cx, cy := deviceCenter(dev)
		d2 := TorusDistSq(a.X, a.Y, cx, cy, MapSize)
		if d2 <= deviceInteractRadiusSq(dev) && d2 < bestD2 && !segmentBlockedByVisionWall(z, a.X, a.Y, cx, cy) {
			bestD2 = d2
			bestDev = dev
			bestDoor = nil
		}
	}
	if bestDoor != nil {
		open, err := ToggleDoorLocked(z, bestDoor.ID, a)
		if err != nil {
			w.pushLog(a.ID, "system", fmt.Sprintf("无法开启「%s」：需要「%s」。", doorDisplayLabel(bestDoor), bestDoor.UnlockKey))
		} else if open {
			w.pushLog(a.ID, "system", fmt.Sprintf("已开启「%s」。", doorDisplayLabel(bestDoor)))
		} else {
			w.pushLog(a.ID, "system", fmt.Sprintf("已关闭「%s」。", doorDisplayLabel(bestDoor)))
		}
		return true
	}
	if bestDev != nil {
		w.activateDeviceLocked(a, z, bestDev)
		return true
	}
	return false
}
