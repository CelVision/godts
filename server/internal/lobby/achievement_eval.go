package lobby

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"
	"sync"
	"time"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/store"
)

const achievementQueueCap = 512

var craftAchievementByName = map[string]int{
	"【KEY系催泪弹】":        0,
	"【KEY系燃烧弹】":        14,
	"【KEY系生命弹】":        15,
	"【春雨夏海，秋叶冬雪】":      49,
	"★一发逆转神话★":         50,
	"模式『EX』":           51,
	"◎光之创造神◎":          52,
	"『T-LINK念动冲拳』":     35,
	"Azurewrath":       36,
	"『Two Become One』": 37,
	"『迷你鲨』":            38,
	"☆金色闪光☆":           39,
	"星尘龙 ★8":           40,
	"流星龙 ★10":          41,
	"《小黄的超级球》":         42,
	"莫洛托夫鸡尾酒":          43,
	"★BIUBIUBIU★":      44,
	"日符「Royal Flare」":  45,
	"火水木金土符『贤者之石』":     46,
	"广域生命探测器":          47,
	"法式面包棍棒":           48,
}

func hasFlagInSlice(flags []string, target string) bool {
	for _, f := range flags {
		if f == target {
			return true
		}
	}
	return false
}

// AchievementEvaluator drains engine GameEvents asynchronously on a dedicated single worker
// so 30Hz simulation ticks never block on SQLite I/O and read-modify-write counters remain race-free.
type AchievementEvaluator struct {
	server    *Server
	ch        chan engine.GameEvent
	stopCh    chan struct{}
	doneCh    chan struct{}
	closeOnce sync.Once
}

func NewAchievementEvaluator(s *Server) *AchievementEvaluator {
	ev := &AchievementEvaluator{
		server: s,
		ch:     make(chan engine.GameEvent, achievementQueueCap),
		stopCh: make(chan struct{}),
		doneCh: make(chan struct{}),
	}
	go ev.loop()
	return ev
}

// Enqueue non-blockingly queues a GameEvent from SimWorld. Drops safely if shutting down or saturated.
func (e *AchievementEvaluator) Enqueue(ev engine.GameEvent) {
	if e == nil {
		return
	}
	select {
	case <-e.stopCh:
		return
	default:
	}
	select {
	case e.ch <- ev:
	default:
		log.Printf("achievement_eval: queue full, dropping event type=%s userId=%d", ev.Type, ev.UserID)
	}
}

// Close gracefully stops accepting new events and waits for queued events to finish settling.
func (e *AchievementEvaluator) Close() {
	if e == nil {
		return
	}
	e.closeOnce.Do(func() {
		close(e.stopCh)
	})
	<-e.doneCh
}

func (e *AchievementEvaluator) loop() {
	defer close(e.doneCh)
	for {
		select {
		case <-e.stopCh:
			for {
				select {
				case ev := <-e.ch:
					e.ProcessEvent(context.Background(), ev)
				default:
					return
				}
			}
		case ev := <-e.ch:
			e.ProcessEvent(context.Background(), ev)
		}
	}
}

