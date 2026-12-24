package engine

import (
	"strings"
	"testing"
)

// Check the shoreline as a gameplay boundary, independently of the number
// of convex pieces used to represent a particular curve.
func TestMapShorelines(t *testing.T) {
	w := &SimWorld{gd: loadInternalTestData(t)}
	type pt struct{ x, y float64 }
	for _, tc := range []struct {
		id       string
		wet, dry []pt
	}{
		{"m04_solaris", []pt{{15.21, 15.21}, {2, 45}}, []pt{{45, 29}, {45, 10}}},
		{"m07_clear_pool", []pt{{30, 30}, {60, 30}, {30, 60}, {60, 60}, {69.96, 40.38}}, []pt{{12, 12}, {78, 78}, {40, 40}, {24.29, 65.71}, {45, 22}, {22, 45}}},
		{"m08_shiraho_shrine", []pt{{14.2, 67.6}}, []pt{{6.71, 75.79}}},
		{"m10_mesklin", []pt{{57.79, 79.96}}, []pt{{40, 20}, {49, 65}, {36.2, 20}, {55.2, 65}, {44.96, 61.21}}},
		{"m12_summer_town", []pt{{35, 5}, {55, 85}}, []pt{{45, 5}, {45, 85}, {45, .01}, {45, 89.99}}},
		{"m13_trisolaris", []pt{{61.62, 16.88}}, []pt{{74.79, 15.29}}},
		{"m15_moriya_shrine", []pt{{28.71, 20.79}}, []pt{{10.96, 44.38}, {19.6, 44.5}}},
		{"m29_kazamatsuri_forest", []pt{{24.9, 22}, {24.9, 40}, {24.9, 70}}, []pt{{24.9, 27}, {24.9, 65.5}}},
	} {
		t.Run(tc.id, func(t *testing.T) {
			z := w.buildReadOnlyInspectZoneLocked(w.gd.MapTemplatesByID[tc.id])
			for _, p := range tc.wet {
				deep, shallow := JudgePointInWaterRegion(z.ZoneRegions, p.x, p.y)
				wantDeep := tc.id == "m07_clear_pool"
				kind := "water_wadeable"
				if wantDeep {
					kind = "water_deep"
				}
				tz, _ := terrainZoneAt(z, p.x, p.y)
				if tz.Kind != kind || deep != wantDeep || shallow == wantDeep || !JudgePlayerTPForbidden(z.ZoneRegions, p.x, p.y) ||
					!JudgeSpawnBlockedByZone(z.ZoneRegions, p.x, p.y, false) || !JudgeSpawnBlockedByZone(z.ZoneRegions, p.x, p.y, true) || !JudgeNpcForbidden(z.ZoneRegions, p.x, p.y) {
					t.Errorf("missing water or restrictions at %+v: %+v", p, tz)
				}
				if wantDeep && firstMoveBlocker(z, p.x, p.y, ActorRadius) == nil {
					t.Errorf("walkable pool at %+v", p)
				}
			}
			for _, p := range tc.dry {
				deep, shallow := JudgePointInWaterRegion(z.ZoneRegions, p.x, p.y)
				if deep || shallow || pointInNoSpawnTerrain(z, p.x, p.y) || JudgePlayerTPForbidden(z.ZoneRegions, p.x, p.y) {
					t.Errorf("shore or bridge still flooded at %+v", p)
				}
			}
		})
	}
}

func TestMapFootprintWitnesses(t *testing.T) {
	w := &SimWorld{gd: loadInternalTestData(t)}
	for _, tc := range []struct {
		id      string
		x, y    float64
		blocker string
	}{
		{"m01_terminus", 32, 2, "rock-north-1"}, {"m01_terminus", 45, 0, ""},
		{"m02_rf_school", 25.5, 60, ""}, {"m02_rf_school", 25.5, 64, "fence_sw"},
		{"m11_anti_angel_hq", 12, .19, "back_"}, {"m11_anti_angel_hq", .19, 15, "back_"}, {"m11_anti_angel_hq", 45, .19, ""},
		{"m14_hikarizaka", 16, 12.6, "dk_1"}, {"m14_hikarizaka", 18.25, 13, ""},
		{"m19_pokecenter", 12.31, 2.06, "back_"},
		{"m20_spring_town", 30, 56.7, ""}, {"m20_spring_town", 32, 54.7, "bs_d"},
		{"m21_st_gradius", 77.54, 74.78, ""},
		{"m22_origin_tree", 45, 45, "wt_roots"}, {"m22_origin_tree", 48, 45, ""},
		{"m22_origin_tree", 36.6, 14.5, "alt_n"}, {"m22_origin_tree", 45, 22.8, ""},
		{"m22_origin_tree", 67.2, 45, ""}, {"m22_origin_tree", 22.8, 45, ""}, {"m22_origin_tree", 45, 67.2, ""},
		{"m23_fantasy_world", 62.44, 66.56, "airship_se"},
		{"m29_kazamatsuri_forest", 11.8, 66, ""},
	} {
		z := w.buildReadOnlyInspectZoneLocked(w.gd.MapTemplatesByID[tc.id])
		hit := firstMoveBlocker(z, tc.x, tc.y, ActorRadius)
		if (hit == nil) != (tc.blocker == "") || (hit != nil && !strings.HasPrefix(hit.ID, tc.blocker)) {
			t.Errorf("%s (%g,%g) want %q, got %+v", tc.id, tc.x, tc.y, tc.blocker, hit)
		}
	}
}

