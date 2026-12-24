package engine

import (
	"fmt"

	"dts2d/internal/config"
)

var scp294SolventPool = []string{
	"溶剂SCP-294_PT_Poini_Kune",
	"溶剂SCP-294_PT_Arnval",
	"溶剂SCP-294_PT_Strarf",
	"溶剂SCP-294_PT_ErulTron",
}

func actorHasDaisyItem(a *Actor) bool {
	if a == nil {
		return false
	}
	for _, it := range a.Inventory {
		if it.Name != "" && JudgeItemIsDaisy(it.Name) {
			return true
		}
	}
	for _, eq := range a.Equipment {
		if eq != nil && eq.Name != "" && JudgeItemIsDaisy(eq.Name) {
			return true
		}
	}
	return false
}

func (w *SimWorld) executeDeviceScriptLocked(a *Actor, z *MapZone, dev *DeviceRuntime) {
	if a == nil || z == nil || dev == nil {
		return
	}
	if !JudgeDeviceCooldownReady(w.SimTimeSec, dev.NextReadySec) {
		rem := dev.NextReadySec - w.SimTimeSec
		w.pushLog(a.ID, "system", fmt.Sprintf("「%s」冷却中（还需 %.1fs）。", dev.Label, rem))
		return
	}

	switch dev.DeviceKind {
	case "landmark_vending":
		w.runVendingDeviceLocked(a, dev)
	case "landmark_terminal":
		w.runTerminalDeviceLocked(a, z, dev)
	case "landmark_event":
		w.runEventDeviceLocked(a, dev)
	default:
		w.pushLog(a.ID, "system", fmt.Sprintf("已与「%s」交互。", dev.Label))
	}
}

func (w *SimWorld) runVendingDeviceLocked(a *Actor, dev *DeviceRuntime) {
	offer := JudgeVendingOffer(dev.DeviceID)
	if a.Money < offer.CostMoney {
		w.pushLog(a.ID, "system", fmt.Sprintf("操作「%s」需要 %d 金钱（当前 %d）。", dev.Label, offer.CostMoney, a.Money))
		return
	}
	a.Money -= offer.CostMoney
	dev.NextReadySec = w.SimTimeSec + offer.CooldownS
	dev.State = "active"

	if offer.IsSCP294 {
		// Authentic integration with items_legacy_special.go useSCP294Solvent!
		name := scp294SolventPool[w.rng.Intn(len(scp294SolventPool))]
		item := w.gd.NewItemBySpec(config.ItemSpec{Name: name, Kind: "Y", Effect: 1, Stack: 1})
		w.giveItemOrDropLocked(a, item, dev.Label+"出货")
		return
	}

	switch dev.DeviceID {
	case "landmark_m11_meal_ticket_machine":
		item := w.gd.NewItemBySpec(config.ItemSpec{Name: "激辛麻婆豆腐", Kind: "HB", Effect: 180, Stack: 1})
		w.giveItemOrDropLocked(a, item, dev.Label+"出餐")
	case "landmark_m12_peach_vending_machine":
		item := w.gd.NewItemBySpec(config.ItemSpec{Name: "冰镇桃子果汁", Kind: "HB", Effect: 140, Stack: 1})
		w.giveItemOrDropLocked(a, item, dev.Label+"出货")
	default:
		item := w.gd.NewItemBySpec(config.ItemSpec{Name: "校内贩卖机饮料", Kind: "HB", Effect: 120, Stack: 1})
		w.giveItemOrDropLocked(a, item, dev.Label+"出货")
	}
}

