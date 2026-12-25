package engine

import (
	"fmt"
	"math"
	"strings"

	"dts2d/internal/config"
)

func (w *SimWorld) npcDefsByType(typeID int) []*config.NpcDef {
	var out []*config.NpcDef
	for i := range w.gd.NPCs.NPCs {
		n := &w.gd.NPCs.NPCs[i]
		if n.TypeID == typeID {
			out = append(out, n)
		}
	}
	return out
}

func (w *SimWorld) findNpcDef(typeID int, name string) *config.NpcDef {
	for i := range w.gd.NPCs.NPCs {
		n := &w.gd.NPCs.NPCs[i]
		if n.TypeID == typeID && n.Name == name {
			return n
		}
	}
	return nil
}

func cloneValidItem(it *config.ItemSpec) *config.ItemSpec {
	if it == nil {
		return nil
	}
	name := strings.TrimSpace(it.Name)
	kind := strings.TrimSpace(it.Kind)
	if name == "" || kind == "" || kind == "N" {
		return nil
	}
	cp := it.Clone()
	cp.Name = name
	cp.Kind = kind
	_ = cp.Compile()
	return &cp
}

func (w *SimWorld) pickNpcWeapon(def *config.NpcDef) (config.ItemSpec, int) {
	if def != nil {
		if wep := cloneValidItem(def.Equipment.Weapon); wep != nil {
			if cid, ok := ClubIDForWeaponKind(wep.Kind); ok {
				if _, exists := w.gd.ClubsByID[cid]; exists {
					return *wep, cid
				}
			}
			return *wep, 2
		}
	}
	return w.gd.NewItemBySpec(config.ItemSpec{Name: "制式长刀", Kind: "WK", Effect: 85, Stack: -1}), 2
}

func (w *SimWorld) buildNpcEquipmentAndInventory(def *config.NpcDef) (map[string]*config.ItemSpec, []config.ItemSpec, int) {
	wep, _ := w.pickNpcWeapon(def)
	clubID := 0
	if def != nil {
		clubID = def.Club
	}
	eq := map[string]*config.ItemSpec{
		"weapon": &wep,
	}
	if def != nil {
		slotSrc := map[string]*config.ItemSpec{
			"body":      def.Equipment.Body,
			"head":      def.Equipment.Head,
			"arm":       def.Equipment.Arm,
			"foot":      def.Equipment.Foot,
			"accessory": def.Equipment.Accessory,
		}
		for slot, item := range slotSrc {
			if valid := cloneValidItem(item); valid != nil {
				eq[slot] = valid
			}
		}
	}

	var inv []config.ItemSpec
	if def != nil {
		for i := range def.Inventory {
			if valid := cloneValidItem(&def.Inventory[i]); valid != nil {
				inv = append(inv, *valid)
			}
		}
		for i := range def.Drops {
			if valid := cloneValidItem(&def.Drops[i]); valid != nil {
				inv = append(inv, *valid)
			}
		}
	}
	return eq, inv, clubID
}

func buildNpcProficiencies(def *config.NpcDef) map[string]int {
	base := 20
	if def != nil && def.Stats.Skill > 0 {
		base = def.Stats.Skill
	}
	pick := func(v int) int {
		if v > 0 {
			return v
		}
		return base
	}
	if def == nil {
		return map[string]int{"WP": base, "WK": base, "WC": base, "WG": base, "WD": base, "WF": base}
	}
	return map[string]int{
		"WP": pick(def.Proficiencies.WP),
		"WK": pick(def.Proficiencies.WK),
		"WC": pick(def.Proficiencies.WC),
		"WG": pick(def.Proficiencies.WG),
		"WD": pick(def.Proficiencies.WD),
		"WF": pick(def.Proficiencies.WF),
	}
}

