package engine

import (
	"math"
	"os"
	"regexp"
	"testing"

	"dts2d/internal/config"
)

func TestContainerScriptsCollidersAndBroadcastRefresh(t *testing.T) {
	gd, err := config.LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}

	// 1. Verify smooth migration on standard maps: authored containers carry full prefab metadata in snapshots.
	wBase := NewSimWorldWithMode(gd, 1234, "standard")
	pid := wBase.AddPlayer("probe", "探针", 1)
	wBase.mu.Lock()
	if z0 := wBase.zones[0]; z0 != nil && len(z0.Chests) > 0 {
		a0 := wBase.actors[pid]
		a0.MapID = 0
		a0.X, a0.Y = z0.Chests[0].X, z0.Chests[0].Y+1.5
	}
	wBase.mu.Unlock()
	snap, _, ok := wBase.BuildSnapshotFor(1, pid)
	if !ok {
		t.Fatalf("BuildSnapshotFor failed")
	}
	seenAuthored := false
	for _, cv := range snap.Chests {
		if cv.ContainerID != "" && cv.PrefabID != "" && cv.InteractScript != "" && cv.Label != "" {
			seenAuthored = true
			break
		}
	}
	if !seenAuthored {
		t.Fatalf("expected authored container prefab metadata in snapshot, got %+v", snap.Chests)
	}

	// 2. Test all 4 interactScripts, solid low-cover collider, channel cancel on move/damage, and noise alert.
	z := wBase.zones[0]
	wBase.mu.Lock()
	a := wBase.actors[pid]
	a.MapID = 0
	a.X, a.Y = 45, 45
	a.SP = 50
	z.Chests = nil
	z.Obstacles = nil

	// Solid med_cabinet at (47.0, 45.0): collider 2.2 x 1.0 -> blocks movement, does NOT block vision.
	med := wBase.newChestFromPrefabLocked("med_cabinet", "", 47.0, 45.0, nil)
	med.Items = []config.ItemSpec{{Name: "伤药", Kind: "HH", Effect: 120, Stack: 1}}
	// Noisy weapon_rack at (45.0, 48.5): searchSec=0.3s for fast test, noiseRadiusM=14.
	rack := wBase.newChestFromPrefabLocked("weapon_rack", "", 45.0, 48.5, nil)
	rack.SearchSec = 0.3
	rack.Items = []config.ItemSpec{{Name: "精良长刀", Kind: "WK", Effect: 180, Stack: 30}}
	// Locked safe at (41.5, 45.0) requiring "密钥卡".
	safe := wBase.newChestFromPrefabLocked("safe", "", 41.5, 45.0, &config.ContainerInstance{
		InstanceID: "test_safe", ContainerID: "safe", X: 41.5, Y: 45.0, UnlockKey: "密钥卡",
	})
	safe.Items = []config.ItemSpec{{Name: "神器模块", Kind: "X", Effect: 1, Stack: 1}}
	z.Chests = []*Chest{med, rack, safe}
	z.RebuildStaticCaches()

	// Verify solid collider blocks circle inside med_cabinet footprint while keeping vision unblocked.
	if !circleHitsAnyObstacle(z, 47.0, 45.0, 0.45) {
		wBase.mu.Unlock()
		t.Fatalf("expected solid med_cabinet collider to block actor movement")
	}
	if segmentBlockedByVisionWall(z, 45.0, 45.0, 49.0, 45.0) {
		wBase.mu.Unlock()
		t.Fatalf("expected low-cover med_cabinet (blocksVision=false) NOT to block LOS")
	}

	// Place a hostile bot within 10m to verify channel_noisy alerts it.
	var hostile *Actor
	for _, cand := range wBase.actors {
		if cand.IsBot && cand.Alive && cand.NPC != nil && effectiveActorDisposition(cand, wBase.resolveActorAIProfile(cand)) == DispositionAggressive {
			hostile = cand
			break
		}
	}
	if hostile != nil {
		hostile.MapID = 0
		hostile.X, hostile.Y = 45.0, 54.0
		hostile.NPC.AggroTargetID = 0
		hostile.NPC.HasLastSeen = false
		wBase.zoneIndexDirty = true
		wBase.syncZoneIndexLocked(false)
	}

	// Test instant_free on med_cabinet (move closest to med_cabinet).
	a.X, a.Y = 45.4, 45.0
	wBase.mu.Unlock()
	wBase.Interact(pid)
	if !med.Opened {
		t.Fatalf("expected instant_free med_cabinet to open immediately")
	}

	// Test locked_key on safe: refused without key, opens once key added to inventory.
	wBase.mu.Lock()
	a.X, a.Y = 42.8, 45.0
	wBase.mu.Unlock()
	wBase.Interact(pid)
	if safe.Opened || !safe.Locked {
		t.Fatalf("expected locked_key safe to refuse opening without key")
	}
	wBase.mu.Lock()
	a.Inventory[2] = config.ItemSpec{Name: "密钥卡", Kind: "Y", Effect: 1, Stack: 1}
	wBase.mu.Unlock()
	wBase.Interact(pid)
	if !safe.Opened || safe.Locked {
		t.Fatalf("expected locked_key safe to unlock and open with key")
	}

	// Test channel_noisy on weapon_rack: starts channel, emits SoundPing, alerts hostile, cancels on movement.
	wBase.mu.Lock()
	a.X, a.Y = 45.0, 47.4
	pingsBefore := len(z.SoundPings)
	wBase.mu.Unlock()
	wBase.Interact(pid)
	if rack.Opened {
		t.Fatalf("channel_noisy weapon_rack must not open instantaneously when searchSec > 0")
	}
	wBase.mu.Lock()
	if a.ChannelChestID != rack.ID || len(z.SoundPings) <= pingsBefore {
		wBase.mu.Unlock()
		t.Fatalf("expected active channel and SoundPing on channel_noisy start")
	}
	if hostile != nil && !hostile.NPC.HasLastSeen {
		wBase.mu.Unlock()
		t.Fatalf("expected nearby hostile bot alerted by weapon_rack noise")
	}
	// Move > 0.45m -> cancels channel.
	a.X = 46.2
	wBase.tickContainerChannelLocked(a)
	if a.ChannelChestID != 0 || rack.Opened {
		wBase.mu.Unlock()
		t.Fatalf("expected movement to cancel container channel")
	}
	// Restart channel and hold steady until completion (~0.3s = 10 ticks).
	a.X, a.Y = 45.0, 47.4
	wBase.mu.Unlock()
	wBase.Interact(pid)
	wBase.mu.Lock()
	for i := 0; i < 12; i++ {
		wBase.tickContainerChannelLocked(a)
	}
	openedAfterChannel := rack.Opened
	wBase.mu.Unlock()
	if !openedAfterChannel {
		t.Fatalf("expected channel_noisy weapon_rack to open upon channel completion")
	}
}

