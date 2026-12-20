package engine

import (
	"fmt"
	"strings"

	"dts2d/internal/config"
)

func (w *SimWorld) applyKillRPLocked(killer, victim *Actor) {
	if killer == nil || killer.IsBot || victim == nil || killer.ID == victim.ID {
		return
	}
	killer.RP = ApplyRPDelta(killer.RP, JudgeKillRPDelta(victim.IsBot, victim.RP))
}

func (w *SimWorld) buildDeathNoteCandidatesLocked(selfID uint64) []DeathNoteCandidate {
	out := make([]DeathNoteCandidate, 0, 16)
	for _, other := range w.actors {
		if other == nil || other.IsBot || other.ID == selfID {
			continue
		}
		var uid int64
		gender := "f"
		elim := false
		if other.Player != nil {
			uid = other.Player.UserID
			if other.Player.Gender == "m" || other.Player.Gender == "f" {
				gender = other.Player.Gender
			}
			elim = other.Player.Eliminated
		}
		out = append(out, DeathNoteCandidate{
			ActorID:    other.ID,
			UserID:     uid,
			Name:       other.Name,
			Gender:     gender,
			Avatar:     other.Avatar,
			TeamID:     other.TeamID,
			Alive:      other.Alive,
			Eliminated: elim,
		})
	}
	return out
}

