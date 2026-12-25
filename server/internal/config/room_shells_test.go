package config

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestValidateAndExpandRoomShell(t *testing.T) {
	sh := RoomShellDef{
		ShellID:    "m21_test_wing",
		Name:       "测试翼楼",
		PxPerMeter: 32,
		WorldW:     10,
		WorldH:     8,
		Visual:     VisualSpec{Asset: "/assets/props/wall_m21_test.png", Layer: "L2"},
		Colliders: []ShellColliderDef{
			{ID: "n", Shape: "rect", X: 0, Y: 0, W: 10, H: 1, HeightClass: "high", BlocksMove: true, BlocksBullets: true, BlocksBlast: true, BlocksVision: true, CastsShadow: true},
		},
		DoorSlots: []ShellDoorSlot{
			{ID: "s_door", X: 3.5, Y: 7, W: 3, H: 1, DefaultDevice: "door_iron"},
		},
		ContainerSlots: []ShellContainerSlot{
			{ID: "locker_a", X: 2, Y: 2, AllowedTags: []string{"military"}},
		},
		InteriorZone: &ZoneRegion{
			ID:    "inside",
			Shape: "rect",
			X:     1,
			Y:     1,
			W:     8,
			H:     6,
			Tags:  []string{"indoor_shelter", "full_lit_interior"},
		},
	}

	if err := ValidateRoomShell(&sh); err != nil {
		t.Fatalf("expected valid room shell, got: %v", err)
	}

	// Unrotated placement translates directly.
	exp0 := ExpandRoomFrame(sh, RoomFramePlacement{ID: "rf1", ShellID: sh.ShellID, X: 20, Y: 30, RotDeg: 0})
	if len(exp0.Colliders) != 1 || exp0.Colliders[0].X != 20 || exp0.Colliders[0].Y != 30 {
		t.Fatalf("unexpected unrotated collider: %+v", exp0.Colliders)
	}
	if exp0.InteriorZone == nil || exp0.InteriorZone.X != 21 || exp0.InteriorZone.Y != 31 {
		t.Fatalf("unexpected unrotated interiorZone: %+v", exp0.InteriorZone)
	}

	// 90° clockwise rotation converts rect collider & interiorZone to polygon and swaps doorSlot w/h.
	exp90 := ExpandRoomFrame(sh, RoomFramePlacement{ID: "rf2", ShellID: sh.ShellID, X: 20, Y: 30, RotDeg: 90})
	if exp90.Colliders[0].Shape != "polygon" || len(exp90.Colliders[0].Points) != 4 {
		t.Fatalf("expected rotated collider to become 4-pt polygon, got %+v", exp90.Colliders[0])
	}
	if math.Abs(exp90.DoorSlots[0].W-1) > 0.01 || math.Abs(exp90.DoorSlots[0].H-3) > 0.01 {
		t.Fatalf("expected rotated doorSlot w=1 h=3, got %+v", exp90.DoorSlots[0])
	}
	if exp90.InteriorZone == nil || exp90.InteriorZone.Shape != "polygon" {
		t.Fatalf("expected rotated interiorZone to become polygon, got %+v", exp90.InteriorZone)
	}

	// Diagonal door leaves keep their four-point collision outline instead of
	// degrading to the rotated AABB.
	exp45 := ExpandRoomFrame(sh, RoomFramePlacement{ID: "rf3", ShellID: sh.ShellID, X: 20, Y: 30, RotDeg: 45})
	if len(exp45.DoorSlots[0].Points) != 4 {
		t.Fatalf("expected diagonal door to retain a 4-point outline, got %+v", exp45.DoorSlots[0])
	}
	if exp45.DoorSlots[0].W < 2.7 || exp45.DoorSlots[0].H < 2.7 {
		t.Fatalf("expected diagonal door bounds to be rotated AABB, got %+v", exp45.DoorSlots[0])
	}

	// Reject unknown semantic tag and invalid shellId.
	bad := sh
	bad.Tags = []string{"bogus_tag"}
	if err := ValidateRoomShell(&bad); err == nil {
		t.Fatalf("expected error for unknown tag")
	}
	badID := sh
	badID.ShellID = "../evil"
	if err := ValidateRoomShell(&badID); err == nil {
		t.Fatalf("expected error for invalid shellId")
	}

	// Round-trip save & load via temp dir.
	tmp := t.TempDir()
	if err := SaveRoomShell(tmp, &sh); err != nil {
		t.Fatalf("SaveRoomShell: %v", err)
	}
	gd := &GameData{RoomShellsByID: make(map[string]*RoomShellDef)}
	if err := loadRoomShells(tmp, gd); err != nil {
		t.Fatalf("loadRoomShells: %v", err)
	}
	if len(gd.RoomShells) != 1 || gd.RoomShellsByID[sh.ShellID] == nil {
		t.Fatalf("expected saved shell to reload cleanly")
	}
	if _, err := os.Stat(filepath.Join(tmp, "room_shells", sh.ShellID+".json")); err != nil {
		t.Fatalf("expected json file on disk: %v", err)
	}
}
