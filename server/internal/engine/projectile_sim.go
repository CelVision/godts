package engine

import (
	"fmt"
	"math"
	"sort"
)

func (w *SimWorld) attackerRewindTick(att *Actor) (uint64, uint64) {
	if att == nil || att.IsBot || att.LastInput.ClientTick == 0 || w.currentTick <= att.LastInput.ClientTick || w.history == nil {
		return 0, 0
	}
	delta := w.currentTick - att.LastInput.ClientTick
	if delta > MaxRewindTicks {
		delta = MaxRewindTicks
	}
	if w.currentTick <= delta {
		return 0, 0
	}
	return w.currentTick - delta, delta
}

func (w *SimWorld) resolveTargetPosForAttacker(z *MapZone, att, target *Actor) (float64, float64) {
	lookupTick, _ := w.attackerRewindTick(att)
	if lookupTick > 0 {
		if h, ok := w.history.Lookup(lookupTick, target.ID); ok && h.Alive && h.MapID == z.Meta.ID {
			return h.X, h.Y
		}
	}
	return target.X, target.Y
}

// tryLagCompBulletHit evaluates initial bullet travel along the lag-compensated window against rewound target positions.
func (w *SimWorld) tryLagCompBulletHit(z *MapZone, att *Actor, yaw, speed, rangeM float64, opts CombatOpts) bool {
	lookupTick, delta := w.attackerRewindTick(att)
	if lookupTick == 0 || speed <= 0 {
		return false
	}
	rewindDist := speed*float64(delta)*Dt + 1.5
	if rewindDist > rangeM {
		rewindDist = rangeM
	}
	sx := WrapCoord(att.X+math.Cos(yaw)*(ActorRadius+0.25), MapSize)
	sy := WrapCoord(att.Y+math.Sin(yaw)*(ActorRadius+0.25), MapSize)
	dirX := math.Cos(yaw)
	dirY := math.Sin(yaw)

	var bestTarget *Actor
	bestProj := rewindDist + 999
	for _, target := range z.Actors {
		if target.ID == att.ID || target.MapID != z.Meta.ID || !target.Alive || target.PhaseLeft > 0 || target.DeflectLeft > 0 || isTeleportInvuln(target) || areCombatAllies(att, target) {
			continue
		}
		h, ok := w.history.Lookup(lookupTick, target.ID)
		if !ok || !h.Alive || h.MapID != z.Meta.ID {
			continue
		}
		tr := h.RadiusM
		if tr <= 0 {
			tr = ActorRadius
		}
		if proj, hit := segmentCircleHitTorus(sx, sy, dirX, dirY, rewindDist, h.X, h.Y, tr+0.2); hit && proj < bestProj {
			bestProj = proj
			bestTarget = target
		}
	}
	if bestTarget == nil {
		return false
	}
	if segmentBlockedByObstacle(z, sx, sy, dirX, dirY, bestProj) {
		return false
	}
	z.Slashes = append(z.Slashes, SlashFX{
		ID:      w.allocID(),
		OwnerID: att.ID,
		Kind:    "beam",
		SubKind: "tracer",
		Color:   "#fde68a",
		X:       sx,
		Y:       sy,
		Yaw:     yaw,
		RadiusM: bestProj,
		WidthM:  0.14,
		ArcDeg:  0,
		TTL:     0.08,
	})
	w.ResolveCombatHit(att, bestTarget, opts)
	return true
}

func (w *SimWorld) performMeleeArc(z *MapZone, att *Actor, rangeM, arcDeg float64, slashKind string, opts CombatOpts) {
	w.performMeleeArcWithStun(z, att, rangeM, arcDeg, slashKind, opts, 0)
}

