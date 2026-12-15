package engine

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestExportRoomAliveSortingTeamPrivacyAndAntiCheat(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 20261214, "quick")

	p1 := w.AddPlayerWithUser(101, "富豪A", "f_1.gif", 2)
	p2 := w.AddPlayerWithUser(102, "杀手B", "m_2.gif", 1)
	p3 := w.AddPlayerWithUser(103, "阵亡C", "f_3.gif", 3)

	w.CreateTeam(p1, "SecretSquad", "pw")
	w.SetPlayerDeclarations(p1, "测试宣言", "", "")
	w.SetPlayerTitle(p1, "先驱者", "tlime")

	w.mu.Lock()
	a1 := w.actors[p1]
	a2 := w.actors[p2]
	a3 := w.actors[p3]
	if a1 == nil || a2 == nil || a3 == nil {
		w.mu.Unlock()
		t.Fatalf("expected all 3 actors")
	}
	a1.Money = 1500
	a1.Kills = 1
	a2.Money = 500
	a2.Kills = 4
	a3.Money = 9999
	a3.HP = 0
	a3.Alive = false
	a3.Player.Eliminated = true
	w.mu.Unlock()

	snap := w.ExportRoomAlive(RoomSummary{ID: "alive-test", Name: "幸存测试房", Phase: "active"}, "all")
	if snap.TotalAlive != 2 || len(snap.Players) != 2 {
		t.Fatalf("expected 2 living human players (bots & dead excluded), got total=%d len=%d", snap.TotalAlive, len(snap.Players))
	}
	if snap.Players[0].DisplayName != "富豪A" || snap.Players[1].DisplayName != "杀手B" {
		t.Fatalf("expected money DESC sorting [富豪A, 杀手B], got [%s, %s]", snap.Players[0].DisplayName, snap.Players[1].DisplayName)
	}
	if snap.TeamsHidden {
		t.Fatalf("expected TeamsHidden=false in active phase")
	}
	if snap.Players[0].TeamName != "SecretSquad" {
		t.Fatalf("expected TeamName visible before combo/duel, got %q", snap.Players[0].TeamName)
	}
	if snap.Players[0].ActiveTitle != "先驱者" || snap.Players[0].Motto != "测试宣言" {
		t.Fatalf("expected player title and motto populated, got %+v", snap.Players[0])
	}

	rawBytes, err := json.Marshal(snap)
	if err != nil {
		t.Fatalf("json marshal failed: %v", err)
	}
	rawJSON := string(rawBytes)
	for _, forbidden := range []string{`"mapId"`, `"mapName"`, `"hp"`, `"sp"`, `"equipment"`, `"inventory"`} {
		if strings.Contains(rawJSON, forbidden) {
			t.Fatalf("anti-cheat violation: alive snapshot JSON must not contain %s: %s", forbidden, rawJSON)
		}
	}

	// Verify combo & duel phases hide team names
	w.mu.Lock()
	w.Match.Phase = MatchPhaseCombo
	w.mu.Unlock()
	snapCombo := w.ExportRoomAlive(RoomSummary{ID: "alive-test", Phase: "combo"}, "last")
	if !snapCombo.TeamsHidden || !snapCombo.Combo {
		t.Fatalf("expected TeamsHidden=true & Combo=true in combo phase, got %+v", snapCombo)
	}
	if snapCombo.Players[0].TeamName != "" {
		t.Fatalf("expected TeamName hidden during combo, got %q", snapCombo.Players[0].TeamName)
	}

	w.mu.Lock()
	w.Match.Phase = MatchPhaseDuel
	w.Match.DuelStarted = true
	w.mu.Unlock()
	snapDuel := w.ExportRoomAlive(RoomSummary{ID: "alive-test", Phase: "duel"}, "last")
	if !snapDuel.TeamsHidden || !snapDuel.Duel {
		t.Fatalf("expected TeamsHidden=true & Duel=true in duel phase, got %+v", snapDuel)
	}
	if snapDuel.Players[0].TeamName != "" {
		t.Fatalf("expected TeamName hidden during duel, got %q", snapDuel.Players[0].TeamName)
	}
}
