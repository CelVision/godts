package engine

import (
	"fmt"
	"sort"
)

// SurvivalCandidate captures the read-only survival fields of a human actor for victory evaluation.
type SurvivalCandidate struct {
	ActorID    uint64
	UserID     int64
	Name       string
	Alive      bool
	Eliminated bool
}

// SurvivalJudgeInput provides read-only match parameters for survival ending judgment.
type SurvivalJudgeInput struct {
	Mode          string
	Ended         bool
	Phase         MatchPhase
	RestrictStage int
	PeakPlayers   int
	ValidPlayers  int
	Candidates    []SurvivalCandidate
}

// VictoryDecision represents the deterministic outcome of pure survival victory evaluation.
type VictoryDecision struct {
	ShouldEnd  bool
	EndingType string
	WinMode    int
	Reason     string
	WinnerID   uint64
	WinnerUIDs []int64
	WinnerName string
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// EndingTitle returns a concise localized title for an ending type code.
func EndingTitle(endingType string) string {
	switch endingType {
	case "end1_all_restricted":
		return "全部禁死"
	case "end1_all_dead":
		return "全部阵亡"
	case "end2_last_survivor":
		return "最后幸存"
	case "end3_key_unlock":
		return "锁定解除"
	case "end4_no_participants":
		return "无人参战"
	case "end5_nuke_detonate":
		return "核爆全灭"
	case "end6_gm_abort":
		return "GM 中止"
	case "end7_chaos_dissolve":
		return "幻境解离"
	default:
		return "本局结束"
	}
}

// CanCheckSurvivalEnding reports whether match phase rules permit end1/end2/end4 evaluation.
// Pure predicate: mutates no state and acquires no locks.
func CanCheckSurvivalEnding(mode string, ended bool, phase MatchPhase, restrictStage, peakPlayers int) bool {
	if mode == "demo" || ended {
		return false
	}
	if peakPlayers < 2 {
		return false
	}
	if mode == "standard" {
		return phase == MatchPhaseStopEntry ||
			phase == MatchPhaseCombo ||
			phase == MatchPhaseDuel
	}
	return restrictStage >= 1 ||
		phase == MatchPhaseStopEntry ||
		phase == MatchPhaseCombo ||
		phase == MatchPhaseDuel
}

// JudgeSurvivalEnding evaluates end1 / end2 / end4 from read-only survival candidates.
// Pure predicate: mutates no state, touches no locks, and emits no side effects.
func JudgeSurvivalEnding(in SurvivalJudgeInput) VictoryDecision {
	if !CanCheckSurvivalEnding(in.Mode, in.Ended, in.Phase, in.RestrictStage, in.PeakPlayers) {
		return VictoryDecision{}
	}

	alive := make([]SurvivalCandidate, 0, len(in.Candidates))
	for _, c := range in.Candidates {
		if !c.Alive || c.Eliminated {
			continue
		}
		alive = append(alive, c)
	}
	sort.Slice(alive, func(i, j int) bool { return alive[i].ActorID < alive[j].ActorID })

	switch len(alive) {
	case 0:
		if in.ValidPlayers <= 0 {
			return VictoryDecision{
				ShouldEnd:  true,
				EndingType: "end4_no_participants",
				WinMode:    4,
				Reason:     "所有参战者已离开战场，本局以无人参战结束。",
			}
		}
		return VictoryDecision{
			ShouldEnd:  true,
			EndingType: "end1_all_dead",
			WinMode:    1,
			Reason:     "所有参战者均已阵亡，无人生还。",
		}
	case 1:
		win := alive[0]
		var uids []int64
		if win.UserID > 0 {
			uids = []int64{win.UserID}
		}
		return VictoryDecision{
			ShouldEnd:  true,
			EndingType: "end2_last_survivor",
			WinMode:    2,
			Reason:     fmt.Sprintf("「%s」成为了虚拟幻境最后的幸存者，达成胜利结局：最后幸存！", win.Name),
			WinnerID:   win.ActorID,
			WinnerUIDs: uids,
			WinnerName: win.Name,
		}
	default:
		return VictoryDecision{}
	}
}
