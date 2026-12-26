package engine

import (
	"fmt"
	"math"
	"strings"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

func (w *SimWorld) AddPlayer(name, avatar string, clubID int) uint64 {
	return w.AddPlayerWithUser(0, name, avatar, clubID)
}

func (w *SimWorld) AddPlayerWithUser(userID int64, name, avatar string, clubID int) uint64 {
	return w.AddPlayerWithEntrySpec(userID, name, avatar, clubID, nil, 0)
}

// AddPlayerWithEntrySpec inserts a human player into the match:
//   - In quick mode: applies rolled valid.php starter equipment & stats (or rolls fresh if ticket is nil)
//     and places the player onto an open non-restricted map (never restricted无月之影 Map 0).
//   - In demo mode: keeps sandbox starter loadout at (30,30) Map 0 for deterministic developer testing.
func (w *SimWorld) AddPlayerWithEntrySpec(userID int64, name, avatar string, clubID int, ticket *EntryRollTicket, preferSpawnMapID int) uint64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	if clubID != 0 {
		if _, ok := w.gd.ClubsByID[clubID]; !ok {
			clubID = 0
		}
	}
	id := w.allocID()
	club := w.gd.ClubsByID[clubID]
	defWepKey := "WK"
	if club != nil && club.PrimaryWeaponKey != "" {
		defWepKey = club.PrimaryWeaponKey
	}
	prof := w.gd.Weapons.Profiles[defWepKey]

	gender := "f"
	if strings.HasPrefix(avatar, "m_") {
		gender = "m"
	}

	spawnMapID := 0
	spawnX, spawnY := MapCenter, MapCenter
	baseAtt, baseDef := 48, 22
	maxHP, maxSP := 400, 400
	initMoney, initSkillPts, initExp := 1200, 5, 0
	defWepStack := -1
	if defWepKey == "WG" {
		defWepStack = w.magSizeForWeapon("WG")
	} else if defWepKey == "WJ" {
		defWepStack = w.magSizeForWeapon("WJ")
	}
	demoWep := w.gd.NewItemBySpec(config.ItemSpec{Name: prof.Name, Kind: defWepKey, Effect: 95, Stack: defWepStack})
	eq := map[string]*config.ItemSpec{
		"weapon": &demoWep,
	}
	inv := []config.ItemSpec{
		w.gd.NewItemBySpec(config.ItemSpec{Name: "面包", Kind: "HH", Effect: 120, Stack: 3}),
		w.gd.NewItemBySpec(config.ItemSpec{Name: "矿泉水", Kind: "HS", Effect: 120, Stack: 2}),
		w.gd.NewItemBySpec(config.ItemSpec{Name: "制式长刀", Kind: "WK", Effect: 145, Stack: 40}),
	}
	if clubID == 4 {
		inv = append(inv, w.gd.NewItemBySpec(config.ItemSpec{Name: "手枪子弹", Kind: "GB", Effect: 1, Stack: 24}))
	}

	var motto, killMsg, lastWord string
	if w.Mode != "demo" || ticket != nil {
		var rolled EntryRollTicket
		if ticket != nil {
			rolled = *ticket
			if rolled.Gender == "m" || rolled.Gender == "f" {
				gender = rolled.Gender
			}
			motto = rolled.Motto
			killMsg = rolled.KillMsg
			lastWord = rolled.LastWord
		} else {
			rolled = RollEntryStarterLoadout(w.gd, w.rng, "", userID, gender, w.Match.RestrictStage, w.Match.Rules.AreaAdd)
		}
		baseAtt = rolled.BaseAtt
		baseDef = rolled.BaseDef
		maxHP = rolled.MaxHP
		maxSP = rolled.MaxSP
		initMoney = rolled.Money
		initSkillPts = 0
		initExp = rolled.Exp
		wepCopy := rolled.Weapon.Clone()
		bodyCopy := rolled.Body.Clone()
		_ = wepCopy.Compile()
		_ = bodyCopy.Compile()
		eq = map[string]*config.ItemSpec{
			"weapon": &wepCopy,
			"body":   &bodyCopy,
		}
		inv = make([]config.ItemSpec, len(rolled.Bag))
		for i := range rolled.Bag {
			inv[i] = rolled.Bag[i].Clone()
			_ = inv[i].Compile()
		}
		spawnMapID = w.pickDefaultOpenSpawnMapLocked(preferSpawnMapID)
		if sz := w.zones[spawnMapID]; sz != nil {
			spawnX, spawnY = w.findSafeTeleportSpawn(sz)
		}
	}

	w.actors[id] = &Actor{
		ID:             id,
		MapID:          spawnMapID,
		Name:           name,
		Tier:           "player",
		Player:         &PlayerRuntime{UserID: userID, Gender: gender, Motto: motto, KillMsg: killMsg, LastWord: lastWord, JoinSimSec: w.SimTimeSec, LastInputSimSec: w.SimTimeSec, CustomVars: make(map[string]any)},
		Level:          0,
		RadiusM:        ActorRadius,
		SpeedMult:      1.0,
		Avatar:         avatar,
		ClubID:         clubID,
		StanceIdx:      0,
		X:              spawnX,
		Y:              spawnY,
		HP:             maxHP,
		MaxHP:          maxHP,
		SP:             maxSP,
		MaxSP:          maxSP,
		BaseAtt:        baseAtt,
		BaseDef:        baseDef,
		SS:             100,
		MaxSS:          100,
		Money:          initMoney,
		SkillPoints:    initSkillPts,
		Exp:            initExp,
		LastDamagedAgo: 10.0,
		ReloadAmmoSlot: -1,
		Proficiencies: map[string]int{
			"WP": 0, "WK": 0, "WC": 0, "WG": 0, "WD": 0, "WF": 0,
		},
		SkillLevels:      map[string]int{},
		SkillPointsSpent: map[string]int{},
		SkillCDs:         map[string]float64{},
		SkillUses:        map[string]int{},
		SkillChoices:     map[string]string{},
		EnchantStacks:    map[string]int{},
		BuffTimers:       map[string]float64{},
		HitExpAt:         map[uint64]float64{},
		Equipment:        eq,
		Alive:            true,
		Inventory:        inv,
	}
	w.syncActorGunStateLocked(w.actors[id])
	initActorSkillDefaults(w.actors[id])
	applyClubStarterProficiency(w.actors[id])
	w.SyncActorClubSkillsLocked(w.actors[id])
	w.zoneIndexDirty = true
	if w.Mode != "demo" && initExp > 0 {
		w.checkLevelUpLocked(w.actors[id])
	}
	w.Match.ValidPlayers++
	w.actors[id].Player.EntryNo = w.Match.ValidPlayers
	w.Match.AlivePlayers++
	if w.Match.AlivePlayers > w.Match.PeakPlayers {
		w.Match.PeakPlayers = w.Match.AlivePlayers
	}
	if sz := w.zones[spawnMapID]; sz != nil && w.Mode == "standard" {
		clubHint := ""
		if clubID == 0 {
			clubHint = " 可在「技能」页选择社团。"
		}
		w.pushLog(id, "system", fmt.Sprintf("降落至安全区「%s」，欢迎来到 35 图常驻大房间（30 分钟一禁 / 3 禁连斗｜天气：%s）。%s", sz.Meta.Name, WeatherName(w.Match.WeatherID), clubHint))
	} else if sz := w.zones[spawnMapID]; sz != nil && w.Mode == "quick" {
		clubHint := ""
		if clubID == 0 {
			clubHint = " 可在「技能」页选择社团。"
		}
		w.pushLog(id, "system", fmt.Sprintf("降落至安全区「%s」，欢迎来到 11 图快速小房间（10 分钟一禁｜天气：%s）。%s", sz.Meta.Name, WeatherName(w.Match.WeatherID), clubHint))
	} else {
		clubHint := ""
		if clubID == 0 {
			clubHint = " 可在「技能」页选择社团。"
		}
		w.pushLog(id, "system", fmt.Sprintf("进入练习训练房（可调试验证技能与道具｜当前天气：%s）。%s", WeatherName(w.Match.WeatherID), clubHint))
	}
	genderLabel := "女生"
	if gender == "m" {
		genderLabel = "男生"
	}
	// Do NOT expose player spawnMapID/spawnZoneName in public news feed (anti-cheat parity).
	w.recordTypedNewsLocked("newpc", "entry", "entry", name, 0, "", fmt.Sprintf("「%s」(%s%d号)进入了大逃杀战场。", name, genderLabel, w.Match.ValidPlayers), "")
	if w.Mode != "demo" && w.Match.Rules.ValidLimit > 0 && w.Match.ValidPlayers >= w.Match.Rules.ValidLimit {
		w.evaluateMatchLifecycleLocked()
	}
	return id
}

