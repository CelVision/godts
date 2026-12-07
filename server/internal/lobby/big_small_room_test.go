package lobby_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/coder/websocket"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/lobby"
	"dts2d/internal/store"
)

func TestPermanentBigRoomAutoRestartAndSmallRoomAutoDestroy(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	repo, err := store.OpenSQLite(ctx, filepath.Join(t.TempDir(), "rooms.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer repo.Close()

	rooms := engine.NewRoomManager(ctx, gd, repo)
	rooms.SetBigRoomRestartInterval(250 * time.Millisecond)
	rooms.SetSmallRoomDestroyGrace(250 * time.Millisecond)

	srv := lobby.NewServer(gd, repo, rooms, "", "")
	defer srv.Close()
	h := srv.Routes()
	ts := httptest.NewServer(h)
	defer ts.Close()

	// Create admin (first user) & normal player (second user)
	adminReg := doJSONReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]any{"username": "admin_big", "password": "password123"})
	if adminReg.Code != http.StatusCreated {
		t.Fatalf("register admin failed: %d %s", adminReg.Code, adminReg.Body.String())
	}
	var adminAuth struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(adminReg.Body.Bytes(), &adminAuth)

	bobReg := doJSONReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]any{"username": "bob_small", "password": "password123"})
	if bobReg.Code != http.StatusCreated {
		t.Fatalf("register bob failed: %d %s", bobReg.Code, bobReg.Body.String())
	}
	var bobAuth struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(bobReg.Body.Bytes(), &bobAuth)

	aliceReg := doJSONReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]any{"username": "alice_other", "password": "password123"})
	if aliceReg.Code != http.StatusCreated {
		t.Fatalf("register alice failed: %d %s", aliceReg.Code, aliceReg.Body.String())
	}
	var aliceAuth struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(aliceReg.Body.Bytes(), &aliceAuth)

	// 1. Permanent big room cannot be deleted
	if delRec := doJSONReq(t, h, http.MethodDelete, "/api/admin/rooms/room-1", adminAuth.Token, nil); delRec.Code != http.StatusBadRequest {
		t.Fatalf("expected permanent room-1 delete rejected with 400, got %d: %s", delRec.Code, delRec.Body.String())
	}

	// 2. Non-admin POST /api/rooms with mode="standard" MUST be forced to 11-map "quick" small room
	crRec := doJSONReq(t, h, http.MethodPost, "/api/rooms", bobAuth.Token, map[string]any{
		"name": "BobSmallRoom",
		"mode": "standard",
	})
	if crRec.Code != http.StatusCreated {
		t.Fatalf("create small room failed: %d %s", crRec.Code, crRec.Body.String())
	}
	var crBody struct {
		Room engine.RoomSummary `json:"room"`
	}
	_ = json.Unmarshal(crRec.Body.Bytes(), &crBody)
	smallID := crBody.Room.ID
	if crBody.Room.Mode != "quick" || crBody.Room.Permanent || crBody.Room.TotalMaps != 11 {
		t.Fatalf("expected non-admin room forced to 11-map non-permanent quick, got %+v", crBody.Room)
	}

	// 3. Non-owner gets 403 closing another player's small room
	if forbidden := doJSONReq(t, h, http.MethodPost, "/api/rooms/"+smallID+"/close", aliceAuth.Token, nil); forbidden.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when non-owner tries closing small room, got %d", forbidden.Code)
	}

	// 4. Advance small room 3 stages -> ended -> auto-destroyed after grace
	for i := 0; i < 3; i++ {
		if adv := doJSONReq(t, h, http.MethodPost, "/api/admin/rooms/"+smallID+"/advance", adminAuth.Token, nil); adv.Code != http.StatusOK {
			t.Fatalf("advance small room stage %d failed: %d", i+1, adv.Code)
		}
	}
	// While ended (before grace expiry), new entry MUST be blocked with HTTP 409
	if prepClosed := doJSONReq(t, h, http.MethodPost, "/api/rooms/"+smallID+"/entry-prepare", bobAuth.Token, map[string]any{}); prepClosed.Code != http.StatusConflict {
		t.Fatalf("expected 409 on ended room entry-prepare, got %d", prepClosed.Code)
	}

	deadline := time.Now().Add(2 * time.Second)
	destroyed := false
	for time.Now().Before(deadline) {
		if _, ok := rooms.GetRoom(smallID); !ok {
			destroyed = true
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	if !destroyed {
		t.Fatalf("expected ended small room %s to auto-destroy after grace", smallID)
	}

	// 5. Big room reaches Stage 3 (empty -> end4) -> WS & entry-prepare block new entry -> auto-restarts RoundNum=2!
	for i := 0; i < 3; i++ {
		if adv := doJSONReq(t, h, http.MethodPost, "/api/admin/rooms/room-1/advance", adminAuth.Token, nil); adv.Code != http.StatusOK {
			t.Fatalf("advance big room stage %d failed: %d", i+1, adv.Code)
		}
	}
	rmBig, _ := rooms.GetRoom("room-1")
	if rmBig.Summary().Phase != string(engine.MatchPhaseEnded) {
		t.Fatalf("expected empty big room ended at Stage 3, got %+v", rmBig.Summary())
	}
	if prepEnded := doJSONReq(t, h, http.MethodPost, "/api/rooms/room-1/entry-prepare", bobAuth.Token, map[string]any{}); prepEnded.Code != http.StatusConflict {
		t.Fatalf("expected ended big room to reject entry with 409, got %d", prepEnded.Code)
	}
	wsURL := "ws://" + ts.Listener.Addr().String() + "/ws?roomId=room-1&name=LateJoiner"
	if cLate, wsResp, wsErr := websocket.Dial(ctx, wsURL, nil); wsErr == nil {
		_ = cLate.CloseNow()
		t.Fatalf("expected WS dial to ended/combo big room rejected")
	} else if wsResp != nil && wsResp.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 Conflict on rejected WS dial, got %d", wsResp.StatusCode)
	}

	restarted := false
	deadline2 := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline2) {
		sum := rmBig.Summary()
		if sum.Phase == string(engine.MatchPhaseActive) && sum.RoundNum == 2 && sum.RestrictStage == 0 && sum.EntryOpen {
			restarted = true
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	if !restarted {
		t.Fatalf("expected permanent big room to auto-restart to RoundNum=2 active, got %+v", rmBig.Summary())
	}
}
