package lobby_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/lobby"
	"dts2d/internal/store"
)

func TestPublicNewsPeekAndWinnerHistoryArchiveEndpoints(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	repo, err := store.OpenSQLite(ctx, filepath.Join(t.TempDir(), "archive_test.db"))
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	defer repo.Close()

	rooms := engine.NewRoomManager(ctx, gd, repo)
	srv := lobby.NewServer(gd, repo, rooms, "", "")
	srv.Auth = lobby.NewAuthService(repo, []byte("archive-test-secret"))
	h := srv.Routes()

	// Register admin & second player with distinct mottos and titles
	rec1 := doJSONReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]any{
		"username":    "victor_one",
		"password":    "pass1234",
		"displayName": "胜利者一号",
		"avatar":      "f_3.gif",
	})
	if rec1.Code != http.StatusCreated {
		t.Fatalf("register victor_one failed: %d %s", rec1.Code, rec1.Body.String())
	}
	var auth1 struct {
		Token string     `json:"token"`
		User  store.User `json:"user"`
	}
	_ = json.Unmarshal(rec1.Body.Bytes(), &auth1)
	if err := repo.UpdateUserProfileFull(ctx, auth1.User.ID, store.UserProfileUpdate{
		DisplayName:   "胜利者一号",
		Avatar:        "f_3.gif",
		Gender:        "f",
		Motto:         "这就是胜利者留给历史的留言！",
		ActiveTitleID: 5,
	}); err != nil {
		t.Fatalf("UpdateUserProfileFull failed: %v", err)
	}

	r, err := rooms.CreateRoomWithOwner("历史档案测试房", "quick", "胜利者一号", auth1.User.ID, true)
	if err != nil {
		t.Fatalf("CreateRoomWithOwner failed: %v", err)
	}

	sub1, _ := r.JoinOrResume("", auth1.User.ID, "胜利者一号", "f_3.gif", 2)
	sub2, _ := r.JoinOrResume("", 0, "沙包对手", "m_0.gif", 1)
	r.Sim.SetPlayerTitle(sub1.ActorID, "大逃杀老手", "tlime")
	r.Sim.SetPlayerDeclarations(sub1.ActorID, "这就是胜利者留给历史的留言！", "", "")
	r.Sim.CreateTeam(sub1.ActorID, "SoloSquad", "secretpw")
	r.Sim.SendChat(sub1.ActorID, "team", "TEAM_SECRET_HIDE_ME")
	r.Sim.SendChat(sub1.ActorID, "public", "OFFFIELD_VISIBLE_CHAT")

	// 1. Test /api/rooms/{id}/news while match is live (public, no auth token)
	recNews := doJSONReq(t, h, http.MethodGet, "/api/rooms/"+r.ID+"/news?mode=chat", "", nil)
	if recNews.Code != http.StatusOK {
		t.Fatalf("GET room news chat failed: %d %s", recNews.Code, recNews.Body.String())
	}
	bodyNews := recNews.Body.String()
	if strings.Contains(bodyNews, "TEAM_SECRET_HIDE_ME") {
		t.Fatalf("team chat leaked in public /news endpoint: %s", bodyNews)
	}
	if !strings.Contains(bodyNews, "OFFFIELD_VISIBLE_CHAT") {
		t.Fatalf("expected public chat in /news endpoint: %s", bodyNews)
	}
	recNewsEntry := doJSONReq(t, h, http.MethodGet, "/api/rooms/"+r.ID+"/news?mode=last&kind=entry", "", nil)
	if recNewsEntry.Code != http.StatusOK {
		t.Fatalf("GET room news entry filter failed: %d %s", recNewsEntry.Code, recNewsEntry.Body.String())
	}
	var entryResp struct {
		KindFilter string                  `json:"kindFilter"`
		LatestSeq  uint64                  `json:"latestSeq"`
		NewsNotice string                  `json:"newsNotice"`
		Counts     map[string]int          `json:"counts"`
		Events     []engine.MatchNewsEntry `json:"events"`
	}
	if err := json.Unmarshal(recNewsEntry.Body.Bytes(), &entryResp); err != nil {
		t.Fatalf("unmarshal filtered /news failed: %v", err)
	}
	if entryResp.KindFilter != "entry" || entryResp.LatestSeq == 0 || entryResp.NewsNotice == "" || entryResp.Counts["entry"] < 2 {
		t.Fatalf("unexpected filtered /news metadata: %+v", entryResp)
	}
	for _, ev := range entryResp.Events {
		if ev.MapID != 0 || ev.MapName != "" {
			t.Fatalf("entry news leaked player mapId/mapName: %+v", ev)
		}
	}
	recAfter := doJSONReq(t, h, http.MethodGet, fmt.Sprintf("/api/rooms/%s/news?mode=last&afterSeq=%d", r.ID, entryResp.LatestSeq), "", nil)
	if recAfter.Code != http.StatusOK || !strings.Contains(recAfter.Body.String(), `"totalCount":0`) {
		t.Fatalf("expected afterSeq=%d to yield 0 events, got %d %s", entryResp.LatestSeq, recAfter.Code, recAfter.Body.String())
	}

	// 2. Eliminate second player after Stage 2 (combo) -> triggers end2_last_survivor settlement + archive
	if err := rooms.AdvanceRoom(r.ID); err != nil {
		t.Fatalf("AdvanceRoom stage 1 failed: %v", err)
	}
	if err := rooms.AdvanceRoom(r.ID); err != nil {
		t.Fatalf("AdvanceRoom stage 2 failed: %v", err)
	}
	r.Leave(sub2)

	// 3. Query paginated /api/matches
	recList := doJSONReq(t, h, http.MethodGet, "/api/matches?limit=15&offset=0", "", nil)
	if recList.Code != http.StatusOK {
		t.Fatalf("GET /api/matches failed: %d %s", recList.Code, recList.Body.String())
	}
	var listResp struct {
		Total   int `json:"total"`
		Matches []struct {
			ID            int64  `json:"id"`
			WinnerName    string `json:"winnerName"`
			WinnerMotto   string `json:"winnerMotto"`
			HasWinnerInfo bool   `json:"hasWinnerInfo"`
			HasNewsLog    bool   `json:"hasNewsLog"`
			EndingType    string `json:"endingType"`
		} `json:"matches"`
	}
	if err := json.Unmarshal(recList.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("unmarshal /api/matches failed: %v", err)
	}
	if listResp.Total < 1 || len(listResp.Matches) < 1 {
		t.Fatalf("expected >= 1 finished archived match, got %+v", listResp)
	}
	latest := listResp.Matches[0]
	if latest.WinnerName != "胜利者一号" || latest.WinnerMotto != "这就是胜利者留给历史的留言！" || !latest.HasWinnerInfo || !latest.HasNewsLog {
		t.Fatalf("unexpected match summary row: %+v", latest)
	}

	// 4. Query detail /api/matches/{id}
	recDetail := doJSONReq(t, h, http.MethodGet, fmt.Sprintf("/api/matches/%d", latest.ID), "", nil)
	if recDetail.Code != http.StatusOK {
		t.Fatalf("GET /api/matches/%d failed: %d %s", latest.ID, recDetail.Code, recDetail.Body.String())
	}
	var detailResp struct {
		Match   map[string]any               `json:"match"`
		Winners []engine.WinnerActorSnapshot `json:"winners"`
		News    []engine.MatchNewsEntry      `json:"news"`
	}
	if err := json.Unmarshal(recDetail.Body.Bytes(), &detailResp); err != nil {
		t.Fatalf("unmarshal /api/matches/%d failed: %v", latest.ID, err)
	}
	if len(detailResp.Winners) != 1 || detailResp.Winners[0].Motto != "这就是胜利者留给历史的留言！" || len(detailResp.Winners[0].Equipment) == 0 {
		t.Fatalf("unexpected archived winner profile: %+v", detailResp.Winners)
	}
	if len(detailResp.News) == 0 {
		t.Fatalf("expected archived news events on match detail")
	}
	for _, ev := range detailResp.News {
		if strings.Contains(ev.Text, "TEAM_SECRET_HIDE_ME") {
			t.Fatalf("team chat leaked into persisted match archive: %+v", ev)
		}
	}

	// 5. POST /api/matches/{id}/manifesto enforces auth (401), winner-only (403), and persists summary/archive sync (200)
	manifestoPath := fmt.Sprintf("/api/matches/%d/manifesto", latest.ID)
	if rec401 := doJSONReq(t, h, http.MethodPost, manifestoPath, "", map[string]any{"text": "anon"}); rec401.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 unauthenticated manifesto edit, got %d", rec401.Code)
	}
	rec2 := doJSONReq(t, h, http.MethodPost, "/api/auth/register", "", map[string]any{
		"username":    "other_player",
		"password":    "pass1234",
		"displayName": "路人甲",
		"avatar":      "m_0.gif",
	})
	if rec2.Code != http.StatusCreated {
		t.Fatalf("register other_player failed: %d", rec2.Code)
	}
	var auth2 struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(rec2.Body.Bytes(), &auth2)
	if rec403 := doJSONReq(t, h, http.MethodPost, manifestoPath, auth2.Token, map[string]any{"text": "hijack"}); rec403.Code != http.StatusForbidden {
		t.Fatalf("expected 403 non-winner manifesto edit, got %d: %s", rec403.Code, rec403.Body.String())
	}

	prevVer := rooms.ArchiveVersion()
	newText := "这局全靠运气与直觉，下次再见！"
	rec200 := doJSONReq(t, h, http.MethodPost, manifestoPath, auth1.Token, map[string]any{"text": newText})
	if rec200.Code != http.StatusOK {
		t.Fatalf("expected 200 winner manifesto edit, got %d: %s", rec200.Code, rec200.Body.String())
	}
	if rooms.ArchiveVersion() <= prevVer {
		t.Fatalf("expected ArchiveVersion incremented after manifesto update (%d -> %d)", prevVer, rooms.ArchiveVersion())
	}
	recDetail2 := doJSONReq(t, h, http.MethodGet, fmt.Sprintf("/api/matches/%d", latest.ID), "", nil)
	var detailResp2 struct {
		Match struct {
			WinnerMotto string `json:"winnerMotto"`
		} `json:"match"`
		Winners []engine.WinnerActorSnapshot `json:"winners"`
	}
	if err := json.Unmarshal(recDetail2.Body.Bytes(), &detailResp2); err != nil {
		t.Fatalf("unmarshal updated match detail failed: %v", err)
	}
	if detailResp2.Match.WinnerMotto != newText || len(detailResp2.Winners) == 0 || detailResp2.Winners[0].Manifesto != newText {
		t.Fatalf("expected manifesto synced to summary and winner snapshot, got match=%+v winners=%+v", detailResp2.Match, detailResp2.Winners)
	}
}
