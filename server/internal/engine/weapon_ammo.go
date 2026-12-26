package engine

import (
	"fmt"

	"dts2d/internal/config"
)

func (w *SimWorld) syncActorGunStateLocked(a *Actor) {
	if a == nil {
		return
	}
	var wep *config.ItemSpec
	if a.Equipment != nil {
		wep = a.Equipment["weapon"]
	}
	rule := gunAmmoRuleForItem(wep)
	if !rule.IsGun && !rule.IsBow {
		a.MagAmmo = 0
		a.MagMax = 0
		return
	}
	if rule.InfiniteAmmo {
		a.MagAmmo = 0
		a.MagMax = 0
		return
	}
	if a.IsBot {
		capVal := rule.ReloadCap
		if capVal <= 0 {
			capVal = maxInt(12, weaponAmmoCount(wep))
		}
		a.MagMax = capVal
		if a.MagAmmo <= 0 && a.ReloadLeft == 0 {
			if cur := weaponAmmoCount(wep); cur > 0 {
				a.MagAmmo = cur
			} else {
				a.MagAmmo = capVal
			}
		}
		return
	}
	cur := weaponAmmoCount(wep)
	a.MagAmmo = cur
	if rule.CanReload {
		if rule.IsBow {
			a.MagMax = maxInt(rule.ReloadCap, cur)
		} else {
			a.MagMax = rule.ReloadCap
		}
	} else {
		a.MagMax = cur
	}
}

func (w *SimWorld) consumeGunAmmoLocked(a *Actor, shots int) {
	if a == nil || shots <= 0 {
		return
	}
	if a.IsBot {
		a.MagAmmo = maxInt(0, a.MagAmmo-shots)
		return
	}
	wep := a.Equipment["weapon"]
	rule := gunAmmoRuleForItem(wep)
	if (!rule.IsGun && !rule.IsBow) || rule.InfiniteAmmo {
		return
	}
	cur := weaponAmmoCount(wep)
	next := cur - shots
	if next <= 0 {
		if rule.IsBow {
			wep.Stack = 0 // finite bow keeps Stack=0 so it reloads with GA and never shatters or turns infinite
			a.MagAmmo = 0
			a.PendingBurstHits = 0
			a.BurstTracker = nil
			a.BurstWaveSeq = 0
			w.pushLog(a.ID, "combat", fmt.Sprintf("「%s」箭矢用光了！按 R 或拾取箭矢 (GA) 装填。", wep.Name))
			return
		}
		wep.Stack = -1 // legacy $weps = $nosta when ammo runs dry
		a.MagAmmo = 0
		a.PendingBurstHits = 0
		a.BurstTracker = nil
		a.BurstWaveSeq = 0
		w.pushLog(a.ID, "combat", fmt.Sprintf("「%s」弹药用光了！", wep.Name))
		return
	}
	wep.Stack = next
	a.MagAmmo = next
}

func (w *SimWorld) gunButtWearLocked(a *Actor) {
	if a == nil || a.IsBot || a.Equipment == nil {
		return
	}
	wep := a.Equipment["weapon"]
	if wep == nil || wep.Kind == "WN" || wep.Effect <= 0 {
		return
	}
	// Legacy revattr.func.php:532 + itemmain.func.php:1805: gun-butt strikes wear down weapon effect over repeated use.
	if w.rng.Intn(4) == 0 {
		wep.Effect = maxInt(0, wep.Effect-1)
		if wep.Effect <= 0 {
			oldName := wep.Name
			a.Equipment["weapon"] = w.gd.NewUnarmedWeapon()
			w.resetWeaponRuntimeLocked(a, "WN")
			w.pushLog(a.ID, "combat", fmt.Sprintf("「%s」用枪托过度砸击已损毁，切换为空手状态！", oldName))
		} else {
			w.pushLog(a.ID, "combat", fmt.Sprintf("使用「%s」枪托近战，武器效果下降 1（当前效 %d）。", wep.Name, wep.Effect))
		}
	}
}

