package engine

import (
	"fmt"
	"sort"
	"strings"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

// pickSummonMapsLocked returns up to n distinct open maps (preferring non-zero maps unless none remain).
func (w *SimWorld) pickSummonMapsLocked(n int) []int {
	var nonZero, zeroIncluded []int
	for _, mid := range w.zoneOrder {
		z := w.zones[mid]
		if z == nil || z.Meta.Restricted {
			continue
		}
		zeroIncluded = append(zeroIncluded, mid)
		if mid != 0 {
			nonZero = append(nonZero, mid)
		}
	}
	pool := nonZero
	if len(pool) == 0 {
		pool = zeroIncluded
	}
	if len(pool) == 0 {
		for mid := range w.zones {
			pool = append(pool, mid)
		}
		sort.Ints(pool)
	}
	if len(pool) == 0 {
		return nil
	}
	w.rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	out := make([]int, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, pool[i%len(pool)])
	}
	return out
}

func (w *SimWorld) useChallengerSealLocked(a *Actor, hotbarSlot int, it *config.ItemSpec) {
	if a == nil || a.IsBot || w.Match.IsEnded() {
		return
	}
	if w.Match.Phase == MatchPhaseDuel || w.Match.DuelStarted {
		w.pushLog(a.ID, "system", "当前处于死斗模式，无法召唤新的幻影执行官。")
		return
	}
	name := it.Name
	consumeOneItemStack(w, a, hotbarSlot, it)

	enforcers := w.npcDefsByType(7)
	sort.Slice(enforcers, func(i, j int) bool { return enforcers[i].ID < enforcers[j].ID })
	if len(enforcers) > 0 {
		maps := w.pickSummonMapsLocked(len(enforcers))
		for i, def := range enforcers {
			mid := a.MapID
			if i < len(maps) {
				mid = maps[i]
			}
			if tz := w.zones[mid]; tz != nil {
				sx, sy := w.findSafeSpawn(tz)
				w.spawnNpcFromDef(mid, def, sx, sy)
			}
		}
	}

	w.Match.SetVar("secphase_triggered", true)
	w.pushLog(a.ID, "loot", fmt.Sprintf("使用了「%s」！你已经呼唤了 3 名幻影执行官，现在寻找并击败他们，搜寻【社员专用的ID卡】吧！", name))
	msg := fmt.Sprintf("【二阶段开启】「%s」使用了「%s」，3 名幻影执行官（坂持金发 / 御坂美琴 / 风见幽香）已加入战场！击败他们收集 3 张「社员专用的ID卡」合成解除钥匙吧！", a.Name, name)
	w.broadcastGlobalLog("broadcast", msg)
	w.broadcastChatEventLocked("chat_system", "", "", msg)
	w.broadcastChatEventLocked("chat_story", "御坂 美琴", "", "擅自侵入禁区的你，应该对自己的下场有所觉悟了吧？")
	w.broadcastChatEventLocked("chat_story", "坂持 金发", "", "这个世界没有项圈，那只好由老师我亲手实施惩罚了。")
	w.broadcastChatEventLocked("chat_story", "风见 幽香", "", "还真有胆敢闯进禁区的人啊，我就奉陪到底吧。")
}

