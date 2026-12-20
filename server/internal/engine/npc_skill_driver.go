package engine

import (
	"fmt"
	"math"

	"dts2d/internal/config"
)

// stepNpcSkillDriverLocked drives modular shared & NPC-exclusive skills autonomously for bots.
// Returns true while the bot is winding up a telegraphed skill (pausing basic auto-attacks).
// Reuses z.Slashes for telegraph/warn_kanji visuals and z.Hazards/z.Mines for battlefield spawns.
func (w *SimWorld) stepNpcSkillDriverLocked(z *MapZone, b, target *Actor, stepDt float64) bool {
	if z == nil || b == nil || !b.Alive || b.NPC == nil || b.Skills == nil || len(b.Skills.Entries) == 0 || target == nil || !target.Alive {
		return false
	}
	if b.NPC.CustomVars == nil {
		b.NPC.CustomVars = make(map[string]any)
	}

	// 1. Complete any active telegraphed skill windup first.
	if skID, _ := b.NPC.CustomVars["skillWindupID"].(string); skID != "" {
		left, _ := b.NPC.CustomVars["skillWindupLeft"].(float64)
		left -= stepDt
		if left > 0 {
			b.NPC.CustomVars["skillWindupLeft"] = left
			return true
		}
		tx, _ := b.NPC.CustomVars["skillWindupTX"].(float64)
		ty, _ := b.NPC.CustomVars["skillWindupTY"].(float64)
		yaw, _ := b.NPC.CustomVars["skillWindupYaw"].(float64)
		delete(b.NPC.CustomVars, "skillWindupID")
		delete(b.NPC.CustomVars, "skillWindupLeft")
		w.executeNpcSkillLocked(z, b, target, skID, tx, ty, yaw)
		return false
	}

	dx := WrapDelta(target.X-b.X, MapSize)
	dy := WrapDelta(target.Y-b.Y, MapSize)
	distM := math.Hypot(dx, dy)
	hpPct := 1.0
	if b.MaxHP > 0 {
		hpPct = float64(b.HP) / float64(b.MaxHP)
	}
	yaw := math.Atan2(dy, dx)

	// 2. Always-on / periodic NPC-exclusive passive drivers.
	if inst, ok := b.Skills.Entries["npc_stealth_mine_trail"]; ok && inst.Active && inst.CDLeft <= 0 && b.CurrentSpeed > 0.2 {
		inst.CDLeft = 2.5
		mine := &Mine{
			ID:        w.allocID(),
			OwnerID:   b.ID,
			WeaponKey: "WD",
			DmgMult:   1.0,
			X:         b.X,
			Y:         b.Y,
			PlantedAt: w.SimTimeSec,
			ArmLeft:   0.6,
			ArmTotal:  0.6,
			RadiusM:   2.2,
			Damage:    maxInt(25, b.BaseAtt/2),
			ElemEx:    "d",
		}
		z.Mines[mine.ID] = mine
	}
	if inst, ok := b.Skills.Entries["npc_wep_swap"]; ok && inst.Active && inst.CDLeft <= 0 {
		inst.CDLeft = 6.0
		if w.rng.Intn(100) < 50 {
			w.executeNpcWeaponSwapLocked(b, target)
		}
	}
	// Reactive auto-shield passive (c7_shield).
	if inst, ok := b.Skills.Entries["c7_shield"]; ok && inst.Active && inst.CDLeft <= 0 && b.Skills.ShieldHP == 0 {
		shHP, hpGate, cdSec := JudgeC7ShieldParams(inst.Level)
		if hpPct <= hpGate {
			inst.CDLeft = cdSec
			w.GrantSkillLocked(b, ActorSkillInstance{
				ID: "buff_shield", Source: SkillSourceBuff, Active: true, Params: map[string]any{"svar": shHP},
			})
			z.Floats = append(z.Floats, CombatFloat{ID: w.allocID(), X: b.X, Y: WrapCoord(b.Y-0.6, MapSize), Text: fmt.Sprintf("护盾 +%d", shHP), Color: "shield", TTL: 1.0})
		}
	}

	// 3. Evaluate actionable battle/active/npc_only skills sorted deterministically by ID.
	bestID := ""
	bestWeight := -1
	var bestTrig config.SkillAITriggerDef
	for skID, inst := range b.Skills.Entries {
		if !inst.Active || skID == "npc_wep_swap" || skID == "npc_stealth_mine_trail" || skID == "c7_shield" {
			continue
		}
		if w.gd == nil {
			continue
		}
		def := w.gd.SkillsByID[skID]
		if def == nil || (def.Kind != "battle" && def.Kind != "active") {
			continue
		}
		if def.AITrigger == nil && inst.AIOverride == nil {
			continue
		}
		trig := config.MergeSkillAITrigger(def.AITrigger, inst.AIOverride)
		if trig.Policy == "" || trig.Policy == "passive" || trig.Policy == "on_death" {
			continue
		}
		if !JudgeNpcSkillTriggerReady(trig, inst.CDLeft, distM, hpPct, b.Rage) {
			continue
		}
		weight := trig.Weight
		if weight <= 0 {
			weight = 50
		}
		if weight > bestWeight || (weight == bestWeight && (bestID == "" || skID < bestID)) {
			bestWeight = weight
			bestID = skID
			bestTrig = trig
		}
	}
	if bestID == "" {
		return false
	}

	inst := b.Skills.Entries[bestID]
	cd := bestTrig.CDSec
	if cd <= 0 {
		cd = 10.0
	}
	inst.CDLeft = cd
	if bestTrig.UseRage && bestTrig.RageCost > 0 {
		b.Rage = maxInt(0, b.Rage-bestTrig.RageCost)
	}

	// Immediate non-telegraphed self buffs.
	if bestID == "c9_charge" || bestID == "c13_duel" || bestID == "c2_annihil" || bestTrig.WindupSec <= 0 {
		w.executeNpcSkillLocked(z, b, target, bestID, target.X, target.Y, yaw)
		return false
	}

	// Emit telegraph windup reusing z.Slashes channel.
	b.NPC.CustomVars["skillWindupID"] = bestID
	b.NPC.CustomVars["skillWindupLeft"] = bestTrig.WindupSec
	b.NPC.CustomVars["skillWindupTX"] = target.X
	b.NPC.CustomVars["skillWindupTY"] = target.Y
	b.NPC.CustomVars["skillWindupYaw"] = yaw

	teleKind := bestTrig.TelegraphKind
	if teleKind == "" {
		teleKind = "telegraph_circle"
	}
	ttl := bestTrig.WindupSec + 0.08
	switch teleKind {
	case "telegraph_laser", "telegraph_laser_crit":
		col := "#ef4444"
		if teleKind == "telegraph_laser_crit" {
			col = "#d946ef"
		}
		z.Slashes = append(z.Slashes, SlashFX{
			ID: w.allocID(), OwnerID: b.ID, Kind: teleKind, Color: col,
			X: b.X, Y: b.Y, Yaw: yaw, RadiusM: math.Max(14.0, distM+2.0), WidthM: 0.9, TTL: ttl,
		})
	case "telegraph_sector":
		z.Slashes = append(z.Slashes, SlashFX{
			ID: w.allocID(), OwnerID: b.ID, Kind: "telegraph_sector", Color: "#f97316",
			X: b.X, Y: b.Y, Yaw: yaw, RadiusM: 4.8, ArcDeg: 110, TTL: ttl,
		})
	default:
		z.Slashes = append(z.Slashes, SlashFX{
			ID: w.allocID(), OwnerID: b.ID, Kind: "telegraph_circle", Color: "#f97316",
			X: target.X, Y: target.Y, RadiusM: 3.4, TTL: ttl,
		})
	}
	if bestTrig.WarnKanji {
		z.Slashes = append(z.Slashes, SlashFX{
			ID: w.allocID(), OwnerID: b.ID, Kind: "warn_kanji", Color: "#ef4444",
			X: target.X, Y: WrapCoord(target.Y-1.1, MapSize), RadiusM: 1.0, TTL: ttl,
		})
	}
	return true
}

