package engine

import (
	"math"
	"slices"
	"testing"

	"dts2d/internal/config"
)

func TestFixedNPCOpeningAndReset(t *testing.T) {
	gd := loadInternalTestData(t)
	gd.MapsByID[32].TemplatePool = []config.TemplatePoolEntry{{TemplateID: "m32_scp_facility", Weight: 1}}
	// Reorder the slots to catch accidental placement by NPC index.
	slices.Reverse(gd.MapTemplatesByID["m32_scp_facility"].NPCSpawnPoints[88])
	rooms := map[string]config.Vec2{
		"SCP-682": {X: 19, Y: 19}, "SCP-173": {X: 70, Y: 19},
		"SCP-076": {X: 19, Y: 70}, "SCP-958": {X: 70, Y: 70},
	}
	for _, seed := range []int64{1, 44, 1234} {
		w := NewSimWorldWithMode(gd, seed, "standard")
		for round := 0; round < 2; round++ {
			z := w.zones[32]
			if round > 0 {
				for _, dev := range z.Devices {
					if dev.DeviceKind == "landmark_button" {
						w.activateDeviceLocked(&Actor{ID: 1}, z, dev)
					}
				}
				for _, d := range z.Doors {
					if !d.Open {
						t.Fatal("breach failed to open containment doors")
					}
				}
				w.RespawnBots(0)
			}
			for _, d := range z.Doors {
				if d.Open {
					t.Errorf("round %d: %s remained open at SCP spawn", round, d.ID)
				}
			}
			for _, dev := range z.Devices {
				if dev.DeviceKind == "landmark_button" && dev.State != "idle" {
					t.Errorf("round %d: breach button state %s", round, dev.State)
				}
			}
			snap, _, _, live, ok := w.BuildFullZoneInspectSnapshot("m32_scp_facility")
			if !ok || !live {
				t.Fatal("expected live facility")
			}
			cloudAnchored := false
			seen := map[string]bool{}
			for _, a := range snap.Actors {
				if a.NpcType != 88 {
					continue
				}
				room, exists := rooms[a.Name]
				if !exists || seen[a.Name] || math.Hypot(a.X-room.X, a.Y-room.Y) > 13 {
					t.Fatalf("wrong cell or duplicate %s at %g,%g", a.Name, a.X, a.Y)
				}
				seen[a.Name] = true
				for _, item := range z.Items {
					if item.Item.TemplateID == "itm_fy_02b82330" && item.X == a.X && item.Y == a.Y && item.Tier == "ground_hidden" {
						cloudAnchored = true
					}
				}
				if seed == 1 && round == 0 {
					t.Logf("%s at %.2f,%.2f", a.Name, a.X, a.Y)
				}
			}
			if len(seen) != 4 {
				t.Fatalf("missing SCP on seed %d round %d: %v", seed, round, seen)
			}
			if !cloudAnchored {
				t.Errorf("round %d: missing hidden item at SCP spawn", round)
			}
			counts := map[int]int{}
			for _, a := range w.actors {
				switch a.NpcType {
				case 1:
					if a.Name != "红暮-自动托管" || a.MapID != 0 || a.Y < 22 || math.Hypot(a.X-45, a.Y-25) > 5 {
						t.Fatalf("expected north gate guard, got %s at %g,%g", a.Name, a.X, a.Y)
					}
				case 20, 21, 22, 24, 26:
					if a.MapID != 34 || math.Hypot(a.X-45, a.Y-45) <= 7.5 {
						t.Fatalf("misplaced valhalla guard %s", a.Name)
					}
				case 88:
					if a.MapID != 32 {
						t.Fatal("SCP outside facility")
					}
				default:
					continue
				}
				counts[a.NpcType]++
				if circleHitsAnyObstacle(w.zones[a.MapID], a.X, a.Y, a.RadiusM) || a.NPC.HomeX != a.X || a.NPC.HomeY != a.Y {
					t.Fatalf("blocked or displaced home for %s at %g,%g", a.Name, a.X, a.Y)
				}
			}
			for typ, want := range map[int]int{1: 1, 88: 4, 20: 10, 21: 5, 22: 2, 24: 3, 26: 1} {
				if counts[typ] != want {
					t.Errorf("type %d got %d want %d", typ, counts[typ], want)
				}
			}
		}
	}
}

func TestFixedNPCBlockedAnchor(t *testing.T) {
	p := config.Vec2{X: 25, Y: 25}
	for _, tc := range []struct {
		size float64
		want bool
	}{{0, true}, {2, true}, {16, false}} {
		z := &MapZone{Obstacles: []config.RectObstacle{{Kind: "wall", X: 25 - tc.size/2, Y: 25 - tc.size/2, W: tc.size, H: tc.size}}}
		x, y, ok := fixedNPCSpawn(z, p, nil)
		if ok != tc.want || ok && (math.Hypot(x-p.X, y-p.Y) > 5 || circleHitsAnyObstacle(z, x, y, .7)) {
			t.Errorf("size %g: got %g,%g ok=%v", tc.size, x, y, ok)
		}
	}
}

func TestDiagonalDoorsLeaveFreeCorners(t *testing.T) {
	w := &SimWorld{gd: loadInternalTestData(t)}
	checked := 0
	for _, m := range w.gd.MapTemplates {
		z := w.buildReadOnlyInspectZoneLocked(m)
		for _, d := range z.Doors {
			if len(d.Points) == 0 {
				continue
			}
			cx, cy := doorCenter(d)
			if len(d.Points) != 4 || !circleHitsAnyObstacle(z, cx, cy, ActorRadius) {
				t.Fatalf("missing closed leaf %s", d.ID)
			}
			// Probe the two empty corners, perpendicular to the real door leaf.
			p, q := d.Points[0], d.Points[1]
			for _, sign := range []float64{-1, 1} {
				x := cx + sign*math.Copysign(.42*d.W, p.Y-q.Y)
				y := cy + sign*math.Copysign(.42*d.H, q.X-p.X)
				if ob := firstMoveBlocker(z, x, y, ActorRadius); ob != nil {
					t.Errorf("%s %s at %g,%g blocked by %s", m.TemplateID, d.ID, x, y, ob.ID)
				}
			}
			checked++
		}
	}
	if checked < 8 {
		t.Fatalf("only %d diagonal leaves", checked)
	}
	t.Logf("checked %d diagonal leaves", checked)
}
