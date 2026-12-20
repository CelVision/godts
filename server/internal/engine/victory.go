package engine

import (
	"fmt"
	"sort"
	"strings"

	"dts2d/internal/config"
)

// MatchEndRequest describes a canonical match conclusion trigger.
type MatchEndRequest struct {
	EndingType    string
	WinMode       int
	Reason        string
	TriggerActor  *Actor
	WinnerIDs     []uint64
	WinnerUserIDs []int64
	WinnerNames   []string
	ItemFlags     []string
	Broadcast     bool
}

// AdminAbortMatch terminates an active match cleanly via GM intervention (end6_gm_abort).
func (w *SimWorld) AdminAbortMatch(reason string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	cleanReason := strings.TrimSpace(reason)
	if cleanReason == "" {
		cleanReason = "管理员已中止本局游戏（end6），未记录优胜者。"
	}
	w.tryConcludeMatchLocked(MatchEndRequest{
		EndingType: "end6_gm_abort",
		WinMode:    6,
		Reason:     cleanReason,
		Broadcast:  true,
	})
}

func (w *SimWorld) collectTeamWinnersLocked(trigger *Actor) ([]uint64, []int64, []string) {
	if trigger == nil || trigger.IsBot {
		return nil, nil, nil
	}
	var winners []*Actor
	winners = append(winners, trigger)
	if trigger.TeamID != "" {
		for _, other := range w.actors {
			if other == nil || other.ID == trigger.ID || other.IsBot || !other.Alive {
				continue
			}
			if other.Player != nil && other.Player.Eliminated {
				continue
			}
			if other.TeamID == trigger.TeamID {
				winners = append(winners, other)
			}
		}
		sort.Slice(winners, func(i, j int) bool { return winners[i].ID < winners[j].ID })
	}

	actorIDs := make([]uint64, 0, len(winners))
	userIDs := make([]int64, 0, len(winners))
	names := make([]string, 0, len(winners))
	seenUID := make(map[int64]bool)
	for _, wa := range winners {
		actorIDs = append(actorIDs, wa.ID)
		names = append(names, wa.Name)
		if wa.Player != nil && wa.Player.UserID > 0 && !seenUID[wa.Player.UserID] {
			seenUID[wa.Player.UserID] = true
			userIDs = append(userIDs, wa.Player.UserID)
		}
	}
	return actorIDs, userIDs, names
}

// IsEndedFast performs a lock-free check for whether the match has concluded.
func (w *SimWorld) IsEndedFast() bool {
	return w != nil && w.endedFast.Load()
}

