package config

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func sampleAtoms() map[string]*AtomDef {
	return map[string]*AtomDef{
		"tile.test.wood": {
			AtomID:   "tile.test.wood",
			Name:     "木地板",
			Category: "tile",
			WorldW:   2.4,
			WorldH:   2.4,
			Visual:   AtomVisualSpec{Asset: "/assets/tiles/floor.png", Layer: "L0", PxPerM: 32},
			Physics:  AtomPhysicsSpec{Shape: "none"},
		},
		"wall.test.straight_24": {
			AtomID:   "wall.test.straight_24",
			Name:     "直墙",
			Category: "wall",
			WorldW:   2.4,
			WorldH:   0.8,
			Visual:   AtomVisualSpec{Asset: "/assets/walls/wall.png", Layer: "L2", PxPerM: 64},
			Physics:  AtomPhysicsSpec{Shape: "rect", HeightClass: "high", BlocksMove: true, BlocksBullets: true, BlocksBlast: true, W: 2.4, H: 0.8},
			Lighting: AtomLightingSpec{BlocksVision: true, CastsShadow: true, Opacity: 1.0},
		},
		"wall.test.corner": {
			AtomID:   "wall.test.corner",
			Name:     "转角",
			Category: "wall",
			WorldW:   0.8,
			WorldH:   0.8,
			Visual:   AtomVisualSpec{Asset: "/assets/walls/corner.png", Layer: "L2", PxPerM: 64},
			Physics:  AtomPhysicsSpec{Shape: "rect", HeightClass: "high", BlocksMove: true, BlocksBullets: true, BlocksBlast: true, W: 0.8, H: 0.8},
			Lighting: AtomLightingSpec{BlocksVision: true, CastsShadow: true, Opacity: 1.0},
		},
		"device.test.door_24": {
			AtomID:   "device.test.door_24",
			Name:     "木门",
			Category: "door",
			WorldW:   2.4,
			WorldH:   0.8,
			Visual:   AtomVisualSpec{Asset: "/assets/devices/door_closed.png", OpenAsset: "/assets/devices/door_open.png", Layer: "L2", PxPerM: 64},
			Physics:  AtomPhysicsSpec{Shape: "rect", HeightClass: "high", BlocksMove: true, BlocksBullets: true, BlocksBlast: true, W: 2.4, H: 0.8},
			Lighting: AtomLightingSpec{BlocksVision: true, CastsShadow: true, Opacity: 1.0},
		},
		"device.test.door_narrow": {
			AtomID:   "device.test.door_narrow",
			Name:     "窄门",
			Category: "door",
			WorldW:   1.6,
			WorldH:   0.8,
			Visual:   AtomVisualSpec{Asset: "/assets/devices/door_narrow.png", Layer: "L2", PxPerM: 64},
			Physics:  AtomPhysicsSpec{Shape: "rect", HeightClass: "high", BlocksMove: true, W: 1.6, H: 0.8},
		},
		"container.test.box": {
			AtomID:   "container.test.box",
			Name:     "箱子",
			Category: "container",
			WorldW:   1.2,
			WorldH:   1.0,
			Visual:   AtomVisualSpec{Asset: "/assets/containers/box.png", Layer: "L2", PxPerM: 64},
			Physics:  AtomPhysicsSpec{Shape: "rect", HeightClass: "low", BlocksMove: true, W: 1.2, H: 1.0},
		},
	}
}

