package engine

import (
	"math"
	"sort"
	"strings"

	"dts2d/internal/protocol"
)

func (w *SimWorld) computeNpcIdleMoveLocked(z *MapZone, b *Actor, arch string) (mx, my, yaw float64) {
	if b.NPC == nil {
		return 0, 0, b.AimYaw
	}
	if arch == "guard" {
		dx := WrapDelta(b.NPC.HomeX-b.X, MapSize)
		dy := WrapDelta(b.NPC.HomeY-b.Y, MapSize)
		if dist := math.Hypot(dx, dy); dist > 2.2 {
			return dx / dist, dy / dist, math.Atan2(dy, dx)
		}
		lookYaw := normalizeAngle(b.AimYaw + math.Sin(b.BotPatrolAngle)*Dt*0.4)
		return 0, 0, lookYaw
	}

	if b.NPC.IdlePauseLeft > 0 {
		b.NPC.IdlePauseLeft -= Dt
		if b.NPC.IdlePauseLeft < 0 {
			b.NPC.IdlePauseLeft = 0
		}
		return 0, 0, b.AimYaw
	}

	reachR := 1.4
	needNewTarget := !b.NPC.HasIdleTarget
	if b.NPC.HasIdleTarget {
		dx := WrapDelta(b.NPC.IdleTargetX-b.X, MapSize)
		dy := WrapDelta(b.NPC.IdleTargetY-b.Y, MapSize)
		if math.Hypot(dx, dy) <= reachR {
			b.NPC.HasIdleTarget = false
			if arch == "patrol" {
				b.NPC.IdlePauseLeft = 0.7 + w.rng.Float64()*0.9
			} else {
				b.NPC.IdlePauseLeft = 0.25 + w.rng.Float64()*0.45
			}
			return 0, 0, b.AimYaw
		}
	}

	if needNewTarget {
		roamMin, roamMax := 5.0, 12.0
		if arch == "skirmisher" {
			roamMin, roamMax = 7.0, 16.0
		} else if arch == "hunter" {
			roamMin, roamMax = 9.0, 22.0
		}
		anchorX, anchorY := b.X, b.Y
		if arch == "patrol" && w.rng.Float64() < 0.35 {
			anchorX, anchorY = b.NPC.HomeX, b.NPC.HomeY
		}
		for attempt := 0; attempt < 8; attempt++ {
			ang := w.rng.Float64() * math.Pi * 2
			dist := roamMin + w.rng.Float64()*(roamMax-roamMin)
			candX := WrapCoord(anchorX+math.Cos(ang)*dist, MapSize)
			candY := WrapCoord(anchorY+math.Sin(ang)*dist, MapSize)
			if z == nil || !circleHitsAnyObstacle(z, candX, candY, ActorRadius+0.4) {
				b.NPC.IdleTargetX = candX
				b.NPC.IdleTargetY = candY
				b.NPC.HasIdleTarget = true
				break
			}
		}
		if !b.NPC.HasIdleTarget {
			b.NPC.IdleTargetX = WrapCoord(b.X+math.Cos(b.BotPatrolAngle)*4.0, MapSize)
			b.NPC.IdleTargetY = WrapCoord(b.Y+math.Sin(b.BotPatrolAngle)*4.0, MapSize)
			b.NPC.HasIdleTarget = true
		}
	}

	dx := WrapDelta(b.NPC.IdleTargetX-b.X, MapSize)
	dy := WrapDelta(b.NPC.IdleTargetY-b.Y, MapSize)
	dist := math.Hypot(dx, dy)
	if dist < 1e-4 {
		return 0, 0, b.AimYaw
	}
	spdScale := 0.55
	if arch == "skirmisher" {
		spdScale = 0.72
	} else if arch == "hunter" {
		spdScale = 0.85
	}
	return (dx / dist) * spdScale, (dy / dist) * spdScale, math.Atan2(dy, dx)
}