func TestTerminusRockShadows(t *testing.T) {
	w := &SimWorld{gd: loadInternalTestData(t)}
	snap, _, _, _, ok := w.BuildFullZoneInspectSnapshot("m01_terminus")
	if !ok {
		t.Fatal("no inspection snapshot")
	}
	groups := map[string]string{}
	for _, ob := range snap.Obstacles {
		id, _, _ := strings.Cut(ob.ID, "#")
		if !strings.HasPrefix(id, "rock-") {
			continue
		}
		if ob.Kind != "wall" || len(ob.Points) < 3 || ob.ShadowGroup == "" || groups[id] != "" && groups[id] != ob.ShadowGroup {
			t.Fatalf("%s missing high wall or continuous shadow", ob.ID)
		}
		groups[id] = ob.ShadowGroup
	}
	if len(groups) != 12 || groups["rock-north-1"] != groups["rock-south-2"] ||
		groups["rock-north-2"] != groups["rock-south-1"] || groups["rock-north-1"] == groups["rock-north-2"] ||
		groups["rock-west-1"] != groups["rock-east-2"] || groups["rock-west-2"] != groups["rock-east-1"] {
		t.Errorf("independent rock groups do not align across seams: %v", groups)
	}
}

// Walk from an unobstructed public approach using the server's player disk.
// Treat opposite edges as adjacent and require an actual visible interaction
// position, not just a path to the exterior of the room.
func TestMapContainerApproaches(t *testing.T) {
	w := &SimWorld{gd: loadInternalTestData(t)}
	for _, tc := range []struct {
		id    string
		count int
	}{
		{"m07_clear_pool", 4}, {"m21_st_gradius", 15},
	} {
		t.Run(tc.id, func(t *testing.T) {
			z := w.buildReadOnlyInspectZoneLocked(w.gd.MapTemplatesByID[tc.id])
			for _, d := range z.Doors {
				d.Open = true
			}
			z.RebuildStaticCaches()
			const res = 4
			const n = 90 * res
			visited := make([]bool, n*n)
			queue := make([]int, 0, n*n)
			pos := func(i int) float64 { return (float64(i) + .5) / res }
			visit := func(x, y int) {
				x, y = (x+n)%n, (y+n)%n
				key := y*n + x
				if visited[key] {
					return
				}
				visited[key] = true
				if firstMoveBlocker(z, pos(x), pos(y), ActorRadius) == nil {
					queue = append(queue, key)
				}
			}
			visit(45*res, 30*res)
			for j := 0; j < len(queue); j++ {
				x, y := queue[j]%n, queue[j]/n
				visit(x+1, y)
				visit(x-1, y)
				visit(x, y+1)
				visit(x, y-1)
			}
			if len(z.Chests) != tc.count || len(queue) < n*n/3 {
				t.Fatalf("unexpected chest count %d or approach area %d", len(z.Chests), len(queue))
			}
			for _, ch := range z.Chests {
				accessible := false
				for _, key := range queue {
					x, y := pos(key%n), pos(key/n)
					if chestDistanceSq(x, y, ch) <= ChestOpenRadius*ChestOpenRadius && !chestBlockedByVisionWall(z, x, y, ch) {
						accessible = true
						break
					}
				}
				if !accessible {
					t.Errorf("%s has no reachable interaction near (%g,%g)", ch.InstanceID, ch.X, ch.Y)
				}
			}
		})
	}
}
