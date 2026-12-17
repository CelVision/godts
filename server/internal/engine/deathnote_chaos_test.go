package engine

import (
	"testing"

	"dts2d/internal/config"
)

func TestJudgeDeathNoteTableDriven(t *testing.T) {
	cands := []DeathNoteCandidate{
		{ActorID: 2, UserID: 202, Name: "VictimA", Gender: "f", Avatar: "f_3.gif", TeamID: "T2", Alive: true},
		{ActorID: 3, UserID: 203, Name: "TeammateB", Gender: "m", Avatar: "m_5.gif", TeamID: "T1", Alive: true},
		{ActorID: 4, UserID: 204, Name: "DeadGuy", Gender: "m", Avatar: "m_1.gif", TeamID: "", Alive: false, Eliminated: true},
	}

	cases := []struct {
		name        string
		in          DeathNoteJudgeInput
		wantOutcome string
		wantConsume bool
		wantTarget  uint64
		wantCause   string
	}{
		{
			name: "empty target rejected",
			in: DeathNoteJudgeInput{
				NoteOriginName: "■DeathNote■", ActorID: 1, ActorName: "Light", ActorTeamID: "T1",
				TargetName: "  ", TargetGender: "f", TargetAvatar: "f_3.gif", Candidates: cands,
			},
			wantOutcome: "rejected", wantConsume: false,
		},
		{
			name: "self suicide rejected on real note",
			in: DeathNoteJudgeInput{
				NoteOriginName: "■DeathNote■", ActorID: 1, ActorName: "Light", ActorTeamID: "T1",
				TargetName: "Light", TargetGender: "m", TargetAvatar: "m_0.gif", Candidates: cands,
			},
			wantOutcome: "rejected", wantConsume: false,
		},
		{
			name: "teammate kill rejected",
			in: DeathNoteJudgeInput{
				NoteOriginName: "■DeathNote■", ActorID: 1, ActorName: "Light", ActorTeamID: "T1",
				TargetName: "TeammateB", TargetGender: "m", TargetAvatar: "m_5.gif", Candidates: cands,
			},
			wantOutcome: "rejected", wantConsume: false,
		},
		{
			name: "exact match kills with default cause",
			in: DeathNoteJudgeInput{
				NoteOriginName: "■DeathNote■", ActorID: 1, ActorName: "Light", ActorTeamID: "T1",
				TargetName: "VictimA", TargetGender: "f", TargetAvatar: "3", Candidates: cands,
			},
			wantOutcome: "kill", wantConsume: true, wantTarget: 2, wantCause: "心脏麻痹",
		},
		{
			name: "wrong avatar fizzles and consumes note",
			in: DeathNoteJudgeInput{
				NoteOriginName: "■DeathNote■", ActorID: 1, ActorName: "Light", ActorTeamID: "T1",
				TargetName: "VictimA", TargetGender: "f", TargetAvatar: "f_4.gif", Candidates: cands,
			},
			wantOutcome: "fizzle", wantConsume: true,
		},
		{
			name: "wrong gender fizzles",
			in: DeathNoteJudgeInput{
				NoteOriginName: "■DeathNote■", ActorID: 1, ActorName: "Light", ActorTeamID: "T1",
				TargetName: "VictimA", TargetGender: "m", TargetAvatar: "f_3.gif", Candidates: cands,
			},
			wantOutcome: "fizzle", wantConsume: true,
		},
		{
			name: "dead target fizzles",
			in: DeathNoteJudgeInput{
				NoteOriginName: "■DeathNote■", ActorID: 1, ActorName: "Light", ActorTeamID: "T1",
				TargetName: "DeadGuy", TargetGender: "m", TargetAvatar: "m_1.gif", Candidates: cands,
			},
			wantOutcome: "fizzle", wantConsume: true,
		},
		{
			name: "fake note backfires even on self or bogus name",
			in: DeathNoteJudgeInput{
				NoteOriginName: "四面亲手制作的■DeathNote■", ActorID: 1, ActorName: "Light", ActorTeamID: "T1",
				TargetName: "Anyone", TargetGender: "f", TargetAvatar: "f_0.gif", Candidates: cands,
			},
			wantOutcome: "backfire", wantConsume: true, wantCause: "使用了天然呆四面的假冒伪劣■DeathNote■",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := JudgeDeathNote(tc.in)
			if got.Outcome != tc.wantOutcome || got.ConsumeNote != tc.wantConsume || got.TargetActorID != tc.wantTarget {
				t.Fatalf("got %+v, want outcome=%s consume=%v target=%d", got, tc.wantOutcome, tc.wantConsume, tc.wantTarget)
			}
			if tc.wantCause != "" && got.DeathCause != tc.wantCause {
				t.Fatalf("cause got %q, want %q", got.DeathCause, tc.wantCause)
			}
		})
	}
}