func TestAuthoredMultiPoolBroadcastUnlockAndRestock(t *testing.T) {
	gd, err := config.LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}

	// Clone GameData and author an isolated multi-pool template for map 19 (both branches) to test L1/L2 end-to-end.
	gdClone := *gd
	gdClone.MapTemplatesByID = make(map[string]*config.MapTemplate, len(gd.MapTemplatesByID))
	for k, v := range gd.MapTemplatesByID {
		cp := *v
		gdClone.MapTemplatesByID[k] = &cp
	}
	medItem := config.ItemSpec{Name: "伤药原型", Kind: "HH", Effect: 100, Stack: 1}
	gunItem := config.ItemSpec{Name: "专属步枪", Kind: "WG", Effect: 140, Stack: 10}
	stage1VaultItem := config.ItemSpec{Name: "一禁空投核心", Kind: "X", Effect: 1, Stack: 1}
	restockMed := config.ItemSpec{Name: "一禁补货针剂", Kind: "HH", Effect: 260, Stack: 1}

	for _, tid := range []string{"m19_pokecenter", "m19_snow_town"} {
		tpl := gdClone.MapTemplatesByID[tid]
		tpl.Containers = []config.ContainerInstance{
			{InstanceID: "med_s", ContainerID: "med_cabinet", X: 20, Y: 20, CapacityOverride: 2, PoolRef: "p_med"},
			{InstanceID: "med_l", ContainerID: "med_cabinet", X: 26, Y: 20, CapacityOverride: 4, PoolRef: "p_med"},
			{InstanceID: "gun_1", ContainerID: "gun_rack", X: 32, Y: 20, CapacityOverride: 4, PoolRef: "p_gun"},
			{InstanceID: "vault_st1", ContainerID: "chest_rare", X: 38, Y: 20, UnlockStage: 1, PoolRef: "p_vault1"},
			{InstanceID: "box_glob", ContainerID: "cardboard_box", X: 44, Y: 20, CapacityOverride: 3},
		}
		tpl.LootPools = []config.LootPoolDef{
			{PoolID: "p_med", Scope: "exclusive", Tags: []string{"med"}, Stage: 0, RefreshMode: "initial", Entries: []config.LootPoolEntry{{Item: medItem, Count: 6}}},
			{PoolID: "p_gun", Scope: "exclusive", Tags: []string{"gun"}, Stage: 0, RefreshMode: "initial", Entries: []config.LootPoolEntry{{Item: gunItem, Count: 2}}},
			{PoolID: "p_vault1", Scope: "exclusive", Tags: []string{"rare"}, Stage: 1, RefreshMode: "unlock_on_stage", Entries: []config.LootPoolEntry{{Item: stage1VaultItem, Count: 2}}},
			{PoolID: "p_med_r1", Scope: "exclusive", Tags: []string{"med"}, Stage: 1, RefreshMode: "restock", Entries: []config.LootPoolEntry{{Item: restockMed, Count: 2}}},
		}
	}

	w := NewSimWorldWithMode(&gdClone, 2026, "standard")
	z19 := w.zones[19]
	if z19 == nil {
		t.Fatalf("expected map 19 zone in standard mode")
	}
	byInst := make(map[string]*Chest)
	for _, ch := range z19.Chests {
		byInst[ch.InstanceID] = ch
	}

	// Verify proportional heterogeneous split: 6 meds -> cap 2 gets 2, cap 4 gets 4 (stacked count sum).
	sumStack := func(ch *Chest, name string) int {
		tot := 0
		for _, it := range ch.Items {
			if it.Name == name {
				tot += int(math.Max(1, float64(it.Stack)))
			}
		}
		return tot
	}
	if sumStack(byInst["med_s"], "伤药原型") != 2 || sumStack(byInst["med_l"], "伤药原型") != 4 {
		t.Fatalf("expected proportional split 2+4 across med_s/med_l, got %d+%d",
			sumStack(byInst["med_s"], "伤药原型"), sumStack(byInst["med_l"], "伤药原型"))
	}
	// Verify exclusive gun_rack has ONLY its 2 guns and zero meds / zero global random items.
	if len(byInst["gun_1"].Items) != 2 {
		t.Fatalf("expected gun_1 to contain strictly 2 exclusive guns, got %d", len(byInst["gun_1"].Items))
	}
	// Verify dormant stage-1 container starts dormant & empty at Stage 0.
	if !byInst["vault_st1"].Dormant || len(byInst["vault_st1"].Items) != 0 {
		t.Fatalf("expected vault_st1 dormant & empty at Stage 0, got dormant=%v items=%d",
			byInst["vault_st1"].Dormant, len(byInst["vault_st1"].Items))
	}
	// Verify global_random cardboard_box packed items from map_99 global pool.
	if len(byInst["box_glob"].Items) == 0 {
		t.Fatalf("expected global_random cardboard_box to pack items from global pool")
	}

	// Trigger Stage 1 restriction broadcast refresh!
	w.mu.Lock()
	z19.Meta.Restricted = false
	w.spawnStageLootAndTrapsLocked(1)
	w.mu.Unlock()

	if byInst["vault_st1"].Dormant || sumStack(byInst["vault_st1"], "一禁空投核心") != 2 {
		t.Fatalf("expected vault_st1 awakened & stocked at Stage 1, got dormant=%v items=%+v",
			byInst["vault_st1"].Dormant, byInst["vault_st1"].Items)
	}
	restockedTotal := sumStack(byInst["med_s"], "一禁补货针剂") + sumStack(byInst["med_l"], "一禁补货针剂")
	if restockedTotal != 2 {
		t.Fatalf("expected Stage 1 restock pool to deliver 2 针剂 to med_cabinets, got %d", restockedTotal)
	}
}

