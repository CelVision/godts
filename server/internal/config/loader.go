package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// LoadAll reads every cleaned JSON baseline file under dataDir, loads central item
// catalog templates (when present), resolves catalog references & overrides, compiles
// flag bitmasks, builds lookup indexes, and validates core invariants.
func LoadAll(dataDir string) (*GameData, error) {
	gd := &GameData{
		DataDir:                dataDir,
		TemplatesByID:          make(map[string]*ItemTemplate),
		TemplatesByName:        make(map[string][]*ItemTemplate),
		TemplatesByKey:         make(map[string]*ItemTemplate),
		TemplatesByTag:         make(map[string][]*ItemTemplate),
		WhereUsed:              make(map[string][]ItemUsageRef),
		ItemIconsByID:          make(map[string]*ItemIconAsset),
		IconByTemplateID:       make(map[string]*ItemIconAsset),
		IconBySafeName:         make(map[string]*ItemIconAsset),
		NpcOwnersByTemplateID:  make(map[string][]NpcItemOwner),
		ProjectileSpritesByKey: make(map[string]*ProjectileSpriteAsset),
		ContainersByID:         make(map[string]*ContainerPrefab),
		RoomShellsByID:         make(map[string]*RoomShellDef),
		MapPropsByID:           make(map[string]*MapPropDef),
		DevicesByID:            make(map[string]*DeviceDef),
		GlobalLootPoolsByID:    make(map[string]*LootPoolDef),
		PoolSourcesByItem:      make(map[string][]ItemPoolSourceRef),
		Health: CatalogHealthReport{
			CategoryCounts: make(map[string]int),
		},
		MapsByID:         make(map[int]*MapDef),
		MapTemplatesByID: make(map[string]*MapTemplate),
		NPCsByID:         make(map[int]*NpcDef),
		ClubsByID:        make(map[int]*ClubSpec),
		ClubSkillsByID:   make(map[int]map[string]*ClubTreeSkill),
		SkillsByID:       make(map[string]*SkillModuleDef),
		NpcChatByKey:     make(map[string]*NpcChatProfile),
		TitlesByID:       make(map[int]*TitleSpec),
		TitlesByName:     make(map[string]*TitleSpec),
		AchievementsByID: make(map[int]*AchievementSpec),
	}

	if err := loadItemCatalog(dataDir, gd); err != nil {
		return nil, fmt.Errorf("load item catalog: %w", err)
	}
	if err := loadItemIconsManifest(dataDir, gd); err != nil {
		return nil, fmt.Errorf("load item icons manifest: %w", err)
	}
	if err := loadProjectileSpritesManifest(dataDir, gd); err != nil {
		return nil, fmt.Errorf("load projectile sprites manifest: %w", err)
	}
	for _, tmpl := range gd.Templates {
		for _, tg := range tmpl.Tags {
			if clean := strings.TrimSpace(tg); clean != "" {
				gd.TemplatesByTag[clean] = append(gd.TemplatesByTag[clean], tmpl)
			}
		}
	}
	if err := loadContainersCatalog(dataDir, gd); err != nil {
		return nil, fmt.Errorf("load containers catalog: %w", err)
	}
	if err := loadRoomShells(dataDir, gd); err != nil {
		return nil, fmt.Errorf("load room shells: %w", err)
	}
	if err := loadPrefabs(dataDir, gd); err != nil {
		return nil, fmt.Errorf("load prefabs: %w", err)
	}
	if err := loadMapPropsCatalog(dataDir, gd); err != nil {
		return nil, fmt.Errorf("load map props catalog: %w", err)
	}
	if err := loadDevicesCatalog(dataDir, gd); err != nil {
		return nil, fmt.Errorf("load devices catalog: %w", err)
	}
	if err := loadGlobalLootPools(dataDir, gd); err != nil {
		return nil, fmt.Errorf("load global loot pools: %w", err)
	}

	if err := readJSON(filepath.Join(dataDir, "maps", "index.json"), &gd.MapIndex); err != nil {
		return nil, fmt.Errorf("load maps/index.json: %w", err)
	}
	if len(gd.MapIndex.MapIDs) == 0 {
		return nil, fmt.Errorf("maps/index.json has empty mapIds")
	}

	gd.Maps = make([]MapDef, 0, len(gd.MapIndex.MapIDs))
	for _, mid := range gd.MapIndex.MapIDs {
		file := filepath.Join(dataDir, "maps", fmt.Sprintf("map_%02d.json", mid))
		var m MapDef
		if err := readJSON(file, &m); err != nil {
			return nil, fmt.Errorf("load %s: %w", file, err)
		}
		if len(m.Branches) == 0 {
			return nil, fmt.Errorf("map %d has no branches", mid)
		}
		for bi := range m.Branches {
			br := &m.Branches[bi]
			if br.Spatial.Width != 90 || br.Spatial.Height != 90 {
				return nil, fmt.Errorf("map %d branch %d spatial bounds %vx%v != 90x90", mid, bi, br.Spatial.Width, br.Spatial.Height)
			}
			for ii := range br.ItemSpawns {
				detail := fmt.Sprintf("branch=%d spawn=%d stage=%d", bi, ii, br.ItemSpawns[ii].AreaStage)
				if err := gd.ResolveItemSpec(&br.ItemSpawns[ii].Item, fmt.Sprintf("map:%02d", mid), detail); err != nil {
					return nil, fmt.Errorf("resolve map %d branch %d item %d: %w", mid, bi, ii, err)
				}
			}
		}
		gd.Maps = append(gd.Maps, m)
		gd.MapsByID[m.ID] = &gd.Maps[len(gd.Maps)-1]
	}

	if err := loadMapTemplates(dataDir, gd); err != nil {
		return nil, fmt.Errorf("load map templates: %w", err)
	}

	if err := readJSON(filepath.Join(dataDir, "npcs.json"), &gd.NPCs); err != nil {
		return nil, fmt.Errorf("load npcs.json: %w", err)
	}
	for i := range gd.NPCs.NPCs {
		n := &gd.NPCs.NPCs[i]
		srcPrefix := fmt.Sprintf("npc:%d", n.ID)
		equipSlots := []struct {
			slot string
			ptr  *ItemSpec
		}{
			{"weapon", n.Equipment.Weapon},
			{"body", n.Equipment.Body},
			{"head", n.Equipment.Head},
			{"arm", n.Equipment.Arm},
			{"foot", n.Equipment.Foot},
			{"accessory", n.Equipment.Accessory},
		}
		for _, eq := range equipSlots {
			if eq.ptr != nil {
				if err := gd.ResolveItemSpec(eq.ptr, srcPrefix+":equip", eq.slot); err != nil {
					return nil, fmt.Errorf("resolve npc %d equip %s: %w", n.ID, eq.slot, err)
				}
				if eq.ptr.TemplateID != "" {
					gd.NpcOwnersByTemplateID[eq.ptr.TemplateID] = append(gd.NpcOwnersByTemplateID[eq.ptr.TemplateID], NpcItemOwner{
						NpcID:  n.ID,
						Name:   n.Name,
						Avatar: fmt.Sprintf("n_%d.gif", n.Avatar),
						Slot:   eq.slot,
					})
				}
			}
		}
		for ii := range n.Inventory {
			if err := gd.ResolveItemSpec(&n.Inventory[ii], srcPrefix+":inv", fmt.Sprintf("slot=%d", ii)); err != nil {
				return nil, fmt.Errorf("resolve npc %d inv %d: %w", n.ID, ii, err)
			}
		}
		for ii := range n.Drops {
			if err := gd.ResolveItemSpec(&n.Drops[ii], srcPrefix+":drop", fmt.Sprintf("idx=%d", ii)); err != nil {
				return nil, fmt.Errorf("resolve npc %d drop %d: %w", n.ID, ii, err)
			}
		}
		gd.NPCsByID[n.ID] = n
	}

	for _, tmpl := range gd.MapTemplates {
		if err := validateSpawnNames(gd, tmpl); err != nil {
			return nil, err
		}
	}

	if err := readJSON(filepath.Join(dataDir, "spawn_rules.json"), &gd.SpawnRules); err != nil {
		return nil, fmt.Errorf("load spawn_rules.json: %w", err)
	}
	for i, r := range gd.SpawnRules.Rules {
		switch r.TargetMode {
		case "any", "map_ids", "map_name":
		default:
			return nil, fmt.Errorf("spawn rule %d invalid targetMode %q", i, r.TargetMode)
		}
	}

	if err := readJSON(filepath.Join(dataDir, "recipes.json"), &gd.Recipes); err != nil {
		return nil, fmt.Errorf("load recipes.json: %w", err)
	}
	for i := range gd.Recipes.Recipes {
		rec := &gd.Recipes.Recipes[i]
		if err := gd.ResolveItemSpec(&rec.Result, fmt.Sprintf("recipe:%d", i), "class="+rec.Class); err != nil {
			return nil, fmt.Errorf("resolve recipe %d result: %w", i, err)
		}
		for _, ingName := range rec.Stuff {
			clean := strings.TrimSpace(ingName)
			if tmpls := gd.TemplatesByName[clean]; len(tmpls) > 0 {
				for _, t := range tmpls {
					gd.WhereUsed[t.TemplateID] = append(gd.WhereUsed[t.TemplateID], ItemUsageRef{
						Source: fmt.Sprintf("recipe:%d:stuff", i),
						Detail: rec.Result.Name,
					})
				}
			}
		}
	}

	if err := readJSON(filepath.Join(dataDir, "shops.json"), &gd.Shops); err != nil {
		return nil, fmt.Errorf("load shops.json: %w", err)
	}
	for i := range gd.Shops.Items {
		if gd.Shops.Items[i].Kind == 0 {
			return nil, fmt.Errorf("shops.json item %d still has kind=0 category header", i)
		}
		detail := fmt.Sprintf("cat=%d area=%d price=%d", gd.Shops.Items[i].Kind, gd.Shops.Items[i].Area, gd.Shops.Items[i].Price)
		if err := gd.ResolveItemSpec(&gd.Shops.Items[i].Item, fmt.Sprintf("shop:%d", i), detail); err != nil {
			return nil, fmt.Errorf("resolve shop item %d: %w", i, err)
		}
	}

	if err := readJSON(filepath.Join(dataDir, "loot_pools.json"), &gd.LootPools); err != nil {
		return nil, fmt.Errorf("load loot_pools.json: %w", err)
	}
	for k, arr := range gd.LootPools.FlatPools {
		for i := range arr {
			if err := gd.ResolveItemSpec(&arr[i], "flatPool:"+k, fmt.Sprintf("idx=%d", i)); err != nil {
				return nil, fmt.Errorf("resolve flat pool %s[%d]: %w", k, i, err)
			}
		}
	}
	for k, tp := range gd.LootPools.TieredPools {
		for tk, arr := range tp.Tiers {
			for i := range arr {
				if err := gd.ResolveItemSpec(&arr[i], "tieredPool:"+k, fmt.Sprintf("tier=%s idx=%d", tk, i)); err != nil {
					return nil, fmt.Errorf("resolve tiered pool %s.%s[%d]: %w", k, tk, i, err)
				}
			}
		}
	}

	if err := readJSON(filepath.Join(dataDir, "special_craft.json"), &gd.SpecialCraft); err != nil {
		return nil, fmt.Errorf("load special_craft.json: %w", err)
	}
	for i := range gd.SpecialCraft.Synchro {
		if err := gd.ResolveItemSpec(&gd.SpecialCraft.Synchro[i].Result, fmt.Sprintf("synchro:%d", i), "result"); err != nil {
			return nil, err
		}
	}
	for i := range gd.SpecialCraft.Overlay {
		if err := gd.ResolveItemSpec(&gd.SpecialCraft.Overlay[i].Result, fmt.Sprintf("overlay:%d", i), "result"); err != nil {
			return nil, err
		}
	}
	for i := range gd.SpecialCraft.WepChange {
		wc := &gd.SpecialCraft.WepChange[i]
		if wc.FromTemplateID != "" && gd.CatalogLoaded {
			if tmpl, ok := gd.TemplatesByID[wc.FromTemplateID]; !ok || tmpl == nil {
				gd.Health.UnresolvedRefs = append(gd.Health.UnresolvedRefs, fmt.Sprintf("wepchange:%d fromTemplateId=%s", i, wc.FromTemplateID))
				return nil, fmt.Errorf("wepchange %d references unknown fromTemplateId %q", i, wc.FromTemplateID)
			} else {
				if wc.From == "" {
					wc.From = tmpl.Name
				}
				gd.WhereUsed[tmpl.TemplateID] = append(gd.WhereUsed[tmpl.TemplateID], ItemUsageRef{
					Source: fmt.Sprintf("wepchange:%d:from", i),
					Detail: wc.Result.TemplateID,
				})
			}
		}
		if err := gd.ResolveItemSpec(&wc.Result, fmt.Sprintf("wepchange:%d:result", i), wc.From); err != nil {
			return nil, err
		}
		wc.Reversible = wc.Result.FlagsMask&FlagTransformable != 0
	}

	if err := readJSON(filepath.Join(dataDir, "setitems.json"), &gd.SetItems); err != nil {
		return nil, fmt.Errorf("load setitems.json: %w", err)
	}
	if gd.CatalogLoaded {
		for slot, entries := range gd.SetItems.Slots {
			for itemName, setID := range entries {
				for _, tmpl := range gd.TemplatesByName[itemName] {
					gd.WhereUsed[tmpl.TemplateID] = append(gd.WhereUsed[tmpl.TemplateID], ItemUsageRef{
						Source: "setitems:" + slot,
						Detail: setID,
					})
				}
			}
		}
	}

	if err := readJSON(filepath.Join(dataDir, "audio.json"), &gd.Audio); err != nil {
		return nil, fmt.Errorf("load audio.json: %w", err)
	}
	if err := readJSON(filepath.Join(dataDir, "combat_math.json"), &gd.CombatMath); err != nil {
		return nil, fmt.Errorf("load combat_math.json: %w", err)
	}
	if err := readJSON(filepath.Join(dataDir, "weapon_actions.json"), &gd.Weapons); err != nil {
		return nil, fmt.Errorf("load weapon_actions.json: %w", err)
	}
	if err := readJSON(filepath.Join(dataDir, "clubs_base6.json"), &gd.Clubs); err != nil {
		return nil, fmt.Errorf("load clubs_base6.json: %w", err)
	}
	for i := range gd.Clubs.Clubs {
		c := &gd.Clubs.Clubs[i]
		gd.ClubsByID[c.ID] = c
		skMap := make(map[string]*ClubTreeSkill, len(c.SkillTree))
		for j := range c.SkillTree {
			sk := &c.SkillTree[j]
			skMap[sk.ID] = sk
		}
		gd.ClubSkillsByID[c.ID] = skMap
	}
	for _, requiredID := range []int{1, 2, 3, 4, 5, 9} {
		if _, ok := gd.ClubsByID[requiredID]; !ok {
			return nil, fmt.Errorf("clubs_base6.json missing canonical base club %d", requiredID)
		}
	}
	if err := readJSON(filepath.Join(dataDir, "items_behavior.json"), &gd.Items); err != nil {
		return nil, fmt.Errorf("load items_behavior.json: %w", err)
	}
	if err := readJSON(filepath.Join(dataDir, "dialogues.json"), &gd.Dialogues); err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("load dialogues.json: %w", err)
		}
	} else {
		for k, prof := range gd.Dialogues.NpcChat {
			cp := prof
			gd.NpcChatByKey[k] = &cp
		}
	}
	gd.DeathReportsByID = make(map[int]*DeathReportSpec)
	if err := readJSON(filepath.Join(dataDir, "death_reports.json"), &gd.DeathReports); err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("load death_reports.json: %w", err)
		}
	} else {
		for _, entry := range gd.DeathReports.Entries {
			if entry == nil {
				continue
			}
			cp := *entry
			if len(entry.Comments) > 0 {
				cp.Comments = append([]DeathReportComment(nil), entry.Comments...)
			}
			gd.DeathReportsByID[cp.Code] = &cp
		}
	}
	if err := readJSON(filepath.Join(dataDir, "titles.json"), &gd.Titles); err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("load titles.json: %w", err)
		}
	} else {
		if gd.Titles.Title2Qiegao <= 0 {
			gd.Titles.Title2Qiegao = 50
		}
		for i := range gd.Titles.Titles {
			t := &gd.Titles.Titles[i]
			gd.TitlesByID[t.ID] = t
			if name := strings.TrimSpace(t.Name); name != "" {
				gd.TitlesByName[name] = t
			}
		}
	}
	if err := readJSON(filepath.Join(dataDir, "achievements.json"), &gd.Achievements); err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("load achievements.json: %w", err)
		}
	} else {
		if gd.Achievements.DailyRefreshHours <= 0 {
			gd.Achievements.DailyRefreshHours = 6
		}
		for i := range gd.Achievements.Achievements {
			a := &gd.Achievements.Achievements[i]
			if a.MaxStage <= 0 {
				a.MaxStage = len(a.Stages)
			}
			gd.AchievementsByID[a.ID] = a
		}
	}

	if err := loadAITemplates(dataDir, gd); err != nil {
		return nil, err
	}
	if err := loadSkillsCatalog(dataDir, gd); err != nil {
		return nil, err
	}
	for i := range gd.NPCs.NPCs {
		if err := gd.ValidateNpcSkillGrants(gd.NPCs.NPCs[i].Skills); err != nil {
			return nil, fmt.Errorf("npc %d (%s) invalid skills: %w", gd.NPCs.NPCs[i].ID, gd.NPCs.NPCs[i].Name, err)
		}
	}

	computeCatalogHealth(gd)
	return gd, nil
}