// ProcessEvent evaluates a single GameEvent synchronously (used by worker loop and deterministic tests).
func (e *AchievementEvaluator) ProcessEvent(ctx context.Context, ev engine.GameEvent) {
	if e == nil || e.server == nil || e.server.Store == nil {
		return
	}
	if ev.RoomMode == "demo" {
		return
	}

	switch ev.Type {
	case engine.GameEventNPCKill:
		if ev.UserID <= 0 {
			return
		}
		e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 3, 1)
		e.advanceDailyDelta(ctx, ev.RoomID, ev.UserID, 601, 1)

		if ev.TargetNpcType == 92 {
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 56, 1)
			e.advanceDailyDelta(ctx, ev.RoomID, ev.UserID, 605, 1)
		}
		if ev.TargetNpcType == 89 {
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 57, 1)
		}
		if ev.TargetNpcType == 20 || ev.TargetNpcType == 21 || ev.TargetNpcType == 22 {
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 27, 1)
		}
		switch {
		case strings.Contains(ev.TargetName, "红暮"):
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 4, 1)
		case strings.Contains(ev.TargetName, "蓝凝"):
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 13, 1)
		case ev.TargetName == "虚子":
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 20, 1)
		case ev.TargetName == "水月":
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 21, 1)
		case ev.TargetName == "冴月麟MK-II" || (ev.TargetNpcType == 22 && strings.Contains(ev.TargetName, "冴月")):
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 22, 1)
		case ev.TargetNpcType == 22 && strings.Contains(ev.TargetName, "四面"):
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 23, 1)
		case ev.TargetName == "北京推倒你":
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 24, 1)
		case ev.TargetName == "Yoshiko-G":
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 25, 1)
		case ev.TargetName == "便当盒":
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 26, 1)
		}

	case engine.GameEventPlayerKill:
		if ev.UserID <= 0 || ev.UserID == ev.TargetUserID {
			return
		}
		e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 2, 1)
		e.advanceDailyDelta(ctx, ev.RoomID, ev.UserID, 602, 1)
		if ev.TargetHasPlayerKill {
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 60, 1)
		}
		if ev.InDuelPhase {
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 61, 1)
		}
		if ev.KillCause == "poison" {
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 62, 1)
			e.advanceDailyDelta(ctx, ev.RoomID, ev.UserID, 606, 1)
		} else if ev.KillCause == "trap" {
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 63, 1)
			e.advanceDailyDelta(ctx, ev.RoomID, ev.UserID, 606, 1)
		} else if ev.KillCause == "deathnote" {
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 64, 1)
		}
		if ev.TargetUsedMobilePC {
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 65, 1)
		}
		if ev.TargetChangedWeather {
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 66, 1)
		}
		if ev.TargetUsedPoemOfRuin {
			e.advancePoemFirewall67(ctx, ev.RoomID, ev.UserID, ev.KillerJoinSimSec > ev.TargetJoinSimSec)
		}

	case engine.GameEventCraftItem:
		if ev.UserID <= 0 {
			return
		}
		if achID, ok := craftAchievementByName[ev.ItemName]; ok {
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, achID, 1)
		}
		switch ev.ItemName {
		case "【KEY系催泪弹】":
			e.advanceDailyDelta(ctx, ev.RoomID, ev.UserID, 609, 1)
			if ev.ElapsedFromStart <= 300 {
				e.advanceChallengeOnce(ctx, ev.RoomID, ev.UserID, 1)
			}
		case "火水木金土符『贤者之石』":
			if ev.ElapsedFromStart <= 900 {
				e.advanceChallengeOnce(ctx, ev.RoomID, ev.UserID, 200)
			}
		case "✦烈埋火":
			if ev.ElapsedFromStart <= 420 {
				e.advanceChallengeOnce(ctx, ev.RoomID, ev.UserID, 201)
			}
		}

	case engine.GameEventConsumeFood:
		if ev.UserID <= 0 {
			return
		}
		if !ev.IsPoisoned && ev.Effect > 0 {
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 29, ev.Effect)
		} else if ev.IsPoisoned && ev.Effect >= 30 {
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 30, 1)
		}

	case engine.GameEventEnhanceItem:
		if ev.UserID <= 0 || ev.DeltaEffect <= 0 {
			return
		}
		switch ev.EnhanceKind {
		case "nail":
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 53, ev.DeltaEffect)
		case "whetstone":
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 54, ev.DeltaEffect)
		case "needle":
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 55, ev.DeltaEffect)
		}

	case engine.GameEventMobilePCHack:
		if ev.UserID <= 0 {
			return
		}
		e.advanceDailyDelta(ctx, ev.RoomID, ev.UserID, 608, 1)

	case engine.GameEventCorpseSweep:
		if ev.UserID <= 0 || ev.SweepCount < 20 {
			return
		}
		e.advanceDailyComplete(ctx, ev.RoomID, ev.UserID, 607, ev.SweepCount)

	case engine.GameEventSing:
		if ev.UserID <= 0 {
			return
		}
		e.advanceDailyDelta(ctx, ev.RoomID, ev.UserID, 610, 1)

	case engine.GameEventDuelStart:
		if ev.UserID <= 0 {
			return
		}
		e.advanceDailyDelta(ctx, ev.RoomID, ev.UserID, 604, 1)
		if ev.ElapsedFromStart <= 1800 {
			e.advanceChallengeOnce(ctx, ev.RoomID, ev.UserID, 28)
		}

	case engine.GameEventSoloEscape:
		if ev.UserID <= 0 {
			return
		}
		if _, _, err := e.server.Store.AddUserCredits(ctx, ev.UserID, 20, 0); err == nil {
			_ = e.server.Store.AddUserRewardLog(ctx, store.UserRewardLog{
				UserID:       ev.UserID,
				Kind:         "solo_escape",
				DeltaCredits: 20,
				Note:         "使用【E.S.C.A.P.E】独自逃脱，获得 +20 积分",
			})
		}
		e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 34, 1)

	case engine.GameEventAchievementHint:
		if ev.UserID <= 0 || ev.AchievementID <= 0 {
			return
		}
		if ev.AchievementID == 68 {
			e.advanceCumulative(ctx, ev.RoomID, ev.UserID, 68, 1)
		} else {
			e.advanceChallengeOnce(ctx, ev.RoomID, ev.UserID, ev.AchievementID)
		}

	case engine.GameEventMatchEnd:
		if e.server != nil && e.server.AliveQiegao != nil {
			e.server.AliveQiegao.SettleMatchGamble(ctx, ev)
		}
		for _, p := range ev.Participants {
			if !p.IsWinner || p.UserID <= 0 {
				continue
			}
			switch ev.EndingType {
			case "end2_last_survivor":
				e.advanceCumulative(ctx, ev.RoomID, p.UserID, 16, 1)
			case "end5_nuke_detonate":
				e.advanceCumulative(ctx, ev.RoomID, p.UserID, 17, 1)
			case "end3_key_unlock":
				e.advanceCumulative(ctx, ev.RoomID, p.UserID, 18, 1)
				e.advanceDailyDelta(ctx, ev.RoomID, p.UserID, 603, 1)
				if hasFlagInSlice(ev.ItemFlags, "Z") {
					e.advanceCumulative(ctx, ev.RoomID, p.UserID, 101, 1)
				} else if hasFlagInSlice(ev.ItemFlags, "x") {
					e.advanceCumulative(ctx, ev.RoomID, p.UserID, 102, 1)
				} else {
					e.advanceCumulative(ctx, ev.RoomID, p.UserID, 100, 1)
				}
				if p.TeamID == "" {
					e.advanceCumulative(ctx, ev.RoomID, p.UserID, 34, 1)
				}
				if ev.ElapsedFromStart <= 1500 {
					e.advanceChallengeOnce(ctx, ev.RoomID, p.UserID, 202)
				}
				if !p.UsedCraft && !p.UsedTeam {
					e.advanceChallengeOnce(ctx, ev.RoomID, p.UserID, 206)
				}
				if !p.KilledMinionOrSeed {
					e.advanceChallengeOnce(ctx, ev.RoomID, p.UserID, 207)
				}
			case "end7_chaos_dissolve":
				e.advanceCumulative(ctx, ev.RoomID, p.UserID, 19, 1)
				e.advanceDailyDelta(ctx, ev.RoomID, p.UserID, 603, 1)
				if p.TeamID == "" {
					e.advanceCumulative(ctx, ev.RoomID, p.UserID, 34, 1)
				}
				if ev.ElapsedFromStart <= 3300 {
					e.advanceChallengeOnce(ctx, ev.RoomID, p.UserID, 203)
				}
				if !p.UsedCraft && !p.UsedTeam {
					e.advanceChallengeOnce(ctx, ev.RoomID, p.UserID, 206)
				}
			}
		}
	}
}

