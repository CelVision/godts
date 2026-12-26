package lobby_test

import (
	"bytes"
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

func doJSONReq(t *testing.T, handler http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode request body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func loginAdminForTest(t *testing.T, adminHandler http.Handler, username, password string) string {
	t.Helper()
	rec := doJSONReq(t, adminHandler, http.MethodPost, "/api/admin/auth/login", "", map[string]any{
		"username": username,
		"password": password,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("admin login %q failed: %d %s", username, rec.Code, rec.Body.String())
	}
	var out struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if out.Token == "" {
		t.Fatalf("empty admin token returned for %q", username)
	}
	return out.Token
}

func TestAuthMultiRoomRBACAndMatchSettlement(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	repo, err := store.OpenSQLite(ctx, filepath.Join(t.TempDir(), "lobby_test.db"))
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	defer repo.Close()

	rooms := engine.NewRoomManager(ctx, gd, repo)
	srv := lobby.NewServer(gd, repo, rooms, "", "")
	srv.Auth = lobby.NewAuthService(repo, []byte("test-secret-key-for-unit-tests"))
	h := srv.Routes()
	adminH := srv.AdminRoutes()

	// 1. Register first user -> automatically becomes admin
	rec1 := doJSONReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]any{
		"username":    "admin_alpha",
		"password":    "pass1234",
		"displayName": "红暮管理员",
		"avatar":      "f_5.gif",
	})
	if rec1.Code != http.StatusCreated {
		t.Fatalf("register first user expected 201, got %d: %s", rec1.Code, rec1.Body.String())
	}
	var auth1 struct {
		Token string     `json:"token"`
		User  store.User `json:"user"`
	}
	_ = json.Unmarshal(rec1.Body.Bytes(), &auth1)
	if auth1.User.Role != "admin" || auth1.Token == "" {
		t.Fatalf("expected first user to be admin with token, got %+v", auth1)
	}

	// 2. Register second user -> becomes player; duplicate fails 409
	recDup := doJSONReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]any{
		"username": "admin_alpha",
		"password": "pass1234",
	})
	if recDup.Code != http.StatusConflict {
		t.Fatalf("duplicate username expected 409, got %d", recDup.Code)
	}
	rec2 := doJSONReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]any{
		"username":    "player_beta",
		"password":    "pass5678",
		"displayName": "林无月",
		"avatar":      "m_2.gif",
	})
	if rec2.Code != http.StatusCreated {
		t.Fatalf("register second user expected 201, got %d", rec2.Code)
	}
	var auth2 struct {
		Token string     `json:"token"`
		User  store.User `json:"user"`
	}
	_ = json.Unmarshal(rec2.Body.Bytes(), &auth2)
	if auth2.User.Role != "player" {
		t.Fatalf("expected second user role=player, got %q", auth2.User.Role)
	}

	// 3. Login + /api/auth/me + /api/auth/profile
	recLogin := doJSONReq(t, h, http.MethodPost, "/api/auth/login", "", map[string]any{
		"username": "player_beta",
		"password": "pass5678",
	})
	if recLogin.Code != http.StatusOK {
		t.Fatalf("login expected 200, got %d", recLogin.Code)
	}
	if recMe := doJSONReq(t, h, http.MethodGet, "/api/auth/me", auth2.Token, nil); recMe.Code != http.StatusOK {
		t.Fatalf("/api/auth/me expected 200, got %d", recMe.Code)
	}

	// 4. Isolation & RBAC on /api/admin/*
	if r404 := doJSONReq(t, h, http.MethodGet, "/api/admin/overview", auth1.Token, nil); r404.Code != http.StatusNotFound {
		t.Fatalf("player mux admin overview expected 404, got %d", r404.Code)
	}
	if r401 := doJSONReq(t, adminH, http.MethodGet, "/api/admin/overview", "", nil); r401.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated admin overview expected 401, got %d", r401.Code)
	}
	if rPlayerTok := doJSONReq(t, adminH, http.MethodGet, "/api/admin/overview", auth1.Token, nil); rPlayerTok.Code != http.StatusUnauthorized {
		t.Fatalf("player-scoped token on admin plane expected 401, got %d", rPlayerTok.Code)
	}
	if r403 := doJSONReq(t, adminH, http.MethodPost, "/api/admin/auth/login", "", map[string]any{
		"username": "player_beta",
		"password": "pass5678",
	}); r403.Code != http.StatusForbidden {
		t.Fatalf("non-admin login on admin plane expected 403, got %d", r403.Code)
	}
	adminTok1 := loginAdminForTest(t, adminH, "admin_alpha", "pass1234")
	if r200 := doJSONReq(t, adminH, http.MethodGet, "/api/admin/overview", adminTok1, nil); r200.Code != http.StatusOK {
		t.Fatalf("admin overview expected 200, got %d: %s", r200.Code, r200.Body.String())
	}

	// 5. Create room + admin notice + advance 3 stages to trigger SQLite settlement + reset + delete
	recCreate := doJSONReq(t, h, http.MethodPost, "/api/rooms", auth2.Token, map[string]any{
		"name": "二号测试房",
		"mode": "quick",
	})
	if recCreate.Code != http.StatusCreated {
		t.Fatalf("create room expected 201, got %d: %s", recCreate.Code, recCreate.Body.String())
	}
	var createdPayload struct {
		Room engine.RoomSummary `json:"room"`
	}
	_ = json.Unmarshal(recCreate.Body.Bytes(), &createdPayload)
	if len(rooms.ListRooms()) != 2 {
		t.Fatalf("expected 2 active rooms, got %d", len(rooms.ListRooms()))
	}

	recNotice := doJSONReq(t, adminH, http.MethodPost, "/api/admin/notice", adminTok1, map[string]any{
		"text": "系统通知：今晚 22:00 开启连斗赛。",
	})
	if recNotice.Code != http.StatusOK || rooms.AdminNotice() != "系统通知：今晚 22:00 开启连斗赛。" {
		t.Fatalf("admin notice failed: %d", recNotice.Code)
	}

	roomID := createdPayload.Room.ID
	for stage := 1; stage <= 4; stage++ {
		recAdv := doJSONReq(t, adminH, http.MethodPost, "/api/admin/rooms/"+roomID+"/advance", adminTok1, nil)
		if recAdv.Code != http.StatusOK {
			t.Fatalf("advance room stage %d failed: %d %s", stage, recAdv.Code, recAdv.Body.String())
		}
	}
	rm, ok := rooms.GetRoom(roomID)
	if !ok || rm.Summary().Phase != string(engine.MatchPhaseEnded) {
		t.Fatalf("expected room %s to be ended after 4禁 advance, got %+v", roomID, rm.Summary())
	}
	matches, err := repo.ListRecentMatches(ctx, 10)
	if err != nil || len(matches) != 1 || matches[0].RoomID != roomID || matches[0].EndingType != "end4_no_participants" {
		t.Fatalf("expected 1 settled match in SQLite for %s, got %+v (err=%v)", roomID, matches, err)
	}

	recReset := doJSONReq(t, adminH, http.MethodPost, "/api/admin/rooms/"+roomID+"/reset", adminTok1, nil)
	if recReset.Code != http.StatusOK || rm.Summary().Phase != string(engine.MatchPhaseActive) || rm.Summary().RestrictStage != 0 {
		t.Fatalf("expected room reset to active 0禁, got %d %+v", recReset.Code, rm.Summary())
	}

	recPromote := doJSONReq(t, adminH, http.MethodPost, "/api/admin/users/2/role", adminTok1, map[string]any{"role": "admin"})
	if recPromote.Code != http.StatusOK {
		t.Fatalf("promote user failed: %d %s", recPromote.Code, recPromote.Body.String())
	}
	adminTok2 := loginAdminForTest(t, adminH, "player_beta", "pass5678")
	if rPromoted := doJSONReq(t, adminH, http.MethodGet, "/api/admin/overview", adminTok2, nil); rPromoted.Code != http.StatusOK {
		t.Fatalf("promoted user should access admin overview, got %d", rPromoted.Code)
	}

	recDel := doJSONReq(t, adminH, http.MethodDelete, "/api/admin/rooms/"+roomID, adminTok1, nil)
	if recDel.Code != http.StatusOK || len(rooms.ListRooms()) != 1 {
		t.Fatalf("delete room failed: %d (remaining=%d)", recDel.Code, len(rooms.ListRooms()))
	}
}

