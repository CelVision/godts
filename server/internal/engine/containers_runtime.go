package engine

import (
	"fmt"
	"math"
	"strings"

	"dts2d/internal/config"
)

func (w *SimWorld) newChestFromPrefabLocked(containerID, fallbackTier string, x, y float64, inst *config.ContainerInstance) *Chest {
	ch := &Chest{
		ID:          w.allocID(),
		ContainerID: containerID,
		Tier:        fallbackTier,
		X:           x,
		Y:           y,
	}
	if ch.Tier == "" {
		if containerID == "chest_rare" || containerID == "safe" {
			ch.Tier = "large"
		} else {
			ch.Tier = "small"
		}
	}
	if w.gd != nil && w.gd.ContainersByID != nil {
		if pref := w.gd.ContainersByID[containerID]; pref != nil {
			ch.Label = pref.Label
			ch.Verb = pref.Verb
			ch.PrefabID = pref.PrefabID
			ch.VisualW, ch.VisualH = pref.VisualW, pref.VisualH
			ch.InteractScript = pref.InteractScript
			ch.SPCost = pref.SPCost
			ch.Capacity = pref.DefaultCapacity
			ch.SearchSec = pref.SearchSec
			ch.NoiseRadiusM = pref.NoiseRadiusM
			ch.Restockable = pref.Restockable
			ch.PoolTags = append([]string(nil), pref.PoolTags...)
			ch.Scope = pref.Scope
			if pref.Collider != nil {
				cp := *pref.Collider
				ch.Collider = &cp
			}
		}
	}
	// Fallback defaults when running synthetic tests without containers.json.
	if ch.Label == "" {
		if ch.Tier == "large" {
			ch.Label = "稀有补给宝箱"
			ch.PrefabID = "prop.chest_large"
			ch.InteractScript = "instant_sp"
			ch.SPCost = 10
			ch.Capacity = 12
		} else {
			ch.Label = "小型补给箱"
			ch.PrefabID = "prop.chest_small"
			ch.InteractScript = "instant_free"
			ch.SPCost = 0
			ch.Capacity = 8
		}
		ch.Verb = "开启"
		ch.Scope = "exclusive"
		ch.Restockable = true
	}
	if ch.Verb == "" {
		ch.Verb = "开启"
	}
	if ch.InteractScript == "" {
		if ch.SPCost > 0 {
			ch.InteractScript = "instant_sp"
		} else {
			ch.InteractScript = "instant_free"
		}
	}
	if ch.Capacity <= 0 {
		ch.Capacity = 8
	}
	if inst != nil {
		ch.InstanceID = inst.InstanceID
		if inst.Label != "" {
			ch.Label = inst.Label
		}
		if inst.CapacityOverride > 0 {
			ch.Capacity = inst.CapacityOverride
		}
		ch.PoolRef = inst.PoolRef
		ch.UnlockStage = inst.UnlockStage
		ch.Dormant = inst.UnlockStage > 0
		if inst.InteractScriptOverride != "" {
			ch.InteractScript = inst.InteractScriptOverride
		}
		if inst.SPCostOverride != nil {
			ch.SPCost = *inst.SPCostOverride
		}
		if inst.SearchSecOverride != nil {
			ch.SearchSec = *inst.SearchSecOverride
		}
		if inst.UnlockKey != "" {
			ch.UnlockKey = inst.UnlockKey
		}
		if inst.RestockableOverride != nil {
			ch.Restockable = *inst.RestockableOverride
		}
	}
	if ch.InteractScript == "locked_key" {
		ch.Locked = true
	}
	return ch
}

func chestDisplayLabel(ch *Chest) string {
	if ch == nil {
		return "补给箱"
	}
	if ch.Label != "" {
		return ch.Label
	}
	if ch.Tier == "large" {
		return "稀有补给宝箱"
	}
	return "小型补给箱"
}

func chestDisplayVerb(ch *Chest) string {
	if ch == nil || ch.Verb == "" {
		return "开启"
	}
	return ch.Verb
}

