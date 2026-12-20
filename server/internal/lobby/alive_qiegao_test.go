package lobby_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"dts2d/internal/engine"
	"dts2d/internal/lobby"
	"dts2d/internal/protocol"
)

func TestAliveQiegaoPureJudges(t *testing.T) {
	t.Run("JudgeAliveQiegaoAllowed", func(t *testing.T) {
		okStd, _ := lobby.JudgeAliveQiegaoAllowed(engine.RoomSummary{Mode: "standard", Permanent: true})
		if !okStd {
			t.Fatal("expected standard permanent room allowed")
		}
		okQuick, msgQuick := lobby.JudgeAliveQiegaoAllowed(engine.RoomSummary{Mode: "quick", Permanent: false})
		if okQuick || msgQuick == "" {
			t.Fatalf("expected quick room rejected, got ok=%v msg=%q", okQuick, msgQuick)
		}
	})

	t.Run("JudgeGambleOdds", func(t *testing.T) {
		if got := lobby.JudgeGambleOdds(0); got != 5.0 {
			t.Fatalf("0s expected 5.0, got %v", got)
		}
		if got := lobby.JudgeGambleOdds(180); got != 5.0 {
			t.Fatalf("180s expected 5.0, got %v", got)
		}
		if got := lobby.JudgeGambleOdds(390); got != 3.25 {
			t.Fatalf("390s midpoint expected 3.25, got %v", got)
		}
		if got := lobby.JudgeGambleOdds(600); got != 1.5 {
			t.Fatalf("600s expected 1.5, got %v", got)
		}
		if got := lobby.JudgeGambleOdds(1200); got != 1.5 {
			t.Fatalf("1200s expected 1.5 floor, got %v", got)
		}
	})

	t.Run("JudgeGambleBet", func(t *testing.T) {
		base := lobby.GambleBetJudgeInput{
			Allowed:       true,
			EntryOpen:     true,
			BettorUserID:  1,
			TargetUserID:  2,
			TargetActorID: 100,
			Amount:        50,
		}
		if _, msg := lobby.JudgeGambleBet(base); msg != "" {
			t.Fatalf("expected valid bet accepted, got %q", msg)
		}

		// Self bet rejected
		self := base
		self.TargetUserID = 1
		if _, msg := lobby.JudgeGambleBet(self); msg == "" {
			t.Fatal("expected self bet rejected")
		}

		// Repeat bet on different target rejected; same target allowed
		switchTgt := base
		switchTgt.ExistingTarget = 999
		if _, msg := lobby.JudgeGambleBet(switchTgt); msg == "" {
			t.Fatal("expected switching bet target rejected")
		}
		sameTgt := base
		sameTgt.ExistingTarget = 100
		sameTgt.UserTotalStake = 950
		if _, msg := lobby.JudgeGambleBet(sameTgt); msg != "" {
			t.Fatalf("expected same target up to 1000 allowed, got %q", msg)
		}
		overUserCap := sameTgt
		overUserCap.Amount = 51
		if _, msg := lobby.JudgeGambleBet(overUserCap); msg == "" {
			t.Fatal("expected exceeding 1000 user stake cap rejected")
		}

		// High pool (>= 8000) tightens per-bet cap to 50
		highPoolOK := base
		highPoolOK.PoolTotal = 8000
		highPoolOK.Amount = 50
		if capVal, msg := lobby.JudgeGambleBet(highPoolOK); msg != "" || capVal != 50 {
			t.Fatalf("expected 50 bet allowed with cap=50 at 8000 pool, got cap=%d msg=%q", capVal, msg)
		}
		highPoolBad := highPoolOK
		highPoolBad.Amount = 51
		if _, msg := lobby.JudgeGambleBet(highPoolBad); msg == "" {
			t.Fatal("expected 51 bet rejected at 8000 pool")
		}
	})

	t.Run("JudgeSponsorQiegaoCost", func(t *testing.T) {
		if got := lobby.JudgeSponsorQiegaoCost(1); got != 1 {
			t.Fatalf("price 1 expected 1 qiegao, got %d", got)
		}
		if got := lobby.JudgeSponsorQiegaoCost(50); got != 1 {
			t.Fatalf("price 50 expected 1 qiegao, got %d", got)
		}
		if got := lobby.JudgeSponsorQiegaoCost(51); got != 2 {
			t.Fatalf("price 51 expected 2 qiegao, got %d", got)
		}
		if got := lobby.JudgeSponsorQiegaoCost(250); got != 5 {
			t.Fatalf("price 250 expected 5 qiegao, got %d", got)
		}
	})
}

