package engine

import (
	"math"
	"sort"
	"strings"

	"dts2d/internal/protocol"
)

func actorCollisionRadius(b *Actor) float64 {
	if b != nil && b.RadiusM > 0 {
		return b.RadiusM
	}
	return ActorRadius
}

func npcIdleResetState(prof *CompiledAIProfile) string {
	if prof != nil && prof.Patrol.Mode == "guard" {
		return NPCStateReturn
	}
	return NPCStateIdle
}

func (w *SimWorld) computeNpcIdleMoveLocked(z *MapZone, b *Actor, prof *CompiledAIProfile, stepDt float64) (mx, my, yaw float64) {
	if b.NPC == nil {
		return 0, 0, b.AimYaw
	}
	patrol := prof.Patrol
	if patrol.Mode == "guard" {
		dx := WrapDelta(b.NPC.HomeX-b.X, MapSize)
		dy := WrapDelta(b.NPC.HomeY-b.Y, MapSize)
		if dist := math.Hypot(dx, dy); dist > 2.2 {
			b.NPC.State = NPCStateReturn
			retSpd := patrol.ReturnSpeedScale
			if retSpd <= 0 {
				return 0, 0, b.AimYaw
			}
			return (dx / dist) * retSpd, (dy / dist) * retSpd, math.Atan2(dy, dx)
		}
		b.NPC.State = NPCStateIdle
		if patrol.SpeedScale == 0 {
			return 0, 0, b.AimYaw
		}
		scanRate := patrol.ScanRate
		if scanRate <= 0 {
			scanRate = 0.40
		}
		lookYaw := normalizeAngle(b.AimYaw + math.Sin(b.BotPatrolAngle)*stepDt*scanRate)
		return 0, 0, lookYaw
	}

	if patrol.Mode == "orbit_target" {
		b.NPC.State = NPCStateIdle
		if mx, my, yaw, ok := w.computeNpcOrbitMoveLocked(z, b, patrol.OrbitRadiusM, patrol.SpeedScale); ok {
			return mx, my, yaw
		}
	}

	b.NPC.State = NPCStateIdle
	if b.NPC.IdlePauseLeft > 0 {
		b.NPC.IdlePauseLeft -= stepDt
		if b.NPC.IdlePauseLeft < 0 {
			b.NPC.IdlePauseLeft = 0
		}
		return 0, 0, b.AimYaw
	}

	reachR := 1.4
	if b.NPC.HasIdleTarget {
		if b.NPC.IdleTargetTTL > 0 {
			b.NPC.IdleTargetTTL -= stepDt
			if b.NPC.IdleTargetTTL <= 0 {
				b.NPC.HasIdleTarget = false
				b.NPC.IdleTargetTTL = 0
			}
		}
	}
	if b.NPC.HasIdleTarget {
		dx := WrapDelta(b.NPC.IdleTargetX-b.X, MapSize)
		dy := WrapDelta(b.NPC.IdleTargetY-b.Y, MapSize)
		if math.Hypot(dx, dy) <= reachR {
			b.NPC.HasIdleTarget = false
			b.NPC.IdleTargetTTL = 0
			b.NPC.IdlePauseLeft = npcRandRange(b.NPC, b.ID, patrol.PauseMinSec, patrol.PauseMaxSec)
			return 0, 0, b.AimYaw
		}
	}

	if !b.NPC.HasIdleTarget {
		roamMin, roamMax := patrol.RoamMinM, patrol.RoamMaxM
		if roamMax <= roamMin {
			roamMin, roamMax = 5.0, 12.0
		}
		anchorX, anchorY := b.X, b.Y
		if patrol.HomePullChance > 0 && npcRandFloat(b.NPC, b.ID) < patrol.HomePullChance {
			anchorX, anchorY = b.NPC.HomeX, b.NPC.HomeY
		}
		clearR := actorCollisionRadius(b) + 0.35
		ttl := patrol.IdleTargetTTLSec
		if ttl <= 0 {
			ttl = 12.0
		}
		if patrol.Mode == "roam_sparse" {
			if cx, cy, ok := w.computeNpcSparseRoamTargetLocked(z, b, anchorX, anchorY, roamMin, roamMax, clearR); ok {
				b.NPC.IdleTargetX = cx
				b.NPC.IdleTargetY = cy
				b.NPC.HasIdleTarget = true
				b.NPC.IdleTargetTTL = ttl
			}
		} else {
			for attempt := 0; attempt < 8; attempt++ {
				ang := npcRandFloat(b.NPC, b.ID) * math.Pi * 2
				dist := roamMin + npcRandFloat(b.NPC, b.ID)*(roamMax-roamMin)
				candX := WrapCoord(anchorX+math.Cos(ang)*dist, MapSize)
				candY := WrapCoord(anchorY+math.Sin(ang)*dist, MapSize)
				if z == nil || !circleHitsAnyObstacle(z, candX, candY, clearR) {
					b.NPC.IdleTargetX = candX
					b.NPC.IdleTargetY = candY
					b.NPC.HasIdleTarget = true
					b.NPC.IdleTargetTTL = ttl
					break
				}
			}
		}
		if !b.NPC.HasIdleTarget {
			b.NPC.IdleTargetX = WrapCoord(b.X+math.Cos(b.BotPatrolAngle)*4.0, MapSize)
			b.NPC.IdleTargetY = WrapCoord(b.Y+math.Sin(b.BotPatrolAngle)*4.0, MapSize)
			b.NPC.HasIdleTarget = true
			b.NPC.IdleTargetTTL = ttl
		}
	}

	dx := WrapDelta(b.NPC.IdleTargetX-b.X, MapSize)
	dy := WrapDelta(b.NPC.IdleTargetY-b.Y, MapSize)
	dist := math.Hypot(dx, dy)
	if dist < 1e-4 {
		return 0, 0, b.AimYaw
	}
	if wx, wy, detour := w.computeCornerWaypointLocked(z, b, b.NPC.IdleTargetX, b.NPC.IdleTargetY, stepDt); detour {
		dx = WrapDelta(wx-b.X, MapSize)
		dy = WrapDelta(wy-b.Y, MapSize)
		if d := math.Hypot(dx, dy); d > 1e-4 {
			dist = d
		}
	}
	spdScale := patrol.SpeedScale
	if spdScale <= 0 {
		spdScale = 0.55
	}
	return (dx / dist) * spdScale, (dy / dist) * spdScale, math.Atan2(dy, dx)
}

