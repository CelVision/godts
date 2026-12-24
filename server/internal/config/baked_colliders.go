package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const MaxColliderPieces = 48

// BakedColliders are derived, local-space outlines. Atomic textures are keyed
// by atom ID; composite skins by building ID and relative room/part path.
// A concave footprint can have several convex pieces sharing the same anchor.
type BakedColliders map[string][][]Vec2

func (t *MapTemplate) loadColliders(dataDir string) error {
	path := filepath.Join(dataDir, "prefabs", "colliders", t.TemplateID+".json")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil
	}
	if err := readJSON(path, &t.Baked); err != nil {
		return err
	}
	return t.Baked.Validate(path)
}

func (b BakedColliders) Validate(path string) error {
	for id, parts := range b {
		if id == "" || len(parts) == 0 || len(parts) > MaxColliderPieces {
			return fmt.Errorf("%s: invalid piece count for %q", path, id)
		}
		for _, p := range parts {
			if len(p) > 24 || !validColliderOutline(p) {
				return fmt.Errorf("%s: invalid convex piece for %q", path, id)
			}
		}
	}
	return nil
}

func BuildingColliderKey(b *BuildingDef, v ExpandedVisualPart) string {
	if b.BuildingSkin.Enabled {
		_, path, _ := strings.Cut(v.PathID, "/")
		return b.BuildingID + "/" + path
	}
	return v.AtomID
}

// AppendBaked appends the same convex obstacles used by inspection, movement
// and snapshots. Call only during scene compilation. Standalone scene sprites
// follow the counter-clockwise layout convention; building parts use room axes.
func (b BakedColliders) AppendBaked(dst []RectObstacle, key string, v ExpandedVisualPart, col ShellColliderDef, outdoor bool) []RectObstacle {
	angle := v.RotDeg
	if outdoor {
		angle = -angle
	}
	col.IsPillar = col.IsPillar || col.Shape == "circle"
	col.Shape = "polygon"
	for i, local := range b[key] {
		col.ID = v.PathID
		if i > 0 {
			col.ID += "#" + strconv.Itoa(i)
		}
		col.Points = make([]Vec2, len(local))
		for j, p := range local {
			x, y := rotateVecCW(p.X, p.Y, angle)
			col.Points[j] = Vec2{X: v.X + x, Y: v.Y + y}
		}
		ob := ShellColliderBoundingRect(col)
		ob.Points = col.Points
		dst = append(dst, ob)
	}
	return dst
}
