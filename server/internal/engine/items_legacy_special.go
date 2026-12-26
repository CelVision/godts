package engine

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"dts2d/internal/config"
)

func fireseedRank(name string) int {
	for _, r := range strings.TrimSpace(name) {
		switch r {
		case '◆':
			return 1
		case '✦':
			return 2
		case '★':
			return 3
		case '☾':
			return 4
		case '☼':
			return 5
		}
		break
	}
	return 0
}

func ensureCustomVars(a *Actor) map[string]any {
	if a.Player == nil {
		return nil
	}
	if a.Player.CustomVars == nil {
		a.Player.CustomVars = make(map[string]any)
	}
	return a.Player.CustomVars
}

func customVarInt(a *Actor, key string) int {
	if a == nil || a.Player == nil || a.Player.CustomVars == nil {
		return 0
	}
	switch v := a.Player.CustomVars[key].(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	default:
		return 0
	}
}

func setCustomVarInt(a *Actor, key string, val int) {
	if m := ensureCustomVars(a); m != nil {
		m[key] = val
	}
}

func customVarBool(a *Actor, key string) bool {
	if a == nil || a.Player == nil || a.Player.CustomVars == nil {
		return false
	}
	b, _ := a.Player.CustomVars[key].(bool)
	return b
}

func setCustomVarBool(a *Actor, key string, val bool) {
	if m := ensureCustomVars(a); m != nil {
		m[key] = val
	}
}

func (w *SimWorld) killSelfBySpecialItemLocked(a *Actor, itemName, broadcastMsg string, leaveCorpse bool, stateCodes ...int) {
	if a == nil {
		return
	}
	sc := 30
	if len(stateCodes) > 0 && stateCodes[0] >= 10 {
		sc = stateCodes[0]
	}
	a.HP = 0
	if w.Mode == "demo" {
		a.HP = a.MaxHP
		a.SP = a.MaxSP
		a.Injuries = ""
		a.Ailments = ""
		a.X, a.Y = MapCenter, MapCenter
		a.Alive = true
		w.pushLog(a.ID, "combat", fmt.Sprintf("（触发「%s」阵亡判定，沙盒模式下已在广场复活重置）", itemName))
		return
	}
	a.Alive = false
	if a.Player != nil {
		a.Player.Eliminated = true
		lw, _ := w.actorLastWordLocked(a)
		w.freezeDeathRecordLocked(a, sc, "", itemName, lw)
	}
	if leaveCorpse {
		w.spawnCorpseLocked(a)
	}
	if broadcastMsg != "" {
		w.broadcastGlobalLog("broadcast", broadcastMsg)
	}
	w.triggerKillAndLastWordSpeechLocked(nil, a)
	w.recountPlayersLocked()
	w.checkSurvivalEndingLocked()
}