func (w *SimWorld) RemovePlayer(id uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.removePlayerLocked(id)
}

func (w *SimWorld) removePlayerLocked(id uint64) {
	oldTeam := ""
	removedHuman := false
	if a, ok := w.actors[id]; ok {
		oldTeam = a.TeamID
		removedHuman = !a.IsBot
	}
	delete(w.actors, id)
	delete(w.logs, id)
	w.zoneIndexDirty = true
	w.cleanupEmptyTeamLocked(oldTeam)
	w.recountPlayersLocked()
	if removedHuman {
		w.evaluateMatchLifecycleLocked()
	}
}

func (w *SimWorld) HasActor(id uint64) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	_, ok := w.actors[id]
	return ok
}

func (w *SimWorld) SetPlayerSessionToken(id uint64, token string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if a, ok := w.actors[id]; ok && a.Player != nil {
		a.Player.SessionToken = token
	}
}

// SetPlayerDeclarations applies/updates a human player's motto, kill message, and last word.
func (w *SimWorld) SetPlayerDeclarations(actorID uint64, motto, killMsg, lastWord string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[actorID]
	if !ok || a.IsBot || a.Player == nil {
		return
	}
	if s := clampEntryDeclText(motto, 80); s != "" {
		a.Player.Motto = s
	}
	if s := clampEntryDeclText(killMsg, 80); s != "" {
		a.Player.KillMsg = s
	}
	if s := clampEntryDeclText(lastWord, 80); s != "" {
		a.Player.LastWord = s
	}
}

