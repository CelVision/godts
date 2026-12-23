package lobby_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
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

func TestDevInspectAPIAndAdminAssetFallback(t *testing.T) {
	dataDir := filepath.Join("..", "..", "data")
	gd, err := config.LoadAll(dataDir)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")
	repo, err := store.OpenSQLite(context.Background(), dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer repo.Close()

	rooms := engine.NewRoomManager(context.Background(), gd, repo)
	adminDir := filepath.Join(tmpDir, "dist-admin")
	webDir := filepath.Join(tmpDir, "dist-web")
	_ = os.MkdirAll(filepath.Join(adminDir, "assets"), 0o755)
	_ = os.MkdirAll(filepath.Join(webDir, "assets", "tiles"), 0o755)
	_ = os.MkdirAll(filepath.Join(webDir, "assets", "scene_layouts"), 0o755)
	_ = os.WriteFile(filepath.Join(adminDir, "admin.html"), []byte("<html>admin</html>"), 0o644)
	_ = os.WriteFile(filepath.Join(adminDir, "assets", "admin-test.js"), []byte("console.log('admin')"), 0o644)
	_ = os.WriteFile(filepath.Join(webDir, "assets", "tiles", "m21_ground_base.png"), []byte("pngstub"), 0o644)
	_ = os.WriteFile(filepath.Join(webDir, "assets", "scene_layouts", "m21_st_gradius.json"), []byte(`{"templateId":"m21_st_gradius"}`), 0o644)

	srv := lobby.NewServer(gd, repo, rooms, "", webDir)
	srv.SetAdminWebDir(adminDir)
	srv.InspectShotsDir = filepath.Join(tmpDir, "shots")
	defer srv.Close()

	// Seed admin account via store & sign admin token.
	hash, err := lobby.HashPassword("secret123")
	if err != nil {
		t.Fatalf("hash pw: %v", err)
	}
	adminUser, err := repo.CreateUserWithMeta(context.Background(), "root_insp", hash, "Root", "admin", "f_0.gif")
	if err != nil {
		t.Fatalf("create admin: %v", err)
	}
	adminTok, _, err := srv.Auth.SignAdminToken(adminUser)
	if err != nil {
		t.Fatalf("sign admin token: %v", err)
	}

	h := srv.AdminRoutes()

	// 1. Auth enforcement.
	if rec := doJSONReq(t, h, http.MethodGet, "/api/dev/inspect/maps", "", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without admin token, got %d", rec.Code)
	}

	// 2. List all templates.
	recList := doJSONReq(t, h, http.MethodGet, "/api/dev/inspect/maps", adminTok, nil)
	if recList.Code != http.StatusOK {
		t.Fatalf("list maps failed: %d %s", recList.Code, recList.Body.String())
	}
	var listResp protocol.DevInspectMapsResponse
	if err := json.Unmarshal(recList.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(listResp.Maps) < 35 {
		t.Fatalf("expected >= 35 templates, got %d", len(listResp.Maps))
	}

	// 3. Full unoccluded inspect snapshot for m21_st_gradius.
	recM21 := doJSONReq(t, h, http.MethodGet, "/api/dev/inspect/map/m21_st_gradius", adminTok, nil)
	if recM21.Code != http.StatusOK {
		t.Fatalf("inspect m21 failed: %d %s", recM21.Code, recM21.Body.String())
	}
	var m21Resp protocol.DevInspectMapResponse
	if err := json.Unmarshal(recM21.Body.Bytes(), &m21Resp); err != nil {
		t.Fatalf("decode m21: %v", err)
	}
	if m21Resp.Template == nil || m21Resp.Template.TemplateID != "m21_st_gradius" {
		t.Fatalf("unexpected template: %+v", m21Resp.Template)
	}
	if !m21Resp.Snapshot.StaticIncluded || m21Resp.Snapshot.Self.EnemyVisionM < 90 {
		t.Fatalf("expected full unoccluded snapshot, got StaticIncluded=%v vision=%v", m21Resp.Snapshot.StaticIncluded, m21Resp.Snapshot.Self.EnemyVisionM)
	}

	// 4. Reject path traversal & invalid PNG header.
	if rec := doJSONReq(t, h, http.MethodGet, "/api/dev/inspect/map/..%2Fm21", adminTok, nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for path traversal, got %d", rec.Code)
	}
	badReq := protocol.DevInspectScreenshotRequest{Variant: "overlay", DataURL: "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte("not-a-png"))}
	if rec := doJSONReq(t, h, http.MethodPost, "/api/dev/inspect/map/m21_st_gradius/screenshot", adminTok, badReq); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for fake png, got %d", rec.Code)
	}

	// 5. Screenshot round-trip with valid PNG magic.
	validPNG := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0, 0, 0, 0}
	okReq := protocol.DevInspectScreenshotRequest{Variant: "overlay", DataURL: "data:image/png;base64," + base64.StdEncoding.EncodeToString(validPNG)}
	recSave := doJSONReq(t, h, http.MethodPost, "/api/dev/inspect/map/m21_st_gradius/screenshot", adminTok, okReq)
	if recSave.Code != http.StatusOK {
		t.Fatalf("save screenshot failed: %d %s", recSave.Code, recSave.Body.String())
	}
	reqGet := httptest.NewRequest(http.MethodGet, "/api/dev/inspect/map/m21_st_gradius/screenshot?variant=overlay", nil)
	reqGet.Header.Set("Authorization", "Bearer "+adminTok)
	recGet := httptest.NewRecorder()
	h.ServeHTTP(recGet, reqGet)
	if recGet.Code != http.StatusOK || !bytes.Equal(recGet.Body.Bytes(), validPNG) {
		t.Fatalf("get screenshot mismatch: code=%d len=%d", recGet.Code, recGet.Body.Len())
	}

	// 6. Admin asset fallback serves admin JS without shadowing AND serves player assets + no-cache scene_layouts.
	recAdmJS := httptest.NewRecorder()
	h.ServeHTTP(recAdmJS, httptest.NewRequest(http.MethodGet, "/assets/admin-test.js", nil))
	if recAdmJS.Code != http.StatusOK || !strings.Contains(recAdmJS.Body.String(), "admin") {
		t.Fatalf("admin bundle shadowed or missing: %d %q", recAdmJS.Code, recAdmJS.Body.String())
	}
	recTile := httptest.NewRecorder()
	h.ServeHTTP(recTile, httptest.NewRequest(http.MethodGet, "/assets/tiles/m21_ground_base.png", nil))
	if recTile.Code != http.StatusOK || recTile.Body.String() != "pngstub" {
		t.Fatalf("player tile fallback failed: %d %q", recTile.Code, recTile.Body.String())
	}
	recLayout := httptest.NewRecorder()
	h.ServeHTTP(recLayout, httptest.NewRequest(http.MethodGet, "/assets/scene_layouts/m21_st_gradius.json", nil))
	if recLayout.Code != http.StatusOK || recLayout.Header().Get("Cache-Control") != "no-cache" {
		t.Fatalf("scene_layouts fallback/cache failed: %d cc=%q", recLayout.Code, recLayout.Header().Get("Cache-Control"))
	}

	// 7. GET /api/dev/prefabs returns L1/L2/L3 catalog summaries & m32 inspect exposes zoneRegions.
	recPref := doJSONReq(t, h, http.MethodGet, "/api/dev/prefabs", adminTok, nil)
	if recPref.Code != http.StatusOK {
		t.Fatalf("GET /api/dev/prefabs failed: %d %s", recPref.Code, recPref.Body.String())
	}
	var prefResp protocol.DevPrefabsResponse
	if err := json.Unmarshal(recPref.Body.Bytes(), &prefResp); err != nil {
		t.Fatalf("decode prefabs: %v", err)
	}
	if len(prefResp.Atoms) == 0 || len(prefResp.Rooms) == 0 || len(prefResp.Buildings) == 0 {
		t.Fatalf("expected non-empty L1/L2/L3 prefabs, got atoms=%d rooms=%d buildings=%d", len(prefResp.Atoms), len(prefResp.Rooms), len(prefResp.Buildings))
	}
	recM32 := doJSONReq(t, h, http.MethodGet, "/api/dev/inspect/map/m32_scp_facility", adminTok, nil)
	if recM32.Code != http.StatusOK {
		t.Fatalf("inspect m32 failed: %d %s", recM32.Code, recM32.Body.String())
	}
	var m32Resp protocol.DevInspectMapResponse
	if err := json.Unmarshal(recM32.Body.Bytes(), &m32Resp); err != nil {
		t.Fatalf("decode m32: %v", err)
	}
	hasSafe, hasNoTP := false, false
	for _, zr := range m32Resp.Snapshot.ZoneRegions {
		for _, tg := range zr.Tags {
			if tg == "player_tp_safe" {
				hasSafe = true
			}
			if tg == "no_player_tp" {
				hasNoTP = true
			}
		}
	}
	if !hasSafe || !hasNoTP {
		t.Fatalf("m32 inspect snapshot expected player_tp_safe & no_player_tp in zoneRegions, got %d regions (safe=%v noTP=%v)", len(m32Resp.Snapshot.ZoneRegions), hasSafe, hasNoTP)
	}
}