func (w *SimWorld) useFireseedDataLocked(a *Actor, hotbarSlot int, it *config.ItemSpec) {
	if a == nil || it == nil {
		return
	}
	name := it.Name
	if it.Kind == "P🎆" {
		w.pushLog(a.ID, "combat", fmt.Sprintf("这个「%s」有毒！余烬向天上盘旋飞舞，消失了。", name))
		w.clearBagSlotLocked(a, hotbarSlot)
		return
	}

	rank := fireseedRank(name)
	if rank == 0 {
		a.HP = maxInt(a.HP, a.MaxHP)
		a.SP = maxInt(a.SP, a.MaxSP)
		if it.Stack >= 0 {
			consumeOneItemStack(w, a, hotbarSlot, it)
		}
		w.pushLog(a.ID, "loot", fmt.Sprintf("你将「%s」吞下了肚，感觉焕然一新（生命与体力回满）！", name))
		return
	}

	consumed := false
	switch it.Kind {
	case "🎆H":
		addSP := maxInt(0, a.MaxSP-a.SP)
		if addSP > it.Effect {
			addSP = it.Effect
		}
		var gainMax int
		switch rank {
		case 1:
			gainMax = int(math.Round(float64(a.MaxHP) * 0.51))
		case 2:
			gainMax = int(math.Round(float64(a.MaxHP) * 1.08))
		case 3:
			gainMax = int(math.Round(float64(a.MaxHP) * 2.33))
		case 4:
			gainMax = int(math.Round(float64(a.MaxHP) * 5.73))
		default:
			gainMax = -1
		}
		if gainMax >= 0 {
			capHP := a.MaxHP + gainMax
			addHP := maxInt(0, minInt(it.Effect, capHP-a.HP))
			if addHP <= 0 {
				w.pushLog(a.ID, "loot", fmt.Sprintf("将「%s」吞下，但生命上限溢出额度已满！需要找更高纯度的代码片段。", name))
				return
			}
			a.HP += addHP
			a.SP += addSP
			gainless := maxInt(0, capHP-a.HP)
			msg := fmt.Sprintf("吞下「%s」，恢复 +%d 生命与 +%d 体力（可突破上限，当前仍可获得 %d 临时生命）。", name, addHP, addSP, gainless)
			if gainless < it.Effect {
				msg += " 该纯度片段即将达到上限！"
			}
			w.pushLog(a.ID, "loot", msg)
		} else {
			a.HP += it.Effect
			a.SP += addSP
			w.pushLog(a.ID, "loot", fmt.Sprintf("吞下「%s」，恢复 +%d 生命（无上限）与 +%d 体力！", name, it.Effect, addSP))
		}
		consumed = true

	case "🎆V":
		caps := [5]int{0, 201, 502, 2003, 8011}
		if a.Proficiencies == nil {
			a.Proficiencies = make(map[string]int)
		}
		if rank <= 4 {
			cur := customVarInt(a, "fireseed_prof_add")
			next := cur + it.Effect
			if next >= caps[rank] {
				w.pushLog(a.ID, "loot", fmt.Sprintf("吞下「%s」，但该纯度的全系熟练度承载已满！需要更高纯度的代码片段。", name))
				return
			}
			setCustomVarInt(a, "fireseed_prof_add", next)
			for _, pk := range []string{"WP", "WK", "WG", "WC", "WD", "WF"} {
				a.Proficiencies[pk] += it.Effect
			}
			gainless := maxInt(0, caps[rank]-next)
			w.pushLog(a.ID, "loot", fmt.Sprintf("吞下「%s」，全系熟练度 +%d（该纯度剩余可获 %d 点）！", name, it.Effect, gainless))
		} else {
			for _, pk := range []string{"WP", "WK", "WG", "WC", "WD", "WF"} {
				a.Proficiencies[pk] += it.Effect
			}
			w.pushLog(a.ID, "loot", fmt.Sprintf("吞下「%s」，全系熟练度 +%d（无上限）！", name, it.Effect))
		}
		consumed = true

	case "🎆O":
		caps := [5]int{0, 1001, 3002, 5003, 8008}
		if rank <= 4 {
			cur := customVarInt(a, "fireseed_mhp_add")
			next := cur + it.Effect
			if next >= caps[rank] {
				w.pushLog(a.ID, "loot", fmt.Sprintf("吞下「%s」，但该纯度的生命上限承载已满！需要更高纯度的代码片段。", name))
				return
			}
			setCustomVarInt(a, "fireseed_mhp_add", next)
			a.MaxHP += it.Effect
			gainless := maxInt(0, caps[rank]-next)
			w.pushLog(a.ID, "loot", fmt.Sprintf("吞下「%s」，最大生命值 +%d（当前上限 %d，该纯度剩余可获 %d 点）！", name, it.Effect, a.MaxHP, gainless))
		} else {
			a.MaxHP += it.Effect
			w.pushLog(a.ID, "loot", fmt.Sprintf("吞下「%s」，最大生命值 +%d（当前上限 %d，无上限）！", name, it.Effect, a.MaxHP))
		}
		consumed = true

	case "🎆D":
		caps := [5]int{0, 1001, 3002, 5003, 8008}
		if rank <= 4 {
			cur := customVarInt(a, "fireseed_def_add")
			next := cur + it.Effect
			if next >= caps[rank] {
				w.pushLog(a.ID, "loot", fmt.Sprintf("吞下「%s」，但该纯度的基础防御承载已满！需要更高纯度的代码片段。", name))
				return
			}
			setCustomVarInt(a, "fireseed_def_add", next)
			a.BaseDef += it.Effect
			gainless := maxInt(0, caps[rank]-next)
			w.pushLog(a.ID, "loot", fmt.Sprintf("吞下「%s」，基础防御力 +%d（当前 %d，该纯度剩余可获 %d 点）！", name, it.Effect, a.BaseDef, gainless))
		} else {
			a.BaseDef += it.Effect
			w.pushLog(a.ID, "loot", fmt.Sprintf("吞下「%s」，基础防御力 +%d（当前 %d，无上限）！", name, it.Effect, a.BaseDef))
		}
		consumed = true

	default:
		w.pushLog(a.ID, "loot", fmt.Sprintf("端详了「%s」，这段代码暂无可直接执行的逻辑。", name))
		return
	}

	if consumed {
		setCustomVarInt(a, "fireseed_ash_usage", customVarInt(a, "fireseed_ash_usage")+rank)
		if it.Stack >= 0 {
			consumeOneItemStack(w, a, hotbarSlot, it)
		}
	}
}

