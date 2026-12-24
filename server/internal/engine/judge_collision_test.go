package engine

import (
	"testing"

	"dts2d/internal/config"
)

func TestJudgeObstacleCollisionMatrix(t *testing.T) {
	cases := []struct {
		kind    string
		move    bool
		bullets bool
		vision  bool
		blast   bool
	}{
		{"wall", true, true, true, true},
		{"pillar", true, true, true, true},
		{"high_cover", true, true, true, true},
		{"cover", true, false, false, false},
		{"low_cover", true, false, false, false},
		{"water_deep", true, false, false, false},
		{"void", true, false, false, false},
		{"water_wadeable", false, false, false, false},
		{"door_closed", true, true, true, true},
		{"door_open", false, false, false, false},
		{"door_glass_closed", true, true, false, true},
		{"door_glass_open", false, false, false, false},
		{"door_iron_closed", true, true, false, true},
		{"door_iron_open", false, false, false, false},
		{"bush", false, false, false, false},
		{"decal", false, false, false, false},
	}
	for _, tc := range cases {
		ob := config.RectObstacle{ID: "t_" + tc.kind, Kind: tc.kind, X: 10, Y: 10, W: 2, H: 2}
		if got := JudgeObstacleBlocksMove(ob); got != tc.move {
			t.Errorf("%s move=%v want %v", tc.kind, got, tc.move)
		}
		if got := JudgeObstacleBlocksBullets(ob); got != tc.bullets {
			t.Errorf("%s bullets=%v want %v", tc.kind, got, tc.bullets)
		}
		if got := JudgeObstacleBlocksVision(ob); got != tc.vision {
			t.Errorf("%s vision=%v want %v", tc.kind, got, tc.vision)
		}
		if got := JudgeObstacleBlocksBlast(ob); got != tc.blast {
			t.Errorf("%s blast=%v want %v", tc.kind, got, tc.blast)
		}
	}
}

func TestLowCoverAndDeepWaterLetBulletsPass(t *testing.T) {
	z := &MapZone{
		Obstacles: []config.RectObstacle{
			{ID: "coffin", Kind: "cover", X: 44, Y: 40, W: 2, H: 10},
			{ID: "pool", Kind: "water_deep", X: 54, Y: 40, W: 4, H: 10},
		},
	}
	z.RebuildStaticCaches()

	if !circleHitsAnyObstacle(z, 45, 45, ActorRadius) {
		t.Fatalf("low cover must block actor movement")
	}
	if !segmentBlockedByMoveObstacle(z, 40, 45, 1, 0, 10) {
		t.Fatalf("low cover must block movement ray for NPC pathing")
	}
	if segmentBlockedByObstacle(z, 40, 45, 1, 0, 20) {
		t.Fatalf("low cover and deep water must NOT block bullets")
	}
	if _, hit := segmentObstacleHitDist(z, 40, 45, 1, 0, 20); hit {
		t.Fatalf("low cover and deep water must NOT stop hitscan ray")
	}
	if segmentBlockedByVisionWall(z, 40, 45, 60, 45) {
		t.Fatalf("low cover and deep water must NOT block vision")
	}
	if segmentBlockedByBlastWall(z, 40, 45, 60, 45) {
		t.Fatalf("low cover and deep water must NOT block blast waves")
	}
}