func (e *AchievementEvaluator) advancePoemFirewall67(ctx context.Context, roomID string, userID int64, lateJoin bool) {
	gd := e.server.currentGameData()
	spec := gd.AchievementsByID[67]
	if spec == nil {
		return
	}
	prev, err := e.server.Store.GetUserAchievement(ctx, userID, 67)
	if err != nil {
		return
	}
	curProg, curStage := 0, 0
	if prev != nil {
		curProg = prev.ProgressNum
		curStage = prev.Stage
	}
	nextProg := curProg
	nextStage := curStage
	if nextStage < 1 {
		nextStage = 1
	}
	if lateJoin {
		nextProg = curProg + 1
		if nextStage < 2 && nextProg >= 1 {
			nextStage = 2
		}
		if nextStage < 3 && nextProg >= 13 {
			nextStage = 3
		}
	}
	res, err := e.server.SettleAchievementProgress(ctx, userID, 67, nextProg, nextStage)
	if err != nil {
		return
	}
	e.notifyUnlockedStages(roomID, userID, res)
}

func computeSequentialTargetStage(spec *config.AchievementSpec, nextProg, prevStage int) int {
	if spec == nil {
		return prevStage
	}
	stages := append([]config.AchievementStageSpec(nil), spec.Stages...)
	sort.Slice(stages, func(i, j int) bool { return stages[i].Stage < stages[j].Stage })
	nextStage := prevStage
	for _, st := range stages {
		if st.Target > 0 && nextProg < st.Target {
			break
		}
		if st.Stage > nextStage {
			nextStage = st.Stage
		}
	}
	return nextStage
}