func (w *SimWorld) useRedKillChallengeLocked(a *Actor, hotbarSlot int, it *config.ItemSpec) {
	if a == nil || a.IsBot || w.Match.IsEnded() {
		return
	}
	if w.Match.Phase == MatchPhaseDuel || w.Match.DuelStarted {
		w.pushLog(a.ID, "system", "当前处于死斗模式，无法召唤参战者红暮与蓝凝。")
		return
	}
	name := it.Name
	consumeOneItemStack(w, a, hotbarSlot, it)

	targetMap := a.MapID
	if _, ok := w.zones[0]; ok {
		targetMap = 0
	}
	tz := w.zones[targetMap]
	challengers := w.npcDefsByType(19)
	sort.Slice(challengers, func(i, j int) bool { return challengers[i].ID < challengers[j].ID })
	if tz != nil {
		for _, def := range challengers {
			sx, sy := w.findSafeSpawn(tz)
			w.spawnNpcFromDef(targetMap, def, sx, sy)
		}
	}

	locName := "无月之影"
	if tz != nil {
		locName = tz.Meta.Name
	}
	w.Match.SetVar("redblue_challenge_triggered", true)
	w.pushLog(a.ID, "loot", fmt.Sprintf("你拿起了「%s」重重抛向天空！地图上空浮现出红杀组织的龙虎徽标！", name))
	msg := fmt.Sprintf("【终极挑战】「%s」在战场向「参战者 红暮 & 蓝凝」发起了真正红杀之力的挑战！她们已在【%s】现身！", a.Name, locName)
	w.broadcastGlobalLog("broadcast", msg)
	w.broadcastChatEventLocked("chat_system", "", "", msg)
	w.broadcastChatEventLocked("chat_story", "红暮", "", fmt.Sprintf("切，真是少见的要求，那么我会在【%s】等着你们的挑战！", locName))
	w.broadcastChatEventLocked("chat_story", "蓝凝", "", "英雄就该姗姗来迟，我会和姐姐一起迎接你们！")
}

func (w *SimWorld) useBlackShardLocked(a *Actor, hotbarSlot int, it *config.ItemSpec) {
	if a == nil || a.IsBot || w.Match.IsEnded() {
		return
	}
	if w.Match.Phase == MatchPhaseDuel || w.Match.DuelStarted {
		w.pushLog(a.ID, "system", "当前处于死斗模式，无法召唤 Dark Force。")
		return
	}
	name := it.Name
	consumeOneItemStack(w, a, hotbarSlot, it)

	dfDef := w.findNpcDef(12, "Dark Force")
	if dfDef == nil {
		dfs := w.npcDefsByType(12)
		if len(dfs) > 0 {
			dfDef = dfs[0]
		}
	}
	if dfDef != nil {
		maps := w.pickSummonMapsLocked(1)
		mid := a.MapID
		if len(maps) > 0 {
			mid = maps[0]
		}
		if tz := w.zones[mid]; tz != nil {
			sx, sy := w.findSafeSpawn(tz)
			w.spawnNpcFromDef(mid, dfDef, sx, sy)
		}
	}

	w.Match.SetVar("dfphase_triggered", true)
	w.pushLog(a.ID, "loot", fmt.Sprintf("使用了「%s」！你呼唤了一个未知的存在，寻找并击败她以夺取「游戏解除钥匙」吧！", name))
	msg := fmt.Sprintf("【深渊降临】「%s」使用了「%s」，未名存在「Dark Force」已降临战场！击败她或许能直接夺取锁定解除钥匙！", a.Name, name)
	w.broadcastGlobalLog("broadcast", msg)
	w.broadcastChatEventLocked("chat_system", "", "", msg)
}

