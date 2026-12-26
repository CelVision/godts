package engine

import (
	"fmt"
	"math"
	"sort"

	"dts2d/internal/config"
)

func (w *SimWorld) spendAttackStaminaLocked(a *Actor, wepKey string, prof config.WeaponActionSpec, matched bool) (fatigueMult float64, wfSpFactor float64) {
	fatigueMult = 1.0
	wfSpFactor = 1.0
	if a == nil {
		return fatigueMult, wfSpFactor
	}
	if wepKey == "WF" {
		if a.IsBot {
			return 1.0, 0.5
		}
		wepe := 0
		if wep := a.Equipment["weapon"]; wep != nil {
			wepe = wep.Effect
		}
		if wepe <= 0 {
			wepe = 50
		}
		ratio := 0.25
		if matched && actorHasSkill(a, "c9_spirit", 9) {
			spiritLv := clampInt(a.SkillLevel("c9_spirit"), 0, 3)
			spLoss := []float64{0.40, 0.50, 0.60, 0.70}[spiritLv]
			ratio *= (1.0 - spLoss)
		}
		spMax := maxInt(1, int(math.Round(float64(wepe)*ratio)))
		avail := maxInt(0, a.SP-1)
		paid := minInt(avail, spMax)
		a.SP -= paid
		return 1.0, 0.5 + 0.5*(float64(paid)/float64(spMax))
	}
	cost := prof.StaminaCost
	if !a.IsBot && cost > 0 {
		if a.SP >= cost {
			a.SP -= cost
		} else {
			a.SP = 0
			fatigueMult = 0.55
		}
	}
	return fatigueMult, wfSpFactor
}

func (w *SimWorld) prepareMultiHitBurstLocked(a *Actor, wepKey string, postInitialStackCap int) (*BurstTracker, int) {
	if a == nil || a.PendingBurstHits > 0 {
		return nil, 0
	}
	wep := a.Equipment["weapon"]
	if wep == nil || !hasFlagToken(wep.Flags, "r") {
		return nil, 0
	}
	pk := profKeyForWeapon(wepKey)
	skill := a.Proficiencies[pk]
	total := 2 + skill/200
	if total > 6 {
		total = 6
	}
	extra := total - 1
	if (wepKey == "WG" || wepKey == "WJ") && extra > a.MagAmmo {
		extra = a.MagAmmo
	}
	if wepKey == "WB" && wep.Stack >= 0 && extra > a.MagAmmo {
		extra = a.MagAmmo
	}
	if (wepKey == "WF" || wepKey == "WC") && wep.Stack > 0 && extra > postInitialStackCap {
		extra = postInitialStackCap
	}
	if extra <= 0 {
		return nil, 0
	}
	return &BurstTracker{ID: w.allocID(), MaxHits: 1 + extra}, extra
}

func (w *SimWorld) queueMultiHitFollowupsLocked(a *Actor, wepKey string, burst *BurstTracker, extra int, armedSkill string, fatigueMult, wfSpFactor float64) {
	if a == nil || a.PendingBurstHits > 0 || burst == nil || extra <= 0 {
		return
	}
	prof := w.weaponProfileForActor(a)
	interval := prof.BurstIntervalSec
	if interval <= 0 {
		interval = 0.08
	}
	a.PendingBurstHits = extra
	a.BurstTimer = interval
	a.BurstAimYaw = a.AimYaw
	a.BurstWepKey = wepKey
	a.BurstDelivery = prof.Delivery
	a.BurstWepClass = prof.WeaponClass
	a.BurstRangeM = a.AimDistM
	a.BurstArmedSkill = armedSkill
	a.BurstTracker = burst
	a.BurstWaveSeq = 0
	a.BurstFatigueMult = fatigueMult
	a.BurstWfSpFactor = wfSpFactor
}

