package lobby_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/lobby"
	"dts2d/internal/protocol"
	"dts2d/internal/store"
)

func TestAccountSessionDuplicateEntryLockAndReportFlow(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	repo, err := store.OpenSQLite(ctx, filepath.Join(t.TempDir(), "sess_reentry.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer repo.Close()

	rooms := engine.NewRoomManager(ctx, gd, repo)
	srv := lobby.NewServer(gd, repo, rooms, "", "")
	defer srv.Close()
	h := srv.Routes()
	ts := httptest.NewServer(h)
	defer ts.Close()

	// Register User A & User B
	regA := doJSONReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]any{"username": "player_a", "password": "password123"})
	regB := doJSONReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]any{"username": "player_b", "password": "password123"})
	if regA.Code != http.StatusCreated || regB.Code != http.StatusCreated {
		t.Fatalf("register failed: A=%d B=%d", regA.Code, regB.Code)
	}
	var authA, authB struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(regA.Body.Bytes(), &authA)
	_ = json.Unmarshal(regB.Body.Bytes(), &authB)

	// 1. User A enters room-1 via WS with JWT token.
	wsBase := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws?roomId=room-1"
	c1, _, err := websocket.Dial(ctx, wsBase+"&token="+authA.Token+"&name=AliceA", nil)
	if err != nil {
		t.Fatalf("ws dial A1 failed: %v", err)
	}
	actorA1, tokA, resumedA1 := readWelcomeMsg(ctx, t, c1)
	if resumedA1 || tokA == "" {
		t.Fatalf("expected fresh entry for A, got resumed=%v tok=%q", resumedA1, tokA)
	}

	// Detach to lobby and verify GET /api/session/my-rooms reports status="alive" even WITHOUT passing roomTokens!
	detachEnv, _ := json.Marshal(map[string]any{"type": "detach_to_lobby"})
	_ = c1.Write(ctx, websocket.MessageText, detachEnv)
	_ = c1.Close(websocket.StatusNormalClosure, "lobby")
	time.Sleep(80 * time.Millisecond)

	myRec := doJSONReq(t, h, http.MethodGet, "/api/session/my-rooms", authA.Token, nil)
	if myRec.Code != http.StatusOK {
		t.Fatalf("GET /api/session/my-rooms failed: %d %s", myRec.Code, myRec.Body.String())
	}
	var myBody protocol.MyRoomSessionsResponse[engine.SessionStatusInfo]
	_ = json.Unmarshal(myRec.Body.Bytes(), &myBody)
	if myBody.Primary == nil || myBody.Primary.Status != engine.ParticipationAlive || !myBody.Primary.CanRejoin || myBody.Primary.SessionToken != tokA {
		t.Fatalf("unexpected my-rooms payload for alive A: %+v", myBody)
	}

	// 2. Duplicate entry-prepare WITHOUT sessionToken MUST fail with 409 already_in_match.
	prepDup := doJSONReq(t, h, http.MethodPost, "/api/rooms/room-1/entry-prepare", authA.Token, map[string]any{})
	if prepDup.Code != http.StatusConflict {
		t.Fatalf("expected 409 on duplicate entry-prepare for A, got %d %s", prepDup.Code, prepDup.Body.String())
	}
	var dupBody protocol.EntryClosedResponse[engine.RoomSummary]
	_ = json.Unmarshal(prepDup.Body.Bytes(), &dupBody)
	if dupBody.Code != "already_in_match" || !dupBody.CanRejoin {
		t.Fatalf("unexpected duplicate entry-prepare body: %+v", dupBody)
	}

	// Reconnecting to /ws with ONLY JWT (no sessionToken) MUST resume actorA1 without spawning a duplicate.
	c2, _, err := websocket.Dial(ctx, wsBase+"&token="+authA.Token+"&name=AliceDup", nil)
	if err != nil {
		t.Fatalf("ws dial A2 failed: %v", err)
	}
	actorA2, tokA2, resumedA2 := readWelcomeMsg(ctx, t, c2)
	if !resumedA2 || actorA2 != actorA1 || tokA2 != tokA {
		t.Fatalf("expected resume same actor (%d/%q), got (%d/%q resumed=%v)", actorA1, tokA, actorA2, tokA2, resumedA2)
	}
	_ = c2.CloseNow()
	rm, _ := rooms.GetRoom("room-1")
	if ms := rm.Sim.MatchSnapshot(); ms.ValidPlayers != 1 {
		t.Fatalf("expected ValidPlayers=1 (no duplicate actor), got %+v", ms)
	}

	// 3. User B trying to reuse User A's sessionToken MUST NOT hijack User A's actor.
	cB, _, err := websocket.Dial(ctx, wsBase+"&token="+authB.Token+"&sessionToken="+tokA+"&name=BobB", nil)
	if err != nil {
		t.Fatalf("ws dial B failed: %v", err)
	}
	actorB, tokB, resumedB := readWelcomeMsg(ctx, t, cB)
	if resumedB || actorB == actorA1 || tokB == tokA {
		t.Fatalf("expected User B isolated from User A token, got actorB=%d resumed=%v tokB=%q", actorB, resumedB, tokB)
	}
	_ = cB.CloseNow()

	// 4. Mark User A escaped via 【E.S.C.A.P.E】 and verify status="escaped", entry-prepare=409, my-report=200 kind="escape".
	var escTID string
	if tmpls := gd.TemplatesByName["【E.S.C.A.P.E】"]; len(tmpls) > 0 {
		escTID = tmpls[0].TemplateID
	}
	if escTID == "" {
		t.Fatalf("missing 【E.S.C.A.P.E】 template in items catalog")
	}
	_, loc, err := rm.Sim.AdminGrantItem(actorA1, escTID, nil, nil, nil)
	if err != nil || !strings.HasPrefix(loc, "bag:") {
		t.Fatalf("AdminGrantItem escape failed: loc=%q err=%v", loc, err)
	}
	slotNum := int(loc[4] - '0')
	rm.Sim.UseBagSlot(actorA1, slotNum)

	myEsc := doJSONReq(t, h, http.MethodGet, "/api/session/my-rooms", authA.Token, nil)
	var escBody protocol.MyRoomSessionsResponse[engine.SessionStatusInfo]
	_ = json.Unmarshal(myEsc.Body.Bytes(), &escBody)
	if escBody.Primary == nil || escBody.Primary.Status != engine.ParticipationEscaped || escBody.Primary.CanRejoin || !escBody.Primary.CanViewReport {
		t.Fatalf("expected escaped reportable status for A, got %+v", escBody)
	}
	prepEsc := doJSONReq(t, h, http.MethodPost, "/api/rooms/room-1/entry-prepare", authA.Token, map[string]any{})
	if prepEsc.Code != http.StatusConflict {
		t.Fatalf("expected 409 for escaped A on entry-prepare, got %d %s", prepEsc.Code, prepEsc.Body.String())
	}
	repRec := doJSONReq(t, h, http.MethodGet, "/api/rooms/room-1/my-report", authA.Token, nil)
	if repRec.Code != http.StatusOK {
		t.Fatalf("GET /api/rooms/room-1/my-report failed: %d %s", repRec.Code, repRec.Body.String())
	}
	var repBody engine.PlayerRoomReport
	_ = json.Unmarshal(repRec.Body.Bytes(), &repBody)
	if repBody.Status != engine.ParticipationEscaped || repBody.Report == nil || repBody.Report.Kind != "escape" {
		t.Fatalf("unexpected escape report payload: %+v", repBody)
	}

	// 5. After resetting room to fresh round, User A status clears to none and can enter again!
	rm.CloseAllSubscribers()
	rm.Sim.AdminResetMatchFresh()
	myFresh := doJSONReq(t, h, http.MethodGet, "/api/session/my-rooms", authA.Token, nil)
	var freshBody protocol.MyRoomSessionsResponse[engine.SessionStatusInfo]
	_ = json.Unmarshal(myFresh.Body.Bytes(), &freshBody)
	if len(freshBody.Sessions) != 0 || freshBody.Primary != nil {
		t.Fatalf("expected empty sessions after fresh round reset, got %+v", freshBody)
	}
}
