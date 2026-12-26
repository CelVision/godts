package engine

import (
	"math"
	"testing"
)

func TestJudgeVictoryTableDriven(t *testing.T) {
	if CanCheckSurvivalEnding("demo", false, MatchPhaseCombo, 2, 5) {
		t.Fatalf("demo mode must never evaluate survival endings")
	}
	if CanCheckSurvivalEnding("standard", false, MatchPhaseActive, 2, 4) {
		t.Fatalf("standard active phase before stage 3 must not evaluate survival endings")
	}
	if !CanCheckSurvivalEnding("standard", false, MatchPhaseCombo, 3, 2) {
		t.Fatalf("standard combo phase with peak>=2 should evaluate survival endings")
	}
	if CanCheckSurvivalEnding("quick", false, MatchPhaseActive, 1, 2) {
		t.Fatalf("quick active phase before stop_entry/combo must not evaluate survival endings")
	}
	if !CanCheckSurvivalEnding("quick", false, MatchPhaseCombo, 2, 1) {
		t.Fatalf("quick combo phase must evaluate survival endings even with peakPlayers=1")
	}

	cases := []struct {
		name      string
		in        SurvivalJudgeInput
		shouldEnd bool
		ending    string
		winMode   int
		winnerID  uint64
	}{
		{
			name: "two_alive_continues",
			in: SurvivalJudgeInput{
				Mode: "quick", Phase: MatchPhaseCombo, RestrictStage: 2, PeakPlayers: 2, ValidPlayers: 2,
				Candidates: []SurvivalCandidate{
					{ActorID: 1, Name: "A", Alive: true},
					{ActorID: 2, Name: "B", Alive: true},
				},
			},
			shouldEnd: false,
		},
		{
			name: "one_alive_triggers_end2",
			in: SurvivalJudgeInput{
				Mode: "standard", Phase: MatchPhaseStopEntry, RestrictStage: 3, PeakPlayers: 3, ValidPlayers: 3,
				Candidates: []SurvivalCandidate{
					{ActorID: 10, UserID: 7, Name: "幸存者", Alive: true},
					{ActorID: 11, UserID: 8, Name: "阵亡者", Alive: false, Eliminated: true},
				},
			},
			shouldEnd: true,
			ending:    "end2_last_survivor",
			winMode:   2,
			winnerID:  10,
		},
		{
			name: "zero_alive_with_valid_players_triggers_end1",
			in: SurvivalJudgeInput{
				Mode: "quick", Phase: MatchPhaseCombo, RestrictStage: 2, PeakPlayers: 2, ValidPlayers: 2,
				Candidates: []SurvivalCandidate{{ActorID: 1, Alive: false}},
			},
			shouldEnd: true,
			ending:    "end1_all_dead",
			winMode:   1,
		},
		{
			name: "zero_alive_zero_valid_triggers_end4",
			in: SurvivalJudgeInput{
				Mode: "quick", Phase: MatchPhaseCombo, RestrictStage: 2, PeakPlayers: 2, ValidPlayers: 0,
			},
			shouldEnd: true,
			ending:    "end4_no_participants",
			winMode:   4,
		},
		{
			name: "solo_survivor_peak_one_in_combo_wins_end2",
			in: SurvivalJudgeInput{
				Mode: "standard", Phase: MatchPhaseCombo, RestrictStage: 3, PeakPlayers: 1, ValidPlayers: 1,
				Candidates: []SurvivalCandidate{{ActorID: 99, UserID: 42, Name: "孤影", Alive: true}},
			},
			shouldEnd: true,
			ending:    "end2_last_survivor",
			winMode:   2,
			winnerID:  99,
		},
		{
			name: "solo_survivor_peak_one_in_duel_wins_end2",
			in: SurvivalJudgeInput{
				Mode: "quick", Phase: MatchPhaseDuel, RestrictStage: 2, PeakPlayers: 1, ValidPlayers: 2,
				Candidates: []SurvivalCandidate{
					{ActorID: 7, UserID: 17, Name: "决斗者", Alive: true},
					{ActorID: 8, UserID: 18, Name: "先行阵亡", Alive: false, Eliminated: true},
				},
			},
			shouldEnd: true,
			ending:    "end2_last_survivor",
			winMode:   2,
			winnerID:  7,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := JudgeSurvivalEnding(tc.in)
			if got.ShouldEnd != tc.shouldEnd || got.EndingType != tc.ending || got.WinMode != tc.winMode || got.WinnerID != tc.winnerID {
				t.Fatalf("unexpected judgment: got=%+v wantShouldEnd=%v wantEnding=%s", got, tc.shouldEnd, tc.ending)
			}
		})
	}
}

