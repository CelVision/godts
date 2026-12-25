package engine

import (
	"math"
	"strings"
	"testing"

	"dts2d/internal/config"
)

func TestSceneContainerContact(t *testing.T) {
	ch := &Chest{X: 1, Y: 20, VisualW: 8, VisualH: 4, Collider: &config.ContainerCollider{Solid: true, W: 6, H: 2}}
	for _, tc := range []struct{ x, y, want float64 }{
		{6, 20, 4}, {86, 20, 4}, {1, 23, 4}, {5, 22, 2}, {89, 20, 0}, {7, 20, 9},
	} {
		if got := chestDistanceSq(tc.x, tc.y, ch); got != tc.want {
			t.Errorf("(%g,%g) distance² = %g, want %g", tc.x, tc.y, got, tc.want)
		}
	}
	ch.VisualW, ch.VisualH = 0, 0
	if chestDistanceSq(6, 20, ch) != 25 {
		t.Fatal("small box lost center-based range")
	}
}

func TestSceneFurnitureLootAtEdge(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 1234, "standard")
	id := w.AddPlayer("furniture", "搜查员", 1)
	a := w.actors[id]
	z := w.zones[a.MapID]
	z.Obstacles, z.Doors, z.Devices = nil, nil, nil
	ch := w.newChestFromPrefabLocked("m12_seaside_bar_rack", "", 45, 45, nil)
	ch.Items = []config.ItemSpec{{Name: "伤药", Kind: "HH", Effect: 120, Stack: 1}}
	ch.InteractScript, ch.SearchSec = "channel_noisy", Dt
	z.Chests = []*Chest{ch}
	z.RebuildStaticCaches()
	a.X, a.Y, a.LastDamagedAgo, a.SP = 45+ch.Collider.W/2+1.5, 45, 10, 100
	if a.X-45 <= ChestOpenRadius {
		t.Fatal("test requires the center out of range")
	}
	s, _, _ := w.BuildSnapshotFor(1, id)
	if s.NearChestID != ch.ID || len(s.Chests) != 1 || s.Chests[0].VisualW != ch.VisualW || s.Chests[0].ColliderW != ch.Collider.W {
		t.Fatalf("missing furniture prompt or geometry %+v", s.Chests)
	}
	if d := s.Chests[0].ReachDistanceM; d == nil || math.Abs(*d-1.5) > 1e-6 {
		t.Fatalf("wrong distance at furniture edge: %v", d)
	}
	w.Interact(id)
	if a.ChannelChestID != ch.ID {
		t.Fatal("search did not start at edge")
	}
	z.Obstacles = []config.RectObstacle{{Kind: "wall", X: a.X - .8, Y: 42, W: .2, H: 6}}
	z.RebuildStaticCaches()
	w.tickContainerChannelLocked(a)
	if a.ChannelChestID != 0 || ch.Opened {
		t.Fatal("continued search through a closed wall")
	}
	z.Obstacles = nil
	z.RebuildStaticCaches()
	w.Interact(id)
	w.tickContainerChannelLocked(a)
	s, _, _ = w.BuildSnapshotFor(2, id)
	if !ch.Opened || len(s.Chests) != 1 || len(s.Chests[0].Items) != 1 {
		t.Fatal("opened items not visible at edge")
	}
	a.X = 45 - ch.Collider.W/2 - 1.5
	w.LootChestItem(id, ch.ID, 0, 0)
	if len(ch.Items) != 0 {
		t.Fatal("cannot take item from opposite end")
	}
}

