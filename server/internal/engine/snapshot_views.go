package engine

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

func ensureItemCompiled(it *config.ItemSpec) {
	if it == nil {
		return
	}
	if it.BehaviorID != "" && it.ItemID != "" && (len(it.Flags) == 0 || it.FlagsMask != 0) && (!strings.HasPrefix(it.Kind, "W") || it.WeaponClass != "") {
		return
	}
	_ = it.Compile()
}

func (w *SimWorld) resolveItemIconID(it *config.ItemSpec) string {
	if it == nil {
		return ""
	}
	if id := strings.TrimSpace(it.IconID); id != "" {
		return id
	}
	if w == nil || w.gd == nil {
		return ""
	}
	if tid := strings.TrimSpace(it.TemplateID); tid != "" && w.gd.IconByTemplateID != nil {
		if entry := w.gd.IconByTemplateID[tid]; entry != nil {
			return entry.IconID
		}
	}
	if w.gd.IconBySafeName != nil {
		if orig := strings.TrimSpace(it.OriginName); orig != "" {
			if entry := w.gd.IconBySafeName[orig]; entry != nil {
				return entry.IconID
			}
		}
		if nm := strings.TrimSpace(it.Name); nm != "" {
			if entry := w.gd.IconBySafeName[nm]; entry != nil {
				return entry.IconID
			}
		}
	}
	return ""
}

func (w *SimWorld) resolveActorWeaponIconID(a *Actor) string {
	if a == nil || a.Equipment == nil {
		return ""
	}
	return w.resolveItemIconID(a.Equipment["weapon"])
}

func (w *SimWorld) toActorView(a *Actor, isSelf bool) protocol.ActorView {
	return w.toActorViewFor(nil, a, isSelf)
}

