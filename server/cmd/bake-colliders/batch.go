package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"

	"dts2d/internal/config"
)

type sprite struct {
	URL, Layer           string
	CX, CY, W, H, RotDeg float64
	UV                   []float64
}
type scene struct {
	TemplateID string
	Items      []sprite
}

func (s scene) match(asset string, x, y, w, h, angle float64) error {
	found := 0
	for _, it := range s.Items {
		if it.URL != asset || math.Abs(it.CX-x) > .001 || math.Abs(it.CY-y) > .001 {
			continue
		}
		// ExactScenePass rotates the centered sprite by -rotDeg.
		if math.Abs(it.W-w) > .001 || math.Abs(it.H-h) > .001 || math.Abs(math.Remainder(it.RotDeg+angle, 360)) > .001 ||
			len(it.UV) != 0 || it.Layer == "door" || it.Layer == "container" {
			continue
		}
		found++
	}
	if found != 1 {
		return fmt.Errorf("%s: %d matching sprites for %s at %.4f,%.4f size %.4fx%.4f angle %.2f", s.TemplateID, found, asset, x, y, w, h, angle)
	}
	return nil
}

func batch(data, public, id string) ([]edit, error) {
	gd, err := config.LoadAll(data)
	if err != nil {
		return nil, err
	}
	if id != "" && gd.MapTemplatesByID[id] == nil {
		return nil, fmt.Errorf("unknown template %q", id)
	}
	var edits []edit
	if id == "" || id == templateID {
		edits, err = bakeM32(data, public, gd)
		if err != nil {
			return nil, err
		}
	}
	for _, t := range gd.MapTemplates {
		if id != "" && t.TemplateID != id {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(public, "assets", "scene_layouts", t.TemplateID+".json"))
		if os.IsNotExist(err) && len(t.Buildings)+len(t.OutdoorEntities)+len(t.Baked) == 0 && id == "" {
			fmt.Println(t.TemplateID, "skipped: no prefab layout")
			continue
		}
		if err != nil {
			return nil, err
		}
		var s scene
		if err = json.Unmarshal(raw, &s); err != nil {
			return nil, err
		}
		if t.TemplateID != s.TemplateID {
			return nil, fmt.Errorf("%s: wrong layout", t.TemplateID)
		}
		masks, err := s.bakeBushes(data, public, gd.Prefabs, t)
		if err != nil {
			return nil, err
		}
		edits = append(edits, masks...)
		result, err := s.generate(gd.Prefabs, t, data, public)
		if err != nil {
			return nil, err
		}
		path := filepath.Join(data, "prefabs", "colliders", t.TemplateID+".json")
		if err = result.Validate(path); err != nil {
			return nil, err
		}
		for key := range t.Baked {
			if len(result[key]) == 0 {
				return nil, fmt.Errorf("%s: refusing to lose baked collider %s", path, key)
			}
		}
		if len(result) == 0 {
			continue
		}
		var buf bytes.Buffer
		buf.WriteString("{\n")
		for i, key := range slices.Sorted(maps.Keys(result)) {
			if i > 0 {
				buf.WriteString(",\n")
			}
			k, _ := json.Marshal(key)
			value, err := json.Marshal(result[key])
			if err != nil {
				return nil, err
			}
			fmt.Fprintf(&buf, "  %s: %s", k, value)
		}
		buf.WriteString("\n}\n")
		old, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		if !bytes.Equal(old, buf.Bytes()) {
			edits = append(edits, edit{path, buf.Bytes()})
		}
	}
	return edits, nil
}

