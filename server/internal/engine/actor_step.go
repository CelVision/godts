package engine

import (
	"fmt"
	"math"
	"strings"

	"dts2d/internal/config"
	"dts2d/internal/protocol"
)

func (w *SimWorld) tickCooldowns(a *Actor) {
	dec := func(v *float64) {
		if *v > 0 {
			*v -= Dt
			if *v < 0 {
				*v = 0
			}
		}
	}
	dec(&a.MobilityCD)
	dec(&a.ActiveCD)
	dec(&a.AttackCD)
	dec(&a.SingCD)
	dec(&a.ComboResetT)
	if a.ComboResetT == 0 {
		a.ComboStep = 0
	}
	dec(&a.RevealedTimer)
	dec(&a.BushRevealLeft)
	dec(&a.DeflectLeft)
	dec(&a.StunLeft)
	dec(&a.SlowLeft)
	dec(&a.ShieldFlashLeft)
	dec(&a.FireSlowLeft)
	dec(&a.BrickChaseLeft)
	dec(&a.RecoilFXLeft)
	if a.RecoilFXLeft == 0 {
		a.RecoilFXKind = ""
	}
	dec(&a.IceheartCDLeft)
	dec(&a.TrapImmuneLeft)
	w.TickActorSkillsLocked(a, Dt)
	for k, v := range a.SkillCDs {
		if v > Dt {
			a.SkillCDs[k] = v - Dt
		} else if v > 0 {
			delete(a.SkillCDs, k)
		}
	}
	for k, v := range a.BuffTimers {
		if v > Dt {
			a.BuffTimers[k] = v - Dt
		} else if v > 0 {
			delete(a.BuffTimers, k)
		}
	}
	if a.Player != nil {
		if a.Player.RadarLeftSec > 0 {
			a.Player.RadarLeftSec -= Dt
			if a.Player.RadarLeftSec <= 0 {
				a.Player.RadarLeftSec = 0
				a.Player.RadarMarkers = nil
			}
		}
		if a.Player.WaveKillDecayLeft > 0 {
			a.Player.WaveKillDecayLeft -= Dt
			if a.Player.WaveKillDecayLeft <= 0 {
				a.Player.WaveKillDecayLeft = 0
				a.Player.WaveKillStreak = 0
			}
		}
	}
	w.tickContainerChannelLocked(a)
	a.LastDamagedAgo += Dt
	a.BarrierLastHitAgo += Dt
	a.BarrierHeatPct, a.BarrierBroken = JudgeBarrierDecay(a.BarrierHeatPct, a.BarrierBroken, a.LastDamagedAgo, Dt)
	if a.ReloadLeft > 0 {
		a.ReloadLeft -= Dt
		if a.ReloadLeft <= 0 {
			a.ReloadLeft = 0
			w.completeReloadLocked(a)
		}
	}
	if a.Alive {
		st := w.gd.CombatMath.Stances[stanceOrder[a.StanceIdx]]
		// Heal stance restores 1% MaxHP + 1% MaxSP per second ONLY when stationary and not recently damaged
		if st.PassiveRegenSec > 0 && a.CurrentSpeed < 0.05 && a.LastDamagedAgo >= 1.0 && (a.HP < a.MaxHP || a.SP < a.MaxSP) {
			a.HealRegenAccum += Dt
			for a.HealRegenAccum >= 1.0 {
				a.HealRegenAccum -= 1.0
				hpGain := maxInt(1, int(math.Round(float64(a.MaxHP)*0.01)))
				spGain := maxInt(1, int(math.Round(float64(a.MaxSP)*0.01)))
				a.HP = minInt(a.MaxHP, a.HP+hpGain)
				a.SP = minInt(a.MaxSP, a.SP+spGain)
			}
		} else {
			a.HealRegenAccum = 0
		}
		// Poison ('p') / Burn ('u') gentle DoT while alive
		if strings.Contains(a.Ailments, "p") || strings.Contains(a.Ailments, "u") {
			a.DotAccum += Dt
			if a.DotAccum >= 1.0 {
				a.DotAccum = 0
				if a.HP > 10 {
					a.HP -= 4
				}
			}
		}
	}
}

