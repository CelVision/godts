package engine

import (
	"testing"

	"dts2d/internal/protocol"
)

func TestSoloSurvivorAutoWinsOnComboInStandardAndQuick(t *testing.T) {
	gd := loadInternalTestData(t)

	// Standard: 1 player -> Stage 1/2 stay active -> Stage 3 combo immediately awards end2_last_survivor.
	ws := NewSimWorldWithMode(gd, 9701, "standard")
	ws.AddPlayerWithUser(1001, "标准独狼", "f_0.gif", 0)
	ws.AdminAdvanceRestriction()
	ws.AdminAdvanceRestriction()
	if ms := ws.MatchSnapshot(); ms.IsEnded() {
		t.Fatalf("standard Stage 2 should stay active, got %+v", ms)
	}
	ws.AdminAdvanceRestriction()
	ms := ws.MatchSnapshot()
	if !ms.IsEnded() || ms.EndingType != "end2_last_survivor" || ms.WinMode != 2 || ms.WinnerName != "标准独狼" {
		t.Fatalf("expected standard solo survivor to auto-win end2 on Stage 3 combo, got %+v", ms)
	}

	// Quick: 1 player -> Stage 1 stays active -> Stage 2 combo immediately awards end2_last_survivor.
	wq := NewSimWorldWithMode(gd, 9702, "quick")
	wq.AddPlayerWithUser(1002, "快局独狼", "m_0.gif", 0)
	wq.AdminAdvanceRestriction()
	if ms := wq.MatchSnapshot(); ms.IsEnded() {
		t.Fatalf("quick Stage 1 should stay active, got %+v", ms)
	}
	wq.AdminAdvanceRestriction()
	msq := wq.MatchSnapshot()
	if !msq.IsEnded() || msq.EndingType != "end2_last_survivor" || msq.WinMode != 2 || msq.WinnerName != "快局独狼" {
		t.Fatalf("expected quick solo survivor to auto-win end2 on Stage 2 combo, got %+v", msq)
	}
}

func TestSequentialTwoPlayersPeakOneWinsOnCombo(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 9703, "standard")

	p1 := w.AddPlayerWithUser(1101, "先死甲", "m_0.gif", 0)
	w.mu.Lock()
	w.actors[p1].HP = 0
	w.actors[p1].Alive = false
	w.actors[p1].Player.Eliminated = true
	w.recountPlayersLocked()
	w.mu.Unlock()

	_ = w.AddPlayerWithUser(1102, "后来乙", "f_0.gif", 0)
	if ms := w.MatchSnapshot(); ms.PeakPlayers != 1 || ms.ValidPlayers != 2 {
		t.Fatalf("expected PeakPlayers=1 ValidPlayers=2, got peak=%d valid=%d", ms.PeakPlayers, ms.ValidPlayers)
	}

	w.AdminAdvanceRestriction()
	w.AdminAdvanceRestriction()
	w.AdminAdvanceRestriction()
	ms := w.MatchSnapshot()
	if !ms.IsEnded() || ms.EndingType != "end2_last_survivor" || ms.WinnerName != "后来乙" {
		t.Fatalf("expected sequential survivor 后来乙 (PeakPlayers=1) to win end2 on combo, got %+v", ms)
	}
}

func stripBotsForAfkTest(w *SimWorld) {
	w.mu.Lock()
	for id, a := range w.actors {
		if a != nil && a.IsBot {
			delete(w.actors, id)
		}
	}
	w.zoneIndexDirty = true
	w.mu.Unlock()
}

