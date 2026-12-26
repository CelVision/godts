package engine

import (
	"fmt"
	"math"
	"strings"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

// CombatFloat represents a short-lived floating damage or combat status tag in world coordinates.
type CombatFloat struct {
	ID    uint64
	X, Y  float64
	Text  string
	Color string // "phys" | "elem" | "crit" | "shield" | "recoil" | "heal"
	Tags  []string
	TTL   float64
}

// CombatOpts configures an authoritative PHPDTS-2D hit settlement invocation.
type CombatOpts struct {
	WeaponKey         string        // Override weapon kind prefix (e.g. "WK", "WP", "WG", "WJ", "WC", "WD", "WF", "WN")
	IsGunButt         bool          // True when empty WG/WJ uses emergency gun-butt melee (WP, wepe/5)
	DmgMult           float64       // Skill / combo / burst multiplier (default 1.0)
	TrueDmg           int           // Flat bonus true damage after physical mitigation
	WfSpFactor        float64       // For WF: 0.5..1.0 based on SP spent (default 1.0 when <= 0 and not WF, or 0.5)
	ExtraEx           string        // Extra elemental flags (e.g. "u" for WD blast, "i" for WF wave)
	SourceLabel       string        // Display action label in logs
	AllowMeleeWear    bool          // True for WK/WP hits (never true for empty whiffs)
	SkipMultiHit      bool          // True for follow-up burst strikes
	ArmedSkill        string        // Pre-armed battle skill ("c1_stalk", "c2_butcher", etc.)
	DistM             float64       // Distance in meters between attacker and target
	StealthBlastBonus float64       // Additional damage multiplier from stealth first-strike (c5_sneak)
	HighExplosive     bool          // Bypasses mitigation/shields (c5_higheg)
	EnchantBonusEx    string        // Chosen c3_enchant element ("u"|"i"|"p"|"e"|"w"|"d")
	SkipMiniBlastVFX  bool          // True when caller (wd_mine / wg_cannon) spawns its own AOE explosion VFX/SFX
	Burst             *BurstTracker // Shared per-burst hit & decay tracker for 'r' weapons
	BurstWave         int           // 0-based attack wave within this burst
}

// CombatOutcome summarizes the resolved 8-stage PHPDTS-2D combat exchange for callers and tests.
type CombatOutcome struct {
	Skipped            bool
	PhysicalDmg        int
	ElemDmg            int
	FinalDmg           int
	RecoilDmg          int
	BaseAtt            float64
	BaseDef            float64
	HitRatio           float64
	Pierced            bool
	ExPierced          bool
	Nullified          bool
	DefHalved          bool
	ImpactTriggered    bool
	DamageControlled   bool
	SkillDrained       bool
	SoulDrained        bool
	MindDrained        bool
	InflictedAilments  []string
	InflictedInjury    string
	ArmorDamagedSlot   string
	ArmorBrokenName    string
	WeaponBroken       bool
	MiniBlastTriggered bool
	BurstHitNum        int
	BurstMaxHits       int
	BurstStepMult      float64
	BurstCumMult       float64
	BurstTotalDmg      int
	Tags               []string
	SummaryLog         string
}

func (w *SimWorld) weaponCycleNorm(wepKey string) float64 {
	if w.gd == nil {
		return 1.0
	}
	prof, ok := w.gd.Weapons.Profiles[wepKey]
	if !ok {
		return 1.0
	}
	cycle := prof.WindupSec + prof.RecoverySec
	norm := cycle / 0.55
	if norm < 0.30 {
		norm = 0.30
	} else if norm > 1.35 {
		norm = 1.35
	}
	return norm
}

func (w *SimWorld) weaponCycleNormForActor(a *Actor, wepKey string) float64 {
	if w.gd == nil {
		return 1.0
	}
	if a == nil {
		return w.weaponCycleNorm(wepKey)
	}
	prof := w.weaponProfileForActor(a)
	cycle := prof.WindupSec + prof.RecoverySec
	if cycle <= 0 {
		return w.weaponCycleNorm(wepKey)
	}
	norm := cycle / 0.55
	if norm < 0.30 {
		norm = 0.30
	} else if norm > 1.35 {
		norm = 1.35
	}
	return norm
}

// ComputeHitRatio converts legacy PHPDTS hitrate + HitrateMaxObbs + InfHtrP + snowstorm bonus
// into a continuous 2D action performance scalar in [0.45, 1.0].
func (w *SimWorld) ComputeHitRatio(a *Actor, wepKey string) float64 {
	if a == nil || w.gd == nil {
		return 1.0
	}
	mk := mathKeyForWeapon(wepKey)
	pk := profKeyForWeapon(wepKey)
	baseObbs, ok := w.gd.CombatMath.HitrateObbs[mk]
	if !ok {
		baseObbs = 75
	}
	maxObbs, ok := w.gd.CombatMath.HitrateMaxObbs[mk]
	if !ok || maxObbs <= 0 {
		return 1.0
	}
	rate := w.gd.CombatMath.HitrateR[mk]
	skill := a.Proficiencies[pk]

	eff := float64(baseObbs) + float64(skill)*rate
	if w.Match.WeatherID == 12 { // 暴风雪 +20
		eff += 20
	}
	if eff > float64(maxObbs) {
		eff = float64(maxObbs)
	}
	// Apply injury & ailment hitrate penalties (e, i in ailments; h in injuries)
	for _, r := range a.Injuries {
		if mult, exists := w.gd.CombatMath.InfHtrP[string(r)]; exists && mult > 0 {
			eff *= mult
		}
	}
	for _, r := range a.Ailments {
		if mult, exists := w.gd.CombatMath.InfHtrP[string(r)]; exists && mult > 0 {
			eff *= mult
		}
	}
	ratio := eff / float64(maxObbs)
	if ratio < 0.45 {
		ratio = 0.45
	} else if ratio > 1.0 {
		ratio = 1.0
	}
	return ratio
}

func (w *SimWorld) computeBaseAttackForCombat(att *Actor, wepe int, wepKey string, isGunButt bool) float64 {
	pk := profKeyForWeapon(wepKey)
	skill := att.Proficiencies[pk]

	wepeT := wepe * 2
	switch {
	case isGunButt:
		// 2D Gun-butt rule: treated as a 0-effect blunt WP melee (no firearm panel stats)
		wepeT = 0
	case wepKey == "WN":
		wepeT = int(math.Round(float64(skill) * 2.0 / 3.0))
	case wepKey == "WG", wepKey == "WJ":
		wepeT = wepe
	}

	raw := att.BaseAtt + wepeT
	weatherMod := 0
	if w.Match.WeatherID >= 0 && w.Match.WeatherID < len(w.gd.CombatMath.WeatherAttackModifier) {
		weatherMod = w.gd.CombatMath.WeatherAttackModifier[w.Match.WeatherID]
	}
	stance := w.gd.CombatMath.Stances[stanceOrder[att.StanceIdx]]
	stanceMod := 0
	if stance.AttackMult > 0 {
		stanceMod = int(math.Round((stance.AttackMult - 1.0) * 100.0))
	}
	attF := JudgeAdditiveStatModifier(float64(raw), att.MapID, weatherMod, stanceMod, w.gd.CombatMath.PlsAttackModifier)
	for _, r := range att.Injuries {
		if m, ok := w.gd.CombatMath.InfAttP[string(r)]; ok && m > 0 {
			attF *= m
		}
	}
	for _, r := range att.Ailments {
		if m, ok := w.gd.CombatMath.InfAttP[string(r)]; ok && m > 0 {
			attF *= m
		}
	}
	if attF < 1.0 {
		attF = 1.0
	}
	return attF
}

func (w *SimWorld) computeBaseDefForCombat(target *Actor, halveEquipDef bool) float64 {
	equipDef := 0
	for _, slot := range armorSlotOrder {
		if eq := target.Equipment[slot]; eq != nil {
			equipDef += eq.Effect
		}
	}
	if halveEquipDef {
		equipDef = equipDef / 2
	}
	raw := target.BaseDef + equipDef + calcClub1WeaponDef(target)
	weatherMod := 0
	if w.Match.WeatherID >= 0 && w.Match.WeatherID < len(w.gd.CombatMath.WeatherDefendModifier) {
		weatherMod = w.gd.CombatMath.WeatherDefendModifier[w.Match.WeatherID]
	}
	stance := w.gd.CombatMath.Stances[stanceOrder[target.StanceIdx]]
	stanceMod := 0
	if stance.DefenseMult > 0 {
		stanceMod = int(math.Round((stance.DefenseMult - 1.0) * 100.0))
	}
	defF := JudgeAdditiveStatModifier(float64(raw), target.MapID, weatherMod, stanceMod, w.gd.CombatMath.PlsDefendModifier)
	if target.IsCharging {
		defF *= 1.35
	}
	for _, r := range target.Injuries {
		if m, ok := w.gd.CombatMath.InfDefP[string(r)]; ok && m > 0 {
			defF *= m
		}
	}
	for _, r := range target.Ailments {
		if m, ok := w.gd.CombatMath.InfDefP[string(r)]; ok && m > 0 {
			defF *= m
		}
	}
	if defF < 0.01 {
		defF = 0.01
	}
	return defF
}

func (w *SimWorld) expToNextLevel(level int) int {
	if level < 0 {
		level = 0
	}
	return (2*level + 1) * LegacyBaseExp
}

func (w *SimWorld) checkLevelUpLocked(a *Actor) {
	if a == nil || !a.Alive || a.Level >= 255 {
		return
	}
	upExp := w.expToNextLevel(a.Level)
	lvup := JudgeLevelUpCount(a.Level, a.Exp, upExp, LegacyBaseExp)
	if lvup <= 0 {
		return
	}

	pk := clubProfKey(a.ClubID)
	lvupHP, lvupSP, lvupAtt, lvupDef, lvupSkill, lvupSPRef := 0, 0, 0, 0, 0, 0
	for i := 0; i < lvup; i++ {
		lvupHP += 8 + w.rng.Intn(3)
		lvupSP += 4 + w.rng.Intn(3)
		lvupAtt += 2 + w.rng.Intn(3)
		lvupDef += 3 + w.rng.Intn(3)
		switch pk {
		case "WF":
			lvupSkill += 3 + w.rng.Intn(3)
		case "WD":
			lvupSkill += 6 + w.rng.Intn(3)
		case "WP", "WK", "WC", "WG":
			lvupSkill += 4 + w.rng.Intn(3)
		}
		lvupSPRef += int(math.Round(float64(a.MaxSP) * 0.1))
	}

	a.Level += lvup
	if a.Level >= 255 {
		a.Level = 255
		a.Exp = w.expToNextLevel(255)
	}
	a.HP += lvupHP
	a.MaxHP += lvupHP
	a.SP += lvupSP
	a.MaxSP += lvupSP
	a.BaseAtt += lvupAtt
	a.BaseDef += lvupDef
	a.SkillPoints += lvup
	if pk != "" {
		if a.Proficiencies == nil {
			a.Proficiencies = make(map[string]int)
		}
		a.Proficiencies[pk] += lvupSkill
	}
	a.SP = minInt(a.MaxSP, a.SP+lvupSPRef)

	if !a.IsBot {
		skLog := ""
		if pk != "" {
			skLog = fmt.Sprintf("，%s熟 +%d", pk, lvupSkill)
		}
		w.pushLog(a.ID, "combat", fmt.Sprintf("你升了 %d 级（Lv.%d）！生命上限 +%d，体力上限 +%d，攻击 +%d，防御 +%d%s，获得了 %d 点技能点！",
			lvup, a.Level, lvupHP, lvupSP, lvupAtt, lvupDef, skLog, lvup))
	}
}

func (w *SimWorld) checkDamageRecordLocked(att, target *Actor, dmg int) {
	if dmg <= 0 || att == nil || att.IsBot || target == nil {
		return
	}
	if dmg > w.Match.HighDamage {
		w.Match.HighDamage = dmg
		w.Match.HighPlayer = att.Name
	}
	if att.Player != nil && dmg > att.Player.MaxDamage {
		att.Player.MaxDamage = dmg
	}
	if tierMsg := JudgeDamageRecordTier(att.Name, target.Name, dmg); tierMsg != "" {
		w.broadcastTypedNewsLocked("damage", "combat", tierMsg, "")
	}
}

// ResolveCombatHit executes the full 8-stage PHPDTS-2D combat settlement pipeline.
func (w *SimWorld) ResolveCombatHit(att, target *Actor, opts CombatOpts) CombatOutcome {
	out := CombatOutcome{}
	if target == nil || !target.Alive || isActorPhasedOrGhost(target) || areCombatAllies(att, target) {
		out.Skipped = true
		return out
	}

	if target.Alive {
		if isActorEvadingRoll(target) {
			out.Nullified = true
			out.Tags = append(out.Tags, "翻滚闪避")
			if z := w.zones[target.MapID]; z != nil {
				z.Floats = append(z.Floats, CombatFloat{ID: w.allocID(), X: target.X, Y: WrapCoord(target.Y-0.4, MapSize), Text: "闪避", Color: "shield", TTL: 0.6})
			}
			return out
		}
		evadePct := 0
		if actorHasSkill(target, "c9_spirit", 9) {
			spiritMatched := target.IsBot || w.isClubWeaponMatched(target)
			if spiritMatched {
				evadePct = []int{0, 4, 8, 12}[clampInt(target.SkillLevel("c9_spirit"), 0, 3)]
			}
		}
		if att != nil && actorHasSkill(target, "c10_insight", 10) {
			_, insEvade := JudgeC10InsightBonus(target.SkillLevel("c10_insight"), target.Proficiencies[w.equippedWeaponKey(target)], att.Proficiencies[w.equippedWeaponKey(att)])
			evadePct += int(insEvade)
		}
		if evadePct > 0 {
			roll := w.rng.Intn(100)
			if !target.IsBot && target.HasSkill("title_dice_sight") {
				w.pushLog(target.ID, "system", FormatTitleDiceLog("闪避", roll, evadePct))
			}
			if roll < evadePct {
				out.Nullified = true
				target.ShieldFlashLeft = 0.45
				if z := w.zones[target.MapID]; z != nil {
					z.Floats = append(z.Floats, CombatFloat{ID: w.allocID(), X: target.X, Y: WrapCoord(target.Y-0.4, MapSize), Text: "灵力闪避", Color: "shield", TTL: 0.9})
				}
				if !target.IsBot {
					w.pushLog(target.ID, "combat", "「灵力/洞察」偏移来袭攻击，成功闪避了伤害！")
				}
				return out
			}
		}
	}

	// Stage 0: Interrupts & hit timestamp
	target.LastDamagedAgo = 0
	target.HealRegenAccum = 0
	if target.TeleportActive && target.TeleportLeft > 3.0 {
		target.TeleportActive = false
		target.TeleportLeft = 0
		if !target.IsBot {
			w.pushLog(target.ID, "combat", "受击打断了跨图传送施法！")
		}
	}
	if target.Channel.Active && target.Channel.DamageCancels {
		lbl := target.Channel.Label
		target.Channel = ChannelState{}
		if !target.IsBot {
			w.pushLog(target.ID, "combat", fmt.Sprintf("受击打断了 %s！", lbl))
		}
	}

	if opts.DmgMult <= 0 {
		opts.DmgMult = 1.0
	}

	burstStepMult := 1.0
	if opts.Burst != nil && opts.Burst.MaxHits > 1 {
		hitNum, sm, cm, isNewHit := opts.Burst.ResolveHit(target.ID, opts.BurstWave)
		out.BurstHitNum = hitNum
		out.BurstMaxHits = opts.Burst.MaxHits
		out.BurstStepMult = sm
		out.BurstCumMult = cm
		burstStepMult = sm
		if isNewHit || hitNum > 0 {
			if hitNum >= 3 {
				out.Tags = append(out.Tags, fmt.Sprintf("连击%d/%d段·%.0f%%", hitNum, opts.Burst.MaxHits, sm*100))
			} else {
				out.Tags = append(out.Tags, fmt.Sprintf("连击%d/%d段", hitNum, opts.Burst.MaxHits))
			}
		}
	}

	wepKey := opts.WeaponKey
	if wepKey == "" {
		if att != nil {
			wepKey = w.equippedWeaponKey(att)
		} else {
			wepKey = "WN"
		}
	}
	mk := mathKeyForWeapon(wepKey)
	pk := profKeyForWeapon(wepKey)

	wepe := 0
	wepInfinite := false
	wepName := wepKey
	if att != nil {
		if wep := att.Equipment["weapon"]; wep != nil {
			wepe = wep.Effect
			wepInfinite = wep.Stack < 0
			if wep.Name != "" {
				wepName = wep.Name
			}
		}
	}
	if opts.IsGunButt {
		wepe = 0
		wepInfinite = false
		wepKey = "WP"
		mk = "P"
		pk = "WP"
		wepName += "(枪托)"
	}

	// Stage 1: Collect flags & apply Proximity Three Drains (+ / * / -, 7m auto aura incl. nearby T13 fairies)
	var attWepFlags, attArmorFlags []string
	if att != nil {
		if opts.IsGunButt {
			// Gun-butt strips all firearm weapon attributes/flags; only accessory attributes apply
			attWepFlags = collectFlagsFromSlots(att.Equipment, []string{"accessory"})
		} else {
			attWepFlags = collectFlagsFromSlots(att.Equipment, []string{"weapon", "accessory"})
		}
		attArmorFlags = collectFlagsFromSlots(att.Equipment, []string{"body", "head", "arm", "foot"})
	}
	defWepFlags := collectFlagsFromSlots(target.Equipment, []string{"weapon", "accessory"})
	defArmorFlags := JudgeArmorFlagsForCounterplay(target.IsBot && target.NpcType == 92, target.Equipment)

	var auraMask uint8
	if att != nil {
		if JudgeDrainAuraActive(TorusDistSq(att.X, att.Y, target.X, target.Y, MapSize), DrainAuraRadiusM) {
			auraMask |= JudgeCollectDrainAuraMask(attWepFlags)
			auraMask |= JudgeCollectDrainAuraMask(attArmorFlags)
			auraMask |= JudgeCollectDrainAuraMask(defWepFlags)
			auraMask |= JudgeCollectDrainAuraMask(defArmorFlags)
		}
	}
	if z := w.zones[target.MapID]; z != nil && auraMask != (DrainBitSkill|DrainBitSoul|DrainBitMind) {
		var auraBuf [24]uint64
		for _, nid := range z.Grid.QueryRadiusInto(target.X, target.Y, DrainAuraRadiusM, auraBuf[:0]) {
			if nid == target.ID || (att != nil && nid == att.ID) {
				continue
			}
			carrier := w.actors[nid]
			if carrier == nil || !carrier.Alive || carrier.MapID != target.MapID {
				continue
			}
			if !JudgeDrainAuraActive(TorusDistSq(carrier.X, carrier.Y, target.X, target.Y, MapSize), DrainAuraRadiusM) {
				continue
			}
			cFlags := collectFlagsFromSlots(carrier.Equipment, []string{"weapon", "body", "head", "arm", "foot", "accessory"})
			auraMask |= JudgeCollectDrainAuraMask(cFlags)
			if auraMask == (DrainBitSkill | DrainBitSoul | DrainBitMind) {
				break
			}
		}
	}

	hasSkillDrain := (auraMask & DrainBitSkill) != 0
	hasSoulDrain := (auraMask & DrainBitSoul) != 0
	hasMindDrain := (auraMask & DrainBitMind) != 0

	if hasSkillDrain {
		out.SkillDrained = true
		out.Tags = append(out.Tags, "技抽")
	}
	if hasSoulDrain {
		out.SoulDrained = true
		attWepFlags = nil
		defWepFlags = nil
		out.Tags = append(out.Tags, "魂抽")
	}
	if hasMindDrain {
		out.MindDrained = true
		attArmorFlags = nil
		defArmorFlags = nil
		out.Tags = append(out.Tags, "心抽")
	}

	wepSkill := 20
	if att != nil {
		wepSkill = att.Proficiencies[pk]
		if wepSkill < 1 {
			wepSkill = 1
		}
		if hasSkillDrain {
			wepSkill = maxInt(1, int(math.Round(math.Sqrt(float64(wepSkill)))))
		}
		out.HitRatio = w.ComputeHitRatio(att, wepKey)
	} else {
		out.HitRatio = 1.0
	}

	// Stage 2: Impact ('N'), BaseAttack, BaseDefense & Core Physical Damage
	if hasFlagToken(attWepFlags, "N") && w.rng.Intn(100) < 20 {
		out.ImpactTriggered = true
		out.Tags = append(out.Tags, "冲击!")
	}

	baseAtt := 25.0
	if att != nil {
		baseAtt = w.computeBaseAttackForCombat(att, wepe, wepKey, opts.IsGunButt)
	}
	baseDef := w.computeBaseDefForCombat(target, out.ImpactTriggered)
	out.BaseAtt = baseAtt
	out.BaseDef = baseDef

	// Collect pre-armed skill bonuses and passive multipliers
	physMult := 1.0
	elemMult := 1.0
	finalMult := 1.0
	ignoreHalfDef := false
	ignoreAllDef := opts.HighExplosive
	forceClub1Crit := false
	extraBreakPasses := 0
	butcherWearHalf := false
	if opts.ArmedSkill != "" && att != nil {
		refundBurstSafe := func(pct int) {
			if opts.Burst != nil {
				if opts.Burst.RageRefunded {
					return
				}
				opts.Burst.RageRefunded = true
			}
			refundWeaponCFlagRage(att, pct)
		}
		switch opts.ArmedSkill {
		case "c1_stalk":
			forceClub1Crit = true
			refundBurstSafe(25)
			out.Tags = append(out.Tags, "偷袭")
		case "c1_bjack":
			forceClub1Crit = true
			spLost := maxInt(0, target.MaxSP-target.SP)
			opts.TrueDmg += spLost
			refundBurstSafe(85)
			out.Tags = append(out.Tags, "闷棍")
		case "c2_butcher":
			opts.TrueDmg += 30 + att.Level
			butcherWearHalf = true
			refundBurstSafe(5)
			out.Tags = append(out.Tags, "解牛")
		case "c2_raiding":
			finalMult *= 1.40
			ignoreHalfDef = true
			refundBurstSafe(70)
			out.Tags = append(out.Tags, "强袭")
		case "c3_potential":
			physMult *= 1.30
			refundBurstSafe(70)
			out.Tags = append(out.Tags, "潜能")
		case "c4_aiming":
			physMult *= 1.25
			refundBurstSafe(20)
			out.Tags = append(out.Tags, "瞄准")
		case "c4_roar":
			physMult *= 1.20
			elemMult *= 1.80
			extraBreakPasses += 2
			refundBurstSafe(75)
			out.Tags = append(out.Tags, "咆哮")
		case "c4_sniper":
			physMult *= 1.80
			if w.rng.Intn(100) < 90 {
				out.Pierced = true
				out.Tags = append(out.Tags, "穿杨贯穿!")
			}
			refundBurstSafe(95)
		case "c5_higheg":
			ignoreAllDef = true
			refundBurstSafe(40)
			out.Tags = append(out.Tags, "高能无视!")
		case "c5_double":
			out.Tags = append(out.Tags, "双响")
		case "c9_lb":
			physMult *= 2.0
			if (opts.Burst == nil || !opts.Burst.RageRefunded) && hasFlagToken(attWepFlags, "c") {
				att.Rage = minInt(255, att.Rage+6)
			}
			refundBurstSafe(40)
			out.Tags = append(out.Tags, "必杀×2")
		case "c9_heartfire":
			finalMult *= 2.0
			refundBurstSafe(60)
			out.Tags = append(out.Tags, "心火×2")
		case "c13_wingchun":
			finalMult *= 1.15
			opts.TrueDmg += maxInt(10, att.Proficiencies["WP"]/(4-clampInt(att.SkillLevel("c13_wingchun"), 0, 2)))
			refundBurstSafe(40)
			out.Tags = append(out.Tags, "乱击!")
		}
	}

	skillDmg := w.gd.CombatMath.SkillDmg[mk]
	if skillDmg <= 0 {
		skillDmg = 0.6
	}
	cycleNorm := w.weaponCycleNormForActor(att, wepKey)
	flucPct := w.gd.CombatMath.DmgFluc[mk]
	flucMaxAdd := 0
	if att != nil && actorHasSkill(att, "c2_intuit", 2) && wepKey == "WK" {
		_, fAdd, _, _ := calcClub2IntuitVars(att.SkillLevel("c2_intuit"))
		flucMaxAdd = fAdd
	}
	flucFactor := 1.0
	if flucPct > 0 || flucMaxAdd > 0 {
		minDelta := -flucPct
		maxDelta := flucPct + flucMaxAdd
		if att != nil && actorHasSkill(att, "c2_master", 2) && wepKey == "WK" && (att.IsBot || att.Level >= 15) {
			minDelta = 0 // c2_master 舞钢：浮动不取负值
		}
		if maxDelta < minDelta {
			maxDelta = minDelta
		}
		delta := float64(minDelta+w.rng.Intn(maxDelta-minDelta+1)) / 100.0
		flucFactor = 1.0 + delta
	}
	rollVariance := 0.60 + w.rng.Float64()*0.40
	if att != nil && actorHasSkill(att, "c2_master", 2) && wepKey == "WK" && (att.IsBot || att.Level >= 15) {
		if rollVariance < 1.0 {
			rollVariance = 1.0
		}
	}

	physF := (baseAtt / baseDef) * float64(wepSkill) * skillDmg * cycleNorm * flucFactor * rollVariance * opts.DmgMult * physMult

	if att != nil {
		// Club 1 c1_crit (猛击)
		if actorHasSkill(att, "c1_crit", 1) && wepKey == "WP" && (forceClub1Crit || w.rng.Intn(100) < 25) {
			clv := clampInt(att.SkillLevel("c1_crit"), 0, 2)
			attGain := []float64{0.20, 0.50, 0.80}[clv]
			stunT := []float64{1.0, 1.0, 2.0}[clv]
			physF *= (1.0 + attGain)
			if !isActorSuperArmored(target) {
				target.StunLeft = math.Max(target.StunLeft, stunT)
				out.Tags = append(out.Tags, fmt.Sprintf("猛击眩晕%.0fs!", stunT))
			} else {
				out.Tags = append(out.Tags, "霸体免疫!")
			}
		}
		// Club 2 c2_intuit crit
		if actorHasSkill(att, "c2_intuit", 2) && wepKey == "WK" {
			_, _, critPct, _ := calcClub2IntuitVars(att.SkillLevel("c2_intuit"))
			if critPct > 0 && w.rng.Intn(100) < critPct {
				physF *= 1.35
				out.Tags = append(out.Tags, "直感会心")
			}
		}
		// Club 3 c3_pitchpow + c3_numerous + c3_enchant explosion bonus
		if actorHasSkill(att, "c3_pitchpow", 3) && wepKey == "WC" {
			if lv3 := clampInt(att.SkillLevel("c3_pitchpow"), 0, 6); lv3 > 0 {
				physF *= (1.0 + 0.03*float64(lv3))
			}
			if !att.IsBot && w.isSkillActiveUnlocked(att, 3, "c3_numerous") && att.SkillUses["c3_enchant"] > 0 {
				bonus := 0.02 * float64(att.SkillUses["c3_enchant"])
				physF *= (1.0 + bonus)
				out.Tags = append(out.Tags, fmt.Sprintf("百出+%.0f%%", bonus*100))
			}
			if opts.EnchantBonusEx == "d" {
				physF *= 1.25
				out.Tags = append(out.Tags, "附魔爆裂!")
			}
		}
		// Club 4 c4_stable stationary 1.0s steady aim bonus
		if actorHasSkill(att, "c4_stable", 4) {
			if steadyPct := calcClub4SteadyPct(att); steadyPct > 0 {
				physF *= (1.0 + steadyPct)
				out.Tags = append(out.Tags, fmt.Sprintf("静息+%.0f%%", steadyPct*100))
			}
		}
		// Club 13 buff_duel (+25% WP/WN attack)
		if att.HasActiveBuff("buff_duel") && (wepKey == "WP" || wepKey == "WN") {
			physF *= 1.25
			out.Tags = append(out.Tags, "决战+25%")
		}
	}

	// Infinite durability melee ('WK'/'WP' with Stack == -1) trades durability for reduced damage
	if (wepKey == "WK" || wepKey == "WP") && wepInfinite && !opts.IsGunButt && att != nil && !att.IsBot {
		physF *= 0.75
	}

	// Legacy WJ / WF physical damage rules
	if wepKey == "WJ" && !opts.IsGunButt {
		wjBonus := float64(wepe)*2.0/3.0 + math.Min(10000.0, float64(target.MaxHP)/3.0)
		physF += wjBonus
	}
	if target != nil {
		defProf := w.weaponProfileForActor(target)
		if defProf.VulnMult > 1.0 {
			physF *= defProf.VulnMult
			if defProf.VulnMult >= 1.15 {
				out.Tags = append(out.Tags, "重武破绽")
			}
		}
	}
	if wepKey == "WF" {
		spFactor := opts.WfSpFactor
		if spFactor <= 0 {
			spFactor = 1.0
		}
		if !hasSoulDrain {
			physF += float64(wepe) * cycleNorm
		}
		physF *= spFactor
	}
	if burstStepMult != 1.0 {
		physF *= burstStepMult
	}

	// Stage 3: Physical Defense (overheat barrier B / A / single) vs Pierce ('n') / c4_sniper / c2_raiding / c5_higheg
	defKey := w.gd.CombatMath.DefKind[mk]
	barrierCap := 100.0
	if target.HasSkill("npc_bento_overheat_cap") || (target.IsBot && target.NPC != nil && w.resolveActorAIProfile(target).SpecialHook == "bento_overheat_cap_5pct") {
		barrierCap = 5.0
	}
	barrierHitRecorded := false
	barrierBrokenThisHit := false
	wasBarrierBroken := target.BarrierBroken
	rawHitForBarrier := math.Max(1.0, physF)
	hasPhysBarrier := hasFlagToken(defArmorFlags, "B")
	hasPhysPierce := hasFlagToken(attWepFlags, "n")
	if out.Pierced {
		// Already pierced via c4_sniper skips physical mitigation.
	} else if hasPhysBarrier {
		bRes := JudgeBarrierHit(BarrierInput{
			HasBarrier:    true,
			AlreadyBroken: wasBarrierBroken,
			CurHeatPct:    target.BarrierHeatPct,
			MaxCapPct:     barrierCap,
			RawDmg:        rawHitForBarrier,
			LastHitAgo:    target.BarrierLastHitAgo,
			HasPierce:     hasPhysPierce,
			HighExplosive: ignoreAllDef,
			RollPct:       w.rng.Float64() * 100.0,
		})
		target.BarrierHeatPct = bRes.NextHeatPct
		target.BarrierLastHitAgo = 0
		barrierHitRecorded = true
		if bRes.Broken && !wasBarrierBroken {
			target.BarrierBroken = true
			target.ShieldFlashLeft = 0.65
			extraBreakPasses++
			barrierBrokenThisHit = true
			out.Tags = append(out.Tags, "结界击穿!")
		}
		if bRes.Nullified {
			out.Nullified = true
			physF = 0
			target.ShieldFlashLeft = math.Max(target.ShieldFlashLeft, 0.35)
			out.Tags = append(out.Tags, "物抹消")
		} else if bRes.Pierced {
			out.Pierced = true
			if hasPhysPierce {
				out.Tags = append(out.Tags, "贯穿+25%")
			} else {
				out.Tags = append(out.Tags, "贯穿!")
			}
		} else if !ignoreAllDef && !ignoreHalfDef && (hasFlagToken(defArmorFlags, "A") || (defKey != "" && hasFlagToken(defArmorFlags, defKey))) && w.rng.Intn(100) < 90 {
			out.DefHalved = true
			physF *= 0.5
			out.Tags = append(out.Tags, "物减半")
		}
	} else if ignoreAllDef {
		// High-explosive bypasses non-barrier physical mitigation.
	} else if hasPhysPierce && w.rng.Intn(100) < 25 {
		out.Pierced = true
		out.Tags = append(out.Tags, "贯穿!")
	} else if !ignoreHalfDef && (hasFlagToken(defArmorFlags, "A") || (defKey != "" && hasFlagToken(defArmorFlags, defKey))) && w.rng.Intn(100) < 90 {
		out.DefHalved = true
		physF *= 0.5
		out.Tags = append(out.Tags, "物减半")
	}

	physDmg := int(math.Round(physF))
	if !out.Nullified && physDmg < 1 {
		physDmg = 1
	}
	if opts.TrueDmg > 0 {
		td := opts.TrueDmg
		if burstStepMult != 1.0 {
			td = maxInt(1, int(math.Round(float64(td)*burstStepMult)))
		}
		physDmg += td
	}
	out.PhysicalDmg = physDmg

	// Stage 4: Elemental Damage & Attr Defense vs Attr Pierce ('y')
	exFlagsSeen := make(map[string]bool)
	var activeEx []string
	for _, ex := range w.gd.CombatMath.ExAttack {
		if hasFlagToken(attWepFlags, ex) && !exFlagsSeen[ex] {
			exFlagsSeen[ex] = true
			activeEx = append(activeEx, ex)
		}
	}
	for _, r := range opts.ExtraEx {
		ex := string(r)
		if !exFlagsSeen[ex] && w.gd.CombatMath.ExBaseDmg[ex] > 0 {
			exFlagsSeen[ex] = true
			activeEx = append(activeEx, ex)
		}
	}
	if opts.EnchantBonusEx != "" && opts.EnchantBonusEx != "d" && !exFlagsSeen[opts.EnchantBonusEx] && w.gd.CombatMath.ExBaseDmg[opts.EnchantBonusEx] > 0 {
		exFlagsSeen[opts.EnchantBonusEx] = true
		activeEx = append(activeEx, opts.EnchantBonusEx)
	}

	elemSum := 0
	var logParts []string
	logParts = append(logParts, fmt.Sprintf("物理 %d", physDmg))

	if len(activeEx) > 0 {
		hasElemPierce := hasFlagToken(attWepFlags, "y")
		hasElemBarrier := hasFlagToken(defArmorFlags, "b")
		elemNullified := false
		if hasElemBarrier {
			bRes := JudgeBarrierHit(BarrierInput{
				HasBarrier:    true,
				AlreadyBroken: wasBarrierBroken,
				CurHeatPct:    target.BarrierHeatPct,
				MaxCapPct:     barrierCap,
				RawDmg:        float64(maxInt(1, len(activeEx)*150)),
				LastHitAgo:    target.BarrierLastHitAgo,
				HasPierce:     hasElemPierce,
				HighExplosive: ignoreAllDef,
				RollPct:       w.rng.Float64() * 100.0,
			})
			if !barrierHitRecorded {
				target.BarrierHeatPct = bRes.NextHeatPct
				target.BarrierLastHitAgo = 0
			} else if bRes.NextHeatPct > target.BarrierHeatPct {
				target.BarrierHeatPct = bRes.NextHeatPct
			}
			if bRes.Broken && !barrierBrokenThisHit && !wasBarrierBroken {
				target.BarrierBroken = true
				target.ShieldFlashLeft = 0.65
				extraBreakPasses++
				out.Tags = append(out.Tags, "结界击穿!")
			}
			if bRes.Nullified {
				elemNullified = true
				elemSum = len(activeEx)
				target.ShieldFlashLeft = math.Max(target.ShieldFlashLeft, 0.35)
				out.Tags = append(out.Tags, "属抹消")
				logParts = append(logParts, fmt.Sprintf("属性 %d(抹消)", elemSum))
			} else if bRes.Pierced {
				out.ExPierced = true
				if hasElemPierce {
					out.Tags = append(out.Tags, "属穿+25%")
				} else {
					out.Tags = append(out.Tags, "属穿!")
				}
			}
		} else if hasElemPierce && w.rng.Intn(100) < 25 {
			out.ExPierced = true
			out.Tags = append(out.Tags, "属穿!")
		}

		if !elemNullified {
			goodWepTarget := mk
			for _, ex := range activeEx {
				baseEx := float64(w.gd.CombatMath.ExBaseDmg[ex])
				wepDiv := w.gd.CombatMath.ExWepDmg[ex]
				skillDiv := w.gd.CombatMath.ExSkillDmg[ex]
				val := baseEx
				if wepDiv > 0 {
					val += float64(wepe) / float64(wepDiv)
				}
				if skillDiv > 0 {
					val += float64(wepSkill) / float64(skillDiv)
				}
				if gw, ok := w.gd.CombatMath.ExGoodWep[ex]; ok && gw == goodWepTarget {
					val *= 2.0
				}
				maxEx := w.gd.CombatMath.ExMaxDmg[ex]
				if maxEx > 0 && val > float64(maxEx) {
					val = float64(maxEx)
				}
				exFluc := w.gd.CombatMath.ExDmgFluc[ex]
				if exFluc > 0 {
					d := float64(w.rng.Intn(exFluc*2+1)-exFluc) / 100.0
					val *= 1.0 + d
				}
				if att != nil && actorHasSkill(att, "c3_enchant", 3) && wepKey == "WC" {
					if ek := weaponEnchantKeyForEx(ex); ek != "" && att.EnchantStacks[ek] > 0 {
						val *= 1.0 + float64(att.EnchantStacks[ek])/100.0
					}
				}
				val *= elemMult * burstStepMult
				infCode := w.gd.CombatMath.ExInf[ex]
				if infCode != "" && strings.Contains(target.Ailments, infCode) {
					if pMult := w.gd.CombatMath.ExInfPunish[ex]; pMult > 0 {
						val *= pMult
					}
				}
				blockedByDef := false
				exDefKey := w.gd.CombatMath.ExDefKind[ex]
				if !out.ExPierced && !ignoreAllDef && (hasFlagToken(defArmorFlags, "a") || (exDefKey != "" && hasFlagToken(defArmorFlags, exDefKey))) && w.rng.Intn(100) < 90 {
					val *= 0.5
					blockedByDef = true
				}
				ed := maxInt(1, int(math.Round(val)))
				elemSum += ed

				// Inflict permanent ailment if not blocked by attr def
				if infCode != "" && !blockedByDef {
					baseR := float64(w.gd.CombatMath.ExInfR[ex])
					skR := w.gd.CombatMath.ExSkillInfR[ex]
					maxR := float64(w.gd.CombatMath.ExMaxInfR[ex])
					if maxR <= 0 {
						maxR = 60
					}
					chance := math.Min(maxR, baseR+float64(wepSkill)*skR)
					if opts.EnchantBonusEx == ex {
						chance = math.Max(chance, 65)
					}
					if w.rng.Float64()*100.0 < chance {
						if nextAil, added := appendUniqueAilment(target.Ailments, infCode); added {
							target.Ailments = nextAil
							out.InflictedAilments = append(out.InflictedAilments, infCode)
							if aname, ok := ailmentNames[infCode]; ok {
								out.Tags = append(out.Tags, aname+"!")
							}
						}
					}
				}
			}
			logParts = append(logParts, fmt.Sprintf("属性 %d", elemSum))
		}
	}
	if att != nil && att.HasActiveBuff("buff_annihil") && (att.IsBot || wepKey == "WK") {
		annihilElem := maxInt(8, int(math.Round(baseAtt*0.35*burstStepMult)))
		elemSum += annihilElem
		logParts = append(logParts, fmt.Sprintf("歼灭斩伤 %d", annihilElem))
	}
	// Club 8 c8_expert (+10..50% elem dmg) & c8_infilt (extra poison hits + inflict)
	if att != nil && elemSum > 0 && actorHasSkill(att, "c8_expert", 8) {
		bonus := JudgeC8ExpertBonus(att.SkillLevel("c8_expert"))
		elemSum = maxInt(1, int(math.Round(float64(elemSum)*(1.0+bonus))))
		out.Tags = append(out.Tags, fmt.Sprintf("特攻+%.0f%%", bonus*100))
	}
	if att != nil && actorHasSkill(att, "c8_infilt", 8) {
		extraHits, poisonPct := JudgeC8InfiltProc(att.SkillLevel("c8_infilt"))
		if extraHits > 0 {
			elemSum += extraHits * maxInt(12, int(baseAtt*0.18))
			if w.rng.Intn(100) < poisonPct {
				if nextAil, added := appendUniqueAilment(target.Ailments, "p"); added {
					target.Ailments = nextAil
					out.InflictedAilments = append(out.InflictedAilments, "p")
					out.Tags = append(out.Tags, "渗透剧毒!")
				}
			}
		}
	}
	out.ElemDmg = elemSum
	if !opts.SkipMiniBlastVFX && !out.SoulDrained && elemSum > 0 && hasFlagToken(activeEx, "d") {
		out.MiniBlastTriggered = true
	}

	// Stage 5: Final Damage, Skill Multipliers, Damage Control ('h'), c3_offset & c4_headshot
	finalF := float64(physDmg+elemSum) * finalMult
	if att != nil {
		if opts.StealthBlastBonus > 0 {
			finalF *= 1.0 + opts.StealthBlastBonus
			out.Tags = append(out.Tags, fmt.Sprintf("潜行奇袭+%.0f%%", opts.StealthBlastBonus*100))
		}
		if actorHasSkill(att, "c3_hawkeye", 3) && wepKey == "WC" && (att.IsBot || att.Level >= 9) && opts.DistM >= 5.0 {
			finalF *= 1.15
			out.Tags = append(out.Tags, "枭眼+15%")
		}
		if actorHasSkill(att, "c4_break", 4) && (wepKey == "WG" || wepKey == "WJ") {
			if blv := clampInt(att.SkillLevel("c4_break"), 0, 3); blv > 0 && len(target.Injuries) > 0 {
				infGain := float64(len(target.Injuries)*[]int{0, 10, 20, 30}[blv]) / 100.0
				finalF *= 1.0 + infGain
				out.Tags = append(out.Tags, fmt.Sprintf("破甲+%.0f%%", infGain*100))
			}
		}
		if att.HasActiveBuff("buff_annihil") && w.rng.Intn(100) < 20 {
			finalF *= 2.0
			out.Tags = append(out.Tags, "歼灭×2!")
		}
		if actorHasSkill(att, "c10_insight", 10) {
			insMult, _ := JudgeC10InsightBonus(att.SkillLevel("c10_insight"), att.Proficiencies[wepKey], target.Proficiencies[w.equippedWeaponKey(target)])
			if insMult > 1.0 {
				finalF *= insMult
				out.Tags = append(out.Tags, fmt.Sprintf("洞察+%.0f%%", (insMult-1.0)*100))
			}
		}
	}
	if !ignoreAllDef && target.HasSkill("npc_red_match_shield") {
		matchMult := JudgeRedMatchShieldMult(w.equippedWeaponKey(target), wepKey)
		if matchMult < 1.0 {
			finalF *= matchMult
			target.ShieldFlashLeft = 0.55
			out.Tags = append(out.Tags, "护盾抗性-80%")
		}
	}
	if !ignoreAllDef && actorHasSkill(target, "c1_veteran", 1) && (target.IsBot || target.Level >= 18) {
		choice := target.SkillChoice("c1_veteran", "WD")
		if choice == pk || choice == wepKey {
			finalF *= 0.70
			out.Tags = append(out.Tags, "百战-30%")
		}
	}
	finalDmg := int(math.Round(finalF))
	if finalDmg < 1 {
		finalDmg = 1
	}

	// Club 7 c7_shield / buff_shield energy shield absorption (depleted 2x by electric 'e')
	if target.Skills != nil && target.Skills.ShieldHP > 0 {
		hasElec := hasFlagToken(activeEx, "e")
		absorbed, remShield, remDmg := JudgeShieldAbsorb(target.Skills.ShieldHP, finalDmg, hasElec)
		target.Skills.ShieldHP = remShield
		finalDmg = maxInt(0, remDmg)
		target.ShieldFlashLeft = 0.5
		if absorbed > 0 {
			out.Tags = append(out.Tags, fmt.Sprintf("护盾-%d", absorbed))
			logParts = append(logParts, fmt.Sprintf("护盾吸收 %d (余 %d)", absorbed, remShield))
		}
		if remShield == 0 {
			if inst, ok := target.Skills.Entries["buff_shield"]; ok {
				inst.Active = false
			}
			out.Tags = append(out.Tags, "护盾破裂!")
		}
	}

	// Damage Control ('h') applies even against c5_higheg unless both physical & elemental pierce succeeded.
	if hasFlagToken(defArmorFlags, "h") && finalDmg >= 1950 && !(out.Pierced && out.ExPierced) {
		roll := w.rng.Intn(100)
		if att != nil && !att.IsBot && att.HasSkill("title_dice_sight") {
			w.pushLog(att.ID, "system", FormatTitleDiceLog("伤害制御", roll, 90))
		}
		if roll < 90 {
			finalDmg = 1950 + w.rng.Intn(100)
			out.DamageControlled = true
			target.ShieldFlashLeft = 0.65
			out.Tags = append(out.Tags, "伤害制御!")
			logParts = append(logParts, fmt.Sprintf("伤害制御->%d", finalDmg))
		}
	}

	// Club 3 c3_offset (对撞) damage block on being hit while holding WC
	if !ignoreAllDef && actorHasSkill(target, "c3_offset", 3) && (target.IsBot || target.Level >= 13) && target.SkillChoice("c3_offset", "on") != "off" && w.equippedWeaponKey(target) == "WC" {
		if twep := target.Equipment["weapon"]; twep != nil && twep.Effect > 0 {
			chancePct := math.Min(70.0, float64(target.Proficiencies["WC"])*0.1)
			if w.rng.Float64()*100.0 < chancePct {
				block := minInt(3000, int(math.Round(math.Sqrt(float64(twep.Effect))*10.0)))
				if block > 0 {
					finalDmg = maxInt(1, finalDmg-block)
					twep.Effect = maxInt(1, (twep.Effect*97)/100)
					target.ShieldFlashLeft = 0.55
					out.Tags = append(out.Tags, fmt.Sprintf("对撞抵挡-%d", block))
				}
			}
		}
	}

	// Club 4 c4_headshot (爆头)
	if att != nil && actorHasSkill(att, "c4_headshot", 4) && (wepKey == "WG" || wepKey == "WJ") && (att.IsBot || w.isSkillActiveUnlocked(att, 4, "c4_headshot")) {
		if finalDmg > int(float64(target.HP)*0.85) {
			if target.Tier == "boss" {
				extra := maxInt(1, (target.MaxHP*20)/100)
				finalDmg += extra
				out.Tags = append(out.Tags, fmt.Sprintf("爆头重创+%d!", extra))
			} else {
				finalDmg = maxInt(finalDmg, target.HP)
				out.Tags = append(out.Tags, "爆头秒杀!")
			}
		}
	}
	out.FinalDmg = finalDmg
	burstSuffix := ""
	if opts.Burst != nil && opts.Burst.MaxHits > 1 {
		out.BurstTotalDmg = opts.Burst.RecordDamage(target.ID, finalDmg)
		if out.BurstHitNum >= 2 {
			burstSuffix = fmt.Sprintf("｜连击实中 %d/%d 段，本轮累计 %d 伤害（总倍率 ×%.1f）",
				out.BurstHitNum, out.BurstMaxHits, out.BurstTotalDmg, out.BurstCumMult)
		}
	}

	// Apply HP damage, Rage gain, Club 1 SP burn, Club 9 Iceheart purify
	prevTargetHP := target.HP
	target.HP -= finalDmg
	rageGain := 10 + minInt(25, finalDmg/40)
	if actorHasSkill(target, "c1_burnsp", 1) && (target.IsBot || target.Level >= 6) {
		rageGain += 1 + w.rng.Intn(2) // c1_burnsp extra rage on hit
	}
	target.Rage = minInt(255, target.Rage+rageGain)
	if att != nil && !att.IsBot && finalDmg > 0 {
		attRage := 2
		if hasFlagToken(attWepFlags, "c") {
			attRage += 1 + w.rng.Intn(2)
		}
		att.Rage = minInt(255, att.Rage+attRage)
		if actorHasSkill(att, "c1_burnsp", 1) && att.Level >= 6 && wepKey == "WP" {
			burn := maxInt(1, int(math.Round(float64(finalDmg)*0.33)))
			target.SP = maxInt(1, target.SP-burn)
		}
	}
	if att != nil && att.Alive && target.Alive && target.HP > 0 && finalDmg > 0 {
		// Club 13 c13_quick follow-up strike (WN/WP, non-recursive)
		if opts.Burst == nil && (wepKey == "WN" || wepKey == "WP") && actorHasSkill(att, "c13_quick", 13) {
			qChance := JudgeC13QuickChance(att.SkillLevel("c13_quick"), opts.ArmedSkill == "c13_wingchun", att.HasActiveBuff("buff_duel"))
			if w.rng.Intn(100) < qChance {
				bonusHit := maxInt(1, finalDmg/2)
				target.HP = maxInt(0, target.HP-bonusHit)
				out.FinalDmg += bonusHit
				out.Tags = append(out.Tags, fmt.Sprintf("快拳追击+%d!", bonusHit))
			}
		}
		// NPC-exclusive npc_mina_disarm_steal: knock 1 non-cursed bag item to ground (12s CD)
		if att.HasSkill("npc_mina_disarm_steal") && att.SkillCDLeft("npc_mina_disarm_steal") == 0 && w.rng.Intn(100) < 25 {
			if tz := w.zones[target.MapID]; tz != nil && len(target.Inventory) > 0 {
				for bi, bit := range target.Inventory {
					if bit.Name != "" && !hasFlagToken(bit.Flags, "V") {
						dropped := bit.Clone()
						w.addGroundItemLocked(tz, &GroundItem{ID: w.allocID(), Item: dropped, X: target.X, Y: target.Y, Tier: "ground"})
						target.Inventory = append(target.Inventory[:bi], target.Inventory[bi+1:]...)
						if inst, ok := att.Skills.Entries["npc_mina_disarm_steal"]; ok {
							inst.CDLeft = 12.0
						}
						out.Tags = append(out.Tags, fmt.Sprintf("缴械「%s」!", dropped.Name))
						if !target.IsBot {
							w.pushLog(target.ID, "combat", fmt.Sprintf("「%s」发动【电掣缴械】，击落了你的「%s」！", att.Name, dropped.Name))
						}
						break
					}
				}
			}
		}
	}
	if target.Alive && target.HP > 0 && actorHasSkill(target, "c9_iceheart", 9) && (target.IsBot || target.Level >= 7) && target.IceheartCDLeft == 0 {
		if target.Injuries != "" {
			target.Injuries = target.Injuries[1:]
			target.IceheartCDLeft = 2.0
			target.Rage = minInt(255, target.Rage+40)
			out.Tags = append(out.Tags, "冰心+40怒")
		} else if target.Ailments != "" {
			target.Ailments = target.Ailments[1:]
			target.IceheartCDLeft = 2.0
			target.Rage = minInt(255, target.Rage+40)
			out.Tags = append(out.Tags, "冰心+40怒")
		}
	}
	if att != nil && att.Player != nil {
		att.Player.DamageDealt += finalDmg
		// Achievement 502: deal >= 7230 damage using 翼人的羽毛
		if wepName == "翼人的羽毛" && finalDmg >= 7230 {
			w.emitGameEventLocked(GameEvent{Type: GameEventAchievementHint, UserID: att.Player.UserID, ActorID: att.ID, Name: att.Name, AchievementID: 502})
		}
		// Achievement 503: hit same target >= 64 times consecutively wearing 【智代专用熊装】
		if body := att.Equipment["body"]; body != nil && body.Name == "【智代专用熊装】" {
			if att.Player.LastBearTargetID == target.ID {
				att.Player.BearStreak++
			} else {
				att.Player.LastBearTargetID = target.ID
				att.Player.BearStreak = 1
			}
			if att.Player.BearStreak >= 64 {
				w.emitGameEventLocked(GameEvent{Type: GameEventAchievementHint, UserID: att.Player.UserID, ActorID: att.ID, Name: att.Name, AchievementID: 503})
			}
		} else {
			att.Player.LastBearTargetID = 0
			att.Player.BearStreak = 0
		}
		// Achievement 505: one-shot kill 守卫者 静流
		if target.IsBot && target.Name == "守卫者 静流" && prevTargetHP == target.MaxHP && finalDmg >= target.MaxHP {
			w.emitGameEventLocked(GameEvent{Type: GameEventAchievementHint, UserID: att.Player.UserID, ActorID: att.ID, Name: att.Name, AchievementID: 505})
		}
	}
	if target.Player != nil {
		target.Player.DamageTaken += finalDmg
		// Achievement 205: take >= 1,000,000 single-hit damage
		if finalDmg >= 1000000 {
			w.emitGameEventLocked(GameEvent{Type: GameEventAchievementHint, UserID: target.Player.UserID, ActorID: target.ID, Name: target.Name, AchievementID: 205})
		}
	}
	w.markCombatBossBGM(att, target)
	w.provokeNpcLocked(target, att)

	// Stage 6: High-Damage Recoil (>= 1000) & HP Control ('H') & c9_iceheart (-80%)
	if att != nil && att.Alive && finalDmg >= 1000 && !opts.IsGunButt {
		recoil := 0
		switch {
		case finalDmg >= 5000:
			recoil = (att.HP * 4) / 5
		case finalDmg >= 2000:
			recoil = (att.HP * 2) / 3
		default:
			recoil = att.HP / 2
		}
		if recoil < 1 {
			recoil = 1
		}
		if hasFlagToken(attArmorFlags, "H") {
			recoil = maxInt(1, recoil/10)
			att.RecoilFXKind = "recoil_light"
			att.RecoilFXLeft = 0.45
			out.Tags = append(out.Tags, "HP制御")
		} else if actorHasSkill(att, "c9_iceheart", 9) && (att.IsBot || att.Level >= 7) && wepKey == "WF" {
			recoil = maxInt(1, (recoil*20)/100)
			att.RecoilFXKind = "recoil_light"
			att.RecoilFXLeft = 0.45
			out.Tags = append(out.Tags, "冰心减反")
		} else {
			att.RecoilFXKind = "recoil_heavy"
			att.RecoilFXLeft = 0.55
			out.Tags = append(out.Tags, "反噬!")
		}
		out.RecoilDmg = recoil
		att.HP = maxInt(1, att.HP-recoil)
		logParts = append(logParts, fmt.Sprintf("反噬 -%d", recoil))
	}

	// Stage 7: Armor Durability -> Part Injury ('h/b/a/f') & Melee Durability on Hit Only
	infRate := 20
	switch wepKey {
	case "WK":
		infRate = 30
	case "WP":
		infRate = 35
	case "WN":
		infRate = 18
	case "WC", "WD":
		infRate = 25
	}
	armorPasses := 1 + extraBreakPasses
	if att != nil && actorHasSkill(att, "c4_break", 4) && (wepKey == "WG" || wepKey == "WJ") {
		if blv := clampInt(att.SkillLevel("c4_break"), 0, 3); blv > 0 {
			infRate += []int{0, 50, 100, 150}[blv]
			armorPasses += []int{0, 1, 2, 4}[blv]
		}
	}
	for pass := 0; pass < armorPasses; pass++ {
		if w.rng.Intn(100) < infRate {
			parts := []string{"b", "h", "a", "f"}
			part := parts[w.rng.Intn(len(parts))]
			slot := injuryPartToSlot(part)
			arm := target.Equipment[slot]
			if arm != nil && arm.Name != "" {
				if arm.Stack > 0 {
					arm.Stack--
					out.ArmorDamagedSlot = slot
					if arm.Stack == 0 {
						out.ArmorBrokenName = arm.Name
						delete(target.Equipment, slot)
						if !target.IsBot {
							w.pushLog(target.ID, "combat", fmt.Sprintf("防具「%s」在战斗中耐久耗尽损坏！", out.ArmorBrokenName))
						}
						if !strings.Contains(target.Injuries, part) {
							target.Injuries += part
							out.InflictedInjury = part
						}
					}
				} else {
					out.ArmorDamagedSlot = slot
				}
			} else if !strings.Contains(target.Injuries, part) {
				target.Injuries += part
				out.InflictedInjury = part
				if pname, ok := injuryNames[part]; ok {
					out.Tags = append(out.Tags, pname+"伤!")
				}
			}
		}
	}

	// Melee weapon durability loss strictly on HIT (never on empty swing)
	if opts.AllowMeleeWear && att != nil && (wepKey == "WK" || wepKey == "WP") && !opts.IsGunButt {
		if wep := att.Equipment["weapon"]; wep != nil && wep.Stack > 0 {
			wearRate := 40
			if wepKey == "WK" {
				wearRate = 50
			} else if wepKey == "WP" {
				wearRate = 35
			}
			if butcherWearHalf {
				wearRate = wearRate / 2
			}
			if w.rng.Intn(100) < wearRate {
				wep.Stack--
				if wep.Stack == 0 {
					brokenName := wep.Name
					out.WeaponBroken = true
					att.Equipment["weapon"] = w.gd.NewUnarmedWeapon()
					if !att.IsBot {
						w.pushLog(att.ID, "combat", fmt.Sprintf("你的武器「%s」耐久耗尽损毁，已切换为空手状态！", brokenName))
					}
				}
			}
		}
	}

	// Stage 8: Proficiency on hit (+1), 1.5s Throttled Hit EXP & Level-Up, Floating Combat Text, Detailed $log & Corpse Drops
	if att != nil && !att.IsBot && finalDmg > 0 {
		if att.Proficiencies == nil {
			att.Proficiencies = make(map[string]int)
		}
		att.Proficiencies[pk]++

		if att.HitExpAt == nil {
			att.HitExpAt = make(map[uint64]float64)
		}
		lastExpAt, seenTarget := att.HitExpAt[target.ID]
		if !seenTarget || w.SimTimeSec-lastExpAt >= 1.5 {
			att.HitExpAt[target.ID] = w.SimTimeSec
			expUp := calcLegacyHitExp(att.Level, target.Level)
			att.Exp += expUp
			w.checkLevelUpLocked(att)
		}
	}

	srcName := opts.SourceLabel
	if srcName == "" {
		srcName = wepName
	}
	tagStr := ""
	if len(out.Tags) > 0 {
		tagStr = " [" + strings.Join(out.Tags, "·") + "]"
	}
	out.SummaryLog = fmt.Sprintf("[%s] 对 %s 造成 %d 伤害（%s）%s%s", srcName, target.Name, finalDmg, strings.Join(logParts, " + "), tagStr, burstSuffix)

	if att != nil && !att.IsBot {
		w.pushLog(att.ID, "combat", out.SummaryLog)
	}
	if !target.IsBot {
		attName := "战场环境"
		if att != nil {
			attName = att.Name
		}
		w.pushLog(target.ID, "combat", fmt.Sprintf("受到 %s [%s] %d 伤害（%s）%s%s", attName, srcName, finalDmg, strings.Join(logParts, " + "), tagStr, burstSuffix))
	}

	if z := w.zones[target.MapID]; z != nil {
		col := "phys"
		switch {
		case out.DamageControlled:
			col = "shield"
		case out.Pierced || out.ExPierced || finalDmg >= 500:
			col = "crit"
		case elemSum > physDmg:
			col = "elem"
		}
		z.Floats = append(z.Floats, CombatFloat{
			ID:    w.allocID(),
			X:     target.X,
			Y:     WrapCoord(target.Y-0.4, MapSize),
			Text:  fmt.Sprintf("-%d", finalDmg),
			Color: col,
			Tags:  append([]string(nil), out.Tags...),
			TTL:   1.0,
		})
		if out.MiniBlastTriggered {
			var ownerID uint64
			if att != nil {
				ownerID = att.ID
			}
			z.Slashes = append(z.Slashes, SlashFX{
				ID: w.allocID(), OwnerID: ownerID, Kind: "mini_explosion",
				Elem: "d", Color: "#f97316",
				X: target.X, Y: target.Y, RadiusM: 0.85, ArcDeg: 360, TTL: 0.28,
			})
			z.SoundPings = append(z.SoundPings, SoundPing{
				ID: w.allocID(), Kind: "explosion", X: target.X, Y: target.Y, TTL: 1.5,
			})
		}
		if out.RecoilDmg > 0 && att != nil && att.MapID == z.Meta.ID {
			z.Floats = append(z.Floats, CombatFloat{
				ID:    w.allocID(),
				X:     att.X,
				Y:     WrapCoord(att.Y-0.4, MapSize),
				Text:  fmt.Sprintf("反噬 -%d", out.RecoilDmg),
				Color: "recoil",
				TTL:   1.05,
			})
		}
	}

	w.checkDamageRecordLocked(att, target, finalDmg)

	if target.HP > 0 {
		isCritExchange := out.Pierced || out.ExPierced || out.ImpactTriggered || finalDmg >= 500 || opts.ArmedSkill != ""
		if att != nil && att.IsBot {
			w.triggerNpcAttackSpeechLocked(att, target, isCritExchange)
		}
		if target.IsBot {
			w.triggerNpcDefendSpeechLocked(att, target)
		}
	}

	if target.HP <= 0 {
		var deathCode, msg, killLog string
		if att != nil {
			switch wepKey {
			case "WN":
				deathCode = "death20"
				msg = fmt.Sprintf("【击杀播报】%s 被 %s 用空手击飞！（造成 %d 伤害）", target.Name, att.Name, finalDmg)
			case "WP":
				deathCode = "death21"
				msg = fmt.Sprintf("【击杀播报】%s 被 %s 使用 [%s] 殴打致死！（造成 %d 伤害）", target.Name, att.Name, srcName, finalDmg)
			case "WK":
				deathCode = "death22"
				msg = fmt.Sprintf("【击杀播报】%s 被 %s 使用 [%s] 斩杀！（造成 %d 伤害）", target.Name, att.Name, srcName, finalDmg)
			case "WG", "WJ":
				deathCode = "death23"
				msg = fmt.Sprintf("【击杀播报】%s 被 %s 使用 [%s] 射杀！（造成 %d 伤害）", target.Name, att.Name, srcName, finalDmg)
			case "WC":
				deathCode = "death24"
				msg = fmt.Sprintf("【击杀播报】%s 被 %s 投掷 [%s] 致死！（造成 %d 伤害）", target.Name, att.Name, srcName, finalDmg)
			case "WD":
				deathCode = "death25"
				msg = fmt.Sprintf("【击杀播报】%s 被 %s 埋设 [%s] 伏击炸死！（造成 %d 伤害）", target.Name, att.Name, srcName, finalDmg)
			case "WF":
				deathCode = "death29"
				msg = fmt.Sprintf("【击杀播报】%s 被 %s 发动 [%s] 以灵力杀死！（造成 %d 伤害）", target.Name, att.Name, srcName, finalDmg)
			default:
				deathCode = "death28"
				msg = fmt.Sprintf("【击杀播报】%s 被 %s 使用 [%s] 击杀！（造成 %d 伤害）", target.Name, att.Name, srcName, finalDmg)
			}
			if !att.IsBot {
				if actorHasSkill(att, "c4_loot", 4) && att.Level >= 8 {
					gold := att.Level * 2
					att.Money += gold
					killLog = fmt.Sprintf("击败 %s！（[%s] 最终 %d 伤害，「掠夺」额外获得 +%d 金钱｜战利品与金钱已留在尸体上）", target.Name, srcName, finalDmg, gold)
				} else {
					killLog = fmt.Sprintf("击败 %s！（[%s] 最终 %d 伤害｜战利品与金钱已留在尸体上）", target.Name, srcName, finalDmg)
				}
			}
		} else {
			deathCode = "death13"
		}
		// Only grant kill credit when target doesn't evolve; preserve Club 4 gold rollback on evolution.
		if target.IsBot && att != nil && !att.IsBot && actorHasSkill(att, "c4_loot", 4) && att.Level >= 8 && target.NpcType == 14 && !target.Evolved {
			att.Money = maxInt(0, att.Money-att.Level*2)
		}
		w.resolveActorFatalLocked(ActorFatalRequest{
			Target:       target,
			Killer:       att,
			Cause:        "combat",
			DeathCode:    deathCode,
			NewsBody:     msg,
			NoKillerNews: fmt.Sprintf("【阵亡播报】%s 因意外事故倒在了战场中。", target.Name),
			KillLogText:  killLog,
			VictimLog:    "你在战场上阵亡了！请返回大厅查看战绩或重新登记参战。",
			GrantKill:    att != nil,
		})
	}

	return out
}

func (w *SimWorld) recordPlayerPvPKillLocked(killer *Actor) {
	if w == nil || killer == nil || killer.IsBot || killer.Player == nil {
		return
	}
	killer.Player.PlayerKills++
	if killer.Player.PlayerKills > w.Match.TopPlayerKills {
		w.Match.TopPlayerKills = killer.Player.PlayerKills
		w.Match.TopPlayerKiller = killer.Name
	}
}

func (w *SimWorld) recordRedDefeatLocked(killer *Actor, target *Actor) {
	if w == nil || killer == nil || killer.IsBot || target == nil || !target.IsBot {
		return
	}
	if !strings.Contains(target.Name, "红暮") {
		return
	}
	zoneName := ""
	if z := w.zones[target.MapID]; z != nil {
		zoneName = strings.TrimSpace(z.Meta.Name)
	}
	if zoneName == "" {
		zoneName = "无月之影"
	}
	w.Match.RedDefeated = true
	w.Match.RedDefeatedBy = killer.Name
	w.Match.RedDefeatedTarget = target.Name
	w.Match.RedDefeatedMap = zoneName
}

func (w *SimWorld) spawnCorpseLocked(target *Actor) {
	if target == nil {
		return
	}
	z := w.zones[target.MapID]
	if z == nil {
		return
	}
	cid := w.allocID()
	money := maxInt(0, target.Money)
	var drops []config.ItemSpec
	for _, slot := range []string{"weapon", "offhand", "body", "head", "arm", "foot", "accessory"} {
		if eq := target.Equipment[slot]; eq != nil {
			if (slot == "weapon" || slot == "offhand") && eq.Kind == "WN" {
				continue
			}
			if cp := cloneValidItem(eq); cp != nil {
				drops = append(drops, *cp)
			}
		}
	}
	for i := range target.Inventory {
		if cp := cloneValidItem(&target.Inventory[i]); cp != nil {
			drops = append(drops, *cp)
		}
	}
	const CorpseTTLSec = 180.0
	if money > 0 || len(drops) > 0 {
		z.Corpses[cid] = &Corpse{
			ID:      cid,
			Name:    target.Name,
			Avatar:  target.Avatar,
			NpcType: target.NpcType,
			X:       target.X,
			Y:       target.Y,
			TTL:     CorpseTTLSec,
			Money:   money,
			Items:   drops,
		}
	}
}

func toCombatFloatViews(floats []CombatFloat) []protocol.CombatFloatView {
	if len(floats) == 0 {
		return nil
	}
	out := make([]protocol.CombatFloatView, 0, len(floats))
	for _, f := range floats {
		out = append(out, protocol.CombatFloatView{
			ID:    f.ID,
			X:     f.X,
			Y:     f.Y,
			Text:  f.Text,
			Color: f.Color,
			Tags:  append([]string(nil), f.Tags...),
			TTL:   f.TTL,
		})
	}
	return out
}