func (w *SimWorld) steerAroundObstaclesLocked(z *MapZone, b *Actor, desiredX, desiredY float64) (float64, float64) {
	mag := math.Hypot(desiredX, desiredY)
	if z == nil || mag < 1e-4 {
		return desiredX, desiredY
	}
	nx, ny := desiredX/mag, desiredY/mag
	r := b.RadiusM
	if r <= 0 {
		r = ActorRadius
	}
	probeDist := r + 0.95
	aheadX := WrapCoord(b.X+nx*probeDist, MapSize)
	aheadY := WrapCoord(b.Y+ny*probeDist, MapSize)
	blocked := circleHitsAnyObstacle(z, aheadX, aheadY, r+0.08)

	if b.NPC != nil {
		if blocked {
			b.NPC.StuckSec += Dt
		} else {
			b.NPC.StuckSec = 0
		}
	}
	if !blocked {
		return desiredX, desiredY
	}

	baseAng := math.Atan2(ny, nx)
	sign := b.BotStrafeDir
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
				if deg >= 70 && b.BotStrafeTimer < 0.8 {
					b.BotStrafeDir = s
					b.BotStrafeTimer = 1.4
				}
				return cx * mag, cy * mag
			}
		}
	}
	// Emergency backstep if boxed into a corner
	bx := WrapCoord(b.X-nx*probeDist, MapSize)
	by := WrapCoord(b.Y-ny*probeDist, MapSize)
	if !circleHitsAnyObstacle(z, bx, by, r+0.05) {
		return -nx * mag * 0.7, -ny * mag * 0.7
	}
	return 0, 0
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

