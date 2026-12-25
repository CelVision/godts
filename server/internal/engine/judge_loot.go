package engine

import (
	"math"
	"math/rand"
	"sort"
	"strings"

	"dts2d/internal/config"
)

// ExpandPoolDeck expands a finite-stock slice of LootPoolEntry into a shuffled draw-without-replacement deck.
// Pure function: does not mutate input slices or world state.
func ExpandPoolDeck(entries []config.LootPoolEntry, templatesByTag map[string][]*config.ItemTemplate, rng *rand.Rand) []config.ItemSpec {
	return ExpandPoolDeckWithOptions(entries, templatesByTag, rng, true)
}

// ExpandPoolDeckWithOptions expands a finite stock deck and optionally keeps
// authored entry order. Migrated map pools use ordered draws to preserve the
// historical placement of named fixed drops while catalog pools stay random.
func ExpandPoolDeckWithOptions(entries []config.LootPoolEntry, templatesByTag map[string][]*config.ItemTemplate, rng *rand.Rand, shuffle bool) []config.ItemSpec {
	total := 0
	for _, e := range entries {
		if e.Count > 0 {
			total += e.Count
		}
	}
	if total == 0 {
		return nil
	}
	deck := make([]config.ItemSpec, 0, total)
	for _, e := range entries {
		if e.Count <= 0 {
			continue
		}
		tag := strings.TrimSpace(e.FromTag)
		if tag != "" {
			cands := templatesByTag[tag]
			if len(cands) == 0 {
				continue
			}
			// Draw without replacement cycles across candidates when Count > len(cands).
			order := make([]int, len(cands))
			for i := range order {
				order[i] = i
			}
			if rng != nil && len(order) > 1 {
				rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
			}
			for j := 0; j < e.Count; j++ {
				if j > 0 && j%len(order) == 0 && rng != nil && len(order) > 1 {
					rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
				}
				tmpl := cands[order[j%len(order)]]
				it := itemSpecFromTemplate(tmpl)
				deck = append(deck, it)
			}
			continue
		}
		for j := 0; j < e.Count; j++ {
			it := e.Item.Clone()
			_ = it.Compile()
			deck = append(deck, it)
		}
	}
	if shuffle && rng != nil && len(deck) > 1 {
		rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	}
	return deck
}

func itemSpecFromTemplate(tmpl *config.ItemTemplate) config.ItemSpec {
	if tmpl == nil {
		return config.ItemSpec{}
	}
	it := config.ItemSpec{
		TemplateID:  tmpl.TemplateID,
		OriginName:  tmpl.Name,
		Name:        tmpl.Name,
		Kind:        tmpl.Kind,
		Effect:      tmpl.Effect,
		Stack:       tmpl.Stack,
		Flags:       append([]string(nil), tmpl.Flags...),
		Meta:        tmpl.Meta,
		BehaviorID:  tmpl.BehaviorID,
		Params:      tmpl.Params.Clone(),
		WeaponClass: tmpl.WeaponClass,
		Barrage:     tmpl.Barrage.Clone(),
		FlagsMask:   tmpl.FlagsMask,
	}
	_ = it.Compile()
	return it
}

// ComputeProportionalQuotas distributes min(totalItems, sum(capacities)) fairly across heterogeneous-capacity
// containers using the largest-remainder method, strictly enforcing quota[i] <= capacities[i].
func ComputeProportionalQuotas(totalItems int, capacities []int) []int {
	n := len(capacities)
	quotas := make([]int, n)
	if totalItems <= 0 || n == 0 {
		return quotas
	}
	totalCap := 0
	for _, c := range capacities {
		if c > 0 {
			totalCap += c
		}
	}
	if totalCap <= 0 {
		return quotas
	}
	target := totalItems
	if target > totalCap {
		target = totalCap
	}

	type remEntry struct {
		idx  int
		frac float64
		cap  int
	}
	rems := make([]remEntry, 0, n)
	assigned := 0
	for i, c := range capacities {
		if c <= 0 {
			continue
		}
		exact := float64(target) * float64(c) / float64(totalCap)
		base := int(math.Floor(exact))
		if base > c {
			base = c
		}
		quotas[i] = base
		assigned += base
		rems = append(rems, remEntry{idx: i, frac: exact - float64(base), cap: c})
	}

	// Deterministic largest-remainder tie-break: higher fractional part, then larger capacity, then lower index.
	sort.Slice(rems, func(i, j int) bool {
		if math.Abs(rems[i].frac-rems[j].frac) > 1e-9 {
			return rems[i].frac > rems[j].frac
		}
		if rems[i].cap != rems[j].cap {
			return rems[i].cap > rems[j].cap
		}
		return rems[i].idx < rems[j].idx
	})

	leftover := target - assigned
	for _, r := range rems {
		if leftover <= 0 {
			break
		}
		if quotas[r.idx] < capacities[r.idx] {
			quotas[r.idx]++
			leftover--
		}
	}
	return quotas
}

// JudgeGroundItemIsHidden reports whether a ground item uses stealth Rule #11 presentation (ground_hidden).
func JudgeGroundItemIsHidden(tier string) bool {
	return tier == "ground_hidden"
}

// JudgeHiddenItemDisplayName masks ground_hidden item names over snapshots so players cannot sniff secrets.
func JudgeHiddenItemDisplayName(tier, realName string) string {
	if JudgeGroundItemIsHidden(tier) {
		return "可疑物品"
	}
	return realName
}