func (w *SimWorld) toActorViewFor(viewer, a *Actor, isSelf bool) protocol.ActorView {
	club := w.gd.ClubsByID[a.ClubID]
	wepKey := w.equippedWeaponKey(a)
	matched := w.isClubWeaponMatched(a)
	prof := w.weaponProfileForActor(a)
	stance := w.gd.CombatMath.Stances[stanceOrder[a.StanceIdx]]

	terrain, _ := terrainZoneAt(w.zones[a.MapID], a.X, a.Y)
	visionMult := WeatherVisionMult(w.Match.WeatherID) * JudgeTerrainZoneVisionMult(terrain.Kind)
	var sectorBonus, sectorHalf float64
	if a.ClubID == 4 && matched {
		sectorBonus = 7.5
		sectorHalf = 28.0
	}
	var detRadius float64
	if a.ClubID == 5 && matched && club != nil {
		detRadius = club.Mobility.DetectRadiusM
	}

	wepEff := 0
	wepStack := -1
	var wepFlags []string
	wepName := prof.Name
	wepIconID := ""
	if wItem := a.Equipment["weapon"]; wItem != nil {
		wepEff = wItem.Effect
		wepStack = wItem.Stack
		wepIconID = w.resolveItemIconID(wItem)
		if len(wItem.Flags) > 0 {
			wepFlags = append([]string(nil), wItem.Flags...)
		}
		if wItem.Name != "" {
			wepName = wItem.Name
		}
	}

	armed, pending := 0, 0
	if z := w.zones[a.MapID]; z != nil {
		for _, m := range z.Mines {
			if m.OwnerID == a.ID {
				if m.ArmLeft == 0 {
					armed++
				} else {
					pending++
				}
			}
		}
	}

	tier := a.Tier
	if tier == "" {
		tier = "player"
	}
	npcTypeName := ""
	if a.IsBot {
		npcTypeName = NpcTypeName(a.NpcType)
	}
	radius := a.RadiusM
	if radius <= 0 {
		radius = ActorRadius
	}

	clubName := "无社团"
	clubWeaponKey := ""
	clubTier := ""
	var clubTags []string
	if club != nil {
		clubName = club.Name
		clubWeaponKey = club.PrimaryWeaponKey
		clubTier = club.EffectiveTier()
		if len(club.Tags) > 0 {
			clubTags = append([]string(nil), club.Tags...)
		}
	}

	inBushNow := actorInBush(w.zones[a.MapID], a)
	phaseWindupPct := 0.0
	if a.PhaseWindup > 0 {
		var tot float64
		if club != nil {
			tot = club.Mobility.WindupSec
		}
		if tot <= 0 {
			tot = 0.35
		}
		phaseWindupPct = clampFloat(1.0-a.PhaseWindup/tot, 0.05, 1.0)
	}
	activeTitle, activeTitleCss := "", ""
	if !a.IsBot && a.Player != nil {
		activeTitle = a.Player.ActiveTitle
		activeTitleCss = a.Player.ActiveTitleCss
	}
	relation := RelationSelf
	if !isSelf && viewer != nil {
		disp := ""
		if a.NPC != nil {
			disp = a.NPC.Disposition
		}
		relation = JudgeActorRelation(
			viewer.ID, viewer.IsBot, viewer.TeamID, viewer.Faction,
			a.ID, a.IsBot, a.TeamID, a.Faction, disp,
		)
	}
	interactive := a.NPC != nil && a.NPC.Interactive
	defCounterFlags := JudgeArmorFlagsForCounterplay(a.IsBot && a.NpcType == 92, a.Equipment)
	barrierMask := JudgeCollectBarrierMask(defCounterFlags, a.BarrierBroken)
	var barrierHeatPct float64
	if barrierMask != 0 && a.BarrierHeatPct > 0 {
		barrierHeatPct = clampFloat(a.BarrierHeatPct/100.0, 0, 1)
	}
	allEquipFlags := collectFlagsFromSlots(a.Equipment, []string{"weapon", "body", "head", "arm", "foot", "accessory"})
	drainAuraMask := JudgeCollectDrainAuraMask(allEquipFlags)

	activeTitleID := 0
	if a.Player != nil {
		activeTitleID = a.Player.ActiveTitleID
	}
	view := protocol.ActorView{
		ID:                a.ID,
		Name:              npcDisplayName(a),
		ActiveTitle:       activeTitle,
		ActiveTitleID:     activeTitleID,
		ActiveTitleCss:    activeTitleCss,
		IsBot:             a.IsBot,
		Tier:              tier,
		NpcType:           a.NpcType,
		NpcTypeName:       npcTypeName,
		Level:             a.Level,
		RadiusM:           radius,
		Avatar:            a.Avatar,
		ClubID:            a.ClubID,
		ClubName:          clubName,
		ClubWeaponKey:     clubWeaponKey,
		ClubTier:          clubTier,
		ClubTags:          clubTags,
		TeamID:            a.TeamID,
		Relation:          relation,
		Interactive:       interactive,
		WeaponKey:         wepKey,
		WeaponIconID:      wepIconID,
		WeaponClass:       prof.WeaponClass,
		WeaponName:        wepName,
		WeaponModeIdx:     a.WeaponModeIdx,
		WeaponAltKey:      w.compoundAltWeaponKeyLocked(a),
		WeaponMatched:     matched,
		Stance:            stanceOrder[a.StanceIdx],
		X:                 a.X,
		Y:                 a.Y,
		AimYaw:            a.AimYaw,
		HPState:           FormatHPState(a.HP, a.MaxHP),
		SPState:           FormatSPState(a.SP, a.MaxSP),
		RageState:         FormatRageState(a.Rage),
		WepeState:         FormatWepeState(wepEff),
		Injuries:          a.Injuries,
		Ailments:          a.Ailments,
		MagAmmo:           a.MagAmmo,
		MagMax:            a.MagMax,
		ReloadLeft:        a.ReloadLeft,
		MobilityCD:        a.MobilityCD,
		ActiveCD:          a.ActiveCD,
		EnemyVisionM:      JudgeVisionRangeM(stance.EnemyVisionM, visionMult, w.actorVisionBonusM(a)),
		ItemSenseM:        w.actorItemSenseM(a, stance.ItemSenseM),
		SectorBonusM:      sectorBonus,
		SectorHalfDeg:     sectorHalf,
		DetectRadiusM:     detRadius,
		TrapDetectRadiusM: w.actorTrapDiscoverRadius(a),
		SuperArmor:        a.IsCharging || (matched && a.ClubID == 1 && a.AttackWindup > 0) || (a.AttackWindup > 0 && a.PendingAtkSkill == "c1_stalk"),
		Invulnerable:      a.PhaseLeft > 0 || isTeleportInvuln(a),
		Stealth:           a.IsStealthing || a.PhaseLeft > 0 || (inBushNow && a.BushRevealLeft <= 0),
		CamoStealth:       a.IsStealthing,
		BushRevealed:      inBushNow && a.BushRevealLeft > 0,
		AttackWindup:      a.AttackWindup > 0,
		InWater:           terrain.Kind == "water_wadeable",
		Sprinting:         a.IsSprinting,
		Dashing:           a.DashLeft > 0,
		Rolling:           a.RollLeft > 0,
		Charging:          a.IsCharging,
		PhaseWindupPct:    phaseWindupPct,
		PhaseLeft:         a.PhaseLeft,
		SpeedMps:          a.CurrentSpeed,
		Deflecting:        a.DeflectLeft > 0,
		Staggered:         a.StaggerLeft > 0,
		Stunned:           a.StunLeft > 0,
		Slowed:            a.SlowLeft > 0 || strings.Contains(a.Ailments, "i"),
		ShieldFlashLeft:   a.ShieldFlashLeft,
		BarrierMask:       barrierMask,
		BarrierHeatPct:    barrierHeatPct,
		DrainAuraMask:     drainAuraMask,
		UnbrokenTalent:    a.UnbrokenTalent,
		AimingThrow:       a.IsAimingThrow,
		AimDistM:          a.AimDistM,
		ArmedMines:        armed,
		PendingMines:      pending,
		MaxMines:          w.maxDeployedMines(a),
		Kills:             a.Kills,
		Alive:             a.Alive,
		Disconnected:      a.Player != nil && a.Player.Disconnected,
	}
	w.actorProtocolSelfExtrasLocked(a, &view, prof)

	if isSelf {
		view.HP = a.HP
		view.MaxHP = a.MaxHP
		view.SP = a.SP
		view.MaxSP = a.MaxSP
		view.Att = maxInt(1, int(math.Round(w.computeBaseAttackForCombat(a, wepEff, wepKey, view.GunButtReady))))
		view.Def = maxInt(0, int(math.Round(w.computeBaseDefForCombat(a, false))))
		view.BaseAtt = a.BaseAtt
		view.BaseDef = a.BaseDef
		view.SS = a.SS
		view.MaxSS = a.MaxSS
		view.SingCD = a.SingCD
		view.RP = a.RP
		view.Hacked = w.Match.Hacked || w.Match.HackLeftSec > 0
		if a.Player != nil {
			view.Gender = a.Player.Gender
			view.EntryNo = a.Player.EntryNo
			view.ConsoleUnlocked = a.Player.ConsoleUnlocked
			view.ConsoleNoButton = a.Player.ConsoleNoButton
			view.ConsoleLastResult = a.Player.ConsoleLastResult
		}
		view.Exp = a.Exp
		view.ExpNext = w.expToNextLevel(a.Level)
		view.Rage = a.Rage
		view.Money = a.Money
		view.SkillPoints = a.SkillPoints
		var selfWep *config.ItemSpec
		if a.Equipment != nil {
			selfWep = a.Equipment["weapon"]
		}
		view.WeaponEffect = wepEff
		view.WeaponStack = wepStack
		view.WeaponMaxStack = resolveItemMaxStack(w.gd, selfWep)
		view.WeaponFlags = wepFlags
		if a.Equipment != nil {
			if off := a.Equipment["offhand"]; off != nil && off.Name != "" && off.Kind != "WN" {
				ensureItemCompiled(off)
				view.OffhandKey = off.Kind
				view.OffhandIconID = w.resolveItemIconID(off)
				view.OffhandName = off.Name
				view.OffhandClass = weaponClassForItem(off)
				view.OffhandEffect = off.Effect
				view.OffhandStack = off.Stack
				view.OffhandMaxStack = resolveItemMaxStack(w.gd, off)
				if len(off.Flags) > 0 {
					view.OffhandFlags = append([]string(nil), off.Flags...)
				}
			}
		}
		view.Proficiencies = a.Proficiencies
		view.SkillLevels = a.SkillLevels
		if a.Skills != nil && len(a.Skills.GrantedList) > 0 {
			view.GrantedSkills = append([]string(nil), a.Skills.GrantedList...)
		}
		view.ArmedSkillID = a.ArmedSkillID
		if len(a.SkillCDs) > 0 {
			view.SkillCDs = make(map[string]float64, len(a.SkillCDs))
			for k, v := range a.SkillCDs {
				view.SkillCDs[k] = v
			}
		}
		if len(a.SkillUses) > 0 {
			view.SkillUses = make(map[string]int, len(a.SkillUses))
			for k, v := range a.SkillUses {
				view.SkillUses[k] = v
			}
		}
		if len(a.SkillChoices) > 0 {
			view.SkillChoices = make(map[string]string, len(a.SkillChoices))
			for k, v := range a.SkillChoices {
				view.SkillChoices[k] = v
			}
		}
		if len(a.EnchantStacks) > 0 {
			view.EnchantStacks = make(map[string]int, len(a.EnchantStacks))
			for k, v := range a.EnchantStacks {
				view.EnchantStacks[k] = v
			}
		}
		steadyPct := calcClub4SteadyPct(a)
		if len(a.BuffTimers) > 0 || steadyPct > 0 {
			view.BuffTimers = make(map[string]float64, len(a.BuffTimers)+1)
			for k, v := range a.BuffTimers {
				view.BuffTimers[k] = v
			}
			if steadyPct > 0 {
				view.BuffTimers["c4_steady"] = steadyPct
			}
		}
		view.RecoilFXKind = a.RecoilFXKind
		view.RecoilFXLeft = a.RecoilFXLeft
		view.FireSlowLeft = a.FireSlowLeft
		if wepKey == "WG" || wepKey == "WJ" {
			view.GunSpreadDeg, view.GunMaxSpreadDeg = w.computeGunSpreadDegLocked(a, wepKey, prof, a.ArmedSkillID)
		}
		gunRule := gunAmmoRuleForItem(selfWep)
		if gunRule.IsGun {
			view.Unreloadable = !gunRule.CanReload
			view.RequiredAmmoKind = gunRule.AllowedKind
			view.RequiredAmmoLabel = gunRule.AllowedLabel
			view.GunButtReady = a.MagAmmo <= 0 && a.ReloadLeft == 0 && (!gunRule.CanReload || w.findCompatibleAmmoSlot(a, selfWep) < 0)
		}
		if z := w.zones[a.MapID]; z != nil {
			view.InShopMap = z.Meta.IsShop
		}
		for _, slot := range []string{"weapon", "offhand", "body", "head", "arm", "foot", "accessory"} {
			if eq := a.Equipment[slot]; eq != nil {
				ensureItemCompiled(eq)
				view.Equipment = append(view.Equipment, protocol.EquipSlotView{
					Slot: slot, TemplateID: eq.TemplateID, IconID: w.resolveItemIconID(eq), ItemID: eq.ItemID, OriginName: eq.OriginName, EnhanceLv: eq.EnhanceLv, BehaviorID: eq.BehaviorID, WeaponClass: weaponClassForItem(eq), Name: eq.Name, Kind: eq.Kind, Effect: eq.Effect, Stack: eq.Stack, MaxStack: resolveItemMaxStack(w.gd, eq), Flags: append([]string(nil), eq.Flags...),
				})
			} else {
				view.Equipment = append(view.Equipment, protocol.EquipSlotView{Slot: slot})
			}
		}
		if a.TeleportActive {
			switch {
			case a.TeleportLeft > 3.0:
				view.TeleportPhase = "casting"
			case a.TeleportLeft > 2.0:
				view.TeleportPhase = "transition"
			case a.TeleportLeft > 1.0:
				view.TeleportPhase = "materializing"
			default:
				view.TeleportPhase = "ghost"
			}
			view.TeleportLeft = a.TeleportLeft
			if tz := w.zones[a.TeleportTargetID]; tz != nil {
				view.TeleportTarget = tz.Meta.Name
			}
		}
		if a.Channel.Active {
			view.ChannelKind = a.Channel.Kind
			view.ChannelLabel = a.Channel.Label
			view.ChannelLeft = a.Channel.LeftSec
			view.ChannelCanMove = !a.Channel.MoveCancels
			if a.Channel.TotalSec > 0 {
				view.ChannelPct = math.Max(0, math.Min(1, 1.0-a.Channel.LeftSec/a.Channel.TotalSec))
			}
		}
	}

	return view
}

