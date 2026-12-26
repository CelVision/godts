package engine

import (
	"fmt"
	"strings"
)

// AdvanceRestrictionStage triggers the next禁区 stage (0->1->2->3+ forced end).
func (w *SimWorld) AdvanceRestrictionStage(requesterID uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.advanceRestrictionStageLocked(true)
	_ = requesterID
}

func (w *SimWorld) broadcastGlobalLog(channel, text string) {
	w.recordNewsLocked("", channel, "", 0, "", text)
	for _, a := range w.actors {
		if !a.IsBot {
			w.pushLog(a.ID, channel, text)
		}
	}
}

func (w *SimWorld) openMapIDsLocked() []int {
	var out []int
	for _, mid := range w.zoneOrder {
		if z := w.zones[mid]; z != nil && !z.Meta.Restricted {
			out = append(out, mid)
		}
	}
	return out
}

func (w *SimWorld) advanceAreasLocked() (closedNames []string, allClosed bool) {
	start := w.Match.RestrictedCount
	end, _ := JudgeNextRestrictedEnd(start, w.Match.Rules.AreaAdd, len(w.Match.AreaOrder))
	for i := start; i < end; i++ {
		mid := w.Match.AreaOrder[i]
		if cz := w.zones[mid]; cz != nil {
			cz.Meta.Restricted = true
			closedNames = append(closedNames, cz.Meta.Name)
		}
	}
	w.Match.RestrictedCount = end

	open := w.openMapIDsLocked()
	if len(open) == 0 || (w.Mode != "standard" && w.Match.RestrictStage >= w.Match.Rules.MaxRestrictStages && len(open) == 0) {
		return closedNames, true
	}

	// Build non-deepzone escape destination list for NPCs (matching legacy $npc_away_from_deepzones = 1)
	var nonDeepOpen []int
	var escOpen []int
	for _, mid := range open {
		mz := w.zones[mid]
		if mz == nil {
			continue
		}
		if !mz.Meta.NoEscTP {
			escOpen = append(escOpen, mid)
		}
		if !mz.Meta.IsDeepZone {
			nonDeepOpen = append(nonDeepOpen, mid)
		}
	}
	if len(escOpen) == 0 {
		escOpen = open
	}
	if len(nonDeepOpen) == 0 {
		nonDeepOpen = escOpen
	}

	// Evacuate all live players & non-sentinel NPCs from any restricted map (including Map 0)
	autoEsc := w.Match.AutoEscapeEnabled()
	for _, a := range w.actors {
		if !a.Alive {
			continue
		}
		az := w.zones[a.MapID]
		if az == nil || !az.Meta.Restricted {
			continue
		}
		if !a.IsBot && (w.Match.Hacked || w.Match.HackLeftSec > 0) {
			continue
		}
		if a.IsBot && isSentinelNpcType(a.NpcType) {
			continue
		}
		if !a.IsBot && !autoEsc {
			a.HP = 0
			a.Alive = false
			if a.Player != nil {
				a.Player.Eliminated = true
			}
			w.spawnCorpseLocked(a)
			w.pushLog(a.ID, "combat", fmt.Sprintf("连斗阶段自动躲避已关闭，你停留在新禁区「%s」中未能逃离，已被禁区消灭！", az.Meta.Name))
			lw, lwSuffix := w.actorLastWordLocked(a)
			w.freezeDeathRecordLocked(a, 11, "", "禁区封锁系统", lw)
			w.broadcastLastWordToChatLocked(a, lw)
			w.broadcastTypedNewsLocked("death11", "kill", fmt.Sprintf("【禁区死亡】「%s」未能离开禁区「%s」，已死于禁区！%s", a.Name, az.Meta.Name, lwSuffix), lw)
			continue
		}
		var destID int
		if a.IsBot {
			destID = nonDeepOpen[w.rng.Intn(len(nonDeepOpen))]
		} else {
			destID = escOpen[w.rng.Intn(len(escOpen))]
		}
		if dz := w.zones[destID]; dz != nil {
			a.MapID = destID
			if a.IsBot {
				a.X, a.Y = w.FindOpenActorSpawn(dz)
			} else {
				a.X, a.Y = w.findSafeTeleportSpawn(dz)
			}
			if !a.IsBot {
				w.pushLog(a.ID, "system", fmt.Sprintf("「%s」已是禁区，紧急撤离至「%s」！", az.Meta.Name, dz.Meta.Name))
			}
		}
	}
	return closedNames, false
}

