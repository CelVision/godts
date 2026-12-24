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

// PrefabPxPerMeter is the canonical pixel density for L1-L3 prefab assets.
const PrefabPxPerMeter = 32.0

// PrefabActorRadiusM mirrors engine.ActorRadius (verified by engine parity test).
const PrefabActorRadiusM = 0.45

// PrefabMinDoorClearWidthM enforces >= 2x actor diameter + navigation margin.
const PrefabMinDoorClearWidthM = PrefabActorRadiusM*4.0 + 0.40

var prefabIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)

// ValidAtomCategories enumerates allowed L1 atom categories.
var ValidAtomCategories = map[string]bool{
	"tile":      true,
	"wall":      true,
	"door":      true,
	"window":    true,
	"container": true,
	"furniture": true,
	"lamp":      true,
	"tree":      true,
	"cover":     true,
	"pillar":    true,
	"device":    true,
}

// AtomVisualSpec describes display textures and rendering tier for an L1 atom.
type AtomVisualSpec struct {
	Asset       string  `json:"asset"`
	OpenAsset   string  `json:"openAsset,omitempty"`
	ActiveAsset string  `json:"activeAsset,omitempty"`
	Layer       string  `json:"layer,omitempty"` // "L0" | "L1" | "L2" | "L3" | "L4"
	PxPerM      float64 `json:"pxPerM,omitempty"`
}

// AtomPhysicsSpec describes local-space collision geometry centered at (0,0).
type AtomPhysicsSpec struct {
	Shape         string  `json:"shape"` // "none" | "rect" | "circle" | "polygon"
	HeightClass   string  `json:"heightClass,omitempty"`
	BlocksMove    bool    `json:"blocksMove"`
	BlocksBullets bool    `json:"blocksBullets"`
	BlocksBlast   bool    `json:"blocksBlast"`
	W             float64 `json:"w,omitempty"`
	H             float64 `json:"h,omitempty"`
	R             float64 `json:"r,omitempty"`
	Points        []Vec2  `json:"points,omitempty"`
}

// AtomLightingSpec describes occlusion, shadow casting, and optional light emission.
type AtomLightingSpec struct {
	BlocksVision bool    `json:"blocksVision"`
	CastsShadow  bool    `json:"castsShadow"`
	Opacity      float64 `json:"opacity,omitempty"`
	LightRadiusM float64 `json:"lightRadiusM,omitempty"`
	LightColor   string  `json:"lightColor,omitempty"`
}

// AtomDef is an L1 atomic prefab under server/data/prefabs/atoms/<atomId>.json.
type AtomDef struct {
	AtomID   string           `json:"atomId"`
	Name     string           `json:"name"`
	Category string           `json:"category"`
	WorldW   float64          `json:"worldW"`
	WorldH   float64          `json:"worldH"`
	Visual   AtomVisualSpec   `json:"visual"`
	Physics  AtomPhysicsSpec  `json:"physics"`
	Lighting AtomLightingSpec `json:"lighting"`
	Device   *DeviceDef       `json:"device,omitempty"`
	Zones    []string         `json:"zones,omitempty"`
}

// RoomPartPlacement stamps one L1 atom centered at (X, Y) in L2 room local coordinates.
type RoomPartPlacement struct {
	ID     string  `json:"id"`
	AtomID string  `json:"atomId"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	RotDeg float64 `json:"rotDeg,omitempty"`
}

// RoomContainerSlot declares a semantic container mount inside an L2 room.
type RoomContainerSlot struct {
	ID            string  `json:"id"`
	X             float64 `json:"x"`
	Y             float64 `json:"y"`
	RotDeg        float64 `json:"rotDeg,omitempty"`
	LootRole      string  `json:"lootRole"`
	DefaultAtomID string  `json:"defaultAtomId,omitempty"`
}

// RoomDef is an L2 single-room prefab under server/data/prefabs/rooms/<roomId>.json.
type RoomDef struct {
	RoomID         string              `json:"roomId"`
	Name           string              `json:"name"`
	GridW          float64             `json:"gridW"`
	GridH          float64             `json:"gridH"`
	FloorTileID    string              `json:"floorTileId,omitempty"`
	Parts          []RoomPartPlacement `json:"parts,omitempty"`
	ContainerSlots []RoomContainerSlot `json:"containerSlots,omitempty"`
	InteriorZone   *ZoneRegion         `json:"interiorZone,omitempty"`
	Roof           RoofSpec            `json:"roof,omitempty"`
	Notes          string              `json:"notes,omitempty"`
}

// BuildingRoomPlacement stamps one L2 room into an L3 building at top-left (X, Y) with 90-deg snapped RotDeg.
type BuildingRoomPlacement struct {
	ID     string  `json:"id"`
	RoomID string  `json:"roomId"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	RotDeg int     `json:"rotDeg,omitempty"`
}