func (w *SimWorld) steerAroundObstaclesLocked(z *MapZone, b *Actor, desiredX, desiredY, stepDt float64) (float64, float64) {
	mag := math.Hypot(desiredX, desiredY)
	if b.NPC != nil {
		if mag <= 0.15 {
			b.NPC.StuckSec = 0
		} else if b.NPC.HasLastPos {
			moved := math.Hypot(WrapDelta(b.X-b.NPC.LastX, MapSize), WrapDelta(b.Y-b.NPC.LastY, MapSize))
			minMove := 0.04 * (stepDt / Dt)
			if moved < minMove {
				b.NPC.StuckSec += stepDt
			}
		}
	}
	if z == nil || mag < 1e-4 {
		return desiredX, desiredY
	}
	nx, ny := desiredX/mag, desiredY/mag
	r := actorCollisionRadius(b)
	probeDist := r + 0.95
	aheadX := WrapCoord(b.X+nx*probeDist, MapSize)
	aheadY := WrapCoord(b.Y+ny*probeDist, MapSize)
	blocked := circleHitsAnyObstacle(z, aheadX, aheadY, r+0.08)

	if b.NPC != nil && !blocked {
		// Decay stuck timer only when moving forward cleanly or not pinned.
		if !b.NPC.HasLastPos {
			b.NPC.StuckSec = 0
		} else if math.Hypot(WrapDelta(b.X-b.NPC.LastX, MapSize), WrapDelta(b.Y-b.NPC.LastY, MapSize)) >= 0.04*(stepDt/Dt) {
			b.NPC.StuckSec = 0
		}
	}
	if !blocked {
		return desiredX, desiredY
	}

	baseAng := math.Atan2(ny, nx)
	sign := b.BotStrafeDir
	if b.NPC != nil && b.NPC.SteerAvoidLeft > 0 && b.NPC.SteerAvoidDir != 0 {
		sign = b.NPC.SteerAvoidDir
	}
	if sign == 0 {
		sign = 1
	}
	for _, deg := range []float64{38, 72, 108, 145} {
		for _, s := range []float64{sign, -sign} {
			candAng := baseAng + s*(deg*math.Pi/180.0)
			cx, cy := math.Cos(candAng), math.Sin(candAng)
			px := WrapCoord(b.X+cx*probeDist, MapSize)
			py := WrapCoord(b.Y+cy*probeDist, MapSize)
			if !circleHitsAnyObstacle(z, px, py, r+0.08) {
				if b.NPC != nil {
					b.NPC.SteerAvoidDir = s
					if b.NPC.SteerAvoidLeft <= 0 {
						b.NPC.SteerAvoidLeft = npcRandRange(b.NPC, b.ID, 0.6, 1.1)
					}
				}
				if deg >= 70 && b.BotStrafeTimer < 0.8 {
					b.BotStrafeDir = s
					b.BotStrafeTimer = 1.4
				}
				return cx * mag, cy * mag
			}
		}
	}
	bx := WrapCoord(b.X-nx*probeDist, MapSize)
	by := WrapCoord(b.Y-ny*probeDist, MapSize)
	if !circleHitsAnyObstacle(z, bx, by, r+0.05) {
		return -nx * mag * 0.7, -ny * mag * 0.7
	}
	return 0, 0
}