func resolveItemTemplateMaxStack(gd *config.GameData, it *config.ItemSpec) int {
	if gd == nil || it == nil {
		return 0
	}
	if it.TemplateID != "" && gd.TemplatesByID != nil {
		if tmpl := gd.TemplatesByID[it.TemplateID]; tmpl != nil {
			return tmpl.Stack
		}
	}
	if it.ItemID != "" && gd.TemplatesByID != nil {
		if tmpl := gd.TemplatesByID[it.ItemID]; tmpl != nil {
			return tmpl.Stack
		}
	}
	if gd.TemplatesByName != nil {
		origin := it.EffectiveOriginName()
		if list := gd.TemplatesByName[origin]; len(list) > 0 {
			for _, tmpl := range list {
				if tmpl.Kind == it.Kind && tmpl.Effect == it.Effect {
					return tmpl.Stack
				}
			}
			for _, tmpl := range list {
				if tmpl.Kind == it.Kind {
					return tmpl.Stack
				}
			}
			return list[0].Stack
		}
	}
	return 0
}

// resolveItemMaxStack returns the denominator for Neo UI durability/ammo progress bars:
// - Reloadable firearms: magazine reload capacity (gunRule.ReloadCap)
// - Non-gun infinite items (Stack < 0): -1 (represents ∞ / 100%)
// - Finite items & unreloadable firearms: max(template.Stack, runtime MaxStack, current Stack)
func resolveItemMaxStack(gd *config.GameData, it *config.ItemSpec) int {
	if it == nil || it.Name == "" {
		return 0
	}
	gunRule := gunAmmoRuleForItem(it)
	if gunRule.IsGun {
		if gunRule.CanReload && gunRule.ReloadCap > 0 {
			return gunRule.ReloadCap
		}
		best := it.MaxStack
		if tmplStk := resolveItemTemplateMaxStack(gd, it); tmplStk > best {
			best = tmplStk
		}
		if it.Stack > best {
			best = it.Stack
		}
		if best <= 0 {
			return 1
		}
		return best
	}
	if it.Stack < 0 {
		return -1
	}
	best := it.MaxStack
	if tmplStk := resolveItemTemplateMaxStack(gd, it); tmplStk > best {
		best = tmplStk
	}
	if it.Stack > best {
		best = it.Stack
	}
	if best <= 0 {
		return 1
	}
	return best
}

