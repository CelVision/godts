package config

import "testing"

func TestContainersCatalogIntegrity(t *testing.T) {
	gd, err := LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	if len(gd.Containers.Containers) != 176 {
		t.Fatalf("expected 176 ContainerPrefabs (14 canonical + 162 map-specific), got %d", len(gd.Containers.Containers))
	}
	for _, id := range []string{
		"chest_rare", "chest_supply", "med_cabinet", "street_stall", "shelf",
		"weapon_rack", "gun_rack", "armor_rack", "ammo_crate", "locker",
		"safe", "cardboard_box", "trash_can", "storage_crate",
	} {
		if gd.ContainersByID[id] == nil {
			t.Fatalf("missing canonical containerId %q", id)
		}
	}
	if gd.ContainersByID["chest_rare"].InteractScript != "instant_sp" || gd.ContainersByID["chest_rare"].SPCost != 10 {
		t.Fatalf("unexpected chest_rare defaults: %+v", gd.ContainersByID["chest_rare"])
	}
	if gd.ContainersByID["med_cabinet"].Collider == nil || !gd.ContainersByID["med_cabinet"].Collider.Solid || gd.ContainersByID["med_cabinet"].Collider.BlocksVision {
		t.Fatalf("expected med_cabinet solid low-cover collider, got %+v", gd.ContainersByID["med_cabinet"].Collider)
	}
	if gd.ContainersByID["cardboard_box"].Scope != "global_random" || gd.ContainersByID["cardboard_box"].Collider != nil {
		t.Fatalf("expected cardboard_box global_random without collider, got %+v", gd.ContainersByID["cardboard_box"])
	}
}

func TestContainerAndLootPoolValidation(t *testing.T) {
	gd, err := LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}

	// 1. ContainerPrefab invalid cases
	prefabCases := []struct {
		name string
		c    ContainerPrefab
	}{
		{"empty_id", ContainerPrefab{Label: "x", PrefabID: "p", Scope: "exclusive", DefaultCapacity: 4, InteractScript: "instant_free"}},
		{"bad_script", ContainerPrefab{ContainerID: "c1", Label: "x", PrefabID: "p", Scope: "exclusive", DefaultCapacity: 4, InteractScript: "magic"}},
		{"bad_scope", ContainerPrefab{ContainerID: "c1", Label: "x", PrefabID: "p", Scope: "shared", DefaultCapacity: 4, InteractScript: "instant_free"}},
		{"zero_cap", ContainerPrefab{ContainerID: "c1", Label: "x", PrefabID: "p", Scope: "exclusive", DefaultCapacity: 0, InteractScript: "instant_free"}},
		{"bad_collider", ContainerPrefab{ContainerID: "c1", Label: "x", PrefabID: "p", Scope: "exclusive", DefaultCapacity: 4, InteractScript: "instant_free", Collider: &ContainerCollider{Solid: true, W: 0, H: 1}}},
	}
	for _, tc := range prefabCases {
		t.Run("prefab_"+tc.name, func(t *testing.T) {
			cp := tc.c
			if err := ValidateContainerPrefab(&cp); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	// 2. LootPoolDef validation & reverse PoolSourcesByItem index
	pool := LootPoolDef{
		PoolID:      "test_med_pool",
		Scope:       "exclusive",
		Tags:        []string{"med"},
		Stage:       0,
		RefreshMode: "initial",
		Entries: []LootPoolEntry{
			{FromTag: "origin:starter", Count: 3},
		},
	}
	beforeLen := len(gd.PoolSourcesByItem)
	if err := ValidateLootPoolDef(gd, "test_map", &pool); err != nil {
		t.Fatalf("expected valid fromTag pool, got %v", err)
	}
	if len(gd.PoolSourcesByItem) <= beforeLen {
		t.Fatalf("expected PoolSourcesByItem reverse index populated for origin:starter tag")
	}

	badPool := LootPoolDef{
		PoolID:  "bad_tag",
		Scope:   "exclusive",
		Stage:   0,
		Entries: []LootPoolEntry{{FromTag: "nonexistent:tag_xyz", Count: 2}},
	}
	if err := ValidateLootPoolDef(gd, "test_map", &badPool); err == nil {
		t.Fatalf("expected error for empty fromTag match")
	}

	// 3. ContainerInstance validation (collider OOB, unknown containerId, cross-map poolRef)
	localPools := map[string]*LootPoolDef{"local_ok": &pool}
	instCases := []struct {
		name string
		inst ContainerInstance
	}{
		{"unknown_container", ContainerInstance{InstanceID: "i1", ContainerID: "no_such", X: 20, Y: 20}},
		{"collider_oob", ContainerInstance{InstanceID: "i2", ContainerID: "med_cabinet", X: 89.8, Y: 20}},
		{"missing_poolref", ContainerInstance{InstanceID: "i3", ContainerID: "med_cabinet", X: 20, Y: 20, PoolRef: "other_map_pool"}},
		{"bad_script_override", ContainerInstance{InstanceID: "i4", ContainerID: "med_cabinet", X: 20, Y: 20, InteractScriptOverride: "invalid_mode"}},
	}
	for _, tc := range instCases {
		t.Run("inst_"+tc.name, func(t *testing.T) {
			ci := tc.inst
			if err := ValidateContainerInstance(gd, "test_map", &ci, localPools); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
	okInst := ContainerInstance{InstanceID: "ok_1", ContainerID: "med_cabinet", X: 25, Y: 25, PoolRef: "local_ok"}
	if err := ValidateContainerInstance(gd, "test_map", &okInst, localPools); err != nil {
		t.Fatalf("expected valid ContainerInstance, got %v", err)
	}
}