// SetPlayerTitle updates the equipped display title carried by a live human actor in snapshots.
func (w *SimWorld) SetPlayerTitle(actorID uint64, titleName, titleCSS string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if a, ok := w.actors[actorID]; ok && a != nil && a.Player != nil {
		a.Player.ActiveTitle = strings.TrimSpace(titleName)
		a.Player.ActiveTitleCss = strings.TrimSpace(titleCSS)
	}
}

// ApplyPlayerTitle binds an account title ID (including ID 0 参展者), grants its title_only exclusive skills,
// and applies legacy entryBonus perks once on fresh match entry when Match.Rules.TitlePerksEnabled is true.
func (w *SimWorld) ApplyPlayerTitle(actorID uint64, titleID int, applyEntryBonus bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[actorID]
	if !ok || a == nil || a.IsBot || a.Player == nil {
		return
	}
	a.Player.ActiveTitleID = titleID
	var tSpec *config.TitleSpec
	if w.gd != nil && w.gd.TitlesByID != nil {
		tSpec = w.gd.TitlesByID[titleID]
	}
	if tSpec != nil {
		a.Player.ActiveTitle = strings.TrimSpace(tSpec.Name)
		a.Player.ActiveTitleCss = strings.TrimSpace(tSpec.CSSClass)
	} else {
		a.Player.ActiveTitle = ""
		a.Player.ActiveTitleCss = ""
	}

	// Revoke previous title skills and grant configured title_only skills.
	w.RevokeSkillsBySourceLocked(a, SkillSourceTitle)
	granted := make(map[string]bool)
	if w.gd != nil {
		for _, sid := range w.gd.Skills.TitleGrants[titleID] {
			if !granted[sid] {
				granted[sid] = true
				w.GrantSkillLocked(a, ActorSkillInstance{ID: sid, Source: SkillSourceTitle, Active: true})
			}
		}
	}
	if tSpec != nil {
		for _, sid := range tSpec.ExclusiveSkills {
			if !granted[sid] {
				granted[sid] = true
				w.GrantSkillLocked(a, ActorSkillInstance{ID: sid, Source: SkillSourceTitle, Active: true})
			}
		}
	}

	if applyEntryBonus && !a.Player.TitleEntryApplied && w.Match.Rules.TitlePerksEnabled && tSpec != nil {
		a.Player.TitleEntryApplied = true
		plan := ParseTitleEntryBonus(tSpec.EntryBonus)
		for pk, delta := range plan.ProfDeltas {
			if a.Proficiencies == nil {
				a.Proficiencies = make(map[string]int)
			}
			a.Proficiencies[pk] += delta
		}
		if plan.MoneyDelta != 0 {
			a.Money = maxInt(0, a.Money+plan.MoneyDelta)
		}
		if plan.Cheater {
			a.Player.TitleCheater = true
		}
		for slot, it := range plan.Equip {
			cp := it.Clone()
			_ = cp.Compile()
			if a.Equipment == nil {
				a.Equipment = make(map[string]*config.ItemSpec)
			}
			a.Equipment[slot] = &cp
		}
		for _, it := range plan.Items {
			cp := it.Clone()
			_ = cp.Compile()
			w.giveItemOrDropLocked(a, cp, fmt.Sprintf("头衔「%s」", tSpec.Name))
		}
		if a.HasSkill("title_aura_banner") {
			w.pushLog(a.ID, "system", fmt.Sprintf("【特使印记】已加载头衔「%s」档案配置。", tSpec.Name))
		}
	}
}

