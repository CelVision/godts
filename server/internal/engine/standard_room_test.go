package engine

import (
	"strings"
	"testing"

	"dts2d/internal/config"
)

func TestStandardRoom35Maps30MinComboDisbandNoAutoEscAndEnd2(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 9501, "standard")

	maps := w.ActiveMapIDs()
	if len(maps) != 35 {
		t.Fatalf("expected 35 active maps in standard mode, got %d (%v)", len(maps), maps)
	}
	ms0 := w.MatchSnapshot()
	if ms0.Rules.RestrictIntervalSec != 1800.0 || ms0.Rules.InitialRestricted != 1 || ms0.Rules.ComboStage != 3 || !ms0.EntryOpen() || !ms0.AutoEscapeEnabled() {
		t.Fatalf("unexpected initial standard rules/state: %+v", ms0)
	}
	if ms0.RestrictedCount != 1 || len(ms0.AreaOrder) != 35 || ms0.AreaOrder[0] != 0 {
		t.Fatalf("expected only Map 0 restricted at start, got count=%d order0=%v", ms0.RestrictedCount, ms0.AreaOrder)
	}

	p1 := w.AddPlayerWithUser(801, "Alice", "f_0.gif", 0)
	p2 := w.AddPlayerWithUser(802, "Bob", "m_0.gif", 0)

	w.CreateTeam(p1, "SquadA", "pass")
	w.JoinTeam(p2, "SquadA", "pass")

	// Advance Stage 1 & Stage 2: still active, entry open, team preserved, no survival end even if 1 alive check runs
	w.AdminAdvanceRestriction()
	w.AdminAdvanceRestriction()
	ms2 := w.MatchSnapshot()
	if ms2.RestrictStage != 2 || ms2.Phase != MatchPhaseActive || !ms2.EntryOpen() || !ms2.AutoEscapeEnabled() {
		t.Fatalf("expected standard mode active & entry-open after Stage 2, got %+v", ms2)
	}
	if a1, ok := w.GetActorCopy(p1); !ok || a1.TeamID != "SquadA" {
		t.Fatalf("expected team intact before Stage 3, got %+v", a1.TeamID)
	}

	// Place Bob onto one of Stage-3 upcoming restricted maps, and Alice onto a safe remaining map
	nextWaves := ms2.NextRestrictWaves(2)
	if len(nextWaves) < 2 || len(nextWaves[0]) == 0 || len(nextWaves[1]) == 0 {
		t.Fatalf("expected >= 2 upcoming waves in 35-map standard mode, got %+v", nextWaves)
	}
	bobDoomedMap := nextWaves[0][0]
	aliceSafeMap := nextWaves[1][0]
	w.mu.Lock()
	w.actors[p1].MapID = aliceSafeMap
	w.actors[p2].MapID = bobDoomedMap
	w.mu.Unlock()

	// Advance to Stage 3 -> Stop-Entry + Combo + Team Disband + Disable Auto-Escape -> Bob dies -> Alice wins end2!
	w.AdminAdvanceRestriction()
	ms3 := w.MatchSnapshot()
	if ms3.RestrictStage != 3 || ms3.EntryOpen() || ms3.AutoEscapeEnabled() {
		t.Fatalf("expected Stage 3 entry closed & auto-escape disabled, got phase=%s entry=%v esc=%v",
			ms3.Phase, ms3.EntryOpen(), ms3.AutoEscapeEnabled())
	}
	if a1, _ := w.GetActorCopy(p1); a1.TeamID != "" {
		t.Fatalf("expected teams forcefully disbanded at Stage 3 combo, got Alice team=%q", a1.TeamID)
	}
	if a2, _ := w.GetActorCopy(p2); a2.Alive {
		t.Fatalf("expected Bob in doomed map %d killed with auto-escape disabled at Stage 3", bobDoomedMap)
	}
	if !ms3.IsEnded() || ms3.EndingType != "end2_last_survivor" || ms3.WinnerName != "Alice" {
		t.Fatalf("expected Alice end2_last_survivor after Stage 3 combo death, got %+v", ms3)
	}
}

func TestStandardRoomEmptyAtStage3TriggersEnd4(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 9502, "standard")

	w.AdminAdvanceRestriction() // stage 1
	w.AdminAdvanceRestriction() // stage 2
	if ms2 := w.MatchSnapshot(); ms2.IsEnded() {
		t.Fatalf("empty standard room should wait until Stage 3 before end4")
	}
	w.AdminAdvanceRestriction() // stage 3 -> 0 participants -> end4
	ms := w.MatchSnapshot()
	if !ms.IsEnded() || ms.EndingType != "end4_no_participants" || ms.WinMode != 4 {
		t.Fatalf("expected end4_no_participants at Stage 3, got %+v", ms)
	}
}