func actorHasUnlockKey(a *Actor, key string) bool {
	key = strings.TrimSpace(key)
	if a == nil || key == "" {
		return true
	}
	match := func(it *config.ItemSpec) bool {
		if it == nil || it.Name == "" {
			return false
		}
		return it.TemplateID == key || it.ItemID == key || it.Name == key || it.EffectiveOriginName() == key
	}
	for _, eq := range a.Equipment {
		if match(eq) {
			return true
		}
	}
	for _, it := range a.Inventory {
		if match(&it) {
			return true
		}
	}
	return false
}

func (w *SimWorld) emitContainerNoiseLocked(z *MapZone, a *Actor, ch *Chest) {
	if z == nil || a == nil || ch == nil {
		return
	}
	ttl := math.Max(1.6, ch.SearchSec)
	z.SoundPings = append(z.SoundPings, SoundPing{
		ID:   w.allocID(),
		Kind: "container_pry",
		X:    ch.X,
		Y:    ch.Y,
		TTL:  ttl,
	})
	if ch.NoiseRadiusM <= 0 {
		return
	}
	r2 := ch.NoiseRadiusM * ch.NoiseRadiusM
	for _, b := range z.Actors {
		if b == nil || !b.Alive || !b.IsBot || b.NPC == nil || b.MapID != a.MapID {
			continue
		}
		if areCombatAllies(a, b) || isActorPhasedOrGhost(a) {
			continue
		}
		prof := w.resolveActorAIProfile(b)
		if effectiveActorDisposition(b, prof) != DispositionAggressive {
			continue
		}
		if TorusDistSq(ch.X, ch.Y, b.X, b.Y, MapSize) > r2 {
			continue
		}
		b.NPC.LastSeenX = a.X
		b.NPC.LastSeenY = a.Y
		b.NPC.HasLastSeen = true
		memSec := prof.Perception.AlertMemorySec
		if memSec < 4.0 {
			memSec = 4.0
		}
		b.NPC.AlertLeft = math.Max(b.NPC.AlertLeft, memSec)
		if b.NPC.State == "" || b.NPC.State == NPCStateIdle || b.NPC.State == NPCStateReturn {
			b.NPC.State = NPCStateAlert
		}
		if b.NPC.AggroTargetID == 0 {
			b.NPC.AggroTargetID = a.ID
			b.NPC.AggroTimer = math.Max(b.NPC.AggroTimer, 5.0)
		}
		b.NPC.DecisionCooldown = 0
	}
}

func (w *SimWorld) openChestNowLocked(a *Actor, ch *Chest) {
	ch.Opened = true
	ch.Locked = false
	if len(ch.Items) == 0 && (ch.ContainerID == "" || ch.ContainerID == "chest_rare" || ch.ContainerID == "chest_supply") {
		ch.Items = []config.ItemSpec{w.gd.NewItemBySpec(config.ItemSpec{Name: "超级治疗针", Kind: "HH", Effect: 640, Stack: 1})}
	}
	verb := chestDisplayVerb(ch)
	label := chestDisplayLabel(ch)
	if len(ch.Items) == 0 {
		w.pushLog(a.ID, "loot", fmt.Sprintf("%s「%s」，里面空空如也。", verb, label))
		return
	}
	w.pushLog(a.ID, "loot", fmt.Sprintf("%s「%s」（内含 %d 格物资），请在附近栏直接拿取。", verb, label, len(ch.Items)))
}