// SetPlayerCareerBrief caches read-only account career stats on a live actor so /alive polling avoids repeated DB queries.
func (w *SimWorld) SetPlayerCareerBrief(actorID uint64, username string, validGames, winGames int, winRatePct float64) {
	if w == nil || actorID == 0 {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if a, ok := w.actors[actorID]; ok && a != nil && a.Player != nil {
		a.Player.Username = strings.TrimSpace(username)
		a.Player.CareerLoaded = true
		a.Player.CareerValidGames = validGames
		a.Player.CareerWinGames = winGames
		a.Player.CareerWinRatePct = winRatePct
	}
}

func (w *SimWorld) touchPlayerActivityLocked(a *Actor) {
	if a == nil || a.IsBot || a.Player == nil {
		return
	}
	a.Player.LastInputSimSec = w.SimTimeSec
}

// TouchPlayerActivity records a meaningful command/action from a human player to reset the 20-min AFK timer.
func (w *SimWorld) TouchPlayerActivity(actorID uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if a, ok := w.actors[actorID]; ok {
		w.touchPlayerActivityLocked(a)
	}
}

func (w *SimWorld) MarkPlayerDisconnected(id uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || a.IsBot || a.Player == nil {
		return
	}
	a.Player.Disconnected = true
	a.Player.AwayInLobby = false
	if w.Mode == "demo" {
		a.Player.DisconnectLeftSec = DisconnectGraceSec
	} else {
		idle := math.Max(0, w.SimTimeSec-a.Player.LastInputSimSec)
		a.Player.DisconnectLeftSec = math.Max(0, InactivityAfkKillSec-idle)
	}
	resetActorInputLocked(a)
	a.Channel = ChannelState{}
	a.IsCharging = false
	a.IsAimingThrow = false
	a.WasHoldingAttack = false
	a.BushRevealLeft = 0
	if a.TeamID != "" {
		for _, other := range w.actors {
			if other.ID != a.ID && !other.IsBot && other.TeamID == a.TeamID {
				if w.Mode == "demo" {
					w.pushLog(other.ID, "system", fmt.Sprintf("队友「%s」暂离断线（角色保留 %.0f 秒等待重连）。", a.Name, DisconnectGraceSec))
				} else {
					w.pushLog(other.ID, "system", fmt.Sprintf("队友「%s」暂离断线（连续无输入超过 %.0f 分钟将被系统处决）。", a.Name, InactivityAfkKillSec/60.0))
				}
			}
		}
	}
}

// MarkPlayerAwayInLobby marks an intentional return-to-lobby state with a 20-minute AFK execution countdown.
func (w *SimWorld) MarkPlayerAwayInLobby(id uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || a.IsBot || a.Player == nil {
		return
	}
	a.Player.Disconnected = true
	a.Player.AwayInLobby = true
	a.Player.LastInputSimSec = w.SimTimeSec
	a.Player.DisconnectLeftSec = LobbyAfkKillSec
	resetActorInputLocked(a)
	a.Channel = ChannelState{}
	a.IsCharging = false
	a.IsAimingThrow = false
	a.WasHoldingAttack = false
	a.BushRevealLeft = 0
	if a.TeamID != "" {
		for _, other := range w.actors {
			if other.ID != a.ID && !other.IsBot && other.TeamID == a.TeamID {
				w.pushLog(other.ID, "system", fmt.Sprintf("队友「%s」已返回大厅进入挂机状态（%.0f 分钟未返回将被系统斩杀）。", a.Name, LobbyAfkKillSec/60.0))
			}
		}
	}
}

// ActorUserID returns the owning account ID for a human actor, or 0 for guest/bot/missing actors.
func (w *SimWorld) ActorUserID(id uint64) int64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	if a, ok := w.actors[id]; ok && a != nil && !a.IsBot && a.Player != nil {
		return a.Player.UserID
	}
	return 0
}

