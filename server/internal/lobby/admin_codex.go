package lobby

import (
	"net/http"
	"sort"
	"strconv"
	"strings"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

var wfBarrageTierMap = map[string]string{
	"amulet": "A", "yinyang": "A", "knife": "A", "needle": "A", "star": "A",
	"snowflake": "A", "leaf": "A", "umbrella": "A", "fish": "A", "scroll": "A",
	"ring": "A", "diamond_bolt": "A", "double_tip": "A", "rice": "A", "bubble": "A",
	"droplet": "A", "talisman": "A",
	"orb": "B", "orb_trail": "B", "wisp": "B", "square_spin": "B", "swirl": "B", "serpent": "B",
	"beam": "C", "slash_beam": "C", "spear_beam": "C", "ground_wave": "C",
}

func (s *Server) handleConfigItemIcons(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	gd := s.currentGameData()
	resp := protocol.ConfigItemIconsResponse{
		Version:        "1.0",
		Icons:          make(map[string]protocol.PublicItemIconEntry),
		TemplateToIcon: make(map[string]string),
		NameToIcon:     make(map[string]string),
		Projectiles:    make(map[string]protocol.PublicProjectileSpriteEntry),
	}
	if gd != nil {
		if gd.ItemIcons.Version != "" {
			resp.Version = gd.ItemIcons.Version
		}
		for i := range gd.ItemIcons.Items {
			it := &gd.ItemIcons.Items[i]
			if strings.TrimSpace(it.IconID) == "" || strings.TrimSpace(it.Asset) == "" {
				continue
			}
			resp.Icons[it.IconID] = protocol.PublicItemIconEntry{
				Asset:      it.Asset,
				WorldAsset: it.WorldAsset,
				ViewLayout: it.ViewLayout,
				Resolution: it.Resolution,
				SpriteMeta: it.SpriteMeta,
			}
		}
		for tid, ico := range gd.IconByTemplateID {
			if ico != nil && ico.IconID != "" {
				resp.TemplateToIcon[tid] = ico.IconID
			}
		}
		for nm, ico := range gd.IconBySafeName {
			if ico != nil && ico.IconID != "" {
				resp.NameToIcon[nm] = ico.IconID
			}
		}
		for key, sp := range gd.ProjectileSpritesByKey {
			if sp == nil || strings.TrimSpace(sp.Asset) == "" {
				continue
			}
			resp.Projectiles[key] = protocol.PublicProjectileSpriteEntry{
				Asset:         sp.Asset,
				Group:         sp.Group,
				Shape:         sp.Shape,
				Tintable:      sp.Tintable,
				NativeAngle:   sp.NativeAngle,
				Scale:         sp.Scale,
				SpinRadPerSec: sp.SpinRadPerSec,
			}
		}
	}
	s.writeStaticConfigJSON(w, r, "item-icons", resp)
}

func buildItemPoisonDisguiseMap(gd *config.GameData) map[string]string {
	out := make(map[string]string)
	if gd == nil {
		return out
	}
	for _, list := range gd.TemplatesByName {
		var firstNormal string
		for _, t := range list {
			if t != nil && config.IsNormalSupplyKind(t.Kind) {
				firstNormal = t.TemplateID
				break
			}
		}
		if firstNormal == "" {
			continue
		}
		for _, t := range list {
			if t != nil && config.IsPoisonSupplyKind(t.Kind) {
				out[t.TemplateID] = firstNormal
			}
		}
	}
	return out
}

func buildAdminItemArtSummary(gd *config.GameData, poisonMap map[string]string) protocol.AdminItemArtSummary {
	summary := protocol.AdminItemArtSummary{
		ByCategory: make(map[string]protocol.AdminCategoryArtStat),
		NpcOptions: make([]protocol.AdminNpcFilterOption, 0),
	}
	if gd == nil {
		return summary
	}
	_ = poisonMap
	seenIcons := make(map[string]bool)
	for _, tmpl := range gd.Templates {
		if tmpl == nil {
			continue
		}
		summary.TotalTemplates++
		cat, _ := config.CatalogDomainForKind(tmpl.Kind)
		st := summary.ByCategory[cat]
		st.Total++
		if ico := gd.IconByTemplateID[tmpl.TemplateID]; ico != nil {
			summary.CustomMappedCount++
			st.Mapped++
			if !seenIcons[ico.IconID] {
				seenIcons[ico.IconID] = true
				summary.UniqueIconsCount++
				if ico.WorldAsset != "" || ico.ViewLayout == "dual_side_top" {
					summary.DualViewCount++
				}
				if ico.AngleStatus == "warn" {
					summary.WarnAngleCount++
				}
			}
		}
		summary.ByCategory[cat] = st
	}
	seenNPC := make(map[int]bool)
	for _, n := range gd.NPCs.NPCs {
		if seenNPC[n.ID] {
			continue
		}
		seenNPC[n.ID] = true
		summary.NpcOptions = append(summary.NpcOptions, protocol.AdminNpcFilterOption{
			NpcID:  n.ID,
			Name:   n.Name,
			Avatar: "n_" + strconv.Itoa(n.Avatar) + ".gif",
		})
	}
	sort.Slice(summary.NpcOptions, func(i, j int) bool {
		return summary.NpcOptions[i].NpcID < summary.NpcOptions[j].NpcID
	})
	return summary
}

func (s *Server) handleAdminCatalogCodexItems(w http.ResponseWriter, r *http.Request, gd *config.GameData) {
	qp := r.URL.Query()
	qRaw := strings.TrimSpace(qp.Get("q"))
	q := strings.ToLower(qRaw)
	cat := strings.TrimSpace(qp.Get("category"))
	kindFilter := strings.TrimSpace(qp.Get("kind"))
	wcFilter := strings.TrimSpace(qp.Get("weaponClass"))
	beh := strings.TrimSpace(qp.Get("behavior"))
	artStatus := strings.TrimSpace(qp.Get("artStatus"))
	seriesFilter := strings.ToLower(strings.TrimSpace(qp.Get("seriesId")))
	depOnly := qp.Get("deprecatedOnly") == "true" || qp.Get("deprecatedOnly") == "1"
	npcIDFilter := 0
	if nv, err := strconv.Atoi(strings.TrimSpace(qp.Get("npcId"))); err == nil && nv > 0 {
		npcIDFilter = nv
	}
	limit := 100
	if lv, err := strconv.Atoi(qp.Get("limit")); err == nil && lv > 0 {
		if lv > 500 {
			lv = 500
		}
		limit = lv
	}
	offset := 0
	if ov, err := strconv.Atoi(qp.Get("offset")); err == nil && ov >= 0 {
		offset = ov
	}
	sortBy := strings.TrimSpace(qp.Get("sortBy"))
	sortDesc := strings.EqualFold(strings.TrimSpace(qp.Get("sortDir")), "desc")

	poisonMap := buildItemPoisonDisguiseMap(gd)
	summary := buildAdminItemArtSummary(gd, poisonMap)

	var matched []*config.ItemTemplate
	for _, tmpl := range gd.Templates {
		if tmpl == nil {
			continue
		}
		dom, _ := config.CatalogDomainForKind(tmpl.Kind)
		if cat != "" && dom != cat {
			continue
		}
		if kindFilter != "" && !strings.EqualFold(tmpl.Kind, kindFilter) {
			continue
		}
		if wcFilter != "" && !strings.EqualFold(tmpl.WeaponClass, wcFilter) {
			continue
		}
		if beh != "" && tmpl.BehaviorID != beh {
			continue
		}
		if depOnly && !tmpl.Deprecated {
			continue
		}
		ico := gd.IconByTemplateID[tmpl.TemplateID]
		owners := gd.NpcOwnersByTemplateID[tmpl.TemplateID]
		if seriesFilter != "" && (ico == nil || !strings.Contains(strings.ToLower(ico.SeriesID), seriesFilter)) {
			continue
		}
		if npcIDFilter > 0 {
			hit := false
			for _, ow := range owners {
				if ow.NpcID == npcIDFilter {
					hit = true
					break
				}
			}
			if !hit {
				continue
			}
		}
		switch artStatus {
		case "custom":
			if ico == nil {
				continue
			}
		case "missing":
			if ico != nil {
				continue
			}
		case "angle_warn":
			if ico == nil || ico.AngleStatus != "warn" {
				continue
			}
		case "npc_only":
			if len(owners) == 0 {
				continue
			}
		case "poison_disguise":
			if poisonMap[tmpl.TemplateID] == "" {
				continue
			}
		case "dual_view":
			if ico == nil || (ico.WorldAsset == "" && ico.ViewLayout != "dual_side_top") {
				continue
			}
		}
		if q != "" {
			hit := strings.Contains(strings.ToLower(tmpl.TemplateID), q) ||
				strings.Contains(strings.ToLower(tmpl.Name), q) ||
				strings.Contains(strings.ToLower(tmpl.Kind), q) ||
				strings.Contains(strings.ToLower(tmpl.BehaviorID), q) ||
				strings.Contains(strings.ToLower(tmpl.WeaponClass), q)
			if !hit && ico != nil {
				hit = strings.Contains(strings.ToLower(ico.IconID), q) ||
					strings.Contains(strings.ToLower(ico.SeriesID), q) ||
					strings.Contains(strings.ToLower(ico.NetaSource), q)
			}
			if !hit {
				for _, ow := range owners {
					if strings.Contains(strings.ToLower(ow.Name), q) {
						hit = true
						break
					}
				}
			}
			if !hit {
				continue
			}
		}
		matched = append(matched, tmpl)
	}

	sort.Slice(matched, func(i, j int) bool {
		a, b := matched[i], matched[j]
		less := false
		switch sortBy {
		case "name":
			less = a.Name < b.Name
		case "kind":
			if a.Kind != b.Kind {
				less = a.Kind < b.Kind
			} else {
				less = a.Name < b.Name
			}
		case "effect":
			less = a.Effect < b.Effect
		case "whereUsed":
			less = len(gd.WhereUsed[a.TemplateID]) < len(gd.WhereUsed[b.TemplateID])
		case "artStatus":
			am := gd.IconByTemplateID[a.TemplateID] != nil
			bm := gd.IconByTemplateID[b.TemplateID] != nil
			if am != bm {
				less = am && !bm
			} else {
				less = a.TemplateID < b.TemplateID
			}
		default:
			less = a.TemplateID < b.TemplateID
		}
		if sortDesc {
			return !less
		}
		return less
	})

	total := len(matched)
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	slice := matched[offset:end]
	entries := make([]adminCatalogItemEntry, len(slice))
	for i, t := range slice {
		refs := gd.WhereUsed[t.TemplateID]
		shownRefs := refs
		if len(shownRefs) > 40 && len(slice) > 1 {
			shownRefs = refs[:40]
		}
		dom, _ := config.CatalogDomainForKind(t.Kind)
		codex := &protocol.AdminItemCodexMeta{
			Category:         dom,
			ArtStatus:        "missing",
			NpcOwners:        gd.NpcOwnersByTemplateID[t.TemplateID],
			PoisonDisguiseOf: poisonMap[t.TemplateID],
		}
		if t.Barrage != nil {
			codex.BarrageShape = t.Barrage.Shape
		}
		if ico := gd.IconByTemplateID[t.TemplateID]; ico != nil {
			codex.ArtStatus = "custom"
			codex.IconID = ico.IconID
			codex.Asset = ico.Asset
			codex.WorldAsset = ico.WorldAsset
			codex.ViewLayout = ico.ViewLayout
			codex.Resolution = ico.Resolution
			codex.SeriesID = ico.SeriesID
			codex.NetaSource = ico.NetaSource
			codex.AnglePolicy = ico.AnglePolicy
			codex.ExpectedAngleDeg = ico.ExpectedAngleDeg
			codex.MeasuredAngleDeg = ico.MeasuredAngleDeg
			codex.CalibratedDeg = ico.CalibratedDeg
			codex.AngleStatus = ico.AngleStatus
			codex.SharedTemplateCount = len(ico.TemplateIDs)
			if len(ico.TemplateIDs) > 0 {
				codex.SharedTemplateIDs = append([]string(nil), ico.TemplateIDs...)
			}
		}
		entries[i] = adminCatalogItemEntry{
			Template:       t,
			WhereUsedCount: len(refs),
			WhereUsed:      shownRefs,
			Codex:          codex,
		}
	}
	writeJSON(w, http.StatusOK, protocol.AdminCatalogCodexResponse[adminCatalogItemEntry]{
		Total:   total,
		Offset:  offset,
		Limit:   limit,
		Summary: summary,
		Items:   entries,
	})
}

func (s *Server) handleAdminCatalogProjectiles(w http.ResponseWriter, r *http.Request, gd *config.GameData) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	counts := make(map[string]int)
	examples := make(map[string][]string)
	for _, tmpl := range gd.Templates {
		if tmpl == nil || tmpl.Barrage == nil {
			continue
		}
		sh := strings.TrimSpace(tmpl.Barrage.Shape)
		if sh == "" {
			sh = "orb"
		}
		counts[sh]++
		if len(examples[sh]) < 3 {
			examples[sh] = append(examples[sh], tmpl.Name)
		}
	}
	// Ensure default fallback talisman shape appears in summary table.
	if counts["talisman"] == 0 {
		examples["talisman"] = []string{"默认灵符（未配 barrage）"}
	}
	shapes := make([]protocol.AdminBarrageShapeSummary, 0, len(counts))
	for sh, cnt := range counts {
		tier := wfBarrageTierMap[sh]
		if tier == "" {
			tier = "B"
		}
		row := protocol.AdminBarrageShapeSummary{
			Shape:    sh,
			Tier:     tier,
			Count:    cnt,
			Examples: examples[sh],
		}
		spKey := "proj_wf_" + sh
		if sp := gd.ProjectileSpritesByKey[spKey]; sp != nil {
			row.SpriteKey = sp.SpriteKey
			row.Asset = sp.Asset
			row.Tintable = sp.Tintable
		}
		shapes = append(shapes, row)
	}
	sort.Slice(shapes, func(i, j int) bool {
		if shapes[i].Tier != shapes[j].Tier {
			return shapes[i].Tier < shapes[j].Tier
		}
		if shapes[i].Count != shapes[j].Count {
			return shapes[i].Count > shapes[j].Count
		}
		return shapes[i].Shape < shapes[j].Shape
	})
	ver := gd.ProjectileSprites.Version
	if ver == "" {
		ver = "1.0"
	}
	sprites := gd.ProjectileSprites.Sprites
	if sprites == nil {
		sprites = []config.ProjectileSpriteAsset{}
	}
	writeJSON(w, http.StatusOK, protocol.AdminProjectilesCatalogResponse{
		Version:       ver,
		Sprites:       sprites,
		BarrageShapes: shapes,
	})
}