func (w *SimWorld) performMeleeArcWithStun(z *MapZone, att *Actor, rangeM, arcDeg float64, slashKind string, opts CombatOpts, stunSec float64) {
	z.Slashes = append(z.Slashes, SlashFX{
		ID: w.allocID(), OwnerID: att.ID, Kind: slashKind, SubKind: w.weaponClassForActor(att), WeaponIconID: w.resolveActorWeaponIconID(att), ComboStep: att.ComboStep, X: att.X, Y: att.Y, Yaw: att.AimYaw, RadiusM: rangeM, ArcDeg: arcDeg, TTL: 0.24,
	})
	sweep := ActiveMeleeSweep{
		ID:      w.allocID(),
		Kind:    slashKind,
		Yaw:     att.AimYaw,
		RangeM:  rangeM,
		ArcDeg:  arcDeg,
		Opts:    opts,
		StunSec: stunSec,
		TTL:     0.12,
		HitIDs:  make(map[uint64]bool),
	}
	w.evalMeleeSweepTickLocked(z, att, &sweep, true)
	att.ActiveSwings = append(att.ActiveSwings, sweep)
}

func (w *SimWorld) stepActiveSwingsLocked(z *MapZone, att *Actor) {
	if att == nil || len(att.ActiveSwings) == 0 || !att.Alive {
		return
	}
	keep := att.ActiveSwings[:0]
	for i := range att.ActiveSwings {
		sw := &att.ActiveSwings[i]
		sw.TTL -= Dt
		if sw.TTL <= 0 {
			continue
		}
		w.evalMeleeSweepTickLocked(z, att, sw, false)
		keep = append(keep, *sw)
	}
	att.ActiveSwings = keep
}

func (w *SimWorld) evalMeleeSweepTickLocked(z *MapZone, att *Actor, sw *ActiveMeleeSweep, useRewind bool) {
	if z == nil || att == nil || sw == nil {
		return
	}
	queryR := sw.RangeM + ActorRadius
	if useRewind {
		if rewindTick, _ := w.attackerRewindTick(att); rewindTick > 0 {
			queryR += 3.5
		}
	}
	var candBuf [32]uint64
	candIDs := z.Grid.QueryRadiusInto(att.X, att.Y, queryR, candBuf[:0])
	wearApplied := !sw.Opts.AllowMeleeWear
	for _, cid := range candIDs {
		if cid == att.ID || sw.HitIDs[cid] {
			continue
		}
		target := w.actors[cid]
		if target == nil || !target.Alive || target.MapID != att.MapID || target.PhaseLeft > 0 || isTeleportInvuln(target) || areCombatAllies(att, target) {
			continue
		}
		tr := target.RadiusM
		if tr <= 0 {
			tr = ActorRadius
		}
		hitX, hitY := target.X, target.Y
		hitNow := w.sweepHitsTarget(att, sw, hitX, hitY, tr)
		if !hitNow && useRewind {
			rx, ry := w.resolveTargetPosForAttacker(z, att, target)
			if rx != target.X || ry != target.Y {
				if w.sweepHitsTarget(att, sw, rx, ry, tr) {
					hitNow = true
					hitX, hitY = rx, ry
				}
			}
		}
		if hitNow && !segmentBlockedByBlastWall(z, att.X, att.Y, hitX, hitY) {
			sw.HitIDs[cid] = true
			callOpts := sw.Opts
			if wearApplied {
				callOpts.AllowMeleeWear = false
			}
			wearApplied = true
			w.ResolveCombatHit(att, target, callOpts)
			if sw.StunSec > 0 && target.Alive {
				target.StunLeft = math.Max(target.StunLeft, sw.StunSec)
			}
		}
	}
}

