package lobby

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/protocol"
)

type PublicItemSourceRef struct {
	Kind   string `json:"kind"` // "map" | "shop" | "npc" | "recipe" | "special"
	Label  string `json:"label"`
	Detail string `json:"detail,omitempty"`
}

type EncyclopediaItemSummary struct {
	TemplateID  string   `json:"templateId,omitempty"`
	Name        string   `json:"name"`
	Kind        string   `json:"kind"`
	KindLabel   string   `json:"kindLabel"`
	WeaponClass string   `json:"weaponClass,omitempty"`
	Effect      int      `json:"effect"`
	Stack       int      `json:"stack"`
	Flags       []string `json:"flags,omitempty"`
	Meta        string   `json:"meta,omitempty"`
}

type EncyclopediaMapItemSpawn struct {
	AreaStage int                     `json:"areaStage"`
	Count     int                     `json:"count"`
	SpawnTier string                  `json:"spawnTier"`
	Item      EncyclopediaItemSummary `json:"item"`
}

type EncyclopediaMapNpcSpawn struct {
	TypeID int    `json:"typeId"`
	Name   string `json:"name"`
	Tier   string `json:"tier"`
	Stage  string `json:"stage"` // "init" | "add" | "fixed"
	Count  int    `json:"count"`
}

type EncyclopediaMapEntry struct {
	ID          int                        `json:"id"`
	Name        string                     `json:"name"`
	Tag         string                     `json:"tag,omitempty"`
	GridCoord   string                     `json:"gridCoord,omitempty"`
	Description string                     `json:"description,omitempty"`
	BgUrl       string                     `json:"bgUrl,omitempty"`
	IsIndoor    bool                       `json:"isIndoor"`
	HasShop     bool                       `json:"hasShop"`
	Flags       []string                   `json:"flags,omitempty"`
	Events      []string                   `json:"events,omitempty"`
	AttackMod   int                        `json:"attackMod"`
	DefendMod   int                        `json:"defendMod"`
	FindMod     int                        `json:"findMod"`
	HideMod     int                        `json:"hideMod"`
	ItemSpawns  []EncyclopediaMapItemSpawn `json:"itemSpawns"`
	NpcSpawns   []EncyclopediaMapNpcSpawn  `json:"npcSpawns"`
}

type EncyclopediaNpcEntry struct {
	ID            int                       `json:"id"`
	TypeID        int                       `json:"typeId"`
	Name          string                    `json:"name"`
	Gender        string                    `json:"gender,omitempty"`
	Avatar        int                       `json:"avatar"`
	AvatarUrl     string                    `json:"avatarUrl"`
	ClubID        int                       `json:"clubId"`
	ClubName      string                    `json:"clubName"`
	Tier          string                    `json:"tier"`
	Description   string                    `json:"description,omitempty"`
	Level         int                       `json:"level"`
	HP            int                       `json:"hp"`
	MaxHP         int                       `json:"maxHp"`
	MaxSP         int                       `json:"maxSp"`
	Att           int                       `json:"att"`
	Def           int                       `json:"def"`
	ArmorDef      int                       `json:"armorDef"`
	Money         int                       `json:"money"`
	Proficiencies config.NpcProficiencies   `json:"proficiencies"`
	Weapon        *EncyclopediaItemSummary  `json:"weapon,omitempty"`
	Drops         []EncyclopediaItemSummary `json:"drops"`
	EvolveTo      string                    `json:"evolveTo,omitempty"`
	SpawnSummary  []string                  `json:"spawnSummary"`
	Quotes        map[string]string         `json:"quotes,omitempty"`
}

type EncyclopediaItemEntry struct {
	TemplateID  string                `json:"templateId"`
	Name        string                `json:"name"`
	Kind        string                `json:"kind"`
	KindLabel   string                `json:"kindLabel"`
	Category    string                `json:"category"` // "weapon"|"armor"|"accessory"|"supply"|"poison"|"ammo"|"trap"|"special"
	WeaponClass string                `json:"weaponClass,omitempty"`
	Effect      int                   `json:"effect"`
	Stack       int                   `json:"stack"`
	Flags       []string              `json:"flags,omitempty"`
	Meta        string                `json:"meta,omitempty"`
	Tags        []string              `json:"tags,omitempty"`
	Sources     []PublicItemSourceRef `json:"sources"`
}