func (w *SimWorld) spawnNpcFromDef(mapID int, def *config.NpcDef, x, y float64) *Actor {
	id := w.allocID()
	eq, inv, clubID := w.buildNpcEquipmentAndInventory(def)
	avatar := fmt.Sprintf("n_%d.gif", def.Avatar)
	if def.Avatar < 0 {
		avatar = "n_0.gif"
	}

	tier := "minion"
	radius := 0.48
	speedMult := 1.0 / 3.0
	hp := 220
	att := 26
	defStat := 14
	evolved := false

	applyDefStats := func(fallbackHP, fallbackAtt, fallbackDef int) {
		hp, att, defStat = fallbackHP, fallbackAtt, fallbackDef
		if def.Stats.MaxHP > 0 {
			hp = def.Stats.MaxHP
		}
		if def.Stats.Att > 0 {
			att = def.Stats.Att
		}
		if def.Stats.Def > 0 {
			defStat = def.Stats.Def
		}
	}

	switch def.TypeID {
	case 90, 91: // 各路党派 (0禁杂兵): restored original npcs.json base stats
		tier = "minion"
		radius = 0.48
		speedMult = 1.0 / 3.0
		applyDefStats(550, 120, 160)
	case 92: // 种火 (0禁哨兵小怪): restored legacy 17 HP / 99999 DEF with B/b overheat barrier grind
		tier = "minion"
		radius = 0.45
		speedMult = 1.0 / 3.0
		applyDefStats(17, 27, 99999)
	case 2: // 全息幻象 (1禁): restored original npcs.json base stats
		tier = "hologram"
		radius = 0.62
		speedMult = 0.5
		applyDefStats(2800, 750, 550)
	case 13: // 循环使者 / 妖精幻象 (1禁): restored original npcs.json base stats
		tier = "hologram"
		radius = 0.62
		speedMult = 0.5
		applyDefStats(480000, 400, 400)
	case 11: // 真职人 (1禁): restored original npcs.json base stats (incl. mascot 便当盒)
		tier = "artisan"
		radius = 0.55
		speedMult = 0.5
		if def.Name == "便当盒" {
			applyDefStats(8888888, 88, 88888)
		} else {
			applyDefStats(2888, 88, 88)
		}
	case 5: // 杏仁豆腐 (2禁): restored original npcs.json base stats
		tier = "artisan"
		radius = 0.62
		speedMult = 2.0 / 3.0
		applyDefStats(3333, 333, 333)
	case 6: // 黑幕 Acg_Xilin (2禁): restored original npcs.json base stats
		tier = "boss"
		radius = 0.68
		speedMult = 2.0 / 3.0
		applyDefStats(8888, 400, 777)
	case 14: // 数据碎片 三女主 (2禁, 支持二阶段进化): restored original npcs.json base stats
		tier = "boss"
		radius = 0.66
		isPhase2 := def.Name == "守卫者 静流" || def.Name == "战斗模式 梦美" || def.Name == "本气（？） 叶留佳"
		if isPhase2 {
			speedMult = 1.0
			applyDefStats(2200, 1470, 830)
			evolved = true
		} else {
			speedMult = 0.50
			applyDefStats(2800, 75, 75)
		}
	case 15: // 抹杀使徒 【SANMA_TK】
		tier = "boss"
		radius = 0.62
		speedMult = 0.85
		applyDefStats(900, 900, 400)
	case 1: // 红暮 (自动托管 / 真身 2D 动作预算缩放 E-14)
		tier = "boss"
		radius = 0.70
		speedMult = 0.80
		if def.Name == "红暮-自动托管" {
			hp = 2600
			att = 74
			defStat = 58
		} else {
			hp = 4800
			att = 95
			defStat = 78
		}
	case 7: // 幻影执行官 (解锁收尾小 Boss 2D 预算缩放 E-14)
		tier = "boss"
		radius = 0.68
		speedMult = 0.72
		hp = 2200
		att = 78
		defStat = 62
	case 19: // 参战者 真·红暮 / 真·蓝凝
		tier = "boss"
		radius = 0.70
		speedMult = 0.82
		if def.Name == "红暮" {
			hp = 4200
			att = 92
			defStat = 72
		} else {
			hp = maxInt(6000, def.Stats.MaxHP)
			att = maxInt(95, def.Stats.Att)
			defStat = maxInt(80, def.Stats.Def)
		}
	case 99: // 迷之搬运工 (3禁+补给): restored original npcs.json base stats
		tier = "artisan"
		radius = 0.54
		speedMult = 1.0
		applyDefStats(520, 80, 233)
	default:
		if def.TypeID == 1 || def.TypeID == 4 || def.TypeID == 7 || def.TypeID == 9 || def.TypeID == 12 || def.TypeID == 19 || def.TypeID == 88 {
			tier = "boss"
		} else if def.AIProfile.Tier != "" {
			tier = def.AIProfile.Tier
		}
		applyDefStats(hp, att, defStat)
		if tier == "boss" {
			radius = 0.70
			speedMult = 0.85
		} else {
			radius = 0.56
			speedMult = 0.75
		}
	}

	npcLevel := def.Stats.Level
	if npcLevel < 1 {
		npcLevel = 1
	}
	npcMoney := def.Stats.Money
	if npcMoney < 0 {
		npcMoney = 0
	}
	npcSP := 350
	if def.Stats.MaxSP > npcSP {
		npcSP = def.Stats.MaxSP
	}
	skillLevels := map[string]int{}
	skillChoices := map[string]string{}
	for skID, raw := range def.ClubSkills {
		m, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if lvl := npcSkillInt(m["lvl"]); lvl > 0 {
			skillLevels[skID] = lvl
		}
		if act := npcSkillInt(m["active"]); act > 0 {
			skillChoices["lock_"+skID] = "1"
		}
	}
	// Resolve blueprint AI profile (falling back to placeholder profiles) and seed independent per-NPC SplitMix64 PRNG.
	prof := w.resolveBlueprintProfile(&Actor{IsBot: true, Tier: tier, NpcType: def.TypeID, Name: def.Name})
	rngState := mixSeed64(id ^ (uint64(def.ID) << 16) ^ (uint64(mapID) << 32) ^ 0x9e3779b97f4a7c15)
	npcRT := &NPCRuntime{
		TypeID:           def.TypeID,
		DefID:            def.ID,
		ProfileID:        prof.ID,
		Profile:          prof,
		Faction:          prof.Faction,
		Disposition:      prof.Disposition,
		Interactive:      prof.Interactive,
		State:            NPCStateIdle,
		Evolved:          evolved,
		BossPhase:        1,
		RngState:         rngState,
		DecisionCooldown: 0,
		HomeX:            x,
		HomeY:            y,
		CustomVars:       make(map[string]any),
	}
	initAngle := npcRandFloat(npcRT, id) * math.Pi * 2
	initStrafeDir := 1.0
	if npcRandFloat(npcRT, id) < 0.5 {
		initStrafeDir = -1.0
	}
	initStrafeTimer := npcRandRange(npcRT, id, prof.Combat.StrafeFlipMinSec, prof.Combat.StrafeFlipMaxSec)
	initThinkTimer := npcRandRange(npcRT, id, 0, 0.45)

	a := &Actor{
		ID:             id,
		MapID:          mapID,
		Name:           def.Name,
		IsBot:          true,
		Tier:           tier,
		NpcType:        def.TypeID,
		NpcDefID:       def.ID,
		Evolved:        evolved,
		NPC:            npcRT,
		Level:          npcLevel,
		RadiusM:        radius,
		SpeedMult:      speedMult,
		Avatar:         avatar,
		ClubID:         clubID,
		Faction:        prof.Faction,
		StanceIdx:      1, // combat
		X:              x,
		Y:              y,
		HP:             hp,
		MaxHP:          hp,
		SP:             npcSP,
		MaxSP:          npcSP,
		BaseAtt:        att,
		BaseDef:        defStat,
		Rage:           maxInt(15, def.Stats.Rage),
		Money:          npcMoney,
		Proficiencies:  buildNpcProficiencies(def),
		SkillLevels:    skillLevels,
		SkillChoices:   skillChoices,
		Equipment:      eq,
		Inventory:      inv,
		Alive:          true,
		BotPatrolAngle: initAngle,
		BotThinkTimer:  initThinkTimer,
		BotStrafeDir:   initStrafeDir,
		BotStrafeTimer: initStrafeTimer,
	}
	w.initSpecialNpcRuntimeLocked(a)
	w.AssembleNpcSkillsLocked(a, def, prof)
	w.syncActorGunStateLocked(a)
	w.actors[id] = a
	w.zoneIndexDirty = true
	return a
}