// GetPlayerSessionStatus returns live read-only actor & match status for reconnect/resume UI.
func (w *SimWorld) GetPlayerSessionStatus(id uint64) (SessionStatusInfo, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || a.IsBot || a.Player == nil {
		return SessionStatusInfo{Active: false, Status: ParticipationNone}, false
	}
	mapName := ""
	if z := w.zones[a.MapID]; z != nil {
		mapName = z.Meta.Name
	}
	status := JudgeRoomParticipation(true, a.Alive, a.Player.Eliminated, a.Player.Escaped, w.Match.IsEnded())
	discLeft := a.Player.DisconnectLeftSec
	if w.Mode != "demo" && a.Alive && a.Player.Disconnected {
		idle := math.Max(0, w.SimTimeSec-a.Player.LastInputSimSec)
		discLeft = math.Max(0, InactivityAfkKillSec-idle)
	}
	return SessionStatusInfo{
		Active:            true,
		SessionToken:      a.Player.SessionToken,
		Status:            status,
		ActorID:           a.ID,
		ActorName:         a.Name,
		Alive:             a.Alive,
		Eliminated:        a.Player.Eliminated,
		Escaped:           a.Player.Escaped,
		CanRejoin:         status == ParticipationAlive,
		CanViewReport:     status == ParticipationEliminated || status == ParticipationEscaped || status == ParticipationEnded,
		ClubID:            a.ClubID,
		Avatar:            a.Avatar,
		MapID:             a.MapID,
		MapName:           mapName,
		MatchPhase:        string(w.Match.Phase),
		DeathCause:        a.Player.DeathCause,
		EndingType:        w.Match.EndingType,
		Disconnected:      a.Player.Disconnected,
		AwayInLobby:       a.Player.AwayInLobby,
		DisconnectLeftSec: discLeft,
	}, true
}