// tryInteractContainerLocked handles [F] on the nearest unopened container in range.
// Returns (handled, dormantHintChest).
func (w *SimWorld) tryInteractContainerLocked(a *Actor, z *MapZone) (bool, *Chest) {
	var bestUnopened *Chest
	var bestDormant *Chest
	bestD2 := ChestOpenRadius * ChestOpenRadius
	bestDormantD2 := ChestOpenRadius * ChestOpenRadius
	for _, ch := range z.Chests {
		if ch.Opened || chestBlockedByVisionWall(z, a.X, a.Y, ch) {
			continue
		}
		d2 := chestDistanceSq(a.X, a.Y, ch)
		if JudgeContainerDormant(ch.Dormant, ch.UnlockStage, w.Match.RestrictStage) {
			if d2 <= bestDormantD2 {
				bestDormantD2 = d2
				bestDormant = ch
			}
			continue
		}
		if d2 <= bestD2 {
			bestD2 = d2
			bestUnopened = ch
		}
	}
	if bestUnopened == nil {
		return false, bestDormant
	}

	label := chestDisplayLabel(bestUnopened)
	verb := chestDisplayVerb(bestUnopened)
	script := bestUnopened.InteractScript
	if script == "" {
		if bestUnopened.Tier == "large" {
			script = "instant_sp"
		} else {
			script = "instant_free"
		}
	}
	spCost := bestUnopened.SPCost
	if spCost == 0 && script == "instant_sp" && bestUnopened.Tier == "large" && bestUnopened.ContainerID == "" {
		spCost = 10
	}

	switch script {
	case "locked_key":
		if bestUnopened.Locked && bestUnopened.UnlockKey != "" && !actorHasUnlockKey(a, bestUnopened.UnlockKey) {
			w.pushLog(a.ID, "system", fmt.Sprintf("「%s」已上锁，需要持有「%s」才能%s。", label, bestUnopened.UnlockKey, verb))
			return true, nil
		}
		if spCost > 0 && a.SP < spCost {
			w.pushLog(a.ID, "system", fmt.Sprintf("体力不足 %d，无法%s「%s」！", spCost, verb, label))
			return true, nil
		}
		a.SP -= spCost
		w.openChestNowLocked(a, bestUnopened)
		return true, nil

	case "channel_noisy":
		if a.ChannelChestID == bestUnopened.ID && a.ChannelLeftSec > 0 {
			w.pushLog(a.ID, "loot", fmt.Sprintf("正在%s「%s」（剩余 %.1fs）……", verb, label, a.ChannelLeftSec))
			return true, nil
		}
		if spCost > 0 && a.SP < spCost {
			w.pushLog(a.ID, "system", fmt.Sprintf("体力不足 %d，无法%s「%s」！", spCost, verb, label))
			return true, nil
		}
		w.emitContainerNoiseLocked(z, a, bestUnopened)
		if bestUnopened.SearchSec <= 0 {
			a.SP -= spCost
			w.openChestNowLocked(a, bestUnopened)
			return true, nil
		}
		a.ChannelChestID = bestUnopened.ID
		a.ChannelLeftSec = bestUnopened.SearchSec
		a.ChannelTotalSec = bestUnopened.SearchSec
		a.ChannelStartX = a.X
		a.ChannelStartY = a.Y
		w.pushLog(a.ID, "loot", fmt.Sprintf("开始%s「%s」（需 %.1fs，动作会惊动附近敌人）……", verb, label, bestUnopened.SearchSec))
		return true, nil

	case "instant_sp":
		if spCost > 0 && a.SP < spCost {
			w.pushLog(a.ID, "system", fmt.Sprintf("体力不足 %d，无法撬开「%s」！", spCost, label))
			return true, nil
		}
		a.SP -= spCost
		w.openChestNowLocked(a, bestUnopened)
		return true, nil

	default: // instant_free
		w.openChestNowLocked(a, bestUnopened)
		return true, nil
	}
}

func (w *SimWorld) cancelContainerChannelLocked(a *Actor, reason string) {
	if a == nil || a.ChannelChestID == 0 {
		return
	}
	a.ChannelChestID = 0
	a.ChannelLeftSec = 0
	a.ChannelTotalSec = 0
	if reason != "" {
		w.pushLog(a.ID, "loot", reason)
	}
}

