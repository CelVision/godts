package config

import (
	"strings"
	"testing"
)

func TestJudgeValidateItemIconsManifest(t *testing.T) {
	tmpls := map[string]*ItemTemplate{
		"con_hb_apple": {TemplateID: "con_hb_apple", Name: "苹果", Kind: "HB"},
		"con_pb_apple": {TemplateID: "con_pb_apple", Name: "苹果", Kind: "PB"},
		"con_hs_water": {TemplateID: "con_hs_water", Name: "水", Kind: "HS"},
		"con_ps_water": {TemplateID: "con_ps_water", Name: "水", Kind: "PS"},
		"itm_y_whet1":  {TemplateID: "itm_y_whet1", Name: "磨刀石", Kind: "Y"},
		"itm_y_whet2":  {TemplateID: "itm_y_whet2", Name: "磨刀石", Kind: "Y"},
		"wep_wg_gun":   {TemplateID: "wep_wg_gun", Name: "手枪", Kind: "WG"},
	}
	byName := map[string][]*ItemTemplate{
		"苹果":  {tmpls["con_hb_apple"], tmpls["con_pb_apple"]},
		"水":   {tmpls["con_hs_water"], tmpls["con_ps_water"]},
		"磨刀石": {tmpls["itm_y_whet1"], tmpls["itm_y_whet2"]},
		"手枪":  {tmpls["wep_wg_gun"]},
	}

	cases := []struct {
		name     string
		manifest ItemIconsManifest
		wantErr  string
	}{
		{
			name: "valid 1:N, dual view, and poison disguise parity",
			manifest: ItemIconsManifest{
				Version: "1.0",
				Items: []ItemIconAsset{
					{
						IconID:      "ico_itm_whetstone_000001",
						Asset:       "items/custom/special/ico_itm_whetstone_000001.webp",
						TemplateIDs: []string{"itm_y_whet1", "itm_y_whet2"},
					},
					{
						IconID:      "ico_con_apple_000002",
						Asset:       "items/custom/consumables/ico_con_apple_000002.webp",
						TemplateIDs: []string{"con_hb_apple", "con_pb_apple"},
					},
					{
						IconID:      "ico_wep_gun_000003",
						Asset:       "items/custom/weapons/ico_wep_gun_000003.webp",
						WorldAsset:  "items/custom/weapons/ico_wep_gun_000003_top.webp",
						ViewLayout:  "dual_side_top",
						TemplateIDs: []string{"wep_wg_gun"},
					},
				},
			},
		},
		{
			name: "reject duplicate templateId mapping",
			manifest: ItemIconsManifest{
				Items: []ItemIconAsset{
					{IconID: "ico_a", Asset: "items/a.webp", TemplateIDs: []string{"itm_y_whet1"}},
					{IconID: "ico_b", Asset: "items/b.webp", TemplateIDs: []string{"itm_y_whet1"}},
				},
			},
			wantErr: "mapped to multiple iconIds",
		},
		{
			name: "reject incomplete poison disguise",
			manifest: ItemIconsManifest{
				Items: []ItemIconAsset{
					{IconID: "ico_con_water", Asset: "items/w.webp", TemplateIDs: []string{"con_hs_water"}},
				},
			},
			wantErr: "poison disguise incomplete",
		},
		{
			name: "reject conflicting poison disguise iconIds",
			manifest: ItemIconsManifest{
				Items: []ItemIconAsset{
					{IconID: "ico_con_apple_a", Asset: "items/a.webp", TemplateIDs: []string{"con_hb_apple"}},
					{IconID: "ico_con_apple_b", Asset: "items/b.webp", TemplateIDs: []string{"con_pb_apple"}},
				},
			},
			wantErr: "poison disguise mismatch",
		},
		{
			name: "reject unsafe path traversal",
			manifest: ItemIconsManifest{
				Items: []ItemIconAsset{
					{IconID: "ico_bad_path", Asset: "../secret.webp", TemplateIDs: []string{"wep_wg_gun"}},
				},
			},
			wantErr: "unsafe or empty asset path",
		},
		{
			name: "reject unknown templateId",
			manifest: ItemIconsManifest{
				Items: []ItemIconAsset{
					{IconID: "ico_unknown", Asset: "items/x.webp", TemplateIDs: []string{"missing_tid"}},
				},
			},
			wantErr: "unknown templateId",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			errs := JudgeValidateItemIconsManifest(&tc.manifest, tmpls, byName)
			if tc.wantErr == "" && len(errs) > 0 {
				t.Fatalf("expected no errors, got %v", errs)
			}
			if tc.wantErr != "" {
				joined := strings.Join(errs, "; ")
				if !strings.Contains(joined, tc.wantErr) {
					t.Fatalf("expected error containing %q, got %q", tc.wantErr, joined)
				}
			}
		})
	}
}

func TestJudgeResolveItemIconID(t *testing.T) {
	byTID := map[string]string{"tid_1": "ico_tid_1"}
	byName := map[string]string{"苹果": "ico_apple", "旧名": "ico_old"}

	if got := JudgeResolveItemIconID(byTID, byName, "tid_1", "苹果", "苹果-改"); got != "ico_tid_1" {
		t.Fatalf("templateId must win, got %q", got)
	}
	if got := JudgeResolveItemIconID(byTID, byName, "tid_missing", "旧名", "新名"); got != "ico_old" {
		t.Fatalf("originName must win over renamed name, got %q", got)
	}
	if got := JudgeResolveItemIconID(byTID, byName, "", "", "苹果"); got != "ico_apple" {
		t.Fatalf("safe name fallback failed, got %q", got)
	}
	if got := JudgeResolveItemIconID(byTID, byName, "", "", "不存在"); got != "" {
		t.Fatalf("expected empty fallback, got %q", got)
	}
}