func TestJudgeCombatPredicates(t *testing.T) {
	if p := JudgeSpiritEvadePct(9, true, 3); p != 12 {
		t.Fatalf("expected Club 9 Lv3 spirit evade 12%%, got %d", p)
	}
	if p := JudgeSpiritEvadePct(9, false, 3); p != 0 {
		t.Fatalf("expected unmatched Club 9 evade 0%%, got %d", p)
	}
	if lv := JudgeLevelUpCount(10, 500, 189, LegacyBaseExp); lv <= 1 {
		t.Fatalf("expected multi-level gain, got %d", lv)
	}
	if lv := JudgeLevelUpCount(254, 100000, 100, LegacyBaseExp); lv != 1 {
		t.Fatalf("expected clamp to Lv.255 (gain=1), got %d", lv)
	}
	if msg := JudgeDamageRecordTier("Att", "Tgt", 499); msg != "" {
		t.Fatalf("expected empty tier message below 500 damage, got %q", msg)
	}
	if msg := JudgeDamageRecordTier("Att", "Tgt", 12000); msg == "" {
		t.Fatalf("expected announcement for 12000 damage")
	}
	pls := []int{10, 0, -20}
	if got := JudgeAdditiveStatModifier(100, 0, 10, -50, pls); math.Abs(got-70.0) > 1e-6 {
		t.Fatalf("expected additive 100+10+10-50=70, got %v", got)
	}
	if got := JudgeAdditiveStatModifier(100, 2, -60, -50, pls); math.Abs(got-1.0) > 1e-6 {
		t.Fatalf("expected additive legacy floor 1%%, got %v", got)
	}
}

func TestJudgeAIPredicates(t *testing.T) {
	p1, a1 := JudgeBotAggroRadii("boss", 14, false)
	p2, a2 := JudgeBotAggroRadii("boss", 14, true)
	if p1 >= p2 || a1 >= a2 {
		t.Fatalf("expected Phase-1 heroine smaller aggro than Phase-2: (%v,%v) vs (%v,%v)", p1, a1, p2, a2)
	}
	if sc := JudgeBotAggroScale(5, 5, 5, "2"); math.Abs(sc-0.45) > 1e-6 {
		t.Fatalf("expected Club 5 aggro scale 0.45, got %v", sc)
	}
	if sc := JudgeBotAggroScale(5, 10, 5, "2"); math.Abs(sc-0.45) > 1e-6 {
		t.Fatalf("expected sneak capped at Lv5 (scale 0.45), got %v", sc)
	}
	ranges := JudgeBotWeaponRanges("WK")
	if m := JudgeBotCombatMoveMode(0, 5.0, "hunter", ranges); m != 1 {
		t.Fatalf("expected melee hunter at 5m to advance (1), got %d", m)
	}
	if m := JudgeBotCombatMoveMode(0, 0.3, "hunter", ranges); m != -1 {
		t.Fatalf("expected melee hunter at 0.3m to retreat (-1), got %d", m)
	}
	if cad := JudgeBotAttackCadence("boss"); cad >= JudgeBotAttackCadence("minion") {
		t.Fatalf("expected boss cadence faster than minion")
	}
}

func TestJudgeVisibilityPredicates(t *testing.T) {
	if !JudgeStealthHidden(true, 0, 16.0, 2.5) {
		t.Fatalf("expected stealthing target at 4m outside 2.5m detect radius to be hidden")
	}
	if JudgeStealthHidden(true, 0.2, 16.0, 2.5) {
		t.Fatalf("expected revealed target to be visible")
	}
	if JudgeStealthHidden(true, 0, 4.0, 2.5) {
		t.Fatalf("expected target inside 2.5m detect radius to be visible")
	}
	if r := JudgeVisionRangeM(10.0, 0.8, 1.5); math.Abs(r-9.5) > 1e-6 {
		t.Fatalf("expected 10*0.8+1.5=9.5, got %v", r)
	}
}