// tickContainerChannelLocked advances channel_noisy container progress and cancels on movement, damage, or stun.
func (w *SimWorld) tickContainerChannelLocked(a *Actor) {
	if a == nil || a.ChannelChestID == 0 {
		return
	}
	if !a.Alive {
		w.cancelContainerChannelLocked(a, "")
		return
	}
	z := w.zones[a.MapID]
	if z == nil {
		w.cancelContainerChannelLocked(a, "")
		return
	}
	var target *Chest
	for _, ch := range z.Chests {
		if ch.ID == a.ChannelChestID {
			target = ch
			break
		}
	}
	if target == nil || target.Opened || JudgeContainerDormant(target.Dormant, target.UnlockStage, w.Match.RestrictStage) {
		w.cancelContainerChannelLocked(a, "")
		return
	}
	label := chestDisplayLabel(target)
	if a.StunLeft > 0 || a.LastDamagedAgo < Dt*0.5 {
		w.cancelContainerChannelLocked(a, fmt.Sprintf("受到打断，停止开启「%s」。", label))
		return
	}
	if TorusDistSq(a.X, a.Y, a.ChannelStartX, a.ChannelStartY, MapSize) > 0.45*0.45 ||
		chestDistanceSq(a.X, a.Y, target) > ChestOpenRadius*ChestOpenRadius || chestBlockedByVisionWall(z, a.X, a.Y, target) {
		w.cancelContainerChannelLocked(a, fmt.Sprintf("移动离开范围，取消开启「%s」。", label))
		return
	}
	a.ChannelLeftSec -= Dt
	if a.ChannelLeftSec > 0 {
		return
	}
	a.ChannelChestID = 0
	a.ChannelLeftSec = 0
	a.ChannelTotalSec = 0
	if target.SPCost > 0 {
		if a.SP < target.SPCost {
			w.pushLog(a.ID, "system", fmt.Sprintf("体力不足 %d，未能撬开「%s」。", target.SPCost, label))
			return
		}
		a.SP -= target.SPCost
	}
	w.openChestNowLocked(a, target)
}

func (w *SimWorld) spawnTemplateContainersLocked(z *MapZone, tmpl *config.MapTemplate) bool {
	if z == nil || tmpl == nil || len(tmpl.Containers) == 0 {
		return false
	}
	z.Chests = z.Chests[:0]
	for i := range tmpl.Containers {
		inst := &tmpl.Containers[i]
		ch := w.newChestFromPrefabLocked(inst.ContainerID, "", inst.X, inst.Y, inst)
		for _, fi := range inst.FixedItems {
			addStackedChestItem(ch, fi)
		}
		z.Chests = append(z.Chests, ch)
	}
	z.RebuildStaticCaches()
	return true
}

func remainingChestCapacity(ch *Chest) int {
	if ch == nil {
		return 0
	}
	capN := ch.Capacity
	if capN <= 0 {
		if ch.Tier == "large" {
			capN = 12
		} else {
			capN = 8
		}
	}
	rem := capN - len(ch.Items)
	if rem < 0 {
		return 0
	}
	return rem
}

func (w *SimWorld) allocatePoolToZoneLocked(z *MapZone, lp config.LootPoolDef, onlyNewlyAwakened map[uint64]bool, stage int) {
	if z == nil {
		return
	}
	deck := ExpandPoolDeckWithOptions(lp.Entries, w.gd.TemplatesByTag, w.rng, !lp.PreserveOrder)
	if len(deck) == 0 {
		return
	}
	mode := lp.RefreshMode
	if mode == "" {
		mode = "initial"
	}

	var primaries []*Chest
	var primaryCaps []int
	var overflows []*Chest
	var overflowCaps []int

	for _, ch := range z.Chests {
		if ch == nil || JudgeContainerDormant(ch.Dormant, ch.UnlockStage, stage) {
			continue
		}
		rem := remainingChestCapacity(ch)
		if rem <= 0 {
			continue
		}
		if mode == "unlock_on_stage" {
			if !onlyNewlyAwakened[ch.ID] {
				continue
			}
		} else if mode == "restock" {
			if !ch.Restockable {
				continue
			}
		}
		isMatch := false
		if ch.PoolRef != "" {
			isMatch = ch.PoolRef == lp.PoolID || (mode == "restock" && ch.Scope == lp.Scope && ContainerMatchesPoolTags(ch.PoolTags, lp.Tags))
		} else if ch.Scope == lp.Scope && ContainerMatchesPoolTags(ch.PoolTags, lp.Tags) {
			isMatch = true
		}
		if isMatch {
			primaries = append(primaries, ch)
			primaryCaps = append(primaryCaps, rem)
		} else if ch.PoolRef == "" && (ch.ContainerID == "storage_crate" || ch.ContainerID == "chest_supply" || ContainerMatchesPoolTags(ch.PoolTags, []string{"overflow"})) {
			overflows = append(overflows, ch)
			overflowCaps = append(overflowCaps, rem)
		}
	}

	priAlloc, ovAlloc, groundOv := AllocateDeckToContainersWithLimit(deck, primaryCaps, overflowCaps, lp.MaxPerContainer)
	for i, items := range priAlloc {
		for _, it := range items {
			addStackedChestItem(primaries[i], it)
		}
	}
	for i, items := range ovAlloc {
		for _, it := range items {
			addStackedChestItem(overflows[i], it)
		}
	}
	if len(groundOv) > 0 && len(primaries) > 0 {
		hasAuthored := false
		for _, ch := range primaries {
			if ch != nil && ch.ContainerID != "" && ch.ContainerID != "chest_rare" && ch.ContainerID != "chest_supply" {
				hasAuthored = true
				break
			}
		}
		if hasAuthored {
			for i, it := range groundOv {
				target := primaries[i%len(primaries)]
				addStackedChestItem(target, it)
				if len(target.Items) > target.Capacity {
					target.Capacity = len(target.Items)
				}
			}
			groundOv = nil
		}
	}
	for _, it := range groundOv {
		lx, ly := w.findSafeLootSpawn(z)
		w.addGroundItemLocked(z, &GroundItem{ID: w.allocID(), Item: it, X: lx, Y: ly, Tier: "ground"})
	}
}

