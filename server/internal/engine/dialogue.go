package engine

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

const (
	npcSpeechCooldownSec     = 10.0
	npcCritSpeechCooldownSec = 6.0
	npcRangeSpeechCooldown   = 15.0
	maxPendingSpeeches       = 12
)

func npcKeyCandidates(typeID int, name string) []string {
	var out []string
	push := func(tid int, nm string) {
		nm = strings.TrimSpace(nm)
		if nm == "" {
			return
		}
		k := strconv.Itoa(tid) + ":" + nm
		for _, ex := range out {
			if ex == k {
				return
			}
		}
		out = append(out, k)
	}

	push(typeID, name)
	trimmed := strings.TrimSuffix(name, "-自动托管")
	trimmed = strings.TrimPrefix(trimmed, "思念体-")
	if trimmed != name {
		push(typeID, trimmed)
	}
	if typeID == 19 {
		if trimmed == "红暮" {
			push(1, "红暮")
		} else if trimmed == "蓝凝" {
			push(9, "蓝凝")
		}
	}
	return out
}

func (w *SimWorld) lookupNpcChatLocked(a *Actor) *config.NpcChatProfile {
	if w == nil || w.gd == nil || a == nil || !a.IsBot || len(w.gd.NpcChatByKey) == 0 {
		return nil
	}
	for _, k := range npcKeyCandidates(a.NpcType, a.Name) {
		if prof, ok := w.gd.NpcChatByKey[k]; ok && prof != nil {
			return prof
		}
	}
	return nil
}

func (w *SimWorld) lookupNpcLastWordLocked(a *Actor) string {
	if w == nil || w.gd == nil || a == nil || !a.IsBot {
		return ""
	}
	if prof := w.lookupNpcChatLocked(a); prof != nil && prof.Death != "" {
		return prof.Death
	}
	for _, k := range npcKeyCandidates(a.NpcType, a.Name) {
		if lw := strings.TrimSpace(w.gd.Dialogues.NpcLastWords.ByName[k]); lw != "" {
			return lw
		}
	}
	if lw := strings.TrimSpace(w.gd.Dialogues.NpcLastWords.ByType[strconv.Itoa(a.NpcType)]); lw != "" {
		return lw
	}
	return ""
}

func (w *SimWorld) lookupNpcKillMsgLocked(a *Actor) string {
	if w == nil || w.gd == nil || a == nil || !a.IsBot {
		return ""
	}
	if prof := w.lookupNpcChatLocked(a); prof != nil && prof.Kill != "" {
		return prof.Kill
	}
	if km := strings.TrimSpace(w.gd.Dialogues.NpcKillMsgs.ByType[strconv.Itoa(a.NpcType)]); km != "" {
		return km
	}
	return ""
}

func (w *SimWorld) isMajorNpcForGlobalLastWord(a *Actor) bool {
	if a == nil {
		return false
	}
	if !a.IsBot {
		return true
	}
	switch a.Tier {
	case "boss", "elite", "artisan", "hologram":
		return true
	}
	return w.lookupNpcChatLocked(a) != nil
}

func (w *SimWorld) pushViewerSpeechLocked(viewer *Actor, ev protocol.SpeechEvent) {
	if viewer == nil || viewer.IsBot || viewer.Player == nil || viewer.Player.Disconnected {
		return
	}
	ps := viewer.Player.PendingSpeeches
	ps = append(ps, ev)
	if len(ps) > maxPendingSpeeches {
		ps = ps[len(ps)-maxPendingSpeeches:]
	}
	viewer.Player.PendingSpeeches = ps
}

func (w *SimWorld) viewerWithinLocalSpeechRangeLocked(viewer, speaker *Actor) bool {
	if viewer == nil || speaker == nil || viewer.MapID != speaker.MapID {
		return false
	}
	z := w.zones[speaker.MapID]
	if z == nil {
		return false
	}
	if speaker.Alive {
		return w.canSeeActor(viewer, speaker)
	}
	stance := w.gd.CombatMath.Stances[stanceOrder[viewer.StanceIdx]]
	maxR := stance.EnemyVisionM*WeatherVisionMult(w.Match.WeatherID) + w.actorVisionBonusM(viewer)
	if viewer.ClubID == 4 && w.isClubWeaponMatched(viewer) {
		maxR += 7.5
	}
	if TorusDistSq(viewer.X, viewer.Y, speaker.X, speaker.Y, MapSize) > maxR*maxR {
		return false
	}
	return !segmentBlockedByVisionWall(z, viewer.X, viewer.Y, speaker.X, speaker.Y)
}

