package lobby_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/lobby"
	"dts2d/internal/protocol"
	"dts2d/internal/store"
)

func copyDirRecursive(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.Create(target)
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, in)
		return err
	})
	if err != nil {
		t.Fatalf("copy dir %s -> %s: %v", src, dst, err)
	}
}

func TestDevRoomShellsAndAssetsAPI(t *testing.T) {
	tmpDir := t.TempDir()
	dataDir := filepath.Join(tmpDir, "data")
	copyDirRecursive(t, filepath.Join("..", "..", "data"), dataDir)

	gd, err := config.LoadAll(dataDir)
	if err != nil {
		t.Fatalf("load copied config: %v", err)
	}
	repo, err := store.OpenSQLite(context.Background(), filepath.Join(tmpDir, "test.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer repo.Close()

	webDir := filepath.Join(tmpDir, "dist-web")
	adminDir := filepath.Join(tmpDir, "dist-admin")
	_ = os.MkdirAll(filepath.Join(webDir, "assets", "tiles"), 0o755)
	_ = os.MkdirAll(filepath.Join(webDir, "assets", "room_shells"), 0o755)
	_ = os.MkdirAll(filepath.Join(webDir, "assets", "scene_layouts"), 0o755)
	_ = os.MkdirAll(adminDir, 0o755)
	_ = os.WriteFile(filepath.Join(webDir, "assets", "tiles", "m00_ground_base.png"), []byte("png"), 0o644)
	_ = os.WriteFile(filepath.Join(webDir, "assets", "room_shells", "test_hall.png"), []byte("png"), 0o644)
	_ = os.WriteFile(filepath.Join(webDir, "assets", "room_shells", "readme.txt"), []byte("txt"), 0o644)
	_ = os.WriteFile(filepath.Join(webDir, "assets", "scene_layouts", "m00.png"), []byte("ignored"), 0o644)

	rooms := engine.NewRoomManager(context.Background(), gd, repo)
	srv := lobby.NewServer(gd, repo, rooms, "", webDir)
	srv.SetAdminWebDir(adminDir)
	defer srv.Close()

	hash, err := lobby.HashPassword("secret123")
	if err != nil {
		t.Fatalf("hash pw: %v", err)
	}
	adminUser, err := repo.CreateUserWithMeta(context.Background(), "root_shells", hash, "Root", "admin", "f_0.gif")
	if err != nil {
		t.Fatalf("create admin: %v", err)
	}
	tok, _, err := srv.Auth.SignAdminToken(adminUser)
	if err != nil {
		t.Fatalf("sign admin token: %v", err)
	}
	h := srv.AdminRoutes()

	// 1. Unauthenticated requests rejected.
	if rec := doJSONReq(t, h, http.MethodGet, "/api/dev/room-shells", "", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauth room-shells, got %d", rec.Code)
	}
	if rec := doJSONReq(t, h, http.MethodGet, "/api/dev/assets/list", "", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauth assets/list, got %d", rec.Code)
	}

	// 2. PUT create & hot-reload RoomShellDef.
	shell := config.RoomShellDef{
		ShellID:    "test_hall",
		Name:       "测试大厅",
		PxPerMeter: 32,
		WorldW:     16,
		WorldH:     12,
		Visual:     config.VisualSpec{Asset: "/assets/room_shells/test_hall.png", Layer: "L2"},
		Colliders: []config.ShellColliderDef{
			{
				ID:            "north_wall",
				Shape:         "rect",
				X:             0,
				Y:             0,
				W:             16,
				H:             1.2,
				HeightClass:   "high",
				BlocksMove:    true,
				BlocksBullets: true,
				BlocksBlast:   true,
				BlocksVision:  true,
				CastsShadow:   true,
			},
		},
		DoorSlots: []config.ShellDoorSlot{
			{ID: "south_door", X: 6.5, Y: 10.8, W: 3.0, H: 1.2, DefaultDevice: "auto_door"},
		},
		InteriorZone: &config.ZoneRegion{
			ID:    "hall_in",
			Label: "测试大厅内部",
			Shape: "rect",
			X:     1.2,
			Y:     1.2,
			W:     13.6,
			H:     9.6,
			Tags:  []string{"indoor_shelter", "player_tp_safe"},
		},
	}
	recPut := doJSONReq(t, h, http.MethodPut, "/api/dev/room-shells/test_hall", tok, shell)
	if recPut.Code != http.StatusOK {
		t.Fatalf("PUT room shell failed: %d %s", recPut.Code, recPut.Body.String())
	}

	// 3. List & GET round-trip.
	recList := doJSONReq(t, h, http.MethodGet, "/api/dev/room-shells", tok, nil)
	if recList.Code != http.StatusOK {
		t.Fatalf("GET list failed: %d %s", recList.Code, recList.Body.String())
	}
	var listResp protocol.DevRoomShellsListResponse
	if err := json.Unmarshal(recList.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	found := false
	for _, s := range listResp.Shells {
		if s.ShellID == "test_hall" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected test_hall in room shells list, got %+v", listResp.Shells)
	}
	recGet := doJSONReq(t, h, http.MethodGet, "/api/dev/room-shells/test_hall", tok, nil)
	if recGet.Code != http.StatusOK {
		t.Fatalf("GET room shell failed: %d %s", recGet.Code, recGet.Body.String())
	}

	// 4. Reject bad ID & mismatched shellId.
	if rec := doJSONReq(t, h, http.MethodGet, "/api/dev/room-shells/Bad-ID", tok, nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid shellId, got %d", rec.Code)
	}

	// 5. Reference test_hall inside m34_valhalla via PUT /api/dev/templates/m34_valhalla (copied temp dir!).
	recTmpl := doJSONReq(t, h, http.MethodGet, "/api/dev/templates/m34_valhalla", tok, nil)
	if recTmpl.Code != http.StatusOK {
		t.Fatalf("GET m34_valhalla failed: %d %s", recTmpl.Code, recTmpl.Body.String())
	}
	var tmpl config.MapTemplate
	if err := json.Unmarshal(recTmpl.Body.Bytes(), &tmpl); err != nil {
		t.Fatalf("decode m34: %v", err)
	}
	tmpl.SchemaVersion = 2
	tmpl.RoomFrames = []config.RoomFramePlacement{{ID: "rf_1", ShellID: "test_hall", X: 20, Y: 20}}
	recSaveTmpl := doJSONReq(t, h, http.MethodPut, "/api/dev/templates/m34_valhalla", tok, tmpl)
	if recSaveTmpl.Code != http.StatusOK {
		t.Fatalf("PUT m34_valhalla failed: %d %s", recSaveTmpl.Code, recSaveTmpl.Body.String())
	}

	// 6. Deleting referenced shell must return 409 Conflict with ReferencedBy.
	recDelConflict := doJSONReq(t, h, http.MethodDelete, "/api/dev/room-shells/test_hall", tok, nil)
	if recDelConflict.Code != http.StatusConflict {
		t.Fatalf("expected 409 conflict when deleting referenced shell, got %d %s", recDelConflict.Code, recDelConflict.Body.String())
	}
	var conflict protocol.DevRoomShellDeleteConflictResponse
	if err := json.Unmarshal(recDelConflict.Body.Bytes(), &conflict); err != nil {
		t.Fatalf("decode conflict: %v", err)
	}
	if len(conflict.ReferencedBy) != 1 || conflict.ReferencedBy[0] != "m34_valhalla:rf_1" {
		t.Fatalf("unexpected referencedBy: %+v", conflict.ReferencedBy)
	}

	// 7. Unreference and delete cleanly.
	tmpl.RoomFrames = nil
	if rec := doJSONReq(t, h, http.MethodPut, "/api/dev/templates/m34_valhalla", tok, tmpl); rec.Code != http.StatusOK {
		t.Fatalf("unreference PUT failed: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doJSONReq(t, h, http.MethodDelete, "/api/dev/room-shells/test_hall", tok, nil); rec.Code != http.StatusOK {
		t.Fatalf("DELETE room shell failed: %d %s", rec.Code, rec.Body.String())
	}

	// 8. Assets list: category filter, PNG-only, excludes scene_layouts/.
	recAllAssets := doJSONReq(t, h, http.MethodGet, "/api/dev/assets/list", tok, nil)
	if recAllAssets.Code != http.StatusOK {
		t.Fatalf("GET assets/list failed: %d %s", recAllAssets.Code, recAllAssets.Body.String())
	}
	var allAssets protocol.DevAssetsListResponse
	if err := json.Unmarshal(recAllAssets.Body.Bytes(), &allAssets); err != nil {
		t.Fatalf("decode assets: %v", err)
	}
	if len(allAssets.Assets) != 2 {
		t.Fatalf("expected exactly 2 png assets (excluding scene_layouts & txt), got %+v", allAssets.Assets)
	}
	recCat := doJSONReq(t, h, http.MethodGet, "/api/dev/assets/list?category=room_shells", tok, nil)
	var catAssets protocol.DevAssetsListResponse
	_ = json.Unmarshal(recCat.Body.Bytes(), &catAssets)
	if len(catAssets.Assets) != 1 || catAssets.Assets[0].Path != "/assets/room_shells/test_hall.png" {
		t.Fatalf("unexpected filtered assets: %+v", catAssets.Assets)
	}
	if rec := doJSONReq(t, h, http.MethodGet, "/api/dev/assets/list?category=scene_layouts", tok, nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for forbidden category scene_layouts, got %d", rec.Code)
	}
}