func summarizePublicItem(it config.ItemSpec) EncyclopediaItemSummary {
	return EncyclopediaItemSummary{
		TemplateID:  it.TemplateID,
		Name:        it.Name,
		Kind:        it.Kind,
		KindLabel:   engine.ItemKindShortLabel(it.Kind),
		WeaponClass: it.WeaponClass,
		Effect:      it.Effect,
		Stack:       it.Stack,
		Flags:       append([]string(nil), it.Flags...),
		Meta:        it.Meta,
	}
}

func itemCategoryForKind(kind string) string {
	k := strings.ToUpper(strings.TrimSpace(kind))
	switch {
	case strings.HasPrefix(k, "W"):
		return "weapon"
	case strings.HasPrefix(k, "D"):
		return "armor"
	case strings.HasPrefix(k, "A"):
		return "accessory"
	case strings.HasPrefix(k, "H"):
		return "supply"
	case strings.HasPrefix(k, "P"):
		return "poison"
	case strings.HasPrefix(k, "G"):
		return "ammo"
	case strings.HasPrefix(k, "T"):
		return "trap"
	default:
		return "special"
	}
}

func buildPublicFlagLabels(gd *config.GameData) map[string]string {
	labels := map[string]string{
		"+": "技抽（双方熟练度压制开方）",
		"*": "魂抽（无效武器与饰品属性）",
		"-": "心抽（无效防具属性）",
		"N": "冲击（20% 概率无视防具减半护甲）",
		"n": "物穿（25% 概率物理穿透抹除与减伤）",
		"y": "属穿（25% 概率属性穿透防具抗性）",
		"B": "物抹（75% 概率物理攻击完全无效）",
		"b": "属抹（75% 概率属性伤害免疫）",
		"A": "全物理防御减半（90% 触发）",
		"a": "全属性防御减半（90% 触发）",
		"h": "伤害控制（高伤触发封顶保护）",
		"H": "噬血反噬减免（反伤降至 1/10）",
		"c": "集气（强化怒气收益与重击特性）",
		"r": "连击（多段连续攻击）",
		"o": "无限魔力弹匣（免换弹补给消耗）",
		"d": "爆炸属性（附带爆炸与范围震荡）",
		"u": "火焰属性（附加烧伤异常）",
		"i": "冻气属性（附加冻结异常）",
		"p": "带毒属性（附加中毒异常）",
		"e": "电击属性（附加麻痹异常）",
		"w": "音波属性（附加混乱异常）",
		"f": "消音/隐匿特性",
		"Z": "特殊免疫标记",
	}
	if gd != nil {
		for fl, kind := range gd.CombatMath.DefKind {
			if fl != "" && kind != "" {
				if _, exists := labels[fl]; !exists {
					labels[fl] = fmt.Sprintf("物理防御(%s)", kind)
				}
			}
		}
		for fl, kind := range gd.CombatMath.ExDefKind {
			if fl != "" && kind != "" {
				if _, exists := labels[fl]; !exists {
					labels[fl] = fmt.Sprintf("属性防御(%s)", kind)
				}
			}
		}
	}
	return labels
}