func TestValidateAtomRoomBuildingAndExpand(t *testing.T) {
	atoms := sampleAtoms()
	for _, a := range atoms {
		if err := ValidateAtomDef(a); err != nil {
			t.Fatalf("expected valid atom %s, got: %v", a.AtomID, err)
		}
	}

	room := &RoomDef{
		RoomID:      "room.test.hut_88x64",
		Name:        "测试小屋",
		GridW:       8.8,
		GridH:       6.4,
		FloorTileID: "tile.test.wood",
		Parts: []RoomPartPlacement{
			{ID: "c_nw", AtomID: "wall.test.corner", X: 0.4, Y: 0.4, RotDeg: 0},
			{ID: "w_n1", AtomID: "wall.test.straight_24", X: 2.0, Y: 0.4, RotDeg: 0},
			{ID: "door_s", AtomID: "device.test.door_24", X: 4.4, Y: 6.0, RotDeg: 0},
		},
		ContainerSlots: []RoomContainerSlot{
			{ID: "slot_a", X: 2.2, Y: 2.2, LootRole: "camp_supply", DefaultAtomID: "container.test.box"},
		},
		InteriorZone: &ZoneRegion{
			ID:    "inside",
			Shape: "rect",
			X:     0.8,
			Y:     0.8,
			W:     7.2,
			H:     4.8,
			Tags:  []string{"indoor_shelter"},
		},
	}
	if err := ValidateRoomDef(room, atoms); err != nil {
		t.Fatalf("expected valid room, got: %v", err)
	}

	// Narrow door < 2.20m must fail.
	badDoor := *room
	badDoor.Parts = []RoomPartPlacement{{ID: "d", AtomID: "device.test.door_narrow", X: 4.4, Y: 6.0}}
	if err := ValidateRoomDef(&badDoor, atoms); err == nil {
		t.Fatalf("expected error for door narrower than %.2fm", PrefabMinDoorClearWidthM)
	}

	// Container inside wall must fail.
	badSlot := *room
	badSlot.ContainerSlots = []RoomContainerSlot{{ID: "s_bad", X: 2.0, Y: 0.5, LootRole: "x"}}
	if err := ValidateRoomDef(&badSlot, atoms); err == nil {
		t.Fatalf("expected error for container overlapping wall")
	}

	// Building with 0 rooms must fail.
	emptyBld := &BuildingDef{BuildingID: "bld.test.empty", Name: "空楼", WorldW: 8.8, WorldH: 6.4}
	if err := ValidateBuildingDef(emptyBld, map[string]*RoomDef{room.RoomID: room}, atoms); err == nil {
		t.Fatalf("expected error for building with 0 rooms")
	}

	// Non-90 degree rotation must fail.
	badRotBld := &BuildingDef{
		BuildingID: "bld.test.rot",
		Name:       "斜楼",
		WorldW:     10,
		WorldH:     10,
		Rooms:      []BuildingRoomPlacement{{ID: "r1", RoomID: room.RoomID, X: 0, Y: 0, RotDeg: 45}},
	}
	if err := ValidateBuildingDef(badRotBld, map[string]*RoomDef{room.RoomID: room}, atoms); err == nil {
		t.Fatalf("expected error for non-90 deg room rotation")
	}

	// Skin enabled without IoU gate must fail.
	badSkinBld := &BuildingDef{
		BuildingID:   "bld.test.skin",
		Name:         "皮楼",
		WorldW:       8.8,
		WorldH:       6.4,
		Rooms:        []BuildingRoomPlacement{{ID: "r1", RoomID: room.RoomID, X: 0, Y: 0, RotDeg: 0}},
		BuildingSkin: BuildingSkinSpec{Enabled: true, Asset: "/assets/building_skins/x.png", IoUScore: 0.65},
	}
	if err := ValidateBuildingDef(badSkinBld, map[string]*RoomDef{room.RoomID: room}, atoms); err == nil {
		t.Fatalf("expected error for buildingSkin IoU < 0.80")
	}

	bld := &BuildingDef{
		BuildingID: "bld.test.hut",
		Name:       "测试木屋",
		WorldW:     8.8,
		WorldH:     6.4,
		Rooms:      []BuildingRoomPlacement{{ID: "main", RoomID: room.RoomID, X: 0, Y: 0, RotDeg: 0}},
	}
	rooms := map[string]*RoomDef{room.RoomID: room}
	if err := ValidateBuildingDef(bld, rooms, atoms); err != nil {
		t.Fatalf("expected valid building, got: %v", err)
	}

	cat := &PrefabCatalog{Atoms: atoms, Rooms: rooms, Buildings: map[string]*BuildingDef{bld.BuildingID: bld}}
	exp0, err := ExpandBuilding(cat, "hut_01", bld.BuildingID, 10, 20, 0)
	if err != nil {
		t.Fatalf("ExpandBuilding 0 deg: %v", err)
	}
	if len(exp0.Obstacles) != 2 || exp0.Obstacles[0].ID != "hut_01/main/c_nw" {
		t.Fatalf("expected 2 static obstacles (door excluded), got: %+v", exp0.Obstacles)
	}
	if len(exp0.Doors) != 1 || math.Abs(exp0.Doors[0].W-2.4) > 0.01 {
		t.Fatalf("unexpected expanded doors: %+v", exp0.Doors)
	}
	if len(exp0.ContainerSlots) != 1 || exp0.ContainerSlots[0].ID != "hut_01/main/slot_a" {
		t.Fatalf("unexpected expanded container slots: %+v", exp0.ContainerSlots)
	}

	// 45-degree diagonal wall OBB check: valid near-diagonal slot passes, inside-wall slot fails.
	diagAtoms := sampleAtoms()
	diagAtoms["wall.test.diag"] = &AtomDef{
		AtomID:   "wall.test.diag",
		Name:     "斜墙",
		Category: "wall",
		WorldW:   4.8,
		WorldH:   0.8,
		Visual:   AtomVisualSpec{Asset: "/assets/walls/wall.png", Layer: "L2", PxPerM: 64},
		Physics:  AtomPhysicsSpec{Shape: "rect", HeightClass: "high", BlocksMove: true, W: 4.8, H: 0.8},
	}
	diagRoomOK := &RoomDef{
		RoomID: "room.test.diag_ok",
		Name:   "斜墙室",
		GridW:  10,
		GridH:  10,
		Parts:  []RoomPartPlacement{{ID: "d1", AtomID: "wall.test.diag", X: 5.0, Y: 5.0, RotDeg: 45}},
		// (3.6, 6.4) is inside the old axis-aligned bbox [3.0..7.0]x[3.0..7.0] but well off the 45-deg wall band!
		ContainerSlots: []RoomContainerSlot{{ID: "ok_slot", X: 3.6, Y: 6.4, LootRole: "supply"}},
	}
	if err := ValidateRoomDef(diagRoomOK, diagAtoms); err != nil {
		t.Fatalf("expected OBB to allow container near 45-deg wall, got: %v", err)
	}
	diagRoomBad := *diagRoomOK
	diagRoomBad.ContainerSlots = []RoomContainerSlot{{ID: "bad_slot", X: 5.8, Y: 5.8, LootRole: "supply"}}
	if err := ValidateRoomDef(&diagRoomBad, diagAtoms); err == nil {
		t.Fatalf("expected OBB to reject container inside 45-deg wall band")
	}

	// Verify 90-degree building rotation transforms door dimensions and interior zone to polygon.
	exp90, err := ExpandBuilding(cat, "hut_02", bld.BuildingID, 10, 20, 90)
	if err != nil {
		t.Fatalf("ExpandBuilding 90 deg: %v", err)
	}
	if len(exp90.Doors) != 1 || math.Abs(exp90.Doors[0].W-0.8) > 0.01 || math.Abs(exp90.Doors[0].H-2.4) > 0.01 {
		t.Fatalf("expected rotated door 0.8x2.4, got %+v", exp90.Doors[0])
	}
	if len(exp90.InteriorZones) != 1 || exp90.InteriorZones[0].Shape != "polygon" {
		t.Fatalf("expected rotated interiorZone polygon, got %+v", exp90.InteriorZones)
	}
}