// A sprite can include snow, glow or an overhead beam. An optional
// same-size alpha layer identifies its solid parts in the sprite's frame.
func collisionMask(data, public string, v config.ExpandedVisualPart) (*mask, bool, error) {
	original, err := loadTexture(public, v.Asset, v.W, v.H, true)
	if err != nil {
		return nil, false, err
	}
	dir := filepath.Join(data, "prefabs", "collider_masks")
	body, err := readMask(dir, v.AtomID+".png", v.W, v.H)
	if os.IsNotExist(err) {
		return original, false, nil
	}
	if err != nil {
		return nil, true, fmt.Errorf("%s: invalid collision mask: %w", v.AtomID, err)
	}
	if body.width != original.width || body.height != original.height {
		return nil, true, fmt.Errorf("%s: collision mask must match %dx%d texture", v.AtomID, original.width, original.height)
	}
	return body, true, nil
}

func (s scene) generate(cat *config.PrefabCatalog, t *config.MapTemplate, data, public string) (config.BakedColliders, error) {
	out := config.BakedColliders{}
	seen := map[string]bool{}
	count, matched, pieces := 0, 0, 0
	track := func(key string) {
		count++
		if n := len(out[key]); n > 0 {
			matched++
			pieces += n
		}
	}
	atom := func(v config.ExpandedVisualPart, outdoor bool) error {
		angle := v.RotDeg
		if outdoor {
			angle = -angle
		}
		if err := s.match(v.Asset, v.X, v.Y, v.W, v.H, angle); err != nil {
			return err
		}
		key := v.AtomID
		if key == pillarID && t.TemplateID == templateID {
			count++
			matched++
			pieces++
			return nil
		}
		if !seen[key] {
			seen[key] = true
			m, authored, err := collisionMask(data, public, v)
			if err != nil {
				return err
			}
			parts, iou, err := decompose(m)
			if err != nil && authored {
				return fmt.Errorf("%s: invalid collision mask: %w", key, err)
			}
			if err != nil {
				fmt.Printf("%s KEEP %s %v\n", s.TemplateID, key, err)
			} else {
				fmt.Printf("%s FIT %s %d %.5f\n", s.TemplateID, key, len(parts), iou)
				out[key] = parts
			}
		}
		track(key)
		return nil
	}
	for _, p := range t.OutdoorEntities {
		col, _, v, err := config.ExpandOutdoorEntity(cat, p)
		if err != nil {
			return nil, err
		}
		if col != nil {
			if err := atom(*v, true); err != nil {
				return nil, err
			}
		}
	}
	for _, bp := range t.Buildings {
		b := cat.Buildings[bp.BuildingID]
		ex, err := config.ExpandBuilding(cat, bp.ID, bp.BuildingID, bp.X, bp.Y, bp.RotDeg)
		if err != nil {
			return nil, err
		}
		if b.BuildingSkin.Enabled {
			if err := s.match(b.BuildingSkin.Asset, bp.X+b.WorldW/2, bp.Y+b.WorldH/2, b.WorldW, b.WorldH, float64(bp.RotDeg)); err != nil {
				return nil, err
			}
			if !seen[b.BuildingID] {
				seen[b.BuildingID] = true
				if err := s.skin(public, cat, b, out); err != nil {
					return nil, err
				}
			}
		}
		for _, v := range staticParts(ex) {
			if b.BuildingSkin.Enabled {
				if v.AtomID == wallID {
					count++
					matched++
					pieces++
				} else {
					track(config.BuildingColliderKey(b, v))
				}
			} else if err := atom(v, false); err != nil {
				return nil, err
			}
		}
	}
	fmt.Printf("%s TOTAL %d/%d static instances, %d pieces\n", s.TemplateID, matched, count, pieces)
	return out, nil
}

func staticParts(ex *config.ExpandedBuilding) []config.ExpandedVisualPart {
	ids := map[string]bool{}
	for _, col := range ex.Obstacles {
		ids[col.ID] = col.BlocksMove || col.BlocksBlast || col.BlocksBullets || col.BlocksVision
	}
	var parts []config.ExpandedVisualPart
	for _, v := range ex.VisualParts {
		if ids[v.PathID] {
			parts = append(parts, v)
		}
	}
	return parts
}
