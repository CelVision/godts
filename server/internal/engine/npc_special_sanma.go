package engine

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

const (
	sanmaStandbyInitSec  = 6.0
	sanmaEvalIntervalSec = 2.0
	sanmaRelocateCDSec   = 15.0
	sanmaCureCDSec       = 16.0
	sanmaMaxBuffStacks   = 5
	sanmaHotTTLSec       = 20.0
	t91FleeSpeedMult     = 0.60
	t91FleeDurationSec   = 8.0
)

var (
	t91DisguiseNames = []string{"数据残影-A", "数据残影-B", "数据残影-C", "数据残影-D"}

	sanmaChatShowup = []string{"不需要伪装了，上吧。", "我是静流，任务开始。"}
	sanmaChatBuff   = []string{"……这个叫做拍BUFF……！", "进行自我强化！"}
	sanmaChatCure   = []string{"进行自我回复。", "一般人大概是活不下刚才那一下的，但是我不是一般人。", "下次再取你的小命！"}
	sanmaChatMove   = []string{"我已抵达[pls]，开始执行任务。", "目标地点：[pls]。开始搜索。", "在[pls]发现触手，进入警戒模式。"}
	sanmaChatMove2  = []string{"非目标范围。回避至[pls]。", "暂时回避。已抵达[pls]。", "上一地点会误伤无辜，我已回避至[pls]。", "不能加害无辜的人……目前我位于[pls]。"}
	sanmaChatCombat = []string{"……歼灭[plyr]。", "[plyr]，吃招！", "目标：[plyr]，抹杀开始！"}
	sanmaChatItem   = []string{"[itm]位于[plss]。", "在[plss]地点发现[itm]。", "[itm]存在于[plss]。"}
	sanmaChatMiss   = []string{"……[unfound]在地图上不存在。欺骗风纪委员是违反校规的。", "找不到这个物品啊：[unfound]……要我做一个出来么？"}

	sanmaItemKeywords = []struct {
		key      string
		itemName string
	}{
		{"草帽", "《小黄的草帽》"},
		{"钓鱼竿", "《小黄的钓鱼竿》"},
		{"行军靴", "《小黄的行军靴》"},
		{"月宫 亚由", "月宫 亚由的半身像"},
		{"神尾 观铃", "神尾 观铃的半身像"},
		{"古河 渚", "古河 渚的半身像"},
		{"天泽 郁末", "天泽 郁末的半身像"},
		{"长森 瑞佳", "长森 瑞佳的半身像"},
		{"枣 铃", "枣 铃的半身像"},
		{"咏叹调", "四季流转的咏叹调"},
		{"覆唱诗", "旁观轮回的覆唱诗"},
	}
)

func (w *SimWorld) pickSanmaLine(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	return lines[w.rng.Intn(len(lines))]
}

func (w *SimWorld) sanmaSayLocked(text string) {
	if text == "" {
		return
	}
	w.broadcastChatEventLocked("chat_story", "【SANMA_TK】", "", text)
}

func (w *SimWorld) initSpecialNpcRuntimeLocked(a *Actor) {
	if a == nil || a.NPC == nil {
		return
	}
	if a.NPC.CustomVars == nil {
		a.NPC.CustomVars = make(map[string]any)
	}
	switch a.NpcType {
	case 91:
		idx := npcNextUint64(a.NPC, a.ID) % uint64(len(t91DisguiseNames))
		a.NPC.CustomVars["disguiseName"] = t91DisguiseNames[idx]
		a.NPC.CustomVars["nameRevealed"] = false
		a.NPC.Disposition = DispositionDefensive
		a.NPC.State = NPCStateIdle
	case 15:
		a.NPC.Disposition = DispositionDefensive
		a.NPC.State = NPCStateIdle
		a.NPC.CustomVars["sanmaStandby"] = sanmaStandbyInitSec
		a.NPC.CustomVars["sanmaTimer"] = sanmaEvalIntervalSec
		a.NPC.CustomVars["sanmaRelocateCD"] = 6.0
		a.NPC.CustomVars["sanmaCureCD"] = 0.0
		a.NPC.CustomVars["sanmaCureNum"] = 0
		a.NPC.CustomVars["sanmaBuffStacks"] = 0
		a.NPC.CustomVars["sanmaCombatAnnounced"] = uint64(0)
	}
}

func npcDisplayName(a *Actor) string {
	if a == nil {
		return ""
	}
	if a.NPC != nil && a.NPC.CustomVars != nil {
		if revealed, ok := a.NPC.CustomVars["nameRevealed"].(bool); ok && !revealed {
			if dName, ok := a.NPC.CustomVars["disguiseName"].(string); ok && dName != "" {
				return dName
			}
		}
	}
	return a.Name
}