func TestConnectedIdlePlayerExecutedAfter20MinDespiteHeartbeatFrames(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 9704, "standard")
	stripBotsForAfkTest(w)
	w.mu.Lock()
	w.Match.RestrictSec = 3000
	w.mu.Unlock()

	idleID := w.AddPlayerWithUser(1201, "挂机者", "f_0.gif", 0)
	activeID := w.AddPlayerWithUser(1202, "活跃者", "m_0.gif", 0)

	// Run 1190 seconds with idle player sending constant zero-movement heartbeat frames.
	// Active player sends a command at t=1190s (19m50s).
	const ticksTo1190 = 1190 * TickRate
	for tick := uint64(1); tick <= ticksTo1190; tick++ {
		if tick%30 == 0 {
			w.SetInput(idleID, protocol.InputFrame{Seq: uint32(tick), AimYaw: 0.25, AimDistM: 7.5})
		}
		w.Step(tick)
	}
	w.TouchPlayerActivity(activeID)

	// Advance 11 more seconds (total 1201s for idle player, 11s for active player).
	for tick := uint64(ticksTo1190 + 1); tick <= uint64(1201*TickRate); tick++ {
		if tick%30 == 0 {
			w.SetInput(idleID, protocol.InputFrame{Seq: uint32(tick), AimYaw: 0.25, AimDistM: 7.5})
		}
		w.Step(tick)
	}

	w.mu.Lock()
	idleActor := w.actors[idleID]
	activeActor := w.actors[activeID]
	if idleActor == nil || idleActor.Alive || idleActor.Player.DeathStateCode != 32 || !idleActor.Player.Eliminated {
		w.mu.Unlock()
		t.Fatalf("expected idle connected player executed with state=32 and kept in actors, got %+v", idleActor)
	}
	if activeActor == nil || !activeActor.Alive {
		w.mu.Unlock()
		t.Fatalf("expected active player alive after touching activity at 19m50s")
	}
	if w.Match.ValidPlayers != 2 || w.Match.AlivePlayers != 1 || w.Match.DeadPlayers != 1 {
		w.mu.Unlock()
		t.Fatalf("expected Valid=2 Alive=1 Dead=1 after AFK kill, got valid=%d alive=%d dead=%d",
			w.Match.ValidPlayers, w.Match.AlivePlayers, w.Match.DeadPlayers)
	}
	corpses := 0
	if z := w.zones[idleActor.MapID]; z != nil {
		for _, c := range z.Corpses {
			if c != nil && c.Name == "挂机者" {
				corpses++
			}
		}
	}
	w.mu.Unlock()
	if corpses != 1 {
		t.Fatalf("expected 1 corpse spawned for AFK-executed player, got %d", corpses)
	}

	parts := w.ExportParticipants()
	if len(parts) != 2 {
		t.Fatalf("expected AFK-executed player retained in ExportParticipants (len=2), got %d", len(parts))
	}

	// Keep advancing until active player also hits 20 minutes without input (1190 + 1201 = 2391s).
	for tick := uint64(1201*TickRate + 1); tick <= 2391*TickRate; tick++ {
		w.Step(tick)
	}
	activeAfter, ok := w.GetActorCopy(activeID)
	if !ok || activeAfter.Alive || activeAfter.Player.DeathStateCode != 32 {
		t.Fatalf("expected active player executed after subsequent 20m silence, got ok=%v actor=%+v", ok, activeAfter)
	}
}

func TestDisconnectedPlayerSurvivesShortDropAndExecutedAt20Min(t *testing.T) {
	gd := loadInternalTestData(t)
	room := NewRoomFull("std-afk", "标准断线测试", "standard", "sys", 0, false, 9705, gd)
	stripBotsForAfkTest(room.Sim)
	room.Sim.mu.Lock()
	room.Sim.Match.RestrictSec = 3000
	room.Sim.mu.Unlock()

	sub, _ := room.JoinOrResume("", 1301, "断线玩家", "f_0.gif", 0)
	pid := sub.ActorID
	tok := sub.SessionToken

	// Disconnect and step 90s (> old 60s grace) -> player must survive in standard match.
	room.Disconnect(sub)
	for i := 0; i < 90*TickRate; i++ {
		room.Step()
	}
	if !room.Sim.HasActor(pid) {
		t.Fatalf("expected disconnected standard player preserved after 90s")
	}

	// Silent reconnect does NOT reset the 20-minute inactivity clock.
	sub2, resumed := room.JoinOrResume(tok, 1301, "断线玩家", "f_0.gif", 0)
	if !resumed || sub2.ActorID != pid {
		t.Fatalf("expected seamless resume after 90s drop, resumed=%v id=%d", resumed, sub2.ActorID)
	}
	room.Disconnect(sub2)

	// Step remaining 1111s (total 1201s since join/last input) -> executed with death32, actor kept, token invalidated.
	for i := 0; i < 1111*TickRate; i++ {
		room.Step()
	}
	a, ok := room.Sim.GetActorCopy(pid)
	if !ok || a.Alive || a.Player.DeathStateCode != 32 {
		t.Fatalf("expected disconnected player executed with state=32 and kept in actors, got ok=%v actor=%+v", ok, a)
	}
	st := room.ResolveSession(1301, tok)
	if !st.Active || st.Status != ParticipationEliminated || st.CanRejoin || !st.CanViewReport {
		t.Fatalf("expected eliminated reportable session after AFK execution, got %+v", st)
	}
	rep, found := room.BuildPlayerReport(1301, tok)
	if !found || rep == nil || rep.Report == nil || rep.Report.StateCode != 32 {
		t.Fatalf("expected death32 report available for AFK-executed player, got found=%v rep=%+v", found, rep)
	}
	if ms := room.Sim.MatchSnapshot(); ms.ValidPlayers != 1 || ms.DeadPlayers != 1 {
		t.Fatalf("expected ValidPlayers=1 DeadPlayers=1 retained after AFK execution, got %+v", ms)
	}
}