func (w *SimWorld) useFireseedBoxLocked(a *Actor, hotbarSlot int, it *config.ItemSpec) {
	if a == nil || it == nil {
		return
	}
	origName := it.Name
	poolName := "randomFS"
	dice := w.rng.Intn(1000) + 1
	tierKey := "lesserdata"
	if it.Kind == "🎆C" {
		if tp, ok := w.gd.LootPools.TieredPools["randomFSW"]; ok && len(tp.Tiers) > 0 {
			poolName = "randomFSW"
			switch {
			case dice <= 660:
				tierKey = "selfjoke"
			case dice <= 996:
				tierKey = "jokeonothers"
			default:
				tierKey = "superjoke"
			}
		}
	}
	if poolName == "randomFS" {
		switch {
		case dice <= 420:
			tierKey = "lesserdata"
		case dice <= 740:
			tierKey = "item"
		case dice <= 927:
			tierKey = "constructs"
		case dice <= 998:
			tierKey = "material"
		default:
			tierKey = "sundata"
		}
	}

	var picked config.ItemSpec
	var ok bool
	if tp, exists := w.gd.LootPools.TieredPools[poolName]; exists {
		picked, ok = w.drawFromPoolLocked(tp.Tiers[tierKey])
	}
	consumeOneItemStack(w, a, hotbarSlot, it)
	if !ok {
		w.pushLog(a.ID, "loot", fmt.Sprintf("打开了「%s」，但里面一片空白。", origName))
		return
	}
	if tierKey == "sundata" || tierKey == "superjoke" {
		w.broadcastGlobalLog("broadcast", fmt.Sprintf("【种火礼盒】「%s」开启「%s」，竟抽出了稀有奖品「%s」！", a.Name, origName, picked.Name))
	}
	w.giveItemOrDropLocked(a, picked, fmt.Sprintf("打开「%s」", origName))
}

func (w *SimWorld) useSummonKeyLocked(a *Actor, hotbarSlot int, it *config.ItemSpec) {
	if a == nil || it == nil || w.Match.IsEnded() {
		return
	}
	if w.Match.Phase == MatchPhaseDuel || w.Match.DuelStarted {
		w.pushLog(a.ID, "system", fmt.Sprintf("当前处于死斗模式，无法使用「%s」部署新的 NPC。", it.Name))
		return
	}
	keyName := it.Name
	beh := it.BehaviorID
	consumeOneItemStack(w, a, hotbarSlot, it)

	spawnSortedType := func(typeID int, perDef int) int {
		defs := w.npcDefsByType(typeID)
		sort.Slice(defs, func(i, j int) bool { return defs[i].ID < defs[j].ID })
		if len(defs) == 0 {
			return 0
		}
		maps := w.pickSummonMapsLocked(len(defs) * perDef)
		idx := 0
		count := 0
		for _, def := range defs {
			for k := 0; k < perDef; k++ {
				mid := a.MapID
				if idx < len(maps) {
					mid = maps[idx]
				}
				idx++
				if tz := w.zones[mid]; tz != nil {
					sx, sy := w.FindOpenActorSpawn(tz)
					w.spawnNpcFromDef(mid, def, sx, sy)
					count++
				}
			}
		}
		return count
	}

	switch beh {
	case config.BehaviorStoryKeyFragment:
		cnt := spawnSortedType(2, 2)
		w.pushLog(a.ID, "system", fmt.Sprintf("嗯……？只有「%s」也能用吗？已将 %d 名全息思念体部署进了战场！", keyName, cnt))
		w.broadcastGlobalLog("broadcast", fmt.Sprintf("【增援部署】「%s」使用了「%s」，%d 名思念体已被投放至各个开放区域。", a.Name, keyName, cnt))

	case config.BehaviorStoryNPCKey1:
		c11 := spawnSortedType(11, 1)
		c13 := spawnSortedType(13, 1)
		w.pushLog(a.ID, "system", fmt.Sprintf("使用「%s」解锁一阶段 NPC！已部署 %d 名职人与 %d 名妖精幻象。", keyName, c11, c13))
		w.broadcastGlobalLog("broadcast", fmt.Sprintf("【一阶段钥匙】「%s」开启了「%s」，大量特殊 NPC 已加入战场！", a.Name, keyName))

	case config.BehaviorStoryNPCKey2:
		c5 := spawnSortedType(5, 2)
		c6 := spawnSortedType(6, 1)
		w.pushLog(a.ID, "system", fmt.Sprintf("使用「%s」解锁二阶段 NPC！已部署 %d 名英灵强敌与 %d 名暗杀者。", keyName, c5, c6))
		w.broadcastGlobalLog("broadcast", fmt.Sprintf("【二阶段钥匙】「%s」使用了「%s」，凶恶 NPC 已降临战场！", a.Name, keyName))

	case config.BehaviorStoryFireseedKey:
		defs := w.npcDefsByType(92)
		sort.Slice(defs, func(i, j int) bool { return defs[i].ID < defs[j].ID })
		if len(defs) > 5 {
			defs = defs[:5]
		}
		cnt := 0
		maps := w.pickSummonMapsLocked(len(defs) * 5)
		idx := 0
		for _, def := range defs {
			for k := 0; k < 5; k++ {
				mid := a.MapID
				if idx < len(maps) {
					mid = maps[idx]
				}
				idx++
				if tz := w.zones[mid]; tz != nil {
					sx, sy := w.FindOpenActorSpawn(tz)
					w.spawnNpcFromDef(mid, def, sx, sy)
					cnt++
				}
			}
		}
		w.pushLog(a.ID, "system", fmt.Sprintf("使用了「%s」——你在战场中放出了 %d 个种火节点！", keyName, cnt))
		w.broadcastGlobalLog("broadcast", fmt.Sprintf("【种火释放】「%s」转动「%s」，%d 名种火已被散播在战场之中！", a.Name, keyName, cnt))

	case config.BehaviorUtilSummonDianche:
		defs := w.npcDefsByType(89)
		sort.Slice(defs, func(i, j int) bool { return defs[i].ID < defs[j].ID })
		if len(defs) > 7 {
			defs = defs[:7]
		}
		if len(defs) == 0 {
			w.pushLog(a.ID, "system", "【电掣】线路暂时无人接听。")
			return
		}
		picked := defs[w.rng.Intn(len(defs))]
		mid := a.MapID
		if maps := w.pickSummonMapsLocked(1); len(maps) > 0 {
			mid = maps[0]
		}
		if tz := w.zones[mid]; tz != nil {
			sx, sy := w.FindOpenActorSpawn(tz)
			w.spawnNpcFromDef(mid, picked, sx, sy)
		}
		w.pushLog(a.ID, "system", fmt.Sprintf("【电掣】公司为你服务，神秘来客「%s」已空降战场！", picked.Name))
		w.broadcastGlobalLog("broadcast", fmt.Sprintf("【电掣降临】「%s」启动「%s」，「%s」闪亮登场！", a.Name, keyName, picked.Name))
	}
}