func loadItemCatalog(dataDir string, gd *GameData) error {
	itemsDir := filepath.Join(dataDir, "items")
	entries, err := os.ReadDir(itemsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var jsonFiles []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
			jsonFiles = append(jsonFiles, e.Name())
		}
	}
	sort.Strings(jsonFiles)
	if len(jsonFiles) == 0 {
		return nil
	}

	gd.CatalogLoaded = true
	for _, fname := range jsonFiles {
		var catFile ItemsCatalogFile
		fullPath := filepath.Join(itemsDir, fname)
		if err := readJSON(fullPath, &catFile); err != nil {
			return fmt.Errorf("load %s: %w", fname, err)
		}
		catLabel := catFile.Category
		if catLabel == "" {
			catLabel = strings.TrimSuffix(fname, ".json")
		}
		for i := range catFile.Items {
			tmpl := catFile.Items[i]
			if err := tmpl.Compile(); err != nil {
				return fmt.Errorf("compile template %s[%d] (%s): %w", fname, i, tmpl.TemplateID, err)
			}
			if _, exists := gd.TemplatesByID[tmpl.TemplateID]; exists {
				return fmt.Errorf("duplicate templateId %q in %s", tmpl.TemplateID, fname)
			}
			stored := tmpl
			gd.Templates = append(gd.Templates, &stored)
			ptr := gd.Templates[len(gd.Templates)-1]
			gd.TemplatesByID[ptr.TemplateID] = ptr
			gd.TemplatesByName[ptr.Name] = append(gd.TemplatesByName[ptr.Name], ptr)
			key := CanonicalSpecKey(ptr.Name, ptr.Kind, ptr.Effect, ptr.Flags, ptr.Meta)
			if _, exists := gd.TemplatesByKey[key]; !exists {
				gd.TemplatesByKey[key] = ptr
			}
			gd.Health.CategoryCounts[catLabel]++
		}
	}
	gd.Health.TemplateCount = len(gd.Templates)
	return nil
}

