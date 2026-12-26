package engine

import (
	"fmt"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

// HandleLoot checks the request against the same locked state used for the transfer.
func (w *SimWorld) HandleLoot(id uint64, command string, p protocol.LootPayload) {
	switch command {
	case "pickup_item":
		w.pickupGroundItem(id, p.ItemID, p.TargetSlot, p)
	case "loot_chest":
		w.lootChestItem(id, p.ChestID, p.ItemIdx, p.TargetSlot, p)
	case "loot_corpse":
		w.startLootCorpse(id, p.CorpseID, p.ItemIdx, p.TargetSlot, p)
	}
}

// StartLootCorpse immediately takes money (itemIdx == -1) or an item from a nearby corpse (no 0.8s channel CD).
// targetSlot == 1 equips weapons (or reloads compatible ammo);
// targetSlot == 8 equips weapons into the independent offhand slot;
// targetSlot in 2..7 merges compatible stacks or swaps/replaces that exact bag slot; 0 auto-picks/merges.
func (w *SimWorld) StartLootCorpse(id uint64, corpseID uint64, itemIdx int, targetSlot ...int) {
	dest := 0
	if len(targetSlot) > 0 {
		dest = targetSlot[0]
	}
	w.startLootCorpse(id, corpseID, itemIdx, dest, protocol.LootPayload{})
}

func (w *SimWorld) startLootCorpse(id, corpseID uint64, itemIdx, dest int, p protocol.LootPayload) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	z := w.zones[a.MapID]
	if z == nil {
		return
	}
	cp := z.Corpses[corpseID]
	if cp == nil {
		w.pushLog(id, "loot", "尸体已经消失或已被清理。")
		return
	}
	if TorusDistSq(a.X, a.Y, cp.X, cp.Y, MapSize) > CorpseInteractRadius*CorpseInteractRadius || segmentBlockedByVisionWall(z, a.X, a.Y, cp.X, cp.Y) {
		w.pushLog(id, "loot", "距离尸体过远或隔墙遮挡，请走近后再摸取。")
		return
	}
	if dest < 0 || dest > OffhandHotbarSlot {
		dest = 0
	}
	if itemIdx >= 0 {
		if itemIdx >= len(cp.Items) {
			return
		}
		if !w.checkLootLocked(a, &cp.Items[itemIdx], p) {
			return
		}
		targetItem := cp.Items[itemIdx].Clone()
		_ = targetItem.Compile()
		if dest == 1 {
			if isAmmoKind(targetItem.Kind) {
				if _, valid := w.validateDragReloadToWeaponLocked(a, targetItem); !valid {
					return
				}
			} else if EquipSlotForKind(targetItem.Kind) != "weapon" {
				w.pushLog(id, "loot", fmt.Sprintf("「%s」不是武器或可用弹药，无法放入 [1] 主武器槽位。", targetItem.Name))
				return
			}
		} else if dest == OffhandHotbarSlot && (EquipSlotForKind(targetItem.Kind) != "weapon" || targetItem.Kind == "WN") {
			w.pushLog(id, "loot", fmt.Sprintf("「%s」不是武器，无法放入副武器槽。", targetItem.Name))
			return
		}
	}
	w.lootCorpseLocked(a, z, corpseID, itemIdx, dest)
}