func (w *SimWorld) emitCombatSpeechLocked(speaker, partner *Actor, kind, text, color string, durationS float64, global bool) {
	text = strings.TrimSpace(text)
	if w == nil || speaker == nil || text == "" {
		return
	}
	if durationS <= 0 {
		durationS = 3.2
	}
	if color == "" {
		if speaker.IsBot {
			color = "yellow"
		} else {
			color = "evergreen"
		}
	}
	mapName := ""
	if z := w.zones[speaker.MapID]; z != nil {
		mapName = z.Meta.Name
	}
	ev := protocol.SpeechEvent{
		ID:        w.allocID(),
		ActorID:   speaker.ID,
		Speaker:   speaker.Name,
		Avatar:    speaker.Avatar,
		Kind:      kind,
		Color:     color,
		Text:      text,
		MapID:     speaker.MapID,
		MapName:   mapName,
		X:         speaker.X,
		Y:         speaker.Y,
		DurationS: durationS,
		Global:    global,
	}

	logCh := "dialogue"
	logLine := fmt.Sprintf("【%s】「%s」", speaker.Name, text)
	switch kind {
	case "lastword":
		logCh = "lastword"
		logLine = fmt.Sprintf("【临终遗言】%s：「%s」", speaker.Name, text)
	case "kill":
		logCh = "dialogue"
		if partner != nil {
			logLine = fmt.Sprintf("%s 对 %s 说道：「%s」", speaker.Name, partner.Name, text)
		}
	case "critical":
		logLine = fmt.Sprintf("【%s · 奥义】「%s」", speaker.Name, text)
	}

	delivered := make(map[uint64]bool)
	if partner != nil && !partner.IsBot {
		delivered[partner.ID] = true
		localEv := ev
		localEv.Global = false
		w.pushViewerSpeechLocked(partner, localEv)
		w.pushLog(partner.ID, logCh, logLine)
	}
	if !speaker.IsBot && !delivered[speaker.ID] {
		delivered[speaker.ID] = true
		localEv := ev
		localEv.Global = false
		w.pushViewerSpeechLocked(speaker, localEv)
		w.pushLog(speaker.ID, logCh, logLine)
	}

	for _, viewer := range w.actors {
		if viewer.IsBot || viewer.Player == nil || viewer.Player.Disconnected || delivered[viewer.ID] {
			continue
		}
		if w.viewerWithinLocalSpeechRangeLocked(viewer, speaker) {
			delivered[viewer.ID] = true
			localEv := ev
			localEv.Global = false
			w.pushViewerSpeechLocked(viewer, localEv)
			w.pushLog(viewer.ID, logCh, logLine)
			continue
		}
		if global {
			delivered[viewer.ID] = true
			w.pushViewerSpeechLocked(viewer, ev)
		}
	}

	// Global NPC/player death lastword speech bubbles are kept in-arena; the chat_lastword stream and
	// inline lastword suffix on death news already record the quote without emitting a duplicate broadcast line.
}

func (w *SimWorld) pickLine(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	if len(lines) == 1 {
		return lines[0]
	}
	return lines[w.rng.Intn(len(lines))]
}

func (w *SimWorld) triggerNpcAttackSpeechLocked(att, target *Actor, isCrit bool) {
	if att == nil || !att.IsBot || !att.Alive {
		return
	}
	prof := w.lookupNpcChatLocked(att)
	if prof == nil {
		return
	}
	now := w.SimTimeSec + 1.0
	if !att.DialogueMet && prof.Meet != "" {
		att.DialogueMet = true
		att.LastSpeechSec = now
		w.emitCombatSpeechLocked(att, target, "meet", prof.Meet, prof.Color, 3.6, false)
		return
	}
	if isCrit && prof.Critical != "" && (att.LastCritSpeechSec == 0 || now-att.LastCritSpeechSec >= npcCritSpeechCooldownSec) {
		att.LastCritSpeechSec = now
		att.LastSpeechSec = now
		w.emitCombatSpeechLocked(att, target, "critical", prof.Critical, prof.Color, 3.5, false)
		return
	}
	if att.LastSpeechSec > 0 && now-att.LastSpeechSec < npcSpeechCooldownSec {
		return
	}
	if w.rng.Float64() > 0.35 {
		return
	}
	var pool []string
	if att.HP > att.MaxHP/2 {
		pool = prof.AttackFine
	} else {
		pool = prof.AttackHurt
	}
	if line := w.pickLine(pool); line != "" {
		att.LastSpeechSec = now
		w.emitCombatSpeechLocked(att, target, "combat", line, prof.Color, 3.0, false)
	}
}