func (w *SimWorld) useFireseedWarpLocked(a *Actor, hotbarSlot int, it *config.ItemSpec) {
	if a == nil || it == nil || w.Match.IsEnded() {
		return
	}
	type warpChoice struct {
		mapID int
		quote string
	}
	choices := []warpChoice{
		{0, "不过红暮看上去像个好人就是了……"},
		{22, "唔……这里是【约定】之地呢。"},
		{23, "唔……这里是【幻想】之地呢。"},
		{24, "唔……这里是【永恒】之地呢。"},
		{28, "唔……这里是【试炼】之地呢。"},
	}
	pick := choices[w.rng.Intn(len(choices))]
	targetID := pick.mapID
	tz := w.zones[targetID]
	if tz == nil && len(w.zoneOrder) > 0 {
		targetID = w.zoneOrder[w.rng.Intn(len(w.zoneOrder))]
		tz = w.zones[targetID]
	}
	if tz == nil {
		return
	}
	consumeOneItemStack(w, a, hotbarSlot, it)
	moved := 0
	for _, npc := range w.actors {
		if npc == nil || !npc.IsBot || !npc.Alive || npc.NpcType != 92 {
			continue
		}
		npc.MapID = targetID
		npc.X, npc.Y = w.FindOpenActorSpawn(tz)
		moved++
	}
	locName := tz.Meta.Name
	w.pushLog(a.ID, "system", fmt.Sprintf("使用了「%s」，全图 %d 个种火已被集体移送至【%s】！", it.Name, moved, locName))
	w.broadcastGlobalLog("broadcast", fmt.Sprintf("【种火移位】「%s」使用了种火定点移位装置，全部种火已迁往【%s】。", a.Name, locName))
	w.broadcastChatEventLocked("chat_story", "【Ｅ】", "", fmt.Sprintf("看起来有搅局的人出现了，我们被全扔去了【%s】", locName))
	w.broadcastChatEventLocked("chat_story", "【Ｐ】", "", pick.quote)
}