// tryConcludeMatchLocked atomically locks match conclusion so multiple simultaneous deaths
// in the same tick or chained handlers can never conclude or broadcast a match twice.
func (w *SimWorld) tryConcludeMatchLocked(req MatchEndRequest) bool {
	if w.Match.IsEnded() {
		return false
	}

	w.recountPlayersLocked()
	w.Match.Phase = MatchPhaseEnded
	w.endedFast.Store(true)
	w.Match.RestrictSec = 0
	w.Match.EndingType = req.EndingType
	w.Match.WinMode = req.WinMode
	w.Match.EndingReason = req.Reason

	winnerActorSet := make(map[uint64]bool, len(req.WinnerIDs))
	for _, aid := range req.WinnerIDs {
		winnerActorSet[aid] = true
	}
	winnerUserSet := make(map[int64]bool, len(req.WinnerUserIDs))
	for _, uid := range req.WinnerUserIDs {
		if uid > 0 {
			winnerUserSet[uid] = true
		}
	}
	w.Match.WinnerIDs = append([]uint64(nil), req.WinnerIDs...)
	w.Match.WinnerUserIDs = append([]int64(nil), req.WinnerUserIDs...)
	w.Match.WinnerNames = append([]string(nil), req.WinnerNames...)
	w.Match.WinnerName = strings.Join(req.WinnerNames, "、")

	if req.Broadcast {
		title := EndingTitle(req.EndingType)
		msg := fmt.Sprintf("【终局 · %s】%s", title, req.Reason)
		if w.Match.WinnerName != "" {
			msg += fmt.Sprintf(" 优胜者：%s。", w.Match.WinnerName)
		}
		w.broadcastTypedNewsLocked(fmt.Sprintf("end%d", req.WinMode), "ending", msg, "")
		w.broadcastChatEventLocked("chat_system", "", "", msg)
	}

	var participants []MatchEndParticipant
	for _, a := range w.actors {
		if a == nil || a.IsBot {
			continue
		}
		p := MatchEndParticipant{
			ActorID: a.ID,
			Name:    a.Name,
			TeamID:  a.TeamID,
			Alive:   a.Alive,
		}
		if a.Player != nil {
			p.UserID = a.Player.UserID
			p.UsedCraft = a.Player.UsedCraft
			p.UsedTeam = a.Player.UsedTeam
			p.KilledMinionOrSeed = a.Player.KilledMinionOrSeed
		}
		if winnerActorSet[a.ID] || (p.UserID > 0 && winnerUserSet[p.UserID]) {
			p.IsWinner = true
		}
		participants = append(participants, p)
	}
	sort.Slice(participants, func(i, j int) bool { return participants[i].ActorID < participants[j].ActorID })

	var trigUID int64
	var trigActorID uint64
	var trigName, trigTeam string
	var trigElapsedStart, trigElapsedJoin float64
	if req.TriggerActor != nil {
		trigActorID = req.TriggerActor.ID
		trigName = req.TriggerActor.Name
		trigTeam = req.TriggerActor.TeamID
		if req.TriggerActor.Player != nil {
			trigUID = req.TriggerActor.Player.UserID
			trigElapsedJoin = maxFloat(0, w.SimTimeSec-req.TriggerActor.Player.JoinSimSec)
		}
	}
	trigElapsedStart = maxFloat(0, w.SimTimeSec-w.Match.StartedAtSimSec)

	w.emitGameEventLocked(GameEvent{
		Type:             GameEventMatchEnd,
		UserID:           trigUID,
		ActorID:          trigActorID,
		Name:             trigName,
		TeamID:           trigTeam,
		EndingType:       req.EndingType,
		WinMode:          req.WinMode,
		EndingReason:     req.Reason,
		ItemFlags:        append([]string(nil), req.ItemFlags...),
		ElapsedFromStart: trigElapsedStart,
		ElapsedFromJoin:  trigElapsedJoin,
		Participants:     participants,
	})
	return true
}

func (w *SimWorld) canCheckSurvivalEndingLocked() bool {
	return CanCheckSurvivalEnding(w.Mode, w.Match.IsEnded(), w.Match.Phase, w.Match.RestrictStage, w.Match.PeakPlayers)
}

