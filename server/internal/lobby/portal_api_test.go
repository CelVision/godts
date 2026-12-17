package lobby_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/lobby"
	"dts2d/internal/store"
)

func TestPortalAliveRankEncyclopediaAndMessagesEndpoints(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	repo, err := store.OpenSQLite(ctx, filepath.Join(t.TempDir(), "portal_test.db"))
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	defer repo.Close()

	rooms := engine.NewRoomManager(ctx, gd, repo)
	srv := lobby.NewServer(gd, repo, rooms, "", "")
	srv.Auth = lobby.NewAuthService(repo, []byte("portal-api-test-secret"))
	h := srv.Routes()
	adminH := srv.AdminRoutes()

	// 1. Register admin & player
	recAdmin := doJSONReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]any{
		"username":    "portal_admin",
		"password":    "pass1234",
		"displayName": "总管",
		"avatar":      "f_5.gif",
	})
	var authAdmin struct {
		Token string     `json:"token"`
		User  store.User `json:"user"`
	}
	_ = json.Unmarshal(recAdmin.Body.Bytes(), &authAdmin)

	recPlayer := doJSONReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]any{
		"username":    "portal_player",
		"password":    "pass1234",
		"displayName": "调查员P",
		"avatar":      "m_1.gif",
	})
	var authPlayer struct {
		Token string     `json:"token"`
		User  store.User `json:"user"`
	}
	_ = json.Unmarshal(recPlayer.Body.Bytes(), &authPlayer)

	// 2. Test GET /api/rooms/{id}/alive (anti-cheat + user career hydration)
	r, err := rooms.CreateRoomWithOwner("幸存名单房", "quick", "总管", authAdmin.User.ID, true)
	if err != nil {
		t.Fatalf("CreateRoomWithOwner failed: %v", err)
	}
	sAdmin, _ := r.JoinOrResume("", authAdmin.User.ID, "总管", "f_5.gif", 1)
	_, _ = r.JoinOrResume("", authPlayer.User.ID, "调查员P", "m_1.gif", 2)
	r.Sim.CreateTeam(sAdmin.ActorID, "AlphaTeam", "pw")

	recAlive := doJSONReq(t, h, http.MethodGet, "/api/rooms/"+r.ID+"/alive?mode=all", "", nil)
	if recAlive.Code != http.StatusOK {
		t.Fatalf("GET /alive failed: %d %s", recAlive.Code, recAlive.Body.String())
	}
	aliveBody := recAlive.Body.String()
	for _, forbidden := range []string{`"mapId"`, `"mapName"`, `"hp"`, `"sp"`, `"equipment"`} {
		if strings.Contains(aliveBody, forbidden) {
			t.Fatalf("GET /alive leaked forbidden field %s: %s", forbidden, aliveBody)
		}
	}
	var aliveResp struct {
		TotalAlive int `json:"totalAlive"`
		Players    []struct {
			Username    string `json:"username"`
			DisplayName string `json:"displayName"`
			TeamName    string `json:"teamName"`
		} `json:"players"`
	}
	_ = json.Unmarshal(recAlive.Body.Bytes(), &aliveResp)
	if aliveResp.TotalAlive != 2 || len(aliveResp.Players) != 2 {
		t.Fatalf("expected 2 alive players, got %+v", aliveResp)
	}
	if aliveResp.Players[0].Username == "" {
		t.Fatalf("expected /alive player username hydrated from store, got %+v", aliveResp.Players[0])
	}

	// 3. Test GET /api/rank
	_, _, _ = repo.AddUserCredits(ctx, authPlayer.User.ID, 900, 15)
	recRank := doJSONReq(t, h, http.MethodGet, "/api/rank?tab=credits&q=portal_player", "", nil)
	if recRank.Code != http.StatusOK {
		t.Fatalf("GET /rank failed: %d %s", recRank.Code, recRank.Body.String())
	}
	var rankResp struct {
		Tab   string `json:"tab"`
		Total int    `json:"total"`
		Items []struct {
			Rank        int    `json:"rank"`
			Username    string `json:"username"`
			ActiveTitle string `json:"activeTitle"`
			Credits     int    `json:"credits"`
		} `json:"items"`
	}
	_ = json.Unmarshal(recRank.Body.Bytes(), &rankResp)
	if rankResp.Total != 1 || len(rankResp.Items) != 1 || rankResp.Items[0].Rank != 1 || rankResp.Items[0].Credits != 900 {
		t.Fatalf("unexpected /rank response: %+v", rankResp)
	}

	// 4. Test public read-only encyclopedia endpoints (/api/config/{maps,npcs,items,combat-math})
	recMaps := doJSONReq(t, h, http.MethodGet, "/api/config/maps", "", nil)
	if recMaps.Code != http.StatusOK || strings.Contains(recMaps.Body.String(), `"obstacles"`) || strings.Contains(recMaps.Body.String(), `"chestPoints"`) {
		t.Fatalf("unexpected /api/config/maps code=%d or leaked spatial fields", recMaps.Code)
	}
	var mapsResp struct {
		Total int `json:"total"`
	}
	_ = json.Unmarshal(recMaps.Body.Bytes(), &mapsResp)
	if mapsResp.Total < 35 {
		t.Fatalf("expected >= 35 maps in encyclopedia, got %d", mapsResp.Total)
	}

	recNpcs := doJSONReq(t, h, http.MethodGet, "/api/config/npcs", "", nil)
	if recNpcs.Code != http.StatusOK {
		t.Fatalf("GET /api/config/npcs failed: %d", recNpcs.Code)
	}
	var npcsResp struct {
		Total int `json:"total"`
	}
	_ = json.Unmarshal(recNpcs.Body.Bytes(), &npcsResp)
	if npcsResp.Total == 0 {
		t.Fatalf("expected non-empty npcs encyclopedia")
	}

	recItems := doJSONReq(t, h, http.MethodGet, "/api/config/items", "", nil)
	if recItems.Code != http.StatusOK {
		t.Fatalf("GET /api/config/items failed: %d", recItems.Code)
	}
	var itemsResp struct {
		Total         int               `json:"total"`
		SourcesByName map[string][]any  `json:"sourcesByName"`
		FlagLabels    map[string]string `json:"flagLabels"`
	}
	_ = json.Unmarshal(recItems.Body.Bytes(), &itemsResp)
	if itemsResp.Total == 0 || len(itemsResp.SourcesByName) == 0 || len(itemsResp.FlagLabels) == 0 {
		t.Fatalf("expected non-empty items, sourcesByName, and flagLabels")
	}

	recMath := doJSONReq(t, h, http.MethodGet, "/api/config/combat-math", "", nil)
	if recMath.Code != http.StatusOK {
		t.Fatalf("GET /api/config/combat-math failed: %d", recMath.Code)
	}
	var mathResp struct {
		Weathers       []any `json:"weathers"`
		WeaponProfiles []any `json:"weaponProfiles"`
	}
	_ = json.Unmarshal(recMath.Body.Bytes(), &mathResp)
	if len(mathResp.Weathers) != 19 || len(mathResp.WeaponProfiles) == 0 {
		t.Fatalf("expected 19 weathers and non-empty weaponProfiles, got %d / %d", len(mathResp.Weathers), len(mathResp.WeaponProfiles))
	}

	// 5. Test /api/messages/* lifecycle & /api/auth/me unreadMessages
	// On player plane, neither regular players nor admins can send system/enclosure mail (moved to Admin Plane)
	recBadSend := doJSONReq(t, h, http.MethodPost, "/api/messages/send", authAdmin.Token, map[string]any{
		"toUsername": "portal_player",
		"title":      "cheat",
		"asSystem":   true,
		"enclosure":  map[string]any{"qiegao": 999},
	})
	if recBadSend.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on player plane when sending system/enclosure mail, got %d", recBadSend.Code)
	}

	// Pre-grant title #5 to test duplicate-title -> 50 qiegao fallback during mail claim
	_, err = srv.GrantTitleWithLegacyFallback(ctx, authPlayer.User.ID, 5, "test")
	if err != nil {
		t.Fatalf("pre-grant title failed: %v", err)
	}

	// Admin logs into Admin Plane and sends system mail with 80 qiegao + duplicate title #5 (converts to +50 qiegao = +130 qiegao)
	adminTok := loginAdminForTest(t, adminH, "portal_admin", "pass1234")
	recSysSend := doJSONReq(t, adminH, http.MethodPost, "/api/admin/messages/send", adminTok, map[string]any{
		"toUsername": "portal_player",
		"title":      "系统补贴通知",
		"content":    "感谢参与测试，请查收切糕与头衔。",
		"asSystem":   true,
		"enclosure": map[string]any{
			"credits":  50,
			"qiegao":   80,
			"titleIds": []int{5},
		},
	})
	if recSysSend.Code != http.StatusCreated {
		t.Fatalf("admin send system mail failed: %d %s", recSysSend.Code, recSysSend.Body.String())
	}

	// /api/auth/me exposes unreadMessages = 1
	recMe := doJSONReq(t, h, http.MethodGet, "/api/auth/me", authPlayer.Token, nil)
	var meResp struct {
		UnreadMessages int `json:"unreadMessages"`
	}
	_ = json.Unmarshal(recMe.Body.Bytes(), &meResp)
	if meResp.UnreadMessages != 1 {
		t.Fatalf("expected /api/auth/me unreadMessages=1, got %d", meResp.UnreadMessages)
	}

	// List inbox -> find message ID
	recInbox := doJSONReq(t, h, http.MethodGet, "/api/messages?box=inbox", authPlayer.Token, nil)
	var inboxResp struct {
		Total       int `json:"total"`
		UnreadCount int `json:"unreadCount"`
		Items       []struct {
			ID            int64 `json:"id"`
			EnclosureData struct {
				HasEnclosure bool `json:"hasEnclosure"`
				Qiegao       int  `json:"qiegao"`
			} `json:"enclosureData"`
		} `json:"items"`
	}
	_ = json.Unmarshal(recInbox.Body.Bytes(), &inboxResp)
	if inboxResp.Total != 1 || len(inboxResp.Items) != 1 || !inboxResp.Items[0].EnclosureData.HasEnclosure {
		t.Fatalf("unexpected inbox listing: %s", recInbox.Body.String())
	}
	msgID := inboxResp.Items[0].ID

	// Claim attachment
	recClaim := doJSONReq(t, h, http.MethodPost, "/api/messages/claim", authPlayer.Token, map[string]any{
		"ids": []int64{msgID},
	})
	if recClaim.Code != http.StatusOK {
		t.Fatalf("claim failed: %d %s", recClaim.Code, recClaim.Body.String())
	}
	var claimResp struct {
		ClaimedCount int `json:"claimedCount"`
		TotalCredits int `json:"totalCredits"`
		TotalQiegao  int `json:"totalQiegao"`
		UserCredits2 int `json:"userCredits2"`
		UnreadCount  int `json:"unreadCount"`
	}
	_ = json.Unmarshal(recClaim.Body.Bytes(), &claimResp)
	// Initial 15 + 80 mail + 50 duplicate title = 145 qiegao
	if claimResp.ClaimedCount != 1 || claimResp.TotalCredits != 50 || claimResp.TotalQiegao != 130 || claimResp.UserCredits2 != 145 || claimResp.UnreadCount != 0 {
		t.Fatalf("unexpected claim response: %+v", claimResp)
	}

	// Soft delete -> trash -> recover (costs 100 qiegao -> 45 remaining)
	recSoftDel := doJSONReq(t, h, http.MethodPost, "/api/messages/delete", authPlayer.Token, map[string]any{
		"box": "inbox",
		"ids": []int64{msgID},
	})
	if recSoftDel.Code != http.StatusOK {
		t.Fatalf("soft delete failed: %d", recSoftDel.Code)
	}
	recTrash := doJSONReq(t, h, http.MethodGet, "/api/messages?box=trash", authPlayer.Token, nil)
	var trashResp struct {
		Items []struct {
			ID int64 `json:"id"`
		} `json:"items"`
	}
	_ = json.Unmarshal(recTrash.Body.Bytes(), &trashResp)
	if len(trashResp.Items) != 1 {
		t.Fatalf("expected 1 message in trash, got %d", len(trashResp.Items))
	}

	recRecover := doJSONReq(t, h, http.MethodPost, "/api/messages/recover", authPlayer.Token, map[string]any{
		"ids": []int64{trashResp.Items[0].ID},
	})
	if recRecover.Code != http.StatusOK {
		t.Fatalf("recover failed: %d %s", recRecover.Code, recRecover.Body.String())
	}
	var recResp struct {
		RecoveredCount int `json:"recoveredCount"`
		CostQiegao     int `json:"costQiegao"`
		UserCredits2   int `json:"userCredits2"`
	}
	_ = json.Unmarshal(recRecover.Body.Bytes(), &recResp)
	if recResp.RecoveredCount != 1 || recResp.CostQiegao != 100 || recResp.UserCredits2 != 45 {
		t.Fatalf("unexpected recover response: %+v", recResp)
	}
}