func (w *SimWorld) useFireseedGatherLocked(a *Actor, hotbarSlot int, it *config.ItemSpec) {
	if a == nil || it == nil || w.Match.IsEnded() {
		return
	}
	tz := w.zones[a.MapID]
	if tz == nil {
		return
	}
	origin := it.EffectiveOriginName()
	if origin != "✦呼唤种火✦" {
		consumeOneItemStack(w, a, hotbarSlot, it)
	}
	moved := 0
	for _, npc := range w.actors {
		if npc == nil || !npc.IsBot || !npc.Alive || npc.NpcType != 92 {
			continue
		}
		npc.MapID = a.MapID
		npc.X, npc.Y = w.FindOpenActorSpawn(tz)
		moved++
	}
	w.pushLog(a.ID, "system", fmt.Sprintf("使用了「%s」，全图 %d 个种火被瞬间传送到了你的所在区域【%s】！", it.Name, moved, tz.Meta.Name))
	w.broadcastGlobalLog("broadcast", fmt.Sprintf("【种火聚集】「%s」呼唤了全域种火，共有 %d 个种火向【%s】聚集！", a.Name, moved, tz.Meta.Name))
	if origin == "✦呼唤种火✦" {
		w.broadcastChatEventLocked("chat_story", "【Ｅ】", "", "听到了……")
		w.broadcastChatEventLocked("chat_story", "【Ｐ】", "", "…………召唤…………")
	} else {
		w.broadcastChatEventLocked("chat_story", "【Ｅ】", "", "看起来有搅局的人出现了，我们被什么玩家全体移动了位置呢。")
		w.broadcastChatEventLocked("chat_story", "【Ｐ】", "", fmt.Sprintf("看一下实时棋盘地图，我们在【%s】这边哦！", tz.Meta.Name))
	}
}

func (w *SimWorld) useRelocateHeroinesLocked(a *Actor, hotbarSlot int, it *config.ItemSpec) {
	if a == nil || it == nil || w.Match.IsEnded() {
		return
	}
	var targets []*Actor
	for _, npc := range w.actors {
		if npc != nil && npc.IsBot && npc.Alive && npc.NpcType == 14 {
			targets = append(targets, npc)
		}
	}
	sort.Slice(targets, func(i, j int) bool { return targets[i].ID < targets[j].ID })
	if len(targets) == 0 {
		w.pushLog(a.ID, "system", "当前战场上没有存活的「数据碎片 三女主 (type 14)」，无法触发「群青多面体」。")
		return
	}

	var nonZero, allMaps []int
	for _, mid := range w.zoneOrder {
		if w.zones[mid] == nil {
			continue
		}
		allMaps = append(allMaps, mid)
		if mid != 0 {
			nonZero = append(nonZero, mid)
		}
	}
	pool := nonZero
	if len(pool) <= 1 {
		pool = allMaps
	}
	if len(pool) == 0 {
		return
	}

	var movedNames []string
	for _, npc := range targets {
		var cands []int
		for _, mid := range pool {
			if mid != npc.MapID {
				cands = append(cands, mid)
			}
		}
		if len(cands) == 0 {
			cands = pool
		}
		nextMid := cands[w.rng.Intn(len(cands))]
		if tz := w.zones[nextMid]; tz != nil {
			npc.MapID = nextMid
			npc.X, npc.Y = w.FindOpenActorSpawn(tz)
			w.pushLog(a.ID, "system", fmt.Sprintf("「%s」响应道具号召，转移到了【%s】。", npc.Name, tz.Meta.Name))
			movedNames = append(movedNames, fmt.Sprintf("%s→%s", npc.Name, tz.Meta.Name))
		}
	}
	if it.Stack >= 0 {
		consumeOneItemStack(w, a, hotbarSlot, it)
	}
	w.broadcastGlobalLog("broadcast", fmt.Sprintf("【多面体共鸣】「%s」使用「%s」，改变了三女主的动向（%s）。", a.Name, it.Name, strings.Join(movedNames, "、")))
}

func (w *SimWorld) applyL5AwakeningLocked(a *Actor, reason string) {
	if a == nil {
		return
	}
	if a.Proficiencies == nil {
		a.Proficiencies = make(map[string]int)
	}
	for _, pk := range []string{"WP", "WK", "WG", "WC", "WD", "WF"} {
		a.Proficiencies[pk] = 8010
	}
	a.BaseAtt = 13337
	a.BaseDef = 13337
	setCustomVarBool(a, "l5_awakened", true)
	w.pushLog(a.ID, "combat", reason)
	w.broadcastGlobalLog("broadcast", fmt.Sprintf("【L5 觉醒】「%s」触发了不可思议的力量，全系熟练与攻防已突破常理极限！", a.Name))
}