func (w *SimWorld) usePoemOfRuinLocked(a *Actor, hotbarSlot int, it *config.ItemSpec) {
	if a == nil || a.IsBot || w.Match.IsEnded() {
		return
	}
	if w.Match.Phase == MatchPhaseDuel || w.Match.DuelStarted {
		w.pushLog(a.ID, "system", "当前处于死斗模式，无法发动「破灭之诗」。")
		return
	}
	name := it.Name
	consumeOneItemStack(w, a, hotbarSlot, it)

	a.RP = 0
	if a.Player != nil {
		a.Player.UsedPoemOfRuin = true
	}

	// Remove 红暮-自动托管 and deploy true 红暮 at Map 0 (ONLY if alert bot was not already destroyed).
	foundAutoRed := false
	for id, npc := range w.actors {
		if npc != nil && npc.IsBot && npc.Name == "红暮-自动托管" {
			foundAutoRed = true
			delete(w.actors, id)
			w.zoneIndexDirty = true
		}
	}
	rFlag, _ := w.Match.Vars["rdown"].(bool)
	autoRedAlreadyDestroyed := !foundAutoRed && (w.Match.RedDefeated || rFlag)
	if !autoRedAlreadyDestroyed {
		if realRed := w.findNpcDef(1, "红暮"); realRed != nil {
			mid := 0
			if w.zones[0] == nil {
				mid = a.MapID
			}
			if tz := w.zones[mid]; tz != nil {
				sx, sy := w.findSafeSpawn(tz)
				w.spawnNpcFromDef(mid, realRed, sx, sy)
			}
		}
	} else {
		w.broadcastChatEventLocked("chat_system", "", "", "警报托管机早已损毁，红暮本体未被惊动降临……")
	}
	// Deploy 拟似意识 ■ (typeId=4) at Map 33 (雏菊之丘, matching legacy 'name:雏菊之丘') or an open map
	if glitchDefs := w.npcDefsByType(4); len(glitchDefs) > 0 {
		mid := 33
		if w.zones[mid] == nil {
			if ms := w.pickSummonMapsLocked(1); len(ms) > 0 {
				mid = ms[0]
			} else {
				mid = a.MapID
			}
		}
		if tz := w.zones[mid]; tz != nil {
			sx, sy := w.FindOpenActorSpawn(tz)
			w.spawnNpcFromDef(mid, glitchDefs[0], sx, sy)
		}
	}

	w.Match.Hacked = true
	if w.Match.WeatherID < 14 || w.Match.WeatherID > 18 {
		w.Match.WeatherID = 17 // 极光 (wthchange '95')
		if !a.IsBot && a.Player != nil {
			a.Player.ChangedWeather = true
		}
	}
	w.Match.SetVar("thiphase_triggered", true)
	w.Match.SetVar("nocoal", true)
	w.Match.ConsoleAPIMax = 3
	w.Match.ConsoleAPI = 3

	// Purge existing 煤气罐 on Map 0 (ground + unopened chests) so later stages never spawn them either
	if z0 := w.zones[0]; z0 != nil {
		var coalIDs []uint64
		for gid, gi := range z0.Items {
			if gi != nil && gi.Item.EffectiveOriginName() == "煤气罐" {
				coalIDs = append(coalIDs, gid)
			}
		}
		for _, gid := range coalIDs {
			w.removeGroundItemLocked(z0, gid)
		}
		for _, ch := range z0.Chests {
			if ch == nil || len(ch.Items) == 0 {
				continue
			}
			kept := ch.Items[:0]
			for _, ci := range ch.Items {
				if ci.EffectiveOriginName() != "煤气罐" {
					kept = append(kept, ci)
				}
			}
			ch.Items = kept
		}
	}

	if a.Player != nil {
		a.Player.ConsoleUnlocked = true
		a.Player.ConsoleLastResult = "※ 权限重载完成，控制模块已解锁（可用信道 3/3）。"
		a.Player.PendingEventStory = &protocol.EventStoryView{
			BadgeText:   "权限重载 · CONTROL MODULE UNLOCKED",
			FinishLabel: "关闭通讯 [Space]",
			Pages: []config.StoryPage{
				{
					ID:          "thiphase_1",
					Title:       "异变序曲",
					BannerTitle: "SINGULARITY // THIPHASE",
					Lines: []config.StoryLine{
						{Text: "在你唱出那单一的旋律的霎那，整个虚拟世界起了翻天覆地的变化……"},
					},
				},
				{
					ID:    "thiphase_2",
					Title: "锁定打破",
					Lines: []config.StoryLine{
						{Color: "yellow", Text: "世界响应着这旋律，产生了异变……因为破灭之歌的作用，全部锁定被打破了！"},
					},
				},
				{
					ID:    "thiphase_3",
					Title: "电磁干扰",
					Lines: []config.StoryLine{
						{Text: "在下一个瞬间——像是受到电磁干扰般，你的战术界面突然变得花白一片。"},
					},
				},
				{
					ID:    "thiphase_4",
					Title: "未明讯息",
					Image: "/img/n_0.gif",
					Lines: []config.StoryLine{
						{Speaker: "？？？", Color: "slate", Text: "“……防火墙……已……\n……请到……山丘上……来……”"},
					},
				},
				{
					ID:    "thiphase_5",
					Title: "通讯切断",
					Lines: []config.StoryLine{
						{Text: "什么？"},
						{Text: "没等你反应过来，那位不速之客便已切断了通讯。你呆望着恢复如常的界面，试图厘清这段语焉不详的讯息究竟有何含义……"},
					},
				},
				{
					ID:    "thiphase_6",
					Title: "控制模块解锁",
					Lines: []config.StoryLine{
						{Color: "lime", Text: "※ 权限重载完成，控制模块已解锁。"},
						{Text: "……这又是什么时候的事？（按 [M] → 区域传送页面下方开启「子面板 · 战场控制模块」，全局可用信道 3/3。）"},
					},
				},
			},
		}
	}

	w.pushLog(a.ID, "combat", fmt.Sprintf("在你唱出「%s」那单一旋律的霎那，整个虚拟世界翻天覆地，全部禁区锁定已被打破！※ 权限重载完成，控制模块已解锁（可用信道 3/3）。", name))
	msg := fmt.Sprintf("【破灭之诗】「%s」触发了对虚拟现实的救济！真实红暮与拟似意识「■」已活性化，全图禁区封锁解除（天气：【%s】）！", a.Name, WeatherName(w.Match.WeatherID))
	w.broadcastGlobalLog("broadcast", msg)
	w.broadcastChatEventLocked("chat_system", "", "", msg)
	w.broadcastChatEventLocked("chat_story", "红暮", "", "红暮转身扛起6个煤气罐：哦，杀回来了么……不过你也就到此为止了！")
}