// awakenDormantContainersAndRunPoolsLocked handles broadcast stage awakening (unlockStage) and authored LootPools.
func (w *SimWorld) awakenDormantContainersAndRunPoolsLocked(stage int) map[int]bool {
	handledAuthored := make(map[int]bool)
	if !w.gd.MapTemplatesLoaded {
		return handledAuthored
	}
	for _, mid := range w.zoneOrder {
		z := w.zones[mid]
		if z == nil || (stage > 0 && mid != 0 && z.Meta.Restricted) {
			continue
		}
		awakened := make(map[uint64]bool)
		if stage > 0 {
			for _, ch := range z.Chests {
				if ch != nil && ch.Dormant && ch.UnlockStage <= stage {
					ch.Dormant = false
					awakened[ch.ID] = true
				}
			}
		}
		tmpl := w.gd.MapTemplatesByID[z.Meta.TemplateID]
		if tmpl == nil || len(tmpl.LootPools) == 0 {
			continue
		}
		handledAuthored[mid] = true
		for _, lp := range tmpl.LootPools {
			if lp.Scope != "exclusive" {
				continue
			}
			mode := lp.RefreshMode
			if mode == "" {
				mode = "initial"
			}
			switch mode {
			case "initial":
				if stage == 0 && (lp.Stage == 0 || lp.Stage == 99) {
					w.allocatePoolToZoneLocked(z, lp, nil, stage)
				}
			case "unlock_on_stage":
				if stage > 0 && lp.Stage == stage && len(awakened) > 0 {
					w.allocatePoolToZoneLocked(z, lp, awakened, stage)
				}
			case "restock":
				if stage > 0 && (lp.Stage == stage || lp.Stage == 99) {
					w.allocatePoolToZoneLocked(z, lp, nil, stage)
				}
			}
		}
	}
	return handledAuthored
}

// packGlobalRandomContainersLocked packs a portion of global random loot into global_random containers
// (cardboard_box, trash_can, storage_crate) and returns the remaining ground scatter items.
func (w *SimWorld) packGlobalRandomContainersLocked(dropPool []*MapZone, allGlobal []config.ItemSpec, stage int) []config.ItemSpec {
	if len(allGlobal) == 0 || len(dropPool) == 0 {
		return allGlobal
	}
	var generics []*Chest
	var caps []int
	for _, rz := range dropPool {
		if rz == nil {
			continue
		}
		for _, ch := range rz.Chests {
			if ch == nil || JudgeContainerDormant(ch.Dormant, ch.UnlockStage, stage) || ch.Scope != "global_random" {
				continue
			}
			if rem := remainingChestCapacity(ch); rem > 0 {
				generics = append(generics, ch)
				caps = append(caps, rem)
			}
		}
	}
	if len(generics) == 0 {
		return allGlobal
	}
	packed, groundScatter := PartitionGlobalDeck(allGlobal, caps, 0.40)
	for i, items := range packed {
		for _, it := range items {
			addStackedChestItem(generics[i], it)
		}
	}
	return groundScatter
}
