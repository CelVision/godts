package engine

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"dts2d/internal/config"
)

type ParticipantResult struct {
	UserID      int64  `json:"userId"`
	Name        string `json:"name"`
	ClubID      int    `json:"clubId"`
	Kills       int    `json:"kills"`
	DamageDealt int    `json:"damageDealt"`
	SurvivalSec int    `json:"survivalSec"`
	Alive       bool   `json:"alive"`
	Money       int    `json:"money"`
}

func (w *SimWorld) ExportParticipants() []ParticipantResult {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := make([]ParticipantResult, 0, len(w.actors))
	for _, a := range w.actors {
		if a.IsBot {
			continue
		}
		res := ParticipantResult{
			Name:   a.Name,
			ClubID: a.ClubID,
			Kills:  a.Kills,
			Alive:  a.Alive,
			Money:  a.Money,
		}
		if a.Player != nil {
			res.UserID = a.Player.UserID
			res.DamageDealt = a.Player.DamageDealt
			res.SurvivalSec = int(a.Player.SurvivalSec)
		}
		out = append(out, res)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Alive != out[j].Alive {
			return out[i].Alive
		}
		if out[i].Kills != out[j].Kills {
			return out[i].Kills > out[j].Kills
		}
		return out[i].DamageDealt > out[j].DamageDealt
	})
	return out
}

func (w *SimWorld) BroadcastAdminNotice(text string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.broadcastGlobalLog("broadcast", "【全服管理员公告】"+text)
	w.broadcastChatEventLocked("chat_notice", "", "", text)
}

func (w *SimWorld) AdminAdvanceRestriction() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.advanceRestrictionStageLocked(true)
}

func (w *SimWorld) AdminSetGameData(gd *config.GameData) {
	if gd == nil {
		return
	}
	w.mu.Lock()
	w.gd = gd
	w.mu.Unlock()
}

func (w *SimWorld) AdminResetMatch() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.resetMatchLocked(0, false)
	w.broadcastGlobalLog("broadcast", fmt.Sprintf("【管理员重置】本房间已重置回 0禁 初始状态（初始 %d 禁，天气：%s）。", w.Match.Rules.InitialRestricted, WeatherName(w.Match.WeatherID)))
	w.broadcastChatEventLocked("chat_system", "", "", fmt.Sprintf("游戏重新开始（已重置回 0禁 初始状态，天气：%s）。", WeatherName(w.Match.WeatherID)))
}

// AdminResetMatchFresh clears all prior human participants and starts a completely fresh round.
func (w *SimWorld) AdminResetMatchFresh() {
	w.mu.Lock()
	defer w.mu.Unlock()
	for id, a := range w.actors {
		if a == nil || !a.IsBot {
			delete(w.actors, id)
		}
	}
	w.zoneIndexDirty = true
	w.resetMatchLocked(0, false)
}

// AdminActorSummary exposes active human player actors in a room for admin catalog/item tooling.
type AdminActorSummary struct {
	ActorID         uint64 `json:"actorId"`
	UserID          int64  `json:"userId"`
	Name            string `json:"name"`
	Alive           bool   `json:"alive"`
	MapID           int    `json:"mapId"`
	MapName         string `json:"mapName"`
	ClubID          int    `json:"clubId"`
	WeaponName      string `json:"weaponName"`
	WeaponTID       string `json:"weaponTemplateId,omitempty"`
	Disconnected    bool   `json:"disconnected,omitempty"`
	AwayInLobby     bool   `json:"awayInLobby,omitempty"`
	IdleSec         int    `json:"idleSec,omitempty"`
	AfkRemainingSec int    `json:"afkRemainingSec,omitempty"`
}