func buildPublicItemSources(gd *config.GameData) map[string][]PublicItemSourceRef {
	out := make(map[string][]PublicItemSourceRef)
	if gd == nil {
		return out
	}
	seen := make(map[string]map[string]bool)
	addSource := func(name, kind, label, detail string) {
		n := strings.TrimSpace(name)
		if n == "" {
			return
		}
		key := kind + "|" + label + "|" + detail
		if seen[n] == nil {
			seen[n] = make(map[string]bool)
		}
		if seen[n][key] {
			return
		}
		seen[n][key] = true
		out[n] = append(out[n], PublicItemSourceRef{
			Kind:   kind,
			Label:  label,
			Detail: detail,
		})
	}

	// 1. Maps (including map 99 random pool)
	for _, m := range gd.Maps {
		if len(m.Branches) == 0 {
			continue
		}
		br := m.Branches[0]
		for _, sp := range br.ItemSpawns {
			if sp.Item.Name == "" {
				continue
			}
			if m.ID == 99 {
				addSource(sp.Item.Name, "map", "全图随机池", fmt.Sprintf("阶段 %d 刷新 ×%d", sp.AreaStage, sp.Count))
			} else {
				addSource(sp.Item.Name, "map", m.Name, fmt.Sprintf("%d 禁 · %s ×%d", sp.AreaStage, sp.SpawnTier, sp.Count))
			}
		}
	}

	// 2. Shops
	catNames := make(map[int]string, len(gd.Shops.Categories))
	for _, c := range gd.Shops.Categories {
		catNames[c.Kind] = c.Name
	}
	for _, si := range gd.Shops.Items {
		if si.Item.Name == "" {
			continue
		}
		cat := catNames[si.Kind]
		if cat == "" {
			cat = "商店"
		}
		addSource(si.Item.Name, "shop", fmt.Sprintf("商店 · %s", cat), fmt.Sprintf("价格 %d（%d 禁解锁）", si.Price, si.Area))
	}

	// 3. NPC Drops
	for _, npc := range gd.NPCs.NPCs {
		for _, d := range npc.Drops {
			if d.Name == "" {
				continue
			}
			addSource(d.Name, "npc", fmt.Sprintf("NPC · %s", npc.Name), fmt.Sprintf("Lv.%d", npc.Stats.Level))
		}
	}

	// 4. Non-hidden Recipes
	for _, rec := range gd.Recipes.Recipes {
		if strings.EqualFold(rec.Class, "hidden") || rec.Result.Name == "" {
			continue
		}
		addSource(rec.Result.Name, "recipe", "道具合成", strings.Join(rec.Stuff, " + "))
	}

	// 5. Special craft
	for _, sr := range gd.SpecialCraft.Synchro {
		if sr.Result.Name != "" {
			addSource(sr.Result.Name, "special", fmt.Sprintf("同调合成 ★%d", sr.Star), sr.ReqTuner)
		}
	}
	for _, or := range gd.SpecialCraft.Overlay {
		if or.Result.Name != "" {
			addSource(or.Result.Name, "special", fmt.Sprintf("超量合成 ★%d", or.Star), fmt.Sprintf("×%d 素材", or.MaterialCount))
		}
	}
	for _, wr := range gd.SpecialCraft.WepChange {
		if wr.Result.Name != "" {
			addSource(wr.Result.Name, "special", "武器变形", wr.From)
		}
	}

	return out
}