func TestDeathNoteEngineKillFakeAndAchievements(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 9401, "standard")

	var events []GameEvent
	w.SetEventSink(func(ev GameEvent) { events = append(events, ev) })

	p1 := w.AddPlayerWithUser(401, "Kira", "m_2.gif", 0)
	p2 := w.AddPlayerWithUser(402, "TargetL", "f_7.gif", 0)
	w.mu.Lock()
	w.actors[p1].Player.Gender = "m"
	w.actors[p2].Player.Gender = "f"
	w.actors[p2].RP = 120
	noteSlot := putSpecInBagForTest(w.actors[p1], gd.NewItemOrFallback("itm_y_deathnote_1c0a8c7f", config.ItemSpec{
		Name: "■DeathNote■", Kind: "Y", Effect: 1, Stack: 1, Flags: []string{"z"},
	}))
	// Give p2 a fake note to verify backfire separately afterwards
	fakeSlot := putSpecInBagForTest(w.actors[p1], gd.NewItemOrFallback("itm_y_deathnote_113f0d55", config.ItemSpec{
		Name: "四面亲手制作的■DeathNote■", Kind: "Y", Effect: 1, Stack: 1, Flags: []string{"z"},
	}))
	w.mu.Unlock()

	// Wrong avatar fizzles and burns the real note, leave another real note first to test fizzle vs kill
	w.mu.Lock()
	fizzleSlot := putSpecInBagForTest(w.actors[p1], gd.NewItemOrFallback("itm_y_deathnote_f4431d89", config.ItemSpec{
		Name: "■DeathNote■", Kind: "Y", Effect: 1, Stack: 1,
	}))
	w.mu.Unlock()
	w.UseDeathNote(p1, fizzleSlot, "TargetL", "f", "f_1.gif", "交通事故")

	w.mu.Lock()
	if !w.actors[p2].Alive {
		t.Fatalf("wrong avatar must not kill target")
	}
	if ptr, exists := w.bagSlotPtrLocked(w.actors[p1], fizzleSlot); exists && ptr.Name != "" {
		t.Fatalf("fizzled note must be consumed, got %+v", *ptr)
	}
	w.mu.Unlock()

	// Exact match kills across maps & emits deathnote GameEventPlayerKill + RP gain
	w.UseDeathNote(p1, noteSlot, "TargetL", "f", "f_7.gif", "突然静止")

	w.mu.Lock()
	if w.actors[p2].Alive || !w.actors[p2].Player.Eliminated {
		t.Fatalf("exact match must kill target p2")
	}
	if w.actors[p1].Kills != 1 {
		t.Fatalf("expected Kira Kills=1, got %d", w.actors[p1].Kills)
	}
	if w.actors[p1].RP != 120 {
		t.Fatalf("expected Kira RP=max(80,120)=120, got %d", w.actors[p1].RP)
	}
	if ptr, exists := w.bagSlotPtrLocked(w.actors[p1], noteSlot); exists && ptr.Name != "" {
		t.Fatalf("used DeathNote must be consumed, got %+v", *ptr)
	}
	w.mu.Unlock()

	foundDN := false
	for _, ev := range events {
		if ev.Type == GameEventPlayerKill && ev.KillCause == "deathnote" && ev.UserID == 401 && ev.TargetUserID == 402 {
			foundDN = true
		}
	}
	if !foundDN {
		t.Fatalf("expected GameEventPlayerKill{KillCause:deathnote}, got %+v", events)
	}

	// Fake DeathNote backfires on user
	p3 := w.AddPlayerWithUser(403, "Bystander", "m_1.gif", 0)
	_ = p3
	w.UseDeathNote(p1, fakeSlot, "Bystander", "m", "m_1.gif", "任意")
	w.mu.Lock()
	aliveP1 := w.actors[p1].Alive
	w.mu.Unlock()
	if aliveP1 {
		t.Fatalf("fake DeathNote must kill user p1")
	}
}