// checkSurvivalEndingLocked evaluates end1 / end2 / end4 after a player dies, forfeits, or stage/duel advances.
func (w *SimWorld) checkSurvivalEndingLocked() bool {
	if !w.canCheckSurvivalEndingLocked() {
		return false
	}

	cands := make([]SurvivalCandidate, 0, len(w.actors))
	for _, a := range w.actors {
		if a == nil || a.IsBot {
			continue
		}
		var uid int64
		elim := false
		if a.Player != nil {
			uid = a.Player.UserID
			elim = a.Player.Eliminated
		}
		cands = append(cands, SurvivalCandidate{
			ActorID:    a.ID,
			UserID:     uid,
			Name:       a.Name,
			TeamID:     a.TeamID,
			Alive:      a.Alive,
			Eliminated: elim,
		})
	}
	dec := JudgeSurvivalEnding(SurvivalJudgeInput{
		Mode:                w.Mode,
		Ended:               w.Match.IsEnded(),
		Phase:               w.Match.Phase,
		RestrictStage:       w.Match.RestrictStage,
		PeakPlayers:         w.Match.PeakPlayers,
		ValidPlayers:        w.Match.ValidPlayers,
		DisbandTeamsOnCombo: w.Match.Rules.DisbandTeamsOnCombo,
		Candidates:          cands,
	})
	if !dec.ShouldEnd {
		return false
	}
	var trigger *Actor
	var winnerIDs []uint64
	var winnerNames []string
	if len(dec.WinnerIDs) > 1 {
		winnerIDs = dec.WinnerIDs
		for _, wid := range winnerIDs {
			if wa := w.actors[wid]; wa != nil {
				winnerNames = append(winnerNames, wa.Name)
			}
		}
		if dec.WinnerID > 0 {
			trigger = w.actors[dec.WinnerID]
		}
	} else if dec.WinnerID > 0 {
		trigger = w.actors[dec.WinnerID]
		winnerIDs = []uint64{dec.WinnerID}
		winnerNames = []string{dec.WinnerName}
	}
	return w.tryConcludeMatchLocked(MatchEndRequest{
		EndingType:    dec.EndingType,
		WinMode:       dec.WinMode,
		Reason:        dec.Reason,
		TriggerActor:  trigger,
		WinnerIDs:     winnerIDs,
		WinnerUserIDs: dec.WinnerUIDs,
		WinnerNames:   winnerNames,
		Broadcast:     true,
	})
}

func (w *SimWorld) useEndingKeyLocked(a *Actor, hotbarSlot int, key *config.ItemSpec) {
	if a == nil || a.IsBot || w.Match.IsEnded() {
		return
	}
	keyName := key.Name
	flagsCopy := append([]string(nil), key.Flags...)
	consumeOneItemStack(w, a, hotbarSlot, key)
	actorIDs, userIDs, names := w.collectTeamWinnersLocked(a)
	reason := fmt.Sprintf("「%s」启动了「%s」，成功解除虚拟幻境锁定！", a.Name, keyName)
	if len(names) > 1 {
		reason = fmt.Sprintf("「%s」启动了「%s」，与队友（%s）共同解除幻境锁定！", a.Name, keyName, strings.Join(names, "、"))
	}
	w.tryConcludeMatchLocked(MatchEndRequest{
		EndingType:    "end3_key_unlock",
		WinMode:       3,
		Reason:        reason,
		TriggerActor:  a,
		WinnerIDs:     actorIDs,
		WinnerUserIDs: userIDs,
		WinnerNames:   names,
		ItemFlags:     flagsCopy,
		Broadcast:     true,
	})
}

func (w *SimWorld) useStrangeButtonLocked(a *Actor, hotbarSlot int, btn *config.ItemSpec) {
	if a == nil || a.IsBot || w.Match.IsEnded() {
		return
	}
	btnName := btn.Name
	consumeOneItemStack(w, a, hotbarSlot, btn)
	dice := w.rng.Intn(10) + 1 // 1..10: 1..4 fizzle, 5..7 nuke end5, 8..10 self-destruct

	switch {
	case dice <= 4:
		w.pushLog(a.ID, "system", fmt.Sprintf("你按下了「%s」，但似乎什么都没有发生……（按钮已消耗）", btnName))
	case dice <= 7:
		for _, other := range w.actors {
			if other == nil || other.IsBot || !other.Alive {
				continue
			}
			other.HP = 0
			other.Alive = false
			if other.Player != nil {
				other.Player.Eliminated = true
			}
		}
		var uids []int64
		if a.Player != nil && a.Player.UserID > 0 {
			uids = []int64{a.Player.UserID}
		}
		w.tryConcludeMatchLocked(MatchEndRequest{
			EndingType:    "end5_nuke_detonate",
			WinMode:       5,
			Reason:        fmt.Sprintf("「%s」按下了「%s」，引爆了覆盖全场的电子病毒核弹，全员瞬间湮灭！", a.Name, btnName),
			TriggerActor:  a,
			WinnerIDs:     []uint64{a.ID},
			WinnerUserIDs: uids,
			WinnerNames:   []string{a.Name},
			Broadcast:     true,
		})
	default:
		w.pushLog(a.ID, "combat", fmt.Sprintf("糟糕！「%s」发生过载爆炸，你被当场炸成碎片！", btnName))
		a.HP = 0
		if w.Mode == "demo" {
			a.HP = a.MaxHP
			a.SP = a.MaxSP
			a.Injuries = ""
			a.Ailments = ""
			a.X, a.Y = MapCenter, MapCenter
			a.Alive = true
			w.pushLog(a.ID, "combat", "（「奇怪的按钮」爆炸自毁，已在沙盒广场复活重置）")
			return
		}
		a.Alive = false
		if a.Player != nil {
			a.Player.Eliminated = true
		}
		w.spawnCorpseLocked(a)
		lw, lwSuffix := w.actorLastWordLocked(a)
		w.freezeDeathRecordLocked(a, 30, "", btnName, lw)
		w.broadcastTypedNewsLocked("death30", "kill", fmt.Sprintf("【战况快报】「%s」按下了「%s」结果当场炸得粉身碎骨！%s", a.Name, btnName, lwSuffix), lw)
		w.triggerKillAndLastWordSpeechLocked(nil, a)
		w.recountPlayersLocked()
		w.checkSurvivalEndingLocked()
	}
}