func (w *SimWorld) useH173SyringeLocked(a *Actor, hotbarSlot int, it *config.ItemSpec) {
	if a == nil || it == nil {
		return
	}
	itemName := it.Name
	consumeOneItemStack(w, a, hotbarSlot, it)
	w.pushLog(a.ID, "combat", "你考虑了一会，把袖子卷了起来，给自己注射了「H173」。")
	if w.rng.Intn(4097) == 4096 || customVarBool(a, "l5_awakened") {
		w.applyL5AwakeningLocked(a, "【L5 觉醒】不可思议的力量贯通全身！全系熟练变为 8010，基础攻防变为 13337！")
		return
	}
	w.pushLog(a.ID, "combat", "剧烈的药效瞬间吞噬了你的意识……你倒在地上失去了生命反应。")
	w.killSelfBySpecialItemLocked(a, itemName, fmt.Sprintf("【战况快报】「%s」注射了「%s」，当场暴毙身亡！", a.Name, itemName), true, 31)
}

func (w *SimWorld) useSCP294SolventLocked(a *Actor, hotbarSlot int, it *config.ItemSpec) {
	if a == nil || it == nil {
		return
	}
	name := it.Name
	consumeOneItemStack(w, a, hotbarSlot, it)
	mutated := customVarBool(a, "scp294_mutated")
	if a.Proficiencies == nil {
		a.Proficiencies = make(map[string]int)
	}

	switch name {
	case "溶剂SCP-294_PT_Poini_Kune":
		upBound := 573
		if a.MaxHP > 573 {
			upBound = a.MaxHP + a.MaxSP
		}
		up := w.rng.Intn(maxInt(1, upBound+1))
		hpDown, spDown := up, up
		if mutated {
			hpDown = int(math.Round(float64(up) * 1.5))
			spDown = hpDown
		}
		for _, pk := range []string{"WP", "WK", "WG", "WC", "WD", "WF"} {
			a.Proficiencies[pk] += up
		}
		a.RP += 500
		a.MaxHP -= hpDown
		a.MaxSP -= spDown
		w.pushLog(a.ID, "combat", fmt.Sprintf("喝下紫色幽光药剂！最大生命 -%d、最大体力 -%d，全系熟练度 +%d（RP +500）！", hpDown, spDown, up))

	case "溶剂SCP-294_PT_Arnval":
		upBound := 573
		if a.MaxSP > 573 {
			upBound = int(math.Round(float64(a.MaxSP) * 1.5))
		}
		up := w.rng.Intn(maxInt(1, upBound+1))
		down := up
		if mutated {
			down = int(math.Round(float64(up) * 1.5))
		}
		a.MaxHP += up
		a.BaseDef += up
		a.RP += 200
		a.MaxSP -= down
		a.BaseAtt -= down
		w.pushLog(a.ID, "combat", fmt.Sprintf("喝下白色气泡药剂！最大体力与基础攻击 -%d，最大生命与基础防御 +%d（RP +200）！", down, up))

	case "溶剂SCP-294_PT_Strarf":
		upBound := 573
		if a.MaxHP > 573 {
			upBound = int(math.Round(float64(a.MaxSP) * 1.5))
		}
		up := w.rng.Intn(maxInt(1, upBound+1))
		down := up
		if mutated {
			down = int(math.Round(float64(up) * 1.5))
		}
		a.MaxSP += up
		a.BaseAtt += up
		a.RP += 200
		a.MaxHP -= down
		a.BaseDef -= down
		w.pushLog(a.ID, "combat", fmt.Sprintf("喝下灰色气泡药剂！最大生命与基础防御 -%d，最大体力与基础攻击 +%d（RP +200）！", down, up))

	case "溶剂SCP-294_PT_ErulTron":
		a.Level = 0
		a.Exp = 0
		a.BaseAtt = int(math.Round(float64(a.BaseAtt) * 0.8))
		a.BaseDef = int(math.Round(float64(a.BaseDef) * 0.8))
		w.pushLog(a.ID, "combat", "喝下粉红光辉药剂！你的等级与经验值归零，基础攻击与防御变为了原来的 80%。")

	default:
		w.pushLog(a.ID, "loot", fmt.Sprintf("饮用了未知实验溶剂「%s」。", name))
	}

	if a.BaseAtt < 0 {
		a.BaseAtt = 0
	}
	if a.BaseDef < 0 {
		a.BaseDef = 0
	}
	if a.HP > a.MaxHP {
		a.HP = a.MaxHP
	}
	if a.SP > a.MaxSP {
		a.SP = a.MaxSP
	}
	if a.MaxHP <= 0 || a.MaxSP <= 0 {
		a.MaxHP = maxInt(0, a.MaxHP)
		a.MaxSP = maxInt(0, a.MaxSP)
		a.SP = minInt(a.SP, a.MaxSP)
		w.pushLog(a.ID, "combat", "看起来你的身体无法承受 SCP-294 药剂的能量……果然这一点都不值得……")
		w.killSelfBySpecialItemLocked(a, name, fmt.Sprintf("【战况快报】「%s」饮用「%s」导致机体过载崩溃而亡！", a.Name, name), true, 34)
		return
	}
	setCustomVarBool(a, "scp294_mutated", true)
	w.broadcastGlobalLog("broadcast", fmt.Sprintf("【人体实验】「%s」喝下了神秘的「%s」，身上发生了剧烈异变！", a.Name, name))
}