func TestStandardRoomValhallaGateEntryCheck(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 9503, "standard")

	pNoGlory := w.AddPlayerWithUser(811, "Trespasser", "f_0.gif", 0)
	pGlory := w.AddPlayerWithUser(812, "Glorious", "m_0.gif", 0)

	w.mu.Lock()
	w.zones[34].Meta.Restricted = false
	gloryAcc := gd.NewItemBySpec(config.ItemSpec{Name: "Untainted Glory", Kind: "A", Effect: 100, Stack: 1})
	w.actors[pGlory].Equipment["accessory"] = &gloryAcc
	w.mu.Unlock()

	w.StartTeleport(pNoGlory, 34)
	w.StartTeleport(pGlory, 34)
	for tick := uint64(1); tick <= 150; tick++ {
		w.Step(tick)
	}

	a1, _ := w.GetActorCopy(pNoGlory)
	a2, _ := w.GetActorCopy(pGlory)
	if a1.MapID == 34 {
		t.Fatalf("expected player without Untainted Glory bounced out of Valhalla (map 34)")
	}
	if a2.MapID != 34 {
		t.Fatalf("expected player carrying Untainted Glory to remain in Valhalla (map 34), got map=%d", a2.MapID)
	}

	_, logs1, _ := w.BuildSnapshotFor(151, pNoGlory)
	foundBounceLog := false
	for _, lg := range logs1 {
		if strings.Contains(lg.Text, "你还没有进入这里的资格") {
			foundBounceLog = true
			break
		}
	}
	if !foundBounceLog {
		t.Fatalf("expected Valhalla rejection log for Trespasser, got %+v", logs1)
	}
}

func TestMapGridCoordsAndRandomizedInitialSpawn(t *testing.T) {
	gd := loadInternalTestData(t)

	// Verify GridCoord & NextRestricted are populated in both standard (35 maps) and quick (11 maps)
	for _, tc := range []struct {
		mode     string
		wantMaps int
	}{
		{mode: "standard", wantMaps: 35},
		{mode: "quick", wantMaps: 11},
	} {
		w := NewSimWorldWithMode(gd, 9601, tc.mode)
		mapsSnap := w.MapsStatusSnapshot()
		if len(mapsSnap) != tc.wantMaps {
			t.Fatalf("mode %s: expected %d maps, got %d", tc.mode, tc.wantMaps, len(mapsSnap))
		}
		ms := w.MatchSnapshot()
		nextSet := make(map[int]bool)
		for _, nid := range ms.NextRestrictMapIDs() {
			nextSet[nid] = true
		}
		coords := make(map[string]int)
		nextFound := 0
		for _, m := range mapsSnap {
			if m.GridCoord == "" {
				t.Fatalf("mode %s: map %d (%s) missing GridCoord", tc.mode, m.ID, m.Name)
			}
			if prev, dup := coords[m.GridCoord]; dup {
				t.Fatalf("mode %s: duplicate GridCoord %q on maps %d and %d", tc.mode, m.GridCoord, prev, m.ID)
			}
			coords[m.GridCoord] = m.ID
			if m.NextRestricted != nextSet[m.ID] {
				t.Fatalf("mode %s: map %d NextRestricted=%v, want %v", tc.mode, m.ID, m.NextRestricted, nextSet[m.ID])
			}
			if m.NextRestricted {
				nextFound++
			}
		}
		if nextFound == 0 {
			t.Fatalf("mode %s: expected at least one NextRestricted map in snapshot", tc.mode)
		}
	}

	// Verify preferSpawnMapID == 0 randomizes initial drop location across open zones
	w := NewSimWorldWithMode(gd, 9602, "standard")
	seenMaps := make(map[int]bool)
	for i := 0; i < 20; i++ {
		pid := w.AddPlayerWithEntrySpec(int64(900+i), "RandP", "f_0.gif", 0, nil, 0)
		a, ok := w.GetActorCopy(pid)
		if !ok {
			t.Fatalf("missing actor %d", pid)
		}
		if a.MapID == 0 || a.MapID == 34 {
			t.Fatalf("expected randomized initial spawn away from Map 0 and Valhalla (34), got %d", a.MapID)
		}
		for _, m := range w.MapsStatusSnapshot() {
			if m.ID == a.MapID && m.Restricted {
				t.Fatalf("player %d spawned onto restricted map %d", pid, a.MapID)
			}
		}
		seenMaps[a.MapID] = true
	}
	if len(seenMaps) < 3 {
		t.Fatalf("expected randomized initial spawn across >= 3 distinct open maps, got %v", seenMaps)
	}
}
