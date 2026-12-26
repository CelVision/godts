package engine

import (
	"testing"

	"dts2d/internal/protocol"
)

func TestJudgeMeaningfulInputFrame(t *testing.T) {
	cases := []struct {
		name     string
		in       protocol.InputFrame
		hasPrev  bool
		prevYaw  float64
		prevDist float64
		want     bool
	}{
		{"first_zero_heartbeat", protocol.InputFrame{AimYaw: 0.5, AimDistM: 7.5}, false, 0, 0, false},
		{"repeated_zero_heartbeat", protocol.InputFrame{AimYaw: 0.5, AimDistM: 7.5}, true, 0.5, 7.5, false},
		{"tiny_jitter_ignored", protocol.InputFrame{MoveX: 0.005, MoveY: -0.005, AimYaw: 0.505, AimDistM: 7.52}, true, 0.5, 7.5, false},
		{"move_x_meaningful", protocol.InputFrame{MoveX: 0.5, AimYaw: 0.5, AimDistM: 7.5}, true, 0.5, 7.5, true},
		{"move_y_meaningful", protocol.InputFrame{MoveY: -1.0, AimYaw: 0.5, AimDistM: 7.5}, true, 0.5, 7.5, true},
		{"action_bit_meaningful", protocol.InputFrame{ActionBit: protocol.ActionAttack, AimYaw: 0.5, AimDistM: 7.5}, true, 0.5, 7.5, true},
		{"yaw_change_meaningful", protocol.InputFrame{AimYaw: 0.55, AimDistM: 7.5}, true, 0.5, 7.5, true},
		{"dist_change_meaningful", protocol.InputFrame{AimYaw: 0.5, AimDistM: 7.7}, true, 0.5, 7.5, true},
		{"yaw_wrap_tiny_ignored", protocol.InputFrame{AimYaw: 3.141, AimDistM: 7.5}, true, -3.141, 7.5, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := JudgeMeaningfulInputFrame(tc.in, tc.hasPrev, tc.prevYaw, tc.prevDist); got != tc.want {
				t.Fatalf("JudgeMeaningfulInputFrame() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestJudgePlayerAFKKill(t *testing.T) {
	cases := []struct {
		name       string
		mode       string
		matchEnded bool
		isBot      bool
		alive      bool
		eliminated bool
		idleSec    float64
		threshold  float64
		want       bool
	}{
		{"demo_never_kills", "demo", false, false, true, false, 9999, InactivityAfkKillSec, false},
		{"ended_never_kills", "standard", true, false, true, false, 9999, InactivityAfkKillSec, false},
		{"bot_never_kills", "standard", false, true, true, false, 9999, InactivityAfkKillSec, false},
		{"dead_never_kills", "standard", false, false, false, false, 9999, InactivityAfkKillSec, false},
		{"eliminated_never_kills", "standard", false, false, true, true, 9999, InactivityAfkKillSec, false},
		{"just_below_threshold", "standard", false, false, true, false, 1199.9, InactivityAfkKillSec, false},
		{"at_threshold_standard", "standard", false, false, true, false, 1200.0, InactivityAfkKillSec, true},
		{"above_threshold_quick", "quick", false, false, true, false, 1250.0, InactivityAfkKillSec, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := JudgePlayerAFKKill(tc.mode, tc.matchEnded, tc.isBot, tc.alive, tc.eliminated, tc.idleSec, tc.threshold); got != tc.want {
				t.Fatalf("JudgePlayerAFKKill() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestJudgeLegacyDeathComboFormula(t *testing.T) {
	threshCases := []struct {
		valid int
		want  int
	}{
		{0, 160},
		{1, 180},
		{20, 180},
		{21, 200},
		{40, 200},
		{41, 220},
	}
	for _, tc := range threshCases {
		if got := JudgeLegacyComboDeathThreshold(LegacyDeathLimit, LegacyDeathDeno, LegacyDeathNume, tc.valid); got != tc.want {
			t.Fatalf("valid=%d: got threshold %d, want %d", tc.valid, got, tc.want)
		}
	}

	enter, next, updated := JudgeLegacyDeathComboStep("standard", MatchPhaseActive, 159, 10, 160, LegacyDeathLimit, LegacyDeathDeno, LegacyDeathNume)
	if enter || updated || next != 160 {
		t.Fatalf("159 deaths should stay at 160, got enter=%v next=%d updated=%v", enter, next, updated)
	}
	enter, next, updated = JudgeLegacyDeathComboStep("standard", MatchPhaseActive, 160, 10, 160, LegacyDeathLimit, LegacyDeathDeno, LegacyDeathNume)
	if enter || !updated || next != 180 {
		t.Fatalf("160 deaths with 10 valid should comboupdate to 180, got enter=%v next=%d updated=%v", enter, next, updated)
	}
	enter, next, updated = JudgeLegacyDeathComboStep("standard", MatchPhaseActive, 180, 10, 180, LegacyDeathLimit, LegacyDeathDeno, LegacyDeathNume)
	if !enter || next != 180 || updated {
		t.Fatalf("180 deaths with 10 valid should enter combo, got enter=%v next=%d updated=%v", enter, next, updated)
	}
	enter, next, updated = JudgeLegacyDeathComboStep("quick", MatchPhaseActive, 200, 10, 160, LegacyDeathLimit, LegacyDeathDeno, LegacyDeathNume)
	if enter || updated || next != 160 {
		t.Fatalf("quick mode should ignore standard death combo, got enter=%v next=%d updated=%v", enter, next, updated)
	}
}
