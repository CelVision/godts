package engine

import (
	"testing"

	"dts2d/internal/config"
)

func TestParseCompoundWeaponKeys(t *testing.T) {
	cases := []struct {
		kind      string
		wantP     string
		wantS     string
		wantValid bool
	}{
		{"WCF", "WC", "WF", true},
		{"WCP", "WC", "WP", true},
		{"WDG", "WD", "WG", true},
		{"WFK", "WF", "WK", true},
		{"WGK", "WG", "WK", true},
		{"WKP", "WK", "WP", true},
		{"wbg", "WB", "WG", true},
		{" wk ", "", "", false},
		{"WKK", "", "", false},
		{"WBB", "", "", false},
		{"WCB", "WC", "WB", true},
		{"XKG", "", "", false},
		{"", "", "", false},
		{"WN", "", "", false},
		{"WG", "", "", false},
	}

	for _, tc := range cases {
		p, s, ok := ParseCompoundWeaponKeys(tc.kind)
		if ok != tc.wantValid || p != tc.wantP || s != tc.wantS {
			t.Errorf("ParseCompoundWeaponKeys(%q) = (%q, %q, %v), want (%q, %q, %v)",
				tc.kind, p, s, ok, tc.wantP, tc.wantS, tc.wantValid)
		}
	}
}

func TestToggleCompoundWeaponModeWGKAndClubMatch(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 20261219, "quick")

	pid := w.AddPlayer("compoundTester", "m_1.gif", 4) // Club 4 expects WG
	a := w.actors[pid]
	a.Equipment["weapon"] = &config.ItemSpec{
		Name:        "「安谧」",
		Kind:        "WGK",
		WeaponClass: "w_compound",
		Effect:      140,
		Stack:       20,
	}
	a.WeaponModeIdx = 0
	a.ArmedSkillID = "c4_sniper"

	w.mu.Lock()
	if got := w.equippedWeaponKey(a); got != "WG" {
		w.mu.Unlock()
		t.Fatalf("initial equippedWeaponKey = %q, want WG", got)
	}
	if alt := w.compoundAltWeaponKeyLocked(a); alt != "WK" {
		w.mu.Unlock()
		t.Fatalf("initial compoundAltWeaponKeyLocked = %q, want WK", alt)
	}
	if cls := w.weaponClassForActor(a); cls != config.DefaultWeaponClass("WG") {
		w.mu.Unlock()
		t.Fatalf("initial weaponClassForActor = %q, want %q", cls, config.DefaultWeaponClass("WG"))
	}
	if !w.isClubWeaponMatched(a) {
		w.mu.Unlock()
		t.Fatal("expected club 4 weapon matched in WG mode")
	}
	w.mu.Unlock()

	if !w.ToggleCompoundWeaponMode(pid, 1) {
		t.Fatal("expected ToggleCompoundWeaponMode to succeed for WGK")
	}

	w.mu.Lock()
	if a.WeaponModeIdx != 1 {
		w.mu.Unlock()
		t.Fatalf("WeaponModeIdx = %d, want 1", a.WeaponModeIdx)
	}
	if got := w.equippedWeaponKey(a); got != "WK" {
		w.mu.Unlock()
		t.Fatalf("switched equippedWeaponKey = %q, want WK", got)
	}
	if alt := w.compoundAltWeaponKeyLocked(a); alt != "WG" {
		w.mu.Unlock()
		t.Fatalf("switched compoundAltWeaponKeyLocked = %q, want WG", alt)
	}
	if cls := w.weaponClassForActor(a); cls != config.DefaultWeaponClass("WK") {
		w.mu.Unlock()
		t.Fatalf("switched weaponClassForActor = %q, want %q", cls, config.DefaultWeaponClass("WK"))
	}
	if w.isClubWeaponMatched(a) {
		w.mu.Unlock()
		t.Fatal("expected club 4 weapon unmatched in WK mode")
	}
	if a.ArmedSkillID != "" {
		w.mu.Unlock()
		t.Fatalf("expected incompatible ArmedSkillID cleared, got %q", a.ArmedSkillID)
	}
	view := w.toActorView(a, true)
	if view.WeaponKey != "WK" || view.WeaponModeIdx != 1 || view.WeaponAltKey != "WG" {
		w.mu.Unlock()
		t.Fatalf("unexpected ActorView mode fields: key=%q idx=%d alt=%q", view.WeaponKey, view.WeaponModeIdx, view.WeaponAltKey)
	}
	w.mu.Unlock()

	if !w.ToggleCompoundWeaponMode(pid, -1) {
		t.Fatal("expected toggle back to succeed")
	}
	w.mu.Lock()
	if a.WeaponModeIdx != 0 || w.equippedWeaponKey(a) != "WG" {
		w.mu.Unlock()
		t.Fatalf("expected mode reset to 0/WG, got %d/%q", a.WeaponModeIdx, w.equippedWeaponKey(a))
	}
	w.mu.Unlock()
}

func TestToggleCompoundWeaponModeWDGPreservesReloadAndRejectsNonCompound(t *testing.T) {
	gd := loadInternalTestData(t)
	w := NewSimWorldWithMode(gd, 20261219, "quick")

	pid := w.AddPlayer("wdgTester", "m_1.gif", 4)
	a := w.actors[pid]
	wep := &config.ItemSpec{
		Name:        "光子火箭",
		Kind:        "WDG",
		WeaponClass: "w_compound",
		Effect:      220,
		Stack:       6,
	}
	a.Equipment["weapon"] = wep
	a.WeaponModeIdx = 0
	a.ReloadLeft = 1.4
	a.MagMax = 6
	a.MagAmmo = 2

	rule := gunAmmoRuleForItem(wep)
	if !rule.IsGun || !rule.CanReload {
		t.Fatalf("expected WDG gunAmmoRule IsGun=true CanReload=true, got %+v", rule)
	}

	if !w.ToggleCompoundWeaponMode(pid, 1) {
		t.Fatal("expected WDG toggle to succeed")
	}
	w.mu.Lock()
	if a.ReloadLeft != 1.4 {
		w.mu.Unlock()
		t.Fatalf("expected ReloadLeft preserved at 1.4, got %v", a.ReloadLeft)
	}
	if got := w.equippedWeaponKey(a); got != "WG" {
		w.mu.Unlock()
		t.Fatalf("expected WDG secondary key WG, got %q", got)
	}
	w.mu.Unlock()

	a.Equipment["weapon"] = &config.ItemSpec{
		Name:   "普通铁剑",
		Kind:   "WK",
		Effect: 50,
		Stack:  10,
	}
	a.WeaponModeIdx = 0
	if w.ToggleCompoundWeaponMode(pid, 1) {
		t.Fatal("expected ToggleCompoundWeaponMode to reject non-compound WK weapon")
	}
	w.mu.Lock()
	view := w.toActorView(a, true)
	w.mu.Unlock()
	if view.WeaponAltKey != "" {
		t.Fatalf("expected empty WeaponAltKey for WK, got %q", view.WeaponAltKey)
	}
}