func (w *SimWorld) lootCorpseLocked(a *Actor, z *MapZone, corpseID uint64, itemIdx, dest int) {
	cp := z.Corpses[corpseID]
	if cp == nil {
		return
	}
	if !a.IsBot && a.Player != nil && cp.NpcType == 14 {
		a.Player.LootedN14Corpse = true
	}
	if itemIdx == -1 {
		if cp.Money > 0 {
			a.Money += cp.Money
			w.pushLog(a.ID, "loot", fmt.Sprintf("从「%s」尸体拿取 ￥%d。", cp.Name, cp.Money))
			cp.Money = 0
		}
	} else if itemIdx >= 0 && itemIdx < len(cp.Items) {
		item := cp.Items[itemIdx].Clone()
		_ = item.Compile()
		if dest == 1 {
			displaced, okEquip := w.equipOrMergeToWeaponLocked(a, z, item, "从尸体摸取")
			if okEquip {
				cp.Items = append(cp.Items[:itemIdx], cp.Items[itemIdx+1:]...)
				if displaced != nil {
					gid := w.allocID()
					w.addGroundItemLocked(z, &GroundItem{ID: gid, Item: *displaced, X: a.X, Y: a.Y, Tier: "ground"})
					w.pushLog(a.ID, "loot", fmt.Sprintf("原武器「%s」因包裹已满掉落在脚下。", displaced.Name))
				}
			}
		} else if dest == OffhandHotbarSlot {
			displaced, okEquip := w.equipOrSwapToOffhandLocked(a, item, "从尸体摸取")
			if okEquip {
				cp.Items = append(cp.Items[:itemIdx], cp.Items[itemIdx+1:]...)
				if displaced != nil {
					gid := w.allocID()
					w.addGroundItemLocked(z, &GroundItem{ID: gid, Item: *displaced, X: a.X, Y: a.Y, Tier: "ground"})
					w.pushLog(a.ID, "loot", fmt.Sprintf("原副武器「%s」因包裹已满掉落在脚下。", displaced.Name))
				}
			}
		} else if dest >= 2 && dest <= 7 {
			cp.Items = append(cp.Items[:itemIdx], cp.Items[itemIdx+1:]...)
			if existing, hasOld := w.bagSlotPtrLocked(a, dest); hasOld {
				_ = existing.Compile()
				if okMerge, _ := canMergeItems(existing, &item, true); okMerge {
					mergedStk, turnedPoison, anyPoison := mergeIntoItemLocked(existing, &item)
					w.pushLog(a.ID, "loot", formatManualMergeLog("从尸体摸取", item.Name, dest, mergedStk, turnedPoison, anyPoison))
				} else {
					oldItem := existing.Clone()
					w.setBagSlotLocked(a, dest, item)
					gid := w.allocID()
					w.addGroundItemLocked(z, &GroundItem{ID: gid, Item: oldItem, X: a.X, Y: a.Y, Tier: "ground"})
					w.pushLog(a.ID, "loot", fmt.Sprintf("从尸体摸取「%s」替换 %d 号位，「%s」掉落在脚边。", item.Name, dest, oldItem.Name))
				}
			} else {
				w.setBagSlotLocked(a, dest, item)
				w.pushLog(a.ID, "loot", fmt.Sprintf("从尸体摸取「%s」放入背包 %d 号位。", item.Name, dest))
			}
		} else if destKind, slot, merged, totalStk := w.acquireItemLocked(a, item); slot > 0 {
			cp.Items = append(cp.Items[:itemIdx], cp.Items[itemIdx+1:]...)
			w.pushLog(a.ID, "loot", formatAcquireLog("从尸体摸取", item.Name, destKind, slot, merged, totalStk))
		} else {
			w.pushLog(a.ID, "loot", "背包已满，请选择要替换的背包格。")
		}
	}
	if cp.Money == 0 && len(cp.Items) == 0 {
		delete(z.Corpses, cp.ID)
	}
}

// PickupGroundItem picks up a specific ground item within ItemPickupRadius.
// targetSlot == 0 auto-merges into matching [1] WC/WD/WF or bag [2..7] stacks before using lowest empty slot;
// targetSlot == 1 equips/merges weapons directly into [1] or loads compatible GB* ammo;
// targetSlot in 2..7 merges compatible stacks into that slot or replaces, dropping displaced item onto ground.
func (w *SimWorld) PickupGroundItem(id uint64, itemID uint64, targetSlot int) {
	w.pickupGroundItem(id, itemID, targetSlot, protocol.LootPayload{})
}

