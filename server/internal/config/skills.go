package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// SkillScope classifies who may own and trigger a unified skill module.
type SkillScope string

const (
	SkillScopeShared     SkillScope = "shared"
	SkillScopePlayerOnly SkillScope = "player_only"
	SkillScopeNpcOnly    SkillScope = "npc_only"
	SkillScopeTitleOnly  SkillScope = "title_only"
	SkillScopeStatus     SkillScope = "status"
)

// SkillAITriggerDef defines how NPC AI autonomously evaluates and telegraphs a skill.
// Ignored by player-side manual controls.
type SkillAITriggerDef struct {
	Policy         string  `json:"policy,omitempty"` // "passive" | "auto_battle_cast" | "hp_below" | "range_band" | "on_hit_counter" | "periodic_cd" | "on_death" | "telegraph_sequence"
	CDSec          float64 `json:"cdSec,omitempty"`
	MinRangeM      float64 `json:"minRangeM,omitempty"`
	MaxRangeM      float64 `json:"maxRangeM,omitempty"`
	HPPctMax       float64 `json:"hpPctMax,omitempty"` // 0 means no HP gate (1.0 = 100%)
	Weight         int     `json:"weight,omitempty"`
	TelegraphKind  string  `json:"telegraphKind,omitempty"` // "" | "telegraph_circle" | "telegraph_sector" | "telegraph_laser" | "telegraph_laser_crit"
	WindupSec      float64 `json:"windupSec,omitempty"`
	UseRage        bool    `json:"useRage,omitempty"` // false = independent CD default; true = enforce RageCost
	RageCost       int     `json:"rageCost,omitempty"`
	IgnoreResource *bool   `json:"ignoreResource,omitempty"`
	WarnKanji      bool    `json:"warnKanji,omitempty"`
}

// SkillModuleDef is the canonical, data-driven definition for a unified player/NPC/title skill.
type SkillModuleDef struct {
	ID           string             `json:"id"`
	Name         string             `json:"name"`
	Desc         string             `json:"desc"`
	Scope        SkillScope         `json:"scope"`
	Kind         string             `json:"kind"` // "passive" | "battle" | "active" | "switch" | "mobility" | "aura" | "on_death" | "status"
	DIYAllowed   bool               `json:"diyAllowed"`
	WeaponKinds  []string           `json:"weaponKinds,omitempty"`
	MaxLevel     int                `json:"maxLevel,omitempty"`
	UpgradeCosts []int              `json:"upgradeCosts,omitempty"`
	MutexWith    []string           `json:"mutexWith,omitempty"`
	RageCost     int                `json:"rageCost,omitempty"`
	SPCost       int                `json:"spCost,omitempty"`
	CooldownSec  float64            `json:"cooldownSec,omitempty"`
	Params       map[string]any     `json:"params,omitempty"`
	AITrigger    *SkillAITriggerDef `json:"aiTrigger,omitempty"`
}

// SkillCatalog is loaded from server/data/skills.json.
type SkillCatalog struct {
	Version     string           `json:"version"`
	Skills      []SkillModuleDef `json:"skills"`
	ClubGrants  map[int][]string `json:"clubGrants,omitempty"`
	TitleGrants map[int][]string `json:"titleGrants,omitempty"`
}

// NpcSkillGrant is the structured DIY NPC skill attachment stored in npcs.json (`NpcDef.Skills`).
type NpcSkillGrant struct {
	ID         string             `json:"id"`
	Level      int                `json:"level,omitempty"`
	Choice     string             `json:"choice,omitempty"`
	Active     *bool              `json:"active,omitempty"`
	Params     map[string]any     `json:"params,omitempty"`
	AIOverride *SkillAITriggerDef `json:"aiOverride,omitempty"`
}

var validSkillScopes = map[SkillScope]bool{
	SkillScopeShared:     true,
	SkillScopePlayerOnly: true,
	SkillScopeNpcOnly:    true,
	SkillScopeTitleOnly:  true,
	SkillScopeStatus:     true,
}

func loadSkillsCatalog(dataDir string, gd *GameData) error {
	path := filepath.Join(dataDir, "skills.json")
	if err := readJSON(path, &gd.Skills); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("load skills.json: %w", err)
	}
	for i := range gd.Skills.Skills {
		def := &gd.Skills.Skills[i]
		def.ID = strings.TrimSpace(def.ID)
		if def.ID == "" {
			return fmt.Errorf("skills.json entry %d has empty id", i)
		}
		if !validSkillScopes[def.Scope] {
			return fmt.Errorf("skills.json skill %q has invalid scope %q", def.ID, def.Scope)
		}
		if _, dup := gd.SkillsByID[def.ID]; dup {
			return fmt.Errorf("skills.json duplicate skill id %q", def.ID)
		}
		gd.SkillsByID[def.ID] = def
	}
	for cid, ids := range gd.Skills.ClubGrants {
		for _, sid := range ids {
			if _, ok := gd.SkillsByID[sid]; !ok {
				return fmt.Errorf("skills.json clubGrants[%d] references unknown skill %q", cid, sid)
			}
		}
	}
	for tid, ids := range gd.Skills.TitleGrants {
		for _, sid := range ids {
			if _, ok := gd.SkillsByID[sid]; !ok {
				return fmt.Errorf("skills.json titleGrants[%d] references unknown skill %q", tid, sid)
			}
		}
	}
	return nil
}

func legacySkillParamInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	default:
		return 0
	}
}

func normalizeLegacyParamKey(k string) string {
	switch k {
	case "active-t":
		return "active_t"
	case "svars":
		return "svar"
	default:
		return k
	}
}

// ResolveNpcSkills merges legacy NpcDef.ClubSkills with structured NpcDef.Skills.
// Legacy keys ("active-t" -> "active_t", "svars" -> "svar") are normalized automatically.
// Entries in NpcDef.Skills override legacy ClubSkills on identical IDs.
func ResolveNpcSkills(def *NpcDef) []NpcSkillGrant {
	if def == nil {
		return nil
	}
	merged := make(map[string]NpcSkillGrant, len(def.ClubSkills)+len(def.Skills))
	order := make([]string, 0, len(def.ClubSkills)+len(def.Skills))

	add := func(g NpcSkillGrant) {
		g.ID = strings.TrimSpace(g.ID)
		if g.ID == "" {
			return
		}
		if _, exists := merged[g.ID]; !exists {
			order = append(order, g.ID)
		}
		merged[g.ID] = g
	}

	for skID, raw := range def.ClubSkills {
		grant := NpcSkillGrant{ID: skID}
		if m, ok := raw.(map[string]any); ok {
			params := make(map[string]any, len(m))
			for pk, pv := range m {
				nk := normalizeLegacyParamKey(pk)
				switch nk {
				case "lvl":
					if lv := legacySkillParamInt(pv); lv > 0 {
						grant.Level = lv
					}
				case "active":
					b := legacySkillParamInt(pv) > 0
					grant.Active = &b
				case "choice":
					if cs, ok := pv.(string); ok {
						grant.Choice = cs
					}
				default:
					params[nk] = pv
				}
			}
			if len(params) > 0 {
				grant.Params = params
			}
		}
		add(grant)
	}

	for _, g := range def.Skills {
		add(g)
	}

	out := make([]NpcSkillGrant, 0, len(order))
	for _, id := range order {
		out = append(out, merged[id])
	}
	return out
}

// ValidateNpcSkillGrants enforces that DIY NPC skill attachments reference known, NPC-allowed skills.
func (gd *GameData) ValidateNpcSkillGrants(grants []NpcSkillGrant) error {
	if len(grants) == 0 {
		return nil
	}
	if gd == nil || len(gd.SkillsByID) == 0 {
		return fmt.Errorf("技能目录尚未加载")
	}
	seen := make(map[string]bool, len(grants))
	for _, g := range grants {
		id := strings.TrimSpace(g.ID)
		if id == "" {
			return fmt.Errorf("技能 ID 不能为空")
		}
		if seen[id] {
			return fmt.Errorf("技能 %q 重复配置", id)
		}
		seen[id] = true
		def, ok := gd.SkillsByID[id]
		if !ok {
			return fmt.Errorf("未知技能模组 %q", id)
		}
		if def.Scope == SkillScopePlayerOnly || def.Scope == SkillScopeTitleOnly {
			return fmt.Errorf("技能 %q（%s）仅限玩家或头衔独占，不可装配到 NPC", def.Name, id)
		}
		if !def.DIYAllowed {
			return fmt.Errorf("技能 %q（%s）未开放 DIY NPC 装配", def.Name, id)
		}
		if g.Level < 0 {
			return fmt.Errorf("技能 %q 等级不能为负数", id)
		}
		if def.MaxLevel > 0 && g.Level > def.MaxLevel {
			return fmt.Errorf("技能 %q 等级 %d 超过上限 %d", id, g.Level, def.MaxLevel)
		}
	}
	return nil
}

// MergeSkillAITrigger merges a skill's default AI trigger with an optional per-NPC override.
func MergeSkillAITrigger(base, override *SkillAITriggerDef) SkillAITriggerDef {
	var out SkillAITriggerDef
	if base != nil {
		out = *base
	}
	if override == nil {
		return out
	}
	if override.Policy != "" {
		out.Policy = override.Policy
	}
	if override.CDSec > 0 {
		out.CDSec = override.CDSec
	}
	if override.MinRangeM > 0 {
		out.MinRangeM = override.MinRangeM
	}
	if override.MaxRangeM > 0 {
		out.MaxRangeM = override.MaxRangeM
	}
	if override.HPPctMax > 0 {
		out.HPPctMax = override.HPPctMax
	}
	if override.Weight > 0 {
		out.Weight = override.Weight
	}
	if override.TelegraphKind != "" {
		out.TelegraphKind = override.TelegraphKind
	}
	if override.WindupSec > 0 {
		out.WindupSec = override.WindupSec
	}
	if override.UseRage {
		out.UseRage = true
	}
	if override.RageCost > 0 {
		out.RageCost = override.RageCost
	}
	if override.IgnoreResource != nil {
		cp := *override.IgnoreResource
		out.IgnoreResource = &cp
	}
	if override.WarnKanji {
		out.WarnKanji = true
	}
	return out
}