// The first server snapshot carries the entire scene's static polygons.
// Keep a bounded read limit for test clients, independent of inbound commands.
const testSnapshotLimit = 256 << 10

func readWelcomeMsg(ctx context.Context, t *testing.T, conn *websocket.Conn) (actorID uint64, sessionToken string, resumed bool) {
	t.Helper()
	conn.SetReadLimit(testSnapshotLimit)
	for i := 0; i < 8; i++ {
		_, data, err := conn.Read(ctx)
		if err != nil {
			t.Fatalf("ws read welcome failed: %v", err)
		}
		var env protocol.EventEnvelope
		if err := json.Unmarshal(data, &env); err != nil || env.Type != "welcome" {
			continue
		}
		var p struct {
			ActorID      uint64 `json:"actorId"`
			SessionToken string `json:"sessionToken"`
			Resumed      bool   `json:"resumed"`
		}
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			t.Fatalf("unmarshal welcome failed: %v", err)
		}
		return p.ActorID, p.SessionToken, p.Resumed
	}
	t.Fatalf("did not receive welcome message")
	return 0, "", false
}

func TestWSReconnectSessionAndPingPong(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	rooms := engine.NewRoomManager(ctx, gd, nil)
	srv := lobby.NewServer(gd, nil, rooms, "", "")
	ts := httptest.NewServer(srv.Routes())
	defer ts.Close()

	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws?roomId=room-1&name=wsTester&club=2"
	c1, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("ws dial 1 failed: %v", err)
	}
	actor1, tok1, resumed1 := readWelcomeMsg(ctx, t, c1)
	if actor1 == 0 || tok1 == "" || resumed1 {
		t.Fatalf("unexpected initial welcome: actor=%d tok=%q resumed=%v", actor1, tok1, resumed1)
	}

	// Ping / Pong RTT check
	pingEnv, _ := json.Marshal(map[string]any{
		"type":    "ping",
		"payload": map[string]any{"clientTimeMs": 123456},
	})
	if err := c1.Write(ctx, websocket.MessageText, pingEnv); err != nil {
		t.Fatalf("ws write ping failed: %v", err)
	}
	gotPong := false
	for i := 0; i < 20; i++ {
		_, data, err := c1.Read(ctx)
		if err != nil {
			t.Fatalf("ws read waiting pong failed: %v", err)
		}
		var env protocol.EventEnvelope
		if json.Unmarshal(data, &env) == nil && env.Type == "pong" {
			gotPong = true
			break
		}
	}
	if !gotPong {
		t.Fatalf("expected pong response")
	}

	// Simulate unexpected network drop -> reconnect with sessionToken
	_ = c1.CloseNow()
	time.Sleep(80 * time.Millisecond)

	c2, _, err := websocket.Dial(ctx, wsURL+"&sessionToken="+tok1, nil)
	if err != nil {
		t.Fatalf("ws dial 2 failed: %v", err)
	}
	actor2, tok2, resumed2 := readWelcomeMsg(ctx, t, c2)
	if !resumed2 || actor2 != actor1 || tok2 != tok1 {
		t.Fatalf("expected reconnect resume same actor/session (%d/%q), got (%d/%q resumed=%v)", actor1, tok1, actor2, tok2, resumed2)
	}

	// Live match converts leave_room into lobby AFK detach (forfeit removed per legacy parity).
	leaveEnv, _ := json.Marshal(map[string]any{"type": "leave_room"})
	_ = c2.Write(ctx, websocket.MessageText, leaveEnv)
	_ = c2.Close(websocket.StatusNormalClosure, "bye")
	time.Sleep(80 * time.Millisecond)

	rm, _ := rooms.GetRoom("room-1")
	if !rm.Sim.HasActor(actor1) {
		t.Fatalf("expected live-match leave_room to keep actor %d in AFK mode instead of deleting", actor1)
	}
	stAfter := rm.ResolveSession(0, tok1)
	if !stAfter.Active || !stAfter.AwayInLobby || !stAfter.CanRejoin || stAfter.Status != engine.ParticipationAlive {
		t.Fatalf("expected actor %d detached to lobby AFK after leave_room, got %+v", actor1, stAfter)
	}
}

