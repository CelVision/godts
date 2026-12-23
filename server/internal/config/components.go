package config

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

// ComponentColliderSpec declares physical blocking and terrain modifiers for non-container map components and devices.
type ComponentColliderSpec struct {
	Shape         string  `json:"shape"`                 // "none" | "rect" | "circle"
	HeightClass   string  `json:"heightClass,omitempty"` // "" | "low" | "high" | "glass" | "water_deep" | "water_wadeable"
	W             float64 `json:"w,omitempty"`
	H             float64 `json:"h,omitempty"`
	OffsetX       float64 `json:"offsetX,omitempty"`
	OffsetY       float64 `json:"offsetY,omitempty"`
	BlocksMove    bool    `json:"blocksMove,omitempty"`
	BlocksBullets bool    `json:"blocksBullets,omitempty"`
	BlocksVision  bool    `json:"blocksVision,omitempty"`
	BlocksBlast   bool    `json:"blocksBlast,omitempty"`
	ToggleOnOpen  bool    `json:"toggleOnOpen,omitempty"`
	MoveSpeedMult float64 `json:"moveSpeedMult,omitempty"`
	VisionMult    float64 `json:"visionMult,omitempty"`
}

// LightEmitterSpec declares a runtime point light anchor without baked halo glow on PNGs.
type LightEmitterSpec struct {
	Color     string  `json:"color"`
	RadiusM   float64 `json:"radiusM"`
	Intensity float64 `json:"intensity"`
	PulseSec  float64 `json:"pulseSec,omitempty"`
}

// MapPropDef binds a manifest prefabId (wall, pillar, cover, stealth, water, canopy, decal, landmark) to its physics and layer.
type MapPropDef struct {
	PrefabID   string                `json:"prefabId"`
	Archetype  string                `json:"archetype"`
	Layer      string                `json:"layer"` // "L0" | "L1" | "L2" | "L3" | "L4"
	Label      string                `json:"label,omitempty"`
	Assets     map[string]string     `json:"assets,omitempty"`
	Collider   ComponentColliderSpec `json:"collider"`
	Light      *LightEmitterSpec     `json:"light,omitempty"`
	CanopyFade bool                  `json:"canopyFade,omitempty"`
	Stealth    bool                  `json:"stealth,omitempty"`
	AnimKind   string                `json:"animKind,omitempty"`
	ParentKey  string                `json:"parentKey,omitempty"`
	Notes      string                `json:"notes,omitempty"`
}

type MapPropsCatalog struct {
	Version string       `json:"version"`
	Props   []MapPropDef `json:"props"`
}

// DeviceDef declares an interactive door, landmark device, trap, or defense node prototype in server/data/devices.json.
type DeviceDef struct {
	DeviceID        string                `json:"deviceId"`
	PrefabID        string                `json:"prefabId"`
	DeviceKind      string                `json:"deviceKind"` // "door_blast" | "door_iron" | "door_glass" | "landmark_terminal" | "landmark_vending" | "landmark_button" | "landmark_event" | "trap_hazard" | "defense_node"
	Label           string                `json:"label"`
	Verb            string                `json:"verb,omitempty"`
	DefaultState    string                `json:"defaultState,omitempty"` // "closed" | "open" | "idle" | "armed" | "active"
	GroupTag        string                `json:"groupTag,omitempty"`
	InteractRadiusM float64               `json:"interactRadiusM,omitempty"`
	CooldownS       float64               `json:"cooldownS,omitempty"`
	UnlockKey       string                `json:"unlockKey,omitempty"`
	Assets          map[string]string     `json:"assets,omitempty"`
	Collider        ComponentColliderSpec `json:"collider"`
	Notes           string                `json:"notes,omitempty"`
}

type DevicesCatalog struct {
	Version string      `json:"version"`
	Devices []DeviceDef `json:"devices"`
}

// ValidColliderShape reports whether shape is supported by component collider specs.
func ValidColliderShape(shape string) bool {
	switch shape {
	case "none", "rect", "circle":
		return true
	default:
		return false
	}
}

// ValidDeviceKind reports whether kind is a supported interactive device archetype.
func ValidDeviceKind(kind string) bool {
	switch kind {
	case "door_blast", "door_iron", "door_glass",
		"landmark_terminal", "landmark_vending", "landmark_button", "landmark_event",
		"trap_hazard", "defense_node":
		return true
	default:
		return false
	}
}