func (w *SimWorld) isActorWinnerLocked(a *Actor) bool {
	if a == nil {
		return false
	}
	for _, wid := range w.Match.WinnerIDs {
		if wid == a.ID {
			return true
		}
	}
	if a.Player != nil && a.Player.UserID > 0 {
		for _, wuid := range w.Match.WinnerUserIDs {
			if wuid == a.Player.UserID {
				return true
			}
		}
	}
	for _, wn := range w.Match.WinnerNames {
		if wn != "" && wn == a.Name {
			return true
		}
	}
	return false
}

func (w *SimWorld) buildEndingViewForLocked(viewer *Actor) *protocol.MatchEndingView {
	if !w.Match.IsEnded() {
		return nil
	}
	isWin := w.isActorWinnerLocked(viewer)
	winnerNames := append([]string(nil), w.Match.WinnerNames...)
	winnerLabel := w.Match.WinnerName
	if winnerLabel == "" && len(winnerNames) > 0 {
		winnerLabel = strings.Join(winnerNames, "、")
	}
	if winnerLabel == "" {
		winnerLabel = "无"
	}

	killNum := 0
	playerName := ""
	if viewer != nil {
		killNum = viewer.Kills
		playerName = viewer.Name
	}

	storyKey := w.Match.EndingType
	switch w.Match.EndingType {
	case "end2_last_survivor":
		if isWin {
			storyKey = "end2_winner"
		} else {
			storyKey = "end2_other"
		}
	case "end3_key_unlock":
		if isWin {
			storyKey = "end3_winner"
		} else {
			storyKey = "end3_other"
		}
	case "end5_nuke_detonate":
		if isWin {
			storyKey = "end5_winner"
		} else {
			storyKey = "end5_other"
		}
	case "end7_chaos_dissolve":
		if isWin {
			storyKey = "end7_winner"
		} else {
			storyKey = "end7_other"
		}
	}

	var pages []config.StoryPage
	if w.gd != nil && len(w.gd.Dialogues.EndingStories) > 0 {
		rawPages := w.gd.Dialogues.EndingStories[storyKey]
		if len(rawPages) == 0 {
			rawPages = w.gd.Dialogues.EndingStories[w.Match.EndingType]
		}
		if len(rawPages) > 0 {
			replacer := strings.NewReplacer(
				"{winner}", winnerLabel,
				"{killnum}", fmt.Sprintf("%d", killNum),
				"{playerName}", playerName,
			)
			pages = make([]config.StoryPage, len(rawPages))
			for i, pg := range rawPages {
				cp := pg
				cp.Title = replacer.Replace(pg.Title)
				cp.BannerTitle = replacer.Replace(pg.BannerTitle)
				cp.BannerSubtitle = replacer.Replace(pg.BannerSubtitle)
				if len(pg.WordCloud) > 0 {
					cp.WordCloud = append([]string(nil), pg.WordCloud...)
				}
				if len(pg.Lines) > 0 {
					cp.Lines = make([]config.StoryLine, len(pg.Lines))
					for j, ln := range pg.Lines {
						lnCp := ln
						lnCp.Speaker = replacer.Replace(ln.Speaker)
						lnCp.Text = replacer.Replace(ln.Text)
						cp.Lines[j] = lnCp
					}
				}
				pages[i] = cp
			}
		}
	}

	return &protocol.MatchEndingView{
		EndingType:  w.Match.EndingType,
		MatchID:     w.Match.MatchDBID,
		Title:       EndingTitle(w.Match.EndingType),
		WinMode:     w.Match.WinMode,
		IsWinner:    isWin,
		WinnerNames: winnerNames,
		Reason:      w.Match.EndingReason,
		Pages:       pages,
		Report:      w.buildInvestigationReportLocked(viewer, false, w.Match.EndingType),
	}
}