func TestLobbyDetachSessionStatusAndForfeit(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	rooms := engine.NewRoomManager(ctx, gd, nil)
	srv := lobby.NewServer(gd, nil, rooms, "", "")
	ts := httptest.NewServer(srv.Routes())
	defer ts.Close()

	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws?roomId=room-1&name=afkLobby&club=2"
	c1, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("ws dial failed: %v", err)
	}
	actor1, tok1, _ := readWelcomeMsg(ctx, t, c1)

	// Send detach_to_lobby (player returns to main portal/lobby while entering AFK mode)
	detachEnv, _ := json.Marshal(map[string]any{"type": "detach_to_lobby"})
	if err := c1.Write(ctx, websocket.MessageText, detachEnv); err != nil {
		t.Fatalf("ws write detach_to_lobby failed: %v", err)
	}
	_ = c1.Close(websocket.StatusNormalClosure, "lobby")
	time.Sleep(80 * time.Millisecond)

	// Verify /api/session/status reports AFK state (~1200s) and alive=true
	stRec := doJSONReq(t, srv.Routes(), http.MethodGet, "/api/session/status?roomId=room-1&sessionToken="+tok1, "", nil)
	if stRec.Code != http.StatusOK {
		t.Fatalf("/api/session/status expected 200, got %d", stRec.Code)
	}
	var st engine.SessionStatusInfo
	if err := json.Unmarshal(stRec.Body.Bytes(), &st); err != nil {
		t.Fatalf("decode session status failed: %v", err)
	}
	if !st.Active || !st.AwayInLobby || !st.Alive || st.DisconnectLeftSec < 1190 {
		t.Fatalf("expected active lobby AFK session (~1200s), got %+v", st)
	}

	// Player clicks "回到游戏" and reconnects seamlessly with tok1
	c2, _, err := websocket.Dial(ctx, wsURL+"&sessionToken="+tok1, nil)
	if err != nil {
		t.Fatalf("ws resume dial failed: %v", err)
	}
	actor2, _, resumed2 := readWelcomeMsg(ctx, t, c2)
	if !resumed2 || actor2 != actor1 {
		t.Fatalf("expected resume actor %d, got %d resumed=%v", actor1, actor2, resumed2)
	}
	_ = c2.Write(ctx, websocket.MessageText, detachEnv)
	_ = c2.Close(websocket.StatusNormalClosure, "lobby2")
	time.Sleep(80 * time.Millisecond)

	// Live match converts POST /api/session/leave into lobby AFK detach (no character forfeit).
	lvRec := doJSONReq(t, srv.Routes(), http.MethodPost, "/api/session/leave", "", map[string]any{
		"roomId":       "room-1",
		"sessionToken": tok1,
	})
	if lvRec.Code != http.StatusOK {
		t.Fatalf("/api/session/leave expected 200, got %d", lvRec.Code)
	}
	var lvBody struct {
		Left     bool `json:"left"`
		Detached bool `json:"detached"`
	}
	_ = json.Unmarshal(lvRec.Body.Bytes(), &lvBody)
	if lvBody.Left || !lvBody.Detached {
		t.Fatalf("expected live-match /api/session/leave to return {left:false, detached:true}, got %s", lvRec.Body.String())
	}
	rm, _ := rooms.GetRoom("room-1")
	if !rm.Sim.HasActor(actor1) {
		t.Fatalf("expected actor %d kept in AFK mode after /api/session/leave", actor1)
	}
}