func (w *SimWorld) randNpcOpenMapLocked(avoidDeep, onlyCurrentlyOpen bool) (int, bool) {
	var pool []int
	for _, mid := range w.zoneOrder {
		z := w.zones[mid]
		if z == nil || z.Meta.NoRandomNPC {
			continue
		}
		if onlyCurrentlyOpen && z.Meta.Restricted {
			continue
		}
		if avoidDeep && z.Meta.IsDeepZone {
			continue
		}
		pool = append(pool, mid)
	}
	if len(pool) == 0 {
		for _, mid := range w.zoneOrder {
			z := w.zones[mid]
			if z == nil {
				continue
			}
			if onlyCurrentlyOpen && z.Meta.Restricted {
				continue
			}
			if !z.Meta.NoRandomNPC {
				pool = append(pool, mid)
			}
		}
	}
	if len(pool) == 0 {
		return 0, false
	}
	return pool[w.rng.Intn(len(pool))], true
}

// spawnInitialWave seeds Stage 0 (0禁):
// - In standard/quick mode: mirrors legacy npcdict spawn_npc_all (map_plan + spawn_rules init, Type 92 fireseeds deferred to DLC).
// - In demo mode: preserves lightweight deterministic Map 0 & open-map training targets.
func (w *SimWorld) spawnInitialWave() {
	if w.Mode == "quick" || w.Mode == "standard" {
		w.spawnInitialWaveLegacy()
		w.anchorHiddenSCPCloudLocked()
		return
	}
	type90 := w.npcDefsByType(90)
	type91 := w.npcDefsByType(91)
	var type92 []*config.NpcDef
	for _, n := range w.npcDefsByType(92) {
		if n.Name != "✦真实的火种" {
			type92 = append(type92, n)
		}
	}

	for zi, mid := range w.zoneOrder {
		z := w.zones[mid]
		if z == nil {
			continue
		}
		if mid == 0 && len(type90) > 0 {
			spawnSpots := [][2]float64{{58, 52}, {31, 38}, {45, 28}}
			for idx, pt := range spawnSpots {
				def := type90[idx%len(type90)]
				w.spawnNpcFromDef(mid, def, pt[0], pt[1])
			}
			continue
		}
		// Skip the non-anchor zone already closed in 0禁 initial 2-area restriction
		if z.Meta.Restricted {
			continue
		}

		// Non-zero open maps receive 2各路党派 + 1种火
		if len(type90) > 0 {
			pts := [][2]float64{{30, 33}, {60, 36}}
			for k, pt := range pts {
				def := type90[(zi+k)%len(type90)]
				w.spawnNpcFromDef(mid, def, pt[0], pt[1])
			}
		}

		// Check spawn_rules.json subMapOverrides for TypeID 92 (种火)
		var pickedSeed *config.NpcDef
		if subMap, ok := w.gd.SpawnRules.SubMapOverrides[92]; ok {
			for seedName, mapIDs := range subMap {
				for _, candidateID := range mapIDs {
					if candidateID == mid {
						if d := w.findNpcDef(92, seedName); d != nil {
							pickedSeed = d
							break
						}
					}
				}
				if pickedSeed != nil {
					break
				}
			}
		}
		if pickedSeed == nil && len(type92) > 0 {
			pickedSeed = type92[zi%len(type92)]
		}
		if pickedSeed != nil {
			w.spawnNpcFromDef(mid, pickedSeed, 42, 63)
		}
	}

	// Single TypeID 91 (数据残影-？？？) on an active open non-zero map
	if len(type91) > 0 {
		targetMap := 0
		for _, mid := range w.zoneOrder {
			if mid != 0 {
				if z := w.zones[mid]; z != nil && !z.Meta.Restricted {
					targetMap = mid
					break
				}
			}
		}
		if z := w.zones[targetMap]; z != nil {
			sx, sy := w.findSafeSpawn(z)
			w.spawnNpcFromDef(targetMap, type91[0], sx, sy)
		}
	}
}

