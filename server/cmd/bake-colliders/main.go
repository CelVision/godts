// Command bake-colliders regenerates static scene colliders offline.
// Run from server with go run ./cmd/bake-colliders [-check|-write].
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"

	"dts2d/internal/config"
)

const (
	templateID = "m32_scp_facility"
	pillarID   = "prop.m32.pillar"
	wallID     = "wall.m32.seg_785x230"
	pitID      = "m32_acid_pit"
	rimID      = "tile.m32.acid_rim"
)

func main() {
	id := flag.String("map", "", "bake one scene by template ID")
	all := flag.Bool("all", false, "bake all scenes with a layout")
	write := flag.Bool("write", false, "save validated footprints")
	check := flag.Bool("check", false, "fail if the on-disk footprints are stale")
	flag.Parse()
	if *check && *write || *all && *id != "" || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	var edits []edit
	var err error
	if *all || *id != "" {
		edits, err = batch("data", "../client/public", *id)
	} else {
		edits, err = bake("data", "../client/public")
	}
	if err != nil {
		log.Fatal(err)
	}
	for _, e := range edits {
		if *write {
			if err := os.MkdirAll(filepath.Dir(e.path), 0755); err != nil {
				log.Fatal(err)
			}
			if err := os.WriteFile(e.path, e.data, 0644); err != nil {
				log.Fatal(err)
			}
			fmt.Println("updated", e.path)
		} else {
			fmt.Println("would update", e.path)
		}
	}
	if len(edits) == 0 {
		fmt.Println("colliders up to date")
	}
	if *check && len(edits) > 0 {
		os.Exit(1)
	}
}

// Derive geometry from the same placements used by the game. No collision
// vertices, crop rectangles or pixel-per-meter metadata are inputs.
func bake(data, public string) ([]edit, error) {
	gd, err := config.LoadAll(data)
	if err != nil {
		return nil, err
	}
	return bakeM32(data, public, gd)
}

func bakeM32(data, public string, gd *config.GameData) ([]edit, error) {
	t := gd.MapTemplatesByID[templateID]
	if t == nil || !t.HasFlag("polygon_colliders") || gd.Prefabs == nil {
		return nil, fmt.Errorf("missing enabled %s", templateID)
	}
	cat := gd.Prefabs
	pillar, wall, rim := cat.Atoms[pillarID], cat.Atoms[wallID], cat.Atoms[rimID]
	if pillar == nil || wall == nil || rim == nil {
		return nil, fmt.Errorf("missing M32 atoms")
	}
	pm, err := readMask(public, pillar.Visual.Asset, pillar.WorldW, pillar.WorldH)
	if err != nil {
		return nil, err
	}
	hm, err := readMask(public, rim.Visual.Asset, rim.WorldW, rim.WorldH)
	if err != nil {
		return nil, err
	}
	placements := 0
	for _, p := range t.OutdoorEntities {
		if p.AtomID != rimID && p.AtomID != pillarID {
			continue
		}
		if p.RotDeg != 0 {
			return nil, fmt.Errorf("unsupported rotated sprite %s", p.ID)
		}
		if p.AtomID == rimID {
			placements++
			if err := hm.opening(p.X, p.Y); err != nil {
				return nil, err
			}
		}
	}
	if placements != 1 {
		return nil, fmt.Errorf("expected one acid rim")
	}
	// Several buildings share the same atom. Bake in unrotated building
	// space and require the shared polygon to fit every distinct skin.
	var walls []*mask
	seen := map[string]bool{}
	for _, bp := range t.Buildings {
		if seen[bp.BuildingID] {
			continue
		}
		seen[bp.BuildingID] = true
		b := cat.Buildings[bp.BuildingID]
		parts, err := config.ExpandBuilding(cat, bp.ID, bp.BuildingID, 0, 0, 0)
		if err != nil {
			return nil, err
		}
		for _, part := range parts.VisualParts {
			if part.AtomID != wallID {
				continue
			}
			if !b.BuildingSkin.Enabled {
				return nil, fmt.Errorf("missing skin on %s", bp.ID)
			}
			m, err := readMask(public, b.BuildingSkin.Asset, b.WorldW, b.WorldH)
			if err != nil {
				return nil, err
			}
			if err = m.wall(b, part); err != nil {
				return nil, err
			}
			walls = append(walls, m)
		}
	}
	var edits []edit
	for _, target := range []struct {
		atom    *config.AtomDef
		samples []*mask
	}{{pillar, []*mask{pm}}, {wall, walls}} {
		a := target.atom
		poly, err := fit(a.AtomID, target.samples)
		if err != nil {
			return nil, err
		}
		if a.Physics.Shape == "polygon" && slices.Equal(poly, a.Physics.Points) {
			continue
		}
		a.Physics.Shape = "polygon"
		a.Physics.W, a.Physics.H, a.Physics.R = 0, 0, 0
		a.Physics.Points = poly
		if err := config.ValidateAtomDef(a); err != nil {
			return nil, err
		}
		path := filepath.Join(data, "prefabs", "atoms", a.AtomID+".json")
		e, err := prepare(path, -1, a.Physics)
		if err != nil {
			return nil, err
		}
		edits = append(edits, e)
	}
	poly, err := fit(pitID, []*mask{hm})
	if err != nil {
		return nil, err
	}
	index := slices.IndexFunc(t.Spatial.TerrainZones, func(z config.RectObstacle) bool { return z.ID == pitID && z.Kind == "water_deep" })
	if index < 0 {
		return nil, fmt.Errorf("missing %s", pitID)
	}
	zone := &t.Spatial.TerrainZones[index]
	x, y, x1, y1 := poly[0].X, poly[0].Y, poly[0].X, poly[0].Y
	for _, p := range poly {
		x, y, x1, y1 = min(x, p.X), min(y, p.Y), max(x1, p.X), max(y1, p.Y)
	}
	w, h := round(x1-x), round(y1-y)
	if x != zone.X || y != zone.Y || w != zone.W || h != zone.H || !slices.Equal(poly, zone.Points) {
		zone.X, zone.Y, zone.W, zone.H, zone.Points = x, y, w, h, poly
		if err := config.ValidateMapTemplate(t); err != nil {
			return nil, err
		}
		e, err := prepare(filepath.Join(data, "map_templates", templateID+".json"), index, *zone)
		if err != nil {
			return nil, err
		}
		edits = append(edits, e)
	}
	return edits, nil
}