func TestSceneFurnitureUnlockInPlace(t *testing.T) {
	w := NewSimWorldWithMode(loadInternalTestData(t), 1234, "standard")
	id := w.AddPlayer("locked", "搜查员", 1)
	a := w.actors[id]
	z := w.zones[a.MapID]
	z.Obstacles, z.Doors, z.Devices = nil, nil, nil
	ch := w.newChestFromPrefabLocked("m12_seaside_bar_rack", "", 45, 45, nil)
	ch.Items = []config.ItemSpec{{Name: "伤药", Kind: "HH", Effect: 120, Stack: 1}}
	ch.InteractScript, ch.Locked, ch.UnlockKey = "locked_key", true, "密钥卡"
	z.Chests = []*Chest{ch}
	z.RebuildStaticCaches()
	a.X, a.Y, a.SP = ch.X+ch.Collider.W/2+1.5, ch.Y, 100
	if a.X-ch.X <= ChestOpenRadius {
		t.Fatal("test requires center out of range")
	}
	w.Interact(id)
	s, _, _ := w.BuildSnapshotFor(1, id)
	if s.NearChestID != ch.ID || len(s.Chests) != 1 || !s.Chests[0].Locked || len(s.Chests[0].Items) != 0 {
		t.Fatal("keyless interaction exposed locked items")
	}
	a.Inventory[2] = config.ItemSpec{Name: ch.UnlockKey, Kind: "Y", Effect: 1, Stack: 1}
	w.Interact(id)
	s, _, _ = w.BuildSnapshotFor(2, id)
	if len(s.Chests) != 1 || !s.Chests[0].Opened || s.Chests[0].Locked || len(s.Chests[0].Items) != 1 || s.Chests[0].Items[0].Slot != 0 {
		t.Fatalf("first snapshot after unlock: %+v", s.Chests)
	}
	z.Obstacles = []config.RectObstacle{{Kind: "wall", X: a.X - .8, Y: 42, W: .2, H: 6}}
	z.RebuildStaticCaches()
	s, _, _ = w.BuildSnapshotFor(3, id)
	if len(s.Chests) != 0 || s.NearChestID != 0 {
		t.Fatal("wall did not hide container")
	}
	z.Obstacles = nil
	z.RebuildStaticCaches()
	a.X += 1.2
	s, _, _ = w.BuildSnapshotFor(4, id)
	if len(s.Chests) != 1 || s.Chests[0].ReachDistanceM != nil || len(s.Chests[0].Items) != 0 || s.NearChestID != 0 {
		t.Fatal("out-of-reach container still shows loot")
	}
}

func TestSceneInteractTarget(t *testing.T) {
	w := NewSimWorldWithMode(loadInternalTestData(t), 44, "standard")
	id := w.AddPlayer("interaction", "搜查员", 1)
	a := w.actors[id]
	a.X, a.Y = 45, 45
	z := w.zones[a.MapID]
	open := &Chest{ID: 1, X: 45, Y: 45, Opened: true, Items: []config.ItemSpec{{Name: "伤药", Kind: "HH", Stack: 1}}}
	closed := &Chest{ID: 2, X: 45, Y: 47, InteractScript: "instant_free"}
	z.Obstacles, z.Chests = nil, []*Chest{open, closed}
	door := &DoorRuntime{ID: "door", DeviceKind: "door_blast", X: 46.5, Y: 44.5, W: 1, H: 1}
	dev := &DeviceRuntime{ID: "button", DeviceKind: "landmark_button", X: 42.5, Y: 44.5, W: 1, H: 1}
	z.Doors, z.Devices = []*DoorRuntime{door}, []*DeviceRuntime{dev}
	z.RebuildStaticCaches()
	s, _, _ := w.BuildSnapshotFor(1, id)
	if s.NearDoorID != door.ID || s.NearDeviceID != "" || s.NearChestID != closed.ID || s.Chests[0].ReachDistanceM == nil || *s.Chests[0].ReachDistanceM != 0 {
		t.Fatal("equal distance should favor door, and unopened chest should be selected before loot")
	}
	w.Interact(id)
	if !door.Open || closed.Opened {
		t.Fatal("prompt and F target disagree")
	}
	dev.X++
	s, _, _ = w.BuildSnapshotFor(2, id)
	if s.NearDeviceID != dev.ID || s.NearDoorID != "" {
		t.Fatal("nearer device should be the only door/device prompt")
	}
	z.Doors, z.Devices = nil, nil
	w.Interact(id)
	if !closed.Opened || len(open.Items) != 1 {
		t.Fatal("unopened container should take priority over loot")
	}
}

func TestSceneFurnitureAccessible(t *testing.T) {
	gd := loadInternalTestData(t)
	w := &SimWorld{gd: gd}
	checked := 0
	for _, m := range gd.MapTemplates {
		if m.BranchID != 0 {
			continue
		}
		z := w.buildReadOnlyInspectZoneLocked(m)
		for _, ch := range z.Chests {
			if ch.VisualW == 0 {
				continue
			}
			checked++
			w, h := ch.Collider.W/2, ch.Collider.H/2
			reachable := false
			for _, p := range [][2]float64{{-w - .6, 0}, {w + .6, 0}, {0, -h - .6}, {0, h + .6}} {
				x, y := ch.X+p[0], ch.Y+p[1]
				if firstMoveBlocker(z, x, y, ActorRadius) == nil && !chestBlockedByVisionWall(z, x, y, ch) && chestDistanceSq(x, y, ch) <= ChestOpenRadius*ChestOpenRadius {
					reachable = true
				}
			}
			if !reachable {
				t.Errorf("%s: no reachable side on %s", m.TemplateID, ch.InstanceID)
			}
		}
	}
	if checked < 86 {
		t.Errorf("only %d authored pieces", checked)
	}
}

