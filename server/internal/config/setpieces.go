package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ExpandedSetpiece holds world-space elements expanded from a SetpieceDef placement.
type ExpandedSetpiece struct {
	Obstacles   []RectObstacle
	Bushes      []RectObstacle
	Scenery     []SceneryProp
	ChestPoints []Vec2
	Devices     []DeviceAnchor
	Containers  []ContainerInstance
}

func rotateRectInBox(x, y, w, h, boxW, boxH float64, rot int) (nx, ny, nw, nh float64) {
	switch ((rot % 360) + 360) % 360 {
	case 90:
		return boxH - y - h, x, h, w
	case 180:
		return boxW - x - w, boxH - y - h, w, h
	case 270:
		return y, boxW - x - w, h, w
	default:
		return x, y, w, h
	}
}

func rotatePointInBox(x, y, boxW, boxH float64, rot int) (float64, float64) {
	switch ((rot % 360) + 360) % 360 {
	case 90:
		return boxH - y, x
	case 180:
		return boxW - x, boxH - y
	case 270:
		return y, boxW - x
	default:
		return x, y
	}
}

// ExpandSetpiece transforms a local SetpieceDef into world coordinates with optional 90-degree rotation
// and styleOverride. Pure function: never mutates def or pl.
func ExpandSetpiece(def SetpieceDef, pl SetpiecePlacement, idPrefix string) ExpandedSetpiece {
	var out ExpandedSetpiece
	for _, ob := range def.Obstacles {
		nx, ny, nw, nh := rotateRectInBox(ob.X, ob.Y, ob.W, ob.H, def.Width, def.Height, pl.Rot)
		cp := ob
		cp.ID = idPrefix + ob.ID
		cp.X, cp.Y, cp.W, cp.H = pl.X+nx, pl.Y+ny, nw, nh
		if pl.StyleOverride != "" {
			cp.Style = pl.StyleOverride
		}
		out.Obstacles = append(out.Obstacles, cp)
	}
	for _, b := range def.Bushes {
		nx, ny, nw, nh := rotateRectInBox(b.X, b.Y, b.W, b.H, def.Width, def.Height, pl.Rot)
		cp := b
		cp.ID = idPrefix + b.ID
		cp.X, cp.Y, cp.W, cp.H = pl.X+nx, pl.Y+ny, nw, nh
		out.Bushes = append(out.Bushes, cp)
	}
	for _, sc := range def.Scenery {
		nx, ny, nw, nh := rotateRectInBox(sc.X, sc.Y, sc.W, sc.H, def.Width, def.Height, pl.Rot)
		cp := sc
		cp.ID = idPrefix + sc.ID
		cp.X, cp.Y, cp.W, cp.H = pl.X+nx, pl.Y+ny, nw, nh
		if pl.StyleOverride != "" {
			cp.Style = pl.StyleOverride
		}
		out.Scenery = append(out.Scenery, cp)
	}
	for _, pt := range def.ChestPoints {
		nx, ny := rotatePointInBox(pt.X, pt.Y, def.Width, def.Height, pl.Rot)
		out.ChestPoints = append(out.ChestPoints, Vec2{X: pl.X + nx, Y: pl.Y + ny})
	}
	for _, d := range def.Devices {
		nx, ny, nw, nh := rotateRectInBox(d.X, d.Y, d.W, d.H, def.Width, def.Height, pl.Rot)
		cp := d
		cp.ID = idPrefix + d.ID
		cp.X, cp.Y, cp.W, cp.H = pl.X+nx, pl.Y+ny, nw, nh
		out.Devices = append(out.Devices, cp)
	}
	for _, c := range def.Containers {
		nx, ny := rotatePointInBox(c.X, c.Y, def.Width, def.Height, pl.Rot)
		cp := c
		cp.InstanceID = idPrefix + c.InstanceID
		cp.X, cp.Y = pl.X+nx, pl.Y+ny
		cp.Rot = (c.Rot + pl.Rot) % 360
		out.Containers = append(out.Containers, cp)
	}
	return out
}

// LoadSetpieces reads all reusable SetpieceDef JSON files under <dataDir>/setpieces/.
func LoadSetpieces(dataDir string) (map[string]SetpieceDef, error) {
	dir := filepath.Join(dataDir, "setpieces")
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return map[string]SetpieceDef{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := make(map[string]SetpieceDef, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		var sp SetpieceDef
		if err := readJSON(filepath.Join(dir, e.Name()), &sp); err != nil {
			return nil, fmt.Errorf("load setpiece %s: %w", e.Name(), err)
		}
		if strings.TrimSpace(sp.SetpieceID) == "" {
			return nil, fmt.Errorf("setpiece %s missing setpieceId", e.Name())
		}
		if sp.Width <= 0 || sp.Height <= 0 {
			return nil, fmt.Errorf("setpiece %s invalid size %vx%v", sp.SetpieceID, sp.Width, sp.Height)
		}
		out[sp.SetpieceID] = sp
	}
	return out, nil
}