func (w *SimWorld) MarkPlayerReconnected(id uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok || a.IsBot {
		return
	}
	wasAway := false
	if a.Player != nil {
		wasAway = a.Player.AwayInLobby
		a.Player.Disconnected = false
		a.Player.AwayInLobby = false
		a.Player.DisconnectLeftSec = 0
		if wasAway {
			w.touchPlayerActivityLocked(a)
		}
	}
	resetActorInputLocked(a)
	if wasAway {
		w.pushLog(id, "system", "已返回战场，解除挂机状态并恢复角色控制权！")
	} else {
		w.pushLog(id, "system", "断线重连成功，已无缝恢复战场控制权！")
	}
	if a.TeamID != "" {
		for _, other := range w.actors {
			if other.ID != a.ID && !other.IsBot && other.TeamID == a.TeamID {
				w.pushLog(other.ID, "system", fmt.Sprintf("队友「%s」已重新连接回到战场。", a.Name))
			}
		}
	}
}

func (w *SimWorld) DrainExpiredActors() []uint64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.expiredActors) == 0 {
		return nil
	}
	out := make([]uint64, len(w.expiredActors))
	copy(out, w.expiredActors)
	w.expiredActors = nil
	return out
}

func (w *SimWorld) recountPlayersLocked() {
	inWorld, alive, deadInWorld := 0, 0, 0
	for _, a := range w.actors {
		if a.IsBot {
			continue
		}
		inWorld++
		if a.Alive {
			alive++
		} else {
			deadInWorld++
		}
	}
	if inWorld > w.Match.ValidPlayers {
		w.Match.ValidPlayers = inWorld
	}
	w.Match.AlivePlayers = alive
	dead := deadInWorld
	if byValid := w.Match.ValidPlayers - alive; byValid > dead {
		dead = byValid
	}
	w.Match.DeadPlayers = dead
}

func (w *SimWorld) GetActorCopy(id uint64) (Actor, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok {
		return Actor{}, false
	}
	cp := *a
	return cp, true
}

const maxInputQueueLen = 12

func resetActorInputLocked(a *Actor) {
	if a == nil {
		return
	}
	a.LastInput = protocol.InputFrame{}
	a.InputQueue = nil
	a.LastQueuedSeq = 0
	a.ProcessedInputSeq = 0
}

func (w *SimWorld) SetInput(id uint64, in protocol.InputFrame) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok {
		return
	}
	if !a.IsBot && a.Player != nil {
		meaningful := JudgeMeaningfulInputFrame(in, a.Player.HasLastInputAim, a.Player.LastInputAimYaw, a.Player.LastInputAimDistM)
		a.Player.LastInputAimYaw = in.AimYaw
		a.Player.LastInputAimDistM = in.AimDistM
		a.Player.HasLastInputAim = true
		if meaningful {
			w.touchPlayerActivityLocked(a)
		}
	}
	if in.Seq == 0 {
		a.InputQueue = a.InputQueue[:0]
		prevBits := a.LastInput.ActionBit
		edgeBits := (prevBits | in.ActionBit) & (protocol.ActionAttack | protocol.ActionActive | protocol.ActionMobilityTap)
		a.LastInput = in
		a.LastInput.ActionBit = (in.ActionBit & (protocol.ActionHoldMobility | protocol.ActionHoldAttack)) | edgeBits
		return
	}
	if a.LastQueuedSeq > 10 && in.Seq < 5 {
		resetActorInputLocked(a)
	}
	if in.Seq <= a.LastQueuedSeq {
		return
	}
	a.LastQueuedSeq = in.Seq
	a.InputQueue = append(a.InputQueue, in)
	if len(a.InputQueue) > maxInputQueueLen {
		droppedEdge := a.InputQueue[0].ActionBit & (protocol.ActionAttack | protocol.ActionActive | protocol.ActionMobilityTap)
		a.InputQueue[1].ActionBit |= droppedEdge
		a.InputQueue = a.InputQueue[1:]
	}
}

