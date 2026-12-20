package engine

import "testing"

func TestNpcBaseStatsRestoredFromData(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 20261219, "standard")

	cases := []struct {
		typeID  int
		name    string
		wantHP  int
		wantAtt int
		wantDef int
	}{
		{90, "数据残影-A", 550, 120, 160},
		{91, "数据残影-？？？", 500, 130, 150},
		{92, "✦希望的焰火", 17, 27, 99999},
		{99, "迷之搬运工", 520, 80, 233},
		{2, "幻影斗将神 S.A.S", 2800, 750, 550},
		{11, "221", 2888, 88, 88},
		{11, "便当盒", 8888888, 88, 88888},
		{13, "妖精幻象-拉普尼", 480000, 400, 400},
		{5, "冴月 麟", 3333, 333, 333},
		{6, "Acg_Xilin", 8888, 400, 777},
		{14, "风纪委员 静流", 2800, 75, 75},
		{14, "守卫者 静流", 2200, 1470, 830},
		// E-14 scaled boss preserved intentionally
		{1, "红暮-自动托管", 2600, 74, 58},
	}

	for _, tc := range cases {
		def := w.findNpcDef(tc.typeID, tc.name)
		if def == nil {
			t.Fatalf("missing NPC def T%d %s", tc.typeID, tc.name)
		}
		a := w.spawnNpcFromDef(1, def, 30, 30)
		if a.MaxHP != tc.wantHP || a.BaseAtt != tc.wantAtt || a.BaseDef != tc.wantDef {
			t.Errorf("T%d %s stats = (%d HP, %d Att, %d Def), want (%d, %d, %d)",
				tc.typeID, tc.name, a.MaxHP, a.BaseAtt, a.BaseDef, tc.wantHP, tc.wantAtt, tc.wantDef)
		}
	}

	// Verify T14 Phase 2 evolution applies npcs.json stats
	hDef := w.findNpcDef(14, "讲解员 梦美")
	if hDef == nil {
		t.Fatal("missing 讲解员 梦美")
	}
	h := w.spawnNpcFromDef(1, hDef, 35, 35)
	if !w.tryEvolveNpcWithKiller(h, "tester") {
		t.Fatal("expected 讲解员 梦美 to evolve")
	}
	if h.MaxHP != 3700 || h.BaseAtt != 2840 || h.BaseDef != 1800 {
		t.Fatalf("evolved 战斗模式 梦美 stats = (%d HP, %d Att, %d Def), want (3700, 2840, 1800)",
			h.MaxHP, h.BaseAtt, h.BaseDef)
	}
}