// BuildingSkinSpec configures an optional L3 composite skin texture gated by IoU.
type BuildingSkinSpec struct {
	Enabled  bool    `json:"enabled"`
	Asset    string  `json:"asset,omitempty"`
	IoUScore float64 `json:"iouScore,omitempty"`
}

// BuildingDef is an L3 building prefab under server/data/prefabs/buildings/<buildingId>.json.
type BuildingDef struct {
	BuildingID   string                  `json:"buildingId"`
	Name         string                  `json:"name"`
	WorldW       float64                 `json:"worldW"`
	WorldH       float64                 `json:"worldH"`
	Rooms        []BuildingRoomPlacement `json:"rooms"`
	Extras       []RoomPartPlacement     `json:"extras,omitempty"`
	RoofGroup    RoofSpec                `json:"roofGroup,omitempty"`
	BuildingSkin BuildingSkinSpec        `json:"buildingSkin,omitempty"`
	Notes        string                  `json:"notes,omitempty"`
}

// BuildingPlacement stamps an L3 building into an L4 MapTemplate with 90-degree snapped rotation.
type BuildingPlacement struct {
	ID         string  `json:"id"`
	BuildingID string  `json:"buildingId"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	RotDeg     int     `json:"rotDeg,omitempty"`
}

// OutdoorEntityPlacement stamps a standalone outdoor L1 atom into an L4 MapTemplate.
type OutdoorEntityPlacement struct {
	ID          string   `json:"id"`
	ShadowGroup string   `json:"shadowGroup,omitempty"`
	AtomID      string   `json:"atomId"`
	X           float64  `json:"x"`
	Y           float64  `json:"y"`
	RotDeg      float64  `json:"rotDeg,omitempty"`
	Tags        []string `json:"tags,omitempty"`
}

// PrefabCatalog stores validated L1-L3 prefab definitions indexed by ID.
type PrefabCatalog struct {
	Atoms     map[string]*AtomDef
	Rooms     map[string]*RoomDef
	Buildings map[string]*BuildingDef
}

// ExpandedVisualPart represents one resolved world-space visual sprite emitted by ExpandBuilding.
type ExpandedVisualPart struct {
	PathID string
	AtomID string
	Layer  string
	Asset  string
	X      float64 // center X in world meters
	Y      float64 // center Y in world meters
	W      float64
	H      float64
	RotDeg float64
}

// ExpandedBuilding contains world-space geometry expanded from L3 -> L2 -> L1 with hierarchical path IDs.
type ExpandedBuilding struct {
	BuildingID     string
	PlacementID    string
	Obstacles      []ShellColliderDef
	Doors          []ShellDoorSlot
	ContainerSlots []RoomContainerSlot
	InteriorZones  []ZoneRegion
	VisualParts    []ExpandedVisualPart
}

func isRightAngle(deg int) bool {
	m := ((deg % 360) + 360) % 360
	return m == 0 || m == 90 || m == 180 || m == 270
}

func normDeg360(deg float64) float64 {
	return math.Mod(math.Mod(deg, 360)+360, 360)
}

func rotateVecCW(dx, dy, deg float64) (float64, float64) {
	if math.Abs(deg) < 0.01 {
		return dx, dy
	}
	rad := deg * math.Pi / 180.0
	cs, sn := math.Cos(rad), math.Sin(rad)
	return dx*cs - dy*sn, dx*sn + dy*cs
}

func rotateAABBExtents(w, h, deg float64) (float64, float64) {
	rad := math.Abs(deg) * math.Pi / 180.0
	cs, sn := math.Abs(math.Cos(rad)), math.Abs(math.Sin(rad))
	return w*cs + h*sn, w*sn + h*cs
}

// ValidateAtomDef checks all invariants on an L1 atom definition.
func ValidateAtomDef(a *AtomDef) error {
	if a == nil {
		return fmt.Errorf("nil atom definition")
	}
	if !prefabIDPattern.MatchString(a.AtomID) {
		return fmt.Errorf("invalid atomId %q", a.AtomID)
	}
	if strings.TrimSpace(a.Name) == "" {
		return fmt.Errorf("atom %q missing name", a.AtomID)
	}
	if !ValidAtomCategories[a.Category] {
		return fmt.Errorf("atom %q invalid category %q", a.AtomID, a.Category)
	}
	if a.WorldW <= 0 || a.WorldH <= 0 || math.IsNaN(a.WorldW) || math.IsNaN(a.WorldH) {
		return fmt.Errorf("atom %q invalid world dims %vx%v", a.AtomID, a.WorldW, a.WorldH)
	}
	if strings.TrimSpace(a.Visual.Asset) == "" {
		return fmt.Errorf("atom %q missing visual.asset", a.AtomID)
	}
	if a.Visual.PxPerM < 0 || math.IsNaN(a.Visual.PxPerM) {
		return fmt.Errorf("atom %q invalid visual.pxPerM %v", a.AtomID, a.Visual.PxPerM)
	}
	if a.Physics.Shape == "" {
		a.Physics.Shape = "none"
	}
	switch a.Physics.Shape {
	case "none":
	case "rect":
		if a.Physics.W <= 0 || a.Physics.H <= 0 {
			return fmt.Errorf("atom %q rect physics requires positive w/h", a.AtomID)
		}
	case "circle":
		if a.Physics.R <= 0 {
			return fmt.Errorf("atom %q circle physics requires positive r", a.AtomID)
		}
	case "polygon":
		if !validColliderOutline(a.Physics.Points) {
			return fmt.Errorf("atom %q polygon must be convex and clockwise in screen coordinates", a.AtomID)
		}
	default:
		return fmt.Errorf("atom %q invalid physics shape %q", a.AtomID, a.Physics.Shape)
	}
	if a.Physics.Shape != "none" && a.Physics.HeightClass != "" && !ValidHeightClass(a.Physics.HeightClass) {
		return fmt.Errorf("atom %q invalid heightClass %q", a.AtomID, a.Physics.HeightClass)
	}
	for _, tg := range a.Zones {
		if !ValidZoneTag(tg) {
			return fmt.Errorf("atom %q unknown zone tag %q", a.AtomID, tg)
		}
	}
	return nil
}

// ValidateRoomDef verifies an L2 room references only valid L1 atoms, meets door clearance,
// and keeps container slots cleanly inside the room away from blocking wall atoms.
func ValidateRoomDef(r *RoomDef, atoms map[string]*AtomDef) error {
	if r == nil {
		return fmt.Errorf("nil room definition")
	}
	if !prefabIDPattern.MatchString(r.RoomID) {
		return fmt.Errorf("invalid roomId %q", r.RoomID)
	}
	if strings.TrimSpace(r.Name) == "" {
		return fmt.Errorf("room %q missing name", r.RoomID)
	}
	if r.GridW <= 0 || r.GridH <= 0 || math.IsNaN(r.GridW) || math.IsNaN(r.GridH) {
		return fmt.Errorf("room %q invalid grid dims %vx%v", r.RoomID, r.GridW, r.GridH)
	}
	if r.FloorTileID != "" {
		fl, ok := atoms[r.FloorTileID]
		if !ok || fl.Category != "tile" {
			return fmt.Errorf("room %q floorTileId %q does not reference a valid tile atom", r.RoomID, r.FloorTileID)
		}
	}
	if r.Roof.Mode != "" && r.Roof.Mode != "none" && r.Roof.Mode != "dark_room_fade" {
		return fmt.Errorf("room %q invalid roof.mode %q", r.RoomID, r.Roof.Mode)
	}
	if r.Roof.Mode == "dark_room_fade" && strings.TrimSpace(r.Roof.Asset) == "" {
		return fmt.Errorf("room %q dark_room_fade requires roof.asset", r.RoomID)
	}

	type wallOBB struct{ cx, cy, hw, hh, rotDeg float64 }
	var blockingBoxes []wallOBB
	seenParts := make(map[string]bool, len(r.Parts))
	for _, p := range r.Parts {
		if strings.TrimSpace(p.ID) == "" || seenParts[p.ID] {
			return fmt.Errorf("room %q invalid or duplicate part id %q", r.RoomID, p.ID)
		}
		seenParts[p.ID] = true
		atom, ok := atoms[p.AtomID]
		if !ok {
			return fmt.Errorf("room %q part %q references unknown atom %q", r.RoomID, p.ID, p.AtomID)
		}
		if atom.Category == "door" {
			clearSpan := math.Max(atom.WorldW, atom.WorldH)
			if clearSpan+1e-6 < PrefabMinDoorClearWidthM {
				return fmt.Errorf("room %q door %q width %.2fm < min %.2fm", r.RoomID, p.ID, clearSpan, PrefabMinDoorClearWidthM)
			}
		}
		if atom.Physics.BlocksMove && (atom.Category == "wall" || atom.Category == "window" || atom.Category == "door") {
			bw, bh := atom.WorldW, atom.WorldH
			if atom.Physics.Shape == "rect" {
				bw, bh = atom.Physics.W, atom.Physics.H
			}
			blockingBoxes = append(blockingBoxes, wallOBB{
				cx:     p.X,
				cy:     p.Y,
				hw:     bw * 0.5,
				hh:     bh * 0.5,
				rotDeg: p.RotDeg,
			})
		}
	}

	const slotEps = 0.01
	const slotPad = 0.25
	seenSlots := make(map[string]bool, len(r.ContainerSlots))
	for _, cs := range r.ContainerSlots {
		if strings.TrimSpace(cs.ID) == "" || seenSlots[cs.ID] {
			return fmt.Errorf("room %q invalid or duplicate containerSlot id %q", r.RoomID, cs.ID)
		}
		seenSlots[cs.ID] = true
		if strings.TrimSpace(cs.LootRole) == "" {
			return fmt.Errorf("room %q containerSlot %q missing lootRole", r.RoomID, cs.ID)
		}
		if cs.DefaultAtomID != "" {
			if _, ok := atoms[cs.DefaultAtomID]; !ok {
				return fmt.Errorf("room %q containerSlot %q unknown defaultAtomId %q", r.RoomID, cs.ID, cs.DefaultAtomID)
			}
		}
		if cs.X < -slotEps || cs.Y < -slotEps || cs.X > r.GridW+slotEps || cs.Y > r.GridH+slotEps {
			return fmt.Errorf("room %q containerSlot %q out of room bounds (%v,%v)", r.RoomID, cs.ID, cs.X, cs.Y)
		}
		for _, wb := range blockingBoxes {
			lx, ly := rotateVecCW(cs.X-wb.cx, cs.Y-wb.cy, -wb.rotDeg)
			if math.Abs(lx) < wb.hw+slotPad && math.Abs(ly) < wb.hh+slotPad {
				return fmt.Errorf("room %q containerSlot %q overlaps blocking wall/door zone at (%.2f,%.2f)", r.RoomID, cs.ID, cs.X, cs.Y)
			}
		}
	}

	if r.InteriorZone != nil {
		if err := ValidateZoneRegion("room "+r.RoomID, r.InteriorZone); err != nil {
			return err
		}
	}
	return nil
}

// ValidateBuildingDef enforces Rule #1 (>=1 L2 room), 90-deg snapped room rotations,
// valid L1 extras, and IoU gating on optional L3 building skins.
func ValidateBuildingDef(b *BuildingDef, rooms map[string]*RoomDef, atoms map[string]*AtomDef) error {
	if b == nil {
		return fmt.Errorf("nil building definition")
	}
	if !prefabIDPattern.MatchString(b.BuildingID) {
		return fmt.Errorf("invalid buildingId %q", b.BuildingID)
	}
	if strings.TrimSpace(b.Name) == "" {
		return fmt.Errorf("building %q missing name", b.BuildingID)
	}
	if b.WorldW <= 0 || b.WorldH <= 0 || math.IsNaN(b.WorldW) || math.IsNaN(b.WorldH) {
		return fmt.Errorf("building %q invalid world dims %vx%v", b.BuildingID, b.WorldW, b.WorldH)
	}
	if len(b.Rooms) == 0 {
		return fmt.Errorf("building %q must contain at least 1 L2 room", b.BuildingID)
	}
	seenRooms := make(map[string]bool, len(b.Rooms))
	const eps = 0.05
	for _, rp := range b.Rooms {
		if strings.TrimSpace(rp.ID) == "" || seenRooms[rp.ID] {
			return fmt.Errorf("building %q invalid or duplicate room placement id %q", b.BuildingID, rp.ID)
		}
		seenRooms[rp.ID] = true
		if !isRightAngle(rp.RotDeg) {
			return fmt.Errorf("building %q room placement %q rotDeg %d must be multiple of 90", b.BuildingID, rp.ID, rp.RotDeg)
		}
		rm, ok := rooms[rp.RoomID]
		if !ok {
			return fmt.Errorf("building %q room placement %q references unknown room %q", b.BuildingID, rp.ID, rp.RoomID)
		}
		rw, rh := rm.GridW, rm.GridH
		m := ((rp.RotDeg % 360) + 360) % 360
		if m == 90 || m == 270 {
			rw, rh = rm.GridH, rm.GridW
		}
		if rp.X < -eps || rp.Y < -eps || rp.X+rw > b.WorldW+eps || rp.Y+rh > b.WorldH+eps {
			return fmt.Errorf("building %q room placement %q exceeds bounds (%.2f,%.2f + %.2fx%.2f > %.2fx%.2f)",
				b.BuildingID, rp.ID, rp.X, rp.Y, rw, rh, b.WorldW, b.WorldH)
		}
	}
	for _, ex := range b.Extras {
		if strings.TrimSpace(ex.ID) == "" {
			return fmt.Errorf("building %q extra missing id", b.BuildingID)
		}
		if _, ok := atoms[ex.AtomID]; !ok {
			return fmt.Errorf("building %q extra %q references unknown atom %q", b.BuildingID, ex.ID, ex.AtomID)
		}
	}
	if b.BuildingSkin.Enabled {
		if strings.TrimSpace(b.BuildingSkin.Asset) == "" {
			return fmt.Errorf("building %q enabled buildingSkin requires asset path", b.BuildingID)
		}
		if b.BuildingSkin.IoUScore < 0.80 {
			return fmt.Errorf("building %q buildingSkin iouScore %.2f < 0.80 gate", b.BuildingID, b.BuildingSkin.IoUScore)
		}
	}
	return nil
}

// ExpandBuilding recursively expands an L3 building placement (L3 -> L2 -> L1) into world coordinates
// with hierarchical path IDs (placementID/roomPlacementID/partID). Pure function.
func ExpandBuilding(cat *PrefabCatalog, placementID, buildingID string, worldX, worldY float64, rotDeg int) (*ExpandedBuilding, error) {
	if cat == nil {
		return nil, fmt.Errorf("nil prefab catalog")
	}
	if !isRightAngle(rotDeg) {
		return nil, fmt.Errorf("building placement %q rotDeg %d must be multiple of 90", placementID, rotDeg)
	}
	bld, ok := cat.Buildings[buildingID]
	if !ok {
		return nil, fmt.Errorf("unknown buildingId %q", buildingID)
	}
	out := &ExpandedBuilding{
		BuildingID:  buildingID,
		PlacementID: placementID,
	}

	bCX, bCY := bld.WorldW*0.5, bld.WorldH*0.5
	toWorld := func(bx, by float64) (float64, float64) {
		rx, ry := rotateVecCW(bx-bCX, by-bCY, float64(rotDeg))
		return worldX + bCX + rx, worldY + bCY + ry
	}
	emitPart := func(pathID string, atom *AtomDef, bx, by, totalRot float64) {
		wx, wy := toWorld(bx, by)
		out.VisualParts = append(out.VisualParts, ExpandedVisualPart{
			PathID: pathID,
			AtomID: atom.AtomID,
			Layer:  atom.Visual.Layer,
			Asset:  atom.Visual.Asset,
			X:      wx,
			Y:      wy,
			W:      atom.WorldW,
			H:      atom.WorldH,
			RotDeg: normDeg360(totalRot),
		})
		if atom.Category == "door" {
			ew, eh := rotateAABBExtents(atom.WorldW, atom.WorldH, totalRot)
			var points []Vec2
			if math.Abs(math.Remainder(totalRot, 90)) > .001 {
				hw, hh := atom.WorldW*.5, atom.WorldH*.5
				points = []Vec2{{-hw, -hh}, {hw, -hh}, {hw, hh}, {-hw, hh}}
				for i, p := range points {
					dx, dy := rotateVecCW(p.X, p.Y, totalRot)
					points[i] = Vec2{X: wx + dx, Y: wy + dy}
				}
			}
			out.Doors = append(out.Doors, ShellDoorSlot{
				Points:        points,
				ID:            pathID,
				X:             wx - ew*0.5,
				Y:             wy - eh*0.5,
				W:             ew,
				H:             eh,
				RotDeg:        normDeg360(totalRot),
				DefaultDevice: atom.AtomID,
			})
			// Doors are interactive runtime barriers (DoorRuntime), never permanent static walls.
			return
		}
		if atom.Physics.Shape == "none" {
			return
		}
		col := ShellColliderDef{
			ID:            pathID,
			Shape:         atom.Physics.Shape,
			IsPillar:      atom.Category == "pillar",
			HeightClass:   atom.Physics.HeightClass,
			BlocksMove:    atom.Physics.BlocksMove,
			BlocksBullets: atom.Physics.BlocksBullets,
			BlocksBlast:   atom.Physics.BlocksBlast,
			BlocksVision:  atom.Lighting.BlocksVision,
			CastsShadow:   atom.Lighting.CastsShadow,
		}
		switch atom.Physics.Shape {
		case "rect":
			m := ((int(math.Round(totalRot)) % 360) + 360) % 360
			if math.Abs(totalRot-float64(int(math.Round(totalRot)))) < 0.01 && (m == 0 || m == 90 || m == 180 || m == 270) {
				rw, rh := atom.Physics.W, atom.Physics.H
				if m == 90 || m == 270 {
					rw, rh = rh, rw
				}
				col.X, col.Y, col.W, col.H = wx-rw*0.5, wy-rh*0.5, rw, rh
			} else {
				col.Shape = "polygon"
				hw, hh := atom.Physics.W*0.5, atom.Physics.H*0.5
				corners := [4]Vec2{{X: -hw, Y: -hh}, {X: hw, Y: -hh}, {X: hw, Y: hh}, {X: -hw, Y: hh}}
				col.Points = make([]Vec2, 4)
				for i, c := range corners {
					rx, ry := rotateVecCW(c.X, c.Y, totalRot)
					col.Points[i] = Vec2{X: wx + rx, Y: wy + ry}
				}
			}
		case "circle":
			col.CX, col.CY, col.R = wx, wy, atom.Physics.R
		case "polygon":
			col.Points = make([]Vec2, len(atom.Physics.Points))
			for i, pt := range atom.Physics.Points {
				rx, ry := rotateVecCW(pt.X, pt.Y, totalRot)
				col.Points[i] = Vec2{X: wx + rx, Y: wy + ry}
			}
		}
		out.Obstacles = append(out.Obstacles, col)
	}

	for _, rp := range bld.Rooms {
		rm, ok := cat.Rooms[rp.RoomID]
		if !ok {
			return nil, fmt.Errorf("building %q missing room %q", buildingID, rp.RoomID)
		}
		rw, rh := rm.GridW, rm.GridH
		m := ((rp.RotDeg % 360) + 360) % 360
		if m == 90 || m == 270 {
			rw, rh = rm.GridH, rm.GridW
		}
		rCX, rCY := rm.GridW*0.5, rm.GridH*0.5
		roomToBld := func(lx, ly float64) (float64, float64) {
			rx, ry := rotateVecCW(lx-rCX, ly-rCY, float64(rp.RotDeg))
			return rp.X + rw*0.5 + rx, rp.Y + rh*0.5 + ry
		}
		for _, pt := range rm.Parts {
			atom, ok := cat.Atoms[pt.AtomID]
			if !ok {
				return nil, fmt.Errorf("room %q missing atom %q", rm.RoomID, pt.AtomID)
			}
			bx, by := roomToBld(pt.X, pt.Y)
			emitPart(placementID+"/"+rp.ID+"/"+pt.ID, atom, bx, by, pt.RotDeg+float64(rp.RotDeg)+float64(rotDeg))
		}
		for _, cs := range rm.ContainerSlots {
			bx, by := roomToBld(cs.X, cs.Y)
			wx, wy := toWorld(bx, by)
			out.ContainerSlots = append(out.ContainerSlots, RoomContainerSlot{
				ID:            placementID + "/" + rp.ID + "/" + cs.ID,
				X:             wx,
				Y:             wy,
				RotDeg:        normDeg360(cs.RotDeg + float64(rp.RotDeg) + float64(rotDeg)),
				LootRole:      cs.LootRole,
				DefaultAtomID: cs.DefaultAtomID,
			})
		}
		if rm.InteriorZone != nil {
			iz := *rm.InteriorZone
			iz.ID = placementID + "/" + rp.ID + "/" + rm.InteriorZone.ID
			iz.Tags = append([]string(nil), rm.InteriorZone.Tags...)
			if iz.Shape == "rect" && (rp.RotDeg%360 != 0 || rotDeg%360 != 0) {
				iz.Shape = "polygon"
				pts := [4]Vec2{
					{X: rm.InteriorZone.X, Y: rm.InteriorZone.Y},
					{X: rm.InteriorZone.X + rm.InteriorZone.W, Y: rm.InteriorZone.Y},
					{X: rm.InteriorZone.X + rm.InteriorZone.W, Y: rm.InteriorZone.Y + rm.InteriorZone.H},
					{X: rm.InteriorZone.X, Y: rm.InteriorZone.Y + rm.InteriorZone.H},
				}
				iz.Points = make([]Vec2, 4)
				for i, p := range pts {
					bx, by := roomToBld(p.X, p.Y)
					wx, wy := toWorld(bx, by)
					iz.Points[i] = Vec2{X: wx, Y: wy}
				}
				iz.X, iz.Y, iz.W, iz.H = 0, 0, 0, 0
			} else if iz.Shape == "rect" {
				bx0, by0 := roomToBld(iz.X, iz.Y)
				iz.X, iz.Y = toWorld(bx0, by0)
			} else if iz.Shape == "circle" {
				bx, by := roomToBld(iz.CX, iz.CY)
				iz.CX, iz.CY = toWorld(bx, by)
			} else if iz.Shape == "polygon" {
				iz.Points = make([]Vec2, len(rm.InteriorZone.Points))
				for i, p := range rm.InteriorZone.Points {
					bx, by := roomToBld(p.X, p.Y)
					wx, wy := toWorld(bx, by)
					iz.Points[i] = Vec2{X: wx, Y: wy}
				}
			}
			out.InteriorZones = append(out.InteriorZones, iz)
		}
	}
	for _, ex := range bld.Extras {
		atom, ok := cat.Atoms[ex.AtomID]
		if !ok {
			return nil, fmt.Errorf("building %q extra missing atom %q", buildingID, ex.AtomID)
		}
		emitPart(placementID+"/extras/"+ex.ID, atom, ex.X, ex.Y, ex.RotDeg+float64(rotDeg))
	}
	return out, nil
}

// ExpandOutdoorEntity converts one L4 OutdoorEntityPlacement into optional collider, bush, and visual records.
func ExpandOutdoorEntity(cat *PrefabCatalog, oe OutdoorEntityPlacement) (*ShellColliderDef, *RectObstacle, *ExpandedVisualPart, error) {
	if cat == nil {
		return nil, nil, nil, fmt.Errorf("nil prefab catalog")
	}
	atom, ok := cat.Atoms[oe.AtomID]
	if !ok {
		return nil, nil, nil, fmt.Errorf("outdoor entity %q references unknown atom %q", oe.ID, oe.AtomID)
	}
	vp := &ExpandedVisualPart{
		PathID: oe.ID,
		AtomID: atom.AtomID,
		Layer:  atom.Visual.Layer,
		Asset:  atom.Visual.Asset,
		X:      oe.X,
		Y:      oe.Y,
		W:      atom.WorldW,
		H:      atom.WorldH,
		RotDeg: normDeg360(oe.RotDeg),
	}
	if atom.Category == "tree" && atom.Visual.Layer == "L4" {
		// Tall overhead canopies (Rule #17) fade smoothly when overlapped instead of acting as stealth grass bushes.
		return nil, nil, vp, nil
	}
	// L2 also contains passable decorations such as the torii and rowboat.
	if atom.Category == "tree" || (atom.Category == "cover" && atom.Visual.Layer == "L3" && !atom.Physics.BlocksMove) {
		ew, eh := rotateAABBExtents(atom.WorldW, atom.WorldH, oe.RotDeg)
		return nil, &RectObstacle{
			ID:    oe.ID,
			Kind:  "bush",
			Style: "v2_bush",
			X:     oe.X - ew*0.5,
			Y:     oe.Y - eh*0.5,
			W:     ew,
			H:     eh,
		}, vp, nil
	}
	if atom.Physics.Shape == "none" || !atom.Physics.BlocksMove {
		return nil, nil, vp, nil
	}
	col := &ShellColliderDef{
		ID:            oe.ID,
		Shape:         atom.Physics.Shape,
		IsPillar:      atom.Category == "pillar",
		HeightClass:   atom.Physics.HeightClass,
		BlocksMove:    atom.Physics.BlocksMove,
		BlocksBullets: atom.Physics.BlocksBullets,
		BlocksBlast:   atom.Physics.BlocksBlast,
		BlocksVision:  atom.Lighting.BlocksVision,
		CastsShadow:   atom.Lighting.CastsShadow,
	}
	switch atom.Physics.Shape {
	case "rect":
		m := ((int(math.Round(oe.RotDeg)) % 360) + 360) % 360
		if math.Abs(oe.RotDeg-float64(int(math.Round(oe.RotDeg)))) < 0.01 && (m == 0 || m == 90 || m == 180 || m == 270) {
			rw, rh := atom.Physics.W, atom.Physics.H
			if m == 90 || m == 270 {
				rw, rh = rh, rw
			}
			col.X, col.Y, col.W, col.H = oe.X-rw*0.5, oe.Y-rh*0.5, rw, rh
		} else {
			col.Shape = "polygon"
			hw, hh := atom.Physics.W*0.5, atom.Physics.H*0.5
			corners := [4]Vec2{{X: -hw, Y: -hh}, {X: hw, Y: -hh}, {X: hw, Y: hh}, {X: -hw, Y: hh}}
			col.Points = make([]Vec2, 4)
			for i, c := range corners {
				rx, ry := rotateVecCW(c.X, c.Y, oe.RotDeg)
				col.Points[i] = Vec2{X: oe.X + rx, Y: oe.Y + ry}
			}
		}
	case "circle":
		col.CX, col.CY, col.R = oe.X, oe.Y, atom.Physics.R
	case "polygon":
		col.Points = make([]Vec2, len(atom.Physics.Points))
		for i, pt := range atom.Physics.Points {
			rx, ry := rotateVecCW(pt.X, pt.Y, oe.RotDeg)
			col.Points[i] = Vec2{X: oe.X + rx, Y: oe.Y + ry}
		}
	}
	return col, nil, vp, nil
}

func loadJSONDir[T any](dir string, onItem func(stem string, v *T) error) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)
	for _, fn := range files {
		var val T
		if err := readJSON(filepath.Join(dir, fn), &val); err != nil {
			return fmt.Errorf("load %s: %w", fn, err)
		}
		if err := onItem(strings.TrimSuffix(fn, ".json"), &val); err != nil {
			return fmt.Errorf("validate %s: %w", fn, err)
		}
	}
	return nil
}

func loadPrefabs(dataDir string, gd *GameData) error {
	root := filepath.Join(dataDir, "prefabs")
	if _, err := os.Stat(root); os.IsNotExist(err) {
		return nil
	}
	cat := &PrefabCatalog{
		Atoms:     make(map[string]*AtomDef),
		Rooms:     make(map[string]*RoomDef),
		Buildings: make(map[string]*BuildingDef),
	}
	if err := loadJSONDir(filepath.Join(root, "atoms"), func(stem string, a *AtomDef) error {
		if a.AtomID != stem {
			return fmt.Errorf("atomId %q != filename stem %q", a.AtomID, stem)
		}
		if err := ValidateAtomDef(a); err != nil {
			return err
		}
		cat.Atoms[a.AtomID] = a
		return nil
	}); err != nil {
		return fmt.Errorf("load prefab atoms: %w", err)
	}
	if err := loadJSONDir(filepath.Join(root, "rooms"), func(stem string, r *RoomDef) error {
		if r.RoomID != stem {
			return fmt.Errorf("roomId %q != filename stem %q", r.RoomID, stem)
		}
		if err := ValidateRoomDef(r, cat.Atoms); err != nil {
			return err
		}
		cat.Rooms[r.RoomID] = r
		return nil
	}); err != nil {
		return fmt.Errorf("load prefab rooms: %w", err)
	}
	if err := loadJSONDir(filepath.Join(root, "buildings"), func(stem string, b *BuildingDef) error {
		if b.BuildingID != stem {
			return fmt.Errorf("buildingId %q != filename stem %q", b.BuildingID, stem)
		}
		if err := ValidateBuildingDef(b, cat.Rooms, cat.Atoms); err != nil {
			return err
		}
		cat.Buildings[b.BuildingID] = b
		return nil
	}); err != nil {
		return fmt.Errorf("load prefab buildings: %w", err)
	}
	gd.Prefabs = cat
	return nil
}