// onNpcProvokedSpecialLocked handles hit reactions for special NPCs.
// Returns true when it consumes the provoke (e.g. T91 flees instead of aggroing).
func (w *SimWorld) onNpcProvokedSpecialLocked(target, attacker *Actor) bool {
	if target == nil || !target.IsBot || target.NPC == nil || target.NpcType != 91 {
		return false
	}
	if target.NPC.CustomVars == nil {
		target.NPC.CustomVars = make(map[string]any)
	}
	if revealed, ok := target.NPC.CustomVars["nameRevealed"].(bool); ok && !revealed {
		target.NPC.CustomVars["nameRevealed"] = true
		if z := w.zones[target.MapID]; z != nil {
			z.Floats = append(z.Floats, CombatFloat{
				ID: w.allocID(), X: target.X, Y: target.Y - 0.8, Text: "身份暴露!", Color: "crit", TTL: 1.4,
			})
		}
		if attacker != nil && !attacker.IsBot {
			w.pushLog(attacker.ID, "combat", fmt.Sprintf("目标的伪装被击破，显露出真名「%s」并开始惊慌逃离！", target.Name))
		}
	}
	target.SpeedMult = t91FleeSpeedMult
	target.NPC.AggroTargetID = 0
	target.NPC.AggroTimer = 0
	target.NPC.ProvokeBonusLeft = 0
	target.NPC.State = NPCStateFlee
	target.NPC.CustomVars["fleeLeft"] = t91FleeDurationSec
	if attacker != nil {
		target.NPC.CustomVars["fleeFromID"] = attacker.ID
		target.NPC.CustomVars["fleeFromX"] = attacker.X
		target.NPC.CustomVars["fleeFromY"] = attacker.Y
	} else {
		target.NPC.CustomVars["fleeFromID"] = uint64(0)
		target.NPC.CustomVars["fleeFromX"] = target.X + 1.0
		target.NPC.CustomVars["fleeFromY"] = target.Y
	}
	return true
}

func (w *SimWorld) computeNpcFleeMoveLocked(b *Actor, stepDt float64) (mx, my, yaw float64, active bool) {
	if b == nil || b.NPC == nil || b.NPC.State != NPCStateFlee || b.NPC.CustomVars == nil {
		return 0, 0, 0, false
	}
	fleeLeft, _ := b.NPC.CustomVars["fleeLeft"].(float64)
	fleeLeft -= stepDt
	if fleeLeft < 0 {
		fleeLeft = 0
	}
	b.NPC.CustomVars["fleeLeft"] = fleeLeft

	fx, _ := b.NPC.CustomVars["fleeFromX"].(float64)
	fy, _ := b.NPC.CustomVars["fleeFromY"].(float64)
	fromID, _ := b.NPC.CustomVars["fleeFromID"].(uint64)
	threatAliveSameMap := false
	if fromID != 0 {
		if threat := w.actors[fromID]; threat != nil && threat.Alive && threat.MapID == b.MapID {
			fx, fy = threat.X, threat.Y
			threatAliveSameMap = true
			b.NPC.CustomVars["fleeFromX"] = fx
			b.NPC.CustomVars["fleeFromY"] = fy
		}
	}

	dx := WrapDelta(b.X-fx, MapSize)
	dy := WrapDelta(b.Y-fy, MapSize)
	dist := math.Hypot(dx, dy)
	if fleeLeft <= 0 && (!threatAliveSameMap || dist >= 14.0) {
		b.NPC.State = NPCStateIdle
		return 0, 0, b.AimYaw, false
	}
	if dist < 1e-4 {
		ang := b.BotPatrolAngle
		return math.Cos(ang), math.Sin(ang), ang, true
	}
	return dx / dist, dy / dist, math.Atan2(dy, dx), true
}