func (w *SimWorld) advanceRestrictionStageLocked(broadcast bool) {
	if w.Match.IsEnded() {
		return
	}
	wasHacked := w.Match.Hacked || w.Match.HackLeftSec > 0
	// Mobile PC hack strictly lasts until the next restriction stage begins and never extends match time.
	w.Match.Hacked = false
	w.Match.HackLeftSec = 0
	w.Match.RestrictStage++
	w.Match.RestrictSec = w.Match.Rules.RestrictIntervalSec
	if w.Match.Phase == MatchPhaseDuel {
		w.Match.RestrictSec = JudgeDuelRestrictInterval(w.Mode, w.Match.RestrictSec)
	}
	if w.Match.WeatherID <= 9 {
		w.Match.WeatherID = w.rng.Intn(10)
	}
	if w.Match.ConsoleAPIMax > 0 && w.Match.ConsoleAPI < w.Match.ConsoleAPIMax {
		w.Match.ConsoleAPI++
	}
	if wasHacked && broadcast {
		w.broadcastTypedNewsLocked("csl_hack", "area", "【禁区重锁】新一轮禁区推进开始，此前「移动PC」的禁区解除效果已失效！", "")
	}

	enteredComboNow := false
	disbandedCnt := 0
	if w.Match.Phase != MatchPhaseDuel && w.Match.Phase != MatchPhaseCombo {
		if w.Mode == "demo" {
			if w.Match.Rules.ComboStage > 0 && w.Match.RestrictStage >= w.Match.Rules.ComboStage {
				enteredComboNow, disbandedCnt = w.enterComboLocked(false, "stage")
			}
		} else {
			if w.Match.Rules.StopEntryStage > 0 && w.Match.RestrictStage >= w.Match.Rules.StopEntryStage && w.Match.ValidPlayers > 0 {
				w.enterStopEntryLocked(false)
			}
			if (w.Match.Rules.ComboStage > 0 && w.Match.RestrictStage >= w.Match.Rules.ComboStage && w.Match.ValidPlayers > 0) ||
				(w.Match.Phase == MatchPhaseStopEntry && w.Match.Rules.ComboLimit > 0 && w.Match.AlivePlayers <= w.Match.Rules.ComboLimit) {
				enteredComboNow, disbandedCnt = w.enterComboLocked(false, "stage")
			}
		}
	}

	closedNames, allClosed := w.advanceAreasLocked()
	closedStr := strings.Join(closedNames, "、")
	if allClosed {
		for _, a := range w.actors {
			if !a.Alive {
				continue
			}
			a.HP = 0
			a.Alive = false
			if a.Player != nil {
				a.Player.Eliminated = true
			}
			if !a.IsBot {
				w.pushLog(a.ID, "combat", "全图已沦为最终禁区，你未能逃离，已于禁区中死亡！")
				lw := ""
				if a.Player != nil {
					lw = a.Player.LastWord
					w.freezeDeathRecordLocked(a, 11, "全图禁区合拢（全部禁死）", "禁区封锁系统", lw)
				}
				w.broadcastLastWordToChatLocked(a, lw)
			}
		}
		reason := fmt.Sprintf("第 %d 禁（%s）关闭后，全图 %d 区已全部沦为禁区，全员均在禁区中死亡（全部禁死），本局强制结束！", w.Match.RestrictStage, closedStr, len(w.Match.AreaOrder))
		w.tryConcludeMatchLocked(MatchEndRequest{
			EndingType: "end1_all_restricted",
			WinMode:    1,
			Reason:     reason,
			Broadcast:  broadcast,
		})
		if broadcast {
			w.broadcastChatEventLocked("chat_system", "", "", "游戏结束！全图已全部沦为禁区，全员禁死。")
		}
		return
	}

	w.recountPlayersLocked()
	if w.Mode != "demo" && w.Match.Rules.StopEntryStage > 0 && w.Match.RestrictStage >= w.Match.Rules.StopEntryStage && w.Match.ValidPlayers <= 0 {
		reason := fmt.Sprintf("第 %d 禁（%s）开启且无人激活参战，本局以无人参加结束并进入下局倒计时。", w.Match.RestrictStage, closedStr)
		w.tryConcludeMatchLocked(MatchEndRequest{
			EndingType: "end4_no_participants",
			WinMode:    4,
			Reason:     reason,
			Broadcast:  broadcast,
		})
		return
	}
	if w.Mode == "quick" || w.Mode == "standard" {
		w.spawnStageLootAndTrapsLocked(w.Match.RestrictStage)
	}
	if w.Match.Phase == MatchPhaseDuel {
		if broadcast {
			w.broadcastTypedNewsLocked("addarea", "area", fmt.Sprintf("【%d禁 · 死斗禁区推进｜新增禁区: %s｜天气: %s】死斗模式持续中，不补充任何 NPC！", w.Match.RestrictStage, closedStr, WeatherName(w.Match.WeatherID)), "")
			w.broadcastChatEventLocked("chat_system", "", "", fmt.Sprintf("增加禁区：%s（死斗模式）", closedStr))
		}
		w.evaluateMatchLifecycleLocked()
		return
	}
	openMaps := w.openMapIDsLocked()

	switch w.Match.RestrictStage {
	case 1: // 1禁：全息幻象 (Type 2) + 真职人 (Type 11) + 循环使者/妖精幻象 (Type 13)
		holos := w.npcDefsByType(2)
		for i, d := range holos {
			w.spawnAcrossOpenMaps(d, openMaps, i, false)
		}
		artisans := w.npcDefsByType(11)
		for i, d := range artisans {
			w.spawnAcrossOpenMaps(d, openMaps, i+2, false)
		}
		fairies := w.npcDefsByType(13)
		for i, d := range fairies {
			w.spawnAcrossOpenMaps(d, openMaps, i+4, false)
		}
		if broadcast {
			w.broadcastTypedNewsLocked("addarea", "area", fmt.Sprintf("【1禁开启 · 新增禁区: %s｜天气: %s】全息幻象、真职人（1/2 移速）与妖精幻象已部署至剩余安全区！", closedStr, WeatherName(w.Match.WeatherID)), "")
			w.broadcastChatEventLocked("chat_system", "", "", fmt.Sprintf("增加禁区：%s（天气：%s）", closedStr, WeatherName(w.Match.WeatherID)))
			w.storyPutChatLocked("areaadd20")
		}
		w.evaluateMatchLifecycleLocked()

	case 2: // 2禁：杏仁豆腐 (Type 5) + 黑幕 (Type 6) + 数据碎片三女主 (Type 14 Phase-1)；quick 模式同步进连斗
		tofus := w.npcDefsByType(5)
		idx := 0
		for round := 0; round < 2; round++ {
			for _, d := range tofus {
				w.spawnAcrossOpenMaps(d, openMaps, idx, false)
				idx++
			}
		}
		if xilin := w.findNpcDef(6, "Acg_Xilin"); xilin != nil {
			w.spawnAcrossOpenMaps(xilin, openMaps, 0, false)
			w.spawnAcrossOpenMaps(xilin, openMaps, 1, false)
		}
		stage0Heroine := ""
		if w.Match.Vars != nil {
			if s, ok := w.Match.Vars["stage0_heroine"].(string); ok {
				stage0Heroine = s
			}
		}
		heroinePhase1 := []string{"风纪委员 静流", "讲解员 梦美", "喧哗少女 叶留佳"}
		spawnIdx := 0
		for _, hName := range heroinePhase1 {
			if hName == stage0Heroine {
				continue
			}
			if hd := w.findNpcDef(14, hName); hd != nil {
				if hName == "风纪委员 静流" {
					if z33 := w.zones[33]; z33 != nil && !z33.Meta.Restricted {
						sx, sy := w.FindOpenActorSpawn(z33)
						w.spawnNpcFromDef(33, hd, sx, sy)
						spawnIdx++
						continue
					}
				}
				w.spawnAcrossOpenMaps(hd, openMaps, spawnIdx, false)
				spawnIdx++
			}
		}
		if broadcast {
			comboTag := ""
			if enteredComboNow {
				comboTag = " · 连斗开启"
			}
			w.broadcastTypedNewsLocked("addarea", "area", fmt.Sprintf("【2禁%s｜新增禁区: %s｜天气: %s】杏仁豆腐、黑幕(Acg_Xilin)（2/3 移速）与 数据碎片·三女主（二段进化）已降临剩余安全区！", comboTag, closedStr, WeatherName(w.Match.WeatherID)), "")
			w.broadcastChatEventLocked("chat_system", "", "", fmt.Sprintf("增加禁区：%s（天气：%s）", closedStr, WeatherName(w.Match.WeatherID)))
			if enteredComboNow {
				w.broadcastTypedNewsLocked("combo", "area", "【连斗开启】第 2 禁已至，游戏进入连斗阶段！禁止新建或加入队伍。", "")
				w.broadcastChatEventLocked("chat_system", "", "", "游戏进入连斗阶段！禁止新建或加入队伍。")
			}
			w.storyPutChatLocked("areaadd40")
		}
		w.evaluateMatchLifecycleLocked()

	default: // 3禁及以上（35图大房间长局持续推进禁区）
		if broadcast {
			if enteredComboNow {
				w.broadcastTypedNewsLocked("combo", "area", fmt.Sprintf("【%d禁 · 停激活与连斗开启｜新增禁区: %s｜天气: %s】已停止新玩家进场，强制解散全部队伍（%d 人离队），关闭自动躲避禁区，正式开启胜负判定！", w.Match.RestrictStage, closedStr, WeatherName(w.Match.WeatherID), disbandedCnt), "")
				w.broadcastChatEventLocked("chat_system", "", "", fmt.Sprintf("增加禁区：%s（天气：%s）", closedStr, WeatherName(w.Match.WeatherID)))
				w.broadcastChatEventLocked("chat_system", "", "", "第 3 禁已至：停止激活入场，全员进入生死连斗！自动躲避已关闭，队伍已强制解散！")
			} else {
				w.broadcastTypedNewsLocked("addarea", "area", fmt.Sprintf("【%d禁推进｜新增禁区: %s｜天气: %s】连斗持续进行中（剩余 %d 个安全区域）。", w.Match.RestrictStage, closedStr, WeatherName(w.Match.WeatherID), len(openMaps)), "")
				w.broadcastChatEventLocked("chat_system", "", "", fmt.Sprintf("增加禁区：%s（天气：%s）", closedStr, WeatherName(w.Match.WeatherID)))
			}
		}
		w.evaluateMatchLifecycleLocked()
	}
}