func validateComponentCollider(owner string, c *ComponentColliderSpec) error {
	if !ValidColliderShape(c.Shape) {
		return fmt.Errorf("%s: invalid collider shape %q", owner, c.Shape)
	}
	if !ValidHeightClass(c.HeightClass) {
		return fmt.Errorf("%s: invalid collider heightClass %q", owner, c.HeightClass)
	}
	if c.Shape != "none" && (c.W <= 0 || c.H <= 0) {
		return fmt.Errorf("%s: collider shape %q requires positive w/h, got %vx%v", owner, c.Shape, c.W, c.H)
	}
	if c.MoveSpeedMult < 0 || math.IsNaN(c.MoveSpeedMult) || math.IsInf(c.MoveSpeedMult, 0) {
		return fmt.Errorf("%s: invalid moveSpeedMult %v", owner, c.MoveSpeedMult)
	}
	if c.VisionMult < 0 || math.IsNaN(c.VisionMult) || math.IsInf(c.VisionMult, 0) {
		return fmt.Errorf("%s: invalid visionMult %v", owner, c.VisionMult)
	}
	return nil
}

// ValidateMapPropDef validates a single MapPropDef record.
func ValidateMapPropDef(p *MapPropDef) error {
	if p == nil {
		return fmt.Errorf("nil map prop def")
	}
	id := strings.TrimSpace(p.PrefabID)
	if id == "" {
		return fmt.Errorf("map prop missing prefabId")
	}
	if strings.TrimSpace(p.Archetype) == "" {
		return fmt.Errorf("map prop %q missing archetype", id)
	}
	switch p.Layer {
	case "L0", "L1", "L2", "L3", "L4":
	default:
		return fmt.Errorf("map prop %q has invalid layer %q", id, p.Layer)
	}
	if err := validateComponentCollider("map prop "+id, &p.Collider); err != nil {
		return err
	}
	if p.Light != nil {
		if strings.TrimSpace(p.Light.Color) == "" || p.Light.RadiusM <= 0 || p.Light.Intensity <= 0 {
			return fmt.Errorf("map prop %q has invalid light spec", id)
		}
	}
	return nil
}

// ValidateDeviceDef validates a single DeviceDef record.
func ValidateDeviceDef(d *DeviceDef) error {
	if d == nil {
		return fmt.Errorf("nil device def")
	}
	id := strings.TrimSpace(d.DeviceID)
	if id == "" {
		return fmt.Errorf("device missing deviceId")
	}
	if strings.TrimSpace(d.PrefabID) == "" {
		return fmt.Errorf("device %q missing prefabId", id)
	}
	if !ValidDeviceKind(d.DeviceKind) {
		return fmt.Errorf("device %q has invalid deviceKind %q", id, d.DeviceKind)
	}
	if strings.TrimSpace(d.Label) == "" {
		return fmt.Errorf("device %q missing label", id)
	}
	if d.InteractRadiusM < 0 || d.CooldownS < 0 {
		return fmt.Errorf("device %q interactRadiusM/cooldownS must be >= 0", id)
	}
	return validateComponentCollider("device "+id, &d.Collider)
}

func loadMapPropsCatalog(dataDir string, gd *GameData) error {
	path := filepath.Join(dataDir, "map_props.json")
	if err := readJSON(path, &gd.MapProps); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("load map_props.json: %w", err)
	}
	for i := range gd.MapProps.Props {
		p := &gd.MapProps.Props[i]
		if err := ValidateMapPropDef(p); err != nil {
			return err
		}
		if _, dup := gd.MapPropsByID[p.PrefabID]; dup {
			return fmt.Errorf("duplicate prefabId %q in map_props.json", p.PrefabID)
		}
		gd.MapPropsByID[p.PrefabID] = p
	}
	return nil
}

func loadDevicesCatalog(dataDir string, gd *GameData) error {
	path := filepath.Join(dataDir, "devices.json")
	if err := readJSON(path, &gd.Devices); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("load devices.json: %w", err)
	}
	for i := range gd.Devices.Devices {
		d := &gd.Devices.Devices[i]
		if err := ValidateDeviceDef(d); err != nil {
			return err
		}
		if _, dup := gd.DevicesByID[d.DeviceID]; dup {
			return fmt.Errorf("duplicate deviceId %q in devices.json", d.DeviceID)
		}
		gd.DevicesByID[d.DeviceID] = d
	}
	return nil
}