// ListPlayerActors returns a snapshot of non-bot actors currently registered in this room.
func (w *SimWorld) ListPlayerActors() []AdminActorSummary {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := make([]AdminActorSummary, 0, len(w.actors))
	for _, a := range w.actors {
		if a == nil || a.IsBot {
			continue
		}
		var uid int64
		var disconnected, awayInLobby bool
		var idleSec, afkRemainingSec int
		if a.Player != nil {
			uid = a.Player.UserID
			disconnected = a.Player.Disconnected
			awayInLobby = a.Player.AwayInLobby
			if a.Alive && !a.Player.Eliminated {
				idle := math.Max(0, w.SimTimeSec-a.Player.LastInputSimSec)
				idleSec = int(idle)
				if w.Mode != "demo" {
					rem := math.Max(0, InactivityAfkKillSec-idle)
					afkRemainingSec = int(math.Ceil(rem))
				}
			}
		}
		mName := ""
		if z := w.zones[a.MapID]; z != nil {
			mName = z.Meta.Name
		}
		wepName, wepTID := "", ""
		if a.Equipment != nil && a.Equipment["weapon"] != nil {
			wepName = a.Equipment["weapon"].Name
			wepTID = a.Equipment["weapon"].TemplateID
		}
		out = append(out, AdminActorSummary{
			ActorID:         a.ID,
			UserID:          uid,
			Name:            a.Name,
			Alive:           a.Alive,
			MapID:           a.MapID,
			MapName:         mName,
			ClubID:          a.ClubID,
			WeaponName:      wepName,
			WeaponTID:       wepTID,
			Disconnected:    disconnected,
			AwayInLobby:     awayInLobby,
			IdleSec:         idleSec,
			AfkRemainingSec: afkRemainingSec,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ActorID < out[j].ActorID })
	return out
}

// AdminGrantItem instantiates an isolated catalog item (with optional overrides) into an actor's bag or ground.
func (w *SimWorld) AdminGrantItem(targetActorID uint64, templateID string, effectOverride, stackOverride *int, flagsOverride []string) (config.ItemSpec, string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.gd == nil {
		return config.ItemSpec{}, "", fmt.Errorf("game data unavailable")
	}
	tid := strings.TrimSpace(templateID)
	inst, ok := w.gd.NewItem(tid)
	if !ok {
		return config.ItemSpec{}, "", fmt.Errorf("未找到图鉴模板 ID: %q", tid)
	}
	if effectOverride != nil {
		inst.Effect = *effectOverride
	}
	if stackOverride != nil {
		inst.Stack = *stackOverride
	}
	if flagsOverride != nil {
		inst.Flags = append([]string(nil), flagsOverride...)
	}
	_ = inst.Compile()

	var target *Actor
	if targetActorID > 0 {
		cand := w.actors[targetActorID]
		if cand == nil || cand.IsBot {
			return config.ItemSpec{}, "", fmt.Errorf("目标玩家角色 %d 不存在", targetActorID)
		}
		target = cand
	} else {
		var bestID uint64
		for id, a := range w.actors {
			if a != nil && !a.IsBot && a.Alive && (target == nil || id < bestID) {
				target = a
				bestID = id
			}
		}
		if target == nil {
			return config.ItemSpec{}, "", fmt.Errorf("当前房间内暂无在线存活玩家可接收道具")
		}
	}

	if slot := w.addBagItemLocked(target, inst); slot > 0 {
		w.pushLog(target.ID, "system", fmt.Sprintf("【管理员直发】获得图鉴原型「%s」[%s]（%s 效%d/耐%d），放入 %d 号位。",
			inst.Name, inst.TemplateID, inst.Kind, inst.Effect, inst.Stack, slot))
		return inst, fmt.Sprintf("bag:%d", slot), nil
	}
	if z := w.zones[target.MapID]; z != nil {
		gid := w.allocID()
		w.addGroundItemLocked(z, &GroundItem{ID: gid, Item: inst, X: target.X, Y: target.Y, Tier: "ground"})
		w.pushLog(target.ID, "system", fmt.Sprintf("【管理员直发】因包裹已满，「%s」[%s] 已掉落在脚边。", inst.Name, inst.TemplateID))
		return inst, "ground", nil
	}
	return config.ItemSpec{}, "", fmt.Errorf("目标所在区域无效")
}

// AdminInspectSlot emits an in-game diagnostic dump of an equipment/bag item's runtime provenance.
func (w *SimWorld) AdminInspectSlot(actorID uint64, slot int) string {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[actorID]
	if !ok {
		return ""
	}
	var item *config.ItemSpec
	slotDesc := ""
	switch {
	case slot == 1:
		slotDesc = "equip:weapon"
		if a.Equipment != nil {
			item = a.Equipment["weapon"]
		}
	case slot >= -6 && slot <= -2:
		slotName := equipTargetSlotNames[slot]
		slotDesc = "equip:" + slotName
		if a.Equipment != nil {
			item = a.Equipment[slotName]
		}
	default:
		if ptr, has := w.bagSlotPtrLocked(a, slot); has {
			item = ptr
			slotDesc = fmt.Sprintf("bag:%d", slot)
		}
	}
	if item == nil || item.Name == "" {
		msg := fmt.Sprintf("【实例检视 %s】空槽位", slotDesc)
		w.pushLog(actorID, "system", msg)
		return msg
	}
	_ = item.Compile()
	msg := fmt.Sprintf("【实例检视 %s】TemplateID=%s | Origin=%s | CurName=%s | Kind=%s | Eff=%d | Stack=%d | Flags=%v | Enh=%d | Behavior=%s | Meta=%q",
		slotDesc, item.TemplateID, item.OriginName, item.Name, item.Kind, item.Effect, item.Stack, item.Flags, item.EnhanceLv, item.BehaviorID, item.Meta)
	w.pushLog(actorID, "system", msg)
	return msg
}

func (w *SimWorld) RespawnBots(requesterID uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.resetMatchLocked(requesterID, true)
}

func (w *SimWorld) resetMatchLocked(requesterID uint64, logReset bool) {
	w.endedFast.Store(false)
	w.zoneIndexDirty = true
	for id, a := range w.actors {
		if a.IsBot {
			delete(w.actors, id)
			continue
		}
		a.Alive = true
		a.HP = a.MaxHP
		a.SP = a.MaxSP
		a.TeamID = ""
		a.MapID = 0
		a.X, a.Y = MapCenter, MapCenter
		a.Injuries = ""
		a.Ailments = ""
		a.StunLeft = 0
		a.SlowLeft = 0
		a.TeleportActive = false
		a.TeleportLeft = 0
		a.Channel = ChannelState{}
		if a.Player != nil {
			a.Player.Eliminated = false
			a.Player.Escaped = false
			a.Player.DamageDealt = 0
			a.Player.DamageTaken = 0
			a.Player.SurvivalSec = 0
			a.Player.BgmCombatTag = ""
			a.Player.BgmCombatLeft = 0
			a.Player.BgmEventBook = nil
			a.Player.BgmEventReason = ""
			a.Player.BgmEventLeft = 0
			a.Player.JoinSimSec = w.SimTimeSec
			a.Player.LastInputSimSec = w.SimTimeSec
			a.Player.HasLastInputAim = false
			a.Player.Disconnected = false
			a.Player.AwayInLobby = false
			a.Player.DisconnectLeftSec = 0
			a.Player.UsedCraft = false
			a.Player.UsedTeam = false
			a.Player.UsedMobilePC = false
			a.Player.ChangedWeather = false
			a.Player.HasPlayerKill = false
			a.Player.KilledMinionOrSeed = false
			a.Player.UsedPoemOfRuin = false
			a.Player.PlayerKills = 0
			a.Player.ConsoleUnlocked = false
			a.Player.ConsoleNoButton = false
			a.Player.ConsoleLastResult = ""
			a.Player.PendingEventStory = nil
			a.Player.CustomVars = make(map[string]any)
		}
	}
	for _, z := range w.zones {
		z.Corpses = make(map[uint64]*Corpse)
		z.Items = make(map[uint64]*GroundItem)
		z.Traps = make(map[uint64]*Trap)
		z.ItemGrid.Clear()
		z.Mines = make(map[uint64]*Mine)
		z.Projectiles = make(map[uint64]*Projectile)
		if z.Meta.TemplateID == "m32_scp_facility" {
			// A breach only lasts until the end of the current match.
			SetDoorGroupOpenLocked(z, "m32_containment", false)
			for _, dev := range z.Devices {
				if dev.GroupTag == "m32_containment" && dev.DeviceKind == "landmark_button" {
					dev.State = "idle"
				}
			}
		}
		w.stockZoneChestsLocked(z)
	}
	w.Match.Teams = make(map[string]string)
	w.Match.Vars = make(map[string]any)
	w.initMatchScheduleLocked()
	w.resetNewsLocked()
	w.seedMapPoolsLocked(0)
	if w.Mode == "quick" || w.Mode == "standard" {
		for _, a := range w.actors {
			if a.IsBot {
				continue
			}
			destMid := w.pickDefaultOpenSpawnMapLocked(0)
			a.MapID = destMid
			if dz := w.zones[destMid]; dz != nil {
				a.X, a.Y = w.FindOpenActorSpawn(dz)
			}
		}
	}
	w.recountPlayersLocked()
	w.spawnInitialWave()
	if logReset && requesterID != 0 {
		w.pushLog(requesterID, "system", fmt.Sprintf("已重置对局至 0禁 初始状态（初始 2 禁，天气：%s，全部宝箱与小兵已刷新）。", WeatherName(w.Match.WeatherID)))
	}
}

// Step advances authoritative simulation across all 11 map zones by 1/30s.