func (w *SimWorld) stepCatchupMoveLocked(a *Actor, in protocol.InputFrame) {
	if a == nil || !a.Alive {
		return
	}
	z := w.zones[a.MapID]
	edgeBits := (a.LastInput.ActionBit | in.ActionBit) & (protocol.ActionAttack | protocol.ActionActive | protocol.ActionMobilityTap)
	a.LastInput.Seq = in.Seq
	a.LastInput.ClientTick = in.ClientTick
	a.LastInput.AimYaw = in.AimYaw
	a.LastInput.AimDistM = in.AimDistM
	a.LastInput.MoveX = in.MoveX
	a.LastInput.MoveY = in.MoveY
	a.LastInput.ActionBit = (in.ActionBit & (protocol.ActionHoldMobility | protocol.ActionHoldAttack)) | edgeBits
	a.ProcessedInputSeq = in.Seq

	if z == nil || a.StunLeft > 0 || a.StaggerLeft > 0 || (a.TeleportActive && a.TeleportLeft > 1.0) {
		return
	}
	if !a.IsCharging {
		a.AimYaw = in.AimYaw
	}
	if a.DashLeft > 0 || a.RollLeft > 0 || a.IsCharging {
		return
	}

	mx, my := normalizeVec(in.MoveX, in.MoveY)
	if mx == 0 && my == 0 {
		return
	}
	club := w.gd.ClubsByID[a.ClubID]
	stance := w.gd.CombatMath.Stances[stanceOrder[a.StanceIdx]]
	speedScale := a.SpeedMult
	if speedScale <= 0 {
		speedScale = 1.0
	}
	baseSpeed := w.gd.Clubs.BaseMoveSpeedMps * speedScale
	atkSpeedProf := w.weaponProfileForActor(a)
	if atkSpeedProf.MoveSpeedAdd != 0 {
		baseSpeed += atkSpeedProf.MoveSpeedAdd
	}
	if atkSpeedProf.MoveSpeedMult > 0 {
		baseSpeed *= atkSpeedProf.MoveSpeedMult
	}
	if strings.Contains(a.Injuries, "f") {
		baseSpeed *= 0.8
	}
	if a.SlowLeft > 0 || strings.Contains(a.Ailments, "i") {
		baseSpeed *= 0.65
	}
	if a.ReloadLeft > 0 {
		baseSpeed *= 0.70
	}
	if a.FireSlowLeft > 0 {
		baseSpeed *= 1.0 - 0.30*clampFloat(a.FireSlowLeft/0.50, 0, 1)
	}
	baseSpeed *= actorTerrainSpeedMult(z, a)

	var spd float64
	switch {
	case a.PhaseWindup > 0:
		spd = baseSpeed * 0.45
	case a.PhaseLeft > 0 && club != nil:
		spd = club.Mobility.SpeedMps
	case a.IsSprinting && a.CurrentSpeed > 0.1:
		spd = a.CurrentSpeed
	case a.IsStealthing && club != nil:
		spd = club.Mobility.SpeedMps
	default:
		spd = baseSpeed * stance.MoveSpeedMult
		if a.AttackWindup > 0 {
			spd *= 0.45
		}
	}
	w.moveActorWithSlide(z, a, mx*spd*Dt, my*spd*Dt)
	w.stepTrapsLocked(a, z)
}

func (w *SimWorld) stepActor(a *Actor) {
	w.stepActorWithDt(a, Dt)
}