func loadItemIconsManifest(dataDir string, gd *GameData) error {
	path := filepath.Join(dataDir, "item_icons.json")
	var manifest ItemIconsManifest
	if err := readJSON(path, &manifest); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	gd.ItemIcons = manifest
	nameIcons := make(map[string]map[string]*ItemIconAsset)
	for i := range gd.ItemIcons.Items {
		entry := &gd.ItemIcons.Items[i]
		id := strings.TrimSpace(entry.IconID)
		if id == "" {
			continue
		}
		gd.ItemIconsByID[id] = entry
		for _, tid := range entry.TemplateIDs {
			clean := strings.TrimSpace(tid)
			if clean == "" {
				continue
			}
			gd.IconByTemplateID[clean] = entry
			if tmpl := gd.TemplatesByID[clean]; tmpl != nil {
				tmpl.IconID = id
				nm := strings.TrimSpace(tmpl.Name)
				if nm != "" {
					if nameIcons[nm] == nil {
						nameIcons[nm] = make(map[string]*ItemIconAsset)
					}
					nameIcons[nm][id] = entry
				}
			}
		}
		for _, orig := range entry.OriginNames {
			nm := strings.TrimSpace(orig)
			if nm == "" {
				continue
			}
			if nameIcons[nm] == nil {
				nameIcons[nm] = make(map[string]*ItemIconAsset)
			}
			nameIcons[nm][id] = entry
		}
	}
	for nm, set := range nameIcons {
		if len(set) == 1 {
			for _, only := range set {
				gd.IconBySafeName[nm] = only
			}
		}
	}
	return nil
}

