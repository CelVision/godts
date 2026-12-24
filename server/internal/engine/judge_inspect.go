package engine

import (
	"fmt"

	"dts2d/internal/config"
)

// InspectAuditIssue reports a single structural or placement discrepancy in a zone.
type InspectAuditIssue struct {
	Severity string  `json:"severity"` // "error" | "warn" | "info"
	Code     string  `json:"code"`
	EntityID string  `json:"entityId,omitempty"`
	Message  string  `json:"message"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
}

// InspectAuditReport summarizes entity counts and pure invariant checks for one map zone.
type InspectAuditReport struct {
	Walls        int                 `json:"walls"`
	BakedWalls   int                 `json:"bakedWalls"`
	Covers       int                 `json:"covers"`
	Pillars      int                 `json:"pillars"`
	Trees        int                 `json:"trees"`
	Bushes       int                 `json:"bushes"`
	Canopies     int                 `json:"canopies"`
	TerrainZones int                 `json:"terrainZones"`
	Containers   int                 `json:"containers"`
	Doors        int                 `json:"doors"`
	Devices      int                 `json:"devices"`
	GroundItems  int                 `json:"groundItems"`
	HiddenItems  int                 `json:"hiddenItems"`
	NPCs         int                 `json:"npcs"`
	Issues       []InspectAuditIssue `json:"issues"`
}

func inspectRectOutOfBounds(ob config.RectObstacle) bool {
	const eps = 0.05
	return ob.W <= 0 || ob.H <= 0 || ob.X < -eps || ob.Y < -eps || ob.X+ob.W > MapSize+eps || ob.Y+ob.H > MapSize+eps
}

// JudgeZoneInspectAudit inspects a MapZone snapshot purely without locks, mutations, or side effects.
func JudgeZoneInspectAudit(z *MapZone, tmpl *config.MapTemplate) InspectAuditReport {
	var rep InspectAuditReport
	if z == nil {
		rep.Issues = append(rep.Issues, InspectAuditIssue{
			Severity: "error",
			Code:     "nil_zone",
			Message:  "地图分区为空",
		})
		return rep
	}

	var solidWalls []config.RectObstacle
	for _, ob := range z.Obstacles {
		if inspectRectOutOfBounds(ob) {
			rep.Issues = append(rep.Issues, InspectAuditIssue{
				Severity: "warn",
				Code:     "out_of_bounds",
				EntityID: ob.ID,
				Message:  fmt.Sprintf("障碍物 %s 越界 (%.2f,%.2f %.2fx%.2f)", ob.ID, ob.X, ob.Y, ob.W, ob.H),
				X:        ob.X + ob.W*0.5,
				Y:        ob.Y + ob.H*0.5,
			})
		}
		switch ob.Kind {
		case "wall":
			rep.Walls++
			if ob.Style == "baked_wall" {
				rep.BakedWalls++
			}
			if JudgeObstacleBlocksMove(ob) {
				solidWalls = append(solidWalls, ob)
			}
		case "pillar":
			rep.Pillars++
		case "tree":
			rep.Trees++
		default:
			rep.Covers++
		}
	}

	for _, bu := range z.Bushes {
		rep.Bushes++
		if inspectRectOutOfBounds(bu) {
			rep.Issues = append(rep.Issues, InspectAuditIssue{
				Severity: "warn",
				Code:     "out_of_bounds",
				EntityID: bu.ID,
				Message:  fmt.Sprintf("草丛 %s 越界", bu.ID),
				X:        bu.X + bu.W*0.5,
				Y:        bu.Y + bu.H*0.5,
			})
		}
	}

	for _, sc := range z.Scenery {
		if sc.Kind == "canopy" {
			rep.Canopies++
		}
		if inspectRectOutOfBounds(config.RectObstacle{ID: sc.ID, X: sc.X, Y: sc.Y, W: sc.W, H: sc.H}) {
			rep.Issues = append(rep.Issues, InspectAuditIssue{
				Severity: "warn",
				Code:     "out_of_bounds",
				EntityID: sc.ID,
				Message:  fmt.Sprintf("地景 %s 越界", sc.ID),
				X:        sc.X + sc.W*0.5,
				Y:        sc.Y + sc.H*0.5,
			})
		}
	}

	rep.TerrainZones = len(z.TerrainZones)

	for _, ch := range z.Chests {
		if ch == nil {
			continue
		}
		rep.Containers++
		if ch.PrefabID == "" && ch.ContainerID == "" {
			rep.Issues = append(rep.Issues, InspectAuditIssue{
				Severity: "warn",
				Code:     "missing_prefab",
				EntityID: fmt.Sprintf("chest_%d", ch.ID),
				Message:  fmt.Sprintf("容器 %s 缺少 prefabId/containerId", chestDisplayLabel(ch)),
				X:        ch.X,
				Y:        ch.Y,
			})
		}
		if tz, ok := terrainZoneAt(z, ch.X, ch.Y); ok && JudgeTerrainBlocksSpawn(tz.Kind) {
			code, area := "chest_in_water", "水体"
			if tz.Kind == "void" {
				code, area = "chest_in_void", "镂空禁行区"
			}
			rep.Issues = append(rep.Issues, InspectAuditIssue{
				Severity: "error",
				Code:     code,
				EntityID: fmt.Sprintf("chest_%d", ch.ID),
				Message:  fmt.Sprintf("容器「%s」中心落入%s", chestDisplayLabel(ch), area),
				X:        ch.X,
				Y:        ch.Y,
			})
		}
		for _, w := range solidWalls {
			if obstacleContains(ch.X, ch.Y, w) {
				rep.Issues = append(rep.Issues, InspectAuditIssue{
					Severity: "error",
					Code:     "container_in_wall",
					EntityID: fmt.Sprintf("chest_%d", ch.ID),
					Message:  fmt.Sprintf("容器「%s」嵌在实心墙 %s 内", chestDisplayLabel(ch), w.ID),
					X:        ch.X,
					Y:        ch.Y,
				})
				break
			}
		}
	}

	for _, dr := range z.Doors {
		if dr == nil {
			continue
		}
		rep.Doors++
		cx, cy := doorCenter(dr)
		if dr.PrefabID == "" {
			rep.Issues = append(rep.Issues, InspectAuditIssue{
				Severity: "warn",
				Code:     "missing_prefab",
				EntityID: dr.ID,
				Message:  fmt.Sprintf("门禁 %s 缺少 prefabId", dr.ID),
				X:        cx,
				Y:        cy,
			})
		}
		if inspectRectOutOfBounds(config.RectObstacle{ID: dr.ID, X: dr.X, Y: dr.Y, W: dr.W, H: dr.H}) {
			rep.Issues = append(rep.Issues, InspectAuditIssue{
				Severity: "warn",
				Code:     "out_of_bounds",
				EntityID: dr.ID,
				Message:  fmt.Sprintf("门禁 %s 越界", dr.ID),
				X:        cx,
				Y:        cy,
			})
		}
	}

	for _, dev := range z.Devices {
		if dev == nil {
			continue
		}
		rep.Devices++
		cx, cy := deviceCenter(dev)
		if dev.PrefabID == "" {
			rep.Issues = append(rep.Issues, InspectAuditIssue{
				Severity: "warn",
				Code:     "missing_prefab",
				EntityID: dev.ID,
				Message:  fmt.Sprintf("交互设备 %s 缺少 prefabId", dev.ID),
				X:        cx,
				Y:        cy,
			})
		}
		for _, w := range solidWalls {
			if obstacleContains(cx, cy, w) {
				rep.Issues = append(rep.Issues, InspectAuditIssue{
					Severity: "error",
					Code:     "device_in_wall",
					EntityID: dev.ID,
					Message:  fmt.Sprintf("设备「%s」中心嵌在实心墙 %s 内", dev.Label, w.ID),
					X:        cx,
					Y:        cy,
				})
				break
			}
		}
	}

	for _, gi := range z.Items {
		if gi == nil {
			continue
		}
		rep.GroundItems++
		if JudgeGroundItemIsHidden(gi.Tier) {
			rep.HiddenItems++
		}
		if tz, ok := terrainZoneAt(z, gi.X, gi.Y); ok && JudgeTerrainBlocksSpawn(tz.Kind) {
			code, area := "item_in_water", "水体"
			if tz.Kind == "void" {
				code, area = "item_in_void", "镂空禁行区"
			}
			rep.Issues = append(rep.Issues, InspectAuditIssue{
				Severity: "error",
				Code:     code,
				EntityID: fmt.Sprintf("item_%d", gi.ID),
				Message:  fmt.Sprintf("地面物品「%s」落入%s", gi.Item.Name, area),
				X:        gi.X,
				Y:        gi.Y,
			})
		}
	}

	for _, a := range z.Actors {
		if a != nil && a.Alive && a.IsBot {
			rep.NPCs++
		}
	}

	if tmpl != nil && len(tmpl.Containers) > 0 && rep.Containers == 0 && !tmpl.AllowEmptyLoot {
		rep.Issues = append(rep.Issues, InspectAuditIssue{
			Severity: "warn",
			Code:     "empty_containers",
			Message:  "模板声明了容器但分区内未实例化任何容器",
		})
	}

	return rep
}
