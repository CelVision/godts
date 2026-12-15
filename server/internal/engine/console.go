package engine

import (
	"fmt"
	"sort"
	"strings"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

func (w *SimWorld) useModemLocked(a *Actor, hotbarSlot int, it *config.ItemSpec) {
	if a == nil || it == nil {
		return
	}
	if w.Match.ConsoleAPIMax <= 0 {
		w.pushLog(a.ID, "system", fmt.Sprintf("这件长得很像猫的「%s」该怎么用呢？（控制台权限尚未解锁）", it.Name))
		return
	}
	name := it.Name
	consumeOneItemStack(w, a, hotbarSlot, it)
	if w.Match.ConsoleAPI < w.Match.ConsoleAPIMax {
		w.Match.ConsoleAPI++
		msg := fmt.Sprintf("你将「%s」放在了地上……目送它慢悠悠地爬走了。好像有什么东西恢复了！（可用信道 %d/%d）", name, w.Match.ConsoleAPI, w.Match.ConsoleAPIMax)
		w.pushLog(a.ID, "loot", msg)
		if a.Player != nil {
			a.Player.ConsoleLastResult = msg
		}
	} else {
		msg := fmt.Sprintf("你将「%s」放在了地上……目送它慢悠悠地爬走了。但是什么也没有发生！（可用信道已满 %d/%d）", name, w.Match.ConsoleAPI, w.Match.ConsoleAPIMax)
		w.pushLog(a.ID, "loot", msg)
		if a.Player != nil {
			a.Player.ConsoleLastResult = msg
		}
	}
}

func (w *SimWorld) ConsoleChangeWeather(actorID uint64, weatherID int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[actorID]
	if !ok || !a.Alive || a.IsBot || a.Player == nil || w.Match.IsEnded() {
		return
	}
	if !a.Player.ConsoleUnlocked {
		w.pushLog(actorID, "system", "控制模块未解锁，输入了无效的指令。")
		return
	}
	if w.Match.ConsoleAPI <= 0 {
		msg := "※ 警告：可用信道不足，无法执行天气控制指令。"
		a.Player.ConsoleLastResult = msg
		w.pushLog(actorID, "system", msg)
		return
	}
	if weatherID < 0 || weatherID > 17 {
		msg := "※ 警告：输入了非法的天气参数，请检查指令。"
		a.Player.ConsoleLastResult = msg
		w.pushLog(actorID, "system", msg)
		return
	}
	if w.Match.WeatherID == 18 {
		msg := "你像往常一样提交指令后，终端那头却陷入了诡异的沉默中……这是怎么回事……死机了？"
		a.Player.ConsoleLastResult = msg
		w.pushLog(actorID, "system", msg)
		return
	}
	w.Match.WeatherID = weatherID
	w.Match.ConsoleAPI--
	a.Player.ChangedWeather = true
	wName := WeatherName(weatherID)
	msg := fmt.Sprintf("※ 反馈：已将战场天气转变为【%s】。（维持该效果占用了 1 条信道，剩余 %d/%d）", wName, w.Match.ConsoleAPI, w.Match.ConsoleAPIMax)
	a.Player.ConsoleLastResult = msg
	w.pushLog(actorID, "system", msg)
	w.broadcastTypedNewsLocked("csl_wthchange", "item", fmt.Sprintf("【控制模块 · 气象覆写】「%s」通过子面板终端将战场天气改写为【%s】！", a.Name, wName), "")
}

func (w *SimWorld) ConsoleSearch(actorID uint64, kind int, query string, npcType int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[actorID]
	if !ok || !a.Alive || a.IsBot || a.Player == nil || w.Match.IsEnded() {
		return
	}
	if !a.Player.ConsoleUnlocked {
		w.pushLog(actorID, "system", "控制模块未解锁，输入了无效的指令。")
		return
	}
	if w.Match.ConsoleAPI <= 0 {
		msg := "※ 警告：可用信道不足，无法执行数据检索指令。"
		a.Player.ConsoleLastResult = msg
		w.pushLog(actorID, "system", msg)
		return
	}
	q := strings.TrimSpace(query)
	if q == "" || kind < 0 || kind > 2 {
		msg := "※ 警告：检索名称或类别参数无效（需填写完整名称）。"
		a.Player.ConsoleLastResult = msg
		w.pushLog(actorID, "system", msg)
		return
	}

	switch kind {
	case 2: // 角色 / NPC
		type hitActor struct {
			name    string
			npcType int
			isBot   bool
			mapID   int
			hp      int
			maxHP   int
		}
		var hits []hitActor
		for _, act := range w.actors {
			if act == nil || !act.Alive || act.Name != q {
				continue
			}
			if npcType >= 0 {
				if npcType == 0 && act.IsBot {
					continue
				}
				if npcType > 0 && (!act.IsBot || act.NpcType != npcType) {
					continue
				}
			}
			hits = append(hits, hitActor{
				name:    act.Name,
				npcType: act.NpcType,
				isBot:   act.IsBot,
				mapID:   act.MapID,
				hp:      act.HP,
				maxHP:   act.MaxHP,
			})
		}
		if len(hits) == 0 {
			msg := fmt.Sprintf("※ 反馈：检索对象【%s】不存在于系统中，或是已经阵亡。（未消耗信道）", q)
			a.Player.ConsoleLastResult = msg
			w.pushLog(actorID, "system", msg)
			return
		}
		w.Match.ConsoleAPI--
		if len(hits) == 1 {
			h := hits[0]
			locName := fmt.Sprintf("Map#%d", h.mapID)
			if tz := w.zones[h.mapID]; tz != nil {
				locName = tz.Meta.Name
			}
			typeLabel := "参战者"
			if h.isBot {
				typeLabel = NpcTypeName(h.npcType)
			}
			msg := fmt.Sprintf("※ 反馈：检索到目标【%s %s】，位于【%s】，状态：【%s】。（消耗 1 条信道，剩余 %d/%d）",
				typeLabel, h.name, locName, FormatHPState(h.hp, h.maxHP), w.Match.ConsoleAPI, w.Match.ConsoleAPIMax)
			a.Player.ConsoleLastResult = msg
			w.pushLog(actorID, "system", msg)
			return
		}
		byMap := make(map[int]int)
		for _, h := range hits {
			byMap[h.mapID]++
		}
		var parts []string
		for _, mid := range w.zoneOrder {
			if c := byMap[mid]; c > 0 {
				locName := fmt.Sprintf("Map#%d", mid)
				if tz := w.zones[mid]; tz != nil {
					locName = tz.Meta.Name
				}
				parts = append(parts, fmt.Sprintf("【%s】×%d", locName, c))
			}
		}
		msg := fmt.Sprintf("※ 反馈：共检索到 %d 位【%s】：%s。（消耗 1 条信道，剩余 %d/%d）",
			len(hits), q, strings.Join(parts, "、"), w.Match.ConsoleAPI, w.Match.ConsoleAPIMax)
		a.Player.ConsoleLastResult = msg
		w.pushLog(actorID, "system", msg)

	case 0: // 物品
		byMap := make(map[int]int)
		total := 0
		for _, mid := range w.zoneOrder {
			z := w.zones[mid]
			if z == nil {
				continue
			}
			for _, gi := range z.Items {
				if gi != nil && (gi.Item.Name == q || gi.Item.EffectiveOriginName() == q) {
					byMap[mid]++
					total++
				}
			}
			for _, ch := range z.Chests {
				if ch == nil || ch.Opened {
					continue
				}
				for _, ci := range ch.Items {
					if ci.Name == q || ci.EffectiveOriginName() == q {
						byMap[mid]++
						total++
					}
				}
			}
		}
		if total == 0 {
			msg := fmt.Sprintf("※ 反馈：检索对象【%s】不存在于战场物品中。（未消耗信道）", q)
			a.Player.ConsoleLastResult = msg
			w.pushLog(actorID, "system", msg)
			return
		}
		w.Match.ConsoleAPI--
		var parts []string
		for _, mid := range w.zoneOrder {
			if c := byMap[mid]; c > 0 {
				locName := fmt.Sprintf("Map#%d", mid)
				if tz := w.zones[mid]; tz != nil {
					locName = tz.Meta.Name
				}
				parts = append(parts, fmt.Sprintf("【%s】×%d", locName, c))
			}
		}
		msg := fmt.Sprintf("※ 反馈：共检索到 %d 份【%s】：%s。（消耗 1 条信道，剩余 %d/%d）",
			total, q, strings.Join(parts, "、"), w.Match.ConsoleAPI, w.Match.ConsoleAPIMax)
		a.Player.ConsoleLastResult = msg
		w.pushLog(actorID, "system", msg)

	case 1: // 陷阱
		byMap := make(map[int]int)
		total := 0
		for _, mid := range w.zoneOrder {
			z := w.zones[mid]
			if z == nil {
				continue
			}
			for _, tr := range z.Traps {
				if tr != nil && tr.Name == q {
					byMap[mid]++
					total++
				}
			}
		}
		if total == 0 {
			msg := fmt.Sprintf("※ 反馈：检索陷阱【%s】当前无人埋设或不存在。（未消耗信道）", q)
			a.Player.ConsoleLastResult = msg
			w.pushLog(actorID, "system", msg)
			return
		}
		w.Match.ConsoleAPI--
		var parts []string
		for _, mid := range w.zoneOrder {
			if c := byMap[mid]; c > 0 {
				locName := fmt.Sprintf("Map#%d", mid)
				if tz := w.zones[mid]; tz != nil {
					locName = tz.Meta.Name
				}
				parts = append(parts, fmt.Sprintf("【%s】×%d", locName, c))
			}
		}
		msg := fmt.Sprintf("※ 反馈：共检索到 %d 处陷阱【%s】：%s。（消耗 1 条信道，剩余 %d/%d）",
			total, q, strings.Join(parts, "、"), w.Match.ConsoleAPI, w.Match.ConsoleAPIMax)
		a.Player.ConsoleLastResult = msg
		w.pushLog(actorID, "system", msg)
	}
}

func (w *SimWorld) ConsoleRadar(actorID uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[actorID]
	if !ok || !a.Alive || a.IsBot || a.Player == nil || w.Match.IsEnded() {
		return
	}
	if !a.Player.ConsoleUnlocked {
		w.pushLog(actorID, "system", "控制模块未解锁，输入了无效的指令。")
		return
	}

	var markers []protocol.RadarMarkerView
	mapPlayerCounts := make(map[int]int)
	mapNpcCounts := make(map[int]int)
	hacked := w.Match.Hacked || w.Match.HackLeftSec > 0
	for _, other := range w.actors {
		if other == nil || !other.Alive || other.ID == a.ID {
			continue
		}
		mz := w.zones[other.MapID]
		if mz == nil || (mz.Meta.Restricted && !hacked && other.MapID != a.MapID) {
			continue
		}
		kind := "npc"
		isBoss := false
		if !other.IsBot {
			kind = "player"
			mapPlayerCounts[other.MapID]++
		} else {
			if other.Tier == "boss" || other.Tier == "artisan" {
				kind = "boss"
				isBoss = true
			}
			mapNpcCounts[other.MapID]++
		}
		markers = append(markers, protocol.RadarMarkerView{
			ID:      other.ID,
			Name:    other.Name,
			Kind:    kind,
			X:       other.X,
			Y:       other.Y,
			MapID:   other.MapID,
			MapName: mz.Meta.Name,
			IsBoss:  isBoss,
		})
	}
	a.Player.RadarLeftSec = 5.0
	a.Player.RadarMarkers = markers
	a.Player.PendingRadarReport = w.buildRadarReportLocked(a, "控制模块 · 广域生命探测", true, w.Match.ConsoleAPI)

	var parts []string
	for _, mid := range w.zoneOrder {
		pc, nc := mapPlayerCounts[mid], mapNpcCounts[mid]
		if pc == 0 && nc == 0 {
			continue
		}
		locName := fmt.Sprintf("Map#%d", mid)
		if mz := w.zones[mid]; mz != nil {
			locName = mz.Meta.Name
		}
		parts = append(parts, fmt.Sprintf("%s(玩%d/N%d)", locName, pc, nc))
	}
	sort.Strings(parts)
	msg := "※ 反馈：生命探测已刷新小地图标记（0 信道），当前活跃目标：" + strings.Join(parts, " · ")
	if len(parts) == 0 {
		msg = "※ 反馈：生命探测已刷新（0 信道），当前未探测到其他存活目标。"
	}
	a.Player.ConsoleLastResult = msg
	w.pushLog(actorID, "system", msg)
}

func (w *SimWorld) ConsoleAreaControl(actorID uint64, action string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[actorID]
	if !ok || !a.Alive || a.IsBot || a.Player == nil || w.Match.IsEnded() {
		return
	}
	if !a.Player.ConsoleUnlocked {
		w.pushLog(actorID, "system", "控制模块未解锁，输入了无效的指令。")
		return
	}

	switch action {
	case "hack":
		if w.Match.Hacked {
			msg := "※ 警告：当前全部禁区已被解除，无需重复执行。"
			a.Player.ConsoleLastResult = msg
			w.pushLog(actorID, "system", msg)
			return
		}
		w.Match.Hacked = true
		msg := "※ 反馈：控制模块权限已直接覆盖禁区锁——全图全部禁区现已解除（0 信道）！"
		a.Player.ConsoleLastResult = msg
		w.pushLog(actorID, "system", msg)
		w.broadcastTypedNewsLocked("csl_hack", "area", fmt.Sprintf("【控制模块 · 禁区解封】「%s」通过子面板指令解除了全部禁区封锁！", a.Name), "")
		w.storyPutChatLocked("hack")

	case "addarea":
		if w.Match.ConsoleAPI <= 0 {
			msg := "※ 警告：可用信道不足，无法执行禁区加速指令。"
			a.Player.ConsoleLastResult = msg
			w.pushLog(actorID, "system", msg)
			return
		}
		if w.Match.RestrictSec <= 5.0 {
			msg := "※ 警告：新一轮禁区将在 5 秒内自动到来，当前无需执行加速指令。"
			a.Player.ConsoleLastResult = msg
			w.pushLog(actorID, "system", msg)
			return
		}
		w.Match.RestrictSec = 5.0
		w.Match.ConsoleAPI--
		msg := fmt.Sprintf("※ 反馈：已将下回禁区到来时间缩短至 5 秒后！（消耗 1 条信道，剩余 %d/%d）", w.Match.ConsoleAPI, w.Match.ConsoleAPIMax)
		a.Player.ConsoleLastResult = msg
		w.pushLog(actorID, "system", msg)
		w.broadcastTypedNewsLocked("csl_addarea", "area", fmt.Sprintf("【控制模块 · 禁区加速】「%s」篡改了系统时序，下回禁区将在 5 秒后强制推进！", a.Name), "")

	default:
		msg := "※ 警告：提交了无效的禁区控制指令。"
		a.Player.ConsoleLastResult = msg
		w.pushLog(actorID, "system", msg)
	}
}

func (w *SimWorld) ConsoleDangerButton(actorID uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[actorID]
	if !ok || !a.Alive || a.IsBot || a.Player == nil || w.Match.IsEnded() {
		return
	}
	if !a.Player.ConsoleUnlocked || a.Player.ConsoleNoButton {
		w.pushLog(actorID, "system", "控制模块未解锁或危险按钮已被拆下。")
		return
	}

	dice := w.rng.Intn(100)
	switch {
	case dice < 75:
		msg := "这么大个按钮摆在这！你果断按了下去……但是好像什么也没有发生？"
		a.Player.ConsoleLastResult = msg
		w.pushLog(actorID, "system", msg)

	case dice < 95:
		a.Player.ConsoleNoButton = true
		msg := "因为你按得太过用力，【奇怪的按钮】直接从界面上掉了下来！等等……这不对吧！？"
		a.Player.ConsoleLastResult = msg
		w.pushLog(actorID, "loot", msg)
		btn := w.gd.NewItemBySpec(config.ItemSpec{Name: "奇怪的按钮", Kind: "Z", Effect: 1, Stack: 1})
		w.giveItemOrDropLocked(a, btn, "从控制面板拆下")

	default:
		w.pushLog(actorID, "combat", "呜哇！控制面板上的「危险勿触」按钮突然过载爆炸了！")
		w.killSelfBySpecialItemLocked(a, "危险勿触按钮", fmt.Sprintf("【奇观播报】「%s」手贱按爆了控制台的【DON'T PUSH】按钮，当场被炸成了碎片！", a.Name), true)
	}
}
