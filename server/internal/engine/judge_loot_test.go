package engine

import (
	"fmt"
	"math/rand"
	"reflect"
	"testing"

	"dts2d/internal/config"
)

func TestComputeProportionalQuotas(t *testing.T) {
	cases := []struct {
		name       string
		totalItems int
		caps       []int
		want       []int
	}{
		{"heterogeneous_exact", 6, []int{2, 6, 4}, []int{1, 3, 2}},
		{"capped_at_sum", 20, []int{2, 6, 4}, []int{2, 6, 4}},
		{"scarce_prefers_largest", 1, []int{2, 6, 4}, []int{0, 1, 0}},
		{"largest_remainder_fair", 5, []int{4, 4, 4}, []int{2, 2, 1}},
		{"zero_cap_skipped", 4, []int{0, 3, 3}, []int{0, 2, 2}},
		{"empty_items", 0, []int{4, 4}, []int{0, 0}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ComputeProportionalQuotas(tc.totalItems, tc.caps)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("ComputeProportionalQuotas(%d, %v) = %v, want %v", tc.totalItems, tc.caps, got, tc.want)
			}
		})
	}
}

func TestAllocateDeckToContainersAndDistributedOverflow(t *testing.T) {
	makeDeck := func(n int) []config.ItemSpec {
		out := make([]config.ItemSpec, n)
		for i := 0; i < n; i++ {
			out[i] = config.ItemSpec{Name: fmt.Sprintf("item_%d", i), Kind: "HH", Effect: 50, Stack: 1}
		}
		return out
	}

	// 12 items into primary [2, 4] (total 6) + overflow [3, 3] (total 6) -> 6 primary + distributed 3+3 overflow, 0 ground
	pri, ov, gr := AllocateDeckToContainers(makeDeck(12), []int{2, 4}, []int{3, 3})
	if len(pri[0]) != 2 || len(pri[1]) != 4 {
		t.Fatalf("unexpected primary split: %d, %d", len(pri[0]), len(pri[1]))
	}
	if len(ov[0]) != 3 || len(ov[1]) != 3 {
		t.Fatalf("expected distributed round-robin overflow 3+3, got %d+%d", len(ov[0]), len(ov[1]))
	}
	if len(gr) != 0 {
		t.Fatalf("expected 0 ground overflow, got %d", len(gr))
	}

	// 15 items into primary [2, 4] + overflow [2, 2] -> 6 primary + 4 distributed overflow + 5 ground
	pri2, ov2, gr2 := AllocateDeckToContainers(makeDeck(15), []int{2, 4}, []int{2, 2})
	if len(pri2[0])+len(pri2[1]) != 6 || len(ov2[0]) != 2 || len(ov2[1]) != 2 || len(gr2) != 5 {
		t.Fatalf("unexpected 15-item split: pri=(%d,%d) ov=(%d,%d) gr=%d", len(pri2[0]), len(pri2[1]), len(ov2[0]), len(ov2[1]), len(gr2))
	}
}

func TestPartitionGlobalDeckAndExpandPoolDeck(t *testing.T) {
	templatesByTag := map[string][]*config.ItemTemplate{
		"loot:med": {
			{TemplateID: "m1", Name: "药剂A", Kind: "HH", Effect: 100, Stack: 1},
			{TemplateID: "m2", Name: "药剂B", Kind: "HH", Effect: 150, Stack: 1},
		},
	}
	entries := []config.LootPoolEntry{
		{Item: config.ItemSpec{Name: "水", Kind: "HS", Effect: 80, Stack: 1}, Count: 6},
		{FromTag: "loot:med", Count: 4},
	}
	rng := rand.New(rand.NewSource(42))
	deck := ExpandPoolDeck(entries, templatesByTag, rng)
	if len(deck) != 10 {
		t.Fatalf("expected 10 expanded deck items, got %d", len(deck))
	}

	// Pack 40% (4 items) across generic containers [3, 2], remaining 6 scatter to ground.
	packed, ground := PartitionGlobalDeck(deck, []int{3, 2}, 0.40)
	if len(packed[0])+len(packed[1]) != 4 || len(ground) != 6 {
		t.Fatalf("unexpected global partition: packed=(%d,%d) ground=%d", len(packed[0]), len(packed[1]), len(ground))
	}
	if len(packed[0]) < len(packed[1]) {
		t.Fatalf("larger generic container should receive >= items than smaller one: %d vs %d", len(packed[0]), len(packed[1]))
	}
}