func (w *SimWorld) onNpcKilledSpecialLocked(target, killer *Actor) {
	if target == nil || !target.IsBot {
		return
	}
	switch target.NpcType {
	case 91:
		if target.NPC != nil && target.NPC.CustomVars != nil {
			target.NPC.CustomVars["nameRevealed"] = true
		}
		sanmaAct, _ := w.Match.Vars["sanmaact"].(bool)
		sanmaDead, _ := w.Match.Vars["sanmadead"].(bool)
		if sanmaAct || sanmaDead {
			return
		}
		sanmaDef := w.findNpcDef(15, "【SANMA_TK】")
		if sanmaDef == nil {
			if defs := w.npcDefsByType(15); len(defs) > 0 {
				sanmaDef = defs[0]
			}
		}
		if sanmaDef == nil {
			return
		}
		spawnMap := target.MapID
		if picked, ok := w.randNpcOpenMapLocked(true, true); ok {
			spawnMap = picked
		}
		z := w.zones[spawnMap]
		if z == nil {
			return
		}
		sx, sy := w.FindOpenActorSpawn(z)
		sanma := w.spawnNpcFromDef(spawnMap, sanmaDef, sx, sy)
		if sanma != nil && killer != nil && !killer.IsBot {
			sanma.NPC.CustomVars["sanmaHotMap"] = killer.MapID
			sanma.NPC.CustomVars["sanmaHotX"] = killer.X
			sanma.NPC.CustomVars["sanmaHotY"] = killer.Y
			sanma.NPC.CustomVars["sanmaHotActorID"] = killer.ID
			sanma.NPC.CustomVars["sanmaHotTTL"] = sanmaHotTTLSec
		}
		w.Match.SetVar("sanmaact", true)
		w.sanmaSayLocked(w.pickSanmaLine(sanmaChatShowup))
	case 15:
		if target.Name == "【SANMA_TK】" {
			w.Match.SetVar("sanmadead", true)
		}
	}
}

func (w *SimWorld) findLiveSanmaLocked() *Actor {
	for _, a := range w.actors {
		if a.IsBot && a.Alive && a.NpcType == 15 && a.Name == "【SANMA_TK】" && a.NPC != nil {
			return a
		}
	}
	return nil
}

// recordSanmaIntelLocked feeds kill/explosion broadcasts to live 【SANMA_TK】 so she tracks noisy players across maps.
func (w *SimWorld) recordSanmaIntelLocked(suspect *Actor, mapID int, x, y float64) {
	sanma := w.findLiveSanmaLocked()
	if sanma == nil || sanma.NPC.CustomVars == nil {
		return
	}
	sanma.NPC.CustomVars["sanmaHotMap"] = mapID
	sanma.NPC.CustomVars["sanmaHotX"] = x
	sanma.NPC.CustomVars["sanmaHotY"] = y
	if suspect != nil && !suspect.IsBot {
		sanma.NPC.CustomVars["sanmaHotActorID"] = suspect.ID
	}
	sanma.NPC.CustomVars["sanmaHotTTL"] = sanmaHotTTLSec
}

func (w *SimWorld) sanmaRelocateLocked(sanma *Actor, destMap int, nearX, nearY float64, hasNear bool, linePool []string) {
	tz := w.zones[destMap]
	if tz == nil || sanma == nil || sanma.NPC == nil {
		return
	}
	var sx, sy float64
	if hasNear {
		placed := false
		for i := 0; i < 8; i++ {
			ang := npcRandFloat(sanma.NPC, sanma.ID) * math.Pi * 2
			dist := npcRandRange(sanma.NPC, sanma.ID, 10.0, 16.0)
			cx := WrapCoord(nearX+math.Cos(ang)*dist, MapSize)
			cy := WrapCoord(nearY+math.Sin(ang)*dist, MapSize)
			if !circleHitsAnyObstacle(tz, cx, cy, actorCollisionRadius(sanma)+0.2) {
				sx, sy = cx, cy
				placed = true
				break
			}
		}
		if !placed {
			sx, sy = w.FindOpenActorSpawn(tz)
		}
	} else {
		sx, sy = w.FindOpenActorSpawn(tz)
	}
	sanma.MapID = destMap
	sanma.X, sanma.Y = sx, sy
	sanma.NPC.HomeX, sanma.NPC.HomeY = sx, sy
	sanma.NPC.AggroTargetID = 0
	sanma.NPC.AggroTimer = 0
	sanma.NPC.ProvokeBonusLeft = 0
	sanma.NPC.HasIdleTarget = false
	sanma.NPC.SmoothMoveX, sanma.NPC.SmoothMoveY = 0, 0
	sanma.NPC.LastX, sanma.NPC.LastY = sx, sy
	sanma.NPC.HasLastPos = true
	if hasNear {
		sanma.NPC.LastSeenX, sanma.NPC.LastSeenY = nearX, nearY
		sanma.NPC.HasLastSeen = true
		sanma.NPC.AlertLeft = 8.0
		sanma.NPC.State = NPCStateAlert
	} else {
		sanma.NPC.HasLastSeen = false
		sanma.NPC.AlertLeft = 0
		sanma.NPC.State = NPCStateIdle
	}
	w.zoneIndexDirty = true
	msg := strings.ReplaceAll(w.pickSanmaLine(linePool), "[pls]", tz.Meta.Name)
	w.sanmaSayLocked(msg)
}

