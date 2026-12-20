package lobby

import (
	"fmt"
	"math"

	"dts2d/internal/engine"
)

const (
	GambleUserStakeCap   = 1000
	GamblePoolSoftCap    = 8000
	GambleHighPoolBetCap = 50
	GambleOddsEarly      = 5.0
	GambleOddsLate       = 1.5
	GambleOddsEarlySec   = 180.0
	GambleOddsLateSec    = 600.0
)

// GambleBetJudgeInput holds read-only parameters for pure bet validation.
type GambleBetJudgeInput struct {
	Allowed        bool
	EntryOpen      bool
	Ended          bool
	BettorUserID   int64
	TargetUserID   int64
	TargetActorID  uint64
	ExistingTarget uint64
	UserTotalStake int
	PoolTotal      int
	Amount         int
}

// JudgeAliveQiegaoAllowed centralizes which rooms enable /alive gamble & sponsor features.
// Pure predicate: mutates no state and acquires no locks.
func JudgeAliveQiegaoAllowed(summary engine.RoomSummary) (bool, string) {
	if summary.Mode == "standard" && summary.Permanent {
		return true, ""
	}
	return false, "切糕刚不灵与切糕外卖目前仅在常驻标准大房间开放。"
}

// JudgeGambleOdds computes locked betting odds from match elapsed time:
// 5.0x during the first 3 minutes, decaying linearly to 1.5x at 10 minutes and beyond.
// Pure predicate: mutates no state and acquires no locks.
func JudgeGambleOdds(elapsedSec float64) float64 {
	if elapsedSec <= GambleOddsEarlySec {
		return GambleOddsEarly
	}
	if elapsedSec >= GambleOddsLateSec {
		return GambleOddsLate
	}
	frac := (elapsedSec - GambleOddsEarlySec) / (GambleOddsLateSec - GambleOddsEarlySec)
	raw := GambleOddsEarly - frac*(GambleOddsEarly-GambleOddsLate)
	return math.Round(raw*100) / 100
}

// JudgeGamblePerBetCap returns the active per-bet ceiling based on current room pool total.
// Pure predicate: mutates no state and acquires no locks.
func JudgeGamblePerBetCap(poolTotal int) int {
	if poolTotal >= GamblePoolSoftCap {
		return GambleHighPoolBetCap
	}
	return GambleUserStakeCap
}

// JudgeGambleBet validates a gamble placement and returns the active per-bet cap or localized error.
// Pure predicate: mutates no state and acquires no locks.
func JudgeGambleBet(in GambleBetJudgeInput) (perBetCap int, errMsg string) {
	perBetCap = JudgeGamblePerBetCap(in.PoolTotal)
	if !in.Allowed {
		return perBetCap, "当前房间未开放切糕刚不灵下注。"
	}
	if in.Ended || !in.EntryOpen {
		return perBetCap, "当前房间已停止入场或本局已结束，切糕刚不灵已封盘。"
	}
	if in.TargetActorID == 0 {
		return perBetCap, "请选择有效的押注目标。"
	}
	if in.BettorUserID > 0 && in.TargetUserID > 0 && in.BettorUserID == in.TargetUserID {
		return perBetCap, "不能对自己下注。"
	}
	if in.Amount <= 0 {
		return perBetCap, "下注金额必须为正整数切糕。"
	}
	if in.Amount > perBetCap {
		if in.PoolTotal >= GamblePoolSoftCap {
			return perBetCap, fmt.Sprintf("总奖池已达 %d 切糕，单笔下注上限收紧为 %d 切糕。", GamblePoolSoftCap, GambleHighPoolBetCap)
		}
		return perBetCap, fmt.Sprintf("单笔下注不能超过 %d 切糕。", perBetCap)
	}
	if in.ExistingTarget != 0 && in.ExistingTarget != in.TargetActorID {
		return perBetCap, "本局已押注其他参战者，追加下注只能选择同一目标。"
	}
	if in.UserTotalStake+in.Amount > GambleUserStakeCap {
		return perBetCap, fmt.Sprintf("单局个人累计下注上限为 %d 切糕（当前已押 %d）。", GambleUserStakeCap, in.UserTotalStake)
	}
	return perBetCap, ""
}

// JudgeSponsorQiegaoCost converts a shop item price into qiegao cost (1 qiegao per 50 gold, min 1).
// Pure predicate: mutates no state and acquires no locks.
func JudgeSponsorQiegaoCost(shopPrice int) int {
	if shopPrice <= 0 {
		return 0
	}
	cost := (shopPrice + 49) / 50
	if cost < 1 {
		return 1
	}
	return cost
}