func loadProjectileSpritesManifest(dataDir string, gd *GameData) error {
	path := filepath.Join(dataDir, "projectile_sprites.json")
	var manifest ProjectileSpritesManifest
	if err := readJSON(path, &manifest); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	gd.ProjectileSprites = manifest
	for i := range gd.ProjectileSprites.Sprites {
		sp := &gd.ProjectileSprites.Sprites[i]
		key := strings.TrimSpace(sp.SpriteKey)
		if key == "" {
			continue
		}
		gd.ProjectileSpritesByKey[key] = sp
	}
	return nil
}

func computeCatalogHealth(gd *GameData) {
	if !gd.CatalogLoaded {
		return
	}
	for _, tmpl := range gd.Templates {
		refs := gd.WhereUsed[tmpl.TemplateID]
		isDynamicOrStarter := hasStringToken(tmpl.Tags, "origin:dynamic") ||
			hasStringToken(tmpl.Tags, "origin:starter") ||
			hasStringToken(tmpl.Tags, "origin:engine_fallback") ||
			(tmpl.Params != nil && (tmpl.Params.DynamicOnly || tmpl.Params.StarterOnly))
		if tmpl.Deprecated {
			gd.Health.DeprecatedTemplates = append(gd.Health.DeprecatedTemplates, tmpl.TemplateID)
			for _, ref := range refs {
				if !strings.HasPrefix(ref.Source, "recipe:") && !strings.HasPrefix(ref.Source, "setitems:") {
					gd.Health.DeprecatedStillUsed = append(gd.Health.DeprecatedStillUsed,
						fmt.Sprintf("%s -> %s (%s)", tmpl.TemplateID, ref.Source, ref.Detail))
				}
			}
		}
		if len(refs) == 0 && !isDynamicOrStarter && !tmpl.Deprecated {
			gd.Health.UnusedTemplates = append(gd.Health.UnusedTemplates, tmpl.TemplateID)
		}
	}
	seenMissingIng := make(map[string]bool)
	for _, rec := range gd.Recipes.Recipes {
		for _, ing := range rec.Stuff {
			clean := strings.TrimSpace(ing)
			if len(gd.TemplatesByName[clean]) == 0 && !seenMissingIng[clean] {
				seenMissingIng[clean] = true
				gd.Health.UnresolvedIngredients = append(gd.Health.UnresolvedIngredients, clean)
			}
		}
	}
	sort.Strings(gd.Health.UnresolvedIngredients)
	sort.Strings(gd.Health.UnusedTemplates)
	sort.Strings(gd.Health.DeprecatedTemplates)
	sort.Strings(gd.Health.DeprecatedStillUsed)
}