func (w *SimWorld) tryEvolveHeroine(target *Actor) bool {
	return w.tryEvolveNpcWithKiller(target, "")
}

func (w *SimWorld) tryEvolveHeroineWithKiller(target *Actor, killerName string) bool {
	return w.tryEvolveNpcWithKiller(target, killerName)
}

// tryEvolveNpcWithKiller runs data-driven multi-stage evolution from npcs.json EvolveMap (T14/T12/T21/T89).
func (w *SimWorld) tryEvolveNpcWithKiller(target *Actor, killerName string) bool {
	if target == nil || !target.IsBot {
		return false
	}
	if target.NpcType == 14 && target.Evolved {
		return false
	}
	evoMap, ok := w.gd.NPCs.EvolveMap[target.NpcType]
	if !ok {
		return false
	}
	evoName, ok := evoMap[target.Name]
	if !ok || evoName == "" {
		return false
	}
	// Guard self-looping evolutions (e.g. T89 是TSEROF啦！) with bounded lives.
	if target.Evolved && evoName == target.Name {
		if target.NPC == nil {
			return false
		}
		if target.NPC.CustomVars == nil {
			target.NPC.CustomVars = make(map[string]any)
		}
		lives, ok := target.NPC.CustomVars["evoLivesLeft"].(int)
		if !ok {
			if target.NpcType == 89 && target.Name == "是TSEROF啦！" {
				lives = 3
			} else {
				return false
			}
		}
		if lives <= 0 {
			return false
		}
		target.NPC.CustomVars["evoLivesLeft"] = lives - 1
	} else if target.Evolved && target.NpcType != 89 {
		return false
	}
	evoDef := w.findNpcDef(target.NpcType, evoName)
	if evoDef == nil {
		return false
	}
	oldName := target.Name
	eq, inv, clubID := w.buildNpcEquipmentAndInventory(evoDef)
	target.Name = evoDef.Name
	if evoDef.Avatar >= 0 {
		target.Avatar = fmt.Sprintf("n_%d.gif", evoDef.Avatar)
	}
	target.Evolved = true
	var evoProf *CompiledAIProfile
	if target.NPC != nil {
		target.NPC.Evolved = true
		if target.NPC.BossPhase < 2 {
			target.NPC.BossPhase = 2
		}
		evoProf = w.resolveBlueprintProfile(target)
		w.applyProfileToNpcLocked(target, evoProf)
	}
	target.Alive = true
	if evoDef.Stats.Level > 0 {
		target.Level = evoDef.Stats.Level
	}
	switch target.NpcType {
	case 14:
		if evoDef.Stats.MaxHP > 0 {
			target.MaxHP = evoDef.Stats.MaxHP
		}
		target.HP = target.MaxHP
		if evoDef.Stats.MaxSP > 0 {
			target.MaxSP = evoDef.Stats.MaxSP
		} else {
			target.MaxSP = 400
		}
		target.SP = target.MaxSP
		if evoDef.Stats.Att > 0 {
			target.BaseAtt = evoDef.Stats.Att
		}
		if evoDef.Stats.Def > 0 {
			target.BaseDef = evoDef.Stats.Def
		}
		target.SpeedMult = 1.0
	case 12:
		// Dark Force成体: high-budget endgame raid boss (between 天神 and SCP).
		target.MaxHP = maxInt(target.MaxHP, 24000)
		target.HP = target.MaxHP
		target.BaseAtt = maxInt(140, target.BaseAtt*2)
		target.BaseDef = maxInt(110, target.BaseDef*2)
		target.SpeedMult = 0.72
	default:
		if evoDef.Stats.MaxHP > 0 {
			target.MaxHP = evoDef.Stats.MaxHP
		}
		target.HP = target.MaxHP
		if evoDef.Stats.Att > 0 {
			target.BaseAtt = evoDef.Stats.Att
		}
		if evoDef.Stats.Def > 0 {
			target.BaseDef = evoDef.Stats.Def
		}
		if target.NpcType == 89 && target.Name == "是TSEROF啦！" {
			target.Level = minInt(255, target.Level+5)
			target.Rage = minInt(255, target.Rage+25)
		}
	}
	target.ClubID = clubID
	target.Equipment = eq
	target.Inventory = inv
	target.Proficiencies = buildNpcProficiencies(evoDef)
	w.AssembleNpcSkillsLocked(target, evoDef, evoProf)
	target.ReloadLeft = 0
	target.FireSlowLeft = 0
	target.MagAmmo = 0
	w.syncActorGunStateLocked(target)
	target.Injuries = ""
	target.Ailments = ""
	target.StunLeft = 0
	target.SlowLeft = 0
	target.BarrierHeatPct = 0
	target.BarrierBroken = false
	target.DialogueMet = false
	target.DialogueHalfHP = false
	if evoDef.Stats.Money >= 0 {
		target.Money = evoDef.Stats.Money
	}

	title := "NPC 形态进化"
	if target.NpcType == 14 {
		title = "数据碎片觉醒"
	}
	if killerName != "" {
		w.broadcastTypedNewsLocked("evonpc", "story", fmt.Sprintf("【%s】「%s」击杀了「%s」，却发现对方展现出了第二形态：「%s」（全速二阶段）！", title, killerName, oldName, evoDef.Name), "")
	} else {
		w.broadcastTypedNewsLocked("evonpc", "story", fmt.Sprintf("【%s】「%s」突破限制，形态进化为「%s」（全速二阶段）！", title, oldName, evoDef.Name), "")
	}
	return true
}