func (w *SimWorld) driveBot(b *Actor) {
	z := w.zones[b.MapID]
	arch := npcAIArchetype(b)
	angStep := 0.42
	switch arch {
	case "guard":
		angStep = 0.28
	case "skirmisher":
		angStep = 0.56
	case "hunter":
		angStep = 0.36
	}
	b.BotPatrolAngle += Dt * angStep
	b.BotThinkTimer -= Dt
	b.BotStrafeTimer -= Dt
	if b.BotStrafeTimer <= 0 {
		baseStrafe := 1.75 + float64(b.ID%4)*0.2
		if arch == "skirmisher" {
			baseStrafe = 1.35 + float64(b.ID%3)*0.2
		} else if arch == "hunter" {
			baseStrafe = 1.55 + float64(b.ID%3)*0.25
		}
		b.BotStrafeTimer = baseStrafe
		if b.BotStrafeDir >= 0 {
			b.BotStrafeDir = -1
		} else {
			b.BotStrafeDir = 1
		}
	}

	var provokedID uint64
	if b.NPC != nil {
		if b.NPC.AggroTargetID != 0 {
			tgt := w.actors[b.NPC.AggroTargetID]
			if tgt == nil || !tgt.Alive || tgt.MapID != b.MapID || isActorPhasedOrGhost(tgt) ||
				w.isHiddenFrom(tgt, b, TorusDistSq(b.X, b.Y, tgt.X, tgt.Y, MapSize)) {
				b.NPC.AggroTargetID = 0
				b.NPC.AggroTimer = 0
			}
		}
		if b.NPC.AggroTimer > 0 {
			b.NPC.AggroTimer -= Dt
			if b.NPC.AggroTimer <= 0 {
				b.NPC.AggroTimer = 0
				b.NPC.AggroTargetID = 0
			}
		}
		provokedID = b.NPC.AggroTargetID
	}

	passiveR, aggroR := JudgeBotAggroRadii(b.Tier, b.NpcType, b.Evolved)
	var nearest *Actor
	bestD2 := aggroR * aggroR
	candidates := w.humanActors
	if w.humanActorsSynced || len(candidates) > 0 {
		for _, cand := range candidates {
			if !cand.Alive || cand.MapID != b.MapID {
				continue
			}
			d2 := TorusDistSq(b.X, b.Y, cand.X, cand.Y, MapSize)
			scale := JudgeBotAggroScale(cand.ClubID, cand.SkillLevels["c5_sneak"], cand.Level, cand.SkillChoices["c5_focus"])
			effPassive := passiveR * scale
			effAggro := aggroR * scale
			if w.isHiddenFrom(cand, b, d2) || d2 >= bestD2 || d2 >= effAggro*effAggro {
				continue
			}
			if cand.ID == provokedID || d2 <= effPassive*effPassive {
				bestD2 = d2
				nearest = cand
			}
		}
	} else {
		for _, cand := range w.actors {
			if cand.IsBot || !cand.Alive || cand.MapID != b.MapID {
				continue
			}
			d2 := TorusDistSq(b.X, b.Y, cand.X, cand.Y, MapSize)
			scale := JudgeBotAggroScale(cand.ClubID, cand.SkillLevels["c5_sneak"], cand.Level, cand.SkillChoices["c5_focus"])
			effPassive := passiveR * scale
			effAggro := aggroR * scale
			if w.isHiddenFrom(cand, b, d2) || d2 >= bestD2 || d2 >= effAggro*effAggro {
				continue
			}
			if cand.ID == provokedID || d2 <= effPassive*effPassive {
				bestD2 = d2
				nearest = cand
			}
		}
	}

	finalizeMoveAndYaw := func(desiredMX, desiredMY, desiredYaw float64, actionBit uint32, aimDistM float64, maxTurnRate float64) {
		steeredMX, steeredMY := w.steerAroundObstaclesLocked(z, b, desiredMX, desiredMY)
		if b.NPC != nil {
			alpha := math.Min(1.0, Dt*8.5)
			b.NPC.SmoothMoveX += (steeredMX - b.NPC.SmoothMoveX) * alpha
			b.NPC.SmoothMoveY += (steeredMY - b.NPC.SmoothMoveY) * alpha
			if math.Hypot(desiredMX, desiredMY) < 0.01 && math.Hypot(b.NPC.SmoothMoveX, b.NPC.SmoothMoveY) < 0.05 {
				b.NPC.SmoothMoveX = 0
				b.NPC.SmoothMoveY = 0
			}
			steeredMX, steeredMY = b.NPC.SmoothMoveX, b.NPC.SmoothMoveY
		}
		diff := normalizeAngle(desiredYaw - b.AimYaw)
		maxStep := maxTurnRate * Dt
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
			if b.NPC.StuckSec >= 0.85 {
				b.NPC.HasIdleTarget = false
				b.NPC.StuckSec = 0
			}
		}
		mx, my, yaw := w.computeNpcIdleMoveLocked(z, b, arch)
		finalizeMoveAndYaw(mx, my, yaw, 0, 0, 2.8)
		return
	}

	if b.NPC != nil {
		b.NPC.IdlePauseLeft = 0
	}

	dx := WrapDelta(nearest.X-b.X, MapSize)
	dy := WrapDelta(nearest.Y-b.Y, MapSize)
	dist := math.Hypot(dx, dy)
	if dist < 1e-4 {
		dist = 1e-4
	}
	fx, fy := dx/dist, dy/dist
	// Check obstacle clearance along current strafe vector before keeping it
	if b.BotStrafeDir == 0 {
		b.BotStrafeDir = 1
	}
	sx, sy := -fy*b.BotStrafeDir, fx*b.BotStrafeDir
	if z != nil && b.BotStrafeTimer < 1.2 {
		checkX := WrapCoord(b.X+sx*1.3, MapSize)
		checkY := WrapCoord(b.Y+sy*1.3, MapSize)
		if circleHitsAnyObstacle(z, checkX, checkY, ActorRadius+0.2) {
			oppX := WrapCoord(b.X-sx*1.3, MapSize)
			oppY := WrapCoord(b.Y-sy*1.3, MapSize)
			if !circleHitsAnyObstacle(z, oppX, oppY, ActorRadius+0.2) {
				b.BotStrafeDir = -b.BotStrafeDir
				b.BotStrafeTimer = 1.6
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

	var actionBit uint32
	if arch == "hunter" && b.MobilityCD == 0 && w.isClubWeaponMatched(b) {
		if (ranges.IsCloseMelee && dist > 3.2 && dist < 7.5) || (!ranges.IsCloseMelee && dist < 3.5) {
			actionBit |= protocol.ActionMobilityTap
		}
	}

	aimDistM := math.Min(11.5, math.Max(2.0, dist))
	cadence := JudgeBotAttackCadence(b.Tier)
	rate := npcAttackSpeedMult(b)

	if b.BotThinkTimer <= 0 && b.AttackCD == 0 && dist <= ranges.AtkRange {
		if b.NpcType == 6 && b.Name == "Acg_Xilin" {
			if z != nil {
				w.fireBossDanmaku(z, b)
				b.BotThinkTimer = 1.3 / rate
				finalizeMoveAndYaw(dmx, dmy, desiredYaw, actionBit, aimDistM, 6.5)
				return
			}
		}
		bClub := w.gd.ClubsByID[b.ClubID]
		if (b.Tier == "artisan" || b.Tier == "boss") && b.ActiveCD == 0 && bClub != nil && bClub.Active.ID != "" && w.isClubWeaponMatched(b) && !strings.HasPrefix(wepKey, "WD") {
			actionBit |= protocol.ActionActive
		} else {
			skipAttack := false
			if wepKey == "WD" && z != nil && nearest != nil {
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
		b.BotThinkTimer = cadence / rate
	} else if dist > ranges.AtkRange+0.5 && nearest != nil {
		w.triggerNpcOutOfRangeSpeechLocked(b, nearest)
	}

	// WD bots detonate armed mines when target comes within blast radius
	if wepKey == "WD" && z != nil {
		for _, m := range z.Mines {
			if m.OwnerID == b.ID && m.ArmLeft == 0 && TorusDistSq(m.X, m.Y, nearest.X, nearest.Y, MapSize) <= m.RadiusM*m.RadiusM {
				w.detonateMinesLocked(b)
				break
			}
		}
	}

	finalizeMoveAndYaw(dmx, dmy, desiredYaw, actionBit, aimDistM, 6.5)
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