func (s *Server) handleConfigMaps(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	gd := s.currentGameData()
	if gd == nil {
		writeJSON(w, http.StatusOK, protocol.EncyclopediaMapsResponse[EncyclopediaMapEntry]{
			Total: 0,
			Maps:  []EncyclopediaMapEntry{},
		})
		return
	}

	// Map NPC typeId -> representative NPC metadata
	npcByType := make(map[int]config.NpcDef)
	for _, npc := range gd.NPCs.NPCs {
		if _, exists := npcByType[npc.TypeID]; !exists {
			npcByType[npc.TypeID] = npc
		}
	}

	mapsSorted := make([]config.MapDef, len(gd.Maps))
	copy(mapsSorted, gd.Maps)
	sort.Slice(mapsSorted, func(i, j int) bool { return mapsSorted[i].ID < mapsSorted[j].ID })

	out := make([]EncyclopediaMapEntry, 0, len(mapsSorted))
	for _, m := range mapsSorted {
		entry := EncyclopediaMapEntry{
			ID:         m.ID,
			Name:       m.Name,
			Tag:        m.Tag,
			HasShop:    m.ID == 0 || strings.EqualFold(m.Tag, "shop"),
			ItemSpawns: make([]EncyclopediaMapItemSpawn, 0),
			NpcSpawns:  make([]EncyclopediaMapNpcSpawn, 0),
		}
		if m.ID >= 0 {
			if m.ID < len(gd.CombatMath.PlsAttackModifier) {
				entry.AttackMod = gd.CombatMath.PlsAttackModifier[m.ID]
			}
			if m.ID < len(gd.CombatMath.PlsDefendModifier) {
				entry.DefendMod = gd.CombatMath.PlsDefendModifier[m.ID]
			}
			if m.ID < len(gd.CombatMath.PlsFindModifier) {
				entry.FindMod = gd.CombatMath.PlsFindModifier[m.ID]
			}
			if m.ID < len(gd.CombatMath.PlsHideModifier) {
				entry.HideMod = gd.CombatMath.PlsHideModifier[m.ID]
			}
		}

		if len(m.Branches) > 0 {
			br := m.Branches[0]
			entry.GridCoord = br.GridCoord
			entry.Description = br.Description
			entry.IsIndoor = br.IsIndoor
			entry.Flags = append([]string(nil), br.Flags...)
			entry.Events = append([]string(nil), br.Events...)
			if m.ID != 99 {
				if br.BG != "" {
					entry.BgUrl = "/img/location/" + br.BG + ".jpg"
				} else {
					entry.BgUrl = fmt.Sprintf("/img/location/%d.jpg", m.ID)
				}
			}

			// Aggregate item spawns by (areaStage, spawnTier, name, kind) to avoid duplicate bloat while keeping accuracy.
			type aggKey struct {
				stage int
				tier  string
				name  string
				kind  string
			}
			aggIdx := make(map[aggKey]int)
			for _, sp := range br.ItemSpawns {
				if sp.Item.Name == "" {
					continue
				}
				k := aggKey{stage: sp.AreaStage, tier: sp.SpawnTier, name: sp.Item.Name, kind: sp.Item.Kind}
				if idx, ok := aggIdx[k]; ok {
					entry.ItemSpawns[idx].Count += sp.Count
					continue
				}
				aggIdx[k] = len(entry.ItemSpawns)
				entry.ItemSpawns = append(entry.ItemSpawns, EncyclopediaMapItemSpawn{
					AreaStage: sp.AreaStage,
					Count:     sp.Count,
					SpawnTier: sp.SpawnTier,
					Item:      summarizePublicItem(sp.Item),
				})
			}
			sort.Slice(entry.ItemSpawns, func(i, j int) bool {
				if entry.ItemSpawns[i].AreaStage != entry.ItemSpawns[j].AreaStage {
					return entry.ItemSpawns[i].AreaStage < entry.ItemSpawns[j].AreaStage
				}
				return entry.ItemSpawns[i].Item.Name < entry.ItemSpawns[j].Item.Name
			})

			npcSeen := make(map[string]bool)
			for tid, cnt := range br.NPCSpawns {
				if cnt <= 0 {
					continue
				}
				npc := npcByType[tid]
				nm := npc.Name
				if nm == "" {
					nm = fmt.Sprintf("NPC #%d", tid)
				}
				tier := npc.AIProfile.Tier
				if tier == "" {
					tier = "npc"
				}
				npcSeen[fmt.Sprintf("fixed|%d", tid)] = true
				entry.NpcSpawns = append(entry.NpcSpawns, EncyclopediaMapNpcSpawn{
					TypeID: tid,
					Name:   nm,
					Tier:   tier,
					Stage:  "fixed",
					Count:  cnt,
				})
			}
			// Merge targeted spawn rules for this map
			for _, rule := range gd.SpawnRules.Rules {
				targeted := false
				switch rule.TargetMode {
				case "map_ids":
					for _, id := range rule.MapIDs {
						if id == m.ID {
							targeted = true
							break
						}
					}
				case "map_name":
					if rule.MapName != "" && rule.MapName == m.Name {
						targeted = true
					}
				}
				if !targeted {
					continue
				}
				stage := rule.SpawnStage
				if stage == "" {
					stage = "init"
				}
				key := fmt.Sprintf("%s|%d", stage, rule.TypeID)
				if npcSeen[key] {
					continue
				}
				npcSeen[key] = true
				npc := npcByType[rule.TypeID]
				nm := npc.Name
				if nm == "" {
					nm = fmt.Sprintf("NPC #%d", rule.TypeID)
				}
				tier := npc.AIProfile.Tier
				if tier == "" {
					tier = "npc"
				}
				entry.NpcSpawns = append(entry.NpcSpawns, EncyclopediaMapNpcSpawn{
					TypeID: rule.TypeID,
					Name:   nm,
					Tier:   tier,
					Stage:  stage,
					Count:  rule.Num,
				})
			}
			sort.Slice(entry.NpcSpawns, func(i, j int) bool {
				if entry.NpcSpawns[i].TypeID != entry.NpcSpawns[j].TypeID {
					return entry.NpcSpawns[i].TypeID < entry.NpcSpawns[j].TypeID
				}
				return entry.NpcSpawns[i].Stage < entry.NpcSpawns[j].Stage
			})
		}

		out = append(out, entry)
	}

	s.writeStaticConfigJSON(w, r, "maps", protocol.EncyclopediaMapsResponse[EncyclopediaMapEntry]{
		Version: gd.MapIndex.Version,
		Total:   len(out),
		Maps:    out,
	})
}

