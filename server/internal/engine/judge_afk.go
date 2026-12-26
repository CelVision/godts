package engine

import (
	"math"

	"dts2d/internal/protocol"
)

// InactivityAfkKillSec is the universal no-input execution threshold (20 minutes) for live matches.
const InactivityAfkKillSec = 1200.0

// JudgeMeaningfulInputFrame distinguishes actual player input from idle 30Hz heartbeat frames.
// Pure predicate: mutates no state and acquires no locks.
func JudgeMeaningfulInputFrame(in protocol.InputFrame, hasPrev bool, prevYaw, prevDist float64) bool {
	if math.Abs(in.MoveX) > 0.01 || math.Abs(in.MoveY) > 0.01 {
		return true
	}
	if in.ActionBit != 0 {
		return true
	}
	if hasPrev {
		if math.Abs(normalizeAngle(in.AimYaw-prevYaw)) > 0.015 || math.Abs(in.AimDistM-prevDist) > 0.05 {
			return true
		}
	}
	return false
}

// JudgePlayerAFKKill reports whether an alive human player should be executed for exceeding thresholdSec without input.
// Pure predicate: mutates no state and acquires no locks.
func JudgePlayerAFKKill(mode string, matchEnded, isBot, alive, eliminated bool, idleSec, thresholdSec float64) bool {
	if mode == "demo" || matchEnded || isBot || !alive || eliminated || thresholdSec <= 0 {
		return false
	}
	return idleSec >= thresholdSec
}
