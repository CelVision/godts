package config

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// DefaultRoomShellPxPerMeter is the canonical pixel density defined in docs/map_entity_and_asset_governance.md.
const DefaultRoomShellPxPerMeter = 32.0

// DefaultMinDoorWidthM is the minimum recommended clear doorway width for player/NPC movement.
const DefaultMinDoorWidthM = 2.2

var roomShellIDPattern = regexp.MustCompile(`^[a-z0-9_]+$`)

// ValidZoneTags enumerates canonical semantic region/entity tags consumed by pure judge_zones.go predicates.
var ValidZoneTags = map[string]bool{
	"player_tp_safe":    true,
	"no_player_tp":      true,
	"npc_forbidden":     true,
	"no_loot_spawn":     true,
	"no_trap_spawn":     true,
	"indoor_shelter":    true,
	"full_lit_interior": true,
	"dark_room_roof":    true,
	"water_deep":        true,
	"water_wadeable":    true,
}

// ValidZoneTag reports whether tag is a recognized semantic zone tag.
func ValidZoneTag(tag string) bool {
	return ValidZoneTags[tag]
}

// VisualSpec binds a display asset path, layer, and optional UV crop rectangle to an entity or room shell.
type VisualSpec struct {
	Asset string     `json:"asset"`
	Layer string     `json:"layer,omitempty"` // "L0" | "L1" | "L2" | "L3" | "L4"
	UV    [4]float64 `json:"uv,omitempty"`
}

// RoofSpec declares an optional removable/fading roof texture paired with a RoomShellDef (e.g. m05 dark rooms).
type RoofSpec struct {
	Mode  string `json:"mode,omitempty"` // "none" | "dark_room_fade"
	Asset string `json:"asset,omitempty"`
}

// ShellColliderDef defines one local-space wall/obstacle collider supporting rect, circle, and polygon (e.g. 45° walls).
type ShellColliderDef struct {
	IsPillar      bool    `json:"-"` // Retain pillar semantics for non-circular silhouettes.
	ID            string  `json:"id"`
	Shape         string  `json:"shape"` // "rect" | "circle" | "polygon"
	X             float64 `json:"x,omitempty"`
	Y             float64 `json:"y,omitempty"`
	W             float64 `json:"w,omitempty"`
	H             float64 `json:"h,omitempty"`
	CX            float64 `json:"cx,omitempty"`
	CY            float64 `json:"cy,omitempty"`
	R             float64 `json:"r,omitempty"`
	Points        []Vec2  `json:"points,omitempty"`
	HeightClass   string  `json:"heightClass,omitempty"` // "high" | "low" | "glass"
	BlocksMove    bool    `json:"blocksMove"`
	BlocksBullets bool    `json:"blocksBullets"`
	BlocksBlast   bool    `json:"blocksBlast"`
	BlocksVision  bool    `json:"blocksVision"`
	CastsShadow   bool    `json:"castsShadow"`
}

// ShellDoorSlot defines a doorway socket in a RoomShellDef's local meter coordinates.
type ShellDoorSlot struct {
	Points        []Vec2  `json:"-"`
	ID            string  `json:"id"`
	X             float64 `json:"x"`
	Y             float64 `json:"y"`
	W             float64 `json:"w"`
	H             float64 `json:"h"`
	RotDeg        float64 `json:"rotDeg,omitempty"`
	DefaultDevice string  `json:"defaultDevice,omitempty"`
}

// ShellContainerSlot defines a safe container mounting anchor inside a RoomShellDef.
type ShellContainerSlot struct {
	ID          string   `json:"id"`
	X           float64  `json:"x"`
	Y           float64  `json:"y"`
	RotDeg      float64  `json:"rotDeg,omitempty"`
	AllowedTags []string `json:"allowedTags,omitempty"`
}

// ZoneRegion defines a typed geometric region (rect, circle, or polygon) carrying semantic tags.
type ZoneRegion struct {
	ID          string   `json:"id"`
	Label       string   `json:"label,omitempty"`
	Shape       string   `json:"shape"` // "rect" | "circle" | "polygon"
	X           float64  `json:"x,omitempty"`
	Y           float64  `json:"y,omitempty"`
	W           float64  `json:"w,omitempty"`
	H           float64  `json:"h,omitempty"`
	CX          float64  `json:"cx,omitempty"`
	CY          float64  `json:"cy,omitempty"`
	R           float64  `json:"r,omitempty"`
	Points      []Vec2   `json:"points,omitempty"`
	FloorTileID string   `json:"floorTileId,omitempty"`
	Tags        []string `json:"tags,omitempty"`
}