func fit(name string, samples []*mask) ([]point, error) {
	if len(samples) == 0 {
		return nil, fmt.Errorf("%s: no matching sprite", name)
	}
	poly, err := samples[0].outline()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	// Distinct skins of a shared wall may differ by a pixel. Use the
	// average measured faces rather than favoring one skin's antialiasing.
	if len(samples) > 1 {
		var lo, hi float64
		for _, m := range samples {
			if m.bandHi <= m.bandLo {
				return nil, fmt.Errorf("missing wall faces for %s", name)
			}
			lo += m.bandLo
			hi += m.bandHi
		}
		lo, hi = round(lo/float64(len(samples))), round(hi/float64(len(samples)))
		poly = clipFace(clipFace(poly, lo, true), hi, false)
		if len(poly) < 3 {
			return nil, fmt.Errorf("%s: incompatible wall faces", name)
		}
	}
	for i, m := range samples {
		score, err := m.check(poly)
		if err != nil {
			return nil, fmt.Errorf("%s sample %d: %w", name, i+1, err)
		}
		fmt.Printf("%s [%d]  %d vertices  mask IoU %.2f%%\n", name, i+1, len(poly), score*100)
	}
	return poly, nil
}

type edit struct {
	path string
	data []byte
}

// Replace just one physics or terrain object. Don't reserialize the rest
// of the catalog or silently drop an unknown field in the replaced object.
func prepare[T config.AtomPhysicsSpec | config.RectObstacle](path string, index int, value T) (edit, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return edit{}, err
	}
	var raw struct {
		Physics json.RawMessage
		Spatial struct{ TerrainZones []json.RawMessage }
	}
	if err = json.Unmarshal(data, &raw); err != nil {
		return edit{}, err
	}
	original, prefix := raw.Physics, "  "
	if index >= 0 {
		if index >= len(raw.Spatial.TerrainZones) {
			return edit{}, fmt.Errorf("missing terrain index in %s", path)
		}
		original, prefix = raw.Spatial.TerrainZones[index], "      "
	}
	if len(original) == 0 || bytes.Count(data, original) != 1 {
		return edit{}, fmt.Errorf("ambiguous target in %s", path)
	}
	dec := json.NewDecoder(bytes.NewReader(original))
	dec.DisallowUnknownFields()
	if err = dec.Decode(new(T)); err != nil {
		return edit{}, err
	}
	updated, err := json.MarshalIndent(value, prefix, "  ")
	if err != nil {
		return edit{}, err
	}
	return edit{path, bytes.Replace(data, original, updated, 1)}, nil
}