func (w *SimWorld) buildBagItemView(slot int, it config.ItemSpec) protocol.BagItemView {
	ensureItemCompiled(&it)
	meta := config.ResolveItemBehavior(&it)
	var gd *config.GameData
	if w != nil {
		gd = w.gd
	}
	return protocol.BagItemView{
		Slot:        slot,
		TemplateID:  it.TemplateID,
		IconID:      w.resolveItemIconID(&it),
		ItemID:      it.ItemID,
		OriginName:  it.OriginName,
		EnhanceLv:   it.EnhanceLv,
		BehaviorID:  it.BehaviorID,
		WeaponClass: weaponClassForItem(&it),
		Name:        it.Name,
		Kind:        it.Kind,
		Effect:      it.Effect,
		Stack:       it.Stack,
		MaxStack:    resolveItemMaxStack(gd, &it),
		Flags:       append([]string(nil), it.Flags...),
		IsEquipment: IsEquipmentKind(it.Kind),
		IsAmmo:      isAmmoKind(it.Kind),
		NeedsTarget: meta.NeedsTarget,
		TargetKind:  meta.TargetKind,
	}
}

func classifyBossBgmTag(isBot bool, npcType int, tier, name string) string {
	if !isBot {
		return ""
	}
	if npcType == 1 || strings.Contains(name, "红暮") || strings.Contains(name, "蓝凝") {
		return "realcrimzure"
	}
	if tier == "boss" {
		return "event"
	}
	return ""
}

