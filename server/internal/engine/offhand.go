package engine

import (
	"fmt"

	"dts2d/internal/config"
)

const OffhandHotbarSlot = 8

// SwapOffhandWeapon atomically swaps primary [1] ("weapon") and secondary [8] ("offhand").
// Gun magazine ammo stays stored inside each ItemSpec.Stack so no ammo is lost or duplicated.
func (w *SimWorld) SwapOffhandWeapon(id uint64) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return false
	}
	if a.Equipment == nil {
		a.Equipment = make(map[string]*config.ItemSpec)
	}
	mainWep := a.Equipment["weapon"]
	offWep := a.Equipment["offhand"]
	hasMain := mainWep != nil && mainWep.Name != "" && mainWep.Kind != "WN"
	hasOff := offWep != nil && offWep.Name != "" && offWep.Kind != "WN"
	if !hasMain && !hasOff {
		w.pushLog(id, "loot", "主副武器槽均为空手状态。")
		return false
	}

	if hasOff {
		cp := offWep.Clone()
		_ = cp.Compile()
		a.Equipment["weapon"] = &cp
	} else {
		a.Equipment["weapon"] = w.gd.NewUnarmedWeapon()
	}
	if hasMain {
		cp := mainWep.Clone()
		_ = cp.Compile()
		a.Equipment["offhand"] = &cp
	} else {
		delete(a.Equipment, "offhand")
	}

	newKey := w.equippedWeaponKey(a)
	w.resetWeaponRuntimeLocked(a, newKey)
	if a.ArmedSkillID != "" && w.gd != nil {
		if def := w.gd.SkillsByID[a.ArmedSkillID]; def != nil && !JudgeSkillWeaponMatch(def, newKey, a.IsBot) {
			a.ArmedSkillID = ""
		}
	}
	if hasMain && hasOff {
		w.pushLog(id, "loot", fmt.Sprintf("切换主/副武器：「%s」⇄「%s」。", a.Equipment["weapon"].Name, a.Equipment["offhand"].Name))
	} else if hasOff {
		w.pushLog(id, "loot", fmt.Sprintf("切换副武器「%s」至主手。", a.Equipment["weapon"].Name))
	} else {
		w.pushLog(id, "loot", fmt.Sprintf("将主武器「%s」收至副武器槽（主手空手）。", a.Equipment["offhand"].Name))
	}
	return true
}

func (w *SimWorld) equipOrSwapToOffhandLocked(a *Actor, item config.ItemSpec, srcLabel string) (displaced *config.ItemSpec, ok bool) {
	_ = item.Compile()
	if EquipSlotForKind(item.Kind) != "weapon" || item.Kind == "WN" {
		w.pushLog(a.ID, "loot", fmt.Sprintf("「%s」不是武器，无法放入副武器槽。", item.Name))
		return nil, false
	}
	if a.Equipment == nil {
		a.Equipment = make(map[string]*config.ItemSpec)
	}
	var oldOff *config.ItemSpec
	if cur := a.Equipment["offhand"]; cur != nil && cur.Name != "" && cur.Kind != "WN" {
		cp := cur.Clone()
		oldOff = &cp
	}
	cp := item.Clone()
	_ = cp.Compile()
	a.Equipment["offhand"] = &cp
	if oldOff != nil {
		if bagSlot := w.addBagItemLocked(a, *oldOff); bagSlot > 0 {
			w.pushLog(a.ID, "loot", fmt.Sprintf("%s「%s」装备至副武器槽，原副武器「%s」收入背包 %d 号位。", srcLabel, cp.Name, oldOff.Name, bagSlot))
			return nil, true
		}
		w.pushLog(a.ID, "loot", fmt.Sprintf("%s「%s」装备至副武器槽。", srcLabel, cp.Name))
		return oldOff, true
	}
	w.pushLog(a.ID, "loot", fmt.Sprintf("%s「%s」装备至副武器槽。", srcLabel, cp.Name))
	return nil, true
}