func (w *SimWorld) triggerNpcDefendSpeechLocked(att, target *Actor) {
	if target == nil || !target.IsBot || !target.Alive {
		return
	}
	prof := w.lookupNpcChatLocked(target)
	if prof == nil {
		return
	}
	now := w.SimTimeSec + 1.0
	if !target.DialogueMet && prof.Meet != "" {
		target.DialogueMet = true
		target.LastSpeechSec = now
		w.emitCombatSpeechLocked(target, att, "meet", prof.Meet, prof.Color, 3.6, false)
		return
	}
	if !target.DialogueHalfHP && target.MaxHP > 0 && target.HP <= target.MaxHP/2 {
		target.DialogueHalfHP = true
		if line := w.pickLine(prof.DefendHurt); line != "" {
			target.LastSpeechSec = now
			w.emitCombatSpeechLocked(target, att, "combat", line, prof.Color, 3.3, false)
			return
		}
	}
	if target.LastSpeechSec > 0 && now-target.LastSpeechSec < npcSpeechCooldownSec {
		return
	}
	if w.rng.Float64() > 0.35 {
		return
	}
	var pool []string
	if target.HP > target.MaxHP/2 {
		pool = prof.DefendFine
	} else {
		pool = prof.DefendHurt
	}
	if line := w.pickLine(pool); line != "" {
		target.LastSpeechSec = now
		w.emitCombatSpeechLocked(target, att, "combat", line, prof.Color, 3.0, false)
	}
}

func (w *SimWorld) triggerNpcOutOfRangeSpeechLocked(b, target *Actor) {
	if b == nil || !b.IsBot || !b.Alive {
		return
	}
	now := w.SimTimeSec + 1.0
	if b.LastRangeSpeechSec > 0 && now-b.LastRangeSpeechSec < npcRangeSpeechCooldown {
		return
	}
	if b.LastSpeechSec > 0 && now-b.LastSpeechSec < npcSpeechCooldownSec {
		return
	}
	prof := w.lookupNpcChatLocked(b)
	if prof == nil {
		return
	}
	line := prof.OutOfRange
	if line == "" {
		line = prof.Escape
	}
	if line == "" || w.rng.Float64() > 0.25 {
		return
	}
	b.LastRangeSpeechSec = now
	b.LastSpeechSec = now
	w.emitCombatSpeechLocked(b, target, "combat", line, prof.Color, 2.8, false)
}

func (w *SimWorld) triggerKillAndLastWordSpeechLocked(att, target *Actor) {
	if target != nil {
		lw := ""
		lwColor := "yellow"
		if !target.IsBot {
			if target.Player != nil {
				lw = strings.TrimSpace(target.Player.LastWord)
			}
			lwColor = "evergreen"
		} else {
			if prof := w.lookupNpcChatLocked(target); prof != nil && prof.Color != "" {
				lwColor = prof.Color
			}
			lw = w.lookupNpcLastWordLocked(target)
		}
		if lw != "" {
			globalLW := w.isMajorNpcForGlobalLastWord(target)
			w.emitCombatSpeechLocked(target, att, "lastword", lw, lwColor, 4.4, globalLW)
		}
		w.broadcastLastWordToChatLocked(target, lw)
	}

	if att != nil && att.ID != 0 {
		km := ""
		kmColor := "crimson"
		if !att.IsBot {
			if att.Player != nil {
				km = strings.TrimSpace(att.Player.KillMsg)
			}
			kmColor = "evergreen"
		} else {
			if prof := w.lookupNpcChatLocked(att); prof != nil && prof.Color != "" {
				kmColor = prof.Color
			}
			km = w.lookupNpcKillMsgLocked(att)
		}
		if km != "" {
			// Guard against identical self-kill repetition.
			if target == nil || att.ID != target.ID {
				dur := math.Min(4.2, 3.0+float64(len([]rune(km)))*0.04)
				w.emitCombatSpeechLocked(att, target, "kill", km, kmColor, dur, false)
			}
		}
	}
}

func (w *SimWorld) broadcastChatEventLocked(channel, sender, teamID, text string) {
	if w == nil || text == "" {
		return
	}
	if channel != "chat_team" {
		w.recordNewsLocked("", channel, sender, 0, "", text)
	}
	ev := protocol.LogEventPayload{
		Channel: channel,
		Sender:  sender,
		TeamID:  teamID,
		Text:    text,
	}
	for _, a := range w.actors {
		if !a.IsBot && a.Player != nil && !a.Player.Disconnected {
			w.logs[a.ID] = append(w.logs[a.ID], ev)
		}
	}
}