func (w *SimWorld) pickupGroundItem(id, itemID uint64, targetSlot int, p protocol.LootPayload) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	z := w.zones[a.MapID]
	if z == nil {
		return
	}
	gi := z.Items[itemID]
	if gi == nil {
		w.pushLog(id, "loot", "该地面物品已被其他人拾走。")
		return
	}
	if TorusDistSq(a.X, a.Y, gi.X, gi.Y, MapSize) > ItemPickupRadius*ItemPickupRadius || segmentBlockedByVisionWall(z, a.X, a.Y, gi.X, gi.Y) {
		w.pushLog(id, "loot", fmt.Sprintf("距离「%s」过远或隔墙遮挡，请靠近至 %.1fm 内无遮挡再拾取。", gi.Item.Name, ItemPickupRadius))
		return
	}

	// A ground ID is stable, including for unidentified supplies. Do not compare hidden data.
	if p.Source != nil || !w.checkLootLocked(a, &gi.Item, p) {
		return
	}
	if targetSlot == 1 {
		displaced, okEquip := w.equipOrMergeToWeaponLocked(a, z, gi.Item.Clone(), "直接拾取")
		if !okEquip {
			return
		}
		w.removeGroundItemLocked(z, itemID)
		if displaced != nil {
			dropID := w.allocID()
			w.addGroundItemLocked(z, &GroundItem{ID: dropID, Item: *displaced, X: a.X, Y: a.Y, Tier: "ground"})
			w.pushLog(id, "loot", fmt.Sprintf("原武器「%s」因包裹已满掉落在脚下。", displaced.Name))
		}
		return
	}

	if targetSlot == OffhandHotbarSlot {
		displaced, okEquip := w.equipOrSwapToOffhandLocked(a, gi.Item.Clone(), "直接拾取")
		if !okEquip {
			return
		}
		w.removeGroundItemLocked(z, itemID)
		if displaced != nil {
			dropID := w.allocID()
			w.addGroundItemLocked(z, &GroundItem{ID: dropID, Item: *displaced, X: a.X, Y: a.Y, Tier: "ground"})
			w.pushLog(id, "loot", fmt.Sprintf("原副武器「%s」因包裹已满掉落在脚下。", displaced.Name))
		}
		return
	}

	if targetSlot >= 2 && targetSlot <= 7 {
		picked := gi.Item.Clone()
		_ = picked.Compile()
		w.removeGroundItemLocked(z, itemID)
		if existing, hasOld := w.bagSlotPtrLocked(a, targetSlot); hasOld {
			_ = existing.Compile()
			if okMerge, _ := canMergeItems(existing, &picked, true); okMerge {
				mergedStk, turnedPoison, anyPoison := mergeIntoItemLocked(existing, &picked)
				w.pushLog(id, "loot", formatManualMergeLog("拾取", picked.Name, targetSlot, mergedStk, turnedPoison, anyPoison))
				return
			}
			oldItem := existing.Clone()
			w.setBagSlotLocked(a, targetSlot, picked)
			dropID := w.allocID()
			w.addGroundItemLocked(z, &GroundItem{ID: dropID, Item: oldItem, X: a.X, Y: a.Y, Tier: "ground"})
			w.pushLog(id, "loot", fmt.Sprintf("用「%s」替换 %d 号位并将「%s」丢在脚边。", picked.Name, targetSlot, oldItem.Name))
		} else {
			w.setBagSlotLocked(a, targetSlot, picked)
			w.pushLog(id, "loot", fmt.Sprintf("拾取「%s」放入背包 %d 号位。", picked.Name, targetSlot))
		}
		return
	}

	// Smart auto-pickup (targetSlot == 0): auto-merge matching stacks first, else lowest empty slot; never overwrite slot 7 when full.
	if destKind, slot, merged, totalStk := w.acquireItemLocked(a, gi.Item.Clone()); slot > 0 {
		w.removeGroundItemLocked(z, itemID)
		w.pushLog(id, "loot", formatAcquireLog("拾取", gi.Item.Name, destKind, slot, merged, totalStk))
		return
	}
	w.pushLog(id, "loot", fmt.Sprintf("包裹已满，无法自动拾取「%s」（请从黄框/附近栏拖至 2~7 号槽位替换）。", gi.Item.Name))
}

// LootChestItem extracts an item directly from an opened chest container within ChestOpenRadius.
func (w *SimWorld) LootChestItem(id uint64, chestID uint64, itemIdx int, targetSlot int) {
	w.lootChestItem(id, chestID, itemIdx, targetSlot, protocol.LootPayload{})
}

func (w *SimWorld) lootChestItem(id, chestID uint64, itemIdx, targetSlot int, p protocol.LootPayload) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	z := w.zones[a.MapID]
	if z == nil {
		return
	}
	var target *Chest
	for _, ch := range z.Chests {
		if ch.ID == chestID {
			target = ch
			break
		}
	}
	if target == nil {
		return
	}
	if JudgeContainerDormant(target.Dormant, target.UnlockStage, w.Match.RestrictStage) {
		w.pushLog(id, "system", fmt.Sprintf("「%s」目前处于封锁休眠态，需等待禁区第 %d 阶段广播解锁。", chestDisplayLabel(target), target.UnlockStage))
		return
	}
	if !target.Opened {
		w.pushLog(id, "loot", fmt.Sprintf("「%s」尚未开启，请先按交互键%s。", chestDisplayLabel(target), chestDisplayVerb(target)))
		return
	}
	if chestDistanceSq(a.X, a.Y, target) > ChestOpenRadius*ChestOpenRadius || chestBlockedByVisionWall(z, a.X, a.Y, target) {
		w.pushLog(id, "loot", "距离宝箱过远或视线受墙体阻挡，请走近无遮挡位置后再拿取。")
		return
	}
	if itemIdx < 0 || itemIdx >= len(target.Items) || !w.checkLootLocked(a, &target.Items[itemIdx], p) {
		return
	}
	w.lootChestItemLocked(a, z, target, itemIdx, targetSlot)
}