func (w *SimWorld) buildDeathViewForLocked(viewer *Actor) *protocol.DeathReportView {
	if viewer == nil || viewer.Alive || viewer.IsBot || w.Match.IsEnded() {
		return nil
	}
	rep := w.buildInvestigationReportLocked(viewer, true, "")
	if rep == nil {
		return nil
	}
	cause := rep.Headline
	killer := rep.KillerName
	lw := rep.LastWord
	lwDisplay := lw
	if lwDisplay == "" {
		lwDisplay = "（无）"
	}
	var pages []config.StoryPage
	if w.gd != nil && len(w.gd.Dialogues.EndingStories) > 0 {
		rawPages := w.gd.Dialogues.EndingStories["dead_local"]
		if len(rawPages) > 0 {
			replacer := strings.NewReplacer(
				"{playerName}", viewer.Name,
				"{deathCause}", cause,
				"{killerName}", killer,
				"{lastWord}", lwDisplay,
			)
			pages = make([]config.StoryPage, len(rawPages))
			for i, pg := range rawPages {
				cp := pg
				cp.Title = replacer.Replace(pg.Title)
				cp.BannerTitle = replacer.Replace(pg.BannerTitle)
				cp.BannerSubtitle = replacer.Replace(pg.BannerSubtitle)
				if len(pg.Lines) > 0 {
					cp.Lines = make([]config.StoryLine, len(pg.Lines))
					for j, ln := range pg.Lines {
						lnCp := ln
						lnCp.Speaker = replacer.Replace(ln.Speaker)
						lnCp.Text = replacer.Replace(ln.Text)
						cp.Lines[j] = lnCp
					}
				}
				pages[i] = cp
			}
		}
	}
	return &protocol.DeathReportView{
		StateCode:  rep.StateCode,
		DeathCause: cause,
		KillerName: killer,
		LastWord:   lw,
		Pages:      pages,
		Report:     rep,
	}
}