func (e *AchievementEvaluator) advanceCumulative(ctx context.Context, roomID string, userID int64, achID int, delta int) {
	if delta <= 0 {
		return
	}
	gd := e.server.currentGameData()
	spec := gd.AchievementsByID[achID]
	if spec == nil {
		return
	}
	prev, err := e.server.Store.GetUserAchievement(ctx, userID, achID)
	if err != nil {
		return
	}
	curProg, curStage := 0, 0
	if prev != nil {
		curProg = prev.ProgressNum
		curStage = prev.Stage
	}
	nextProg := curProg + delta
	nextStage := computeSequentialTargetStage(spec, nextProg, curStage)
	res, err := e.server.SettleAchievementProgress(ctx, userID, achID, nextProg, nextStage)
	if err != nil {
		return
	}
	e.notifyUnlockedStages(roomID, userID, res)
}

func (e *AchievementEvaluator) advanceChallengeOnce(ctx context.Context, roomID string, userID int64, achID int) {
	gd := e.server.currentGameData()
	spec := gd.AchievementsByID[achID]
	if spec == nil {
		return
	}
	prev, err := e.server.Store.GetUserAchievement(ctx, userID, achID)
	if err != nil {
		return
	}
	if prev != nil && prev.Stage >= 1 {
		return
	}
	res, err := e.server.SettleAchievementProgress(ctx, userID, achID, 1, 1)
	if err != nil {
		return
	}
	e.notifyUnlockedStages(roomID, userID, res)
}

func (e *AchievementEvaluator) isDailyActive(ctx context.Context, userID int64, achID int) bool {
	u, err := e.server.Store.GetUserByID(ctx, userID)
	if err != nil || u == nil {
		return false
	}
	gd := e.server.currentGameData()
	st := computeDailyState(u.DailyJSON, gd.Achievements.DailyRefreshHours, time.Now().Unix())
	for _, id := range st.ActiveIDs {
		if id == achID {
			return true
		}
	}
	return false
}

func (e *AchievementEvaluator) advanceDailyDelta(ctx context.Context, roomID string, userID int64, achID int, delta int) {
	if !e.isDailyActive(ctx, userID, achID) {
		return
	}
	e.advanceCumulative(ctx, roomID, userID, achID, delta)
}

func (e *AchievementEvaluator) advanceDailyComplete(ctx context.Context, roomID string, userID int64, achID int, progress int) {
	if !e.isDailyActive(ctx, userID, achID) {
		return
	}
	gd := e.server.currentGameData()
	spec := gd.AchievementsByID[achID]
	if spec == nil {
		return
	}
	prev, err := e.server.Store.GetUserAchievement(ctx, userID, achID)
	if err != nil {
		return
	}
	if prev != nil && prev.Stage >= 1 {
		return
	}
	res, err := e.server.SettleAchievementProgress(ctx, userID, achID, progress, 1)
	if err != nil {
		return
	}
	e.notifyUnlockedStages(roomID, userID, res)
}

func (e *AchievementEvaluator) notifyUnlockedStages(roomID string, userID int64, res *AchievementSettleResult) {
	if e == nil || e.server == nil || e.server.Rooms == nil || res == nil {
		return
	}
	gd := e.server.currentGameData()
	if res.NewStage > res.PrevStage {
		if spec := gd.AchievementsByID[res.AchID]; spec != nil {
			var extras []string
			if res.GrantedCredits > 0 {
				extras = append(extras, fmt.Sprintf("+%d 积分", res.GrantedCredits))
			}
			if res.GrantedCredits2 > 0 {
				extras = append(extras, fmt.Sprintf("+%d 切糕", res.GrantedCredits2))
			}
			for _, tr := range res.GrantedTitles {
				if tr.NewlyGranted {
					extras = append(extras, fmt.Sprintf("头衔「%s」", tr.TitleName))
				} else if tr.DuplicateConverted && tr.ConvertedQiegao > 0 {
					extras = append(extras, fmt.Sprintf("重复头衔「%s」转 %d 切糕", tr.TitleName, tr.ConvertedQiegao))
				}
			}
			suffix := ""
			if len(extras) > 0 {
				suffix = "（" + strings.Join(extras, "，") + "）"
			}
			e.server.Rooms.PushUserLog(roomID, userID, "achievement", fmt.Sprintf("达成成就「%s」（阶段 %d）%s", spec.Name, res.NewStage, suffix))
		}
	}
	if res.DailyCascadeResult != nil {
		e.notifyUnlockedStages(roomID, userID, res.DailyCascadeResult)
	}
}