func (w *SimWorld) lootChestItemLocked(a *Actor, z *MapZone, ch *Chest, itemIdx int, targetSlot int) {
	if itemIdx < 0 || itemIdx >= len(ch.Items) {
		return
	}
	item := ch.Items[itemIdx].Clone()
	_ = item.Compile()

	if targetSlot == 1 {
		displaced, okEquip := w.equipOrMergeToWeaponLocked(a, z, item, "从宝箱拿取")
		if !okEquip {
			return
		}
		ch.Items = append(ch.Items[:itemIdx], ch.Items[itemIdx+1:]...)
		if displaced != nil {
			ch.Items = append(ch.Items, *displaced)
			w.pushLog(a.ID, "loot", fmt.Sprintf("原武器「%s」暂存回箱内。", displaced.Name))
		}
		return
	}

	if targetSlot == OffhandHotbarSlot {
		displaced, okEquip := w.equipOrSwapToOffhandLocked(a, item, "从宝箱拿取")
		if !okEquip {
			return
		}
		ch.Items = append(ch.Items[:itemIdx], ch.Items[itemIdx+1:]...)
		if displaced != nil {
			ch.Items = append(ch.Items, *displaced)
			w.pushLog(a.ID, "loot", fmt.Sprintf("原副武器「%s」暂存回箱内。", displaced.Name))
		}
		return
	}

	if targetSlot >= 2 && targetSlot <= 7 {
		ch.Items = append(ch.Items[:itemIdx], ch.Items[itemIdx+1:]...)
		if existing, hasOld := w.bagSlotPtrLocked(a, targetSlot); hasOld {
			_ = existing.Compile()
			if okMerge, _ := canMergeItems(existing, &item, true); okMerge {
				mergedStk, turnedPoison, anyPoison := mergeIntoItemLocked(existing, &item)
				w.pushLog(a.ID, "loot", formatManualMergeLog("从宝箱拿取", item.Name, targetSlot, mergedStk, turnedPoison, anyPoison))
				return
			}
			oldItem := existing.Clone()
			w.setBagSlotLocked(a, targetSlot, item)
			ch.Items = append(ch.Items, oldItem)
			w.pushLog(a.ID, "loot", fmt.Sprintf("从宝箱拿取「%s」替换 %d 号位，「%s」换回箱内。", item.Name, targetSlot, oldItem.Name))
		} else {
			w.setBagSlotLocked(a, targetSlot, item)
			w.pushLog(a.ID, "loot", fmt.Sprintf("从宝箱拿取「%s」放入背包 %d 号位。", item.Name, targetSlot))
		}
		return
	}

	if destKind, slot, merged, totalStk := w.acquireItemLocked(a, item); slot > 0 {
		ch.Items = append(ch.Items[:itemIdx], ch.Items[itemIdx+1:]...)
		w.pushLog(a.ID, "loot", formatAcquireLog("从宝箱拿取", item.Name, destKind, slot, merged, totalStk))
		return
	}
	w.pushLog(a.ID, "loot", fmt.Sprintf("包裹已满，无法拿取「%s」（请从附近/扩展栏拖入 2~7 号位替换）。", item.Name))
}

func (w *SimWorld) checkLootLocked(a *Actor, source *config.ItemSpec, p protocol.LootPayload) bool {
	var dst *config.ItemSpec
	if p.TargetSlot >= 2 && p.TargetSlot <= 7 {
		if item, ok := w.bagSlotPtrLocked(a, p.TargetSlot); ok {
			dst = item
		}
	}
	if !JudgeLootUnchanged(source, dst, p) {
		w.pushLog(a.ID, "loot", "物资或背包已变化，请重新选择。")
		return false
	}
	if p.RequireMerge {
		if dst == nil || source == nil {
			return false
		}
		// Match the transfer path without changing either item on a rejected preview.
		incoming, held := source.Clone(), dst.Clone()
		_ = incoming.Compile()
		_ = held.Compile()
		if ok, _ := canMergeItems(&held, &incoming, false); !ok {
			w.pushLog(a.ID, "loot", "这两件物品无法自动合并，请选择其他格子。")
			return false
		}
	}
	return true
}