// RoomShellDef defines an engine-agnostic compound building shell prefab binding visual art,
// roof, colliders, door sockets, container sockets, and interior zone semantics together.
type RoomShellDef struct {
	ShellID        string               `json:"shellId"`
	Name           string               `json:"name"`
	PxPerMeter     float64              `json:"pxPerMeter,omitempty"`
	WorldW         float64              `json:"worldW"`
	WorldH         float64              `json:"worldH"`
	Visual         VisualSpec           `json:"visual"`
	Roof           RoofSpec             `json:"roof,omitempty"`
	Colliders      []ShellColliderDef   `json:"colliders,omitempty"`
	DoorSlots      []ShellDoorSlot      `json:"doorSlots,omitempty"`
	ContainerSlots []ShellContainerSlot `json:"containerSlots,omitempty"`
	InteriorZone   *ZoneRegion          `json:"interiorZone,omitempty"`
	Tags           []string             `json:"tags,omitempty"`
	Notes          string               `json:"notes,omitempty"`
}

// BaseFloorSpec defines the L0 pure terrain floor for a Schema v2 MapTemplate.
type BaseFloorSpec struct {
	Asset      string  `json:"asset"`
	TileMeters float64 `json:"tileMeters"`
	IsFullMap  bool    `json:"isFullMap,omitempty"`
}