func (w *SimWorld) markCombatBossBGM(att, target *Actor) {
	if target == nil {
		return
	}
	if att != nil && att.Player != nil {
		if tag := classifyBossBgmTag(target.IsBot, target.NpcType, target.Tier, target.Name); tag != "" {
			att.Player.BgmCombatTag = tag
			att.Player.BgmCombatMapID = att.MapID
			att.Player.BgmCombatLeft = 12.0
		}
	}
	if target.Player != nil && att != nil {
		if tag := classifyBossBgmTag(att.IsBot, att.NpcType, att.Tier, att.Name); tag != "" {
			target.Player.BgmCombatTag = tag
			target.Player.BgmCombatMapID = target.MapID
			target.Player.BgmCombatLeft = 12.0
		}
	}
}

// resolveViewerBGM resolves active BGM book(s) following legacy priority:
// triggered event_bgmbook > weather 18 event > boss sight/combat > map pls_bgm > regular_bgm.
func (w *SimWorld) resolveViewerBGM(viewer *Actor, mapName string, visibleActors []protocol.ActorView) ([]string, string) {
	if viewer != nil && viewer.Player != nil && viewer.Player.BgmEventLeft > 0 && len(viewer.Player.BgmEventBook) > 0 {
		reason := viewer.Player.BgmEventReason
		if reason == "" {
			reason = "事件BGM"
		}
		return append([]string(nil), viewer.Player.BgmEventBook...), reason
	}
	if w.Match.WeatherID == 18 {
		if w.gd != nil && len(w.gd.Audio.EventBGM["wth18"]) > 0 {
			return append([]string(nil), w.gd.Audio.EventBGM["wth18"]...), "天象事件 · 光玉雨"
		}
		return []string{"wth18"}, "天象事件 · 光玉雨"
	}
	sawBossTag := ""
	for _, va := range visibleActors {
		tag := classifyBossBgmTag(va.IsBot, va.NpcType, va.Tier, va.Name)
		if tag == "realcrimzure" {
			return []string{"realcrimzure"}, "首领遭遇 · 红暮"
		}
		if tag == "event" && sawBossTag == "" {
			sawBossTag = "event"
		}
	}
	if sawBossTag == "event" {
		return []string{"event"}, "终局决战 · Boss战"
	}
	if viewer != nil && viewer.Player != nil && viewer.Player.BgmCombatLeft > 0 && viewer.Player.BgmCombatMapID == viewer.MapID {
		switch viewer.Player.BgmCombatTag {
		case "realcrimzure":
			return []string{"realcrimzure"}, "首领交战 · 红暮"
		case "event":
			return []string{"event"}, "终局交战 · Boss战"
		}
	}
	if w.gd != nil && viewer != nil {
		if books := w.gd.Audio.PlsBGM[strconv.Itoa(viewer.MapID)]; len(books) > 0 {
			return append([]string(nil), books...), fmt.Sprintf("区域主题 · %s", mapName)
		}
		if len(w.gd.Audio.RegularBGM) > 0 {
			return append([]string(nil), w.gd.Audio.RegularBGM...), "常态探索"
		}
	}
	return []string{"besynthed"}, "常态探索"
}