func (w *SimWorld) spawnInitialWaveLegacy() {
	overriddenTypes := make(map[int]bool)

	// 1. Per-map fixed NPC plans (e.g. map_00 Type 1 红暮, map_32 Type 88 SCP), excluding deferred Type 92 fireseeds.
	for _, mid := range w.zoneOrder {
		z := w.zones[mid]
		if z == nil {
			continue
		}
		var npcSpawns map[int]int
		var npcSpawnPoints map[int][]config.NPCSpawnPoint
		if w.gd.MapTemplatesLoaded {
			tmpl := w.gd.MapTemplatesByID[z.Meta.TemplateID]
			if tmpl == nil {
				continue
			}
			npcSpawns = tmpl.NPCSpawns
			npcSpawnPoints = tmpl.NPCSpawnPoints
		} else {
			mDef := w.gd.MapsByID[mid]
			if mDef == nil || z.Meta.BranchIdx < 0 || z.Meta.BranchIdx >= len(mDef.Branches) {
				continue
			}
			npcSpawns = mDef.Branches[z.Meta.BranchIdx].NPCSpawns
			npcSpawnPoints = mDef.Branches[z.Meta.BranchIdx].NPCSpawnPoints
		}
		for typeID, count := range npcSpawns {
			if typeID == 92 || count <= 0 {
				continue
			}
			defs := w.npcDefsByType(typeID)
			if typeID == 1 {
				if autoRed := w.findNpcDef(1, "红暮-自动托管"); autoRed != nil {
					defs = []*config.NpcDef{autoRed}
				}
			}
			if len(defs) == 0 {
				continue
			}
			overriddenTypes[typeID] = true
			for i := 0; i < count; i++ {
				def := defs[i%len(defs)]
				var sx, sy float64
				if points := npcSpawnPoints[typeID]; i < len(points) {
					pt := points[i]
					if pt.Name != "" {
						def = w.findNpcDef(typeID, pt.Name)
						if def == nil {
							continue
						}
					}
					var ok bool
					sx, sy, ok = fixedNPCSpawn(z, pt.Vec2, w.actors)
					if !ok {
						continue
					}
				} else {
					sx, sy = w.FindOpenActorSpawn(z)
				}
				w.spawnNpcFromDef(mid, def, sx, sy)
			}
		}
	}

	// 2. Global init rules from spawn_rules.json (skipping deferred Type 92 fireseeds).
	for _, rule := range w.gd.SpawnRules.Rules {
		if rule.SpawnStage != "init" || rule.Num <= 0 || rule.TypeID == 92 {
			continue
		}
		if overriddenTypes[rule.TypeID] {
			continue
		}
		defs := w.npcDefsByType(rule.TypeID)
		if len(defs) == 0 {
			continue
		}
		excl := make(map[string]bool, len(rule.Exclude))
		for _, ex := range rule.Exclude {
			excl[ex] = true
		}
		var pool []*config.NpcDef
		for _, d := range defs {
			if !excl[d.Name] {
				pool = append(pool, d)
			}
		}
		if len(pool) == 0 {
			continue
		}
		avoidDeep := isHiddingNpcType(rule.TypeID)
		spawnNum := rule.Num
		if rule.TypeID == 90 {
			if scale := JudgeModeDensityScale(w.Mode, len(w.zones)); scale < 1.0 {
				spawnNum = maxInt(1, int(math.Round(float64(spawnNum)*scale)))
			}
		}
		for i := 0; i < spawnNum; i++ {
			def := pool[i%len(pool)]
			var targetMid int
			switch rule.TargetMode {
			case "map_ids":
				if len(rule.MapIDs) == 0 {
					continue
				}
				cand := rule.MapIDs[w.rng.Intn(len(rule.MapIDs))]
				if w.zones[cand] == nil {
					continue
				}
				targetMid = cand
			default:
				m, ok := w.randNpcOpenMapLocked(avoidDeep, true)
				if !ok {
					continue
				}
				targetMid = m
			}
			tz := w.zones[targetMid]
			if tz == nil {
				continue
			}
			sx, sy := w.FindOpenActorSpawn(tz)
			w.spawnNpcFromDef(targetMid, def, sx, sy)
		}
	}

	// 3. Stage 0 (0禁): randomly deploy 1 of the 3 Phase-1 Data Fragment heroines onto an open map;
	// the remaining 2 heroines deploy at Stage 2 (2禁).
	openMaps := w.openMapIDsLocked()
	if len(openMaps) > 0 {
		heroineNames := []string{"风纪委员 静流", "讲解员 梦美", "喧哗少女 叶留佳"}
		pickedName := heroineNames[w.rng.Intn(len(heroineNames))]
		if hd := w.findNpcDef(14, pickedName); hd != nil {
			targetMid := openMaps[w.rng.Intn(len(openMaps))]
			if tz := w.zones[targetMid]; tz != nil {
				sx, sy := w.FindOpenActorSpawn(tz)
				w.spawnNpcFromDef(targetMid, hd, sx, sy)
				w.Match.SetVar("stage0_heroine", pickedName)
			}
		}
	}
}

func (w *SimWorld) spawnAcrossOpenMaps(def *config.NpcDef, openMaps []int, slotIdx int, preferMap0 bool) {
	if def == nil || len(openMaps) == 0 {
		return
	}
	targetMap := -1
	if preferMap0 {
		for _, mid := range openMaps {
			if mid == 0 {
				targetMap = 0
				break
			}
		}
	}
	if targetMap < 0 {
		// Naturally scatter stage NPCs across all eligible open maps (avoiding NoRandomNPC & deepzones for hiding types).
		if picked, ok := w.randNpcOpenMapLocked(isHiddingNpcType(def.TypeID), true); ok {
			targetMap = picked
		} else {
			targetMap = openMaps[slotIdx%len(openMaps)]
		}
	}
	tz := w.zones[targetMap]
	if tz == nil {
		return
	}
	sx, sy := w.FindOpenActorSpawn(tz)
	w.spawnNpcFromDef(targetMap, def, sx, sy)
}