func buildNpcSpawnSummaries(gd *config.GameData) map[int][]string {
	out := make(map[int][]string)
	if gd == nil {
		return out
	}
	mapNames := make(map[int]string, len(gd.Maps))
	for _, m := range gd.Maps {
		mapNames[m.ID] = m.Name
	}
	seen := make(map[int]map[string]bool)
	push := func(tid int, text string) {
		if seen[tid] == nil {
			seen[tid] = make(map[string]bool)
		}
		if seen[tid][text] {
			return
		}
		seen[tid][text] = true
		out[tid] = append(out[tid], text)
	}

	for _, rule := range gd.SpawnRules.Rules {
		stageLabel := "开局刷新"
		if rule.SpawnStage == "add" {
			stageLabel = "禁区推进增援"
		}
		targetDesc := "随机安全区"
		switch rule.TargetMode {
		case "map_ids":
			names := make([]string, 0, len(rule.MapIDs))
			for _, id := range rule.MapIDs {
				if nm := mapNames[id]; nm != "" {
					names = append(names, nm)
				} else {
					names = append(names, fmt.Sprintf("图#%d", id))
				}
			}
			if len(names) > 0 {
				targetDesc = strings.Join(names, " / ")
			}
		case "map_name":
			if rule.MapName != "" {
				targetDesc = rule.MapName
			}
		}
		push(rule.TypeID, fmt.Sprintf("%s ×%d（%s）", stageLabel, rule.Num, targetDesc))
	}

	for _, m := range gd.Maps {
		if len(m.Branches) == 0 {
			continue
		}
		for tid, cnt := range m.Branches[0].NPCSpawns {
			if cnt > 0 {
				push(tid, fmt.Sprintf("常驻区域：%s ×%d", m.Name, cnt))
			}
		}
	}
	return out
}

