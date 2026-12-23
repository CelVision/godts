package engine

import (
	"testing"

	"dts2d/internal/config"
)

func TestDoorsAndBreachButtonInteractionAndSnapshot(t *testing.T) {
	gd, err := config.LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	w := NewSimWorldWithMode(gd, 20261223, "demo")
	pid := w.AddPlayerWithUser(991, "door_tester", "m", 1)

	w.mu.Lock()
	a := w.actors[pid]
	a.MapID = 0
	a.X, a.Y = 43.0, 45.0
	z := w.zones[0]
	z.Obstacles = nil
	z.Doors = nil
	z.Devices = nil
	z.Chests = nil
	w.spawnTemplateDevicesLocked(z, &config.MapTemplate{
		TemplateID: "test_doors",
		Devices: []config.DeviceAnchor{
			{ID: "d_nw", DeviceKind: "prop_m32_scp_blast_door", X: 44.0, Y: 43.0, W: 0.9, H: 3.4},
			{ID: "d_ne", DeviceKind: "prop_m32_scp_blast_door", X: 54.0, Y: 43.0, W: 0.9, H: 3.4},
			{ID: "d_glass", DeviceKind: "prop_m19_auto_glass_door", X: 44.0, Y: 53.0, W: 0.6, H: 3.2},
			{ID: "d_iron", DeviceKind: "landmark_m06_wrought_iron_gate", X: 54.0, Y: 53.0, W: 0.9, H: 4.5},
			{ID: "btn_breach", DeviceKind: "landmark_m32_breach_master_button", X: 49.0, Y: 43.5, W: 3.4, H: 1.5},
		},
	})
	w.mu.Unlock()

	// Snapshot sees closed d_nw (self-ignored LOS) + d_glass (2 visible); d_ne & d_iron are occluded behind closed d_nw!
	snap1, _, _ := w.BuildSnapshotFor(1, pid)
	if snap1.NearDoorID != "d_nw" {
		t.Fatalf("expected nearDoorId=d_nw, got %q", snap1.NearDoorID)
	}
	if len(snap1.Doors) != 2 {
		t.Fatalf("expected 2 visible doors while closed d_nw blocks east sightline, got %d", len(snap1.Doors))
	}

	// Pressing [F] (Interact) toggles d_nw open -> east sightline opens and all 4 doors become visible!
	w.Interact(pid)
	snap2, _, _ := w.BuildSnapshotFor(2, pid)
	if len(snap2.Doors) != 4 {
		t.Fatalf("expected 4 visible doors after opening d_nw, got %d", len(snap2.Doors))
	}
	w.mu.Lock()
	if !z.Doors[0].Open {
		w.mu.Unlock()
		t.Fatalf("expected [F] Interact to open d_nw")
	}
	// Move beside breach button and trigger it via UseDevice.
	a.X, a.Y = 50.7, 46.2
	w.mu.Unlock()

	w.UseDevice(pid, "btn_breach")
	w.mu.Lock()
	defer w.mu.Unlock()
	if !z.Doors[0].Open || !z.Doors[1].Open {
		t.Fatalf("expected m32 breach button to open all m32_containment blast doors")
	}
	if z.Doors[2].Open || z.Doors[3].Open {
		t.Fatalf("expected breach button NOT to open unrelated glass/iron doors")
	}
	if z.Devices[0].State != "triggered" {
		t.Fatalf("expected breach button state=triggered, got %q", z.Devices[0].State)
	}
}