func (w *SimWorld) stepActorWithDt(a *Actor, dt float64) {
	if dt <= 0 {
		dt = Dt
	}
	in := a.LastInput
	z := w.zones[a.MapID]
	if z == nil {
		return
	}

	// Handle 3s + 1s cross-map teleport state machine
	if a.TeleportActive {
		prevLeft := a.TeleportLeft
		a.TeleportLeft -= dt
		if a.TeleportLeft <= 0 {
			a.TeleportLeft = 0
			a.TeleportActive = false
			if !a.IsBot {
				w.pushLog(a.ID, "system", "传送落地保护结束。")
			}
		} else if prevLeft > 3.0 {
			// Phase 1: 0~1s casting (interruptible by movement)
			if math.Hypot(in.MoveX, in.MoveY) > 0.1 {
				a.TeleportActive = false
				a.TeleportLeft = 0
				if !a.IsBot {
					w.pushLog(a.ID, "system", "移动打断了跨图传送施法！")
				}
			}
			a.CurrentSpeed = 0
			return
		} else if prevLeft > 2.0 && a.TeleportLeft <= 2.0 {
			// Entering Phase 3: 2~3s invulnerable materialization on target map -> clear all NPC aggro & pick safest spot
			w.clearAllNpcAggroLocked(a.ID)
			tz := w.zones[a.TeleportTargetID]
			if tz != nil {
				bouncedFromValhalla := false
				if !a.IsBot && tz.Meta.ID == 34 && w.Match.Phase != MatchPhaseDuel {
					hasGlory := a.Equipment != nil && a.Equipment["accessory"] != nil && a.Equipment["accessory"].Name == "Untainted Glory"
					if !hasGlory {
						var candidates []int
						allowAll := w.Match.Hacked || w.Match.HackLeftSec > 0
						for _, mid := range w.zoneOrder {
							cz := w.zones[mid]
							if cz == nil || cz.Meta.NoEscTP {
								continue
							}
							if allowAll || !cz.Meta.Restricted {
								candidates = append(candidates, mid)
							}
						}
						if len(candidates) > 0 {
							destID := candidates[w.rng.Intn(len(candidates))]
							if dz := w.zones[destID]; dz != nil {
								tz = dz
								a.TeleportTargetID = destID
								bouncedFromValhalla = true
							}
						}
					}
				}
				a.MapID = tz.Meta.ID
				a.X, a.Y = w.findSafeTeleportSpawn(tz)
				z = tz
				if !a.IsBot {
					if bouncedFromValhalla {
						w.pushLog(a.ID, "system", fmt.Sprintf("殿堂的深处传来一个声音：“你还没有进入这里的资格”。一股未知的力量包围了你，当你反应过来的时候，发现自己正身处「%s」。", tz.Meta.Name))
					} else {
						w.pushLog(a.ID, "system", fmt.Sprintf("已抵达「%s」，无敌实体化并获 1s 落地虚化保护（已清除全部敌方仇恨）！", tz.Meta.Name))
					}
				}
			}
		}
		if a.TeleportLeft > 1.0 {
			// Casting, transition, and materializing lock movement & attacks
			a.CurrentSpeed = 0
			return
		}
		// Remaining 0..1s is ghost protection: movable, cannot attack
	}

	// Unified item/corpse/shop channeling tick & selective move/action interrupt
	if a.Channel.Active {
		moved := math.Hypot(in.MoveX, in.MoveY) > 0.1
		acted := (in.ActionBit & (protocol.ActionAttack | protocol.ActionActive | protocol.ActionMobilityTap | protocol.ActionHoldAttack)) != 0
		if (a.Channel.MoveCancels && moved) || acted {
			lbl := a.Channel.Label
			wasMoveCancel := a.Channel.MoveCancels && moved && !acted
			a.Channel = ChannelState{}
			if !a.IsBot {
				if wasMoveCancel {
					w.pushLog(a.ID, "system", fmt.Sprintf("移动打断了 %s！", lbl))
				} else {
					w.pushLog(a.ID, "system", fmt.Sprintf("战斗动作打断了 %s！", lbl))
				}
			}
		} else {
			a.Channel.LeftSec -= Dt
			if a.Channel.LeftSec <= 0 {
				w.finishChannel(a)
			}
		}
	}

	club := w.gd.ClubsByID[a.ClubID]
	wepKey := w.equippedWeaponKey(a)
	matched := w.isClubWeaponMatched(a)
	stance := w.gd.CombatMath.Stances[stanceOrder[a.StanceIdx]]
	speedScale := a.SpeedMult
	if speedScale <= 0 {
		speedScale = 1.0
	}
	baseSpeed := w.gd.Clubs.BaseMoveSpeedMps * speedScale
	atkSpeedProf := w.weaponProfileForActor(a)
	if atkSpeedProf.MoveSpeedAdd != 0 {
		baseSpeed += atkSpeedProf.MoveSpeedAdd
	}
	if atkSpeedProf.MoveSpeedMult > 0 {
		baseSpeed *= atkSpeedProf.MoveSpeedMult
	}
	if strings.Contains(a.Injuries, "f") {
		baseSpeed *= 0.8
	}
	if a.SlowLeft > 0 || strings.Contains(a.Ailments, "i") {
		baseSpeed *= 0.65
	}
	if a.ReloadLeft > 0 {
		baseSpeed *= 0.70
	}
	baseSpeed *= actorTerrainSpeedMult(z, a)
	a.IsSprinting = false
	a.CurrentSpeed = 0

	if a.StunLeft > 0 {
		a.IsCharging = false
		a.DashLeft = 0
		a.RollLeft = 0
		return
	}
	if a.StaggerLeft > 0 {
		a.StaggerLeft -= dt
		if a.StaggerLeft < 0 {
			a.StaggerLeft = 0
		}
		return
	}

	if a.IsCharging {
		diff := normalizeAngle(in.AimYaw - a.AimYaw)
		maxTurn := 1.8 * dt
		if diff > maxTurn {
			diff = maxTurn
		} else if diff < -maxTurn {
			diff = -maxTurn
		}
		a.AimYaw = normalizeAngle(a.AimYaw + diff)
	} else {
		a.AimYaw = in.AimYaw
	}

	if a.AttackWindup > 0 {
		a.AttackWindup -= dt
		if a.AttackWindup <= 0 {
			a.AttackWindup = 0
			w.finishDelayedAttack(z, a)
		}
	}

	if a.PendingBurstHits > 0 && a.AttackWindup == 0 {
		a.BurstTimer -= dt
		if a.BurstTimer <= 0 {
			a.PendingBurstHits--
			a.BurstWaveSeq++
			burstProf := w.weaponProfileForActor(a)
			interval := burstProf.BurstIntervalSec
			if interval <= 0 {
				interval = 0.08
			}
			a.BurstTimer = interval
			w.fireBurstFollowupLocked(z, a)
			if a.PendingBurstHits <= 0 {
				a.BurstTracker = nil
				a.BurstWaveSeq = 0
			}
		}
	}

	ghostLocked := a.TeleportActive && a.TeleportLeft <= 1.0
	phaseLocked := a.PhaseLeft > 0 || a.PhaseWindup > 0
	actionLocked := ghostLocked || phaseLocked

	if !actionLocked {
		holdingAtk := (in.ActionBit & protocol.ActionHoldAttack) != 0
		atkProf := w.weaponProfileForActor(a)
		hitRatio := w.ComputeHitRatio(a, "WC")
		profWC := w.gd.Weapons.Profiles["WC"]
		maxR := profWC.RangeM
		if matched && a.ClubID == 3 {
			if lv := clampInt(a.SkillLevels["c3_pitchpow"], 0, 6); lv > 0 {
				maxR *= 1.0 + 0.05*float64(lv)
			}
		}
		if a.ClubID == 3 && !a.IsBot {
			dist := in.AimDistM
			if dist < 1.8 {
				dist = 1.8
			} else if dist > maxR {
				dist = maxR
			}
			_ = dist
		}
		if wepKey == "WC" && atkProf.ReverseAim && !a.IsBot {
			a.IsAtkCharging = false
			a.AtkChargeElapsed = 0
			dist := in.AimDistM
			if dist < 1.8 {
				dist = 1.8
			} else if dist > maxR {
				dist = maxR
			}
			a.AimDistM = dist
			if holdingAtk && a.AttackCD == 0 && !a.IsCharging {
				a.IsAimingThrow = true
			} else if a.WasHoldingAttack && !holdingAtk && a.AttackCD == 0 && !a.IsCharging {
				a.IsAimingThrow = false
				if matched && a.ClubID == 3 && !a.UnbrokenTalent && a.SprintAccel > 0 {
					a.SprintAccel = 0
					a.MobilityCD = club.Mobility.CooldownSec
				}
				if a.IsStealthing {
					a.IsStealthing = false
					a.RevealedTimer = 1.0
				}
				w.markBushAttackRevealLocked(z, a)
				w.releaseGuidedThrow(z, a, dist)
			} else if !holdingAtk {
				a.IsAimingThrow = false
			}
		} else if atkProf.ChargeMaxSec > 0 && !a.IsBot {
			a.IsAimingThrow = false
			if holdingAtk && a.AttackCD == 0 && a.AttackWindup == 0 && !a.IsCharging {
				a.IsAtkCharging = true
				a.AtkChargeElapsed = math.Min(atkProf.ChargeMaxSec, a.AtkChargeElapsed+Dt)
			} else if a.IsAtkCharging && !holdingAtk && a.AttackCD == 0 && a.AttackWindup == 0 && !a.IsCharging {
				ratio := clampFloat(a.AtkChargeElapsed/atkProf.ChargeMaxSec, 0, 1)
				a.IsAtkCharging = false
				a.AtkChargeElapsed = 0
				if matched && a.ClubID == 3 && !a.UnbrokenTalent && a.SprintAccel > 0 {
					a.SprintAccel = 0
					a.MobilityCD = club.Mobility.CooldownSec
				}
				if a.IsStealthing {
					a.IsStealthing = false
					a.RevealedTimer = 1.0
				}
				w.markBushAttackRevealLocked(z, a)
				w.triggerWPChargeAttackLocked(z, a, atkProf, ratio, false)
			} else if !holdingAtk || a.AttackCD > 0 || a.IsCharging {
				a.IsAtkCharging = false
				a.AtkChargeElapsed = 0
			}
		} else {
			a.IsAimingThrow = false
			a.IsAtkCharging = false
			a.AtkChargeElapsed = 0
		}
		_ = hitRatio
		a.WasHoldingAttack = holdingAtk

		if !ghostLocked {
			if (in.ActionBit&protocol.ActionMobilityTap) != 0 && a.IsCharging && a.ChargeElapsed >= 0.1 {
				a.IsCharging = false
				a.ChargeElapsed = 0
				if club != nil {
					a.StaggerLeft = club.Mobility.StaggerSec
				}
				return
			}
			if (in.ActionBit&protocol.ActionMobilityTap) != 0 && a.MobilityCD == 0 && !a.IsCharging && a.DashLeft == 0 && a.RollLeft == 0 && a.PhaseWindup == 0 && a.PhaseLeft == 0 {
				if club == nil {
					if !a.IsBot {
						w.pushLog(a.ID, "system", "尚未加入社团，请按 [M] 打开「技能」页下拉选择社团！")
					}
				} else if !matched {
					if !a.IsBot {
						w.pushLog(a.ID, "system", fmt.Sprintf("当前武器（%s）与社团「%s」（%s）不匹配，社团专属位移与特殊技能已禁用！", WeaponKeyLabel(wepKey), club.Name, WeaponKeyLabel(club.PrimaryWeaponKey)))
					}
				} else {
					w.startMobility(a, club, in)
				}
			}
		}

		suppressTapForCharge := (wepKey == "WC" || atkProf.ChargeMaxSec > 0) && (holdingAtk || a.IsAtkCharging || a.IsAimingThrow)
		if (in.ActionBit&protocol.ActionAttack) != 0 && a.AttackCD == 0 && a.AttackWindup == 0 && !a.IsCharging && !suppressTapForCharge {
			if matched && a.ClubID == 3 && !a.UnbrokenTalent && a.SprintAccel > 0 {
				a.SprintAccel = 0
				a.MobilityCD = club.Mobility.CooldownSec
			}
			if a.IsStealthing {
				a.IsStealthing = false
				a.RevealedTimer = 1.0
			}
			w.markBushAttackRevealLocked(z, a)
			w.triggerAttack(z, a)
			if a.IsBot && a.AttackCD > 0 {
				a.AttackCD /= npcAttackSpeedMult(a)
			}
		}
		if (in.ActionBit&protocol.ActionActive) != 0 && a.ActiveCD == 0 && !a.IsCharging && club != nil && club.Active.ID != "" {
			if !matched {
				if !a.IsBot {
					w.pushLog(a.ID, "system", fmt.Sprintf("当前武器（%s）与社团「%s」（%s）不匹配，无法发动社团特殊技能「%s」！", WeaponKeyLabel(wepKey), club.Name, WeaponKeyLabel(club.PrimaryWeaponKey), club.Active.Name))
				}
			} else {
				if a.ClubID == 3 && !a.UnbrokenTalent && a.SprintAccel > 0 {
					a.SprintAccel = 0
					a.MobilityCD = club.Mobility.CooldownSec
				}
				if a.IsStealthing {
					a.IsStealthing = false
					a.RevealedTimer = 1.0
				}
				w.markBushAttackRevealLocked(z, a)
				w.triggerActive(z, a, club)
			}
		}
	} else {
		a.IsAimingThrow = false
		a.WasHoldingAttack = false
	}

	if a.FireSlowLeft > 0 {
		baseSpeed *= 1.0 - 0.30*clampFloat(a.FireSlowLeft/0.50, 0, 1)
	}

	var vx, vy float64
	mx, my := normalizeVec(in.MoveX, in.MoveY)
	if a.IsBot {
		if mag := math.Hypot(in.MoveX, in.MoveY); mag > 1e-6 && mag < 1.0 {
			mx, my = in.MoveX, in.MoveY
		}
	}

	switch {
	case a.DashLeft > 0:
		stepT := math.Min(a.DashLeft, dt)
		vx = a.DashVX * (stepT / dt)
		vy = a.DashVY * (stepT / dt)
		a.DashLeft -= dt
		if a.DashLeft < 1e-6 {
			a.DashLeft = 0
		}

	case a.RollLeft > 0:
		stepT := math.Min(a.RollLeft, dt)
		vx = a.RollVX * (stepT / dt)
		vy = a.RollVY * (stepT / dt)
		a.RollLeft -= dt
		if a.RollLeft < 1e-6 {
			a.RollLeft = 0
		}

	case a.IsCharging:
		if club == nil {
			a.IsCharging = false
			a.ChargeElapsed = 0
			break
		}
		a.ChargeElapsed += dt
		accel := club.Mobility.AccelSec
		ratio := math.Min(1.0, a.ChargeElapsed/accel)
		mobMax := club.Mobility.SpeedMps
		if a.IsBot {
			mobMax *= speedScale
		}
		curSpeed := baseSpeed + (mobMax-baseSpeed)*ratio
		vx = math.Cos(a.AimYaw) * curSpeed
		vy = math.Sin(a.AimYaw) * curSpeed
		var chargeBuf [32]uint64
		for _, cid := range z.Grid.QueryRadiusInto(a.X, a.Y, ActorRadius*2.2+1.6, chargeBuf[:0]) {
			if cid == a.ID {
				continue
			}
			target := w.actors[cid]
			if target == nil || !target.Alive || target.MapID != a.MapID || target.PhaseLeft > 0 || isTeleportInvuln(target) || areCombatAllies(a, target) {
				continue
			}
			if TorusDistSq(a.X, a.Y, target.X, target.Y, MapSize) <= (ActorRadius*2.2)*(ActorRadius*2.2) {
				w.ResolveCombatHit(a, target, CombatOpts{
					WeaponKey:   "WP",
					DmgMult:     1.25,
					SourceLabel: "冲撞",
				})
				if target.Alive {
					target.StunLeft = math.Max(target.StunLeft, 1.0)
					if !target.IsBot {
						w.pushLog(target.ID, "combat", fmt.Sprintf("被「%s」的冲撞撞个正着，陷入眩晕 1.0s！", a.Name))
					}
					if !a.IsBot {
						w.pushLog(a.ID, "combat", fmt.Sprintf("冲撞命中「%s」并造成眩晕 1.0s！", target.Name))
					}
				}
				a.IsCharging = false
				a.ChargeElapsed = 0
				a.StaggerLeft = club.Mobility.StaggerSec
				break
			}
		}
		if a.IsCharging && a.ChargeElapsed >= club.Mobility.DurationSec-1e-6 {
			a.IsCharging = false
			a.ChargeElapsed = 0
			a.StaggerLeft = club.Mobility.StaggerSec
		}

	case a.PhaseWindup > 0:
		if club == nil {
			a.PhaseWindup = 0
			break
		}
		a.PhaseWindup -= dt
		spd := baseSpeed * 0.45
		vx, vy = mx*spd, my*spd
		if a.PhaseWindup <= 1e-6 {
			a.PhaseWindup = 0
			a.PhaseLeft = club.Mobility.DurationSec
			a.AttackWindup = 0
			a.PendingBurstHits = 0
			a.BurstTracker = nil
			a.BurstWaveSeq = 0
			a.BurstTimer = 0
			w.clearAllNpcAggroLocked(a.ID)
		}

	case a.PhaseLeft > 0:
		if club == nil {
			a.PhaseLeft = 0
			break
		}
		a.PhaseLeft -= dt
		if a.PhaseLeft < 1e-6 {
			a.PhaseLeft = 0
		}
		spd := club.Mobility.SpeedMps
		if a.IsBot {
			spd *= speedScale
		}
		vx, vy = mx*spd, my*spd

	case matched && club != nil && a.ClubID == 3 && (in.ActionBit&protocol.ActionHoldMobility) != 0 && !a.IsBot && a.MobilityCD == 0:
		a.IsSprinting = true
		a.SprintAccel = math.Min(club.Mobility.AccelSec, a.SprintAccel+Dt)
		ratio := a.SprintAccel / club.Mobility.AccelSec
		spd := baseSpeed + (club.Mobility.SpeedMps-baseSpeed)*ratio
		vx, vy = mx*spd, my*spd

	case matched && club != nil && a.ClubID == 5 && (in.ActionBit&protocol.ActionHoldMobility) != 0 && !a.IsBot && a.RevealedTimer == 0:
		a.IsStealthing = true
		spd := club.Mobility.SpeedMps
		vx, vy = mx*spd, my*spd

	default:
		if a.ClubID == 3 {
			a.SprintAccel = math.Max(0, a.SprintAccel-Dt*2)
		}
		a.IsStealthing = false
		spd := baseSpeed * stance.MoveSpeedMult
		if a.IsBot {
			spd = baseSpeed
		}
		if a.AttackWindup > 0 {
			spd *= 0.45
		}
		vx, vy = mx*spd, my*spd
	}

	a.CurrentSpeed = math.Hypot(vx, vy)
	if a.CurrentSpeed < 0.05 {
		a.StationarySec += dt
	} else {
		a.StationarySec = 0
	}
	if !a.IsBot && a.CurrentSpeed > 0.1 && (a.Injuries != "" || a.Ailments != "") {
		drainRate := 8.0
		if strings.ContainsAny(a.Injuries, "f") || strings.ContainsAny(a.Ailments, "ei") {
			drainRate += 4.0
		}
		a.StaminaMoveAccum += dt * drainRate
		for a.StaminaMoveAccum >= 1.0 {
			a.StaminaMoveAccum -= 1.0
			if a.SP > 0 {
				a.SP--
			} else if a.HP > 2 {
				a.HP--
			}
		}
	} else {
		a.StaminaMoveAccum = 0
	}
	dx, dy := vx*dt, vy*dt
	if dt > Dt && a.IsBot {
		// Substep throttled unpopulated-zone bot moves so large dt jumps cannot tunnel thin walls.
		if moveDist := math.Hypot(dx, dy); moveDist > 0.30 {
			steps := int(math.Ceil(moveDist / 0.30))
			if steps > 10 {
				steps = 10
			}
			sdx, sdy := dx/float64(steps), dy/float64(steps)
			for i := 0; i < steps; i++ {
				w.moveActorWithSlide(z, a, sdx, sdy)
			}
		} else {
			w.moveActorWithSlide(z, a, dx, dy)
		}
	} else {
		w.moveActorWithSlide(z, a, dx, dy)
	}
	w.stepActiveSwingsLocked(z, a)
	w.stepTrapsLocked(a, z)

	if a.IsStealthing && club != nil {
		detR := club.Mobility.DetectRadiusM
		var stealthBuf [32]uint64
		for _, cid := range z.Grid.QueryRadiusInto(a.X, a.Y, detR+1.6, stealthBuf[:0]) {
			if cid == a.ID {
				continue
			}
			other := w.actors[cid]
			if other == nil || !other.Alive || other.MapID != a.MapID {
				continue
			}
			if TorusDistSq(a.X, a.Y, other.X, other.Y, MapSize) <= detR*detR {
				a.IsStealthing = false
				a.RevealedTimer = 0.6
				break
			}
		}
	}
}