func (w *SimWorld) executeNpcSkillLocked(z *MapZone, b, target *Actor, skID string, tx, ty, yaw float64) {
	if z == nil || b == nil || !b.Alive {
		return
	}
	switch skID {
	case "c9_charge":
		b.Rage = minInt(255, b.Rage+100)
		z.Floats = append(z.Floats, CombatFloat{ID: w.allocID(), X: b.X, Y: WrapCoord(b.Y-0.5, MapSize), Text: "充能 +100怒", Color: "elem", TTL: 0.9})
	case "c2_annihil":
		w.GrantSkillLocked(b, ActorSkillInstance{ID: "buff_annihil", Source: SkillSourceBuff, Active: true, TimeLeft: 25.0})
		z.Floats = append(z.Floats, CombatFloat{ID: w.allocID(), X: b.X, Y: WrapCoord(b.Y-0.5, MapSize), Text: "歼灭!", Color: "crit", TTL: 0.9})
	case "c13_duel":
		w.GrantSkillLocked(b, ActorSkillInstance{ID: "buff_duel", Source: SkillSourceBuff, Active: true, TimeLeft: 30.0})
		z.Floats = append(z.Floats, CombatFloat{ID: w.allocID(), X: b.X, Y: WrapCoord(b.Y-0.5, MapSize), Text: "决战!", Color: "crit", TTL: 0.9})
	case "npc_blue_minewall":
		for i := -1; i <= 1; i++ {
			offX := math.Cos(yaw+math.Pi/2) * float64(i) * 2.1
			offY := math.Sin(yaw+math.Pi/2) * float64(i) * 2.1
			mx := WrapCoord(tx+offX, MapSize)
			my := WrapCoord(ty+offY, MapSize)
			mine := &Mine{
				ID:        w.allocID(),
				OwnerID:   b.ID,
				WeaponKey: "WD",
				DmgMult:   1.0,
				X:         mx,
				Y:         my,
				PlantedAt: w.SimTimeSec,
				ArmLeft:   0.5,
				ArmTotal:  0.5,
				RadiusM:   2.3,
				Damage:    maxInt(35, b.BaseAtt),
				ElemEx:    "id",
			}
			z.Mines[mine.ID] = mine
		}
		z.Hazards = append(z.Hazards, GroundHazard{
			ID: w.allocID(), OwnerID: b.ID, Kind: "frost_fire",
			X: tx, Y: ty, RadiusM: 3.0, TTL: 5.0, DmgPerTick: maxInt(15, b.BaseAtt/3),
		})
	case "npc_valkyrie_charge":
		dist := math.Min(15.0, math.Hypot(WrapDelta(tx-b.X, MapSize), WrapDelta(ty-b.Y, MapSize)))
		nx := WrapCoord(b.X+math.Cos(yaw)*dist*0.82, MapSize)
		ny := WrapCoord(b.Y+math.Sin(yaw)*dist*0.82, MapSize)
		if !circleHitsAnyObstacle(z, nx, ny, actorCollisionRadius(b)) {
			b.X, b.Y = nx, ny
			w.zoneIndexDirty = true
		}
		if target != nil && target.Alive && TorusDistSq(b.X, b.Y, target.X, target.Y, MapSize) <= 4.0*4.0 {
			w.ResolveCombatHit(b, target, CombatOpts{WeaponKey: w.equippedWeaponKey(b), DmgMult: 1.25, SourceLabel: "武神突进"})
		}
		z.Slashes = append(z.Slashes, SlashFX{
			ID: w.allocID(), OwnerID: b.ID, Kind: "wk_slash", Color: "#f43f5e",
			X: b.X, Y: b.Y, Yaw: yaw, RadiusM: 3.4, ArcDeg: 140, TTL: 0.25,
		})
	case "npc_direct_death_shot":
		fx, fy := math.Cos(yaw), math.Sin(yaw)
		length := 20.0
		if target != nil && target.Alive {
			tdx := WrapDelta(target.X-b.X, MapSize)
			tdy := WrapDelta(target.Y-b.Y, MapSize)
			proj := tdx*fx + tdy*fy
			perp := math.Abs(tdx*(-fy) + tdy*fx)
			if proj >= 0 && proj <= length && perp <= 1.25 {
				opts := CombatOpts{WeaponKey: w.equippedWeaponKey(b), DmgMult: 1.45, SourceLabel: "直死狙击"}
				if w.rng.Intn(100) < 15 && target.Tier != "boss" {
					opts.TrueDmg += maxInt(200, target.MaxHP/2)
				}
				w.ResolveCombatHit(b, target, opts)
			}
		}
		z.Slashes = append(z.Slashes, SlashFX{
			ID: w.allocID(), OwnerID: b.ID, Kind: "wg_beam", Color: "#d946ef",
			X: b.X, Y: b.Y, Yaw: yaw, RadiusM: length, WidthM: 0.7, TTL: 0.22,
		})
	default:
		// Shared battle skills (c4_roar, c4_sniper, c1_stalk, c1_bjack, c2_raiding, c3_potential, c5_higheg, c9_lb, c9_heartfire, c13_wingchun)
		// reuse the exact same combat pipeline via ArmedSkillID!
		if target != nil && target.Alive {
			b.ArmedSkillID = skID
			w.ResolveCombatHit(b, target, CombatOpts{
				WeaponKey:   w.equippedWeaponKey(b),
				ArmedSkill:  skID,
				DmgMult:     1.0,
				SourceLabel: skID,
			})
			b.ArmedSkillID = ""
		}
	}
}