func (w *SimWorld) activateDuelModeLocked(a *Actor, hotbarSlot int, card *config.ItemSpec) {
	if a == nil || a.IsBot || w.Match.IsEnded() {
		return
	}
	if w.Match.Phase == MatchPhaseDuel || w.Match.DuelStarted {
		w.pushLog(a.ID, "system", "当前战场已经处于「死斗模式」中。")
		return
	}
	minDuelStage := 1
	if w.Mode == "standard" && w.Match.Rules.StopEntryStage > minDuelStage {
		minDuelStage = w.Match.Rules.StopEntryStage
	}
	if w.Mode != "demo" && w.Match.RestrictStage < minDuelStage && w.Match.Phase != MatchPhaseStopEntry && w.Match.Phase != MatchPhaseCombo {
		w.pushLog(a.ID, "system", fmt.Sprintf("至少进入第 %d 禁区后，才能使用「杏仁豆腐的ID卡」开启死斗模式！", minDuelStage))
		return
	}
	cardName := card.Name
	consumeOneItemStack(w, a, hotbarSlot, card)

	w.Match.Phase = MatchPhaseDuel
	w.Match.DuelStarted = true
	w.Match.RestrictSec = JudgeDuelRestrictInterval(w.Mode, w.Match.RestrictSec)

	removedNPCs := 0
	for id, act := range w.actors {
		if act != nil && act.IsBot {
			delete(w.actors, id)
			removedNPCs++
		}
	}
	if removedNPCs > 0 {
		w.zoneIndexDirty = true
	}

	var uid int64
	if a.Player != nil {
		uid = a.Player.UserID
	}
	w.pushLog(a.ID, "combat", fmt.Sprintf("使用「%s」，成功开启【死斗模式】（%d 名战场 NPC 已撤离）！", cardName, removedNPCs))
	msg := fmt.Sprintf("【死斗模式开启】「%s」使用了「%s」！所有 NPC 已撤离战场，禁止继续补充杂兵，幸存者决战开始！", a.Name, cardName)
	w.broadcastTypedNewsLocked("duel", "area", msg, "")
	w.broadcastChatEventLocked("chat_system", "", "", msg)

	w.emitGameEventLocked(GameEvent{
		Type:             GameEventDuelStart,
		UserID:           uid,
		ActorID:          a.ID,
		Name:             a.Name,
		TeamID:           a.TeamID,
		ItemName:         cardName,
		ElapsedFromStart: maxFloat(0, w.SimTimeSec-w.Match.StartedAtSimSec),
	})

	w.checkSurvivalEndingLocked()
}