func (w *SimWorld) performMagicWave(z *MapZone, att *Actor, lengthM, widthM float64, slashKind string, opts CombatOpts, trueDmg int, slowSec float64, ailment string) {
	z.Slashes = append(z.Slashes, SlashFX{
		ID: w.allocID(), OwnerID: att.ID, Kind: slashKind, X: att.X, Y: att.Y, Yaw: att.AimYaw, RadiusM: lengthM, WidthM: widthM, ArcDeg: 0, TTL: 0.24,
	})
	fx := math.Cos(att.AimYaw)
	fy := math.Sin(att.AimYaw)
	rx := -fy
	ry := fx
	halfW := widthM * 0.5
	queryR := lengthM + widthM
	if rewindTick, _ := w.attackerRewindTick(att); rewindTick > 0 {
		queryR += 3.5
	}
	var waveBuf [32]uint64
	candIDs := z.Grid.QueryRadiusInto(att.X, att.Y, queryR, waveBuf[:0])
	for _, cid := range candIDs {
		if cid == att.ID {
			continue
		}
		target := w.actors[cid]
		if target == nil || !target.Alive || target.MapID != att.MapID || target.PhaseLeft > 0 || isTeleportInvuln(target) || areCombatAllies(att, target) {
			continue
		}
		tr := target.RadiusM
		if tr <= 0 {
			tr = ActorRadius
		}
		checkStrip := func(tx, ty float64) bool {
			dx := WrapDelta(tx-att.X, MapSize)
			dy := WrapDelta(ty-att.Y, MapSize)
			fwd := dx*fx + dy*fy
			side := math.Abs(dx*rx + dy*ry)
			return fwd >= -0.25 && fwd <= lengthM+tr && side <= halfW+tr
		}
		hitX, hitY := target.X, target.Y
		matched := checkStrip(hitX, hitY)
		if !matched {
			rtx, rty := w.resolveTargetPosForAttacker(z, att, target)
			if (rtx != target.X || rty != target.Y) && checkStrip(rtx, rty) {
				matched = true
				hitX, hitY = rtx, rty
			}
		}
		if matched && !segmentBlockedByBlastWall(z, att.X, att.Y, hitX, hitY) {
			callOpts := opts
			callOpts.TrueDmg = trueDmg
			callOpts.ExtraEx = ailment
			w.ResolveCombatHit(att, target, callOpts)
			if slowSec > 0 && target.Alive {
				target.SlowLeft = math.Max(target.SlowLeft, slowSec)
			}
		}
	}
}

func (w *SimWorld) releaseGuidedThrow(z *MapZone, a *Actor, distM float64) {
	w.releaseGuidedThrowWithSkill(z, a, distM, w.consumeArmedSkillLocked(a))
}

func (w *SimWorld) releaseGuidedThrowWithSkill(z *MapZone, a *Actor, distM float64, armedSkill string) {
	prof := w.weaponProfileForActor(a)
	hitRatio := w.ComputeHitRatio(a, "WC")
	fatigueMult, _ := w.spendAttackStaminaLocked(a, "WC", prof, w.isClubWeaponMatched(a))
	a.AttackCD = (prof.WindupSec + prof.RecoverySec) / hitRatio
	a.FireSlowLeft = 0.50
	rad := prof.BlastRadiusM
	if rad <= 0 {
		rad = 1.4
	}
	homing := 0.0
	if w.isClubWeaponMatched(a) {
		homing = prof.HomingDegPerS
	}
	spd := prof.ProjectileMps
	if spd <= 0 {
		spd = 8.5
	}
	maxR := prof.RangeM
	if maxR <= 0 {
		maxR = 11.5
	}
	if actorHasSkill(a, "c3_pitchpow", 3) && (a.IsBot || w.isClubWeaponMatched(a)) {
		if lv := clampInt(a.SkillLevels["c3_pitchpow"], 0, 6); lv > 0 {
			spd *= 1.0 + 0.05*float64(lv)
			maxR *= 1.0 + 0.05*float64(lv)
		}
	}
	if armedSkill == "c3_potential" {
		spd *= 1.5
		if homing < 360.0 {
			homing = 360.0
		}
	}
	yaw := a.AimYaw
	if hitRatio < 1.0 && armedSkill != "c3_potential" {
		yaw += (w.rng.Float64()*2.0 - 1.0) * (1.0 - hitRatio) * 0.16
	}
	wepWC := a.Equipment["weapon"]
	postInitialWC := 0
	if wepWC != nil && wepWC.Stack > 1 {
		postInitialWC = wepWC.Stack - 1
	}
	burst, extra := w.prepareMultiHitBurstLocked(a, "WC", postInitialWC)
	if prof.Delivery == "proj_reverse_lob" {
		scale := prof.LobScale
		if scale <= 0 {
			scale = 2.0
		}
		scaledDist := clampFloat(distM*scale, 1.8, maxR)
		if p := w.spawnLobbedProjectileEx(z, a, yaw, spd, scaledDist, rad, "WC", fatigueMult, homing, armedSkill); p != nil {
			p.Burst = burst
			p.BurstWave = 0
		}
	} else {
		kind := "thrown"
		col := "#fde047"
		hitRad := math.Max(0.42, prof.WidthM*0.5)
		if prof.WeaponClass == "wb_default" {
			kind = "bullet"
			col = "#cbd5e1"
			hitRad = 0.22
		}
		sx := WrapCoord(a.X+math.Cos(yaw)*(ActorRadius+0.25), MapSize)
		sy := WrapCoord(a.Y+math.Sin(yaw)*(ActorRadius+0.25), MapSize)
		if p := w.spawnStyledProjectileLocked(z, a, kind, sx, sy, yaw, spd, maxR, hitRad, "WC", fatigueMult, 0, 1.0, armedSkill, kind, "", "", col, nil, true, 0, nil); p != nil {
			p.Burst = burst
			p.BurstWave = 0
		}
	}
	w.consumeWeaponStackOnAttackLocked(a)
	w.queueMultiHitFollowupsLocked(a, "WC", burst, extra, armedSkill, fatigueMult, 1.0)
}

