package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestComponentCatalogsIntegrity(t *testing.T) {
	gd, err := LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	if got := len(gd.ContainersByID); got != 176 {
		t.Fatalf("expected 176 containers (14 generic + 162 map-specific), got %d", got)
	}
	if got := len(gd.MapPropsByID); got != 439 {
		t.Fatalf("expected 439 map_props (419 manifest + 20 companions), got %d", got)
	}
	if got := len(gd.DevicesByID); got != 23 {
		t.Fatalf("expected 23 devices, got %d", got)
	}

	// Verify real-world height classification spot checks requested by user.
	for _, lowID := range []string{"m09_grave_coffin", "m09_blood_coffin", "m12_beach_cooler"} {
		c := gd.ContainersByID[lowID]
		if c == nil || c.Collider == nil || !c.Collider.Solid || c.Collider.EffectiveBlocksVision() || c.Collider.EffectiveBlocksBullets() {
			t.Fatalf("expected %s to be solid low cover (move only), got %+v", lowID, c)
		}
	}
	for _, highID := range []string{"m30_crew_ration_fridge", "m19_biohazard_cooler", "m19_medicine_cabinet", "m12_furniture_cache"} {
		c := gd.ContainersByID[highID]
		if c == nil || c.Collider == nil || !c.Collider.Solid || !c.Collider.EffectiveBlocksVision() || !c.Collider.EffectiveBlocksBullets() {
			t.Fatalf("expected %s to be solid high cover (blocks vision & bullets), got %+v", highID, c)
		}
	}
	if daisy := gd.ContainersByID["m33_daisy_clump_white"]; daisy == nil || daisy.Collider != nil {
		t.Fatalf("expected m33_daisy_clump_white to stay walkable (no collider)")
	}

	// Verify all 4 switchable doors are present (blast, iron, glass).
	for _, did := range []string{"prop_m05_blast_door", "prop_m32_scp_blast_door", "landmark_m06_wrought_iron_gate", "prop_m19_auto_glass_door"} {
		d := gd.DevicesByID[did]
		if d == nil || !d.Collider.ToggleOnOpen {
			t.Fatalf("expected switchable door device %s with toggleOnOpen=true, got %+v", did, d)
		}
	}

	// Verify every asset path declared in map_props.json and devices.json exists on disk.
	assetsRoot := filepath.Join("..", "..", "..", "client", "public", "assets")
	for _, p := range gd.MapProps.Props {
		for state, rel := range p.Assets {
			full := filepath.Join(assetsRoot, filepath.FromSlash(rel))
			if _, err := os.Stat(full); err != nil {
				t.Errorf("map_prop %s asset[%s] missing: %s", p.PrefabID, state, full)
			}
		}
	}
	for _, d := range gd.Devices.Devices {
		for state, rel := range d.Assets {
			full := filepath.Join(assetsRoot, filepath.FromSlash(rel))
			if _, err := os.Stat(full); err != nil {
				t.Errorf("device %s asset[%s] missing: %s", d.DeviceID, state, full)
			}
		}
	}
}