func (w *SimWorld) handleSwapOffhandSlotLocked(a *Actor, fromSlot, toSlot int) bool {
	if fromSlot != OffhandHotbarSlot && toSlot != OffhandHotbarSlot {
		return false
	}
	if a.Equipment == nil {
		a.Equipment = make(map[string]*config.ItemSpec)
	}
	// Primary [1] <-> Offhand [8]
	if (fromSlot == 1 && toSlot == OffhandHotbarSlot) || (fromSlot == OffhandHotbarSlot && toSlot == 1) {
		mainWep := a.Equipment["weapon"]
		offWep := a.Equipment["offhand"]
		hasMain := mainWep != nil && mainWep.Name != "" && mainWep.Kind != "WN"
		hasOff := offWep != nil && offWep.Name != "" && offWep.Kind != "WN"
		if !hasMain && !hasOff {
			return true
		}
		if hasOff {
			cp := offWep.Clone()
			a.Equipment["weapon"] = &cp
		} else {
			a.Equipment["weapon"] = w.gd.NewUnarmedWeapon()
		}
		if hasMain {
			cp := mainWep.Clone()
			a.Equipment["offhand"] = &cp
		} else {
			delete(a.Equipment, "offhand")
		}
		newKey := w.equippedWeaponKey(a)
		w.resetWeaponRuntimeLocked(a, newKey)
		w.pushLog(a.ID, "loot", "已交换主/副武器槽。")
		return true
	}
	// Offhand [8] -> Bag [2..7]
	if fromSlot == OffhandHotbarSlot && toSlot >= 2 && toSlot <= 7 {
		off := a.Equipment["offhand"]
		if off == nil || off.Name == "" || off.Kind == "WN" {
			return true
		}
		if dst, hasDst := w.bagSlotPtrLocked(a, toSlot); hasDst {
			_ = dst.Compile()
			if EquipSlotForKind(dst.Kind) != "weapon" || dst.Kind == "WN" {
				w.pushLog(a.ID, "loot", fmt.Sprintf("「%s」不是武器，无法与副武器槽交换。", dst.Name))
				return true
			}
			oldOff := off.Clone()
			newOff := dst.Clone()
			a.Equipment["offhand"] = &newOff
			w.setBagSlotLocked(a, toSlot, oldOff)
			w.pushLog(a.ID, "loot", fmt.Sprintf("交换副武器「%s」与背包 [%d]「%s」。", oldOff.Name, toSlot, newOff.Name))
			return true
		}
		copied := off.Clone()
		w.setBagSlotLocked(a, toSlot, copied)
		delete(a.Equipment, "offhand")
		w.pushLog(a.ID, "loot", fmt.Sprintf("已将副武器「%s」放入背包 %d 号位。", copied.Name, toSlot))
		return true
	}
	// Bag [2..7] -> Offhand [8]
	if toSlot == OffhandHotbarSlot && fromSlot >= 2 && fromSlot <= 7 {
		src, hasSrc := w.bagSlotPtrLocked(a, fromSlot)
		if !hasSrc {
			return true
		}
		_ = src.Compile()
		if EquipSlotForKind(src.Kind) != "weapon" || src.Kind == "WN" {
			w.pushLog(a.ID, "loot", fmt.Sprintf("「%s」不是武器，无法放入副武器槽。", src.Name))
			return true
		}
		newOff := src.Clone()
		if cur := a.Equipment["offhand"]; cur != nil && cur.Name != "" && cur.Kind != "WN" {
			oldOff := cur.Clone()
			a.Equipment["offhand"] = &newOff
			w.setBagSlotLocked(a, fromSlot, oldOff)
			w.pushLog(a.ID, "loot", fmt.Sprintf("副武器已切换为「%s」，原副武器「%s」放入背包 %d 号位。", newOff.Name, oldOff.Name, fromSlot))
		} else {
			a.Equipment["offhand"] = &newOff
			w.clearBagSlotLocked(a, fromSlot)
			w.pushLog(a.ID, "loot", fmt.Sprintf("已将「%s」装备至副武器槽。", newOff.Name))
		}
		return true
	}
	return true
}

func (w *SimWorld) dropOffhandLocked(a *Actor) {
	eq := a.Equipment["offhand"]
	if eq == nil || eq.Name == "" || eq.Kind == "WN" {
		w.pushLog(a.ID, "loot", "当前副武器槽为空。")
		return
	}
	dropped := eq.Clone()
	delete(a.Equipment, "offhand")
	if z := w.zones[a.MapID]; z != nil {
		gid := w.allocID()
		w.addGroundItemLocked(z, &GroundItem{ID: gid, Item: dropped, X: a.X, Y: a.Y, Tier: "ground"})
	}
	w.pushLog(a.ID, "loot", fmt.Sprintf("已将副武器「%s」丢弃至脚边地面。", dropped.Name))
}