func (w *SimWorld) computeNpcSeparationLocked(z *MapZone, b *Actor, sepR float64) (float64, float64) {
	if z == nil || sepR <= 0 || len(z.Actors) <= 1 {
		return 0, 0
	}
	var buf [16]uint64
	ids := z.Grid.QueryRadiusInto(b.X, b.Y, sepR, buf[:0])
	var sx, sy float64
	sepR2 := sepR * sepR
	for _, oid := range ids {
		if oid == b.ID {
			continue
		}
		other := w.actors[oid]
		if other == nil || !other.Alive || !other.IsBot || other.MapID != b.MapID || !areCombatAllies(b, other) {
			continue
		}
		dx := WrapDelta(b.X-other.X, MapSize)
		dy := WrapDelta(b.Y-other.Y, MapSize)
		d2 := dx*dx + dy*dy
		if d2 <= 1e-6 || d2 >= sepR2 {
			continue
		}
		d := math.Sqrt(d2)
		weight := (sepR - d) / sepR
		sx += (dx / d) * weight
		sy += (dy / d) * weight
	}
	mag := math.Hypot(sx, sy)
	if mag > 0.55 {
		sx = sx / mag * 0.55
		sy = sy / mag * 0.55
	}
	return sx, sy
}

func (w *SimWorld) fireBossDanmaku(z *MapZone, b *Actor) {
	prof := w.gd.Weapons.Profiles["WG"]
	rate := npcAttackSpeedMult(b)
	b.AttackCD = 1.25 / rate
	for _, off := range []float64{-0.32, -0.16, 0, 0.16, 0.32} {
		w.spawnProjectile(z, b, "bullet", b.AimYaw+off, prof.ProjectileMps*0.55, 16.0, "WG", 0.65, 0, 0, "", 0)
	}
	z.SoundPings = append(z.SoundPings, SoundPing{ID: w.allocID(), Kind: "gunshot", X: b.X, Y: b.Y, TTL: 1.8})
}

