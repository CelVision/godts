package lobby_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/lobby"
	"dts2d/internal/store"
)

func TestProfileTitlesAchievementsAndDailyAPIs(t *testing.T) {
	ctx := context.Background()
	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	repo, err := store.OpenSQLite(ctx, filepath.Join(t.TempDir(), "profile.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer repo.Close()

	rooms := engine.NewRoomManager(ctx, gd, repo)
	srv := lobby.NewServer(gd, repo, rooms, "", "")
	ts := httptest.NewServer(srv.Routes())
	defer ts.Close()

	// 1. Catalog endpoints return titles and achievements (masking hidden locked ones)
	tRec := doJSONReq(t, srv.Routes(), http.MethodGet, "/api/config/titles", "", nil)
	if tRec.Code != http.StatusOK {
		t.Fatalf("GET /api/config/titles status=%d: %s", tRec.Code, tRec.Body.String())
	}
	var titlesResp config.TitlesFile
	if err := json.Unmarshal(tRec.Body.Bytes(), &titlesResp); err != nil || len(titlesResp.Titles) < 10 {
		t.Fatalf("unexpected titles catalog: err=%v len=%d", err, len(titlesResp.Titles))
	}

	aRec := doJSONReq(t, srv.Routes(), http.MethodGet, "/api/config/achievements", "", nil)
	if aRec.Code != http.StatusOK {
		t.Fatalf("GET /api/config/achievements status=%d: %s", aRec.Code, aRec.Body.String())
	}
	var achResp config.AchievementsFile
	if err := json.Unmarshal(aRec.Body.Bytes(), &achResp); err != nil || len(achResp.Achievements) < 20 {
		t.Fatalf("unexpected achievements catalog: err=%v len=%d", err, len(achResp.Achievements))
	}
	for _, a := range achResp.Achievements {
		if a.Hidden {
			t.Fatalf("expected hidden locked achievement %d to be masked from catalog", a.ID)
		}
	}

	// 2. Register user & query /api/profile/me and public /api/profile/{username}
	regRec := doJSONReq(t, srv.Routes(), http.MethodPost, "/api/auth/register", "", map[string]any{
		"username":    "reimu",
		"password":    "pass1234",
		"displayName": "博丽灵梦",
		"avatar":      "f_1.gif",
	})
	if regRec.Code != http.StatusCreated {
		t.Fatalf("register failed: %d %s", regRec.Code, regRec.Body.String())
	}
	var authOut struct {
		Token string     `json:"token"`
		User  store.User `json:"user"`
	}
	_ = json.Unmarshal(regRec.Body.Bytes(), &authOut)

	meRec := doJSONReq(t, srv.Routes(), http.MethodGet, "/api/profile/me", authOut.Token, nil)
	if meRec.Code != http.StatusOK {
		t.Fatalf("GET /api/profile/me status=%d: %s", meRec.Code, meRec.Body.String())
	}
	var meOut struct {
		IsSelf         bool                      `json:"isSelf"`
		UnlockedTitles []store.UserTitleRecord   `json:"unlockedTitles"`
		ActiveTitle    *config.TitleSpec         `json:"activeTitle"`
		Daily          lobby.DailyChallengeState `json:"daily"`
	}
	_ = json.Unmarshal(meRec.Body.Bytes(), &meOut)
	if !meOut.IsSelf || meOut.ActiveTitle == nil || meOut.ActiveTitle.ID != 0 || len(meOut.UnlockedTitles) == 0 || !meOut.Daily.CanRefresh {
		t.Fatalf("unexpected /api/profile/me payload: %+v", meOut)
	}

	pubRec := doJSONReq(t, srv.Routes(), http.MethodGet, "/api/profile/reimu", "", nil)
	if pubRec.Code != http.StatusOK {
		t.Fatalf("GET /api/profile/reimu status=%d: %s", pubRec.Code, pubRec.Body.String())
	}
	var pubOut struct {
		IsSelf bool `json:"isSelf"`
	}
	_ = json.Unmarshal(pubRec.Body.Bytes(), &pubOut)
	if pubOut.IsSelf {
		t.Fatalf("expected unauthenticated public profile view to report isSelf=false")
	}

	// 3. Equipping an unowned title is forbidden (403); granting unlocks equipping; declarations & password save cleanly
	badTitle := doJSONReq(t, srv.Routes(), http.MethodPut, "/api/profile", authOut.Token, map[string]any{
		"activeTitleId": 5,
	})
	if badTitle.Code != http.StatusForbidden {
		t.Fatalf("expected equipping locked title 5 to return 403, got %d", badTitle.Code)
	}
	if err := repo.GrantUserTitle(ctx, authOut.User.ID, 5, "test"); err != nil {
		t.Fatalf("GrantUserTitle failed: %v", err)
	}
	saveRec := doJSONReq(t, srv.Routes(), http.MethodPut, "/api/profile", authOut.Token, map[string]any{
		"displayName":   "巫女灵梦",
		"gender":        "f",
		"motto":         "赛钱箱在这里",
		"killMsg":       "梦想封印",
		"lastWord":      "下次多投点香火钱",
		"activeTitleId": 5,
		"oldPassword":   "pass1234",
		"newPassword":   "newpass99",
	})
	if saveRec.Code != http.StatusOK {
		t.Fatalf("PUT /api/profile failed: %d %s", saveRec.Code, saveRec.Body.String())
	}
	var saveOut struct {
		User        store.User        `json:"user"`
		ActiveTitle *config.TitleSpec `json:"activeTitle"`
	}
	_ = json.Unmarshal(saveRec.Body.Bytes(), &saveOut)
	if saveOut.User.Motto != "赛钱箱在这里" || saveOut.User.ActiveTitleID != 5 || saveOut.ActiveTitle == nil || saveOut.ActiveTitle.ID != 5 {
		t.Fatalf("unexpected saved profile output: %+v", saveOut)
	}
	loginNew := doJSONReq(t, srv.Routes(), http.MethodPost, "/api/auth/login", "", map[string]any{
		"username": "reimu",
		"password": "newpass99",
	})
	if loginNew.Code != http.StatusOK {
		t.Fatalf("expected login with updated password to succeed, got %d", loginNew.Code)
	}

	// 4. Refresh daily draws 3 unique daily challenge IDs, and immediate repeat hits 429 cooldown
	ref1 := doJSONReq(t, srv.Routes(), http.MethodPost, "/api/profile/daily/refresh", authOut.Token, nil)
	if ref1.Code != http.StatusOK {
		t.Fatalf("first daily refresh failed: %d %s", ref1.Code, ref1.Body.String())
	}
	var refOut struct {
		Daily lobby.DailyChallengeState `json:"daily"`
	}
	_ = json.Unmarshal(ref1.Body.Bytes(), &refOut)
	if len(refOut.Daily.ActiveIDs) != 3 || refOut.Daily.CanRefresh {
		t.Fatalf("expected 3 drawn daily IDs and cooldown active, got %+v", refOut.Daily)
	}
	ref2 := doJSONReq(t, srv.Routes(), http.MethodPost, "/api/profile/daily/refresh", authOut.Token, nil)
	if ref2.Code != http.StatusTooManyRequests {
		t.Fatalf("expected immediate second daily refresh to return 429, got %d", ref2.Code)
	}

	// 5. Legacy achievement settlement + duplicate title -> 50 切糕 + daily cascade + exchange HTTP API
	setRes, err := srv.SettleAchievementProgress(ctx, authOut.User.ID, 0, 5, 2)
	if err != nil {
		t.Fatalf("SettleAchievementProgress ach 0 failed: %v", err)
	}
	if setRes.NewStage != 2 || setRes.GrantedCredits != 200 || setRes.GrantedCredits2 != 10 || len(setRes.GrantedTitles) != 1 || !setRes.GrantedTitles[0].NewlyGranted || setRes.GrantedTitles[0].TitleID != 1 {
		t.Fatalf("unexpected ach 0 stage 2 settlement: %+v", setRes)
	}

	// Re-granting already unlocked title 1 ("幻想") must convert to 50 切糕
	dupRes, err := srv.GrantTitleWithLegacyFallback(ctx, authOut.User.ID, 1, "dup_test")
	if err != nil {
		t.Fatalf("GrantTitleWithLegacyFallback failed: %v", err)
	}
	if dupRes.NewlyGranted || !dupRes.DuplicateConverted || dupRes.ConvertedQiegao != 50 {
		t.Fatalf("expected duplicate title to convert to 50 qiegao, got %+v", dupRes)
	}

	// Daily achievement 601 cascades +1 progress into achievement 600
	dailyRes, err := srv.SettleAchievementProgress(ctx, authOut.User.ID, 601, 10, 1)
	if err != nil {
		t.Fatalf("SettleAchievementProgress ach 601 failed: %v", err)
	}
	if dailyRes.DailyCascadeResult == nil || dailyRes.DailyCascadeResult.AchID != 600 || dailyRes.DailyCascadeResult.NewStage != 1 || dailyRes.DailyCascadeResult.ProgressNum != 1 {
		t.Fatalf("expected daily cascade into ach 600 stage 1, got %+v", dailyRes.DailyCascadeResult)
	}

	// Regular user credits=351, credits2=61 now -> exchange 1 切糕 -> +75 积分 -> credits=426, credits2=60
	exBad := doJSONReq(t, srv.Routes(), http.MethodPost, "/api/profile/credits/exchange", authOut.Token, map[string]any{
		"direction": "credits_to_qiegao",
		"amount":    100,
	})
	if exBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 100 credits exchange on 351 credits (>20%%) to fail 400, got %d: %s", exBad.Code, exBad.Body.String())
	}
	exOk := doJSONReq(t, srv.Routes(), http.MethodPost, "/api/profile/credits/exchange", authOut.Token, map[string]any{
		"direction": "qiegao_to_credits",
		"amount":    1,
	})
	if exOk.Code != http.StatusOK {
		t.Fatalf("expected qiegao_to_credits exchange 200, got %d: %s", exOk.Code, exOk.Body.String())
	}

	// /api/profile/rewards/settle is removed from player plane (404); admin plane requires admin token
	reg2 := doJSONReq(t, srv.Routes(), http.MethodPost, "/api/auth/register", "", map[string]any{
		"username":    "marisa",
		"password":    "pass1234",
		"displayName": "雾雨魔理沙",
		"avatar":      "f_2.gif",
	})
	if reg2.Code != http.StatusCreated {
		t.Fatalf("register marisa failed: %d %s", reg2.Code, reg2.Body.String())
	}
	var auth2 struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(reg2.Body.Bytes(), &auth2)
	if removed := doJSONReq(t, srv.Routes(), http.MethodPost, "/api/profile/rewards/settle", authOut.Token, map[string]any{
		"titleId": 1,
	}); removed.Code != http.StatusNotFound {
		t.Fatalf("expected /api/profile/rewards/settle on player plane to return 404, got %d", removed.Code)
	}
	adminH := srv.AdminRoutes()
	if forb := doJSONReq(t, adminH, http.MethodPost, "/api/admin/rewards/settle", auth2.Token, map[string]any{
		"titleId": 1,
	}); forb.Code != http.StatusUnauthorized {
		t.Fatalf("expected player token calling /api/admin/rewards/settle to get 401, got %d", forb.Code)
	}
	adminTok := loginAdminForTest(t, adminH, "reimu", "newpass99")
	admOk := doJSONReq(t, adminH, http.MethodPost, "/api/admin/rewards/settle", adminTok, map[string]any{
		"username": "marisa",
		"titleId":  2,
	})
	if admOk.Code != http.StatusOK {
		t.Fatalf("expected admin /api/admin/rewards/settle to succeed 200, got %d: %s", admOk.Code, admOk.Body.String())
	}
}