func (w *SimWorld) stepSanmaAILocked(sanma *Actor, stepDt float64) {
	if sanma == nil || sanma.NPC == nil || sanma.NpcType != 15 {
		return
	}
	cv := sanma.NPC.CustomVars
	if cv == nil {
		return
	}
	decVar := func(key string) float64 {
		v, _ := cv[key].(float64)
		if v > 0 {
			v -= stepDt
			if v < 0 {
				v = 0
			}
			cv[key] = v
		}
		return v
	}

	standby := decVar("sanmaStandby")
	relocCD := decVar("sanmaRelocateCD")
	cureCD := decVar("sanmaCureCD")
	hotTTL := decVar("sanmaHotTTL")

	// Self-heal / self-buff below 75% HP (rate-limited for real-time 30Hz fairness).
	if sanma.MaxHP > 0 && float64(sanma.HP) <= float64(sanma.MaxHP)*0.75 && cureCD <= 0 {
		cureNum, _ := cv["sanmaCureNum"].(int)
		buffStacks, _ := cv["sanmaBuffStacks"].(int)
		cureNum++
		if w.rng.Intn(5) < cureNum && buffStacks < sanmaMaxBuffStacks {
			cv["sanmaCureNum"] = 0
			cv["sanmaBuffStacks"] = buffStacks + 1
			sanma.MaxHP = int(math.Round(float64(sanma.MaxHP) * 1.05))
			sanma.HP = sanma.MaxHP
			sanma.BaseAtt = int(math.Round(float64(sanma.BaseAtt) * 1.10))
			sanma.BaseDef = int(math.Round(float64(sanma.BaseDef) * 1.10))
			for k, v := range sanma.Proficiencies {
				sanma.Proficiencies[k] = int(math.Round(float64(v) * 1.10))
			}
			w.sanmaSayLocked(w.pickSanmaLine(sanmaChatBuff))
		} else {
			cv["sanmaCureNum"] = cureNum
			sanma.HP = sanma.MaxHP
			w.sanmaSayLocked(w.pickSanmaLine(sanmaChatCure))
		}
		cv["sanmaCureCD"] = sanmaCureCDSec
	}

	if standby > 0 || decVar("sanmaTimer") > 0 {
		return
	}
	cv["sanmaTimer"] = sanmaEvalIntervalSec

	// Sample loud SoundPings on current map or nearby open maps when no hot broadcast is active.
	if hotTTL <= 0 {
		if z := w.zones[sanma.MapID]; z != nil && len(z.SoundPings) > 0 {
			p := z.SoundPings[len(z.SoundPings)-1]
			cv["sanmaHotMap"] = sanma.MapID
			cv["sanmaHotX"] = p.X
			cv["sanmaHotY"] = p.Y
			cv["sanmaHotTTL"] = 8.0
			hotTTL = 8.0
		}
	}

	var humans []*Actor
	for _, a := range w.actors {
		if !a.IsBot && a.Alive && a.Player != nil {
			humans = append(humans, a)
		}
	}
	if len(humans) == 0 {
		return
	}

	type scoredHuman struct {
		actor  *Actor
		rpRate float64
	}
	ranked := make([]scoredHuman, 0, len(humans))
	for _, h := range humans {
		surv := math.Max(10.0, h.Player.SurvivalSec)
		ranked = append(ranked, scoredHuman{actor: h, rpRate: float64(h.RP) / surv})
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].rpRate == ranked[j].rpRate {
			return ranked[i].actor.Kills > ranked[j].actor.Kills
		}
		return ranked[i].rpRate > ranked[j].rpRate
	})
	limit := int(math.Round(float64(len(ranked)) / 2.0))
	if limit < 1 {
		limit = 1
	}
	topSet := make(map[uint64]bool, limit)
	for i := 0; i < limit; i++ {
		topSet[ranked[i].actor.ID] = true
	}

	hotMap, _ := cv["sanmaHotMap"].(int)
	hotX, _ := cv["sanmaHotX"].(float64)
	hotY, _ := cv["sanmaHotY"].(float64)
	hotActorID, _ := cv["sanmaHotActorID"].(uint64)

	var huntTarget *Actor
	for _, s := range ranked {
		h := s.actor
		if topSet[h.ID] && (h.RP >= 50 || (hotTTL > 0 && h.ID == hotActorID && h.Kills > 0)) {
			huntTarget = h
			break
		}
	}

	if huntTarget != nil {
		if huntTarget.MapID != sanma.MapID && relocCD <= 0 {
			if tz := w.zones[huntTarget.MapID]; tz != nil && !tz.Meta.Restricted {
				w.sanmaRelocateLocked(sanma, huntTarget.MapID, huntTarget.X, huntTarget.Y, true, sanmaChatMove)
				cv["sanmaRelocateCD"] = sanmaRelocateCDSec
				return
			}
		}
		if huntTarget.MapID == sanma.MapID {
			announced, _ := cv["sanmaCombatAnnounced"].(uint64)
			if announced != huntTarget.ID {
				cv["sanmaCombatAnnounced"] = huntTarget.ID
				msg := strings.ReplaceAll(w.pickSanmaLine(sanmaChatCombat), "[plyr]", huntTarget.Name)
				w.sanmaSayLocked(msg)
			}
			w.provokeNpcLocked(sanma, huntTarget)
			return
		}
	}

	// Chase sound/broadcast intel even if RP isn't high yet.
	if hotTTL > 0 && hotMap != sanma.MapID && relocCD <= 0 {
		if tz := w.zones[hotMap]; tz != nil && !tz.Meta.Restricted {
			w.sanmaRelocateLocked(sanma, hotMap, hotX, hotY, true, sanmaChatMove)
			cv["sanmaRelocateCD"] = sanmaRelocateCDSec
			return
		}
	}

	// Avoid innocents (low-RP / bottom-half players) when alone with them.
	if relocCD <= 0 && sanma.NPC.AggroTargetID == 0 {
		hasInnocentNear := false
		for _, h := range humans {
			if h.MapID != sanma.MapID {
				continue
			}
			if (!topSet[h.ID] || h.RP < 50) && TorusDistSq(sanma.X, sanma.Y, h.X, h.Y, MapSize) <= 14.0*14.0 {
				hasInnocentNear = true
				break
			}
		}
		if hasInnocentNear {
			var openOpts []int
			for _, mid := range w.zoneOrder {
				if mid == sanma.MapID {
					continue
				}
				if z := w.zones[mid]; z != nil && !z.Meta.Restricted && !z.Meta.NoRandomNPC {
					openOpts = append(openOpts, mid)
				}
			}
			if len(openOpts) > 0 {
				dest := openOpts[w.rng.Intn(len(openOpts))]
				w.sanmaRelocateLocked(sanma, dest, 0, 0, false, sanmaChatMove2)
				cv["sanmaRelocateCD"] = sanmaRelocateCDSec
			}
		}
	}
}