func TestSceneBushMask(t *testing.T) {
	b := config.RectObstacle{Kind: "bush", X: 88, Y: 2, W: 4, H: 2, BushMask: &config.BushMask{Cols: 4, Rows: 2, Bits: []byte{0b10010110}}}
	for _, tc := range []struct {
		x, y   float64
		inside bool
	}{
		{88.5, 2.5, false}, {89.5, 2.5, true}, {.5, 2.5, true}, {1.5, 2.5, false}, {.5, 3.5, false}, {1.5, 3.5, true}, {2.1, 3.5, false},
	} {
		if bushContains(&b, tc.x, tc.y) != tc.inside {
			t.Errorf("bad cell at %g,%g", tc.x, tc.y)
		}
	}
	z := &MapZone{Bushes: []config.RectObstacle{b}}
	w := &SimWorld{zones: map[int]*MapZone{0: z}}
	target := &Actor{ID: 1, X: 89.5, Y: 2.5}
	viewer := &Actor{ID: 2, X: 1.5, Y: 3.5}
	if w.isHiddenFrom(target, viewer, 5) {
		t.Fatal("one bush split into separate hiding zones")
	}
	viewer.Y = 2.5
	if !w.isHiddenFrom(target, viewer, 4) {
		t.Fatal("transparent edge grants hiding")
	}
	if circleHitsAnyObstacle(z, target.X, target.Y, ActorRadius) {
		t.Fatal("bush blocks movement")
	}
}

func TestSceneBushCatalog(t *testing.T) {
	gd := loadInternalTestData(t)
	w := &SimWorld{gd: gd}
	count := 0
	for _, m := range gd.MapTemplates {
		if m.BranchID != 0 {
			continue
		}
		z := w.buildReadOnlyInspectZoneLocked(m)
		for _, b := range z.Bushes {
			if b.Style != "v2_bush" {
				continue
			}
			if b.BushMask == nil {
				t.Errorf("%s %s missing mask", m.TemplateID, b.ID)
			}
			count++
		}
		if len(z.Bushes) != len(m.BushMasks) {
			t.Errorf("%s unbound masks", m.TemplateID)
		}
	}
	if count < 275 {
		t.Errorf("only %d hiding zones", count)
	}
}

func TestSceneM05Alignment(t *testing.T) {
	gd := loadInternalTestData(t)
	w := &SimWorld{gd: gd}
	z := w.buildReadOnlyInspectZoneLocked(gd.MapTemplatesByID["m05_command"])
	center, diagonal := 0, 0
	for _, d := range z.Doors {
		x, y := doorCenter(d)
		if d.DeviceKind != "door_blast" {
			t.Errorf("%s unresolved door", d.ID)
		}
		if strings.HasPrefix(d.ID, "bld_center_oct/") {
			center++
			if math.Abs(x-45) < .01 {
				t.Errorf("door %s faces a pit", d.ID)
			}
			if math.Abs(math.Hypot(x-45, y-45)-17.6) > .001 {
				t.Errorf("off ring %s", d.ID)
			}
		} else if math.Abs(math.Min(x, 90-x)-25.613) > .01 && math.Abs(math.Min(y, 90-y)-25.613) > .01 && math.Abs(math.Min(x, 90-x)-21.398) > .01 {
			t.Errorf("%s away from corridor: %g,%g", d.ID, x, y)
		}
		if len(d.Points) == 4 {
			diagonal++
		}
	}
	if len(z.Doors) != 18 || center != 6 || diagonal != 8 {
		t.Fatalf("doors %d central %d diagonal %d", len(z.Doors), center, diagonal)
	}
	for i := 0; i < 720; i++ {
		a := float64(i) * math.Pi / 360
		if !segmentBlockedByVisionWall(z, 45, 45, 45+22*math.Cos(a), 45+22*math.Sin(a)) {
			t.Errorf("light leak at %.1f°", float64(i)/2)
			break
		}
	}
}