func (w *SimWorld) gunSkillModifiersLocked(a *Actor, armedSkill string) (spreadMult, rangeBonus, speedMult float64, pierceObs bool, pierceTargets int) {
	spreadMult = 1.0
	speedMult = 1.0
	if a != nil && actorHasSkill(a, "c4_stable", 4) {
		if slv := clampInt(a.SkillLevels["c4_stable"], 0, 6); slv > 0 {
			spreadMult = 1.0 - 0.5*(float64(slv)/6.0)
			rangeBonus += 0.3 * float64(slv)
		}
	}
	switch armedSkill {
	case "c4_aiming":
		spreadMult = 0
		speedMult = 1.35
	case "c4_sniper":
		spreadMult = 0
		rangeBonus += 4.0
		speedMult = 1.8
		pierceObs = true
		pierceTargets = 3
	}
	return spreadMult, rangeBonus, speedMult, pierceObs, pierceTargets
}

func (w *SimWorld) computeGunSpreadDegLocked(a *Actor, wepKey string, prof config.WeaponActionSpec, armedSkill string) (spreadDeg, maxSpreadDeg float64) {
	if wepKey != "WG" && wepKey != "WJ" {
		return 0, 0
	}
	spreadMult, _, _, _, _ := w.gunSkillModifiersLocked(a, armedSkill)
	baseSkillMult := 1.0
	if a != nil && actorHasSkill(a, "c4_stable", 4) {
		if slv := clampInt(a.SkillLevels["c4_stable"], 0, 6); slv > 0 {
			baseSkillMult = 1.0 - 0.5*(float64(slv)/6.0)
		}
	}
	profVal := 0
	if a != nil && a.Proficiencies != nil {
		profVal = a.Proficiencies[profKeyForWeapon(wepKey)]
	}
	profFactor := math.Max(0.14, 1.0/(1.0+float64(profVal)/250.0))

	stationarySec := 0.0
	if a != nil {
		stationarySec = a.StationarySec
	}
	isHeavy := wepKey == "WJ" || prof.WeaponClass == "wj_heavy"
	if isHeavy {
		maxSpreadDeg = 34.0 * profFactor * baseSkillMult
		if spreadMult == 0 {
			return 0, maxSpreadDeg
		}
		focusFrac := clampFloat(stationarySec/1.0, 0, 1)
		spreadDeg = maxSpreadDeg * (1.0 - focusFrac)
		return spreadDeg, maxSpreadDeg
	}

	maxSpreadDeg = 20.0 * profFactor * baseSkillMult
	if spreadMult == 0 {
		return 0, maxSpreadDeg
	}
	standFrac := clampFloat(stationarySec/0.45, 0, 1)
	spreadDeg = maxSpreadDeg * (1.0 - 0.25*standFrac)
	return spreadDeg, maxSpreadDeg
}

func (w *SimWorld) rollGunAimYawLocked(a *Actor, wepKey string, prof config.WeaponActionSpec, armedSkill string) float64 {
	if a == nil {
		return 0
	}
	spreadDeg, _ := w.computeGunSpreadDegLocked(a, wepKey, prof, armedSkill)
	if spreadDeg <= 0 {
		return a.AimYaw
	}
	spreadRad := spreadDeg * math.Pi / 180.0
	return normalizeAngle(a.AimYaw + (w.rng.Float64()-0.5)*spreadRad)
}