func (w *SimWorld) handleSanmaChatQueryLocked(rawText string) {
	if w.findLiveSanmaLocked() == nil {
		return
	}
	upper := strings.ToUpper(rawText)
	if !strings.Contains(rawText, "静流") && !strings.Contains(upper, "SANMA") {
		return
	}
	if !strings.Contains(rawText, "位置") && !strings.Contains(rawText, "哪") {
		return
	}
	var requested []string
	for _, kw := range sanmaItemKeywords {
		matched := true
		for _, part := range strings.Split(kw.key, " ") {
			if part != "" && !strings.Contains(rawText, part) {
				matched = false
				break
			}
		}
		if matched {
			requested = append(requested, kw.itemName)
		}
	}
	if len(requested) == 0 {
		return
	}

	found := make(map[string][]string, len(requested))
	for _, want := range requested {
		seenMap := make(map[int]bool)
		for _, mid := range w.zoneOrder {
			z := w.zones[mid]
			if z == nil {
				continue
			}
			for _, gi := range z.Items {
				if gi.Item.Name == want && !seenMap[mid] {
					seenMap[mid] = true
					found[want] = append(found[want], z.Meta.Name)
				}
			}
		}
	}

	var missed []string
	for _, want := range requested {
		if maps := found[want]; len(maps) > 0 {
			msg := strings.ReplaceAll(w.pickSanmaLine(sanmaChatItem), "[itm]", want)
			msg = strings.ReplaceAll(msg, "[plss]", strings.Join(maps, "、"))
			w.sanmaSayLocked(msg)
		} else {
			missed = append(missed, want)
		}
	}
	if len(missed) > 0 {
		msg := strings.ReplaceAll(w.pickSanmaLine(sanmaChatMiss), "[unfound]", strings.Join(missed, "、"))
		w.sanmaSayLocked(msg)
	}
}