func TestAliveGambleAndSponsorEndToEnd(t *testing.T) {
	srv, repo, rooms, bettor := setupEvalTestServer(t)
	ctx := context.Background()

	targetUser, err := repo.CreateUser(ctx, "runner_alive", "hash", "参战者乙")
	if err != nil {
		t.Fatalf("create target user: %v", err)
	}
	if _, _, err := repo.AddUserCredits(ctx, bettor.ID, 0, 500); err != nil {
		t.Fatalf("seed bettor qiegao: %v", err)
	}
	token, err := srv.Auth.SignToken(bettor)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}

	// Ensure a permanent standard room exists.
	room, ok := rooms.GetRoom("room-1")
	if !ok || room == nil {
		t.Fatal("missing default permanent room-1")
	}
	targetActorID := room.Sim.AddPlayerWithUser(targetUser.ID, targetUser.DisplayName, "m_1.gif", 2)
	bettorActorID := room.Sim.AddPlayerWithUser(bettor.ID, bettor.DisplayName, "f_0.gif", 1)
	_ = bettorActorID

	handler := srv.Routes()

	// 1. GET /api/rooms/room-1/alive includes gamble summary & sponsorOpen=true.
	reqAlive := httptest.NewRequest(http.MethodGet, "/api/rooms/room-1/alive", nil)
	reqAlive.Header.Set("Authorization", "Bearer "+token)
	recAlive := httptest.NewRecorder()
	handler.ServeHTTP(recAlive, reqAlive)
	if recAlive.Code != http.StatusOK {
		t.Fatalf("alive status=%d body=%s", recAlive.Code, recAlive.Body.String())
	}
	var aliveResp struct {
		SponsorOpen bool                        `json:"sponsorOpen"`
		Gamble      *protocol.RoomGambleSummary `json:"gamble"`
	}
	if err := json.Unmarshal(recAlive.Body.Bytes(), &aliveResp); err != nil {
		t.Fatalf("decode alive: %v", err)
	}
	if aliveResp.Gamble == nil || !aliveResp.Gamble.Allowed || !aliveResp.Gamble.Open || !aliveResp.SponsorOpen {
		t.Fatalf("expected standard room gamble & sponsor open, got sponsorOpen=%v gamble=%+v", aliveResp.SponsorOpen, aliveResp.Gamble)
	}

	// 2. Place a gamble bet on runner_alive (100 qiegao).
	betBody, _ := json.Marshal(protocol.RoomGambleRequest{TargetActorID: targetActorID, Amount: 100})
	reqBet := httptest.NewRequest(http.MethodPost, "/api/rooms/room-1/alive/gamble", bytes.NewReader(betBody))
	reqBet.Header.Set("Authorization", "Bearer "+token)
	reqBet.Header.Set("Content-Type", "application/json")
	recBet := httptest.NewRecorder()
	handler.ServeHTTP(recBet, reqBet)
	if recBet.Code != http.StatusOK {
		t.Fatalf("gamble status=%d body=%s", recBet.Code, recBet.Body.String())
	}
	var betResp protocol.RoomGambleResponse
	if err := json.Unmarshal(recBet.Body.Bytes(), &betResp); err != nil {
		t.Fatalf("decode gamble resp: %v", err)
	}
	if betResp.NewCredits2 != 400 || betResp.LockedOdds != 5.0 || betResp.Summary.TotalPool != 100 {
		t.Fatalf("unexpected gamble response: %+v", betResp)
	}

	// 3. Reject self-sponsor.
	shopIdx := -1
	for i, si := range srv.GameData.Shops.Items {
		if si.Area == 0 && si.Price > 0 {
			shopIdx = i
			break
		}
	}
	if shopIdx < 0 {
		t.Fatal("missing stage-0 priced shop item")
	}
	selfSpBody, _ := json.Marshal(protocol.RoomSponsorRequest{TargetActorID: bettorActorID, ShopIndex: shopIdx})
	reqSelfSp := httptest.NewRequest(http.MethodPost, "/api/rooms/room-1/alive/sponsor", bytes.NewReader(selfSpBody))
	reqSelfSp.Header.Set("Authorization", "Bearer "+token)
	recSelfSp := httptest.NewRecorder()
	handler.ServeHTTP(recSelfSp, reqSelfSp)
	if recSelfSp.Code != http.StatusBadRequest {
		t.Fatalf("expected self sponsor rejected 400, got %d body=%s", recSelfSp.Code, recSelfSp.Body.String())
	}

	// 4. Dispatch valid sponsored courier for runner_alive.
	spBody, _ := json.Marshal(protocol.RoomSponsorRequest{TargetActorID: targetActorID, ShopIndex: shopIdx})
	reqSp := httptest.NewRequest(http.MethodPost, "/api/rooms/room-1/alive/sponsor", bytes.NewReader(spBody))
	reqSp.Header.Set("Authorization", "Bearer "+token)
	recSp := httptest.NewRecorder()
	handler.ServeHTTP(recSp, reqSp)
	if recSp.Code != http.StatusOK {
		t.Fatalf("sponsor status=%d body=%s", recSp.Code, recSp.Body.String())
	}
	var spResp protocol.RoomSponsorResponse
	if err := json.Unmarshal(recSp.Body.Bytes(), &spResp); err != nil {
		t.Fatalf("decode sponsor resp: %v", err)
	}
	expectedCost := lobby.JudgeSponsorQiegaoCost(srv.GameData.Shops.Items[shopIdx].Price)
	if spResp.CostQiegao != expectedCost || spResp.NewCredits2 != 400-expectedCost {
		t.Fatalf("unexpected sponsor response: %+v (want cost=%d)", spResp, expectedCost)
	}

	// Verify T99 courier spawned.
	foundCourier := false
	for _, b := range room.Sim.AllBotsSummary() {
		if b.NpcType == 99 {
			foundCourier = true
			break
		}
	}
	if !foundCourier {
		t.Fatal("expected T99 courier spawned after sponsor request")
	}

	// 5. Duplicate concurrent courier rejected AND qiegao refunded cleanly.
	reqSpDup := httptest.NewRequest(http.MethodPost, "/api/rooms/room-1/alive/sponsor", bytes.NewReader(spBody))
	reqSpDup.Header.Set("Authorization", "Bearer "+token)
	recSpDup := httptest.NewRecorder()
	handler.ServeHTTP(recSpDup, reqSpDup)
	if recSpDup.Code != http.StatusBadRequest || !strings.Contains(recSpDup.Body.String(), "搬运工") {
		t.Fatalf("expected duplicate courier rejected 400, got %d body=%s", recSpDup.Code, recSpDup.Body.String())
	}
	afterDup, _ := repo.GetUserByID(ctx, bettor.ID)
	if afterDup.Credits2 != spResp.NewCredits2 {
		t.Fatalf("expected refunded balance %d after duplicate courier rejection, got %d", spResp.NewCredits2, afterDup.Credits2)
	}

	// 6. Settle match win -> pays 100 * 5.0 = 500 qiegao once (idempotent on duplicate event).
	endEv := engine.GameEvent{
		Type:       engine.GameEventMatchEnd,
		RoomID:     "room-1",
		RoomMode:   "standard",
		EndingType: "end2_last_survivor",
		Participants: []engine.MatchEndParticipant{
			{ActorID: targetActorID, UserID: targetUser.ID, Name: targetUser.DisplayName, IsWinner: true},
		},
	}
	srv.AliveQiegao.SettleMatchGamble(ctx, endEv)
	srv.AliveQiegao.SettleMatchGamble(ctx, endEv) // duplicate must be no-op

	settledUser, _ := repo.GetUserByID(ctx, bettor.ID)
	wantSettled := spResp.NewCredits2 + 500
	if settledUser.Credits2 != wantSettled {
		t.Fatalf("expected settled credits2=%d, got %d", wantSettled, settledUser.Credits2)
	}

	logs, err := repo.ListUserRewardLogs(ctx, bettor.ID, 20)
	if err != nil {
		t.Fatalf("list reward logs: %v", err)
	}
	sawBet, sawPayout, sawSponsor, sawRefund := false, false, false, false
	for _, lg := range logs {
		switch lg.Kind {
		case "alive_gamble_bet":
			sawBet = true
		case "alive_gamble_payout":
			sawPayout = true
		case "alive_sponsor":
			sawSponsor = true
		case "alive_sponsor_refund":
			sawRefund = true
		}
	}
	if !sawBet || !sawPayout || !sawSponsor || !sawRefund {
		t.Fatalf("expected all 4 reward log kinds present (bet=%v payout=%v sponsor=%v refund=%v), logs=%+v",
			sawBet, sawPayout, sawSponsor, sawRefund, logs)
	}

	// 7. end6_gm_abort refunds exact principal and logs alive_gamble_refund.
	betBody2, _ := json.Marshal(protocol.RoomGambleRequest{TargetActorID: targetActorID, Amount: 40})
	reqBet2 := httptest.NewRequest(http.MethodPost, "/api/rooms/room-1/alive/gamble", bytes.NewReader(betBody2))
	reqBet2.Header.Set("Authorization", "Bearer "+token)
	reqBet2.Header.Set("Content-Type", "application/json")
	recBet2 := httptest.NewRecorder()
	handler.ServeHTTP(recBet2, reqBet2)
	if recBet2.Code != http.StatusOK {
		t.Fatalf("gamble abort setup status=%d body=%s", recBet2.Code, recBet2.Body.String())
	}
	abortEv := engine.GameEvent{
		Type:       engine.GameEventMatchEnd,
		RoomID:     "room-1",
		RoomMode:   "standard",
		EndingType: "end6_gm_abort",
	}
	srv.AliveQiegao.SettleMatchGamble(ctx, abortEv)
	srv.AliveQiegao.SettleMatchGamble(ctx, abortEv) // duplicate must be no-op

	afterAbort, _ := repo.GetUserByID(ctx, bettor.ID)
	if afterAbort.Credits2 != settledUser.Credits2 {
		t.Fatalf("expected abort refund to restore credits2=%d, got %d", settledUser.Credits2, afterAbort.Credits2)
	}
	logs2, err := repo.ListUserRewardLogs(ctx, bettor.ID, 30)
	if err != nil {
		t.Fatalf("list reward logs after abort: %v", err)
	}
	sawGambleRefund := false
	for _, lg := range logs2 {
		if lg.Kind == "alive_gamble_refund" && lg.DeltaCredits2 == 40 {
			sawGambleRefund = true
			break
		}
	}
	if !sawGambleRefund {
		t.Fatalf("expected alive_gamble_refund (+40) in user_reward_logs, got %+v", logs2)
	}
}