func (w *SimWorld) fireBurstFollowupLocked(z *MapZone, a *Actor) {
	wepKey := a.BurstWepKey
	if wepKey == "" {
		wepKey = w.equippedWeaponKey(a)
	}
	if w.equippedWeaponKey(a) != wepKey {
		a.PendingBurstHits = 0
		a.BurstTracker = nil
		a.BurstWaveSeq = 0
		return
	}
	prof := w.weaponProfileForActor(a)
	if prof.WeaponClass == "" {
		if p, ok := w.gd.Weapons.Profiles[wepKey]; ok {
			prof = p
		} else {
			return
		}
	}
	hitRatio := w.ComputeHitRatio(a, wepKey)
	baseFatigue := a.BurstFatigueMult
	if baseFatigue <= 0 {
		baseFatigue = 1.0
	}
	burst := a.BurstTracker
	waveSeq := a.BurstWaveSeq
	switch wepKey {
	case "WK", "WP", "WN":
		a.FireSlowLeft = 0.50
		rngM := prof.RangeM * (0.80 + 0.20*hitRatio)
		arcDeg := prof.ArcDeg * (0.75 + 0.25*hitRatio)
		shape := "sector"
		if prof.Delivery == "melee_rect" {
			shape = "rect"
		}
		w.performMeleeGeometryLocked(z, a, shape, wepKey, prof.WeaponClass, "", 0, rngM, prof.WidthM, arcDeg, CombatOpts{
			WeaponKey:      wepKey,
			DmgMult:        baseFatigue,
			SourceLabel:    "连击追击",
			AllowMeleeWear: wepKey == "WK" || wepKey == "WP",
			SkipMultiHit:   true,
			ArmedSkill:     a.BurstArmedSkill,
			Burst:          burst,
			BurstWave:      waveSeq,
		}, 0)
		if n := len(z.Slashes); n > 0 {
			z.Slashes[n-1].ComboStep = ((a.ComboStep + a.PendingBurstHits) % 3) + 1
		}
	case "WF":
		a.FireSlowLeft = 0.50
		matched := w.isClubWeaponMatched(a)
		fatigueMult := baseFatigue
		if matched && a.SP < 5 && fatigueMult > 0.55 {
			fatigueMult = 0.55
		}
		wfFactor := a.BurstWfSpFactor
		if wfFactor <= 0 {
			wfFactor = 0.85
		}
		w.deliverWFAttackLocked(z, a, prof, hitRatio, fatigueMult, wfFactor, a.BurstArmedSkill, true, burst, waveSeq)
		w.consumeWeaponStackOnAttackLocked(a)
	case "WG", "WJ":
		w.syncActorGunStateLocked(a)
		if a.MagAmmo <= 0 || a.ReloadLeft > 0 {
			a.PendingBurstHits = 0
			a.BurstTracker = nil
			a.BurstWaveSeq = 0
			return
		}
		w.consumeGunAmmoLocked(a, 1)
		a.FireSlowLeft = 0.50
		fatigueMult := baseFatigue
		if !a.IsBot && prof.StaminaCost > 0 && a.SP < prof.StaminaCost && fatigueMult > 0.55 {
			fatigueMult = 0.55
		}
		_, rangeBonus, _, _, _ := w.gunSkillModifiersLocked(a, a.BurstArmedSkill)
		origYaw := a.AimYaw
		a.AimYaw = w.rollGunAimYawLocked(a, wepKey, prof, a.BurstArmedSkill)
		w.deliverGunSubclassLocked(z, a, prof, wepKey, fatigueMult, prof.RangeM+rangeBonus, a.BurstArmedSkill, true, burst, waveSeq)
		a.AimYaw = origYaw
		rule := gunAmmoRuleForItem(a.Equipment["weapon"])
		if a.MagAmmo == 0 && rule.CanReload && (a.IsBot || w.findCompatibleAmmoSlot(a, a.Equipment["weapon"]) >= 0) {
			w.startReloadLocked(a, -1)
		}
	case "WB":
		wep := a.Equipment["weapon"]
		rule := gunAmmoRuleForItem(wep)
		w.syncActorGunStateLocked(a)
		if !rule.InfiniteAmmo && (a.MagAmmo <= 0 || a.ReloadLeft > 0) {
			a.PendingBurstHits = 0
			a.BurstTracker = nil
			a.BurstWaveSeq = 0
			return
		}
		w.consumeGunAmmoLocked(a, 1)
		a.FireSlowLeft = 0.50
		w.fireBowArrowLocked(z, a, prof, 0.55, baseFatigue, a.BurstArmedSkill, burst, waveSeq)
		if !a.IsBot && !rule.InfiniteAmmo && a.MagAmmo == 0 && rule.CanReload && w.findCompatibleAmmoSlot(a, wep) >= 0 {
			w.startReloadLocked(a, -1)
		}
	case "WC":
		a.FireSlowLeft = 0.50
		throwYaw := a.BurstAimYaw
		dist := a.BurstRangeM
		if dist < 1.8 {
			dist = a.LastInput.AimDistM
		}
		if dist < 1.8 {
			dist = 5.5
		} else if dist > prof.RangeM {
			dist = prof.RangeM
		}
		rad := prof.BlastRadiusM
		if rad <= 0 {
			rad = 1.4
		}
		homing := 0.0
		if w.isClubWeaponMatched(a) {
			homing = prof.HomingDegPerS
		}
		if prof.Delivery == "proj_reverse_lob" {
			scale := prof.LobScale
			if scale <= 0 {
				scale = 2.0
			}
			scaled := clampFloat(dist*scale, 1.8, prof.RangeM)
			w.markBushAttackRevealLocked(z, a)
			if p := w.spawnLobbedProjectileEx(z, a, throwYaw, prof.ProjectileMps, scaled, rad, "WC", baseFatigue, homing, a.BurstArmedSkill); p != nil {
				p.Burst = burst
				p.BurstWave = waveSeq
			}
		} else {
			sx := WrapCoord(a.X+math.Cos(throwYaw)*(ActorRadius+0.25), MapSize)
			sy := WrapCoord(a.Y+math.Sin(throwYaw)*(ActorRadius+0.25), MapSize)
			w.markBushAttackRevealLocked(z, a)
			if p := w.spawnStyledProjectileLocked(z, a, "thrown", sx, sy, throwYaw, prof.ProjectileMps, prof.RangeM, math.Max(0.40, prof.WidthM*0.5), "WC", baseFatigue, 0, 1.0, a.BurstArmedSkill, "thrown", "", "", "#fde047", nil, true, 0, nil); p != nil {
				p.Burst = burst
				p.BurstWave = waveSeq
			}
		}
		w.consumeWeaponStackOnAttackLocked(a)
	}
}