func (w *SimWorld) startMobility(a *Actor, club *config.ClubSpec, in protocol.InputFrame) {
	mob := club.Mobility
	if !a.IsBot && mob.StaminaCost > 0 {
		if a.SP < mob.StaminaCost {
			w.pushLog(a.ID, "system", fmt.Sprintf("体力不足 %d，无法发动「%s」！", mob.StaminaCost, mob.Name))
			return
		}
		a.SP -= mob.StaminaCost
	}
	dx, dy := normalizeVec(in.MoveX, in.MoveY)
	if dx == 0 && dy == 0 {
		dx, dy = math.Cos(a.AimYaw), math.Sin(a.AimYaw)
	}
	lvl := a.SkillLevels[mob.ID]
	scale := 1.0 + 0.08*float64(lvl)
	if a.IsBot && a.SpeedMult > 0 {
		scale *= a.SpeedMult
	}
	switch mob.Type {
	case "dash":
		a.DashLeft = mob.DurationSec
		spd := (mob.DistanceM * scale) / mob.DurationSec
		a.DashVX, a.DashVY = dx*spd, dy*spd
		a.MobilityCD = mob.CooldownSec
	case "charge":
		a.IsCharging = true
		a.ChargeElapsed = 0
		a.MobilityCD = mob.CooldownSec
	case "phase_float":
		a.PhaseWindup = mob.WindupSec
		a.MobilityCD = mob.CooldownSec
	case "roll":
		a.RollLeft = mob.DurationSec
		spd := (mob.DistanceM * scale) / mob.DurationSec
		a.RollVX, a.RollVY = dx*spd, dy*spd
		a.MobilityCD = mob.CooldownSec
	}
}