func TestTallContainerBlocksVisionWithoutObstacles(t *testing.T) {
	z := &MapZone{
		Chests: []*Chest{
			{
				ID: 1,
				X:  45,
				Y:  45,
				Collider: &config.ContainerCollider{
					Solid:       true,
					HeightClass: "high",
					W:           2.0,
					H:           2.0,
				},
			},
			{
				ID: 2,
				X:  55,
				Y:  45,
				Collider: &config.ContainerCollider{
					Solid:       true,
					HeightClass: "low",
					W:           2.0,
					H:           1.1,
				},
			},
		},
	}
	z.RebuildStaticCaches()

	// Tall fridge blocks move, bullets, vision, blast behind it even with zero z.Obstacles,
	// yet remains visible/interactable itself (ignores its own collider).
	if chestBlockedByVisionWall(z, 40, 45, z.Chests[0]) {
		t.Fatalf("tall container must remain visible/interactable (ignore its own collider)")
	}
	if !segmentBlockedByVisionWall(z, 40, 45, 50, 45) {
		t.Fatalf("tall container must block vision")
	}
	if !segmentBlockedByObstacle(z, 40, 45, 1, 0, 10) {
		t.Fatalf("tall container must block bullets")
	}
	if !segmentBlockedByBlastWall(z, 40, 45, 50, 45) {
		t.Fatalf("tall container must block blast waves")
	}
	// Low coffin blocks movement only.
	if !circleHitsAnyObstacle(z, 55, 45, ActorRadius) {
		t.Fatalf("low container must block movement")
	}
	if segmentBlockedByVisionWall(z, 52, 45, 58, 45) || segmentBlockedByObstacle(z, 52, 45, 1, 0, 6) {
		t.Fatalf("low container must NOT block vision or bullets")
	}
}

func TestSwitchableBlastIronAndGlassDoors(t *testing.T) {
	z := &MapZone{
		Doors: []*DoorRuntime{
			{ID: "d_blast_1", DeviceKind: "door_blast", GroupTag: "m32_containment", X: 20, Y: 10, W: 1, H: 4, Open: false},
			{ID: "d_blast_2", DeviceKind: "door_blast", GroupTag: "m32_containment", X: 20, Y: 20, W: 1, H: 4, Open: false},
			{ID: "d_iron", DeviceKind: "door_iron", X: 40, Y: 10, W: 1, H: 4, Open: false},
			{ID: "d_glass", DeviceKind: "door_glass", X: 60, Y: 10, W: 1, H: 4, Open: false},
		},
	}
	z.RebuildStaticCaches()

	// Closed blast door blocks all 4.
	if !circleHitsAnyObstacle(z, 20.5, 12, ActorRadius) || !segmentBlockedByVisionWall(z, 18, 12, 23, 12) || !segmentBlockedByObstacle(z, 18, 12, 1, 0, 5) {
		t.Fatalf("closed blast door must block move, vision, and bullets")
	}
	// Closed iron & glass doors block move & bullets while remaining see-through.
	if segmentBlockedByVisionWall(z, 38, 12, 43, 12) || !segmentBlockedByObstacle(z, 38, 12, 1, 0, 5) {
		t.Fatalf("closed iron gate must allow vision while blocking bullets")
	}
	if segmentBlockedByVisionWall(z, 58, 12, 63, 12) || !segmentBlockedByObstacle(z, 58, 12, 1, 0, 5) {
		t.Fatalf("closed glass door must allow vision while blocking bullets")
	}

	// Open glass door passes everything.
	open, err := ToggleDoorLocked(z, "d_glass", nil)
	if err != nil || !open {
		t.Fatalf("expected glass door to toggle open, got open=%v err=%v", open, err)
	}
	if circleHitsAnyObstacle(z, 60.5, 12, ActorRadius) || segmentBlockedByObstacle(z, 58, 12, 1, 0, 5) {
		t.Fatalf("open glass door must not block move or bullets")
	}

	// Master breach button opens all doors in group m32_containment.
	prevGeo := z.GeoVersion
	changed := SetDoorGroupOpenLocked(z, "m32_containment", true)
	if changed != 2 || z.GeoVersion <= prevGeo {
		t.Fatalf("expected 2 containment doors opened and GeoVersion bumped, got changed=%d geo=%d->%d", changed, prevGeo, z.GeoVersion)
	}
	if circleHitsAnyObstacle(z, 20.5, 12, ActorRadius) || segmentBlockedByVisionWall(z, 18, 12, 23, 12) {
		t.Fatalf("opened containment blast door must not block move or vision")
	}
}