func (w *SimWorld) triggerAttack(z *MapZone, a *Actor) {
	wepKey := w.equippedWeaponKey(a)
	matched := w.isClubWeaponMatched(a)
	prof := w.weaponProfileForActor(a)
	hitRatio := w.ComputeHitRatio(a, wepKey)
	armedSkill := w.consumeArmedSkillLocked(a)

	switch wepKey {
	case "WK":
		fatigueMult, _ := w.spendAttackStaminaLocked(a, wepKey, prof, matched)
		mult := 1.0 * fatigueMult
		if matched {
			maxSteps := prof.ComboSteps
			if maxSteps <= 0 {
				maxSteps = 3
			}
			winSec := prof.ComboWindowSec
			if winSec <= 0 {
				winSec = 0.9
			}
			a.ComboStep = (a.ComboStep % maxSteps) + 1
			a.ComboResetT = winSec
			if a.ComboStep == maxSteps {
				mult *= 1.45
			}
		} else {
			a.ComboStep = 0
			a.ComboResetT = 0
		}
		a.AttackCD = (prof.WindupSec + prof.RecoverySec) / hitRatio
		a.FireSlowLeft = 0.50
		rangeMult := 1.0
		if matched && actorHasSkill(a, "c2_intuit", 2) {
			rBonus, _, _, _ := calcClub2IntuitVars(a.SkillLevels["c2_intuit"])
			rangeMult += rBonus
		}
		rngM := prof.RangeM * (0.80 + 0.20*hitRatio) * rangeMult
		arcDeg := prof.ArcDeg * (0.75 + 0.25*hitRatio) * rangeMult
		if prof.ArcDeg >= 179 {
			arcDeg = prof.ArcDeg * rangeMult
		}
		shape := "sector"
		if prof.Delivery == "melee_rect" {
			shape = "rect"
		}
		burst, extra := w.prepareMultiHitBurstLocked(a, wepKey, 0)
		w.performMeleeGeometryLocked(z, a, shape, "WK", prof.WeaponClass, "", 0, rngM, prof.WidthM, arcDeg, CombatOpts{
			WeaponKey:      "WK",
			DmgMult:        mult,
			SourceLabel:    "斩击",
			AllowMeleeWear: true,
			ArmedSkill:     armedSkill,
			Burst:          burst,
			BurstWave:      0,
		}, 0)
		w.queueMultiHitFollowupsLocked(a, wepKey, burst, extra, armedSkill, fatigueMult, 1.0)
	case "WP", "WN":
		if wepKey == "WP" && prof.ChargeMaxSec > 0 && !a.IsBot {
			if armedSkill != "" {
				a.ArmedSkillID = armedSkill
			}
			w.triggerWPChargeAttackLocked(z, a, prof, 0, true)
			return
		}
		a.AttackCD = (prof.WindupSec+prof.RecoverySec)/hitRatio + 0.05
		a.AttackWindup = prof.WindupSec / hitRatio
		a.PendingAtkCmd = "attack"
		a.PendingAtkSkill = armedSkill
		if armedSkill == "c1_stalk" && a.DashLeft == 0 {
			a.DashLeft = 0.14
			a.DashVX = math.Cos(a.AimYaw) * 8.5
			a.DashVY = math.Sin(a.AimYaw) * 8.5
		}
	case "WF": // WF: Parameterized spirit barrage wave or fallback WF_wave
		fatigueMult, wfSpFactor := w.spendAttackStaminaLocked(a, wepKey, prof, matched)
		a.AttackCD = (prof.WindupSec + prof.RecoverySec) / hitRatio
		a.FireSlowLeft = 0.50
		if matched && actorHasSkill(a, "c9_spirit", 9) && a.SP < int(prof.StaminaCost) {
			fatigueMult = 0.65
		}
		wepWF := a.Equipment["weapon"]
		postInitialWF := 0
		if wepWF != nil && wepWF.Stack > 1 {
			postInitialWF = wepWF.Stack - 1
		}
		burstWF, extraWF := w.prepareMultiHitBurstLocked(a, wepKey, postInitialWF)
		w.deliverWFAttackLocked(z, a, prof, hitRatio, fatigueMult, wfSpFactor, armedSkill, false, burstWF, 0)
		w.consumeWeaponStackOnAttackLocked(a)
		w.queueMultiHitFollowupsLocked(a, wepKey, burstWF, extraWF, armedSkill, fatigueMult, wfSpFactor)
	case "WB":
		charge := 0.35
		if a.IsBot {
			charge = 0.70
		}
		w.triggerWBBowAttackLocked(z, a, prof, charge, true)
	case "WC": // WC: Guided lobbed throw (release distance)
		maxR := prof.RangeM
		if matched && actorHasSkill(a, "c3_pitchpow", 3) {
			if lv := clampInt(a.SkillLevels["c3_pitchpow"], 0, 6); lv > 0 {
				maxR *= 1.0 + 0.05*float64(lv)
			}
		}
		dist := a.LastInput.AimDistM
		if dist <= 0 {
			dist = 7.5
		}
		if dist < 1.8 {
			dist = 1.8
		} else if dist > maxR {
			dist = maxR
		}
		w.releaseGuidedThrowWithSkill(z, a, dist, armedSkill)
	case "WG", "WJ": // WG/WJ: Weapon Stack as live ammo + original GB/GBr/GBi/GBe/GBh caps & 'o' unreloadable + gun-butt melee
		w.syncActorGunStateLocked(a)
		wep := a.Equipment["weapon"]
		rule := gunAmmoRuleForItem(wep)
		if a.ReloadLeft > 0 {
			if armedSkill != "" {
				a.ArmedSkillID = armedSkill // preserve armed skill if interrupted by reload check
			}
			return
		}
		if a.MagAmmo <= 0 {
			if armedSkill != "" {
				a.ArmedSkillID = armedSkill
			}
			if !a.IsBot && (!rule.CanReload || w.findCompatibleAmmoSlot(a, wep) < 0) {
				a.AttackCD = 0.48
				a.FireSlowLeft = 0.50
				if a.SP >= 6 {
					a.SP -= 6
				}
				w.performMeleeGeometryLocked(z, a, "sector", "gunbutt", prof.WeaponClass, "", 0, 1.8, 0, 95, CombatOpts{
					WeaponKey:   "WP",
					IsGunButt:   true,
					DmgMult:     1.0,
					SourceLabel: "枪托近战",
				}, 0)
				w.gunButtWearLocked(a)
				return
			}
			w.startReloadLocked(a, -1)
			return
		}
		fatigueMult, _ := w.spendAttackStaminaLocked(a, wepKey, prof, matched)
		w.consumeGunAmmoLocked(a, 1)
		a.AttackCD = (prof.WindupSec + prof.RecoverySec) / hitRatio
		a.FireSlowLeft = 0.50
		shotYaw := w.rollGunAimYawLocked(a, wepKey, prof, armedSkill)
		_, rangeBonus, speedMult, pierceObs, pierceTargets := w.gunSkillModifiersLocked(a, armedSkill)
		effRange := prof.RangeM + rangeBonus
		effSpeed := prof.ProjectileMps * speedMult
		burstGun, extraGun := w.prepareMultiHitBurstLocked(a, wepKey, 0)
		if prof.Delivery != "" && prof.Delivery != "proj_flat" {
			origYaw := a.AimYaw
			a.AimYaw = shotYaw
			w.deliverGunSubclassLocked(z, a, prof, wepKey, fatigueMult, effRange, armedSkill, false, burstGun, 0)
			a.AimYaw = origYaw
			w.queueMultiHitFollowupsLocked(a, wepKey, burstGun, extraGun, armedSkill, fatigueMult, 1.0)
			if a.MagAmmo == 0 && rule.CanReload && (a.IsBot || w.findCompatibleAmmoSlot(a, wep) >= 0) {
				w.startReloadLocked(a, -1)
			}
			return
		}
		opts := CombatOpts{
			WeaponKey:   wepKey,
			DmgMult:     fatigueMult,
			SourceLabel: "射击",
			ArmedSkill:  armedSkill,
			Burst:       burstGun,
			BurstWave:   0,
		}
		if pierceTargets > 0 || !w.tryLagCompBulletHit(z, a, shotYaw, effSpeed, effRange, opts) {
			if p := w.spawnProjectileEx(z, a, "bullet", shotYaw, effSpeed, effRange, wepKey, fatigueMult, 0, 0, "", 0, armedSkill, pierceObs, pierceTargets); p != nil {
				p.Burst = burstGun
				p.BurstWave = 0
			}
		}
		w.emitGunshotPingLocked(z, a, 1.8)
		w.queueMultiHitFollowupsLocked(a, wepKey, burstGun, extraGun, armedSkill, fatigueMult, 1.0)
		if a.MagAmmo == 0 && rule.CanReload && (a.IsBot || w.findCompatibleAmmoSlot(a, wep) >= 0) {
			w.startReloadLocked(a, -1)
		}
	case "WD":
		var owned []*Mine
		for _, m := range z.Mines {
			if m.OwnerID == a.ID {
				owned = append(owned, m)
			}
		}
		maxCap := w.maxDeployedMines(a)
		if maxCap < 1 {
			maxCap = 1
		}
		replacedCount := 0
		if len(owned) >= maxCap {
			sort.Slice(owned, func(i, j int) bool {
				if owned[i].PlantedAt != owned[j].PlantedAt {
					return owned[i].PlantedAt < owned[j].PlantedAt
				}
				return owned[i].ID < owned[j].ID
			})
			excess := len(owned) - maxCap + 1
			for i := 0; i < excess; i++ {
				delete(z.Mines, owned[i].ID)
			}
			replacedCount = excess
		}
		fatigueMult, _ := w.spendAttackStaminaLocked(a, wepKey, prof, matched)
		fuse := prof.FuseDelaySec / (0.70 + 0.30*hitRatio)
		rad := prof.BlastRadiusM * (0.75 + 0.25*hitRatio)
		highEx := armedSkill == "c5_higheg"
		doubleBlast := armedSkill == "c5_double"
		sneakBonus := 0.0
		if actorHasSkill(a, "c5_sneak", 5) && (a.IsStealthing || a.RevealedTimer > 0 || actorInSmokeOrBush(z, a)) {
			if slv := clampInt(a.SkillLevels["c5_sneak"], 0, 5); slv > 0 {
				sneakBonus = 0.05 * float64(slv)
			}
		}
		wep := a.Equipment["weapon"]
		elemEx := primaryElemForItem(wep, "")
		burstWaves := 1
		if wep != nil && hasFlagToken(wep.Flags, "r") {
			burstWaves = clampInt(2+a.Proficiencies["WD"]/250, 2, 3)
		}
		a.AttackCD = (prof.WindupSec + prof.RecoverySec) / hitRatio
		mid := w.allocID()
		z.Mines[mid] = &Mine{
			ID:            mid,
			OwnerID:       a.ID,
			WeaponKey:     "WD",
			IconID:        w.resolveItemIconID(wep),
			DmgMult:       1.65 * fatigueMult,
			X:             a.X,
			Y:             a.Y,
			PlantedAt:     w.SimTimeSec,
			ArmLeft:       fuse,
			ArmTotal:      fuse,
			RadiusM:       rad,
			Damage:        180,
			HighExplosive: highEx,
			DoubleBlast:   doubleBlast,
			StealthBonus:  sneakBonus,
			ElemEx:        elemEx,
			BurstWaves:    burstWaves,
		}
		w.consumeWeaponStackOnAttackLocked(a)
		if !a.IsBot {
			newDeployed := len(owned) - replacedCount + 1
			if replacedCount > 0 {
				w.pushLog(a.ID, "combat", fmt.Sprintf("已替换最早部署的爆炸物并埋设新雷 (%d/%d)，%.1fs 后进入可起爆状态（按右键或 E 同步起爆）。", newDeployed, maxCap, fuse))
			} else {
				w.pushLog(a.ID, "combat", fmt.Sprintf("已埋设遥控爆炸物 (%d/%d)，%.1fs 后进入可起爆状态（按右键或 E 同步起爆）。", newDeployed, maxCap, fuse))
			}
		}
	}
}

