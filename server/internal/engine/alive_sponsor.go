package engine

import (
	"fmt"

	"dts2d/internal/config"
)

// AliveTargetBrief carries non-sensitive survival identity for off-field gamble/sponsor validation.
// Never includes live map, coordinates, HP/SP, equipment, or inventory.
type AliveTargetBrief struct {
	ActorID uint64
	UserID  int64
	Name    string
	Alive   bool
}

// GetAliveTargetBrief returns sanitized survival metadata for a human actor.
func (w *SimWorld) GetAliveTargetBrief(actorID uint64) (AliveTargetBrief, bool) {
	if w == nil || actorID == 0 {
		return AliveTargetBrief{}, false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	a := w.actors[actorID]
	if a == nil || a.IsBot || !a.Alive {
		return AliveTargetBrief{}, false
	}
	var uid int64
	if a.Player != nil {
		uid = a.Player.UserID
	}
	return AliveTargetBrief{
		ActorID: a.ID,
		UserID:  uid,
		Name:    a.Name,
		Alive:   a.Alive,
	}, true
}

// HasAliveHumanUser reports whether the given user currently has an alive human actor in this match.
func (w *SimWorld) HasAliveHumanUser(userID int64) bool {
	if w == nil || userID <= 0 {
		return false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, a := range w.humanActors {
		if a != nil && a.Alive && a.Player != nil && a.Player.UserID == userID {
			return true
		}
	}
	return false
}

// SpawnSponsoredCourier dispatches a T99 迷之搬运工 carrying a purchased shop item to an alive human player.
// Reuses shop stock rules, T99 orbit/smoke-drop behavior, and broadcasts without leaking target map/coordinates.
func (w *SimWorld) SpawnSponsoredCourier(targetActorID uint64, sponsorName string, shopIdx int) (itemName string, shopPrice int, errMsg string) {
	if w == nil {
		return "", 0, "战场实例不可用。"
	}
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.Match.IsEnded() {
		return "", 0, "本局游戏已结束，无法空投补给。"
	}
	if !w.Match.EntryOpen() {
		return "", 0, "当前已停止入场，外卖空投通道已关闭。"
	}
	target := w.actors[targetActorID]
	if target == nil || target.IsBot || !target.Alive {
		return "", 0, "目标参战者已阵亡或不在场。"
	}
	tz := w.zones[target.MapID]
	if tz == nil || tz.Meta.Restricted {
		return "", 0, "目标所在区域已封闭，无法派遣搬运工。"
	}
	for _, npc := range w.actors {
		if npc == nil || !npc.IsBot || !npc.Alive || npc.NpcType != 99 || npc.NPC == nil || npc.NPC.CustomVars == nil {
			continue
		}
		if tid, ok := npc.NPC.CustomVars["courierTargetID"].(uint64); ok && tid == targetActorID {
			return "", 0, "该参战者已有正在派送中的搬运工，请等待送达或消失后再点单。"
		}
	}
	if w.gd == nil || shopIdx < 0 || shopIdx >= len(w.gd.Shops.Items) {
		return "", 0, "指定的商店商品不存在。"
	}
	entry := w.gd.Shops.Items[shopIdx]
	if entry.Price <= 0 {
		return "", 0, "该商品暂不支持切糕外卖空投。"
	}
	if availErr := JudgeShopAvailability(entry.Area, w.Match.RestrictStage, w.Mode, w.shopStockLeftLocked(shopIdx), 1); availErr != "" {
		return "", 0, availErr
	}

	courierDef := w.findNpcDef(99, "迷之搬运工")
	if courierDef == nil {
		defs := w.npcDefsByType(99)
		if len(defs) > 0 {
			courierDef = defs[0]
		}
	}
	if courierDef == nil {
		return "", 0, "搬运工模板缺失，请联系管理员。"
	}

	w.consumeShopStockLocked(shopIdx, 1)

	carried := entry.Item.Clone()
	if carried.Stack <= 0 {
		carried.Stack = 1
	}
	_ = carried.Compile()

	sx, sy := w.FindOpenActorSpawn(tz)
	courier := w.spawnNpcFromDef(target.MapID, courierDef, sx, sy)
	if courier == nil {
		// Restore consumed stock on unexpected spawn failure.
		if cur, ok := w.Match.ShopStock[shopIdx]; ok && cur >= 0 {
			w.Match.ShopStock[shopIdx] = cur + 1
			w.Match.ShopStockVer++
		}
		return "", 0, "搬运工派遣失败，请稍后重试。"
	}
	courier.Equipment = make(map[string]*config.ItemSpec)
	courier.Inventory = []config.ItemSpec{carried}
	if courier.NPC == nil {
		courier.NPC = &NPCRuntime{}
	}
	if courier.NPC.CustomVars == nil {
		courier.NPC.CustomVars = make(map[string]any)
	}
	courier.NPC.CustomVars["courierTargetID"] = targetActorID
	courier.NPC.CustomVars["sponsorName"] = sponsorName

	if sponsorName == "" {
		sponsorName = "神秘观众"
	}
	msg := fmt.Sprintf("【切糕点外卖】场外观众「%s」为参战者「%s」空投了一份「%s」，迷之搬运工已携带包裹前往派送！", sponsorName, target.Name, carried.Name)
	w.broadcastGlobalLog("broadcast", msg)
	w.broadcastChatEventLocked("chat_system", "", "", msg)
	return carried.Name, entry.Price, ""
}
