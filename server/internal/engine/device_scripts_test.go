package engine

import (
	"testing"

	"dts2d/internal/config"
)

func TestJudgeDevicesPurePredicates(t *testing.T) {
	if got := JudgeVendingOffer("landmark_m32_scp294_main_machine"); !got.IsSCP294 || got.CostMoney != 100 || got.CooldownS != 5.0 {
		t.Fatalf("unexpected SCP-294 offer: %+v", got)
	}
	if got := JudgeVendingOffer("landmark_m02_vending_machine"); got.IsSCP294 || got.CostMoney != 50 {
		t.Fatalf("unexpected standard vending offer: %+v", got)
	}
	if !JudgeDeviceCooldownReady(10, 0) || !JudgeDeviceCooldownReady(10, 9.5) || JudgeDeviceCooldownReady(10, 11) {
		t.Fatalf("JudgeDeviceCooldownReady failed boundary check")
	}

	cases := []struct {
		state    string
		hasDaisy bool
		wantNext string
		wantOut  string
	}{
		{"idle", false, "echoed", "lore_hint"},
		{"idle", true, "echoed", "daisy_blessing"},
		{"echoed", false, "dormant", "resonance_heal"},
		{"dormant", true, "dormant", "already_dormant"},
		{"banished", true, "banished", "none"},
	}
	for _, tc := range cases {
		ns, out := JudgeKagariNextState(tc.state, tc.hasDaisy)
		if ns != tc.wantNext || out != tc.wantOut {
			t.Fatalf("JudgeKagariNextState(%q,%v)=(%q,%q), want (%q,%q)", tc.state, tc.hasDaisy, ns, out, tc.wantNext, tc.wantOut)
		}
	}
}

func TestInteractiveDeviceScriptsLive(t *testing.T) {
	gd, err := config.LoadAll("../../data")
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	w := NewSimWorldWithMode(gd, 20261223, "demo")
	pid := w.AddPlayerWithUser(993, "dev_tester", "m", 1)

	w.mu.Lock()
	a := w.actors[pid]
	a.MapID = 0
	a.X, a.Y = 45.0, 45.0
	a.Money = 200
	a.MaxHP, a.HP = 500, 200
	a.MaxSP, a.SP = 200, 100
	a.Ailments = "p"
	z := w.zones[0]
	z.Obstacles = nil
	z.Chests = nil
	z.Doors = nil
	z.Devices = nil
	w.spawnTemplateDevicesLocked(z, &config.MapTemplate{
		TemplateID: "test_scripts",
		Devices: []config.DeviceAnchor{
			{ID: "vend_294", DeviceKind: "landmark_m32_scp294_main_machine", X: 44.0, Y: 44.0, W: 2.0, H: 2.0},
			{ID: "safe_m05", DeviceKind: "landmark_m05_cipher_safe", X: 44.0, Y: 44.0, W: 2.0, H: 2.0},
			{ID: "pc_m19", DeviceKind: "landmark_m19_pc_link_terminal", X: 44.0, Y: 44.0, W: 2.0, H: 2.0},
			{ID: "kagari", DeviceKind: "landmark_m33_kagari_phantom", X: 44.0, Y: 44.0, W: 2.0, H: 2.0},
			{ID: "valhalla", DeviceKind: "landmark_m34_valhalla_central_shrine", X: 44.0, Y: 44.0, W: 2.0, H: 2.0},
		},
	})
	baseAtt, baseDef := a.BaseAtt, a.BaseDef
	a.Inventory = append(a.Inventory, gd.NewItemBySpec(config.ItemSpec{Name: "白色雏菊", Kind: "X", Effect: 1, Stack: 1}))
	w.mu.Unlock()

	// 1) SCP-294 deducts 100 money and grants a solvent drink.
	w.UseDevice(pid, "vend_294")
	w.mu.Lock()
	if a.Money != 100 {
		w.mu.Unlock()
		t.Fatalf("expected SCP-294 to charge 100 money, got %d left", a.Money)
	}
	w.mu.Unlock()

	// 2) m05 cipher safe deducts 25 SP once and flips state=unlocked.
	w.UseDevice(pid, "safe_m05")
	w.mu.Lock()
	if a.SP != 75 || z.Devices[1].State != "unlocked" {
		w.mu.Unlock()
		t.Fatalf("expected cipher safe unlocked with SP=75, got sp=%d state=%q", a.SP, z.Devices[1].State)
	}
	w.mu.Unlock()

	// 3) m19 PC link heals HP/SP & clears poison.
	w.UseDevice(pid, "pc_m19")
	w.mu.Lock()
	if a.HP != 320 || a.SP != 135 || a.Ailments != "" {
		w.mu.Unlock()
		t.Fatalf("expected PC terminal heal (+120 HP, +60 SP, clear ailments), got hp=%d sp=%d ail=%q", a.HP, a.SP, a.Ailments)
	}
	w.mu.Unlock()

	// 4) m33 Kagari 3-state FSM with daisy: idle -> echoed (+30 MaxHP/MaxSP & full heal) -> dormant!
	w.UseDevice(pid, "kagari")
	w.mu.Lock()
	if z.Devices[3].State != "echoed" || a.MaxHP != 530 || a.HP != 530 {
		w.mu.Unlock()
		t.Fatalf("expected kagari daisy blessing idle->echoed MaxHP=530 HP=530, got state=%q max=%d hp=%d",
			z.Devices[3].State, a.MaxHP, a.HP)
	}
	w.mu.Unlock()

	w.UseDevice(pid, "kagari")
	w.mu.Lock()
	if z.Devices[3].State != "dormant" {
		w.mu.Unlock()
		t.Fatalf("expected kagari echoed->dormant, got state=%q", z.Devices[3].State)
	}
	w.mu.Unlock()

	// 5) m34 Valhalla shrine boosts BaseAtt & BaseDef by +10 once.
	w.UseDevice(pid, "valhalla")
	w.mu.Lock()
	if a.BaseAtt != baseAtt+10 || a.BaseDef != baseDef+10 || z.Devices[4].State != "triggered" {
		w.mu.Unlock()
		t.Fatalf("expected valhalla shrine +10 att/def triggered, got att=%d def=%d state=%q",
			a.BaseAtt, a.BaseDef, z.Devices[4].State)
	}
	w.mu.Unlock()
}