func (w *SimWorld) spawnLobbedProjectile(z *MapZone, att *Actor, yaw, speed, distM, landRadiusM float64, wepKey string, dmgMult, homingDeg float64) {
	w.spawnLobbedProjectileEx(z, att, yaw, speed, distM, landRadiusM, wepKey, dmgMult, homingDeg, "")
}

func (w *SimWorld) spawnLobbedProjectileEx(z *MapZone, att *Actor, yaw, speed, distM, landRadiusM float64, wepKey string, dmgMult, homingDeg float64, armedSkill string) *Projectile {
	id := w.allocID()
	sx := WrapCoord(att.X+math.Cos(yaw)*(ActorRadius+0.2), MapSize)
	sy := WrapCoord(att.Y+math.Sin(yaw)*(ActorRadius+0.2), MapSize)
	tx := WrapCoord(att.X+math.Cos(yaw)*distM, MapSize)
	ty := WrapCoord(att.Y+math.Sin(yaw)*distM, MapSize)
	flight := distM - (ActorRadius + 0.2)
	if flight < 0.8 {
		flight = 0.8
	}
	p := &Projectile{
		ID:          id,
		OwnerID:     att.ID,
		Kind:        "thrown",
		WeaponKey:   wepKey,
		IconID:      w.resolveActorWeaponIconID(att),
		SpriteKey:   JudgeProjectileSpriteKey("thrown", wepKey, "thrown", ""),
		DmgMult:     dmgMult,
		X:           sx,
		Y:           sy,
		StartX:      sx,
		StartY:      sy,
		VX:          math.Cos(yaw) * speed,
		VY:          math.Sin(yaw) * speed,
		TargetX:     tx,
		TargetY:     ty,
		LandRadiusM: landRadiusM,
		Lobbed:      true,
		Damage:      100,
		HomingDeg:   homingDeg,
		DistLeft:    flight,
		MaxRangeM:   flight,
		DistM:       distM,
		ArmedSkill:  armedSkill,
	}
	z.Projectiles[id] = p
	return p
}

func (w *SimWorld) resolveC3EnchantOnTriggerLocked(p *Projectile, owner *Actor) string {
	if p == nil || p.ArmedSkill != "c3_enchant" || owner == nil || !owner.Alive {
		return ""
	}
	initActorSkillDefaults(owner)
	chosen := club3EnchantKeys[w.rng.Intn(len(club3EnchantKeys))]
	cur := owner.EnchantStacks[chosen]
	if cur < 150 {
		cur = minInt(150, cur+12)
		owner.EnchantStacks[chosen] = cur
	}
	owner.SkillUses["c3_enchant"]++
	p.ArmedSkill = ""
	if !owner.IsBot {
		w.pushLog(owner.ID, "combat", fmt.Sprintf("「附魔」激发【%s】属性（当前加成 +%d%%，累计附魔 %d 次）！", club3EnchantNames[chosen], cur, owner.SkillUses["c3_enchant"]))
	}
	return chosen
}