func (w *SimWorld) triggerActive(z *MapZone, a *Actor, club *config.ClubSpec) {
	if club == nil || club.Active.ID == "" {
		return
	}
	if !a.IsBot && club.Active.StaminaCost > 0 {
		if a.SP < club.Active.StaminaCost {
			w.pushLog(a.ID, "system", fmt.Sprintf("体力不足 %d，无法发动「%s」！", club.Active.StaminaCost, club.Active.Name))
			return
		}
		a.SP -= club.Active.StaminaCost
	}
	a.ActiveCD = club.Active.CooldownSec

	switch a.ClubID {
	case 2: // WK Active (E): Deflect stance
		_, _, _, deflectBonus := calcClub2IntuitVars(a.SkillLevels["c2_intuit"])
		dur := 0.65 + deflectBonus
		a.DeflectLeft = dur
		z.Slashes = append(z.Slashes, SlashFX{ID: w.allocID(), OwnerID: a.ID, Kind: "deflect", X: a.X, Y: a.Y, Yaw: a.AimYaw, RadiusM: 1.5, ArcDeg: 150, TTL: dur})
		if !a.IsBot {
			w.pushLog(a.ID, "combat", fmt.Sprintf("展开刀光偏折架势 (%.2fs)，可反弹正面来袭弹道！", dur))
		}
	case 5: // WD Active (E): Smoke bomb
		tx := WrapCoord(a.X+math.Cos(a.AimYaw)*2.5, MapSize)
		ty := WrapCoord(a.Y+math.Sin(a.AimYaw)*2.5, MapSize)
		z.Smokes = append(z.Smokes, SmokeCloud{
			ID: w.allocID(), X: tx, Y: ty, RadiusM: club.Active.SmokeRadiusM, TTL: club.Active.SmokeDurSec,
		})
		if !a.IsBot {
			w.pushLog(a.ID, "combat", "投掷烟雾弹，生成遮蔽视野的烟幕掩护。")
		}
	}
}

