package engine

import (
	"fmt"
	"math"
	"strings"

	"dts2d/internal/config"
)

// UseBagSlotBatch executes single or batch usage of instant maintenance/enhancement items.
// For quantity <= 1 (or non-batch-eligible items), it delegates directly to UseBagSlotWithTarget.
func (w *SimWorld) UseBagSlotBatch(id uint64, hotbarSlot, targetSlot int, textArg string, quantity int) {
	if quantity <= 1 {
		w.UseBagSlotWithTarget(id, hotbarSlot, targetSlot, textArg)
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	itemPtr, okSlot := w.bagSlotPtrLocked(a, hotbarSlot)
	if !okSlot {
		return
	}
	_ = itemPtr.Compile()
	policy := JudgeBatchUsePolicy(*itemPtr)
	if !policy.Eligible {
		w.mu.Unlock()
		w.UseBagSlotWithTarget(id, hotbarSlot, targetSlot, textArg)
		w.mu.Lock()
		return
	}
	runs := quantity
	if runs > policy.MaxQty {
		runs = policy.MaxQty
	}
	switch policy.Mode {
	case "whetstone":
		w.useWhetstoneBatchLocked(a, hotbarSlot, itemPtr, runs)
	case "nail":
		w.useNailBatchLocked(a, hotbarSlot, itemPtr, runs)
	case "needle":
		w.useArmorPatchBatchLocked(a, hotbarSlot, itemPtr, "body", "身体防具", "打补丁", runs)
	case "button":
		w.useArmorPatchBatchLocked(a, hotbarSlot, itemPtr, "head", "头部防具", "钉纽扣", runs)
	case "stat_att", "stat_def", "stat_mhp", "stat_msp", "stat_exp", "stat_all_prof", "book_prof":
		w.useStatOrBookBatchLocked(a, hotbarSlot, itemPtr, policy.Mode, runs)
	}
}

func (w *SimWorld) useWhetstoneBatchLocked(a *Actor, hotbarSlot int, stone *config.ItemSpec, runs int) {
	wep := a.Equipment["weapon"]
	if wep == nil || !strings.HasPrefix(wep.Kind, "WK") {
		w.pushLog(a.ID, "loot", "你未装备锐器（斩系武器），无法批量使用磨刀石。")
		return
	}
	if hasFlagToken(wep.Flags, "Z") || hasFlagToken(wep.Flags, "j") {
		w.pushLog(a.ID, "loot", fmt.Sprintf("「%s」无法被磨刀石继续打磨改造。", wep.Name))
		return
	}
	stoneName, beh, eff := stone.Name, stone.BehaviorID, stone.Effect
	startEff := wep.Effect
	okCnt, totalGain := 0, 0
	failed, broken := false, false
	for i := 0; i < runs && stone.Stack > 0; i++ {
		consumeOneItemStack(w, a, hotbarSlot, stone)
		if w.rng.Intn(100) >= 15 {
			okCnt++
			totalGain += eff
			wep.Effect += eff
			if !strings.Contains(wep.Name, "锋利的") && beh == config.BehaviorModWhetstone {
				wep.Name = "锋利的" + wep.Name
			}
			if beh == config.BehaviorModWhetSilence && !hasFlagToken(wep.Flags, "S") {
				wep.Flags = append(append([]string(nil), wep.Flags...), "S")
			}
			if (beh == config.BehaviorModWhetDark || strings.Contains(stoneName, "黑磨刀石")) && !hasFlagToken(wep.Flags, "N") {
				wep.Flags = append(append([]string(nil), wep.Flags...), "N")
			}
			_ = wep.Compile()
			continue
		}
		failed = true
		loss := (eff + 1) / 2
		wep.Effect -= loss
		if wep.Effect <= 0 {
			broken = true
			brokenName := wep.Name
			a.Equipment["weapon"] = w.gd.NewUnarmedWeapon()
			w.resetWeaponRuntimeLocked(a, "WN")
			w.pushLog(a.ID, "combat", fmt.Sprintf("批量打磨「%s」：成功 %d 次后第 %d 次失败，「%s」损毁（已停手）。", stoneName, okCnt, i+1, brokenName))
		} else {
			w.pushLog(a.ID, "combat", fmt.Sprintf("批量打磨「%s」：成功 %d 次后第 %d 次失误，「%s」攻击力 %d→%d（已停手）。", stoneName, okCnt, i+1, wep.Name, startEff, wep.Effect))
		}
		break
	}
	if okCnt > 0 {
		if !failed {
			w.pushLog(a.ID, "loot", fmt.Sprintf("批量使用「%s」×%d：全部成功，「%s」攻击力 +%d（%d→%d）！", stoneName, okCnt, wep.Name, totalGain, startEff, wep.Effect))
		}
		if !broken {
			w.broadcastTypedNewsLocked("newwep", "item", fmt.Sprintf("【武器改造】「%s」批量使用了「%s」×%d，改造了「%s」！", a.Name, stoneName, okCnt, wep.Name), "")
		}
		if !a.IsBot && a.Player != nil {
			w.emitGameEventLocked(GameEvent{Type: GameEventEnhanceItem, UserID: a.Player.UserID, ActorID: a.ID, Name: a.Name, EnhanceKind: "whetstone", DeltaEffect: totalGain, ItemName: stoneName})
		}
	}
}

func (w *SimWorld) useNailBatchLocked(a *Actor, hotbarSlot int, nail *config.ItemSpec, runs int) {
	wep := a.Equipment["weapon"]
	if wep == nil || !strings.HasPrefix(wep.Kind, "WP") {
		w.pushLog(a.ID, "loot", "你未装备钝器（殴系武器），无法批量安装钉类改造。")
		return
	}
	if hasFlagToken(wep.Flags, "j") {
		w.pushLog(a.ID, "loot", "多重武器不能改造。")
		return
	}
	nailName, eff := nail.Name, nail.Effect
	startEff := wep.Effect
	okCnt, totalGain := 0, 0
	failed, broken := false, false
	for i := 0; i < runs && nail.Stack > 0; i++ {
		consumeOneItemStack(w, a, hotbarSlot, nail)
		if w.rng.Intn(100) >= 10 {
			okCnt++
			totalGain += eff
			wep.Effect += eff
			if strings.Contains(wep.Name, "棍棒") && !strings.Contains(wep.Name, "钉") {
				wep.Name = strings.Replace(wep.Name, "棍棒", "钉棍棒", 1)
			} else if !strings.Contains(wep.Name, "带钉") && !strings.Contains(wep.Name, "钉") {
				wep.Name = "带钉" + wep.Name
			}
			_ = wep.Compile()
			continue
		}
		failed = true
		loss := (eff + 1) / 2
		wep.Effect -= loss
		if wep.Effect <= 0 {
			broken = true
			brokenName := wep.Name
			a.Equipment["weapon"] = w.gd.NewUnarmedWeapon()
			w.resetWeaponRuntimeLocked(a, "WN")
			w.pushLog(a.ID, "combat", fmt.Sprintf("批量安装「%s」：成功 %d 次后第 %d 次失败，「%s」损毁（已停手）。", nailName, okCnt, i+1, brokenName))
		} else {
			w.pushLog(a.ID, "combat", fmt.Sprintf("批量安装「%s」：成功 %d 次后第 %d 次失误，「%s」攻击力 %d→%d（已停手）。", nailName, okCnt, i+1, wep.Name, startEff, wep.Effect))
		}
		break
	}
	if okCnt > 0 {
		if !failed {
			w.pushLog(a.ID, "loot", fmt.Sprintf("批量使用「%s」×%d：全部成功，「%s」攻击力 +%d（%d→%d）！", nailName, okCnt, wep.Name, totalGain, startEff, wep.Effect))
		}
		if !broken {
			w.broadcastTypedNewsLocked("newwep", "item", fmt.Sprintf("【武器改造】「%s」批量使用了「%s」×%d，改造了「%s」！", a.Name, nailName, okCnt, wep.Name), "")
		}
		if !a.IsBot && a.Player != nil {
			w.emitGameEventLocked(GameEvent{Type: GameEventEnhanceItem, UserID: a.Player.UserID, ActorID: a.ID, Name: a.Name, EnhanceKind: "nail", DeltaEffect: totalGain, ItemName: nailName})
		}
	}
}

func (w *SimWorld) useArmorPatchBatchLocked(a *Actor, hotbarSlot int, patch *config.ItemSpec, eqSlot, slotLabel, verb string, runs int) {
	if a.Equipment == nil {
		w.pushLog(a.ID, "loot", fmt.Sprintf("你尚未装备%s。", slotLabel))
		return
	}
	eq := a.Equipment[eqSlot]
	if eq == nil || eq.Name == "" {
		w.pushLog(a.ID, "loot", fmt.Sprintf("你尚未装备%s。", slotLabel))
		return
	}
	if hasFlagToken(eq.Flags, "Z") {
		w.pushLog(a.ID, "loot", fmt.Sprintf("「%s」结构过于特殊，无法使用「%s」补强。", eq.Name, patch.Name))
		return
	}
	pName, pBeh := patch.Name, patch.BehaviorID
	startEff := eq.Effect
	usedCnt, totalGain := 0, 0
	for i := 0; i < runs && patch.Stack > 0; i++ {
		gain := patch.Effect + w.rng.Intn(3)
		eq.Effect += gain
		totalGain += gain
		usedCnt++
		consumeOneItemStack(w, a, hotbarSlot, patch)
	}
	if usedCnt > 0 {
		w.pushLog(a.ID, "loot", fmt.Sprintf("批量使用「%s」×%d：为「%s」%s，防御 +%d（%d→%d）！", pName, usedCnt, eq.Name, verb, totalGain, startEff, eq.Effect))
		if !a.IsBot && a.Player != nil && pBeh == config.BehaviorModNeedle {
			w.emitGameEventLocked(GameEvent{Type: GameEventEnhanceItem, UserID: a.Player.UserID, ActorID: a.ID, Name: a.Name, EnhanceKind: "needle", DeltaEffect: totalGain, ItemName: pName})
		}
	}
}

func (w *SimWorld) useStatOrBookBatchLocked(a *Actor, hotbarSlot int, it *config.ItemSpec, mode string, runs int) {
	if a == nil || it == nil || runs <= 0 {
		return
	}
	name, kind, eff := it.Name, it.Kind, it.Effect
	usedCnt, totalGain := 0, 0
	switch mode {
	case "stat_att":
		startVal := a.BaseAtt
		for i := 0; i < runs && it.Stack > 0; i++ {
			gain := calcDiminishingBoost(w, a.BaseAtt, 500, 2500, eff, 5)
			a.BaseAtt = maxInt(1, a.BaseAtt+gain)
			usedCnt++
			consumeOneItemStack(w, a, hotbarSlot, it)
		}
		if usedCnt > 0 {
			w.pushLog(a.ID, "loot", fmt.Sprintf("批量服用「%s」×%d：基础攻击力 %+d（%d→%d）！", name, usedCnt, a.BaseAtt-startVal, startVal, a.BaseAtt))
		}
	case "stat_def":
		startVal := a.BaseDef
		for i := 0; i < runs && it.Stack > 0; i++ {
			gain := calcDiminishingBoost(w, a.BaseDef, 500, 2500, eff, 5)
			a.BaseDef = maxInt(1, a.BaseDef+gain)
			usedCnt++
			consumeOneItemStack(w, a, hotbarSlot, it)
		}
		if usedCnt > 0 {
			w.pushLog(a.ID, "loot", fmt.Sprintf("批量服用「%s」×%d：基础防御力 %+d（%d→%d）！", name, usedCnt, a.BaseDef-startVal, startVal, a.BaseDef))
		}
	case "stat_mhp":
		startVal := a.MaxHP
		for i := 0; i < runs && it.Stack > 0; i++ {
			a.MaxHP += eff
			a.HP = minInt(a.MaxHP, a.HP+eff)
			totalGain += eff
			usedCnt++
			consumeOneItemStack(w, a, hotbarSlot, it)
		}
		if usedCnt > 0 {
			w.pushLog(a.ID, "loot", fmt.Sprintf("批量服用「%s」×%d：生命与最大生命 %+d（%d→%d）！", name, usedCnt, totalGain, startVal, a.MaxHP))
		}
	case "stat_msp":
		startVal := a.MaxSP
		for i := 0; i < runs && it.Stack > 0; i++ {
			a.MaxSP += eff
			a.SP = minInt(a.MaxSP, a.SP+eff)
			totalGain += eff
			usedCnt++
			consumeOneItemStack(w, a, hotbarSlot, it)
		}
		if usedCnt > 0 {
			w.pushLog(a.ID, "loot", fmt.Sprintf("批量服用「%s」×%d：体力与最大体力 %+d（%d→%d）！", name, usedCnt, totalGain, startVal, a.MaxSP))
		}
	case "stat_exp":
		startLv := a.Level
		for i := 0; i < runs && it.Stack > 0; i++ {
			gain := int(math.Round(float64(LegacyBaseExp)*2.0*(float64(eff)/10.0))) + w.rng.Intn(6)
			if gain < 1 {
				gain = 1
			}
			a.Exp += gain
			totalGain += gain
			usedCnt++
			consumeOneItemStack(w, a, hotbarSlot, it)
		}
		if usedCnt > 0 {
			w.pushLog(a.ID, "loot", fmt.Sprintf("批量服用「%s」×%d：获得 +%d 经验！", name, usedCnt, totalGain))
			w.checkLevelUpLocked(a)
			_ = startLv
		}
	case "stat_all_prof", "book_prof":
		if a.Proficiencies == nil {
			a.Proficiencies = make(map[string]int)
		}
		const skillMin = 100
		const skillLimit = 380
		if mode == "stat_all_prof" || kind == "VV" || strings.HasPrefix(kind, "MV") {
			allKeys := []string{"WP", "WK", "WG", "WC", "WD", "WF"}
			for i := 0; i < runs && it.Stack > 0; i++ {
				sum := 0
				for _, k := range allKeys {
					sum += a.Proficiencies[k]
				}
				gain := calcDiminishingBoost(w, sum, skillMin*5, skillLimit*5, eff, 10)
				for _, k := range allKeys {
					a.Proficiencies[k] = maxInt(0, a.Proficiencies[k]+gain)
				}
				totalGain += gain
				usedCnt++
				consumeOneItemStack(w, a, hotbarSlot, it)
			}
			if usedCnt > 0 {
				w.pushLog(a.ID, "loot", fmt.Sprintf("批量使用「%s」×%d：全系熟练度 %+d！", name, usedCnt, totalGain))
			}
			return
		}
		profKeyMap := map[string]string{
			"VP": "WP", "VK": "WK", "VG": "WG", "VC": "WC", "VD": "WD", "VF": "WF",
		}
		profNameMap := map[string]string{
			"WP": "殴系", "WK": "斩系", "WG": "射系", "WC": "投系", "WD": "爆系", "WF": "灵系",
		}
		pk, ok := profKeyMap[kind]
		if !ok {
			return
		}
		startVal := a.Proficiencies[pk]
		for i := 0; i < runs && it.Stack > 0; i++ {
			gain := calcDiminishingBoost(w, a.Proficiencies[pk], skillMin, skillLimit, eff, 10)
			a.Proficiencies[pk] = maxInt(0, a.Proficiencies[pk]+gain)
			usedCnt++
			consumeOneItemStack(w, a, hotbarSlot, it)
		}
		if usedCnt > 0 {
			w.pushLog(a.ID, "loot", fmt.Sprintf("批量研读「%s」×%d：%s熟练度 %+d（%d→%d）！", name, usedCnt, profNameMap[pk], a.Proficiencies[pk]-startVal, startVal, a.Proficiencies[pk]))
		}
	}
}
