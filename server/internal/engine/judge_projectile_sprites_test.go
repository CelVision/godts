package engine

import "testing"

func TestJudgeProjectileSpriteKey(t *testing.T) {
	cases := []struct {
		kind, wk, shape, elem string
		want                  string
	}{
		{"thrown", "WC", "thrown", "", ""},
		{"arrow", "WB", "bullet", "", "proj_wb_arrow"},
		{"arrow", "WB", "bullet", "u", "proj_wb_arrow_fire"},
		{"arrow", "WB", "bullet", "p", "proj_wb_arrow_poison"},
		{"arrow", "WB", "bullet", "d", "proj_wb_arrow_blast"},
		{"arrow", "WB", "bullet", "e", "proj_wb_arrow_charge"},
		{"cannon", "WG", "cannon", "", "proj_wg_cannon"},
		{"shotgun", "WG", "pellet", "", "proj_wg_pellet"},
		{"gas", "WG", "gas", "", "proj_wg_gas"},
		{"bullet", "WG", "bullet", "", "proj_wg_bullet"},
		{"wf_orb", "WF", "amulet", "", "proj_wf_amulet"},
		{"wf_orb", "WF", "yinyang", "", "proj_wf_yinyang"},
		{"wf_orb", "WF", "", "", "proj_wf_talisman"},
		{"talisman", "WF", "", "", "proj_wf_talisman"},
	}
	for _, tc := range cases {
		if got := JudgeProjectileSpriteKey(tc.kind, tc.wk, tc.shape, tc.elem); got != tc.want {
			t.Fatalf("JudgeProjectileSpriteKey(%q,%q,%q,%q) = %q, want %q", tc.kind, tc.wk, tc.shape, tc.elem, got, tc.want)
		}
	}
}