func (w *SimWorld) SwitchClub(id uint64, clubID int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok {
		return
	}
	c, exists := w.gd.ClubsByID[clubID]
	if !exists {
		return
	}
	a.ClubID = clubID
	w.touchPlayerActivityLocked(a)
	prof := w.gd.Weapons.Profiles[c.PrimaryWeaponKey]
	if a.Equipment == nil {
		a.Equipment = make(map[string]*config.ItemSpec)
	}
	defWepStack := -1
	if c.PrimaryWeaponKey == "WG" {
		defWepStack = w.magSizeForWeapon("WG")
	} else if c.PrimaryWeaponKey == "WJ" {
		defWepStack = w.magSizeForWeapon("WJ")
	}
	switchedWep := w.gd.NewItemBySpec(config.ItemSpec{Name: prof.Name, Kind: c.PrimaryWeaponKey, Effect: 95, Stack: defWepStack})
	a.Equipment["weapon"] = &switchedWep
	a.IsCharging = false
	a.ChargeElapsed = 0
	a.DashLeft = 0
	a.PhaseLeft = 0
	a.PhaseWindup = 0
	a.RollLeft = 0
	a.SprintAccel = 0
	a.IsSprinting = false
	a.IsStealthing = false
	a.RevealedTimer = 0
	a.BushRevealLeft = 0
	a.StaggerLeft = 0
	a.DeflectLeft = 0
	a.ReloadLeft = 0
	a.FireSlowLeft = 0
	a.ReloadAmmoSlot = -1
	w.syncActorGunStateLocked(a)
	a.PendingBurstHits = 0
	a.BurstTracker = nil
	a.BurstWaveSeq = 0
	a.BurstTimer = 0
	a.IsAimingThrow = false
	a.WasHoldingAttack = false
	a.ComboStep = 0
	a.MobilityCD = 0
	a.ActiveCD = 0
	a.ArmedSkillID = ""
	a.PendingAtkSkill = ""
	initActorSkillDefaults(a)
	applyClubStarterProficiency(a)
	w.SyncActorClubSkillsLocked(a)
	if (c.PrimaryWeaponKey == "WG" || c.PrimaryWeaponKey == "WJ") && w.findCompatibleAmmoSlot(a, a.Equipment["weapon"]) < 0 && len(a.Inventory) < MaxBagSlots {
		ammoItem := w.gd.NewItemBySpec(config.ItemSpec{Name: "手枪子弹", Kind: "GB", Effect: 1, Stack: 24})
		if c.PrimaryWeaponKey == "WJ" {
			ammoItem = w.gd.NewItemBySpec(config.ItemSpec{Name: "重装子弹", Kind: "GBh", Effect: 1, Stack: 6})
		}
		a.Inventory = append(a.Inventory, ammoItem)
	}
	w.pushLog(id, "system", fmt.Sprintf("切换主武器与社团：%s（%s｜位移：%s）", c.Name, c.PrimaryWeaponKey, c.Mobility.Name))
}

func (w *SimWorld) CycleStance(id uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok {
		return
	}
	a.StanceIdx = (a.StanceIdx + 1) % len(stanceOrder)
	w.touchPlayerActivityLocked(a)
	st := w.gd.CombatMath.Stances[stanceOrder[a.StanceIdx]]
	w.pushLog(id, "system", fmt.Sprintf("姿态切换为「%s」（遇敌视野 %.1fm｜探物圈 %.1fm）", st.Label, st.EnemyVisionM, st.ItemSenseM))
}

func (w *SimWorld) ToggleUnbrokenTalent(id uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	a, ok := w.actors[id]
	if !ok {
		return
	}
	a.UnbrokenTalent = !a.UnbrokenTalent
	state := "关闭（攻击打断投系疾跑）"
	if a.UnbrokenTalent {
		state = "点亮（投系疾跑可边跑边投）"
	}
	w.pushLog(id, "system", "天赋「疾跑不断流」已"+state)
}
