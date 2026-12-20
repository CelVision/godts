package engine

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"dts2d/internal/config"
)

// TitleEntryPlan is the parsed, strongly-typed starter loadout delta extracted from TitleSpec.EntryBonus.
type TitleEntryPlan struct {
	ProfDeltas map[string]int
	MoneyDelta int
	Equip      map[string]config.ItemSpec
	Items      []config.ItemSpec
	Cheater    bool
}

func parseLegacyTitleDelta(v any) int {
	switch val := v.(type) {
	case int:
		return val
	case int64:
		return int(val)
	case float64:
		return int(val)
	case string:
		s := strings.TrimSpace(val)
		if strings.HasPrefix(s, "[:+=:]") {
			s = strings.TrimSpace(strings.TrimPrefix(s, "[:+=:]"))
		} else if strings.HasPrefix(s, "+") {
			s = strings.TrimSpace(strings.TrimPrefix(s, "+"))
		}
		if n, err := strconv.Atoi(s); err == nil {
			return n
		}
	}
	return 0
}

func parseLegacyTitleItem(raw map[string]any, prefix, kindKey, effKey, stkKey, flagKey string) (config.ItemSpec, bool) {
	name, ok := raw[prefix].(string)
	if !ok || strings.TrimSpace(name) == "" {
		return config.ItemSpec{}, false
	}
	kind, _ := raw[kindKey].(string)
	eff := parseLegacyTitleDelta(raw[effKey])
	stk := 1
	if rawStk, exists := raw[stkKey]; exists {
		if s, isStr := rawStk.(string); isStr && (s == "∞" || s == "-1") {
			stk = -1
		} else {
			stk = parseLegacyTitleDelta(rawStk)
		}
	}
	if stk == 0 {
		stk = 1
	}
	var flags []string
	if fStr, ok := raw[flagKey].(string); ok && fStr != "" {
		for _, r := range fStr {
			flags = append(flags, string(r))
		}
	}
	it := config.ItemSpec{
		Name:   strings.TrimSpace(name),
		Kind:   strings.TrimSpace(kind),
		Effect: eff,
		Stack:  stk,
		Flags:  flags,
	}
	_ = it.Compile()
	return it, true
}

// ParseTitleEntryBonus safely parses legacy PHP-style title entryBonus maps into a typed TitleEntryPlan.
// Pure predicate: mutates no state and acquires no locks.
func ParseTitleEntryBonus(raw map[string]any) TitleEntryPlan {
	plan := TitleEntryPlan{
		ProfDeltas: make(map[string]int),
		Equip:      make(map[string]config.ItemSpec),
	}
	if len(raw) == 0 {
		return plan
	}
	for _, pair := range [][2]string{
		{"wp", "WP"}, {"wk", "WK"}, {"wc", "WC"}, {"wg", "WG"}, {"wd", "WD"}, {"wf", "WF"},
	} {
		if v, ok := raw[pair[0]]; ok {
			if d := parseLegacyTitleDelta(v); d != 0 {
				plan.ProfDeltas[pair[1]] = d
			}
		}
	}
	if mv, ok := raw["money"]; ok {
		plan.MoneyDelta = parseLegacyTitleDelta(mv)
	}
	if cp, ok := raw["clbpara"].(map[string]any); ok {
		if parseLegacyTitleDelta(cp["cheater"]) > 0 {
			plan.Cheater = true
		}
	}
	equipSpecs := [][6]string{
		{"weapon", "wep", "wepk", "wepe", "weps", "wepsk"},
		{"body", "arb", "arbk", "arbe", "arbs", "arbsk"},
		{"head", "arh", "arhk", "arhe", "arhs", "arhsk"},
		{"arm", "ara", "arak", "arae", "aras", "arask"},
		{"foot", "arf", "arfk", "arfe", "arfs", "arfsk"},
		{"accessory", "art", "artk", "arte", "arts", "artsk"},
	}
	for _, es := range equipSpecs {
		if it, ok := parseLegacyTitleItem(raw, es[1], es[2], es[3], es[4], es[5]); ok {
			plan.Equip[es[0]] = it
		}
	}
	for i := 1; i <= 6; i++ {
		idx := strconv.Itoa(i)
		if it, ok := parseLegacyTitleItem(raw, "itm"+idx, "itmk"+idx, "itme"+idx, "itms"+idx, "itmsk"+idx); ok {
			plan.Items = append(plan.Items, it)
		}
	}
	return plan
}

// JudgeTitleShopDiscountPrice applies the 5% title_shop_haggle discount (minimum 1 gold).
// Pure predicate: mutates no state and acquires no locks.
func JudgeTitleShopDiscountPrice(basePrice int, hasHaggle bool) int {
	if basePrice <= 0 || !hasHaggle {
		return basePrice
	}
	discounted := int(math.Floor(float64(basePrice) * 0.95))
	if discounted < 1 {
		return 1
	}
	return discounted
}

// JudgeTitleCorpseLootSec shortens corpse loot channel duration by 25% when title_corpse_speed is owned.
// Pure predicate: mutates no state and acquires no locks.
func JudgeTitleCorpseLootSec(baseSec float64, hasCorpseSpeed bool) float64 {
	if !hasCorpseSpeed || baseSec <= 0 {
		return baseSec
	}
	return math.Max(0.15, baseSec*0.75)
}

// FormatTitleDiceLog produces a concise debug dice-roll line for title_dice_sight (ID 69).
func FormatTitleDiceLog(label string, roll, threshold int) string {
	return fmt.Sprintf("【奇迹观测】%s 骰点 %d / %d", label, roll, threshold)
}