func (w *SimWorld) findCompatibleAmmoSlot(a *Actor, wep *config.ItemSpec) int {
	if a == nil {
		return -1
	}
	rule := gunAmmoRuleForItem(wep)
	if (!rule.IsGun && !rule.IsBow) || !rule.CanReload || rule.AllowedKind == "" {
		return -1
	}
	for i, it := range a.Inventory {
		if it.Name != "" && it.Kind == rule.AllowedKind && it.Stack != 0 {
			return i
		}
	}
	return -1
}

func (w *SimWorld) hasAnyAmmoInBag(a *Actor) bool {
	if a == nil {
		return false
	}
	for _, it := range a.Inventory {
		if it.Name != "" && isAmmoKind(it.Kind) && it.Stack != 0 {
			return true
		}
	}
	return false
}

func (w *SimWorld) startReloadLocked(a *Actor, bagIdx int) bool {
	if a == nil || !a.Alive {
		return false
	}
	var wep *config.ItemSpec
	if a.Equipment != nil {
		wep = a.Equipment["weapon"]
	}
	rule := gunAmmoRuleForItem(wep)
	if !rule.IsGun && !rule.IsBow {
		return false
	}
	w.syncActorGunStateLocked(a)
	if rule.InfiniteAmmo {
		if !a.IsBot {
			w.pushLog(a.ID, "combat", fmt.Sprintf("「%s」自带无限箭矢，无需装填。", wep.Name))
		}
		return false
	}
	if !rule.CanReload {
		if !a.IsBot {
			w.pushLog(a.ID, "combat", fmt.Sprintf("「%s」带有【一发】属性，不能装填弹药。", wep.Name))
		}
		return false
	}
	if a.ReloadLeft > 0 {
		return false
	}
	if a.MagAmmo >= rule.ReloadCap {
		if !a.IsBot {
			w.pushLog(a.ID, "combat", fmt.Sprintf("「%s」当前弹药已满 (%d/%d)，不能再装弹。", wep.Name, a.MagAmmo, rule.ReloadCap))
		}
		return false
	}
	chosen := bagIdx
	if chosen >= 0 {
		if chosen >= len(a.Inventory) || a.Inventory[chosen].Name == "" {
			return false
		}
		picked := a.Inventory[chosen]
		if !isAmmoKind(picked.Kind) {
			return false
		}
		if picked.Kind != rule.AllowedKind {
			if !a.IsBot {
				w.pushLog(a.ID, "combat", fmt.Sprintf("枪械类型和弹药类型不匹配：「%s」需要 %s，不能装填「%s」(%s)。", wep.Name, rule.AllowedLabel, picked.Name, picked.Kind))
			}
			return false
		}
	} else if !a.IsBot {
		chosen = w.findCompatibleAmmoSlot(a, wep)
		if chosen < 0 {
			if w.hasAnyAmmoInBag(a) {
				w.pushLog(a.ID, "combat", fmt.Sprintf("背包内已有弹药与「%s」不匹配（需要 %s；空仓时左键将挥动枪托近战）！", wep.Name, rule.AllowedLabel))
			} else {
				w.pushLog(a.ID, "combat", fmt.Sprintf("背包内没有可用的 %s（空仓时左键将挥动枪托近战）！", rule.AllowedLabel))
			}
			return false
		}
	}
	wepKey := w.equippedWeaponKey(a)
	prof := w.gd.Weapons.Profiles[wepKey]
	reloadSec := prof.ReloadSec
	if reloadSec <= 0 {
		switch wepKey {
		case "WJ":
			reloadSec = 2.2
		case "WB":
			reloadSec = 1.2
		default:
			reloadSec = 1.8
		}
	}
	if actorHasSkill(a, "c4_stable", 4) {
		if lv := clampInt(a.SkillLevels["c4_stable"], 0, 6); lv > 0 {
			reloadSec *= 1.0 - 0.25*(float64(lv)/6.0)
		}
	}
	a.ReloadAmmoSlot = chosen
	a.ReloadLeft = reloadSec
	if !a.IsBot {
		w.pushLog(a.ID, "combat", fmt.Sprintf("为「%s」装填 %s 中 (%.1fs｜移速 -30%%)...", wep.Name, rule.AllowedLabel, reloadSec))
	}
	return true
}