func TestAfkExecutionInComboImmediatelyAwardsLastSurvivor(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 9706, "standard")
	stripBotsForAfkTest(w)
	w.mu.Lock()
	w.Match.RestrictSec = 3000
	w.mu.Unlock()

	p1 := w.AddPlayerWithUser(1401, "坚守者", "f_0.gif", 0)
	_ = w.AddPlayerWithUser(1402, "连斗挂机", "m_0.gif", 0)

	// Move both to safe maps before Stage 3 combo so neither dies to restriction.
	w.AdminAdvanceRestriction()
	w.AdminAdvanceRestriction()
	ms2 := w.MatchSnapshot()
	waves := ms2.NextRestrictWaves(2)
	safeMap := waves[1][0]
	w.mu.Lock()
	w.actors[p1].MapID = safeMap
	for id, a := range w.actors {
		if !a.IsBot && id != p1 {
			a.MapID = safeMap
		}
	}
	w.mu.Unlock()

	w.AdminAdvanceRestriction()
	stripBotsForAfkTest(w)
	if ms3 := w.MatchSnapshot(); ms3.Phase != MatchPhaseCombo || ms3.IsEnded() {
		t.Fatalf("expected active combo with 2 survivors, got %+v", ms3)
	}

	// Keep p1 active at 1190s while p2 remains idle until 1201s -> p2 executed -> p1 wins immediately!
	for tick := uint64(1); tick <= 1190*TickRate; tick++ {
		w.Step(tick)
	}
	w.TouchPlayerActivity(p1)
	for tick := uint64(1190*TickRate + 1); tick <= 1201*TickRate; tick++ {
		w.Step(tick)
		if w.IsEndedFast() {
			break
		}
	}
	ms := w.MatchSnapshot()
	if !ms.IsEnded() || ms.EndingType != "end2_last_survivor" || ms.WinnerName != "坚守者" {
		t.Fatalf("expected AFK execution during combo to immediately crown 坚守者, got %+v", ms)
	}
	w.mu.Lock()
	var p2Actor *Actor
	for id, a := range w.actors {
		if !a.IsBot && id != p1 {
			p2Actor = a
			break
		}
	}
	if p2Actor == nil || p2Actor.Alive || p2Actor.Player.DeathStateCode != 32 {
		w.mu.Unlock()
		t.Fatalf("expected p2 executed with DeathStateCode=32, got %+v", p2Actor)
	}
	w.mu.Unlock()
}

func TestLegacyDynamicDeathComboAndQuickEmptyEnd4AndAliveAfkState(t *testing.T) {
	gd := loadInternalTestData(t)

	// 1. Legacy dynamic death combo: 160 -> comboupdate(180), 180 -> combo! (2 alive keeps combo active.)
	ws := NewSimWorldWithMode(gd, 9707, "standard")
	ws.AddPlayerWithUser(1501, "观察者", "f_0.gif", 0)
	ws.AddPlayerWithUser(1511, "观察者乙", "m_0.gif", 0)
	ws.mu.Lock()
	ws.Match.TotalDeaths = 160
	ws.evaluateMatchLifecycleLocked()
	if ws.Match.Phase != MatchPhaseActive || ws.Match.ComboDeathThreshold != 180 {
		ws.mu.Unlock()
		t.Fatalf("expected comboupdate to 180 at 160 deaths (1 valid), got phase=%s thresh=%d",
			ws.Match.Phase, ws.Match.ComboDeathThreshold)
	}
	ws.Match.TotalDeaths = 180
	ws.evaluateMatchLifecycleLocked()
	if ws.Match.Phase != MatchPhaseCombo {
		ws.mu.Unlock()
		t.Fatalf("expected combo triggered at 180 deaths (1 valid), got phase=%s", ws.Match.Phase)
	}
	ws.mu.Unlock()

	// 2. Quick empty room ends with end4_no_participants at Stage 2.
	wq := NewSimWorldWithMode(gd, 9708, "quick")
	wq.AdminAdvanceRestriction()
	if ms := wq.MatchSnapshot(); ms.IsEnded() {
		t.Fatalf("empty quick room should wait until Stage 2 before end4, got %+v", ms)
	}
	wq.AdminAdvanceRestriction()
	if ms := wq.MatchSnapshot(); !ms.IsEnded() || ms.EndingType != "end4_no_participants" || ms.WinMode != 4 {
		t.Fatalf("expected empty quick room to trigger end4_no_participants at Stage 2, got %+v", ms)
	}

	// 3. alive.go reports "away" when AwayInLobby=true (even though Disconnected=true) and ListPlayerActors exposes IdleSec/AfkRemainingSec.
	wAlive := NewSimWorldWithMode(gd, 9709, "standard")
	wAlive.mu.Lock()
	wAlive.Match.RestrictSec = 3000
	wAlive.mu.Unlock()
	pid := wAlive.AddPlayerWithUser(1502, "大厅暂离", "m_0.gif", 0)
	wAlive.MarkPlayerAwayInLobby(pid)
	for tick := uint64(1); tick <= 120*TickRate; tick++ {
		wAlive.Step(tick)
	}
	snap := wAlive.ExportRoomAlive(RoomSummary{ID: "room-1"}, "all")
	if len(snap.Players) != 1 || snap.Players[0].AfkState != "away" {
		t.Fatalf("expected alive AfkState=away for lobby-away player, got %+v", snap.Players)
	}
	actors := wAlive.ListPlayerActors()
	if len(actors) != 1 || !actors[0].AwayInLobby || actors[0].IdleSec < 119 || actors[0].AfkRemainingSec <= 1070 || actors[0].AfkRemainingSec > 1085 {
		t.Fatalf("unexpected ListPlayerActors AFK monitoring payload: %+v", actors)
	}
}