// executeNpcWeaponSwapLocked implements Club 98 / npc_wep_swap: picks an inventory weapon that avoids target's defense flags.
func (w *SimWorld) executeNpcWeaponSwapLocked(b, target *Actor) {
	if b == nil || target == nil || len(b.Inventory) == 0 {
		return
	}
	defFlags := collectFlagsFromSlots(target.Equipment, armorSlotOrder)
	curWep := b.Equipment["weapon"]
	bestIdx := -1
	bestScore := -1
	for i, it := range b.Inventory {
		if len(it.Kind) < 2 || it.Kind[0] != 'W' || it.Name == "" {
			continue
		}
		score := it.Effect
		wk := it.Kind[:2]
		defFlag := ""
		switch wk {
		case "WP":
			defFlag = "P"
		case "WK":
			defFlag = "K"
		case "WC", "WB":
			defFlag = "C"
		case "WG", "WJ":
			defFlag = "G"
		case "WD":
			defFlag = "D"
		case "WF":
			defFlag = "F"
		}
		if defFlag != "" && !hasFlagToken(defFlags, defFlag) {
			score += 500
		}
		if score > bestScore {
			bestScore = score
			bestIdx = i
		}
	}
	if bestIdx < 0 {
		return
	}
	nextWep := b.Inventory[bestIdx].Clone()
	if curWep != nil && curWep.Name != "" {
		b.Inventory[bestIdx] = curWep.Clone()
	} else {
		b.Inventory = append(b.Inventory[:bestIdx], b.Inventory[bestIdx+1:]...)
	}
	b.Equipment["weapon"] = &nextWep
	w.syncActorGunStateLocked(b)
}
