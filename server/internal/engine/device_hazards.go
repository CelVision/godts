package engine

import "fmt"

const MapEventIntervalSec = 24.0

// stepZoneDevicesAndEventsLocked drives active trap_hazard/defense_node triggers and periodic map events[].
// Strictly iterates only z.Actors and z.Devices (zero full-world w.actors scan).
func (w *SimWorld) stepZoneDevicesAndEventsLocked(z *MapZone) {
	if z == nil || len(z.Actors) == 0 {
		return
	}

	// 1) Active trap_hazard & defense_node checks (keep m00 entry/shop hub turrets dormant for spawn safety)
	for _, dev := range z.Devices {
		if dev == nil || (dev.DeviceKind != "trap_hazard" && dev.DeviceKind != "defense_node") {
			continue
		}
		if dev.DeviceKind == "defense_node" && z.Meta.ID == 0 {
			continue
		}
		if !JudgeDeviceCooldownReady(w.SimTimeSec, dev.NextReadySec) {
			continue
		}
		spec := JudgeHazardDeviceEffect(dev.DeviceID, dev.DeviceKind)
		if !spec.Active {
			continue
		}
		cx, cy := deviceCenter(dev)
		r2 := spec.TriggerRadiusM * spec.TriggerRadiusM
		for _, a := range z.Actors {
			if a == nil || !a.Alive || a.IsBot || a.PhaseLeft > 0 || isTeleportInvuln(a) || a.TrapImmuneLeft > 0 {
				continue
			}
			if TorusDistSq(a.X, a.Y, cx, cy, MapSize) > r2 {
				continue
			}
			if dev.DeviceKind == "defense_node" && segmentBlockedByVisionWall(z, cx, cy, a.X, a.Y) {
				continue
			}
			w.applyHazardEffectLocked(z, a, dev, spec)
			break
		}
	}

	// 2) Periodic map environmental events[] (runs only when a live human player occupies this zone)
	if w.gd == nil || !w.gd.MapTemplatesLoaded {
		return
	}
	tmpl := w.gd.MapTemplatesByID[z.Meta.TemplateID]
	if tmpl == nil || len(tmpl.Events) == 0 {
		return
	}
	if z.LastEventSec <= 0 {
		// Fair entry grace period so ambient map events never ambush players on tick 1.
		z.LastEventSec = w.SimTimeSec
		return
	}
	if w.SimTimeSec-z.LastEventSec < MapEventIntervalSec {
		return
	}
	var players []*Actor
	for _, a := range z.Actors {
		if a != nil && a.Alive && !a.IsBot && a.PhaseLeft <= 0 && !isTeleportInvuln(a) {
			players = append(players, a)
		}
	}
	if len(players) == 0 {
		return
	}
	z.LastEventSec = w.SimTimeSec
	evID := tmpl.Events[w.rng.Intn(len(tmpl.Events))]
	eff := JudgeMapEventEffect(evID)
	if !eff.Valid {
		return
	}
	target := players[w.rng.Intn(len(players))]
	w.applyMapEventEffectLocked(z, target, eff)
}

func (w *SimWorld) applyHazardEffectLocked(z *MapZone, a *Actor, dev *DeviceRuntime, spec HazardEffectSpec) {
	dev.NextReadySec = w.SimTimeSec + spec.CooldownS
	dev.State = "triggered"
	if spec.Damage > 0 {
		dmg := spec.Damage
		if a.HP-dmg < 1 {
			dmg = maxInt(0, a.HP-1)
		}
		a.HP -= dmg
		a.LastDamagedAgo = 0
		z.Floats = append(z.Floats, CombatFloat{
			ID: w.allocID(), X: a.X, Y: WrapCoord(a.Y-0.4, MapSize),
			Text: fmt.Sprintf("-%d", dmg), Color: "elem", TTL: 0.9,
		})
	}
	if spec.SlowSec > a.SlowLeft {
		a.SlowLeft = spec.SlowSec
	}
	if spec.StunSec > a.StunLeft {
		a.StunLeft = spec.StunSec
	}
	col := "#ef4444"
	if dev.DeviceKind == "defense_node" {
		col = "#38bdf8"
	}
	z.Slashes = append(z.Slashes, SlashFX{
		ID: w.allocID(), Kind: "explosion", Color: col,
		X: dev.X + dev.W*0.5, Y: dev.Y + dev.H*0.5,
		RadiusM: spec.TriggerRadiusM, ArcDeg: 360, TTL: 0.35,
	})
	w.pushLog(a.ID, "combat", fmt.Sprintf("触发「%s」！受到 %d 伤害。", spec.Label, spec.Damage))
}

func (w *SimWorld) applyMapEventEffectLocked(z *MapZone, a *Actor, eff MapEventEffectSpec) {
	if eff.Damage > 0 {
		dmg := eff.Damage
		if a.HP-dmg < 1 {
			dmg = maxInt(0, a.HP-1)
		}
		a.HP -= dmg
		a.LastDamagedAgo = 0
		z.Floats = append(z.Floats, CombatFloat{
			ID: w.allocID(), X: a.X, Y: WrapCoord(a.Y-0.4, MapSize),
			Text: fmt.Sprintf("-%d", dmg), Color: "elem", TTL: 0.9,
		})
	}
	if eff.SPDelta != 0 {
		a.SP = clampInt(a.SP+eff.SPDelta, 0, a.MaxSP)
	}
	if eff.MoneyDelta != 0 {
		a.Money = maxInt(0, a.Money+eff.MoneyDelta)
	}
	if eff.SlowSec > a.SlowLeft {
		a.SlowLeft = eff.SlowSec
	}
	if eff.StunSec > a.StunLeft {
		a.StunLeft = eff.StunSec
	}
	w.pushLog(a.ID, "system", eff.LogText)
}