func (w *SimWorld) scanNpcTargetLocked(z *MapZone, b *Actor, prof *CompiledAIProfile, disp string, provokedID uint64) *Actor {
	if disp == DispositionPassive {
		return nil
	}
	basePassiveR, baseAggroR := JudgeBotAggroRadii(b.Tier, b.NpcType, b.Evolved)
	if prof.PassiveSightM > 0 {
		basePassiveR = prof.PassiveSightM
	}
	if prof.AggroLeashM > 0 {
		baseAggroR = prof.AggroLeashM
	}
	if b.NPC != nil && b.NPC.ProvokeBonusLeft > 0 && prof.Perception.ProvokeLeashMult > 1.0 {
		baseAggroR *= prof.Perception.ProvokeLeashMult
	}
	weatherMult := WeatherVisionMult(w.Match.WeatherID)
	var nearest *Actor
	bestD2 := math.MaxFloat64

	evalCandidate := func(cand *Actor) {
		if cand == nil || !cand.Alive || cand.MapID != b.MapID || cand.ID == b.ID {
			return
		}
		if b.Faction == FactionFriendly && cand.IsBot && cand.Faction == FactionNeutral {
			return
		}
		if areCombatAllies(b, cand) || isActorPhasedOrGhost(cand) {
			return
		}
		d2 := TorusDistSq(b.X, b.Y, cand.X, cand.Y, MapSize)
		stealthScale := JudgeBotAggroScale(cand.ClubID, cand.SkillLevels["c5_sneak"], cand.Level, cand.SkillChoices["c5_focus"])
		effPassive, effAggro := JudgeEffectiveVisionRadii(basePassiveR, baseAggroR, weatherMult, stealthScale, prof.Perception.WeatherScaled)
		if w.isHiddenFrom(cand, b, d2) || d2 >= bestD2 || d2 >= effAggro*effAggro {
			return
		}
		if cand.ID == provokedID {
			bestD2 = d2
			nearest = cand
			return
		}
		if disp == DispositionAggressive && d2 <= effPassive*effPassive &&
			JudgeInFovCone(b.X, b.Y, b.AimYaw, cand.X, cand.Y, prof.Perception.FovDeg) {
			bestD2 = d2
			nearest = cand
		}
	}

	if b.Faction == FactionFriendly {
		if z != nil {
			for _, cand := range z.Actors {
				if cand.IsBot {
					evalCandidate(cand)
				}
			}
		}
		return nearest
	}

	candidates := w.humanActors
	if w.humanActorsSynced || len(candidates) > 0 {
		for _, cand := range candidates {
			evalCandidate(cand)
		}
	} else {
		for _, cand := range w.actors {
			if !cand.IsBot {
				evalCandidate(cand)
			}
		}
	}
	if b.Faction == FactionHostileAll && z != nil {
		for _, cand := range z.Actors {
			if cand.IsBot {
				evalCandidate(cand)
			}
		}
	}
	return nearest
}

func (w *SimWorld) driveBot(b *Actor) {
	w.driveBotWithDt(b, Dt)
}