func (s *Server) handleConfigNpcs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	gd := s.currentGameData()
	if gd == nil {
		writeJSON(w, http.StatusOK, protocol.EncyclopediaNpcsResponse[EncyclopediaNpcEntry]{
			Total: 0,
			NPCs:  []EncyclopediaNpcEntry{},
		})
		return
	}

	spawnSummaries := buildNpcSpawnSummaries(gd)
	npcsSorted := make([]config.NpcDef, len(gd.NPCs.NPCs))
	copy(npcsSorted, gd.NPCs.NPCs)
	sort.Slice(npcsSorted, func(i, j int) bool {
		if npcsSorted[i].TypeID != npcsSorted[j].TypeID {
			return npcsSorted[i].TypeID < npcsSorted[j].TypeID
		}
		return npcsSorted[i].ID < npcsSorted[j].ID
	})

	out := make([]EncyclopediaNpcEntry, 0, len(npcsSorted))
	for _, n := range npcsSorted {
		var wep *EncyclopediaItemSummary
		if n.Equipment.Weapon != nil && n.Equipment.Weapon.Name != "" {
			s := summarizePublicItem(*n.Equipment.Weapon)
			wep = &s
		}
		armorDef := 0
		for _, eq := range []*config.ItemSpec{n.Equipment.Body, n.Equipment.Head, n.Equipment.Arm, n.Equipment.Foot} {
			if eq != nil {
				armorDef += eq.Effect
			}
		}
		drops := make([]EncyclopediaItemSummary, 0, len(n.Drops))
		for _, d := range n.Drops {
			if d.Name != "" {
				drops = append(drops, summarizePublicItem(d))
			}
		}
		spawns := spawnSummaries[n.TypeID]
		if spawns == nil {
			spawns = make([]string, 0)
		}

		quotes := make(map[string]string)
		chatKey := strconv.Itoa(n.TypeID) + ":" + strings.TrimSpace(n.Name)
		if prof := gd.NpcChatByKey[chatKey]; prof != nil {
			if prof.Meet != "" {
				quotes["meet"] = prof.Meet
			}
			if prof.Death != "" {
				quotes["death"] = prof.Death
			}
			if prof.Kill != "" {
				quotes["kill"] = prof.Kill
			}
		}
		if quotes["death"] == "" {
			if lw := strings.TrimSpace(gd.Dialogues.NpcLastWords.ByName[chatKey]); lw != "" {
				quotes["death"] = lw
			} else if lw := strings.TrimSpace(gd.Dialogues.NpcLastWords.ByType[strconv.Itoa(n.TypeID)]); lw != "" {
				quotes["death"] = lw
			}
		}
		if quotes["kill"] == "" {
			if km := strings.TrimSpace(gd.Dialogues.NpcKillMsgs.ByType[strconv.Itoa(n.TypeID)]); km != "" {
				quotes["kill"] = km
			}
		}
		if len(quotes) == 0 {
			quotes = nil
		}

		out = append(out, EncyclopediaNpcEntry{
			ID:            n.ID,
			TypeID:        n.TypeID,
			Name:          n.Name,
			Gender:        n.Gender,
			Avatar:        n.Avatar,
			AvatarUrl:     fmt.Sprintf("/img/n_%d.gif", n.Avatar),
			ClubID:        n.Club,
			ClubName:      engine.ClubDisplayName(n.Club),
			Tier:          n.AIProfile.Tier,
			Description:   n.AIProfile.Description,
			Level:         n.Stats.Level,
			HP:            n.Stats.HP,
			MaxHP:         n.Stats.MaxHP,
			MaxSP:         n.Stats.MaxSP,
			Att:           n.Stats.Att,
			Def:           n.Stats.Def,
			ArmorDef:      armorDef,
			Money:         n.Stats.Money,
			Proficiencies: n.Proficiencies,
			Weapon:        wep,
			Drops:         drops,
			EvolveTo:      n.EvolveTo,
			SpawnSummary:  spawns,
			Quotes:        quotes,
		})
	}

	s.writeStaticConfigJSON(w, r, "npcs", protocol.EncyclopediaNpcsResponse[EncyclopediaNpcEntry]{
		Version:   gd.NPCs.Version,
		Total:     len(out),
		EvolveMap: gd.NPCs.EvolveMap,
		NPCs:      out,
	})
}

func (s *Server) handleConfigItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	gd := s.currentGameData()
	if gd == nil {
		writeJSON(w, http.StatusOK, protocol.EncyclopediaItemsResponse[EncyclopediaItemEntry, map[string][]PublicItemSourceRef, map[string]string]{
			Total:         0,
			Items:         []EncyclopediaItemEntry{},
			SourcesByName: map[string][]PublicItemSourceRef{},
			FlagLabels:    buildPublicFlagLabels(nil),
		})
		return
	}

	sourcesByName := buildPublicItemSources(gd)
	items := make([]EncyclopediaItemEntry, 0, len(gd.Templates))
	for _, t := range gd.Templates {
		if t == nil || t.Deprecated || strings.TrimSpace(t.Name) == "" {
			continue
		}
		srcs := sourcesByName[t.Name]
		if srcs == nil {
			srcs = make([]PublicItemSourceRef, 0)
		}
		items = append(items, EncyclopediaItemEntry{
			TemplateID:  t.TemplateID,
			Name:        t.Name,
			Kind:        t.Kind,
			KindLabel:   engine.ItemKindShortLabel(t.Kind),
			Category:    itemCategoryForKind(t.Kind),
			WeaponClass: t.WeaponClass,
			Effect:      t.Effect,
			Stack:       t.Stack,
			Flags:       append([]string(nil), t.Flags...),
			Meta:        t.Meta,
			Tags:        append([]string(nil), t.Tags...),
			Sources:     srcs,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Category != items[j].Category {
			return items[i].Category < items[j].Category
		}
		if items[i].Kind != items[j].Kind {
			return items[i].Kind < items[j].Kind
		}
		return items[i].Name < items[j].Name
	})

	s.writeStaticConfigJSON(w, r, "items", protocol.EncyclopediaItemsResponse[EncyclopediaItemEntry, map[string][]PublicItemSourceRef, map[string]string]{
		Total:         len(items),
		Items:         items,
		SourcesByName: sourcesByName,
		FlagLabels:    buildPublicFlagLabels(gd),
	})
}