func (w *SimWorld) useRngBlessingLocked(a *Actor, hotbarSlot int, it *config.ItemSpec) {
	if a == nil || it == nil {
		return
	}
	itemName := it.Name
	consumeOneItemStack(w, a, hotbarSlot, it)
	w.applyL5AwakeningLocked(a, fmt.Sprintf("使用「%s」！天穹响起神秘语音「实行L5改造」——全系熟练变为 8010，基础攻防变为 13337！", itemName))
}

func (w *SimWorld) useEscapeTriggerLocked(a *Actor, hotbarSlot int, it *config.ItemSpec) {
	if a == nil || it == nil {
		return
	}
	itemName := it.Name
	consumeOneItemStack(w, a, hotbarSlot, it)

	type fragDef struct {
		name string
		kind string
	}
	var frags []fragDef
	var helperSpeaker, openingDesc, endingDesc string
	switch itemName {
	case "→【单兵撤退按钮】←":
		openingDesc = "你按下了「→【单兵撤退按钮】←」，按钮突然消失……随后听到了来自红暮的广播。"
		helperSpeaker = "【蓝凝】"
		frags = []fragDef{
			{"［ＩＮＮＯＣＥＮＣＥ］", "XA"},
			{"［ＤＩＬＩＧＥＮＣＥ］", "XA"},
			{"［ＣＯＮＳＣＩＥＮＣＥ］", "XA"},
		}
		endingDesc = "（合成这三个代码断片可制作「【E.S.C.A.P.E】」独自脱离幻境！）"
	case "→【神器任意门】←":
		openingDesc = "你将「→【神器任意门】←」种在地上，门扉突然消失……随后听到了来自红暮的广播。"
		helperSpeaker = "【？？？】"
		frags = []fragDef{
			{"［ΨТОВХ］", "XB"},
			{"［ЫΑИЙВХΨ］", "XB"},
			{"［ΩЙΑТΨ］", "XB"},
		}
		endingDesc = "（合成这三个代码断片可制作「【E.S.C.A.P.E】」独自脱离幻境！）"
	default:
		openingDesc = fmt.Sprintf("你启动了单人脱出机构「%s」……随后听到了来自红暮的广播。", itemName)
		helperSpeaker = "【？？？】"
		frags = []fragDef{
			{"［ｒｍ］", "XC"},
			{"［－ｒ］", "XC"},
			{"［－ｆ］", "XC"},
		}
		endingDesc = "（合成这三个代码断片可制作「【E.S.C.A.P.E】」独自脱离幻境！）"
	}

	w.broadcastChatEventLocked("chat_story", "红暮", "", "大家请注意，虚拟幻境系统似乎遭到了来自不明人士的入侵。")
	w.broadcastChatEventLocked("chat_story", "红暮", "", "如果你们发现了什么带有异样颜色的代码断片，千万别合成它们，老实带过来给我就行。")

	maps := w.pickSummonMapsLocked(len(frags))
	var locHints []string
	for i, fd := range frags {
		mid := a.MapID
		if i < len(maps) {
			mid = maps[i]
		}
		tz := w.zones[mid]
		if tz == nil {
			continue
		}
		spec := w.gd.NewItemBySpec(config.ItemSpec{Name: fd.name, Kind: fd.kind, Effect: 1, Stack: 1})
		_ = spec.Compile()
		sx, sy := w.FindOpenActorSpawn(tz)
		w.addGroundItemLocked(tz, &GroundItem{
			ID:   w.allocID(),
			Item: spec,
			X:    sx,
			Y:    sy,
			Tier: "ground",
		})
		locHints = append(locHints, fmt.Sprintf("%s→【%s】", fd.name, tz.Meta.Name))
	}

	w.pushLog(a.ID, "system", openingDesc)
	w.pushLog(a.ID, "loot", fmt.Sprintf("%s私聊提示：需要收集并合成三个代码断片：%s。祝你好运！%s", helperSpeaker, strings.Join(locHints, "，"), endingDesc))
}

