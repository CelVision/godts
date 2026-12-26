package engine

import (
	"fmt"
	"math"
)

func (w *SimWorld) Interact(id uint64) {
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

	// 0. Interact with nearest switchable door (blast/iron/glass) or landmark device (e.g. m32 red breach button).
	if w.tryInteractDoorOrDeviceLocked(a, z) {
		return
	}

	// 1. Interact with nearest unopened active container within ChestOpenRadius via its interactScript.
	if handled, _ := w.tryInteractContainerLocked(a, z); handled {
		return
	}

	// 2. Pick up nearest loose ground item within ItemPickupRadius.
	var best *GroundItem
	bestDist := ItemPickupRadius * ItemPickupRadius
	candIDs := z.ItemGrid.QueryRadius(a.X, a.Y, ItemPickupRadius)
	for _, gid := range candIDs {
		gi := z.Items[gid]
		if gi == nil {
			continue
		}
		d2 := TorusDistSq(a.X, a.Y, gi.X, gi.Y, MapSize)
		if d2 <= bestDist && !segmentBlockedByVisionWall(z, a.X, a.Y, gi.X, gi.Y) {
			bestDist = d2
			best = gi
		}
	}
	if best != nil {
		if destKind, slot, merged, totalStk := w.acquireItemLocked(a, best.Item.Clone()); slot > 0 {
			w.removeGroundItemLocked(z, best.ID)
			w.pushLog(id, "loot", formatAcquireLog("拾取", best.Item.Name, destKind, slot, merged, totalStk))
			return
		}
		w.pushLog(id, "loot", fmt.Sprintf("包裹已满，无法自动拾取「%s」（请从黄框/附近栏拖至 2~7 号槽位替换）。", best.Item.Name))
		return
	}

	// 3. Fallback: if standing beside an already-opened non-empty chest, grab its first item.
	for _, ch := range z.Chests {
		if !JudgeContainerDormant(ch.Dormant, ch.UnlockStage, w.Match.RestrictStage) && ch.Opened && len(ch.Items) > 0 && chestDistanceSq(a.X, a.Y, ch) <= ChestOpenRadius*ChestOpenRadius && !chestBlockedByVisionWall(z, a.X, a.Y, ch) {
			w.lootChestItemLocked(a, z, ch, 0, 0)
			return
		}
	}
	// 4. If standing beside a dormant container awaiting restriction broadcast, inform the player clearly.
	for _, ch := range z.Chests {
		if JudgeContainerDormant(ch.Dormant, ch.UnlockStage, w.Match.RestrictStage) && chestDistanceSq(a.X, a.Y, ch) <= ChestOpenRadius*ChestOpenRadius && !chestBlockedByVisionWall(z, a.X, a.Y, ch) {
			w.pushLog(id, "system", fmt.Sprintf("「%s」目前处于封锁休眠态，需等待禁区第 %d 阶段广播解锁。", chestDisplayLabel(ch), ch.UnlockStage))
			return
		}
	}
	w.pushLog(id, "loot", "脚下或宝箱交互范围内暂无可拾取物。")
}

func (w *SimWorld) UseBagSlot(id uint64, hotbarSlot int) {
	w.UseBagSlotWithTarget(id, hotbarSlot, 0, "")
}

func (w *SimWorld) DetonateMines(id uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || !a.Alive {
		return
	}
	w.detonateMinesLocked(a)
}

