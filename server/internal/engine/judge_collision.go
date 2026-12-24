package engine

import "dts2d/internal/config"

// JudgeObstacleBlocksMove reports whether an obstacle blocks actor/NPC movement and navigation.
func JudgeObstacleBlocksMove(ob config.RectObstacle) bool {
	if ob.W <= 0 || ob.H <= 0 {
		return false
	}
	switch ob.Kind {
	case "door_open", "door_glass_open", "door_iron_open", "decal", "stealth", "bush", "water_wadeable":
		return false
	default:
		return true
	}
}

// JudgeObstacleBlocksBullets reports whether an obstacle intercepts linear bullets/projectiles/hitscan rays.
// Low covers ("cover", "low_cover"), deep barrier pools ("water_deep"), and open doors let bullets pass cleanly.
func JudgeObstacleBlocksBullets(ob config.RectObstacle) bool {
	if ob.W <= 0 || ob.H <= 0 {
		return false
	}
	switch ob.Kind {
	case "wall", "pillar", "high_cover", "door_closed", "door_glass_closed", "door_iron_closed":
		return true
	default:
		return false
	}
}

// JudgeObstacleBlocksVision reports whether an obstacle blocks line-of-sight and fog-of-war visibility.
// Glass doors, iron bar gates, low covers, and water pools remain transparent to sightlines.
func JudgeObstacleBlocksVision(ob config.RectObstacle) bool {
	if ob.VisionPoints != nil {
		return len(*ob.VisionPoints) >= 3
	}
	if ob.W <= 0 || ob.H <= 0 {
		return false
	}
	switch ob.Kind {
	case "wall", "pillar", "high_cover", "door_closed":
		return true
	default:
		return false
	}
}

// JudgeVisionOutline returns an independent broad phase for the entire wall.
// A merged span can extend far beyond the bounds of its first physical piece.
func JudgeVisionOutline(ob config.RectObstacle) config.RectObstacle {
	if ob.VisionPoints == nil {
		return ob
	}
	points := *ob.VisionPoints
	wall := config.ShellColliderBoundingRect(config.ShellColliderDef{ID: ob.ID, Shape: "polygon", Points: points})
	wall.Points = points
	return wall
}

// JudgeObstacleBlocksBlast reports whether an obstacle shields actors against blast waves.
func JudgeObstacleBlocksBlast(ob config.RectObstacle) bool {
	if ob.W <= 0 || ob.H <= 0 {
		return false
	}
	switch ob.Kind {
	case "wall", "pillar", "high_cover", "door_closed", "door_glass_closed", "door_iron_closed":
		return true
	default:
		return false
	}
}

// JudgeDoorObstacleKind resolves the runtime RectObstacle.Kind for a switchable door device.
func JudgeDoorObstacleKind(deviceKind string, open bool) string {
	switch deviceKind {
	case "door_glass":
		if open {
			return "door_glass_open"
		}
		return "door_glass_closed"
	case "door_iron":
		if open {
			return "door_iron_open"
		}
		return "door_iron_closed"
	default:
		if open {
			return "door_open"
		}
		return "door_closed"
	}
}

// JudgeContainerColliderKind maps a ContainerCollider onto its runtime RectObstacle.Kind.
func JudgeContainerColliderKind(col *config.ContainerCollider) string {
	if col == nil || !col.Solid || col.W <= 0 || col.H <= 0 {
		return ""
	}
	switch col.HeightClass {
	case "water_deep":
		return "water_deep"
	case "glass":
		return "door_glass_closed"
	case "high":
		return "high_cover"
	case "low":
		return "cover"
	}
	if col.EffectiveBlocksVision() {
		return "high_cover"
	}
	if col.EffectiveBlocksBullets() {
		return "door_glass_closed"
	}
	return "cover"
}