func (w *SimWorld) completeReloadLocked(a *Actor) {
	if a == nil {
		return
	}
	var wep *config.ItemSpec
	if a.Equipment != nil {
		wep = a.Equipment["weapon"]
	}
	rule := gunAmmoRuleForItem(wep)
	if (!rule.IsGun && !rule.IsBow) || !rule.CanReload {
		a.ReloadAmmoSlot = -1
		return
	}
	if a.IsBot {
		capVal := rule.ReloadCap
		if capVal <= 0 {
			capVal = 12
		}
		a.MagMax = capVal
		a.MagAmmo = capVal
		a.ReloadAmmoSlot = -1
		return
	}
	cur := weaponAmmoCount(wep)
	need := rule.ReloadCap - cur
	if need <= 0 {
		a.ReloadAmmoSlot = -1
		w.syncActorGunStateLocked(a)
		return
	}
	loaded := 0
	imbuedFlag := ""
	// Try preferred slot first, then fall back to any matching ammo slot of exact AllowedKind
	trySlot := func(idx int) {
		if need <= 0 || idx < 0 || idx >= len(a.Inventory) {
			return
		}
		it := &a.Inventory[idx]
		if it.Name == "" || it.Kind != rule.AllowedKind {
			return
		}
		if rule.IsBow && imbuedFlag == "" {
			imbuedFlag = JudgeBowArrowElement(*it)
		}
		if it.Stack < 0 {
			loaded += need
			need = 0
			return
		}
		take := minInt(need, it.Stack)
		loaded += take
		need -= take
		it.Stack -= take
		if it.Stack <= 0 {
			w.clearBagSlotLocked(a, idx+2)
		}
	}
	if a.ReloadAmmoSlot >= 0 {
		trySlot(a.ReloadAmmoSlot)
	}
	for need > 0 {
		nextIdx := w.findCompatibleAmmoSlot(a, wep)
		if nextIdx < 0 {
			break
		}
		trySlot(nextIdx)
	}
	a.ReloadAmmoSlot = -1
	if loaded > 0 {
		wep.Stack = cur + loaded
		if rule.IsBow && imbuedFlag != "" && !hasFlagToken(wep.Flags, imbuedFlag) {
			cloned := append([]string(nil), wep.Flags...)
			wep.Flags = append(cloned, imbuedFlag)
			_ = wep.Compile()
		}
		w.syncActorGunStateLocked(a)
		if rule.IsBow {
			if imbuedFlag != "" {
				w.pushLog(a.ID, "combat", fmt.Sprintf("为「%s」补充了 %d 支 %s（附加特性），当前箭袋 %d/%d。", wep.Name, loaded, rule.AllowedLabel, wep.Stack, a.MagMax))
			} else {
				w.pushLog(a.ID, "combat", fmt.Sprintf("为「%s」补充了 %d 支 %s，当前箭袋 %d/%d。", wep.Name, loaded, rule.AllowedLabel, wep.Stack, a.MagMax))
			}
		} else {
			w.pushLog(a.ID, "combat", fmt.Sprintf("为「%s」装填完成：装入 %d 发 %s，当前残弹 %d/%d。", wep.Name, loaded, rule.AllowedLabel, wep.Stack, rule.ReloadCap))
		}
	} else {
		w.syncActorGunStateLocked(a)
		w.pushLog(a.ID, "combat", fmt.Sprintf("换弹结束，但背包内缺少可用的 %s。", rule.AllowedLabel))
	}
}

func (w *SimWorld) consumeWeaponStackOnAttackLocked(a *Actor) {
	if a == nil || a.IsBot {
		return
	}
	wep := a.Equipment["weapon"]
	if wep == nil || wep.Stack < 0 {
		return
	}
	wep.Stack--
	if wep.Stack <= 0 {
		oldName := wep.Name
		a.Equipment["weapon"] = w.gd.NewUnarmedWeapon()
		w.pushLog(a.ID, "combat", fmt.Sprintf("武器「%s」消耗殆尽，已切换为空手状态！", oldName))
	}
}