type CombatMathWeatherEntry struct {
	ID         int     `json:"id"`
	Name       string  `json:"name"`
	AttMod     int     `json:"attMod"`
	DefMod     int     `json:"defMod"`
	FindMod    int     `json:"findMod"`
	HideMod    int     `json:"hideMod"`
	ActiveMod  int     `json:"activeMod"`
	VisionMult float64 `json:"visionMult"`
}

type CombatMathWeaponProfile struct {
	Key         string  `json:"key"`
	Kind        string  `json:"kind"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	RangeM      float64 `json:"rangeM"`
	WindupSec   float64 `json:"windupSec"`
	ActiveSec   float64 `json:"activeSec"`
	RecoverySec float64 `json:"recoverySec"`
	CycleNorm   float64 `json:"cycleNorm"`
	StaminaCost int     `json:"staminaCost"`
}

func (s *Server) handleConfigCombatMath(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	gd := s.currentGameData()
	if gd == nil {
		writeError(w, http.StatusServiceUnavailable, "game data unavailable")
		return
	}

	weathers := make([]CombatMathWeatherEntry, 0, 19)
	for id := 0; id <= 18; id++ {
		e := CombatMathWeatherEntry{
			ID:         id,
			Name:       engine.WeatherName(id),
			VisionMult: engine.WeatherVisionMult(id),
		}
		if id < len(gd.CombatMath.WeatherAttackModifier) {
			e.AttMod = gd.CombatMath.WeatherAttackModifier[id]
		}
		if id < len(gd.CombatMath.WeatherDefendModifier) {
			e.DefMod = gd.CombatMath.WeatherDefendModifier[id]
		}
		if id < len(gd.CombatMath.WeatherFindR) {
			e.FindMod = gd.CombatMath.WeatherFindR[id]
		}
		if id < len(gd.CombatMath.WeatherHideR) {
			e.HideMod = gd.CombatMath.WeatherHideR[id]
		}
		if id < len(gd.CombatMath.WeatherActiveR) {
			e.ActiveMod = gd.CombatMath.WeatherActiveR[id]
		}
		weathers = append(weathers, e)
	}

	profiles := make([]CombatMathWeaponProfile, 0, len(gd.Weapons.Profiles))
	for key, prof := range gd.Weapons.Profiles {
		cycle := prof.WindupSec + prof.RecoverySec
		norm := cycle / 0.55
		if norm < 0.55 {
			norm = 0.55
		} else if norm > 1.35 {
			norm = 1.35
		}
		profiles = append(profiles, CombatMathWeaponProfile{
			Key:         key,
			Kind:        prof.Kind,
			Name:        prof.Name,
			Category:    prof.Category,
			RangeM:      prof.RangeM,
			WindupSec:   prof.WindupSec,
			ActiveSec:   prof.ActiveSec,
			RecoverySec: prof.RecoverySec,
			CycleNorm:   norm,
			StaminaCost: prof.StaminaCost,
		})
	}
	sort.Slice(profiles, func(i, j int) bool { return profiles[i].Key < profiles[j].Key })

	s.writeStaticConfigJSON(w, r, "combat-math", protocol.CombatMathResponse[CombatMathWeatherEntry, CombatMathWeaponProfile]{
		CombatMath:     gd.CombatMath,
		Weathers:       weathers,
		WeaponProfiles: profiles,
		Constants: protocol.CombatMathConstants{
			RollVarianceMin:     0.85,
			RollVarianceMax:     1.0,
			MinHitRatio:         0.45,
			MaxHitRatio:         1.0,
			UnarmedSkillScale:   2.0 / 3.0,
			GunButtWepe:         0,
			Club1WeaponDefRatio: 0.40,
			Club1WeaponDefCap:   2000,
			LegacyBaseExp:       9,
		},
	})
}