func TestJudgeContainerDormant(t *testing.T) {
	cases := []struct {
		name          string
		dormant       bool
		unlockStage   int
		restrictStage int
		want          bool
	}{
		{"active stage 0", false, 0, 0, false},
		{"dormant flag forced", true, 0, 3, true},
		{"stage 1 locked at stage 0", true, 1, 0, true},
		{"stage 2 locked at stage 1 even if flag stale", false, 2, 1, true},
		{"stage 2 still dormant flag at stage 2", true, 2, 2, true},
		{"stage 2 awakened at stage 2", false, 2, 2, false},
		{"stage 1 awakened at stage 3", false, 1, 3, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := JudgeContainerDormant(tc.dormant, tc.unlockStage, tc.restrictStage); got != tc.want {
				t.Fatalf("JudgeContainerDormant(%v, %d, %d) = %v, want %v",
					tc.dormant, tc.unlockStage, tc.restrictStage, got, tc.want)
			}
		})
	}
}

func TestDormantContainersStayLockedUntilUnlockStageAndNoPlaceholders(t *testing.T) {
	gd, err := config.LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	cmapBytes, err := os.ReadFile("../../../client/src/game/renderer/containerAssetMap.ts")
	if err != nil {
		t.Fatalf("read containerAssetMap.ts failed: %v", err)
	}
	re := regexp.MustCompile(`'([^']+)'\s*:\s*\{`)
	assetMap := make(map[string]bool)
	for _, m := range re.FindAllSubmatch(cmapBytes, -1) {
		assetMap[string(m[1])] = true
	}

	w := NewSimWorldWithMode(gd, 4242, "standard")
	pid := w.AddPlayer("lockprobe", "封锁测试", 1)

	// Stage 0: verify m02_trophy_vault is relocated inside sw_clubroom (5..23, 68..84) and locked until Stage 2.
	z2 := w.zones[2]
	if z2 == nil {
		t.Fatalf("expected map 2 zone in standard mode")
	}
	var vault *Chest
	for _, ch := range z2.Chests {
		if ch.InstanceID == "m02_ctr_4" {
			vault = ch
			break
		}
	}
	if vault == nil {
		t.Fatalf("expected m02_ctr_4 in map 2")
	}
	if vault.X < 5 || vault.X > 23 || vault.Y < 68 || vault.Y > 84 {
		t.Fatalf("expected m02_ctr_4 inside sw_clubroom [5..23,68..84], got (%.1f, %.1f)", vault.X, vault.Y)
	}
	if vault.UnlockStage != 2 || !vault.Dormant || len(vault.Items) != 0 {
		t.Fatalf("expected m02_ctr_4 unlockStage=2 dormant empty at Stage 0, got stage=%d dormant=%v items=%d",
			vault.UnlockStage, vault.Dormant, len(vault.Items))
	}

	// Attempt [F], LootChestItem, and stale Dormant=false while still at Stage 0.
	w.mu.Lock()
	a := w.actors[pid]
	a.MapID = 2
	a.X, a.Y = vault.X+0.8, vault.Y
	w.mu.Unlock()
	w.Interact(pid)
	w.LootChestItem(pid, vault.ID, 0, 0)
	if vault.Opened {
		t.Fatalf("dormant stage-2 vault must not open at Stage 0")
	}
	// Simulate stale Dormant=false at Stage 0 -> JudgeContainerDormant must still reject opening.
	w.mu.Lock()
	vault.Dormant = false
	w.mu.Unlock()
	w.Interact(pid)
	if vault.Opened {
		t.Fatalf("vault with unlockStage=2 must remain blocked at Stage 0 even if Dormant flag is stale")
	}
	w.mu.Lock()
	vault.Dormant = true
	w.mu.Unlock()

	// Check Stage 0 across ALL authored maps: zero generic chest_supply/chest_rare placeholders, all prefabs mapped.
	checkAuthoredMaps := func(stage int) {
		for _, mid := range w.zoneOrder {
			z := w.zones[mid]
			if z == nil {
				continue
			}
			tmpl := gd.MapTemplatesByID[z.Meta.TemplateID]
			if tmpl == nil || len(tmpl.Containers) == 0 {
				continue
			}
			for _, ch := range z.Chests {
				if ch.ContainerID == "chest_supply" || ch.ContainerID == "chest_rare" || ch.ContainerID == "" {
					t.Fatalf("stage %d map %d (%s) spawned generic placeholder container %q at (%.1f, %.1f)",
						stage, mid, z.Meta.TemplateID, ch.ContainerID, ch.X, ch.Y)
				}
				if !assetMap[ch.PrefabID] {
					t.Fatalf("stage %d map %d (%s) container %q prefabId %q missing from containerAssetMap.ts",
						stage, mid, z.Meta.TemplateID, ch.ContainerID, ch.PrefabID)
				}
			}
		}
	}
	checkAuthoredMaps(0)

	// Advance to Stage 1 -> Stage-1 vaults wake, Stage-2 m02_ctr_4 MUST stay strictly locked!
	w.AdvanceRestrictionStage(0)
	if !vault.Dormant || vault.Opened {
		t.Fatalf("expected Stage-2 vault m02_ctr_4 to stay dormant at Stage 1, got dormant=%v opened=%v",
			vault.Dormant, vault.Opened)
	}
	w.mu.Lock()
	z2.Meta.Restricted = false
	a.MapID = 2
	a.X, a.Y = vault.X+0.8, vault.Y
	w.mu.Unlock()
	w.Interact(pid)
	if vault.Opened {
		t.Fatalf("expected Stage-2 vault m02_ctr_4 to reject [F] at Stage 1")
	}
	checkAuthoredMaps(1)

	// Advance to Stage 2 -> Stage-2 m02_ctr_4 awakens and opens cleanly!
	w.mu.Lock()
	w.Match.RestrictStage = 2
	z2.Meta.Restricted = false
	w.spawnStageLootAndTrapsLocked(2)
	w.mu.Unlock()
	if vault.Dormant {
		t.Fatalf("expected Stage-2 vault m02_ctr_4 to awaken at Stage 2")
	}
	checkAuthoredMaps(2)
}
