package engine

import (
	"fmt"
	"strings"
)

func normalizeCompoundSubKey(ch byte) (string, bool) {
	switch ch {
	case 'P', 'K', 'C', 'G', 'J', 'D', 'F':
		return "W" + string(ch), true
	case 'B':
		return "WB", true
	default:
		return "", false
	}
}

// ParseCompoundWeaponKeys splits a 3-letter dual-mode weapon kind (e.g. "WGK", "WCP", "WDG")
// into its primary and secondary normalized weapon keys.
// Pure predicate: mutates no state and acquires no locks.
func ParseCompoundWeaponKeys(kind string) (primary, secondary string, isCompound bool) {
	k := strings.ToUpper(strings.TrimSpace(kind))
	if len(k) != 3 || k[0] != 'W' {
		return "", "", false
	}
	p, ok1 := normalizeCompoundSubKey(k[1])
	s, ok2 := normalizeCompoundSubKey(k[2])
	if !ok1 || !ok2 || p == s {
		return "", "", false
	}
	return p, s, true
}

func (w *SimWorld) compoundAltWeaponKeyLocked(a *Actor) string {
	if a == nil || a.Equipment == nil {
		return ""
	}
	wep := a.Equipment["weapon"]
	if wep == nil || wep.Kind == "" {
		return ""
	}
	primary, secondary, ok := ParseCompoundWeaponKeys(wep.Kind)
	if !ok {
		return ""
	}
	if a.WeaponModeIdx == 1 {
		return primary
	}
	return secondary
}

// ToggleCompoundWeaponMode switches a dual-mode compound weapon (w_compound / WXY) between
// its primary (0) and secondary (1) attack modules, preserving reload progress in the background.
func (w *SimWorld) ToggleCompoundWeaponMode(id uint64, delta int) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive || a.Equipment == nil {
		return false
	}
	wep := a.Equipment["weapon"]
	if wep == nil || wep.Kind == "" {
		return false
	}
	primary, secondary, isCompound := ParseCompoundWeaponKeys(wep.Kind)
	if !isCompound {
		return false
	}

	next := 1
	if a.WeaponModeIdx == 1 {
		next = 0
	}
	if delta == 0 && a.WeaponModeIdx == next {
		return false
	}
	a.WeaponModeIdx = next
	a.IsAimingThrow = false
	a.IsAtkCharging = false
	a.AtkChargeElapsed = 0
	a.ComboStep = 0
	a.PendingBurstHits = 0
	a.BurstTracker = nil
	a.BurstWaveSeq = 0

	activeKey := primary
	altKey := secondary
	if next == 1 {
		activeKey = secondary
		altKey = primary
	}
	if a.ArmedSkillID != "" && w.gd != nil {
		if def := w.gd.SkillsByID[a.ArmedSkillID]; def != nil && !JudgeSkillWeaponMatch(def, activeKey, a.IsBot) {
			a.ArmedSkillID = ""
		}
	}
	w.syncActorGunStateLocked(a)
	if !a.IsBot {
		w.pushLog(id, "combat", fmt.Sprintf("切换「%s」模组：%s → %s", wep.Name, WeaponKeyLabel(altKey), WeaponKeyLabel(activeKey)))
	}
	return true
}