// RoomFramePlacement stamps a reusable RoomShellDef onto a 90m×90m battlefield.
type RoomFramePlacement struct {
	ID      string  `json:"id"`
	ShellID string  `json:"shellId"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	RotDeg  float64 `json:"rotDeg,omitempty"`
}

// SceneEntity binds visual, physics, lighting, animation, and zone tags on one standalone object.
type SceneEntity struct {
	ID            string   `json:"id"`
	PrefabID      string   `json:"prefabId"`
	X             float64  `json:"x"`
	Y             float64  `json:"y"`
	W             float64  `json:"w,omitempty"`
	H             float64  `json:"h,omitempty"`
	RotDeg        float64  `json:"rotDeg,omitempty"`
	Asset         string   `json:"asset,omitempty"`
	Layer         string   `json:"layer,omitempty"`
	HeightClass   string   `json:"heightClass,omitempty"`
	BlocksMove    *bool    `json:"blocksMove,omitempty"`
	BlocksBullets *bool    `json:"blocksBullets,omitempty"`
	BlocksBlast   *bool    `json:"blocksBlast,omitempty"`
	BlocksVision  *bool    `json:"blocksVision,omitempty"`
	CastsShadow   *bool    `json:"castsShadow,omitempty"`
	AnimKind      string   `json:"animKind,omitempty"`
	Tags          []string `json:"tags,omitempty"`
}

// ExpandedRoomFrame holds world-space colliders, door slots, container slots, and interior zone for one RoomFramePlacement.
type ExpandedRoomFrame struct {
	PlacementID    string
	ShellID        string
	Colliders      []ShellColliderDef
	DoorSlots      []ShellDoorSlot
	ContainerSlots []ShellContainerSlot
	InteriorZone   *ZoneRegion
}

func validateShapeGeometry(owner, shape string, x, y, w, h, cx, cy, r float64, pts []Vec2) error {
	switch shape {
	case "rect":
		if w <= 0 || h <= 0 {
			return fmt.Errorf("%s: rect requires positive w/h, got %vx%v", owner, w, h)
		}
	case "circle":
		if r <= 0 || math.IsNaN(r) || math.IsInf(r, 0) {
			return fmt.Errorf("%s: circle requires positive radius r, got %v", owner, r)
		}
	case "polygon":
		if len(pts) < 3 {
			return fmt.Errorf("%s: polygon requires at least 3 vertices, got %d", owner, len(pts))
		}
	default:
		return fmt.Errorf("%s: invalid shape %q (expected rect|circle|polygon)", owner, shape)
	}
	return nil
}

// ValidateZoneRegion validates a single ZoneRegion geometry and semantic tag list.
func ValidateZoneRegion(owner string, zr *ZoneRegion) error {
	if zr == nil {
		return nil
	}
	if strings.TrimSpace(zr.ID) == "" {
		return fmt.Errorf("%s: zone region missing id", owner)
	}
	if err := validateShapeGeometry(owner+" zone "+zr.ID, zr.Shape, zr.X, zr.Y, zr.W, zr.H, zr.CX, zr.CY, zr.R, zr.Points); err != nil {
		return err
	}
	for _, tg := range zr.Tags {
		if !ValidZoneTag(tg) {
			return fmt.Errorf("%s zone %s: unknown semantic tag %q", owner, zr.ID, tg)
		}
	}
	return nil
}

// ValidateRoomShell verifies all structural invariants for a RoomShellDef.
func ValidateRoomShell(sh *RoomShellDef) error {
	if sh == nil {
		return fmt.Errorf("nil room shell")
	}
	id := strings.TrimSpace(sh.ShellID)
	if !roomShellIDPattern.MatchString(id) {
		return fmt.Errorf("invalid shellId %q (use lowercase a-z, 0-9, _)", id)
	}
	if strings.TrimSpace(sh.Name) == "" {
		return fmt.Errorf("room shell %q missing name", id)
	}
	if sh.WorldW <= 0 || sh.WorldH <= 0 || math.IsNaN(sh.WorldW) || math.IsNaN(sh.WorldH) {
		return fmt.Errorf("room shell %q invalid world size %vx%v", id, sh.WorldW, sh.WorldH)
	}
	if sh.PxPerMeter < 0 || math.IsNaN(sh.PxPerMeter) {
		return fmt.Errorf("room shell %q invalid pxPerMeter %v", id, sh.PxPerMeter)
	}
	if strings.TrimSpace(sh.Visual.Asset) == "" {
		return fmt.Errorf("room shell %q missing visual.asset", id)
	}
	if sh.Roof.Mode != "" && sh.Roof.Mode != "none" && sh.Roof.Mode != "dark_room_fade" {
		return fmt.Errorf("room shell %q invalid roof.mode %q", id, sh.Roof.Mode)
	}
	if sh.Roof.Mode == "dark_room_fade" && strings.TrimSpace(sh.Roof.Asset) == "" {
		return fmt.Errorf("room shell %q dark_room_fade requires roof.asset", id)
	}
	for i := range sh.Colliders {
		c := &sh.Colliders[i]
		if strings.TrimSpace(c.ID) == "" {
			return fmt.Errorf("room shell %q collider[%d] missing id", id, i)
		}
		if err := validateShapeGeometry(fmt.Sprintf("room shell %s collider %s", id, c.ID), c.Shape, c.X, c.Y, c.W, c.H, c.CX, c.CY, c.R, c.Points); err != nil {
			return err
		}
		if c.Shape == "polygon" && !validColliderOutline(c.Points) {
			return fmt.Errorf("room shell %q collider %q must be convex and clockwise in screen coordinates", id, c.ID)
		}
		if !ValidHeightClass(c.HeightClass) {
			return fmt.Errorf("room shell %q collider %q invalid heightClass %q", id, c.ID, c.HeightClass)
		}
	}
	for i := range sh.DoorSlots {
		ds := &sh.DoorSlots[i]
		if strings.TrimSpace(ds.ID) == "" {
			return fmt.Errorf("room shell %q doorSlot[%d] missing id", id, i)
		}
		if ds.W <= 0 || ds.H <= 0 {
			return fmt.Errorf("room shell %q doorSlot %q invalid size %vx%v", id, ds.ID, ds.W, ds.H)
		}
	}
	for i := range sh.ContainerSlots {
		cs := &sh.ContainerSlots[i]
		if strings.TrimSpace(cs.ID) == "" {
			return fmt.Errorf("room shell %q containerSlot[%d] missing id", id, i)
		}
	}
	if sh.InteriorZone != nil {
		if err := ValidateZoneRegion("room shell "+id, sh.InteriorZone); err != nil {
			return err
		}
	}
	for _, tg := range sh.Tags {
		if !ValidZoneTag(tg) {
			return fmt.Errorf("room shell %q unknown tag %q", id, tg)
		}
	}
	return nil
}

// rotateLocalAroundCenter rotates a local point (px,py) inside (worldW,worldH) clockwise by rotDeg
// around the shell center, then shifts to world origin (plX, plY).
func transformShellPoint(px, py, worldW, worldH, plX, plY, rotDeg float64) (float64, float64) {
	if math.Abs(rotDeg) < 0.01 {
		return plX + px, plY + py
	}
	cx := worldW * 0.5
	cy := worldH * 0.5
	rad := rotDeg * math.Pi / 180.0
	cs := math.Cos(rad)
	sn := math.Sin(rad)
	dx := px - cx
	dy := py - cy
	rx := dx*cs - dy*sn
	ry := dx*sn + dy*cs
	return plX + cx + rx, plY + cy + ry
}

func rectToPolyWorld(x, y, w, h, worldW, worldH, plX, plY, rotDeg float64) []Vec2 {
	corners := [4]Vec2{{X: x, Y: y}, {X: x + w, Y: y}, {X: x + w, Y: y + h}, {X: x, Y: y + h}}
	out := make([]Vec2, 4)
	for i, c := range corners {
		wx, wy := transformShellPoint(c.X, c.Y, worldW, worldH, plX, plY, rotDeg)
		out[i] = Vec2{X: wx, Y: wy}
	}
	return out
}

// Buildings and room frames use the same clockwise leaf vertices. The axis-aligned
// bounds only narrow down collision candidates for a diagonal leaf.
func worldDoorSlot(id, device string, cx, cy, w, h, angle float64) ShellDoorSlot {
	angle = normDeg360(angle)
	bw, bh := rotateAABBExtents(w, h, angle)
	d := ShellDoorSlot{ID: id, DefaultDevice: device, X: cx - bw/2, Y: cy - bh/2, W: bw, H: bh, RotDeg: angle}
	if math.Abs(math.Remainder(angle, 90)) > .001 {
		hw, hh := w/2, h/2
		d.Points = []Vec2{{-hw, -hh}, {hw, -hh}, {hw, hh}, {-hw, hh}}
		for i, p := range d.Points {
			dx, dy := rotateVecCW(p.X, p.Y, angle)
			d.Points[i] = Vec2{X: cx + dx, Y: cy + dy}
		}
	}
	return d
}

// ExpandRoomFrame transforms a RoomShellDef into world coordinates for a single RoomFramePlacement.
// Pure function: never mutates shell or pl.
func ExpandRoomFrame(shell RoomShellDef, pl RoomFramePlacement) ExpandedRoomFrame {
	out := ExpandedRoomFrame{
		PlacementID: pl.ID,
		ShellID:     pl.ShellID,
	}
	prefix := pl.ID + "_"
	rotated := math.Abs(pl.RotDeg) >= 0.01

	for _, c := range shell.Colliders {
		cp := c
		cp.ID = prefix + c.ID
		switch c.Shape {
		case "rect":
			if rotated {
				cp.Shape = "polygon"
				cp.Points = rectToPolyWorld(c.X, c.Y, c.W, c.H, shell.WorldW, shell.WorldH, pl.X, pl.Y, pl.RotDeg)
				cp.X, cp.Y, cp.W, cp.H = 0, 0, 0, 0
			} else {
				cp.X = pl.X + c.X
				cp.Y = pl.Y + c.Y
			}
		case "circle":
			cp.CX, cp.CY = transformShellPoint(c.CX, c.CY, shell.WorldW, shell.WorldH, pl.X, pl.Y, pl.RotDeg)
		case "polygon":
			pts := make([]Vec2, len(c.Points))
			for i, pt := range c.Points {
				wx, wy := transformShellPoint(pt.X, pt.Y, shell.WorldW, shell.WorldH, pl.X, pl.Y, pl.RotDeg)
				pts[i] = Vec2{X: wx, Y: wy}
			}
			cp.Points = pts
		}
		out.Colliders = append(out.Colliders, cp)
	}

	for _, ds := range shell.DoorSlots {
		cx, cy := transformShellPoint(ds.X+ds.W*0.5, ds.Y+ds.H*0.5, shell.WorldW, shell.WorldH, pl.X, pl.Y, pl.RotDeg)
		out.DoorSlots = append(out.DoorSlots, worldDoorSlot(prefix+ds.ID, ds.DefaultDevice, cx, cy, ds.W, ds.H, pl.RotDeg+ds.RotDeg))
	}

	for _, cs := range shell.ContainerSlots {
		wx, wy := transformShellPoint(cs.X, cs.Y, shell.WorldW, shell.WorldH, pl.X, pl.Y, pl.RotDeg)
		out.ContainerSlots = append(out.ContainerSlots, ShellContainerSlot{
			ID:          prefix + cs.ID,
			X:           wx,
			Y:           wy,
			RotDeg:      math.Mod(math.Mod(pl.RotDeg+cs.RotDeg, 360)+360, 360),
			AllowedTags: append([]string(nil), cs.AllowedTags...),
		})
	}

	if shell.InteriorZone != nil {
		iz := *shell.InteriorZone
		iz.ID = prefix + shell.InteriorZone.ID
		iz.Tags = append([]string(nil), shell.InteriorZone.Tags...)
		switch iz.Shape {
		case "rect":
			if rotated {
				iz.Shape = "polygon"
				iz.Points = rectToPolyWorld(iz.X, iz.Y, iz.W, iz.H, shell.WorldW, shell.WorldH, pl.X, pl.Y, pl.RotDeg)
				iz.X, iz.Y, iz.W, iz.H = 0, 0, 0, 0
			} else {
				iz.X = pl.X + iz.X
				iz.Y = pl.Y + iz.Y
			}
		case "circle":
			iz.CX, iz.CY = transformShellPoint(iz.CX, iz.CY, shell.WorldW, shell.WorldH, pl.X, pl.Y, pl.RotDeg)
		case "polygon":
			pts := make([]Vec2, len(iz.Points))
			for i, pt := range iz.Points {
				wx, wy := transformShellPoint(pt.X, pt.Y, shell.WorldW, shell.WorldH, pl.X, pl.Y, pl.RotDeg)
				pts[i] = Vec2{X: wx, Y: wy}
			}
			iz.Points = pts
		}
		out.InteriorZone = &iz
	}
	return out
}

// ShellColliderBoundingRect approximates a collider (including polygons and circles) as an AABB RectObstacle
// for legacy axis-aligned physics/LOS caches while preserving exact height/block metadata.
func ShellColliderBoundingRect(c ShellColliderDef) RectObstacle {
	kind := "wall"
	if c.HeightClass == "low" {
		kind = "cover"
	} else if c.Shape == "circle" || c.IsPillar {
		kind = "pillar"
	}
	var x0, y0, x1, y1 float64
	switch c.Shape {
	case "rect":
		x0, y0, x1, y1 = c.X, c.Y, c.X+c.W, c.Y+c.H
	case "circle":
		x0, y0, x1, y1 = c.CX-c.R, c.CY-c.R, c.CX+c.R, c.CY+c.R
	case "polygon":
		if len(c.Points) > 0 {
			x0, x1 = c.Points[0].X, c.Points[0].X
			y0, y1 = c.Points[0].Y, c.Points[0].Y
			for _, pt := range c.Points[1:] {
				if pt.X < x0 {
					x0 = pt.X
				}
				if pt.X > x1 {
					x1 = pt.X
				}
				if pt.Y < y0 {
					y0 = pt.Y
				}
				if pt.Y > y1 {
					y1 = pt.Y
				}
			}
		}
	}
	style := "room_shell_wall"
	if c.HeightClass == "low" {
		style = "room_shell_cover"
	} else if kind == "pillar" {
		style = "room_shell_pillar"
	}
	return RectObstacle{
		ID:    c.ID,
		Kind:  kind,
		Style: style,
		X:     x0,
		Y:     y0,
		W:     math.Max(0, x1-x0),
		H:     math.Max(0, y1-y0),
	}
}

func loadRoomShells(dataDir string, gd *GameData) error {
	dir := filepath.Join(dataDir, "room_shells")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read room_shells dir: %w", err)
	}
	var files []string
	for _, ent := range entries {
		if !ent.IsDir() && strings.HasSuffix(ent.Name(), ".json") {
			files = append(files, ent.Name())
		}
	}
	sort.Strings(files)
	gd.RoomShells = make([]*RoomShellDef, 0, len(files))
	for _, name := range files {
		full := filepath.Join(dir, name)
		var sh RoomShellDef
		if err := readJSON(full, &sh); err != nil {
			return fmt.Errorf("load %s: %w", full, err)
		}
		stem := strings.TrimSuffix(name, ".json")
		if sh.ShellID != stem {
			return fmt.Errorf("room shell file %s has mismatched shellId %q", name, sh.ShellID)
		}
		if err := ValidateRoomShell(&sh); err != nil {
			return err
		}
		if _, dup := gd.RoomShellsByID[sh.ShellID]; dup {
			return fmt.Errorf("duplicate room shellId %q", sh.ShellID)
		}
		cp := sh
		gd.RoomShells = append(gd.RoomShells, &cp)
		gd.RoomShellsByID[sh.ShellID] = &cp
	}
	return nil
}

// SaveRoomShell validates and atomically writes a RoomShellDef JSON file under <dataDir>/room_shells/.
func SaveRoomShell(dataDir string, sh *RoomShellDef) error {
	if err := ValidateRoomShell(sh); err != nil {
		return err
	}
	dir := filepath.Join(dataDir, "room_shells")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create room_shells dir: %w", err)
	}
	return WriteJSONFileAtomic(filepath.Join(dir, sh.ShellID+".json"), sh)
}