func (w *SimWorld) driveBotWithDt(b *Actor, stepDt float64) {
	if stepDt <= 0 {
		stepDt = Dt
	}
	z := w.zones[b.MapID]
	prof := w.resolveActorAIProfile(b)
	arch := prof.Archetype
	if arch == "" {
		arch = npcAIArchetype(b)
	}
	disp := effectiveActorDisposition(b, prof)

	angStep := 0.42
	switch arch {
	case "guard":
		angStep = 0.28
	case "skirmisher":
		angStep = 0.56
	case "hunter":
		angStep = 0.36
	}
	b.BotPatrolAngle += stepDt * angStep
	b.BotThinkTimer -= stepDt
	b.BotStrafeTimer -= stepDt
	if b.BotStrafeTimer <= 0 {
		b.BotStrafeTimer = npcRandRange(b.NPC, b.ID, prof.Combat.StrafeFlipMinSec, prof.Combat.StrafeFlipMaxSec)
		if b.BotStrafeDir >= 0 {
			b.BotStrafeDir = -1
		} else {
			b.BotStrafeDir = 1
		}
	}

	decTimer := func(v *float64) {
		if *v > 0 {
			*v -= stepDt
			if *v < 0 {
				*v = 0
			}
		}
	}

	var provokedID uint64
	if b.NPC != nil {
		decTimer(&b.NPC.ProvokeBonusLeft)
		decTimer(&b.NPC.SteerAvoidLeft)
		decTimer(&b.NPC.DecisionCooldown)
		if b.NpcType == 15 {
			w.stepSanmaAILocked(b, stepDt)
		}
		w.stepNpcWanderBroadcastLocked(b, prof, stepDt)
		if disp == DispositionPassive {
			b.NPC.AggroTargetID = 0
			b.NPC.AggroTimer = 0
			b.NPC.ProvokeBonusLeft = 0
			b.NPC.HasLastSeen = false
			b.NPC.AlertLeft = 0
		} else if b.NPC.AggroTargetID != 0 {
			tgt := w.actors[b.NPC.AggroTargetID]
			if tgt == nil || !tgt.Alive || tgt.MapID != b.MapID || isActorPhasedOrGhost(tgt) || areCombatAllies(b, tgt) {
				b.NPC.AggroTargetID = 0
				b.NPC.AggroTimer = 0
				b.NPC.ProvokeBonusLeft = 0
				b.NPC.HasLastSeen = false
				b.NPC.AlertLeft = 0
				if b.NPC.State == NPCStateCombat || b.NPC.State == NPCStateAlert {
					b.NPC.State = npcIdleResetState(prof)
				}
			} else if w.isHiddenFrom(tgt, b, TorusDistSq(b.X, b.Y, tgt.X, tgt.Y, MapSize)) {
				// Immediately drop live target lock on LOS/bush/smoke break while keeping frozen last-seen memory.
				b.NPC.AggroTargetID = 0
				b.NPC.AggroTimer = 0
				if b.NPC.HasLastSeen {
					memSec := prof.Perception.AlertMemorySec
					if memSec <= 0 {
						memSec = 3.0
					}
					b.NPC.AlertLeft = math.Max(b.NPC.AlertLeft, memSec)
					b.NPC.State = NPCStateAlert
				} else if b.NPC.State == NPCStateCombat {
					b.NPC.State = npcIdleResetState(prof)
				}
			}
		}
		if b.NPC.AggroTimer > 0 {
			b.NPC.AggroTimer -= stepDt
			if b.NPC.AggroTimer <= 0 {
				b.NPC.AggroTimer = 0
				b.NPC.AggroTargetID = 0
			}
		}
		provokedID = b.NPC.AggroTargetID
	}

	var nearest *Actor
	fleeing := b.NPC != nil && b.NPC.State == NPCStateFlee
	displaced := b.NPC != nil && b.NPC.HasLastPos && TorusDistSq(b.X, b.Y, b.NPC.LastX, b.NPC.LastY, MapSize) > 0.64
	if !fleeing && disp != DispositionPassive && (b.NPC == nil || b.NPC.DecisionCooldown <= 0 || stepDt > Dt || b.NPC.State == NPCStateCombat || provokedID != 0 || displaced) {
		nearest = w.scanNpcTargetLocked(z, b, prof, disp, provokedID)
		if b.NPC != nil && prof.Perception.DecisionStepSec > 0 {
			b.NPC.DecisionCooldown = prof.Perception.DecisionStepSec * npcRandRange(b.NPC, b.ID, 0.8, 1.2)
		}
	}

	finalizeMoveAndYaw := func(desiredMX, desiredMY, desiredYaw float64, actionBit uint32, aimDistM float64, maxTurnRate float64) {
		steeredMX, steeredMY := w.steerAroundObstaclesLocked(z, b, desiredMX, desiredMY, stepDt)
		if b.NPC != nil {
			alpha := math.Min(1.0, stepDt*8.5)
			b.NPC.SmoothMoveX += (steeredMX - b.NPC.SmoothMoveX) * alpha
			b.NPC.SmoothMoveY += (steeredMY - b.NPC.SmoothMoveY) * alpha
			if math.Hypot(desiredMX, desiredMY) < 0.01 && math.Hypot(b.NPC.SmoothMoveX, b.NPC.SmoothMoveY) < 0.05 {
				b.NPC.SmoothMoveX = 0
				b.NPC.SmoothMoveY = 0
			}
			steeredMX, steeredMY = b.NPC.SmoothMoveX, b.NPC.SmoothMoveY
			b.NPC.LastX = b.X
			b.NPC.LastY = b.Y
			b.NPC.HasLastPos = true
		}
		diff := normalizeAngle(desiredYaw - b.AimYaw)
		maxStep := maxTurnRate * stepDt
		if diff > maxStep {
			diff = maxStep
		} else if diff < -maxStep {
			diff = -maxStep
		}
		smoothYaw := normalizeAngle(b.AimYaw + diff)
		b.LastInput = protocol.InputFrame{
			MoveX:     steeredMX,
			MoveY:     steeredMY,
			AimYaw:    smoothYaw,
			ActionBit: actionBit,
			AimDistM:  aimDistM,
		}
	}

	if nearest == nil {
		if b.NPC != nil {
			b.NPC.CombatMoveMode = 0
			if b.NPC.State == NPCStateFlee {
				if mx, my, yaw, active := w.computeNpcFleeMoveLocked(b, stepDt); active {
					sepX, sepY := w.computeNpcSeparationLocked(z, b, prof.Combat.SeparationRadiusM)
					finalizeMoveAndYaw(mx+sepX, my+sepY, yaw, 0, 0, prof.Combat.CombatTurnRate)
					return
				}
			}
			if b.NPC.StuckSec >= 0.85 {
				b.NPC.HasIdleTarget = false
				b.NPC.IdleTargetTTL = 0
				b.NPC.StuckSec = 0
			}
			if b.NPC.State == NPCStateAlert && b.NPC.HasLastSeen && b.NPC.AlertLeft > 0 {
				b.NPC.AlertLeft -= stepDt
				adx := WrapDelta(b.NPC.LastSeenX-b.X, MapSize)
				ady := WrapDelta(b.NPC.LastSeenY-b.Y, MapSize)
				dist := math.Hypot(adx, ady)
				var mx, my, yaw float64
				if dist > 1.5 {
					spd := prof.Patrol.SpeedScale
					if spd <= 0 {
						spd = 0.65
					}
					mx, my = (adx/dist)*spd, (ady/dist)*spd
					yaw = math.Atan2(ady, adx)
				} else {
					scanRate := prof.Patrol.ScanRate
					if scanRate <= 0 {
						scanRate = 0.40
					}
					yaw = normalizeAngle(b.AimYaw + math.Sin(b.BotPatrolAngle)*stepDt*scanRate*1.5)
				}
				if b.NPC.AlertLeft <= 0 {
					b.NPC.AlertLeft = 0
					b.NPC.HasLastSeen = false
					b.NPC.State = npcIdleResetState(prof)
				}
				sepX, sepY := w.computeNpcSeparationLocked(z, b, prof.Combat.SeparationRadiusM)
				finalizeMoveAndYaw(mx+sepX, my+sepY, yaw, 0, 0, prof.Combat.IdleTurnRate)
				return
			}
		}
		mx, my, yaw := w.computeNpcIdleMoveLocked(z, b, prof, stepDt)
		sepX, sepY := w.computeNpcSeparationLocked(z, b, prof.Combat.SeparationRadiusM)
		repX, repY := w.computeNpcSameTierRepelLocked(z, b, prof.Patrol.RepelSameTierRadiusM)
		finalizeMoveAndYaw(mx+sepX+repX, my+sepY+repY, yaw, 0, 0, prof.Combat.IdleTurnRate)
		return
	}

	if b.NPC != nil {
		b.NPC.State = NPCStateCombat
		b.NPC.LastSeenX = nearest.X
		b.NPC.LastSeenY = nearest.Y
		b.NPC.HasLastSeen = true
		memSec := prof.Perception.AlertMemorySec
		if memSec <= 0 {
			memSec = 3.0
		}
		b.NPC.AlertLeft = memSec
		b.NPC.IdlePauseLeft = 0
	}

	dx := WrapDelta(nearest.X-b.X, MapSize)
	dy := WrapDelta(nearest.Y-b.Y, MapSize)
	dist := math.Hypot(dx, dy)
	if dist < 1e-4 {
		dist = 1e-4
	}
	fx, fy := dx/dist, dy/dist
	if b.BotStrafeDir == 0 {
		b.BotStrafeDir = 1
	}
	sx, sy := -fy*b.BotStrafeDir, fx*b.BotStrafeDir
	clearR := actorCollisionRadius(b) + 0.2
	if z != nil && b.BotStrafeTimer < 1.2 {
		checkX := WrapCoord(b.X+sx*1.3, MapSize)
		checkY := WrapCoord(b.Y+sy*1.3, MapSize)
		if circleHitsAnyObstacle(z, checkX, checkY, clearR) {
			oppX := WrapCoord(b.X-sx*1.3, MapSize)
			oppY := WrapCoord(b.Y-sy*1.3, MapSize)
			if !circleHitsAnyObstacle(z, oppX, oppY, clearR) {
				b.BotStrafeDir = -b.BotStrafeDir
				b.BotStrafeTimer = npcRandRange(b.NPC, b.ID, 1.2, 1.8)
				sx, sy = -sx, -sy
			}
		}
	}

	desiredYaw := math.Atan2(dy, dx)
	wepKey := w.equippedWeaponKey(b)
	ranges := JudgeBotWeaponRanges(wepKey)

	mode := 0
	if b.NPC != nil {
		mode = b.NPC.CombatMoveMode
	}
	mode = JudgeBotCombatMoveMode(mode, dist, arch, ranges)
	if b.NPC != nil {
		b.NPC.CombatMoveMode = mode
	}

	dmx, dmy := JudgeBotDesiredStrafe(arch, mode, fx, fy, sx, sy)
	if mode == 1 {
		if wx, wy, detour := w.computeCornerWaypointLocked(z, b, nearest.X, nearest.Y, stepDt); detour {
			wdx := WrapDelta(wx-b.X, MapSize)
			wdy := WrapDelta(wy-b.Y, MapSize)
			if wd := math.Hypot(wdx, wdy); wd > 1e-4 {
				dmx, dmy = wdx/wd, wdy/wd
			}
		}
	}
	if prof.Combat.MoveStyle == "hold" {
		dmx, dmy = 0, 0
	} else if mode == -1 && prof.Combat.RetreatSpeedScale > 0 && prof.Combat.RetreatSpeedScale < 1.0 {
		dmx *= prof.Combat.RetreatSpeedScale
		dmy *= prof.Combat.RetreatSpeedScale
	} else if mode == -1 && prof.Combat.RetreatSpeedScale == 0 {
		dmx, dmy = 0, 0
	}
	sepX, sepY := w.computeNpcSeparationLocked(z, b, prof.Combat.SeparationRadiusM)
	repX, repY := w.computeNpcSameTierRepelLocked(z, b, prof.Patrol.RepelSameTierRadiusM)
	dmx += sepX + repX
	dmy += sepY + repY

	var actionBit uint32
	if prof.Combat.AllowMobility && b.MobilityCD == 0 && w.isClubWeaponMatched(b) {
		if (ranges.IsCloseMelee && dist > 3.2 && dist < 7.5) || (!ranges.IsCloseMelee && dist < 3.5) {
			actionBit |= protocol.ActionMobilityTap
		}
	}

	shotBlocked := false
	if prof.Combat.RequireClearShot && wepKey != "WD" && z != nil && dist > 0.35 {
		if rayDist := dist - 0.2; rayDist > 0.1 {
			shotBlocked = segmentBlockedByObstacle(z, b.X, b.Y, fx, fy, rayDist)
		}
	}
	if shotBlocked {
		// Peek laterally around low cover instead of dumping shots into the obstacle.
		dmx = sx*0.85 + fx*0.35 + sepX
		dmy = sy*0.85 + fy*0.35 + sepY
	}

	aimDistM := math.Min(11.5, math.Max(2.0, dist))
	cadence := JudgeBotAttackCadence(b.Tier)
	rate := npcAttackSpeedMult(b)
	nextThink := func() float64 {
		j := prof.Combat.CadenceJitterPct
		if j <= 0 {
			return cadence / rate
		}
		return (cadence * npcRandRange(b.NPC, b.ID, 1.0-j, 1.0+j)) / rate
	}

	// Modular NPC Skill Driver (shared battle/active skills + NPC-exclusive modules).
	if w.stepNpcSkillDriverLocked(z, b, nearest, stepDt) {
		finalizeMoveAndYaw(dmx*0.25, dmy*0.25, desiredYaw, actionBit, aimDistM, prof.Combat.CombatTurnRate)
		return
	}

	// Data-driven Boss telegraphed sequences (replaces hardcoded fireBossDanmaku).
	if w.stepBossSequenceLocked(z, b, nearest, prof, stepDt) {
		finalizeMoveAndYaw(dmx*0.35, dmy*0.35, desiredYaw, actionBit, aimDistM, prof.Combat.CombatTurnRate)
		return
	}

	if b.BotThinkTimer <= 0 && b.AttackCD == 0 && dist <= ranges.AtkRange && !shotBlocked {
		bClub := w.gd.ClubsByID[b.ClubID]
		if prof.Combat.AllowActive && (b.Tier == "artisan" || b.Tier == "boss") && b.ActiveCD == 0 && bClub != nil && bClub.Active.ID != "" && w.isClubWeaponMatched(b) && !strings.HasPrefix(wepKey, "WD") {
			actionBit |= protocol.ActionActive
		} else {
			skipAttack := false
			if wepKey == "WD" && z != nil {
				botDeployed := 0
				hasArmingOrCovering := false
				for _, m := range z.Mines {
					if m.OwnerID == b.ID {
						botDeployed++
						covRad := m.RadiusM * 1.15
						if m.ArmLeft > 0 || TorusDistSq(m.X, m.Y, nearest.X, nearest.Y, MapSize) <= covRad*covRad {
							hasArmingOrCovering = true
						}
					}
				}
				if botDeployed >= w.maxDeployedMines(b) && hasArmingOrCovering {
					skipAttack = true
				}
			}
			if !skipAttack {
				actionBit |= protocol.ActionAttack
			}
		}
		b.BotThinkTimer = nextThink()
	} else if dist > ranges.AtkRange+0.5 {
		w.triggerNpcOutOfRangeSpeechLocked(b, nearest)
	}

	if wepKey == "WD" && z != nil {
		for _, m := range z.Mines {
			if m.OwnerID == b.ID && m.ArmLeft == 0 && TorusDistSq(m.X, m.Y, nearest.X, nearest.Y, MapSize) <= m.RadiusM*m.RadiusM {
				w.detonateMinesLocked(b)
				break
			}
		}
	}

	finalizeMoveAndYaw(dmx, dmy, desiredYaw, actionBit, aimDistM, prof.Combat.CombatTurnRate)
}

// AllBotsSummary returns live bot ActorViews across all maps for tests and diagnostics.
func (w *SimWorld) AllBotsSummary() []protocol.ActorView {
	w.mu.Lock()
	defer w.mu.Unlock()
	var out []protocol.ActorView
	for _, a := range w.actors {
		if a.IsBot && a.Alive {
			v := w.toActorView(a, true)
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