func (w *SimWorld) detonateLobImpact(z *MapZone, p *Projectile) {
	r := p.LandRadiusM
	if r <= 0 {
		r = 1.4
	}
	owner := w.actors[p.OwnerID]
	enchantEx := w.resolveC3EnchantOnTriggerLocked(p, owner)
	if p.Kind == "cannon" {
		z.Slashes = append(z.Slashes, SlashFX{
			ID: w.allocID(), OwnerID: p.OwnerID, Kind: "explosion", SubKind: "wg_cannon", Color: "#f97316",
			X: p.X, Y: p.Y, RadiusM: r, ArcDeg: 360, TTL: 0.32,
		})
		z.SoundPings = append(z.SoundPings, SoundPing{
			ID: w.allocID(), Kind: "explosion", X: p.X, Y: p.Y, TTL: 2.0,
		})
	} else {
		col := p.Color
		if col == "" {
			col = "#f97316"
		}
		z.Slashes = append(z.Slashes, SlashFX{
			ID: w.allocID(), OwnerID: p.OwnerID, Kind: "WC_land", Color: col, X: p.X, Y: p.Y, RadiusM: r, ArcDeg: 360, TTL: 0.24,
		})
	}
	wk := p.WeaponKey
	if wk == "" {
		wk = "WC"
	}
	mult := p.DmgMult
	if mult <= 0 {
		mult = 1.0
	}
	var lobBuf [32]uint64
	for _, cid := range z.Grid.QueryRadiusInto(p.X, p.Y, r+1.2, lobBuf[:0]) {
		if cid == p.OwnerID {
			continue
		}
		target := w.actors[cid]
		if target == nil || target.MapID != z.Meta.ID || !target.Alive || target.PhaseLeft > 0 || isTeleportInvuln(target) || areCombatAllies(owner, target) {
			continue
		}
		if p.SharedHitIDs != nil && p.SharedHitIDs[target.ID] {
			continue
		}
		if TorusDistSq(p.X, p.Y, target.X, target.Y, MapSize) <= r*r && !segmentBlockedByBlastWall(z, p.X, p.Y, target.X, target.Y) {
			if p.SharedHitIDs != nil {
				p.SharedHitIDs[target.ID] = true
			}
			distM := p.DistM
			if owner != nil {
				distM = math.Sqrt(TorusDistSq(owner.X, owner.Y, target.X, target.Y, MapSize))
			}
			w.ResolveCombatHit(owner, target, CombatOpts{
				WeaponKey:        wk,
				DmgMult:          mult,
				WfSpFactor:       p.WfSpFactor,
				TrueDmg:          p.TrueDamage,
				SourceLabel:      "投掷命中",
				ArmedSkill:       p.ArmedSkill,
				DistM:            distM,
				EnchantBonusEx:   enchantEx,
				SkipMiniBlastVFX: p.SkipMiniBlastFX,
				Burst:            p.Burst,
				BurstWave:        p.BurstWave,
			})
		}
	}
}

func (w *SimWorld) spawnProjectile(z *MapZone, att *Actor, kind string, yaw, speed, rangeM float64, wepKey string, dmgMult float64, trueDmg int, slowSec float64, ailment string, homingDeg float64) {
	w.spawnProjectileEx(z, att, kind, yaw, speed, rangeM, wepKey, dmgMult, trueDmg, slowSec, ailment, homingDeg, "", false, 0)
}

func (w *SimWorld) spawnProjectileEx(z *MapZone, att *Actor, kind string, yaw, speed, rangeM float64, wepKey string, dmgMult float64, trueDmg int, slowSec float64, ailment string, homingDeg float64, armedSkill string, pierceObs bool, pierceTargets int) *Projectile {
	id := w.allocID()
	var hitIDs map[uint64]bool
	if pierceTargets > 0 {
		hitIDs = make(map[uint64]bool)
	}
	p := &Projectile{
		ID:              id,
		OwnerID:         att.ID,
		Kind:            kind,
		WeaponKey:       wepKey,
		IconID:          w.resolveActorWeaponIconID(att),
		SpriteKey:       JudgeProjectileSpriteKey(kind, wepKey, "", ""),
		DmgMult:         dmgMult,
		X:               WrapCoord(att.X+math.Cos(yaw)*(ActorRadius+0.25), MapSize),
		Y:               WrapCoord(att.Y+math.Sin(yaw)*(ActorRadius+0.25), MapSize),
		VX:              math.Cos(yaw) * speed,
		VY:              math.Sin(yaw) * speed,
		Damage:          100,
		TrueDamage:      trueDmg,
		SlowSec:         slowSec,
		Ailment:         ailment,
		HomingDeg:       homingDeg,
		DistLeft:        rangeM,
		MaxRangeM:       rangeM,
		OrigSpeedMps:    speed,
		BaseYaw:         yaw,
		ArmedSkill:      armedSkill,
		PierceObstacles: pierceObs,
		PierceRemaining: pierceTargets,
		NoPierce:        pierceTargets == 0,
		HitIDs:          hitIDs,
	}
	z.Projectiles[id] = p
	return p
}