func TestJudgeRPAndChaosTableDriven(t *testing.T) {
	if got := JudgeKillRPDelta(true, 999); got != 20 {
		t.Fatalf("NPC kill RP got %d, want 20", got)
	}
	if got := JudgeKillRPDelta(false, 10); got != 80 {
		t.Fatalf("low-RP player kill got %d, want 80", got)
	}
	if got := JudgeKillRPDelta(false, 350); got != 350 {
		t.Fatalf("high-RP player kill got %d, want 350", got)
	}
	if got := ApplyRPDelta(-80, -50); got != MinActorRP {
		t.Fatalf("RP floor got %d, want %d", got, MinActorRP)
	}

	c1 := JudgeChaosEval(ChaosEvalInput{SS: 600, Kills: 10, RP: 100, BaseAtt: 100, BaseDef: 50, ClubID: 1, HasBlackHairpin: true})
	if !c1.Terra || !c1.Aqua || !c1.Ventus || c1.Karma != 1050 || c1.DirectGameOver {
		t.Fatalf("unexpected chaos pass eval: %+v", c1)
	}

	c2 := JudgeChaosEval(ChaosEvalInput{SS: 600, Kills: 10, RP: 100, BaseAtt: 100, BaseDef: 50, ClubID: 20, HasBlackHairpin: true})
	if !c2.DirectGameOver {
		t.Fatalf("club 20 passing all three should DirectGameOver: %+v", c2)
	}

	c3 := JudgeChaosEval(ChaosEvalInput{SS: 100, Kills: 20, RP: 200, BaseAtt: 50, BaseDef: 50, ClubID: 20, HasBlackHairpin: false})
	if c3.AnyPassed || c3.DirectGameOver {
		t.Fatalf("expected all trials failed: %+v", c3)
	}

	if JudgeGameOverEndingAllowed("quick") {
		t.Fatalf("quick room must disallow end7")
	}
	if !JudgeGameOverEndingAllowed("standard") || !JudgeGameOverEndingAllowed("demo") {
		t.Fatalf("standard and demo must allow end7")
	}
}

