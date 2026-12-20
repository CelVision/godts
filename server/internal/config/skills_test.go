package config_test

import (
	"path/filepath"
	"testing"

	"dts2d/internal/config"
)

func TestSkillsCatalogAndNpcSkillValidation(t *testing.T) {
	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	if len(gd.Skills.Skills) < 70 {
		t.Fatalf("expected >=70 modular skill definitions loaded from skills.json, got %d", len(gd.Skills.Skills))
	}
	for _, id := range []string{
		"s_hp", "c1_def", "c4_sniper", "c7_shield", "c8_expert", "c8_infilt",
		"c10_insight", "c13_quick", "c13_wingchun", "c13_duel", "buff_shield",
		"npc_wep_swap", "npc_phase_evolve", "npc_red_match_shield", "npc_blue_minewall",
		"npc_stealth_mine_trail", "npc_direct_death_shot", "npc_valkyrie_charge",
		"npc_mina_disarm_steal", "title_dice_sight", "title_sense_boost",
	} {
		if _, ok := gd.SkillsByID[id]; !ok {
			t.Errorf("missing expected skill %q in SkillsByID", id)
		}
	}

	// ResolveNpcSkills normalizes legacy keys ("active-t" -> "active_t", "svars" -> "svar") and lets structured skills override.
	activeFalse := false
	def := &config.NpcDef{
		ClubSkills: map[string]any{
			"buff_shield": map[string]any{"svars": 1766},
			"c13_duel":    map[string]any{"active-t": 1},
			"c4_break":    map[string]any{"lvl": 3},
		},
		Skills: []config.NpcSkillGrant{
			{ID: "c4_break", Level: 2, Active: &activeFalse},
			{ID: "npc_red_match_shield"},
		},
	}
	resolved := config.ResolveNpcSkills(def)
	byID := make(map[string]config.NpcSkillGrant, len(resolved))
	for _, g := range resolved {
		byID[g.ID] = g
	}
	if byID["buff_shield"].Params["svar"] != 1766 {
		t.Fatalf("expected svars normalized to svar=1766, got %+v", byID["buff_shield"].Params)
	}
	if byID["c13_duel"].Params["active_t"] != 1 {
		t.Fatalf("expected active-t normalized to active_t=1, got %+v", byID["c13_duel"].Params)
	}
	if byID["c4_break"].Level != 2 || byID["c4_break"].Active == nil || *byID["c4_break"].Active {
		t.Fatalf("expected structured skills[] override to win on c4_break, got %+v", byID["c4_break"])
	}
	if _, ok := byID["npc_red_match_shield"]; !ok {
		t.Fatal("expected structured npc_red_match_shield present")
	}

	// ValidateNpcSkillGrants accepts shared + npc_only + status, rejects unknown / player_only / title_only.
	if err := gd.ValidateNpcSkillGrants([]config.NpcSkillGrant{
		{ID: "c4_sniper"},
		{ID: "npc_valkyrie_charge"},
		{ID: "buff_shield"},
	}); err != nil {
		t.Fatalf("expected valid DIY NPC skills accepted, got %v", err)
	}
	for _, bad := range []string{"nonexistent_skill", "s_hp", "title_dice_sight"} {
		if err := gd.ValidateNpcSkillGrants([]config.NpcSkillGrant{{ID: bad}}); err == nil {
			t.Errorf("expected ValidateNpcSkillGrants to reject %q", bad)
		}
	}
}