func (w *SimWorld) markBushAttackRevealLocked(z *MapZone, a *Actor) {
	if a == nil || z == nil {
		return
	}
	if actorInBush(z, a) {
		a.BushRevealLeft = math.Max(a.BushRevealLeft, 1.35)
	}
}

func (w *SimWorld) finishDelayedAttack(z *MapZone, a *Actor) {
	w.markBushAttackRevealLocked(z, a)
	a.FireSlowLeft = 0.50
	wepKey := w.equippedWeaponKey(a)
	if wepKey != "WN" {
		wepKey = "WP"
	}
	prof := w.weaponProfileForActor(a)
	fatigueMult, _ := w.spendAttackStaminaLocked(a, wepKey, prof, w.isClubWeaponMatched(a))
	hitRatio := w.ComputeHitRatio(a, wepKey)
	dmgMult := 1.25 * fatigueMult
	stun := 0.0
	srcLabel := "重击"
	isStun := a.PendingAtkCmd == "stun"
	if isStun {
		dmgMult *= 1.2
		stun = 1.2
		srcLabel = "重击破防"
	} else if wepKey == "WN" {
		maxSteps := prof.ComboSteps
		if maxSteps <= 0 {
			maxSteps = 2
		}
		winSec := prof.ComboWindowSec
		if winSec <= 0 {
			winSec = 0.55
		}
		if a.ComboStep > 0 {
			dmgMult *= 1.15
		}
		a.ComboStep = (a.ComboStep + 1) % maxSteps
		a.ComboResetT = winSec
	}
	armedSkill := a.PendingAtkSkill
	a.PendingAtkCmd = ""
	a.PendingAtkSkill = ""
	rngM := prof.RangeM * (0.80 + 0.20*hitRatio)
	arcDeg := prof.ArcDeg * (0.75 + 0.25*hitRatio)
	burstWP, extraWP := w.prepareMultiHitBurstLocked(a, wepKey, 0)
	w.performMeleeGeometryLocked(z, a, "sector", wepKey, prof.WeaponClass, "", 0, rngM, prof.WidthM, arcDeg, CombatOpts{
		WeaponKey:      wepKey,
		DmgMult:        dmgMult,
		SourceLabel:    srcLabel,
		AllowMeleeWear: wepKey == "WP",
		ArmedSkill:     armedSkill,
		Burst:          burstWP,
		BurstWave:      0,
	}, stun)
	if isStun && len(z.Slashes) > 0 {
		z.Slashes[len(z.Slashes)-1].ComboStep = 3
	}
	w.queueMultiHitFollowupsLocked(a, wepKey, burstWP, extraWP, armedSkill, fatigueMult, 1.0)
}
