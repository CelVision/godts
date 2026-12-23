package engine

import (
	"testing"

	"dts2d/internal/config"
)

func TestMaxPerContainerAndHiddenMasking(t *testing.T) {
	// Rule #12: maxPerContainer: 1 forces 3 key items into 3 distinct containers (zero stacking in 1 box).
	deck := []config.ItemSpec{
		{Name: "艾克佐迪亚A", Kind: "X", Stack: 1},
		{Name: "艾克佐迪亚B", Kind: "X", Stack: 1},
		{Name: "艾克佐迪亚C", Kind: "X", Stack: 1},
		{Name: "艾克佐迪亚D", Kind: "X", Stack: 1},
	}
	pri, ov, ground := AllocateDeckToContainersWithLimit(deck, []int{5, 5}, []int{5}, 1)
	if len(pri[0]) != 1 || len(pri[1]) != 1 || len(ov[0]) != 1 || len(ground) != 1 {
		t.Fatalf("expected 1+1 primary, 1 overflow, 1 ground with maxPerContainer=1, got pri=(%d,%d) ov=(%d) ground=%d",
			len(pri[0]), len(pri[1]), len(ov[0]), len(ground))
	}

	if !JudgeGroundItemIsHidden("ground_hidden") || JudgeGroundItemIsHidden("ground") {
		t.Fatalf("JudgeGroundItemIsHidden mismatch")
	}
	if got := JudgeHiddenItemDisplayName("ground_hidden", "浮云"); got != "可疑物品" {
		t.Fatalf("expected masked name 可疑物品, got %q", got)
	}
	if got := JudgeHiddenItemDisplayName("ground", "长刀"); got != "长刀" {
		t.Fatalf("expected visible name 长刀, got %q", got)
	}
}

func TestSCPFloatingCloudHiddenUnderSCPFeet(t *testing.T) {
	gd, err := config.LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	var w *SimWorld
	for seed := int64(1); seed < 200; seed++ {
		cand := NewSimWorldWithMode(gd, seed, "standard")
		if cand.zones[32] != nil && cand.zones[32].Meta.TemplateID == "m32_scp_facility" {
			w = cand
			break
		}
	}
	if w == nil {
		t.Fatalf("could not find seed loading m32_scp_facility")
	}
	z32 := w.zones[32]
	var cloud *GroundItem
	for _, gi := range z32.Items {
		if gi != nil && gi.Item.TemplateID == "itm_fy_02b82330" {
			cloud = gi
			break
		}
	}
	if cloud == nil {
		t.Fatalf("expected 浮云 (itm_fy_02b82330) spawned in m32_scp_facility")
	}
	if cloud.Tier != "ground_hidden" {
		t.Fatalf("expected 浮云 tier=ground_hidden, got %q", cloud.Tier)
	}
	underSCP := false
	for _, a := range w.actors {
		if a != nil && a.Alive && a.IsBot && a.NpcType == 88 && a.MapID == 32 {
			if TorusDistSq(a.X, a.Y, cloud.X, cloud.Y, MapSize) < 0.05 {
				underSCP = true
				break
			}
		}
	}
	if !underSCP {
		t.Fatalf("expected 浮云 anchored right beneath a Type-88 SCP at (%.2f, %.2f)", cloud.X, cloud.Y)
	}

	// Verify WS snapshot masks hidden item name and strips templateId before pickup!
	pid := w.AddPlayerWithUser(994, "cloud_probe", "m", 1)
	w.mu.Lock()
	a := w.actors[pid]
	a.MapID = 32
	a.X, a.Y = cloud.X, cloud.Y
	w.zoneIndexDirty = true
	w.mu.Unlock()

	snap, _, _ := w.BuildSnapshotFor(1, pid)
	sawMasked := false
	for _, it := range snap.Items {
		if it.ID == cloud.ID {
			if it.Name != "可疑物品" || it.TemplateID != "" || it.OriginName != "" {
				t.Fatalf("hidden item leaked real identity in snapshot: %+v", it)
			}
			sawMasked = true
		}
	}
	if !sawMasked {
		t.Fatalf("expected nearby player to see masked ground_hidden item")
	}
}