// ValidateCatalogStrict verifies that a catalog-migrated data directory has zero inline
// un-templated static items and zero broken foreign-key references.
func (gd *GameData) ValidateCatalogStrict() error {
	if !gd.CatalogLoaded || len(gd.Templates) == 0 {
		return fmt.Errorf("item catalog is not loaded")
	}
	if len(gd.Health.UnresolvedRefs) > 0 {
		return fmt.Errorf("unresolved catalog references: %v", gd.Health.UnresolvedRefs[:minIntCfg(5, len(gd.Health.UnresolvedRefs))])
	}
	if len(gd.Health.DeprecatedStillUsed) > 0 {
		return fmt.Errorf("deprecated templates still actively referenced: %v", gd.Health.DeprecatedStillUsed[:minIntCfg(5, len(gd.Health.DeprecatedStillUsed))])
	}
	check := func(loc string, it *ItemSpec) error {
		if it == nil || strings.TrimSpace(it.Name) == "" {
			return nil
		}
		if it.TemplateID == "" {
			return fmt.Errorf("%s item %q (%s) is missing templateId", loc, it.Name, it.Kind)
		}
		return nil
	}
	for _, m := range gd.Maps {
		for bi, br := range m.Branches {
			for ii := range br.ItemSpawns {
				if err := check(fmt.Sprintf("map %d branch %d spawn %d", m.ID, bi, ii), &br.ItemSpawns[ii].Item); err != nil {
					return err
				}
			}
		}
	}
	for _, n := range gd.NPCs.NPCs {
		for _, eq := range []*ItemSpec{n.Equipment.Weapon, n.Equipment.Body, n.Equipment.Head, n.Equipment.Arm, n.Equipment.Foot, n.Equipment.Accessory} {
			if err := check(fmt.Sprintf("npc %d equip", n.ID), eq); err != nil {
				return err
			}
		}
		for ii := range n.Inventory {
			if err := check(fmt.Sprintf("npc %d inv %d", n.ID, ii), &n.Inventory[ii]); err != nil {
				return err
			}
		}
		for ii := range n.Drops {
			if err := check(fmt.Sprintf("npc %d drop %d", n.ID, ii), &n.Drops[ii]); err != nil {
				return err
			}
		}
	}
	for i := range gd.Recipes.Recipes {
		if err := check(fmt.Sprintf("recipe %d", i), &gd.Recipes.Recipes[i].Result); err != nil {
			return err
		}
	}
	for i := range gd.Shops.Items {
		if err := check(fmt.Sprintf("shop %d", i), &gd.Shops.Items[i].Item); err != nil {
			return err
		}
	}
	for k, arr := range gd.LootPools.FlatPools {
		for i := range arr {
			if err := check(fmt.Sprintf("flatPool %s[%d]", k, i), &arr[i]); err != nil {
				return err
			}
		}
	}
	for k, tp := range gd.LootPools.TieredPools {
		for tk, arr := range tp.Tiers {
			for i := range arr {
				if err := check(fmt.Sprintf("tieredPool %s.%s[%d]", k, tk, i), &arr[i]); err != nil {
					return err
				}
			}
		}
	}
	for i := range gd.SpecialCraft.Synchro {
		if err := check(fmt.Sprintf("synchro %d", i), &gd.SpecialCraft.Synchro[i].Result); err != nil {
			return err
		}
	}
	for i := range gd.SpecialCraft.Overlay {
		if err := check(fmt.Sprintf("overlay %d", i), &gd.SpecialCraft.Overlay[i].Result); err != nil {
			return err
		}
	}
	for i := range gd.SpecialCraft.WepChange {
		wc := &gd.SpecialCraft.WepChange[i]
		if wc.FromTemplateID == "" {
			return fmt.Errorf("wepchange %d (%q) missing fromTemplateId", i, wc.From)
		}
		if err := check(fmt.Sprintf("wepchange %d", i), &wc.Result); err != nil {
			return err
		}
	}
	if errs := JudgeValidateItemIconsManifest(&gd.ItemIcons, gd.TemplatesByID, gd.TemplatesByName); len(errs) > 0 {
		return fmt.Errorf("item_icons.json validation failed: %v", errs[:minIntCfg(5, len(errs))])
	}
	if errs := JudgeValidateProjectileSpritesManifest(&gd.ProjectileSprites); len(errs) > 0 {
		return fmt.Errorf("projectile_sprites.json validation failed: %v", errs[:minIntCfg(5, len(errs))])
	}
	return nil
}

func minIntCfg(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func readJSON(path string, dst any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, dst)
}