func (w *SimWorld) runTerminalDeviceLocked(a *Actor, z *MapZone, dev *DeviceRuntime) {
	switch dev.DeviceID {
	case "landmark_m05_cipher_safe":
		if dev.State == "unlocked" {
			w.pushLog(a.ID, "system", fmt.Sprintf("「%s」已被破解开启过了。", dev.Label))
			return
		}
		const spCost = 25
		if a.SP < spCost {
			w.pushLog(a.ID, "system", fmt.Sprintf("破解「%s」需要消耗 %d 体力（当前 %d）。", dev.Label, spCost, a.SP))
			return
		}
		a.SP -= spCost
		dev.State = "unlocked"
		med := w.gd.NewItemBySpec(config.ItemSpec{Name: "超级治疗针", Kind: "HH", Effect: 640, Stack: 1})
		grenade := w.gd.NewItemBySpec(config.ItemSpec{Name: "高能手雷", Kind: "WD", Effect: 180, Stack: 3})
		w.giveItemOrDropLocked(a, med, "破解"+dev.Label)
		w.giveItemOrDropLocked(a, grenade, "破解"+dev.Label)
		return

	case "landmark_m19_pc_link_terminal":
		dev.NextReadySec = w.SimTimeSec + 15.0
		dev.State = "active"
		healHP := minInt(120, maxInt(0, a.MaxHP-a.HP))
		healSP := minInt(60, maxInt(0, a.MaxSP-a.SP))
		a.HP += healHP
		a.SP += healSP
		a.Ailments = ""
		w.pushLog(a.ID, "system", fmt.Sprintf("「%s」恢复程序完成：生命 +%d，体力 +%d，异常状态已清除。", dev.Label, healHP, healSP))
		return

	default: // landmark_m00_supply_terminal and generic radar terminals
		dev.NextReadySec = w.SimTimeSec + 20.0
		dev.State = "active"
		unopened := 0
		for _, ch := range z.Chests {
			if ch != nil && !ch.Opened && !JudgeContainerDormant(ch.Dormant, ch.UnlockStage, w.Match.RestrictStage) {
				unopened++
			}
		}
		hostiles := 0
		for _, b := range z.Actors {
			if b != nil && b.Alive && b.ID != a.ID {
				hostiles++
			}
		}
		spGain := minInt(15, maxInt(0, a.MaxSP-a.SP))
		a.SP += spGain
		w.pushLog(a.ID, "system", fmt.Sprintf("「%s」扫描完毕：本区剩余未开容器 %d 处，检测到活动信号 %d 个（体力 +%d）。",
			dev.Label, unopened, hostiles, spGain))
	}
}

func (w *SimWorld) runEventDeviceLocked(a *Actor, dev *DeviceRuntime) {
	switch dev.DeviceID {
	case "landmark_m33_kagari_phantom":
		hasDaisy := actorHasDaisyItem(a)
		nextState, outcome := JudgeKagariNextState(dev.State, hasDaisy)
		dev.State = nextState
		switch outcome {
		case "daisy_blessing":
			a.MaxHP += 30
			a.MaxSP += 30
			a.HP = a.MaxHP
			a.SP = a.MaxSP
			w.pushLog(a.ID, "system", "篝的虚影注视着你手中的花朵，轻声微笑——「新的记忆正在发芽。」（生命/体力上限 +30 并回满）")
		case "lore_hint":
			w.pushLog(a.ID, "system", "篝的虚影在花海中央静静回响：若能寻得丘上的四色雏菊或《生命理论》，或许能唤醒更深的记忆。")
		case "resonance_heal":
			healHP := minInt(60, maxInt(0, a.MaxHP-a.HP))
			healSP := minInt(60, maxInt(0, a.MaxSP-a.SP))
			a.HP += healHP
			a.SP += healSP
			dev.NextReadySec = w.SimTimeSec + 10.0
			w.pushLog(a.ID, "system", fmt.Sprintf("星光般的花瓣拂过肩头（生命 +%d，体力 +%d），虚影随之缓缓沉眠。", healHP, healSP))
		case "already_dormant":
			w.pushLog(a.ID, "system", "「篝的虚影」已沉入花海，仅余轻微的风声。")
		default:
			w.pushLog(a.ID, "system", "花海中央空无一物，只剩残余的星屑。")
		}
		return

	case "landmark_m34_valhalla_central_shrine":
		if dev.State == "triggered" {
			w.pushLog(a.ID, "system", "「英灵殿中央圣坛」已接受过本局试炼者的誓言。")
			return
		}
		dev.State = "triggered"
		a.BaseAtt += 10
		a.BaseDef += 10
		a.HP = minInt(a.MaxHP, a.HP+80)
		a.SP = minInt(a.MaxSP, a.SP+80)
		w.pushLog(a.ID, "system", "「英灵殿中央圣坛」回应了你的战意：基础攻防 +10，生命/体力恢复 80！")
		return

	default:
		w.pushLog(a.ID, "system", fmt.Sprintf("已与「%s」交互。", dev.Label))
	}
}
