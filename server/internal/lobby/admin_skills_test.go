package lobby_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

func TestAdminConfigRefsSkillsAndDevNpcSkillValidation(t *testing.T) {
	srv, repo, _, user := setupEvalTestServer(t)
	if err := repo.UpdateUserRole(context.Background(), user.ID, "admin"); err != nil {
		t.Fatalf("UpdateUserRole: %v", err)
	}
	adminUser := *user
	adminUser.Role = "admin"
	adminTok, _, err := srv.Auth.SignAdminToken(&adminUser)
	if err != nil {
		t.Fatalf("SignAdminToken: %v", err)
	}
	adminH := srv.AdminRoutes()

	// 1. GET /api/admin/configs/refs returns skills dictionary.
	reqRefs := httptest.NewRequest(http.MethodGet, "/api/admin/configs/refs", nil)
	reqRefs.Header.Set("Authorization", "Bearer "+adminTok)
	recRefs := httptest.NewRecorder()
	adminH.ServeHTTP(recRefs, reqRefs)
	if recRefs.Code != http.StatusOK {
		t.Fatalf("refs status=%d body=%s", recRefs.Code, recRefs.Body.String())
	}
	var refs protocol.AdminConfigRefsResponse
	if err := json.Unmarshal(recRefs.Body.Bytes(), &refs); err != nil {
		t.Fatalf("decode refs: %v", err)
	}
	if len(refs.Skills) < 70 || !refs.Skills["npc_red_match_shield"].DIYAllowed || refs.Skills["s_hp"].DIYAllowed {
		t.Fatalf("unexpected skills refs: len=%d red=%+v shp=%+v",
			len(refs.Skills), refs.Skills["npc_red_match_shield"], refs.Skills["s_hp"])
	}

	// 2. POST /api/dev/npcs rejects player_only skill with HTTP 400.
	badNpc := config.NpcDef{
		Name:      "非法技能NPC",
		TypeID:    90,
		Stats:     config.NpcStats{HP: 500, MaxHP: 500, MaxSP: 200},
		AIProfile: config.NpcAIProfile{Tier: "minion"},
		Skills:    []config.NpcSkillGrant{{ID: "s_hp"}},
	}
	badBody, _ := json.Marshal(badNpc)
	reqBad := httptest.NewRequest(http.MethodPost, "/api/dev/npcs", bytes.NewReader(badBody))
	reqBad.Header.Set("Authorization", "Bearer "+adminTok)
	reqBad.Header.Set("Content-Type", "application/json")
	recBad := httptest.NewRecorder()
	adminH.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for player_only skill on NPC, got %d body=%s", recBad.Code, recBad.Body.String())
	}

	// 3. Note: we do not write a real NPC to server/data/npcs.json in unit tests to keep repo data clean.
}