func TestAPIOptimizationLoginUnreadConfigETagAndOverviewCache(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	repo, err := store.OpenSQLite(ctx, filepath.Join(t.TempDir(), "opt_test.db"))
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	defer repo.Close()

	rooms := engine.NewRoomManager(ctx, gd, repo)
	srv := lobby.NewServer(gd, repo, rooms, "", "")
	srv.Auth = lobby.NewAuthService(repo, []byte("opt-test-secret"))
	h := srv.Routes()

	recAdmin := doJSONReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]any{
		"username":    "opt_admin",
		"password":    "pass1234",
		"displayName": "管理员",
	})
	var authAdmin struct {
		Token string     `json:"token"`
		User  store.User `json:"user"`
	}
	_ = json.Unmarshal(recAdmin.Body.Bytes(), &authAdmin)

	recPlayer := doJSONReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]any{
		"username":    "opt_player",
		"password":    "pass1234",
		"displayName": "玩家甲",
	})
	var authPlayer struct {
		Token string     `json:"token"`
		User  store.User `json:"user"`
	}
	_ = json.Unmarshal(recPlayer.Body.Bytes(), &authPlayer)

	// Send 1 unread message to opt_player, then login and verify unreadMessages == 1
	recSend := doJSONReq(t, h, http.MethodPost, "/api/messages/send", authAdmin.Token, map[string]any{
		"toUsername": "opt_player",
		"title":      "欢迎",
		"content":    "测试未读数随登录返回",
	})
	if recSend.Code != http.StatusCreated {
		t.Fatalf("send msg failed: %d %s", recSend.Code, recSend.Body.String())
	}
	recLogin := doJSONReq(t, h, http.MethodPost, "/api/auth/login", "", map[string]any{
		"username": "opt_player",
		"password": "pass1234",
	})
	if recLogin.Code != http.StatusOK {
		t.Fatalf("login failed: %d %s", recLogin.Code, recLogin.Body.String())
	}
	var loginResp struct {
		UnreadMessages int `json:"unreadMessages"`
	}
	_ = json.Unmarshal(recLogin.Body.Bytes(), &loginResp)
	if loginResp.UnreadMessages != 1 {
		t.Fatalf("expected login unreadMessages=1, got %d (%s)", loginResp.UnreadMessages, recLogin.Body.String())
	}

	// Verify static config ETag + 304 Not Modified
	recCfg := doJSONReq(t, h, http.MethodGet, "/api/config/titles", "", nil)
	if recCfg.Code != http.StatusOK {
		t.Fatalf("expected 200 for /api/config/titles, got %d", recCfg.Code)
	}
	etag := recCfg.Header().Get("ETag")
	if etag == "" {
		t.Fatalf("expected non-empty ETag on /api/config/titles")
	}
	req304 := httptest.NewRequest(http.MethodGet, "/api/config/titles", nil)
	req304.Header.Set("If-None-Match", etag)
	rec304 := httptest.NewRecorder()
	h.ServeHTTP(rec304, req304)
	if rec304.Code != http.StatusNotModified {
		t.Fatalf("expected 304 Not Modified when If-None-Match=%q, got %d", etag, rec304.Code)
	}

	// Verify /api/rooms/{id}/alive backfills PlayerRuntime career brief and stays consistent
	rm, _ := rooms.CreateRoomWithOwner("优化测试房", "quick", "管理员", authAdmin.User.ID, true)
	rm.Sim.AddPlayerWithUser(authPlayer.User.ID, "玩家甲", "m_0.gif", 1)
	recAlive1 := doJSONReq(t, h, http.MethodGet, "/api/rooms/"+rm.ID+"/alive", "", nil)
	recAlive2 := doJSONReq(t, h, http.MethodGet, "/api/rooms/"+rm.ID+"/alive", "", nil)
	if recAlive1.Code != http.StatusOK || recAlive2.Code != http.StatusOK {
		t.Fatalf("alive endpoint failed: %d / %d", recAlive1.Code, recAlive2.Code)
	}
	if !strings.Contains(recAlive2.Body.String(), `"username":"opt_player"`) {
		t.Fatalf("expected cached username opt_player in second /alive response, got %s", recAlive2.Body.String())
	}

	// Verify lean /api/lobby/overview omits bloated winnerJson & invalidates on match settlement
	recOv1 := doJSONReq(t, h, http.MethodGet, "/api/lobby/overview", "", nil)
	if recOv1.Code != http.StatusOK {
		t.Fatalf("overview 1 failed: %d", recOv1.Code)
	}
	prevVer := rooms.ArchiveVersion()
	if _, err := rooms.CreateRoom("立即终局房", "quick", "管理员"); err != nil {
		t.Fatalf("create room failed: %v", err)
	}
	allRooms := rooms.ListRooms()
	var endRoomID string
	for _, item := range allRooms {
		if item.Name == "立即终局房" {
			endRoomID = item.ID
			break
		}
	}
	if endRoomID == "" {
		t.Fatalf("expected 立即终局房 present")
	}
	for stage := 0; stage < 3; stage++ {
		if err := rooms.AdvanceRoom(endRoomID); err != nil {
			t.Fatalf("AdvanceRoom failed: %v", err)
		}
	}
	if rooms.ArchiveVersion() <= prevVer {
		t.Fatalf("expected ArchiveVersion to increment after settlement (%d -> %d)", prevVer, rooms.ArchiveVersion())
	}
	recOv2 := doJSONReq(t, h, http.MethodGet, "/api/lobby/overview", "", nil)
	if recOv2.Code != http.StatusOK {
		t.Fatalf("overview 2 failed: %d", recOv2.Code)
	}
	if strings.Contains(recOv2.Body.String(), `"winnerJson":"`) {
		t.Fatalf("expected lean overview recentMatches without bloated winnerJson")
	}
	var ov2 struct {
		RecentMatches []store.Match `json:"recentMatches"`
	}
	_ = json.Unmarshal(recOv2.Body.Bytes(), &ov2)
	if len(ov2.RecentMatches) == 0 || ov2.RecentMatches[0].RoomID != endRoomID {
		t.Fatalf("expected overview recentMatches cache invalidated and showing %s, got %+v", endRoomID, ov2.RecentMatches)
	}
}
