package lobby_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/lobby"
	"dts2d/internal/protocol"
	"dts2d/internal/store"
)

func TestAdminIsolationSecurityHeadersDBConfigsAuditAndBackups(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	tmpData := filepath.Join(t.TempDir(), "data")
	copyDataDirForTest(t, filepath.Join("..", "..", "data"), tmpData)

	gd, err := config.LoadAll(tmpData)
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	dbFile := filepath.Join(t.TempDir(), "admin_ops_test.db")
	repo, err := store.OpenSQLite(ctx, dbFile)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer repo.Close()

	adminWebDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(adminWebDir, "admin.html"), []byte("<!doctype html><title>ACFUN大逃杀2D · 管理后台</title>"), 0o644); err != nil {
		t.Fatal(err)
	}

	rooms := engine.NewRoomManager(ctx, gd, repo)
	srv := lobby.NewServer(gd, repo, rooms, "", "")
	srv.Auth = lobby.NewAuthService(repo, []byte("0123456789abcdef0123456789abcdef"))
	srv.SetAdminWebDir(adminWebDir)
	srv.SetAdminAddrMode("loopback")

	playerH := srv.Routes()
	adminH := srv.AdminRoutes()

	// 1. Register admin & player on player plane
	rAdm := doJSONReq(t, playerH, http.MethodPost, "/api/auth/register", "", map[string]any{
		"username": "ops_admin", "password": "secretPassword1",
	})
	if rAdm.Code != http.StatusCreated {
		t.Fatalf("register admin: %d %s", rAdm.Code, rAdm.Body.String())
	}
	var admPlayerAuth struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(rAdm.Body.Bytes(), &admPlayerAuth)

	rPly := doJSONReq(t, playerH, http.MethodPost, "/api/auth/register", "", map[string]any{
		"username": "ops_player", "password": "secretPassword2",
	})
	if rPly.Code != http.StatusCreated {
		t.Fatalf("register player: %d %s", rPly.Code, rPly.Body.String())
	}

	// 2. Player plane strictly returns 404 on admin/dev/settle routes
	for _, p := range []string{"/api/admin/overview", "/api/admin/db/tables", "/api/dev/maps", "/api/profile/rewards/settle"} {
		if rec := doJSONReq(t, playerH, http.MethodGet, p, admPlayerAuth.Token, nil); rec.Code != http.StatusNotFound {
			t.Fatalf("expected player plane %s -> 404, got %d", p, rec.Code)
		}
	}

	// 3. Optional second-factor DTS2D_ADMIN_ACCESS_KEY check + status endpoint
	t.Setenv("DTS2D_ADMIN_ACCESS_KEY", "top-secret-access-key")
	rStat := doJSONReq(t, adminH, http.MethodGet, "/api/admin/auth/status", "", nil)
	if rStat.Code != http.StatusOK || !strings.Contains(rStat.Body.String(), `"accessKeyRequired":true`) {
		t.Fatalf("unexpected auth status: %d %s", rStat.Code, rStat.Body.String())
	}
	// Missing accessKey must fail 401
	if rNoKey := doJSONReq(t, adminH, http.MethodPost, "/api/admin/auth/login", "", map[string]any{
		"username": "ops_admin", "password": "secretPassword1",
	}); rNoKey.Code != http.StatusUnauthorized {
		t.Fatalf("expected missing accessKey -> 401, got %d", rNoKey.Code)
	}
	// Correct accessKey succeeds and sets security headers
	rLogin := doJSONReq(t, adminH, http.MethodPost, "/api/admin/auth/login", "", map[string]any{
		"username": "ops_admin", "password": "secretPassword1", "accessKey": "top-secret-access-key",
	})
	if rLogin.Code != http.StatusOK {
		t.Fatalf("admin login with accessKey failed: %d %s", rLogin.Code, rLogin.Body.String())
	}
	if rLogin.Header().Get("X-Frame-Options") != "DENY" || rLogin.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("missing security headers on admin response: xfo=%q cc=%q", rLogin.Header().Get("X-Frame-Options"), rLogin.Header().Get("Cache-Control"))
	}
	var admLogin struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(rLogin.Body.Bytes(), &admLogin)

	// 4. Token scope isolation: admin token CANNOT be used on player /api/auth/me, and player token CANNOT be used on admin plane
	if rCross1 := doJSONReq(t, playerH, http.MethodGet, "/api/auth/me", admLogin.Token, nil); rCross1.Code != http.StatusUnauthorized {
		t.Fatalf("admin token on player /api/auth/me expected 401, got %d", rCross1.Code)
	}
	if rCross2 := doJSONReq(t, adminH, http.MethodGet, "/api/admin/auth/me", admPlayerAuth.Token, nil); rCross2.Code != http.StatusUnauthorized {
		t.Fatalf("player token on admin /api/admin/auth/me expected 401, got %d", rCross2.Code)
	}

	// 5. CSRF / Origin / Sec-Fetch-Site blocking on mutating requests
	csrfReq := httptest.NewRequest(http.MethodPost, "/api/admin/notice", strings.NewReader(`{"text":"evil"}`))
	csrfReq.Host = "127.0.0.1:9090"
	csrfReq.Header.Set("Authorization", "Bearer "+admLogin.Token)
	csrfReq.Header.Set("Origin", "https://evil.example.com")
	csrfRec := httptest.NewRecorder()
	adminH.ServeHTTP(csrfRec, csrfReq)
	if csrfRec.Code != http.StatusForbidden {
		t.Fatalf("expected mismatched Origin POST to fail 403, got %d", csrfRec.Code)
	}

	sfsReq := httptest.NewRequest(http.MethodPost, "/api/admin/notice", strings.NewReader(`{"text":"evil"}`))
	sfsReq.Header.Set("Authorization", "Bearer "+admLogin.Token)
	sfsReq.Header.Set("Sec-Fetch-Site", "cross-site")
	sfsRec := httptest.NewRecorder()
	adminH.ServeHTTP(sfsRec, sfsReq)
	if sfsRec.Code != http.StatusForbidden {
		t.Fatalf("expected Sec-Fetch-Site: cross-site to fail 403, got %d", sfsRec.Code)
	}

	// 6. Rate limiting after 5 failed admin login attempts from an isolated IP -> 429
	t.Setenv("DTS2D_ADMIN_ACCESS_KEY", "")
	doRateReq := func(pwd string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/admin/auth/login", strings.NewReader(`{"username":"rate_probe_user","password":"`+pwd+`"}`))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = "198.51.100.10:4242"
		rec := httptest.NewRecorder()
		adminH.ServeHTTP(rec, req)
		return rec
	}
	for i := 0; i < 5; i++ {
		bad := doRateReq("wrong-password")
		if bad.Code != http.StatusUnauthorized {
			t.Fatalf("expected failure #%d to be 401, got %d", i+1, bad.Code)
		}
	}
	locked := doRateReq("wrong-password")
	if locked.Code != http.StatusTooManyRequests || locked.Header().Get("Retry-After") == "" {
		t.Fatalf("expected 429 with Retry-After after 5 failures, got %d (%q)", locked.Code, locked.Header().Get("Retry-After"))
	}

	// 7. DB Explorer: whitelisted tables, password_hash redaction, read-only SQL guard
	rTables := doJSONReq(t, adminH, http.MethodGet, "/api/admin/db/tables", admLogin.Token, nil)
	if rTables.Code != http.StatusOK || !strings.Contains(rTables.Body.String(), `"users"`) {
		t.Fatalf("GET /api/admin/db/tables failed: %d %s", rTables.Code, rTables.Body.String())
	}
	if rBadTbl := doJSONReq(t, adminH, http.MethodGet, "/api/admin/db/tables/sqlite_master", admLogin.Token, nil); rBadTbl.Code != http.StatusBadRequest {
		t.Fatalf("expected non-whitelisted table rejected 400, got %d", rBadTbl.Code)
	}
	rUsers := doJSONReq(t, adminH, http.MethodGet, "/api/admin/db/tables/users?q=ops_", admLogin.Token, nil)
	if rUsers.Code != http.StatusOK {
		t.Fatalf("GET /api/admin/db/tables/users failed: %d %s", rUsers.Code, rUsers.Body.String())
	}
	if strings.Contains(rUsers.Body.String(), "hmac-sha256:") || !strings.Contains(rUsers.Body.String(), "[REDACTED]") {
		t.Fatalf("users table response leaked password_hash or missed [REDACTED]: %s", rUsers.Body.String())
	}

	// Read-only SQL rejects writes/pragmas/multi-statement and redacts password_hash
	for _, badSQL := range []string{
		"DELETE FROM users",
		"UPDATE users SET role='admin'",
		"PRAGMA table_info(users)",
		"SELECT 1; DROP TABLE users",
		"SELECT * FROM users; SELECT 1",
	} {
		rBadSQL := doJSONReq(t, adminH, http.MethodPost, "/api/admin/db/query", admLogin.Token, map[string]any{"sql": badSQL})
		if rBadSQL.Code != http.StatusBadRequest {
			t.Fatalf("expected dangerous SQL %q rejected 400, got %d", badSQL, rBadSQL.Code)
		}
	}
	rGoodSQL := doJSONReq(t, adminH, http.MethodPost, "/api/admin/db/query", admLogin.Token, map[string]any{
		"sql": "SELECT id, username, password_hash FROM users ORDER BY id ASC",
	})
	if rGoodSQL.Code != http.StatusOK {
		t.Fatalf("expected SELECT query 200, got %d: %s", rGoodSQL.Code, rGoodSQL.Body.String())
	}
	if strings.Contains(rGoodSQL.Body.String(), "hmac-sha256:") || !strings.Contains(rGoodSQL.Body.String(), "[REDACTED]") {
		t.Fatalf("SELECT SQL leaked password_hash or missed [REDACTED]: %s", rGoodSQL.Body.String())
	}

	// 8. Config Center: whitelist, refs dictionary, path traversal guard, SHA256 conflict, atomic save + rollback
	if rRefs404 := doJSONReq(t, playerH, http.MethodGet, "/api/admin/configs/refs", admLogin.Token, nil); rRefs404.Code != http.StatusNotFound {
		t.Fatalf("expected player plane /api/admin/configs/refs -> 404, got %d", rRefs404.Code)
	}
	if rRefs401 := doJSONReq(t, adminH, http.MethodGet, "/api/admin/configs/refs", admPlayerAuth.Token, nil); rRefs401.Code != http.StatusUnauthorized {
		t.Fatalf("expected player token /api/admin/configs/refs -> 401, got %d", rRefs401.Code)
	}
	rRefsOk := doJSONReq(t, adminH, http.MethodGet, "/api/admin/configs/refs", admLogin.Token, nil)
	if rRefsOk.Code != http.StatusOK {
		t.Fatalf("GET /api/admin/configs/refs failed: %d %s", rRefsOk.Code, rRefsOk.Body.String())
	}
	var refsResp protocol.AdminConfigRefsResponse
	if err := json.Unmarshal(rRefsOk.Body.Bytes(), &refsResp); err != nil {
		t.Fatalf("decode refs failed: %v", err)
	}
	if len(refsResp.Items) < 100 || len(refsResp.NPCs) == 0 || len(refsResp.Maps) == 0 {
		t.Fatalf("expected populated config refs, got items=%d npcs=%d maps=%d", len(refsResp.Items), len(refsResp.NPCs), len(refsResp.Maps))
	}

	rCfgList := doJSONReq(t, adminH, http.MethodGet, "/api/admin/configs", admLogin.Token, nil)
	if rCfgList.Code != http.StatusOK || !strings.Contains(rCfgList.Body.String(), `"audio.json"`) {
		t.Fatalf("GET /api/admin/configs failed: %d", rCfgList.Code)
	}
	for _, badPath := range []string{"../dts2d.env", "/etc/passwd", "audio.txt", "nested/deep/file.json"} {
		if rTrav := doJSONReq(t, adminH, http.MethodGet, "/api/admin/configs/file?path="+badPath, admLogin.Token, nil); rTrav.Code != http.StatusBadRequest {
			t.Fatalf("expected disallowed config path %q -> 400, got %d", badPath, rTrav.Code)
		}
	}
	rAudio := doJSONReq(t, adminH, http.MethodGet, "/api/admin/configs/file?path=audio.json", admLogin.Token, nil)
	if rAudio.Code != http.StatusOK {
		t.Fatalf("GET audio.json failed: %d %s", rAudio.Code, rAudio.Body.String())
	}
	var cfgFile protocol.AdminConfigFileContentResponse
	_ = json.Unmarshal(rAudio.Body.Bytes(), &cfgFile)
	if cfgFile.SHA256 == "" || cfgFile.Content == "" {
		t.Fatalf("expected sha256 & content for audio.json")
	}
	// Stale sha256 returns 409 Conflict
	if rStale := doJSONReq(t, adminH, http.MethodPut, "/api/admin/configs/file", admLogin.Token, map[string]any{
		"path": "audio.json", "content": cfgFile.Content, "expectedSha256": "0000",
	}); rStale.Code != http.StatusConflict {
		t.Fatalf("expected stale sha256 -> 409, got %d", rStale.Code)
	}
	// Invalid JSON rejected 400 and leaves disk intact
	if rBadJSON := doJSONReq(t, adminH, http.MethodPut, "/api/admin/configs/file", admLogin.Token, map[string]any{
		"path": "audio.json", "content": "{not-json", "expectedSha256": cfgFile.SHA256,
	}); rBadJSON.Code != http.StatusBadRequest {
		t.Fatalf("expected invalid JSON -> 400, got %d", rBadJSON.Code)
	}
	// Valid save succeeds & reloads
	if rSaveOk := doJSONReq(t, adminH, http.MethodPut, "/api/admin/configs/file", admLogin.Token, map[string]any{
		"path": "audio.json", "content": cfgFile.Content, "expectedSha256": cfgFile.SHA256,
	}); rSaveOk.Code != http.StatusOK || !strings.Contains(rSaveOk.Body.String(), `"reloaded":true`) {
		t.Fatalf("expected valid config save -> 200 reloaded, got %d %s", rSaveOk.Code, rSaveOk.Body.String())
	}

	// 9. User credits adjustment + password reset
	rCred := doJSONReq(t, adminH, http.MethodPost, "/api/admin/users/2/credits", admLogin.Token, map[string]any{
		"deltaCredits": 120, "deltaCredits2": 50, "note": "ops test",
	})
	if rCred.Code != http.StatusOK || !strings.Contains(rCred.Body.String(), `"credits":120`) {
		t.Fatalf("adjust credits failed: %d %s", rCred.Code, rCred.Body.String())
	}
	rPwd := doJSONReq(t, adminH, http.MethodPost, "/api/admin/users/2/password", admLogin.Token, map[string]any{
		"newPassword": "newSecretPassword99",
	})
	if rPwd.Code != http.StatusOK {
		t.Fatalf("reset password failed: %d %s", rPwd.Code, rPwd.Body.String())
	}
	rPlyNewLogin := doJSONReq(t, playerH, http.MethodPost, "/api/auth/login", "", map[string]any{
		"username": "ops_player", "password": "newSecretPassword99",
	})
	if rPlyNewLogin.Code != http.StatusOK {
		t.Fatalf("player login with reset password failed: %d", rPlyNewLogin.Code)
	}

	// 10. Online backups (SQLite VACUUM INTO + data tar.gz)
	rBkDB := doJSONReq(t, adminH, http.MethodPost, "/api/admin/backup/db", admLogin.Token, nil)
	if rBkDB.Code != http.StatusOK || !bytes.HasPrefix(rBkDB.Body.Bytes(), []byte("SQLite format 3\x00")) {
		t.Fatalf("backup DB failed or invalid sqlite header: code=%d len=%d", rBkDB.Code, rBkDB.Body.Len())
	}
	rBkData := doJSONReq(t, adminH, http.MethodPost, "/api/admin/backup/data", admLogin.Token, nil)
	if rBkData.Code != http.StatusOK {
		t.Fatalf("backup data failed: %d %s", rBkData.Code, rBkData.Body.String())
	}
	gzR, err := gzip.NewReader(bytes.NewReader(rBkData.Body.Bytes()))
	if err != nil {
		t.Fatalf("invalid gzip backup: %v", err)
	}
	tarR := tar.NewReader(gzR)
	jsonFiles := 0
	for {
		hdr, err := tarR.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("tar read error: %v", err)
		}
		if strings.HasSuffix(hdr.Name, ".env") || strings.HasSuffix(hdr.Name, ".db") {
			t.Fatalf("backup tar MUST NEVER include .env or .db files: %s", hdr.Name)
		}
		if strings.HasSuffix(hdr.Name, ".json") {
			jsonFiles++
		}
	}
	_ = gzR.Close()
	if jsonFiles == 0 {
		t.Fatalf("expected json config files inside data backup archive")
	}

	// 11. Audit logs populated
	rAudit := doJSONReq(t, adminH, http.MethodGet, "/api/admin/audit?limit=50", admLogin.Token, nil)
	if rAudit.Code != http.StatusOK || !strings.Contains(rAudit.Body.String(), `"backup.db"`) || !strings.Contains(rAudit.Body.String(), `"user.credits"`) {
		t.Fatalf("expected audit logs to record admin actions, got %d %s", rAudit.Code, rAudit.Body.String())
	}

	// 12. Admin SPA serving + logout token revocation
	rSPA := doJSONReq(t, adminH, http.MethodGet, "/", "", nil)
	if rSPA.Code != http.StatusOK || !strings.Contains(rSPA.Body.String(), "ACFUN大逃杀2D · 管理后台") || rSPA.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatalf("unexpected admin SPA response: code=%d xfo=%q body=%q", rSPA.Code, rSPA.Header().Get("X-Frame-Options"), rSPA.Body.String())
	}
	rLogout := doJSONReq(t, adminH, http.MethodPost, "/api/admin/auth/logout", admLogin.Token, nil)
	if rLogout.Code != http.StatusOK {
		t.Fatalf("logout failed: %d", rLogout.Code)
	}
	rAfterLogout := doJSONReq(t, adminH, http.MethodGet, "/api/admin/auth/me", admLogin.Token, nil)
	if rAfterLogout.Code != http.StatusUnauthorized {
		t.Fatalf("expected revoked admin token after logout -> 401, got %d", rAfterLogout.Code)
	}
}