// UseDeathNote activates ■DeathNote■ or 四面亲手制作的■DeathNote■ from the player's bag.
func (w *SimWorld) UseDeathNote(id uint64, hotbarSlot int, targetName, gender, avatar, deathCause string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.Match.IsEnded() {
		return
	}
	a, ok := w.actors[id]
	if !ok || !a.Alive || a.IsBot {
		return
	}
	itemPtr, okSlot := w.bagSlotPtrLocked(a, hotbarSlot)
	if !okSlot || itemPtr == nil {
		return
	}
	_ = itemPtr.Compile()
	if itemPtr.BehaviorID != config.BehaviorUtilDeathNote {
		return
	}

	res := JudgeDeathNote(DeathNoteJudgeInput{
		NoteOriginName: itemPtr.EffectiveOriginName(),
		ActorID:        a.ID,
		ActorName:      a.Name,
		ActorTeamID:    a.TeamID,
		TargetName:     targetName,
		TargetGender:   gender,
		TargetAvatar:   avatar,
		DeathCause:     deathCause,
		Candidates:     w.buildDeathNoteCandidatesLocked(a.ID),
	})

	if res.Outcome == "rejected" {
		w.pushLog(a.ID, "system", res.RejectMessage)
		return
	}

	noteName := itemPtr.Name
	if res.ConsumeNote {
		consumeOneItemStack(w, a, hotbarSlot, itemPtr)
	}

	switch res.Outcome {
	case "backfire":
		w.pushLog(a.ID, "combat", fmt.Sprintf("你将「%s」的名字写在了 %s 上……但就在这时，你突然感觉一阵晕眩并失去了意识！", strings.TrimSpace(targetName), noteName))
		w.pushLog(a.ID, "system", "「这张■DeathNote■似乎制作不合格呢，还真是对不起呢……」")
		a.HP = 0
		if w.Mode == "demo" {
			a.HP = a.MaxHP
			a.SP = a.MaxSP
			a.Injuries = ""
			a.Ailments = ""
			a.X, a.Y = MapCenter, MapCenter
			a.Alive = true
			w.pushLog(a.ID, "combat", "（假死亡笔记反杀触发，沙盒模式下已在广场复活重置）")
			return
		}
		a.Alive = false
		if a.Player != nil {
			a.Player.Eliminated = true
		}
		w.spawnCorpseLocked(a)
		lw, lwSuffix := w.actorLastWordLocked(a)
		w.freezeDeathRecordLocked(a, 30, "", noteName, lw)
		w.broadcastTypedNewsLocked("death30", "kill", fmt.Sprintf("【战况快报】「%s」%s，当场倒地身亡！%s", a.Name, res.DeathCause, lwSuffix), lw)
		w.triggerKillAndLastWordSpeechLocked(nil, a)
		w.recountPlayersLocked()
		w.checkSurvivalEndingLocked()

	case "kill":
		target := w.actors[res.TargetActorID]
		if target == nil || !target.Alive {
			w.pushLog(a.ID, "system", fmt.Sprintf("你使用了 %s，但是什么都没有发生。哪里出错了？笔记化作了灰烬。", noteName))
			return
		}
		w.pushLog(a.ID, "combat", fmt.Sprintf("你将「%s」的名字写在了 %s 上（死因：%s）。", target.Name, noteName, res.DeathCause))
		target.HP = 0
		if w.Mode == "demo" {
			target.HP = target.MaxHP
			target.SP = target.MaxSP
			target.Injuries = ""
			target.Ailments = ""
			target.X, target.Y = MapCenter, MapCenter
			target.Alive = true
			w.pushLog(target.ID, "combat", fmt.Sprintf("你被「%s」写入了 ■DeathNote■（死因：%s），沙盒模式下已在广场复活！", a.Name, res.DeathCause))
			w.pushLog(a.ID, "combat", fmt.Sprintf("「%s」已被 ■DeathNote■ 清除！", target.Name))
			return
		}

		target.Alive = false
		if target.Player != nil {
			target.Player.Eliminated = true
		}
		a.Kills++
		w.recordPlayerPvPKillLocked(a)
		w.applyKillRPLocked(a, target)
		w.spawnCorpseLocked(target)
		lw, lwSuffix := w.actorLastWordLocked(target)
		w.freezeDeathRecordLocked(target, 28, "", a.Name, lw)
		msg := fmt.Sprintf("【死亡笔记】「%s」被「%s」写入 ■DeathNote■，因「%s」突然身亡！", target.Name, a.Name, res.DeathCause)
		if a.Player != nil && a.Player.KillMsg != "" {
			msg += fmt.Sprintf(" —— %s：「%s」", a.Name, a.Player.KillMsg)
		}
		w.broadcastTypedNewsLocked("death28", "kill", msg+lwSuffix, lw)
		w.pushLog(target.ID, "combat", fmt.Sprintf("你的名字被写入了 ■DeathNote■（死因：%s），你失去了生命……", res.DeathCause))
		w.pushLog(a.ID, "combat", fmt.Sprintf("「%s」已被 ■DeathNote■ 抹杀！", target.Name))

		var tgtUID int64
		var tgtPK, tgtPC, tgtW, tgtPoem bool
		var tgtJoin float64
		if target.Player != nil {
			tgtUID = target.Player.UserID
			tgtPK = target.Player.HasPlayerKill
			tgtPC = target.Player.UsedMobilePC
			tgtW = target.Player.ChangedWeather
			tgtPoem = target.Player.UsedPoemOfRuin
			tgtJoin = target.Player.JoinSimSec
		}
		if a.Player != nil {
			a.Player.HasPlayerKill = true
			w.emitGameEventLocked(GameEvent{
				Type:                 GameEventPlayerKill,
				UserID:               a.Player.UserID,
				ActorID:              a.ID,
				Name:                 a.Name,
				TeamID:               a.TeamID,
				TargetUserID:         tgtUID,
				TargetName:           target.Name,
				TargetHasPlayerKill:  tgtPK,
				TargetUsedMobilePC:   tgtPC,
				TargetChangedWeather: tgtW,
				TargetUsedPoemOfRuin: tgtPoem,
				KillerJoinSimSec:     a.Player.JoinSimSec,
				TargetJoinSimSec:     tgtJoin,
				InDuelPhase:          w.Match.Phase == MatchPhaseDuel,
				KillCause:            "deathnote",
			})
		}
		w.triggerKillAndLastWordSpeechLocked(a, target)
		w.recountPlayersLocked()
		w.checkSurvivalEndingLocked()

	default:
		w.pushLog(a.ID, "system", fmt.Sprintf("你使用了 %s，但是什么都没有发生。哪里出错了？%s 突然燃烧起来，转瞬间化成了灰烬。", noteName, noteName))
	}
}