func (w *SimWorld) useSoloEscapeLocked(a *Actor, hotbarSlot int, it *config.ItemSpec) {
	if a == nil || it == nil || w.Match.IsEnded() {
		return
	}
	itemName := it.Name
	consumeOneItemStack(w, a, hotbarSlot, it)
	w.pushLog(a.ID, "system", "万事俱备，只欠逃离！你触发了「【E.S.C.A.P.E】」，独自脱离了虚拟幻境！（获得独自逃脱成就进度与 +20 积分）")
	w.broadcastGlobalLog("broadcast", fmt.Sprintf("【独自逃脱】「%s」使用了「%s」，孤身一人成功逃离了虚拟幻境！", a.Name, itemName))
	if !a.IsBot && a.Player != nil {
		w.emitGameEventLocked(GameEvent{
			Type:             GameEventSoloEscape,
			UserID:           a.Player.UserID,
			ActorID:          a.ID,
			Name:             a.Name,
			ItemName:         itemName,
			ElapsedFromStart: maxFloat(0, w.SimTimeSec-w.Match.StartedAtSimSec),
		})
	}
	if w.Mode == "demo" {
		a.X, a.Y = MapCenter, MapCenter
		w.pushLog(a.ID, "system", "（沙盒演示模式下已将角色复位至中央广场）")
		return
	}
	a.HP = 0
	a.Alive = false
	if a.Player != nil {
		a.Player.Eliminated = true
		a.Player.Escaped = true
		a.Player.DeathCause = fmt.Sprintf("启动「%s」独自逃离虚拟幻境", itemName)
		a.Player.FinalMapID = a.MapID
		if z := w.zones[a.MapID]; z != nil {
			a.Player.FinalMapName = z.Meta.Name
		}
		a.Player.FinalWeatherName = WeatherName(w.Match.WeatherID)
	}
	w.recountPlayersLocked()
	w.evaluateMatchLifecycleLocked()
}

func (w *SimWorld) useSelfDestructCoolLocked(a *Actor, hotbarSlot int, it *config.ItemSpec) {
	if a == nil || it == nil {
		return
	}
	itemName := it.Name
	consumeOneItemStack(w, a, hotbarSlot, it)
	w.broadcastChatEventLocked("chat_story", a.Name, a.TeamID, "「我·太·酷·啦~」")

	dice := w.rng.Intn(6) + 1
	kinds := map[int]string{1: "HH", 2: "HS", 3: "PH", 4: "PS", 5: "HM", 6: "TO"}
	dropKind := kinds[dice]
	eff := maxInt(1, int(math.Round(float64(a.MaxHP)/20.0)))
	cnt := int(math.Round(float64(a.Exp) / 20.0))
	if cnt < 1 {
		cnt = 1
	}
	if cnt > 30 {
		cnt = 30
	}

	maps := w.pickSummonMapsLocked(cnt)
	dropName := a.Name + "的存在意义"
	for i := 0; i < cnt; i++ {
		mid := a.MapID
		if len(maps) > 0 {
			mid = maps[i%len(maps)]
		}
		tz := w.zones[mid]
		if tz == nil {
			continue
		}
		sx, sy := w.FindOpenActorSpawn(tz)
		if dropKind == "TO" {
			if tz.Traps == nil {
				tz.Traps = make(map[uint64]*Trap)
			}
			tid := w.allocID()
			tz.Traps[tid] = &Trap{
				ID:        tid,
				OwnerID:   a.ID,
				OwnerName: a.Name,
				Name:      dropName,
				Kind:      "TO",
				Effect:    eff,
				X:         sx,
				Y:         sy,
				RadiusM:   TrapTriggerRadiusM,
			}
		} else {
			spec := w.gd.NewItemBySpec(config.ItemSpec{Name: dropName, Kind: dropKind, Effect: eff, Stack: 1})
			_ = spec.Compile()
			w.addGroundItemLocked(tz, &GroundItem{
				ID:   w.allocID(),
				Item: spec,
				X:    sx,
				Y:    sy,
				Tier: "ground",
			})
		}
	}

	w.pushLog(a.ID, "combat", fmt.Sprintf("你高喊一声「我·太·酷·啦~」并锤碎了按钮，在高空化作了 %d 份「%s」(%s 效%d) 散落在全图！", cnt, dropName, dropKind, eff))
	w.broadcastChatEventLocked("chat_system", "", "", "【幻境自检】检测到未经授权的地图物品！")
	w.killSelfBySpecialItemLocked(a, itemName, fmt.Sprintf("【奇观播报】「%s」引爆「%s」，在天空中炸成了 %d 份奇异烟花礼物！", a.Name, itemName, cnt), false)
}
