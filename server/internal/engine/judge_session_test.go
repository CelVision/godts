package engine

import "testing"

func TestJudgeRoomParticipation(t *testing.T) {
	cases := []struct {
		name       string
		hasActor   bool
		alive      bool
		eliminated bool
		escaped    bool
		matchEnded bool
		want       RoomParticipationState
	}{
		{"no_actor", false, false, false, false, false, ParticipationNone},
		{"no_actor_even_if_ended", false, false, false, false, true, ParticipationNone},
		{"alive_in_match", true, true, false, false, false, ParticipationAlive},
		{"eliminated_dead", true, false, true, false, false, ParticipationEliminated},
		{"eliminated_zero_hp", true, false, false, false, false, ParticipationEliminated},
		{"escaped_solo", true, false, true, true, false, ParticipationEscaped},
		{"match_ended_overrides_alive", true, true, false, false, true, ParticipationEnded},
		{"match_ended_overrides_dead", true, false, true, false, true, ParticipationEnded},
		{"match_ended_overrides_escaped", true, false, true, true, true, ParticipationEnded},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := JudgeRoomParticipation(tc.hasActor, tc.alive, tc.eliminated, tc.escaped, tc.matchEnded); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestJudgeAllowNewEntry(t *testing.T) {
	cases := []struct {
		name          string
		mode          string
		participation RoomParticipationState
		entryOpen     bool
		wantAllowed   bool
		wantCode      string
	}{
		{"standard_new_open", "standard", ParticipationNone, true, true, ""},
		{"standard_new_closed", "standard", ParticipationNone, false, false, "entry_closed"},
		{"standard_alive_blocks", "standard", ParticipationAlive, true, false, "already_in_match"},
		{"standard_eliminated_blocks", "standard", ParticipationEliminated, true, false, "already_eliminated"},
		{"standard_escaped_blocks", "standard", ParticipationEscaped, true, false, "already_escaped"},
		{"standard_ended_blocks", "standard", ParticipationEnded, false, false, "match_ended"},
		{"quick_eliminated_blocks", "quick", ParticipationEliminated, true, false, "already_eliminated"},
		{"demo_alive_blocks", "demo", ParticipationAlive, true, false, "already_in_match"},
		{"demo_eliminated_allows_reentry", "demo", ParticipationEliminated, true, true, ""},
		{"demo_none_allows", "demo", ParticipationNone, false, true, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ok, code, _ := JudgeAllowNewEntry(tc.mode, tc.participation, tc.entryOpen)
			if ok != tc.wantAllowed || code != tc.wantCode {
				t.Fatalf("got (%v, %q), want (%v, %q)", ok, code, tc.wantAllowed, tc.wantCode)
			}
		})
	}
}