// AllocateDeckToContainers draws items without replacement from deck into primary containers proportionally,
// distributes any overflow round-robin across overflowCaps (never dumping all into one container),
// and returns any remaining unplaceable items in groundOverflow.
func AllocateDeckToContainers(
	deck []config.ItemSpec,
	primaryCaps []int,
	overflowCaps []int,
) (primary [][]config.ItemSpec, overflow [][]config.ItemSpec, groundOverflow []config.ItemSpec) {
	return AllocateDeckToContainersWithLimit(deck, primaryCaps, overflowCaps, 0)
}

// AllocateDeckToContainersWithLimit enforces Rule #12 maxPerContainer when maxPerContainer > 0,
// ensuring key sets or rare duplicates from the same pool scatter strictly across distinct containers.
func AllocateDeckToContainersWithLimit(
	deck []config.ItemSpec,
	primaryCaps []int,
	overflowCaps []int,
	maxPerContainer int,
) (primary [][]config.ItemSpec, overflow [][]config.ItemSpec, groundOverflow []config.ItemSpec) {
	primary = make([][]config.ItemSpec, len(primaryCaps))
	overflow = make([][]config.ItemSpec, len(overflowCaps))
	if len(deck) == 0 {
		return primary, overflow, nil
	}

	effPrimaryCaps := make([]int, len(primaryCaps))
	for i, c := range primaryCaps {
		if maxPerContainer > 0 && c > maxPerContainer {
			c = maxPerContainer
		}
		if c < 0 {
			c = 0
		}
		effPrimaryCaps[i] = c
	}

	quotas := ComputeProportionalQuotas(len(deck), effPrimaryCaps)
	cursor := 0
	for i, q := range quotas {
		if q <= 0 {
			continue
		}
		primary[i] = make([]config.ItemSpec, 0, q)
		for k := 0; k < q && cursor < len(deck); k++ {
			primary[i] = append(primary[i], deck[cursor].Clone())
			cursor++
		}
	}

	if cursor >= len(deck) {
		return primary, overflow, nil
	}

	// Distribute overflow round-robin across overflow containers so no single box absorbs everything.
	remOverflowCaps := make([]int, len(overflowCaps))
	for i, c := range overflowCaps {
		if maxPerContainer > 0 && c > maxPerContainer {
			c = maxPerContainer
		}
		if c < 0 {
			c = 0
		}
		remOverflowCaps[i] = c
	}
	for cursor < len(deck) {
		progressed := false
		for i := range remOverflowCaps {
			if cursor >= len(deck) {
				break
			}
			if remOverflowCaps[i] > 0 {
				overflow[i] = append(overflow[i], deck[cursor].Clone())
				remOverflowCaps[i]--
				cursor++
				progressed = true
			}
		}
		if !progressed {
			break
		}
	}

	for cursor < len(deck) {
		groundOverflow = append(groundOverflow, deck[cursor].Clone())
		cursor++
	}
	return primary, overflow, groundOverflow
}

// PartitionGlobalDeck packs up to min(round(len(deck)*packRatio), sum(genericCaps)) items from a global random
// pool into generic random containers (e.g. cardboard_box / trash_can / storage_crate) proportionally,
// returning all remaining items in groundScatter for open-ground spawning.
func PartitionGlobalDeck(
	deck []config.ItemSpec,
	genericCaps []int,
	packRatio float64,
) (packed [][]config.ItemSpec, groundScatter []config.ItemSpec) {
	packed = make([][]config.ItemSpec, len(genericCaps))
	if len(deck) == 0 {
		return packed, nil
	}
	if packRatio <= 0 || len(genericCaps) == 0 {
		out := make([]config.ItemSpec, len(deck))
		for i := range deck {
			out[i] = deck[i].Clone()
		}
		return packed, out
	}
	if packRatio > 1 {
		packRatio = 1
	}
	packCount := int(math.Round(float64(len(deck)) * packRatio))
	if packCount > len(deck) {
		packCount = len(deck)
	}
	quotas := ComputeProportionalQuotas(packCount, genericCaps)
	cursor := 0
	for i, q := range quotas {
		if q <= 0 {
			continue
		}
		packed[i] = make([]config.ItemSpec, 0, q)
		for k := 0; k < q && cursor < len(deck); k++ {
			packed[i] = append(packed[i], deck[cursor].Clone())
			cursor++
		}
	}
	if cursor < len(deck) {
		groundScatter = make([]config.ItemSpec, 0, len(deck)-cursor)
		for cursor < len(deck) {
			groundScatter = append(groundScatter, deck[cursor].Clone())
			cursor++
		}
	}
	return packed, groundScatter
}

// ContainerMatchesPoolTags reports whether a container's tags intersect poolTags (empty poolTags matches any).
func ContainerMatchesPoolTags(containerTags []string, poolTags []string) bool {
	if len(poolTags) == 0 {
		return true
	}
	for _, pt := range poolTags {
		for _, ct := range containerTags {
			if ct == pt {
				return true
			}
		}
	}
	return false
}

// JudgeContainerDormant reports whether a container must stay sealed/un-interactable at restrictStage.
// Protects against stale dormant flags when unlockStage is greater than the current restriction stage.
func JudgeContainerDormant(dormant bool, unlockStage, restrictStage int) bool {
	return dormant || (unlockStage > 0 && restrictStage < unlockStage)
}