func (w *SimWorld) useChaosLocked(a *Actor, _ int, _ *config.ItemSpec) {
	if a == nil || a.IsBot || w.Match.IsEnded() {
		return
	}
	hasHairpin := false
	for i := range a.Inventory {
		if a.Inventory[i].Name != "" && a.Inventory[i].EffectiveOriginName() == "黑色发卡" {
			hasHairpin = true
			break
		}
	}
	hairpinInAccessory := false
	if !hasHairpin && a.Equipment != nil {
		if acc := a.Equipment["accessory"]; acc != nil && acc.Name != "" && acc.EffectiveOriginName() == "黑色发卡" {
			hasHairpin = true
			hairpinInAccessory = true
		}
	}

	eval := JudgeChaosEval(ChaosEvalInput{
		SS:              a.SS,
		Kills:           a.Kills,
		RP:              a.RP,
		BaseAtt:         a.BaseAtt,
		BaseDef:         a.BaseDef,
		ClubID:          a.ClubID,
		HasBlackHairpin: hasHairpin,
	})

	// 『C.H.A.O.S』 clears all 6 inventory slots before awarding trial cards
	a.Inventory = nil
	if hairpinInAccessory && a.Equipment != nil {
		delete(a.Equipment, "accessory")
	}

	w.pushLog(a.ID, "loot", fmt.Sprintf("一阵强光刺得你睁不开眼……强光凝成光球，包裹里的物品全都不翼而飞了！（业力评定 Karma=%d，歌魂=%d，击杀=%d）", eval.Karma, a.SS, a.Kills))

	makeCard := func(tmplID, name string, flags []string) config.ItemSpec {
		fb := config.ItemSpec{Name: name, Kind: "Y", Effect: 1, Stack: 1, Flags: flags}
		if w.gd != nil {
			return w.gd.NewItemOrFallback(tmplID, fb)
		}
		_ = fb.Compile()
		return fb
	}

	if a.ClubID == 20 {
		if eval.Terra {
			w.pushLog(a.ID, "system", "有生命的热火、有逝者的悲怆……（TERRA 共鸣成功）")
		}
		if eval.Aqua {
			w.pushLog(a.ID, "system", "有命运的尾迹、有因缘的蟠结……（AQUA 共鸣成功）")
		}
		if eval.Ventus {
			w.pushLog(a.ID, "system", "有衬出影子的光、有糅在光里的影……（VENTUS 共鸣成功）")
		}
		if eval.DirectGameOver {
			w.pushLog(a.ID, "loot", "元素口袋剧烈震颤飞出，三重元素在你手中直接凝结为最终钥匙！")
			w.giveItemOrDropLocked(a, makeCard("itm_y_g_a_m_e_o_v_e_r_8609dba7", "『G.A.M.E.O.V.E.R』", []string{"v"}), "幻境共鸣")
			return
		}
		w.pushLog(a.ID, "system", "元素口袋黯淡飞散，似乎还是少了些什么……")
		w.giveItemOrDropLocked(a, makeCard("itm_y_s_c_r_a_p_7e01a104", "『S.C.R.A.P』", nil), "幻境残渣")
		return
	}

	if !eval.AnyPassed {
		w.giveItemOrDropLocked(a, makeCard("itm_y_s_c_r_a_p_7e01a104", "『S.C.R.A.P』", nil), "试炼失败")
		return
	}
	if eval.Terra {
		w.giveItemOrDropLocked(a, makeCard("itm_y_t_e_r_r_a_7e01a101", "『T.E.R.R.A』", []string{"z"}), "大地试炼")
	}
	if eval.Aqua {
		w.giveItemOrDropLocked(a, makeCard("itm_y_a_q_u_a_7e01a102", "『A.Q.U.A』", []string{"x"}), "业力试炼")
	}
	if eval.Ventus {
		w.giveItemOrDropLocked(a, makeCard("itm_y_v_e_n_t_u_s_7e01a103", "『V.E.N.T.U.S』", []string{"Z"}), "光影试炼")
	}
}

func (w *SimWorld) useGameOverLocked(a *Actor, hotbarSlot int, card *config.ItemSpec) {
	if a == nil || a.IsBot || w.Match.IsEnded() {
		return
	}
	if !JudgeGameOverEndingAllowed(w.Mode) {
		w.pushLog(a.ID, "system", "虚拟幻境的出口并不认可这张卡片……（快速模式没有「幻境解离」结局，请在 35 图公共大房间中使用）")
		return
	}
	cardName := card.Name
	flagsCopy := append([]string(nil), card.Flags...)
	consumeOneItemStack(w, a, hotbarSlot, card)
	actorIDs, userIDs, names := w.collectTeamWinnersLocked(a)
	reason := fmt.Sprintf("「%s」启动了「%s」，在强光与时空涟漪中彻底解离了虚拟幻境！", a.Name, cardName)
	if len(names) > 1 {
		reason = fmt.Sprintf("「%s」启动了「%s」，与队友（%s）一同解离了虚拟幻境！", a.Name, cardName, strings.Join(names, "、"))
	}
	w.tryConcludeMatchLocked(MatchEndRequest{
		EndingType:    "end7_chaos_dissolve",
		WinMode:       7,
		Reason:        reason,
		TriggerActor:  a,
		WinnerIDs:     actorIDs,
		WinnerUserIDs: userIDs,
		WinnerNames:   names,
		ItemFlags:     flagsCopy,
		Broadcast:     true,
	})
}