func TestChaosEnd7FullChainAndRPHooks(t *testing.T) {
	gd := loadInternalTestData(t)

	// 1. Standard room allows full CHAOS -> 3 cards -> hidden recipe -> 『G.A.M.E.O.V.E.R』 -> end7
	w := NewSimWorldWithMode(gd, 9402, "standard")
	var events []GameEvent
	w.SetEventSink(func(ev GameEvent) { events = append(events, ev) })

	p1 := w.AddPlayerWithUser(501, "End7Hero", "f_0.gif", 0)
	_ = w.AddPlayerWithUser(502, "Witness", "m_0.gif", 0)

	w.mu.Lock()
	a1 := w.actors[p1]
	a1.SS = 620
	a1.MaxSS = 620
	a1.Kills = 2
	a1.RP = 100
	// Craft and poison should adjust RP via ApplyRPDelta
	a1.RP = ApplyRPDelta(a1.RP, JudgeKillRPDelta(true, 0)) // +20 => 120
	if a1.RP != 120 {
		w.mu.Unlock()
		t.Fatalf("expected RP 120, got %d", a1.RP)
	}
	chaosSlot := putSpecInBagForTest(a1, gd.NewItemOrFallback("itm_y_c_h_a_o_s_e52fb214", config.ItemSpec{
		Name: "『C.H.A.O.S』", Kind: "Y", Effect: 1, Stack: 1,
	}))
	_ = putSpecInBagForTest(a1, gd.NewItemOrFallback("itm_x_de47e189", config.ItemSpec{
		Name: "黑色发卡", Kind: "X", Effect: 1, Stack: 1,
	}))
	_ = putSpecInBagForTest(a1, config.ItemSpec{Name: "占位垃圾", Kind: "HH", Effect: 10, Stack: 1})
	w.mu.Unlock()

	// Activate 『C.H.A.O.S』 -> bag cleared and 3 trial cards placed in slots 2..4
	w.UseBagSlotWithTarget(p1, chaosSlot, 0, "")

	w.mu.Lock()
	var cardSlots []int
	for i := 0; i < len(a1.Inventory); i++ {
		if a1.Inventory[i].Name != "" {
			cardSlots = append(cardSlots, i+2)
		}
	}
	if len(cardSlots) != 3 {
		w.mu.Unlock()
		t.Fatalf("expected 3 trial cards after C.H.A.O.S, got slots=%v inv=%+v", cardSlots, a1.Inventory)
	}
	w.mu.Unlock()

	// Combine the 3 trial cards via real recipe -> 『G.A.M.E.O.V.E.R』 (and craft RP -30)
	w.CraftMix(p1, cardSlots, "", "")

	w.mu.Lock()
	if a1.RP != 90 {
		w.mu.Unlock()
		t.Fatalf("expected craft RP -30 -> 90, got %d", a1.RP)
	}
	goSlot := 0
	for i := 0; i < len(a1.Inventory); i++ {
		if a1.Inventory[i].Name == "『G.A.M.E.O.V.E.R』" {
			goSlot = i + 2
			break
		}
	}
	w.mu.Unlock()
	if goSlot == 0 {
		t.Fatalf("expected 『G.A.M.E.O.V.E.R』 crafted from the 3 cards")
	}

	// Activate 『G.A.M.E.O.V.E.R』 -> concludes with end7_chaos_dissolve
	w.UseBagSlotWithTarget(p1, goSlot, 0, "")

	ms := w.MatchSnapshot()
	if !ms.IsEnded() || ms.EndingType != "end7_chaos_dissolve" || ms.WinMode != 7 {
		t.Fatalf("expected end7_chaos_dissolve (WinMode=7), got %+v", ms)
	}
	snap1, _, ok1 := w.BuildSnapshotFor(1, p1)
	if !ok1 || snap1.Ending == nil || !snap1.Ending.IsWinner || len(snap1.Ending.Pages) != 10 {
		t.Fatalf("expected 10-act end7_winner story pages for p1, got %+v", snap1.Ending)
	}
	if snap1.Ending.Pages[0].Effect != "origin_wordcloud" || len(snap1.Ending.Pages[0].WordCloud) != 16 {
		t.Fatalf("expected Act 1 origin_wordcloud with 16 terms, got %+v", snap1.Ending.Pages[0])
	}
	if snap1.Ending.Pages[6].Image != "/img/story/story_ne1.jpg" {
		t.Fatalf("expected Act 7 Miracle Campfire CG /img/story/story_ne1.jpg, got %q", snap1.Ending.Pages[6].Image)
	}
	// Non-winner receives end7_other monologue
	var p2 uint64
	for id, act := range w.actors {
		if id != p1 && act != nil && !act.IsBot {
			p2 = id
			break
		}
	}
	snap2, _, ok2 := w.BuildSnapshotFor(1, p2)
	if !ok2 || snap2.Ending == nil || snap2.Ending.IsWinner || len(snap2.Ending.Pages) == 0 {
		t.Fatalf("expected end7_other pages for non-winner p2, got %+v", snap2.Ending)
	}

	// 2. Quick room refuses 『G.A.M.E.O.V.E.R』 without consuming it
	wq := NewSimWorldWithMode(gd, 9403, "quick")
	qp := wq.AddPlayerWithUser(601, "QuickTester", "f_0.gif", 0)
	wq.mu.Lock()
	qgoSlot := putSpecInBagForTest(wq.actors[qp], gd.NewItemOrFallback("itm_y_g_a_m_e_o_v_e_r_8609dba7", config.ItemSpec{
		Name: "『G.A.M.E.O.V.E.R』", Kind: "Y", Effect: 1, Stack: 1, Flags: []string{"v"},
	}))
	wq.mu.Unlock()
	wq.UseBagSlotWithTarget(qp, qgoSlot, 0, "")
	if msq := wq.MatchSnapshot(); msq.IsEnded() {
		t.Fatalf("quick room must refuse end7 trigger")
	}
	wq.mu.Lock()
	if wq.actors[qp].Inventory[qgoSlot-2].Name != "『G.A.M.E.O.V.E.R』" {
		wq.mu.Unlock()
		t.Fatalf("quick room refusal must not consume 『G.A.M.E.O.V.E.R』")
	}
	wq.mu.Unlock()
}