type projHitCandidate struct {
	target *Actor
	proj   float64
	tr     float64
}

func (w *SimWorld) stepProjectiles(z *MapZone) {
	for pid, p := range z.Projectiles {
		if p.HomingDeg > 0 {
			if target := w.findHomingTarget(z, p); target != nil {
				dx := WrapDelta(target.X-p.X, MapSize)
				dy := WrapDelta(target.Y-p.Y, MapSize)
				desired := math.Atan2(dy, dx)
				cur := math.Atan2(p.VY, p.VX)
				spd := math.Hypot(p.VX, p.VY)
				diff := normalizeAngle(desired - cur)
				maxDelta := (p.HomingDeg * math.Pi / 180.0) * Dt
				if diff > maxDelta {
					diff = maxDelta
				} else if diff < -maxDelta {
					diff = -maxDelta
				}
				ny := cur + diff
				p.VX = math.Cos(ny) * spd
				p.VY = math.Sin(ny) * spd
			}
		}

		w.stepProjectileMotionLocked(z, p)
		prevX, prevY := p.X, p.Y
		stepDx := p.VX * Dt
		stepDy := p.VY * Dt
		stepDist := math.Hypot(stepDx, stepDy)
		p.X = WrapCoord(p.X+stepDx, MapSize)
		p.Y = WrapCoord(p.Y+stepDy, MapSize)
		p.DistLeft -= stepDist
		p.TraveledM += stepDist
		overheadLob := p.Lobbed && p.Kind != "cannon"

		var dirX, dirY float64
		if stepDist > 1e-6 {
			dirX = stepDx / stepDist
			dirY = stepDy / stepDist
		}
		hitWall := false
		wallHitDist := stepDist
		if !p.PierceObstacles && !overheadLob {
			if stepDist > 1e-6 {
				if hd, ok := segmentObstacleHitDist(z, prevX, prevY, dirX, dirY, stepDist); ok {
					hitWall = true
					wallHitDist = hd
				}
			} else if pointInsideObstacle(z, p.X, p.Y) {
				hitWall = true
				wallHitDist = 0
			}
		}
		maxTravel := stepDist
		if hitWall && wallHitDist < maxTravel {
			maxTravel = wallHitDist
		}

		owner := w.actors[p.OwnerID]
		midX := WrapCoord(prevX+dirX*(maxTravel*0.5), MapSize)
		midY := WrapCoord(prevY+dirY*(maxTravel*0.5), MapSize)
		var projBuf [32]uint64
		queryR := math.Max(1.25, p.RadiusM) + maxTravel*0.5 + 1.5
		candIDs := z.Grid.QueryRadiusInto(midX, midY, queryR, projBuf[:0])

		deflected := false
		if !overheadLob {
			var bestDeflectTarget *Actor
			bestDeflectProj := maxTravel + 999.0
			for _, cid := range candIDs {
				if cid == p.OwnerID {
					continue
				}
				target := w.actors[cid]
				if target == nil || target.MapID != z.Meta.ID || !target.Alive || target.PhaseLeft > 0 || isTeleportInvuln(target) || areCombatAllies(owner, target) || target.DeflectLeft <= 0 {
					continue
				}
				if p.HitIDs != nil && p.HitIDs[target.ID] {
					continue
				}
				var proj float64
				var hit bool
				if stepDist > 1e-6 {
					proj, hit = segmentCircleHitTorus(prevX, prevY, dirX, dirY, maxTravel, target.X, target.Y, 1.25)
				} else {
					dx := WrapDelta(p.X-target.X, MapSize)
					dy := WrapDelta(p.Y-target.Y, MapSize)
					hit = dx*dx+dy*dy <= 1.25*1.25
					proj = 0
				}
				if !hit || proj >= bestDeflectProj {
					continue
				}
				dx := WrapDelta(prevX-target.X, MapSize)
				dy := WrapDelta(prevY-target.Y, MapSize)
				if dx*dx+dy*dy < 1e-8 {
					if stepDist > 1e-6 {
						dx, dy = -dirX, -dirY
					} else {
						clamped := math.Min(math.Max(0, proj), maxTravel)
						ix := WrapCoord(prevX+dirX*clamped, MapSize)
						iy := WrapCoord(prevY+dirY*clamped, MapSize)
						dx = WrapDelta(ix-target.X, MapSize)
						dy = WrapDelta(iy-target.Y, MapSize)
					}
				}
				ang := math.Atan2(dy, dx)
				if math.Abs(normalizeAngle(ang-target.AimYaw)) <= (80.0 * math.Pi / 180.0) {
					bestDeflectProj = proj
					bestDeflectTarget = target
				}
			}
			if bestDeflectTarget != nil {
				_, _, _, deflectBonus := calcClub2IntuitVars(bestDeflectTarget.SkillLevels["c2_intuit"])
				speedBoost := 1.2 + deflectBonus*0.5
				clamped := math.Min(math.Max(0, bestDeflectProj), maxTravel)
				p.X = WrapCoord(prevX+dirX*clamped, MapSize)
				p.Y = WrapCoord(prevY+dirY*clamped, MapSize)
				p.OwnerID = bestDeflectTarget.ID
				p.VX = -p.VX * speedBoost
				p.VY = -p.VY * speedBoost
				p.BaseYaw = math.Atan2(p.VY, p.VX)
				p.OrigSpeedMps *= speedBoost
				if p.DmgMult <= 0 {
					p.DmgMult = 1.0
				}
				p.DmgMult *= speedBoost
				p.DistLeft = 18.0
				p.Burst = nil
				p.BurstWave = 0
				z.SoundPings = append(z.SoundPings, SoundPing{ID: w.allocID(), Kind: "deflect", X: bestDeflectTarget.X, Y: bestDeflectTarget.Y, TTL: 1.2})
				if !bestDeflectTarget.IsBot {
					w.pushLog(bestDeflectTarget.ID, "combat", "完美偏折并反弹敌方来袭弹道！")
				}
				deflected = true
			}
		}
		if deflected {
			continue
		}

		deleted := false
		if !overheadLob {
			hitPad := 0.2
			if p.RadiusM > hitPad {
				hitPad = p.RadiusM
			}
			var hitStack [16]projHitCandidate
			hits := hitStack[:0]
			for _, cid := range candIDs {
				if cid == p.OwnerID {
					continue
				}
				target := w.actors[cid]
				if target == nil || target.MapID != z.Meta.ID || !target.Alive || target.PhaseLeft > 0 || isTeleportInvuln(target) || areCombatAllies(owner, target) {
					continue
				}
				if p.HitIDs != nil && p.HitIDs[target.ID] {
					continue
				}
				tr := target.RadiusM
				if tr <= 0 {
					tr = ActorRadius
				}
				var proj float64
				var hit bool
				if stepDist > 1e-6 {
					proj, hit = segmentCircleHitTorus(prevX, prevY, dirX, dirY, maxTravel, target.X, target.Y, tr+hitPad)
				} else if TorusDistSq(p.X, p.Y, target.X, target.Y, MapSize) <= (tr+hitPad)*(tr+hitPad) {
					hit = true
					proj = 0
				}
				if hit {
					if hitWall && proj > maxTravel {
						continue
					}
					hits = append(hits, projHitCandidate{target: target, proj: proj, tr: tr})
				}
			}
			if len(hits) > 1 {
				sort.Slice(hits, func(i, j int) bool { return hits[i].proj < hits[j].proj })
			}
			for _, hc := range hits {
				target := hc.target
				if p.Kind == "cannon" {
					clamped := math.Min(math.Max(0, hc.proj), maxTravel)
					p.X = WrapCoord(prevX+dirX*clamped, MapSize)
					p.Y = WrapCoord(prevY+dirY*clamped, MapSize)
					w.detonateLobImpact(z, p)
					delete(z.Projectiles, pid)
					deleted = true
					break
				}
				if p.SharedHitIDs != nil {
					if p.SharedHitIDs[target.ID] {
						if p.NoPierce {
							delete(z.Projectiles, pid)
							deleted = true
							break
						}
						continue
					}
					p.SharedHitIDs[target.ID] = true
				}
				wk := p.WeaponKey
				if wk == "" {
					wk = "WG"
				}
				mult := p.DmgMult
				if mult <= 0 {
					mult = 1.0
				}
				enchantEx := ""
				if wk == "WC" && p.ArmedSkill == "c3_enchant" {
					enchantEx = w.resolveC3EnchantOnTriggerLocked(p, owner)
				}
				w.ResolveCombatHit(owner, target, CombatOpts{
					WeaponKey:        wk,
					DmgMult:          mult,
					WfSpFactor:       p.WfSpFactor,
					TrueDmg:          p.TrueDamage,
					ExtraEx:          p.Ailment,
					SourceLabel:      "弹道命中",
					ArmedSkill:       p.ArmedSkill,
					EnchantBonusEx:   enchantEx,
					SkipMiniBlastVFX: p.SkipMiniBlastFX,
					Burst:            p.Burst,
					BurstWave:        p.BurstWave,
				})
				if p.SlowSec > 0 && target.Alive {
					target.SlowLeft = math.Max(target.SlowLeft, p.SlowSec)
				}
				if p.PierceRemaining > 0 && !p.NoPierce {
					p.PierceRemaining--
					if p.HitIDs == nil {
						p.HitIDs = make(map[uint64]bool)
					}
					p.HitIDs[target.ID] = true
					continue
				}
				delete(z.Projectiles, pid)
				deleted = true
				break
			}
		}
		if deleted {
			continue
		}

		if hitWall {
			if p.Kind == "cannon" {
				backDist := math.Max(0, wallHitDist-0.1)
				p.X = WrapCoord(prevX+dirX*backDist, MapSize)
				p.Y = WrapCoord(prevY+dirY*backDist, MapSize)
				w.detonateLobImpact(z, p)
			}
			delete(z.Projectiles, pid)
			continue
		}
		if p.DistLeft <= 0 {
			if p.Lobbed {
				w.detonateLobImpact(z, p)
			} else if p.EndBlastRadiusM > 0 && owner != nil {
				w.detonateBarragePointLocked(z, owner, p.X, p.Y, p.EndBlastRadiusM, p.Color, CombatOpts{
					WeaponKey: p.WeaponKey, DmgMult: p.DmgMult, TrueDmg: p.TrueDamage, WfSpFactor: p.WfSpFactor, SourceLabel: "弹道终爆", ArmedSkill: p.ArmedSkill, Burst: p.Burst, BurstWave: p.BurstWave,
				}, p.SharedHitIDs)
			} else if p.ArmedSkill == "c3_enchant" && p.WeaponKey == "WC" {
				w.resolveC3EnchantOnTriggerLocked(p, owner)
			}
			delete(z.Projectiles, pid)
			continue
		}
	}
}

func (w *SimWorld) findHomingTarget(z *MapZone, p *Projectile) *Actor {
	curYaw := math.Atan2(p.VY, p.VX)
	var best *Actor
	bestD2 := 10.0 * 10.0
	owner := w.actors[p.OwnerID]
	var homBuf [32]uint64
	for _, cid := range z.Grid.QueryRadiusInto(p.X, p.Y, 10.0, homBuf[:0]) {
		if cid == p.OwnerID {
			continue
		}
		a := w.actors[cid]
		if a == nil || a.MapID != z.Meta.ID || !a.Alive || a.PhaseLeft > 0 || a.IsStealthing || areCombatAllies(owner, a) {
			continue
		}
		dx := WrapDelta(a.X-p.X, MapSize)
		dy := WrapDelta(a.Y-p.Y, MapSize)
		d2 := dx*dx + dy*dy
		if d2 > bestD2 {
			continue
		}
		ang := math.Atan2(dy, dx)
		if math.Abs(normalizeAngle(ang-curYaw)) <= 0.7 {
			bestD2 = d2
			best = a
		}
	}
	return best
}