func (w *SimWorld) broadcastLastWordToChatLocked(target *Actor, lw string) {
	if w == nil || target == nil {
		return
	}
	lw = strings.TrimSpace(lw)
	if target.IsBot && lw == "" {
		return
	}
	mapName := "未知区域"
	if z := w.zones[target.MapID]; z != nil && z.Meta.Name != "" {
		mapName = z.Meta.Name
	}
	if !target.IsBot && lw == "" {
		w.broadcastChatEventLocked("chat_lastword", target.Name, "", fmt.Sprintf("【%s】%s 什么都没说就死去了", mapName, target.Name))
		return
	}
	w.broadcastChatEventLocked("chat_lastword", target.Name, "", fmt.Sprintf("【%s】%s：%s", mapName, target.Name, lw))
}

type legacyStoryChatEntry struct {
	cond  string
	who   string
	lines string
}

var legacyStoryChatTable = map[string][]legacyStoryChatEntry{
	"hack": {
		{"r0", "红暮", "哼，真有两下子……等下次禁区自动恢复好了。"},
		{"r0", "红暮", "大胆狂徒，再敢这样做小心我直接改你的RP值。"},
		{"r0", "红暮", "满是雪花的屏幕还真让人心烦。"},
		{"r0", "红暮", "禁区失效了。如果是冲我而来，那么我奉陪。"},
		{"b0", "蓝凝", "禁区被解除了？……"},
		{"b0", "蓝凝", "似乎可以从显示屏上看出弹幕来……"},
		{"b0", "蓝凝", "咦？不是吧！我不过洒了点水在控制台上而已……"},
	},
	"rdown": {
		{"b0", "蓝凝", "刚才那声音是……难道？"},
		{"b0", "蓝凝", "...Engage, Rage mode-魔法特工 苍蓝☆乱舞！"},
	},
	"bdown": {
		{"r0", "红暮", "你们对我妹妹做了什么！？"},
		{"r0", "红暮", "凝酱……是嘛，看来有碍事的家伙出现了。"},
	},
	"areaadd20": {
		{"r0", "红暮", "听啊，那丧钟为谁而鸣？"},
		{"r0", "红暮", "现在增加禁区。"},
		{"r0", "红暮", "各位好，这里是红杀频道，我们先来看看本期的禁区死亡名单——"},
		{"r0b0", "红暮", "就这几个人么……凝酱，你怎么看？"},
		{"b0", "蓝凝", "禁区时间到！"},
		{"b0", "蓝凝", "好像只要揿按钮就可以了。"},
		{"b0", "蓝凝", "GENOCIDE IS COMING."},
	},
	"areaadd40": {
		{"r0", "红暮", "现在死掉就没法投币了哦！"},
		{"r0", "红暮", "正在奋战的各位辛苦了，下面给你们派发便当。"},
		{"r0", "红暮", "各位好，现在战斗已经进入高潮，我们来看看这次的禁区死亡名单——"},
		{"r0b1", "红暮", "就用你们的血为凝酱报仇雪恨！"},
		{"b0", "蓝凝", "DEVILRY IS COMING."},
		{"b0", "蓝凝", "按键无效啊，那么看我的720度回旋斜踢电器维修法！咣——"},
		{"r1b0", "蓝凝", "不会让那家伙失望的……"},
	},
}

func (w *SimWorld) bossDownStateFlagsLocked() (rDown, bDown bool) {
	hasR, aliveR := false, false
	hasB, aliveB := false, false
	for _, a := range w.actors {
		if !a.IsBot {
			continue
		}
		if strings.Contains(a.Name, "红暮") {
			hasR = true
			if a.Alive {
				aliveR = true
			}
		} else if strings.Contains(a.Name, "蓝凝") {
			hasB = true
			if a.Alive {
				aliveB = true
			}
		}
	}
	rFlag, _ := w.Match.Vars["rdown"].(bool)
	bFlag, _ := w.Match.Vars["bdown"].(bool)
	return w.Match.RedDefeated || rFlag || (hasR && !aliveR), bFlag || (hasB && !aliveB)
}

func (w *SimWorld) storyPutChatLocked(eventType string) {
	pool, ok := legacyStoryChatTable[eventType]
	if !ok || len(pool) == 0 {
		return
	}
	rDown, bDown := w.bossDownStateFlagsLocked()
	var matched []legacyStoryChatEntry
	for _, item := range pool {
		okCond := true
		for i := 0; i+1 < len(item.cond); i += 2 {
			want := item.cond[i+1] == '1'
			switch item.cond[i] {
			case 'r':
				if rDown != want {
					okCond = false
				}
			case 'b':
				if bDown != want {
					okCond = false
				}
			}
		}
		if okCond {
			matched = append(matched, item)
		}
	}
	if len(matched) == 0 {
		return
	}
	picked := matched[w.rng.Intn(len(matched))]
	w.broadcastChatEventLocked("chat_story", picked.who, "", picked.lines)
}