func (w *SimWorld) detonateMinesLocked(a *Actor) {
	id := a.ID
	z := w.zones[a.MapID]
	if z == nil {
		return
	}
	initActorSkillDefaults(a)
	hasReadyMine := false
	for _, m := range z.Mines {
		if m.OwnerID == id && m.ArmLeft == 0 {
			hasReadyMine = true
			break
		}
	}
	armedSkill := ""
	if hasReadyMine && (a.ArmedSkillID == "c5_higheg" || a.ArmedSkillID == "c5_double") {
		armedSkill = w.consumeArmedSkillLocked(a)
	}
	sneakBonus := 0.0
	if a.ClubID == 5 && (a.IsStealthing || a.RevealedTimer > 0 || actorInSmokeOrBush(z, a)) {
		if slv := clampInt(a.SkillLevels["c5_sneak"], 0, 5); slv > 0 {
			sneakBonus = 0.05 * float64(slv)
		}
	}
	cautionReusePct := 0
	if a.ClubID == 5 {
		cautionReusePct = clampInt(a.SkillLevels["c5_caution"], 0, 5) * 4
	}

	exploded := 0
	var reused []Mine
	var wave0Entries []detonateMineEntry
	maxWaves := 1
	for mid, m := range z.Mines {
		if m.OwnerID != id || m.ArmLeft > 0 {
			continue
		}
		delete(z.Mines, mid)
		exploded++

		highEx := m.HighExplosive || armedSkill == "c5_higheg"
		doubleBlast := m.DoubleBlast || armedSkill == "c5_double"
		rad := m.RadiusM
		if highEx || doubleBlast {
			rad *= 1.30
		}
		mult := m.DmgMult
		if mult <= 0 {
			mult = 1.65
		}
		wk := m.WeaponKey
		if wk == "" {
			wk = "WD"
		}
		sb := math.Max(m.StealthBonus, sneakBonus)
		srcLabel := "引爆爆破"
		if highEx {
			srcLabel = "高能爆破"
		} else if doubleBlast {
			srcLabel = "双响连爆"
		}
		mineArmedTag := ""
		if highEx {
			mineArmedTag = "c5_higheg"
		} else if doubleBlast {
			mineArmedTag = "c5_double"
		}

		waves := 1
		if m.BurstWaves > 1 {
			waves = m.BurstWaves
		}
		if doubleBlast {
			waves++
		}
		if waves > maxWaves {
			maxWaves = waves
		}
		elemEx := m.ElemEx
		if elemEx == "" && highEx {
			elemEx = "u"
		}

		wave0Entries = append(wave0Entries, detonateMineEntry{
			X:            m.X,
			Y:            m.Y,
			Rad:          rad,
			DmgMult:      mult,
			StealthBonus: sb,
			WeaponKey:    wk,
			SrcLabel:     srcLabel,
			ArmedTag:     mineArmedTag,
			ElemEx:       elemEx,
			HighEx:       highEx,
			Waves:        waves,
		})

		if cautionReusePct > 0 && !m.FromCaution && w.rng.Intn(100) < cautionReusePct {
			reused = append(reused, Mine{
				ID:          w.allocID(),
				OwnerID:     id,
				WeaponKey:   wk,
				DmgMult:     mult * 0.85,
				X:           m.X,
				Y:           m.Y,
				PlantedAt:   w.SimTimeSec,
				ArmLeft:     0.4,
				ArmTotal:    0.4,
				RadiusM:     m.RadiusM,
				Damage:      m.Damage,
				FromCaution: true,
				ElemEx:      m.ElemEx,
				BurstWaves:  m.BurstWaves,
			})
		}
	}

	var burst *BurstTracker
	if maxWaves > 1 {
		burst = &BurstTracker{ID: w.allocID(), MaxHits: maxWaves}
		for i := range wave0Entries {
			wave0Entries[i].Burst = burst
			wave0Entries[i].BurstWave = 0
		}
	}

	mineHits := w.executeBlastWaveLocked(z, a, id, wave0Entries, nil, 0)
	for wIdx := 1; wIdx < maxWaves; wIdx++ {
		var laterEntries []detonateMineEntry
		for _, dm := range wave0Entries {
			if dm.Waves > wIdx {
				dmCopy := dm
				dmCopy.Burst = burst
				dmCopy.BurstWave = wIdx
				laterEntries = append(laterEntries, dmCopy)
			}
		}
		if len(laterEntries) > 0 {
			z.PendingBlasts = append(z.PendingBlasts, PendingBlastWave{
				Delay:   0.22 * float64(wIdx),
				OwnerID: id,
				Entries: laterEntries,
				HitIDs:  make(map[uint64]bool),
			})
		}
	}
	for i := range reused {
		rm := reused[i]
		z.Mines[rm.ID] = &rm
	}
	if len(reused) > 0 && !a.IsBot {
		w.pushLog(id, "combat", fmt.Sprintf("「谨慎」陷阱复用触发，%d 枚地雷残留并将在 0.4s 后重新武装！", len(reused)))
	}
	if exploded > 0 && mineHits == 0 && a.ClubID == 5 && !a.IsBot {
		if w.SimTimeSec-a.WhiffExpAt >= 1.5 {
			a.WhiffExpAt = w.SimTimeSec
			a.Exp++
			w.pushLog(id, "combat", "「反思」空爆感悟：经验值 +1。")
			w.checkLevelUpLocked(a)
		}
	}
	if !a.IsBot {
		if exploded > 0 {
			w.pushLog(id, "combat", fmt.Sprintf("手动引爆 %d 枚已部署地雷！", exploded))
		} else {
			w.pushLog(id, "combat", "暂无进入就绪状态的地雷可引爆。")
		}
	}
}

// ParticipantResult captures per-player stats when settling a finished room match.