func TestRealPrefabsDirectoryAndAssetsExist(t *testing.T) {
	dataDir := filepath.Join("..", "..", "data")
	root := filepath.Join(dataDir, "prefabs")
	if _, err := os.Stat(root); os.IsNotExist(err) {
		t.Skip("server/data/prefabs not created yet")
	}
	gd := &GameData{}
	if err := loadPrefabs(dataDir, gd); err != nil {
		t.Fatalf("loadPrefabs real data: %v", err)
	}
	if gd.Prefabs == nil || len(gd.Prefabs.Buildings) == 0 {
		t.Fatalf("expected real buildings under server/data/prefabs/buildings")
	}
	publicRoot := filepath.Join("..", "..", "..", "client", "public")
	checkAsset := func(rel string) {
		if rel == "" {
			return
		}
		p := filepath.Join(publicRoot, filepath.FromSlash(rel))
		if _, err := os.Stat(p); err != nil {
			t.Errorf("missing prefab asset on disk: %s (%v)", p, err)
		}
	}
	for _, a := range gd.Prefabs.Atoms {
		checkAsset(a.Visual.Asset)
		checkAsset(a.Visual.OpenAsset)
		checkAsset(a.Visual.ActiveAsset)
	}
	for _, b := range gd.Prefabs.Buildings {
		if b.BuildingSkin.Enabled {
			checkAsset(b.BuildingSkin.Asset)
		}
		if _, err := ExpandBuilding(gd.Prefabs, "verify", b.BuildingID, 10, 10, 0); err != nil {
			t.Errorf("ExpandBuilding(%s) failed: %v", b.BuildingID, err)
		}
	}
}