func TestAdminCatalogEndpointsRBACValidateReloadAndGrant(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	repo, err := store.OpenSQLite(ctx, filepath.Join(t.TempDir(), "admin_catalog.db"))
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	defer repo.Close()

	rooms := engine.NewRoomManager(ctx, gd, repo)
	srv := lobby.NewServer(gd, repo, rooms, "", "")
	srv.Auth = lobby.NewAuthService(repo, []byte("test-secret-catalog-admin"))
	h := srv.Routes()
	adminH := srv.AdminRoutes()

	// Register admin (#1) and regular player (#2)
	rec1 := doJSONReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]any{
		"username": "cat_admin", "password": "pass1234",
	})
	var auth1 struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(rec1.Body.Bytes(), &auth1)

	rec2 := doJSONReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]any{
		"username": "cat_player", "password": "pass5678",
	})
	var auth2 struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(rec2.Body.Bytes(), &auth2)

	adminTok := loginAdminForTest(t, adminH, "cat_admin", "pass1234")

	// Player plane returns 404 for /api/admin/catalog/*; Admin plane rejects unauth & player tokens with 401
	if r := doJSONReq(t, h, http.MethodGet, "/api/admin/catalog/health", adminTok, nil); r.Code != http.StatusNotFound {
		t.Fatalf("player plane /api/admin/catalog/health expected 404, got %d", r.Code)
	}
	if r := doJSONReq(t, adminH, http.MethodGet, "/api/admin/catalog/health", "", nil); r.Code != http.StatusUnauthorized {
		t.Fatalf("unauth health expected 401, got %d", r.Code)
	}
	if r := doJSONReq(t, adminH, http.MethodGet, "/api/admin/catalog/items?q=磨刀石", auth2.Token, nil); r.Code != http.StatusUnauthorized {
		t.Fatalf("player token catalog search expected 401, got %d", r.Code)
	}
	if r := doJSONReq(t, adminH, http.MethodPost, "/api/admin/catalog/reload", auth1.Token, nil); r.Code != http.StatusUnauthorized {
		t.Fatalf("player-scoped token for admin user on admin plane expected 401, got %d", r.Code)
	}

	// Admin health + validate + search + reload
	rHealth := doJSONReq(t, adminH, http.MethodGet, "/api/admin/catalog/health", adminTok, nil)
	if rHealth.Code != http.StatusOK {
		t.Fatalf("admin health expected 200, got %d: %s", rHealth.Code, rHealth.Body.String())
	}
	var healthResp struct {
		Health config.CatalogHealthReport `json:"health"`
	}
	_ = json.Unmarshal(rHealth.Body.Bytes(), &healthResp)
	if healthResp.Health.TemplateCount < 2400 || len(healthResp.Health.UnresolvedRefs) > 0 {
		t.Fatalf("unexpected health report: %+v", healthResp.Health)
	}

	rItems := doJSONReq(t, adminH, http.MethodGet, "/api/admin/catalog/items?q=磨刀石&limit=20", adminTok, nil)
	if rItems.Code != http.StatusOK {
		t.Fatalf("admin catalog items expected 200, got %d", rItems.Code)
	}
	var itemsResp struct {
		Total int `json:"total"`
		Items []struct {
			Template       config.ItemTemplate `json:"template"`
			WhereUsedCount int                 `json:"whereUsedCount"`
		} `json:"items"`
	}
	_ = json.Unmarshal(rItems.Body.Bytes(), &itemsResp)
	if itemsResp.Total < 10 || len(itemsResp.Items) == 0 {
		t.Fatalf("expected >=10 磨刀石 catalog variants, got total=%d", itemsResp.Total)
	}
	targetTID := itemsResp.Items[0].Template.TemplateID

	rVal := doJSONReq(t, adminH, http.MethodPost, "/api/admin/catalog/validate", adminTok, nil)
	if rVal.Code != http.StatusOK || !strings.Contains(rVal.Body.String(), `"ok":true`) {
		t.Fatalf("admin validate failed: %d %s", rVal.Code, rVal.Body.String())
	}
	rReload := doJSONReq(t, adminH, http.MethodPost, "/api/admin/catalog/reload", adminTok, nil)
	if rReload.Code != http.StatusOK || !strings.Contains(rReload.Body.String(), `"reloaded":true`) {
		t.Fatalf("admin reload failed: %d %s", rReload.Code, rReload.Body.String())
	}

	// Player plane POST /api/rooms with mode="demo" MUST be forced to "quick" even for admin user
	rPlayerDemoAttempt := doJSONReq(t, h, http.MethodPost, "/api/rooms", auth1.Token, map[string]any{
		"name": "玩家端尝试Demo", "mode": "demo",
	})
	if rPlayerDemoAttempt.Code != http.StatusCreated {
		t.Fatalf("player POST /api/rooms expected 201, got %d", rPlayerDemoAttempt.Code)
	}
	var pDemoOut struct {
		Room engine.RoomSummary `json:"room"`
	}
	_ = json.Unmarshal(rPlayerDemoAttempt.Body.Bytes(), &pDemoOut)
	if pDemoOut.Room.Mode != "quick" {
		t.Fatalf("player plane MUST force demo -> quick even for admin token, got %s", pDemoOut.Room.Mode)
	}

	// Create a sandbox demo room on Admin Plane and grant an item to an online player in it
	rDemo := doJSONReq(t, adminH, http.MethodPost, "/api/admin/rooms", adminTok, map[string]any{
		"name": "图鉴调试沙盒", "mode": "demo",
	})
	if rDemo.Code != http.StatusCreated {
		t.Fatalf("create demo room failed: %d %s", rDemo.Code, rDemo.Body.String())
	}
	var demoPayload struct {
		Room engine.RoomSummary `json:"room"`
	}
	_ = json.Unmarshal(rDemo.Body.Bytes(), &demoPayload)
	demoRoom, _ := rooms.GetRoom(demoPayload.Room.ID)
	actorID := demoRoom.Sim.AddPlayer("调试角色", "f_0.gif", 2)

	// Quick room guard requires allowQuick=true
	rQuickGuard := doJSONReq(t, adminH, http.MethodPost, "/api/admin/rooms/room-1/grant-item", adminTok, map[string]any{
		"templateId": targetTID,
	})
	if rQuickGuard.Code != http.StatusBadRequest {
		t.Fatalf("expected quick room grant without allowQuick=true to be blocked (400), got %d", rQuickGuard.Code)
	}

	rActors := doJSONReq(t, adminH, http.MethodGet, "/api/admin/rooms/"+demoPayload.Room.ID+"/actors", adminTok, nil)
	if rActors.Code != http.StatusOK || !strings.Contains(rActors.Body.String(), `"调试角色"`) {
		t.Fatalf("expected room actors list to include 调试角色, got %d %s", rActors.Code, rActors.Body.String())
	}

	rGrant := doJSONReq(t, adminH, http.MethodPost, "/api/admin/rooms/"+demoPayload.Room.ID+"/grant-item", adminTok, map[string]any{
		"actorId":    actorID,
		"templateId": targetTID,
		"stack":      7,
	})
	if rGrant.Code != http.StatusOK || !strings.Contains(rGrant.Body.String(), `"delivery":"bag:`) {
		t.Fatalf("expected demo room grant-item to succeed into bag, got %d %s", rGrant.Code, rGrant.Body.String())
	}

	// Verify /api/config/special-craft exposes synchro, overlay, and reversible vs one-way YGO metadata
	rSC := doJSONReq(t, h, http.MethodGet, "/api/config/special-craft", "", nil)
	if rSC.Code != http.StatusOK {
		t.Fatalf("/api/config/special-craft expected 200, got %d", rSC.Code)
	}
	var scResp config.SpecialCraftCatalog
	if err := json.Unmarshal(rSC.Body.Bytes(), &scResp); err != nil {
		t.Fatalf("decode special-craft failed: %v", err)
	}
	if len(scResp.Synchro) != 10 || len(scResp.Overlay) != 10 || len(scResp.WepChange) != 50 {
		t.Fatalf("unexpected special-craft counts: synchro=%d overlay=%d wepchange=%d", len(scResp.Synchro), len(scResp.Overlay), len(scResp.WepChange))
	}
	checkedCyDra, checkedScar := false, false
	for _, wc := range scResp.WepChange {
		if wc.From == "「电子龙」 ★5" {
			checkedCyDra = true
			if wc.Reversible || wc.Result.Name != "游戏王五星素材" {
				t.Fatalf("expected Cyber Dragon swap to be irreversible one-way to 游戏王五星素材, got %+v", wc)
			}
		}
		if wc.From == "SCAR-H" {
			checkedScar = true
			if !wc.Reversible {
				t.Fatalf("expected SCAR-H swap to report Reversible=true, got %+v", wc)
			}
		}
	}
	if !checkedCyDra || !checkedScar {
		t.Fatalf("missing Cyber Dragon (%v) or SCAR-H (%v) in /api/config/special-craft", checkedCyDra, checkedScar)
	}

	// Verify WS admin_spawn_item & admin_inspect_item work in demo mode (and are ignored for non-admin in quick mode)
	ts := httptest.NewServer(h)
	defer ts.Close()
	wsDemoURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws?roomId=" + demoPayload.Room.ID + "&name=wsAdminDemo&club=2"
	cDemo, _, err := websocket.Dial(ctx, wsDemoURL, nil)
	if err != nil {
		t.Fatalf("ws dial demo failed: %v", err)
	}
	defer cDemo.Close(websocket.StatusNormalClosure, "done")
	demoWSActor, _, _ := readWelcomeMsg(ctx, t, cDemo)
	spawnMsg, _ := json.Marshal(map[string]any{
		"type":    "admin_spawn_item",
		"payload": map[string]any{"templateId": targetTID, "stack": 3},
	})
	if err := cDemo.Write(ctx, websocket.MessageText, spawnMsg); err != nil {
		t.Fatalf("ws admin_spawn_item failed: %v", err)
	}
	inspectMsg, _ := json.Marshal(map[string]any{
		"type":    "admin_inspect_item",
		"payload": map[string]any{"slot": 2},
	})
	if err := cDemo.Write(ctx, websocket.MessageText, inspectMsg); err != nil {
		t.Fatalf("ws admin_inspect_item failed: %v", err)
	}
	time.Sleep(120 * time.Millisecond)
	foundSpawned := false
	if cp, ok := demoRoom.Sim.GetActorCopy(demoWSActor); ok {
		for _, it := range cp.Inventory {
			if it.TemplateID == targetTID && it.Stack == 3 {
				foundSpawned = true
				break
			}
		}
		if !foundSpawned {
			t.Fatalf("expected WS admin_spawn_item to grant %s stack=3 in demo room, got %+v", targetTID, cp.Inventory)
		}
	} else {
		t.Fatalf("expected demo WS actor %d to exist", demoWSActor)
	}

	// Even an admin user token in a non-demo room must be blocked from WS admin_spawn_item
	wsQuickURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws?roomId=room-1&name=wsPlayerQuick&club=2&token=" + auth1.Token
	cQuick, _, err := websocket.Dial(ctx, wsQuickURL, nil)
	if err != nil {
		t.Fatalf("ws dial quick failed: %v", err)
	}
	defer cQuick.Close(websocket.StatusNormalClosure, "done")
	quickActor, _, _ := readWelcomeMsg(ctx, t, cQuick)
	_ = cQuick.Write(ctx, websocket.MessageText, spawnMsg)
	time.Sleep(100 * time.Millisecond)
	qRoom, _ := rooms.GetRoom("room-1")
	if qcp, ok := qRoom.Sim.GetActorCopy(quickActor); ok {
		for _, it := range qcp.Inventory {
			if it.TemplateID == targetTID {
				t.Fatalf("quick room must NOT allow ws admin_spawn_item even for admin account!")
			}
		}
	}
}
