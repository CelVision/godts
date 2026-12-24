package engine

import (
	"testing"

	"dts2d/internal/config"
)

func TestJudgeHazardsAndMapEventsPure(t *testing.T) {
	if got := JudgeHazardDeviceEffect("prop_m09_pitfall_rune_tile", "trap_hazard"); !got.Active || got.Damage <= 0 || got.StunSec <= 0 {
		t.Fatalf("unexpected pitfall spec: %+v", got)
	}
	if got := JudgeHazardDeviceEffect("prop_m00_turret_pad", "defense_node"); !got.Active || got.TriggerRadiusM < 3 {
		t.Fatalf("unexpected turret spec: %+v", got)
	}
	for _, ev := range []string{"slip_pool", "angel_barrage", "mask_stranger", "crash_girl", "youkai", "pikachu", "crows", "hammer"} {
		eff := JudgeMapEventEffect(ev)
		if !eff.Valid || eff.LogText == "" {
			t.Fatalf("event %q expected valid spec with log text, got %+v", ev, eff)
		}
	}
	if eff := JudgeMapEventEffect("unknown_event"); eff.Valid {
		t.Fatalf("expected unknown_event invalid")
	}
}

func TestArrivalHazardRange(t *testing.T) {
	devices := []*DeviceRuntime{
		{DeviceKind: "defense_node", X: 54.6, Y: 30.8, W: 2.4, H: 2.4},
		{DeviceKind: "trap_hazard", X: 0, Y: 40, W: 1, H: 1},
	}
	for _, tc := range []struct {
		mapID int
		x, y  float64
		want  bool
	}{
		{21, 54.42, 36.13, true},
		{21, 55.8, 36.5, true},
		{21, 55.8, 36.51, false},
		{0, 55.8, 32, false},
		{0, 89.5, 40.5, true},
	} {
		if got := JudgeArrivalInHazard(tc.mapID, devices, tc.x, tc.y); got != tc.want {
			t.Errorf("map %d (%g,%g) hazard=%t", tc.mapID, tc.x, tc.y, got)
		}
	}
}

func TestHazardDevicesAndMapEventsLive(t *testing.T) {
	gd, err := config.LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	w := NewSimWorldWithMode(gd, 20261223, "demo")
	pid := w.AddPlayerWithUser(995, "haz_tester", "m", 1)

	w.mu.Lock()
	a := w.actors[pid]
	// Use a combat zone (map 1) because m00 keeps defense turrets dormant for spawn safety.
	var z *MapZone
	for _, mid := range w.zoneOrder {
		if mid != 0 && w.zones[mid] != nil {
			z = w.zones[mid]
			break
		}
	}
	a.MapID = z.Meta.ID
	a.X, a.Y = 45.0, 45.0
	a.MaxHP, a.HP = 300, 300
	a.TrapImmuneLeft = 0
	z.Obstacles = nil
	z.Chests = nil
	z.Doors = nil
	z.Devices = nil
	z.LastEventSec = 0
	z.Actors = []*Actor{a}
	w.spawnTemplateDevicesLocked(z, &config.MapTemplate{
		TemplateID: "test_hazards",
		Devices: []config.DeviceAnchor{
			{ID: "pit", DeviceKind: "prop_m09_pitfall_rune_tile", X: 44.0, Y: 44.0, W: 2.0, H: 2.0},
			{ID: "turret", DeviceKind: "prop_m00_turret_pad", X: 47.0, Y: 44.0, W: 2.0, H: 2.0},
		},
	})
	w.stepZoneDevicesAndEventsLocked(z)
	if a.HP >= 300 || a.StunLeft <= 0 || z.Devices[0].State != "triggered" || z.Devices[1].State != "triggered" {
		w.mu.Unlock()
		t.Fatalf("expected pitfall + turret to trigger on player, got hp=%d stun=%.2f states=(%s,%s)",
			a.HP, a.StunLeft, z.Devices[0].State, z.Devices[1].State)
	}
	hpAfter := a.HP
	// Immediate second tick must respect cooldown and deal zero extra damage.
	w.stepZoneDevicesAndEventsLocked(z)
	if a.HP != hpAfter {
		w.mu.Unlock()
		t.Fatalf("expected hazard cooldown to block immediate re-trigger (%d -> %d)", hpAfter, a.HP)
	}
	w.mu.Unlock()
}
