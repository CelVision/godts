package engine

import (
	"fmt"
	"math"

	"dts2d/internal/config"
)

// GroundHazard represents an active burning/frost-fire/pillar zone mirrored into z.Slashes for client reuse.
type GroundHazard struct {
	ID         uint64
	OwnerID    uint64
	Kind       string // "fire" | "frost_fire" | "pillar"
	X, Y       float64
	RadiusM    float64
	TTL        float64
	TickAccum  float64
	DmgPerTick int
}

// stepGroundHazardsLocked ticks persistent Boss ground hazards and emits lightweight SlashFX visuals.
func (w *SimWorld) stepGroundHazardsLocked(z *MapZone) {
	if z == nil || len(z.Hazards) == 0 {
		return
	}
	keep := z.Hazards[:0]
	for _, hz := range z.Hazards {
		hz.TTL -= Dt
		if hz.TTL <= 0 {
			continue
		}
		hz.TickAccum += Dt
		if hz.TickAccum >= 0.50 {
			hz.TickAccum = 0
			owner := w.actors[hz.OwnerID]
			r2 := hz.RadiusM * hz.RadiusM
			var buf [24]uint64
			for _, cid := range z.Grid.QueryRadiusInto(hz.X, hz.Y, hz.RadiusM+0.6, buf[:0]) {
				if cid == hz.OwnerID {
					continue
				}
				t := w.actors[cid]
				if t == nil || !t.Alive || t.MapID != z.Meta.ID || isActorPhasedOrGhost(t) || areCombatAllies(owner, t) {
					continue
				}
				if TorusDistSq(hz.X, hz.Y, t.X, t.Y, MapSize) > r2 {
					continue
				}
				dmg := maxInt(1, hz.DmgPerTick)
				t.HP = maxInt(0, t.HP-dmg)
				t.LastDamagedAgo = 0
				if hz.Kind == "frost_fire" {
					t.SlowLeft = math.Max(t.SlowLeft, 0.8)
				}
				z.Floats = append(z.Floats, CombatFloat{
					ID: w.allocID(), X: t.X, Y: t.Y - 0.55,
					Text: fmt.Sprintf("-%d", dmg), Color: "elem", TTL: 0.7,
				})
				if t.HP <= 0 {
					w.resolveActorFatalLocked(ActorFatalRequest{
						Target:    t,
						Killer:    owner,
						Cause:     "combat",
						DeathCode: "death29",
						NewsBody:  fmt.Sprintf("【区域灾厄】「%s」被残留的危险区域烧灼击倒！", t.Name),
						GrantKill: owner != nil,
					})
				}
			}
			// Re-emit crisp hazard ground ring into existing Slashes snapshot channel (zero new DTO).
			slashKind := "hazard_fire"
			col := "#f97316"
			switch hz.Kind {
			case "frost_fire":
				slashKind = "hazard_frost_fire"
				col = "#38bdf8"
			case "pillar":
				slashKind = "hazard_pillar"
				col = "#facc15"
			}
			z.Slashes = append(z.Slashes, SlashFX{
				ID: w.allocID(), OwnerID: hz.OwnerID, Kind: slashKind,
				Color: col, X: hz.X, Y: hz.Y, RadiusM: hz.RadiusM, TTL: 0.55,
			})
		}
		keep = append(keep, hz)
	}
	z.Hazards = keep
}

// stepBossSequenceLocked drives data-driven BossPhase transitions and telegraphed sequence attacks.
// Returns true while actively winding up a telegraphed move (pausing generic auto-attacks).
func (w *SimWorld) stepBossSequenceLocked(z *MapZone, b, target *Actor, prof *CompiledAIProfile, stepDt float64) bool {
	if z == nil || b == nil || b.NPC == nil || prof == nil || len(prof.Sequences) == 0 {
		return false
	}
	if b.NPC.CustomVars == nil {
		b.NPC.CustomVars = make(map[string]any)
	}
	cv := b.NPC.CustomVars

	// Phase 1 -> Phase 2 at <= 50% HP.
	if b.NPC.BossPhase < 2 && b.MaxHP > 0 && b.HP*2 <= b.MaxHP {
		b.NPC.BossPhase = 2
		z.Floats = append(z.Floats, CombatFloat{
			ID: w.allocID(), X: b.X, Y: b.Y - 0.9, Text: "阶段切换!", Color: "crit", TTL: 1.4,
		})
	}
	phase := b.NPC.BossPhase
	if phase < 1 {
		phase = 1
	}

	// Decrement per-sequence cooldowns.
	for i := range prof.Sequences {
		ck := "seqcd_" + prof.Sequences[i].ID
		if v, ok := cv[ck].(float64); ok && v > 0 {
			v -= stepDt
			if v < 0 {
				v = 0
			}
			cv[ck] = v
		}
	}

	// Continue active windup -> fire on zero.
	if activeID, _ := cv["seqActiveID"].(string); activeID != "" {
		windLeft, _ := cv["seqWindLeft"].(float64)
		windLeft -= stepDt
		cv["seqWindLeft"] = windLeft
		if windLeft > 0 {
			return true
		}
		var activeDef *config.AISequenceDef
		for i := range prof.Sequences {
			if prof.Sequences[i].ID == activeID {
				activeDef = &prof.Sequences[i]
				break
			}
		}
		tx, _ := cv["seqTargetX"].(float64)
		ty, _ := cv["seqTargetY"].(float64)
		yaw, _ := cv["seqYaw"].(float64)
		delete(cv, "seqActiveID")
		delete(cv, "seqWindLeft")
		if activeDef != nil {
			w.executeBossSequenceLocked(z, b, *activeDef, tx, ty, yaw)
		}
		return true
	}

	if target == nil || !target.Alive || target.MapID != b.MapID {
		return false
	}
	dx := WrapDelta(target.X-b.X, MapSize)
	dy := WrapDelta(target.Y-b.Y, MapSize)
	dist := math.Hypot(dx, dy)
	yaw := math.Atan2(dy, dx)

	for i := range prof.Sequences {
		sq := prof.Sequences[i]
		if sq.MinPhase > phase {
			continue
		}
		if ck := "seqcd_" + sq.ID; func() bool { v, _ := cv[ck].(float64); return v > 0 }() {
			continue
		}
		if sq.RangeMinM > 0 && dist < sq.RangeMinM {
			continue
		}
		if sq.RangeMaxM > 0 && dist > sq.RangeMaxM {
			continue
		}
		cd := sq.CooldownSec
		if cd <= 0 {
			cd = 6.0
		}
		cv["seqcd_"+sq.ID] = cd
		wind := sq.WindupSec
		if wind <= 0 {
			wind = 0.01
		}
		cv["seqActiveID"] = sq.ID
		cv["seqWindLeft"] = wind
		cv["seqTargetX"] = target.X
		cv["seqTargetY"] = target.Y
		cv["seqYaw"] = yaw

		// Emit clear ground telegraph via existing Slashes channel (vision-culled automatically).
		if wind > 0.05 {
			w.emitBossTelegraphLocked(z, b, target, sq, target.X, target.Y, yaw, wind)
		} else {
			delete(cv, "seqActiveID")
			delete(cv, "seqWindLeft")
			w.executeBossSequenceLocked(z, b, sq, target.X, target.Y, yaw)
		}
		return true
	}
	return false
}

func (w *SimWorld) emitBossTelegraphLocked(z *MapZone, b, target *Actor, sq config.AISequenceDef, tx, ty, yaw, wind float64) {
	switch sq.Kind {
	case "telegraph_circle", "lobbed_volley", "pillar_aoe":
		r := sq.RadiusM
		if r <= 0 {
			r = 3.0
		}
		z.Slashes = append(z.Slashes, SlashFX{
			ID: w.allocID(), OwnerID: b.ID, Kind: "telegraph_circle",
			Color: "#ef4444", X: tx, Y: ty, RadiusM: r, TTL: wind,
		})
	case "telegraph_sector", "barrage_fan":
		r := sq.RadiusM
		if r <= 0 {
			r = 10.0
		}
		arc := sq.ArcDeg
		if arc <= 0 {
			arc = 44.0
		}
		z.Slashes = append(z.Slashes, SlashFX{
			ID: w.allocID(), OwnerID: b.ID, Kind: "telegraph_sector",
			Color: "#f97316", X: b.X, Y: b.Y, Yaw: yaw, RadiusM: r, ArcDeg: arc, TTL: wind,
		})
	case "telegraph_laser":
		r := sq.RadiusM
		if r <= 0 {
			r = 18.0
		}
		kind := "telegraph_laser"
		col := "#ef4444"
		if sq.WarnKanji {
			kind = "telegraph_laser_crit"
			col = "#c084fc"
			if target != nil {
				z.Slashes = append(z.Slashes, SlashFX{
					ID: w.allocID(), OwnerID: b.ID, Kind: "warn_kanji",
					Color: "#ef4444", X: target.X, Y: target.Y - 1.2, RadiusM: 0.7, TTL: wind,
				})
			}
		}
		width := sq.WidthM
		if width <= 0 {
			width = 0.25
		}
		z.Slashes = append(z.Slashes, SlashFX{
			ID: w.allocID(), OwnerID: b.ID, Kind: kind,
			Color: col, X: b.X, Y: b.Y, Yaw: yaw, RadiusM: r, WidthM: width, TTL: wind,
		})
	case "dash_strike":
		r := sq.RadiusM
		if r <= 0 {
			r = 7.5
		}
		z.Slashes = append(z.Slashes, SlashFX{
			ID: w.allocID(), OwnerID: b.ID, Kind: "telegraph_laser",
			Color: "#fbbf24", X: b.X, Y: b.Y, Yaw: yaw, RadiusM: r, WidthM: 0.9, TTL: wind,
		})
	}
}

func (w *SimWorld) executeBossSequenceLocked(z *MapZone, b *Actor, sq config.AISequenceDef, tx, ty, yaw float64) {
	profWG := w.gd.Weapons.Profiles["WG"]
	dmgMult := sq.DmgMult
	if dmgMult <= 0 {
		dmgMult = 1.0
	}
	count := sq.Count
	if count <= 0 {
		count = 1
	}

	switch sq.Kind {
	case "barrage_fan":
		arcRad := (sq.ArcDeg * math.Pi) / 180.0
		if arcRad <= 0 {
			arcRad = 0.64
		}
		for i := 0; i < count; i++ {
			off := 0.0
			if count > 1 {
				off = -arcRad*0.5 + arcRad*(float64(i)/float64(count-1))
			}
			w.spawnProjectile(z, b, "bullet", yaw+off, profWG.ProjectileMps*0.58, 16.0, "WG", 0.55*dmgMult, 0, 0, "", 0)
		}
		z.SoundPings = append(z.SoundPings, SoundPing{ID: w.allocID(), Kind: "gunshot", X: b.X, Y: b.Y, TTL: 1.8})
	case "telegraph_laser":
		spd := profWG.ProjectileMps * 1.45
		if spd < 26 {
			spd = 26
		}
		maxR := sq.RadiusM
		if maxR <= 0 {
			maxR = 18.0
		}
		w.spawnProjectile(z, b, "bullet", yaw, spd, maxR, "WG", 0.95*dmgMult, 0, 0, "", 0)
		z.SoundPings = append(z.SoundPings, SoundPing{ID: w.allocID(), Kind: "gunshot", X: b.X, Y: b.Y, TTL: 2.0})
	case "telegraph_circle", "lobbed_volley", "pillar_aoe":
		r := sq.RadiusM
		if r <= 0 {
			r = 3.0
		}
		spots := make([][2]float64, 0, count)
		spots = append(spots, [2]float64{tx, ty})
		for i := 1; i < count; i++ {
			ang := (float64(i) / float64(count)) * math.Pi * 2
			spots = append(spots, [2]float64{
				WrapCoord(tx+math.Cos(ang)*(r*0.9), MapSize),
				WrapCoord(ty+math.Sin(ang)*(r*0.9), MapSize),
			})
		}
		for _, pt := range spots {
			fxKind := "explosion"
			fxCol := "#f97316"
			if sq.Kind == "pillar_aoe" {
				fxKind = "hazard_pillar"
				fxCol = "#facc15"
			}
			z.Slashes = append(z.Slashes, SlashFX{
				ID: w.allocID(), OwnerID: b.ID, Kind: fxKind,
				Color: fxCol, X: pt[0], Y: pt[1], RadiusM: r, TTL: 0.45,
			})
			var buf [24]uint64
			for _, cid := range z.Grid.QueryRadiusInto(pt[0], pt[1], r+0.6, buf[:0]) {
				if cid == b.ID {
					continue
				}
				t := w.actors[cid]
				if t == nil || !t.Alive || t.MapID != z.Meta.ID || isActorPhasedOrGhost(t) || areCombatAllies(b, t) {
					continue
				}
				if TorusDistSq(pt[0], pt[1], t.X, t.Y, MapSize) <= r*r {
					w.ResolveCombatHit(b, t, CombatOpts{WeaponKey: "WD", DmgMult: dmgMult, SourceLabel: sq.ID})
				}
			}
			if sq.HazardKind != "" && sq.HazardSec > 0 {
				z.Hazards = append(z.Hazards, GroundHazard{
					ID: w.allocID(), OwnerID: b.ID, Kind: sq.HazardKind,
					X: pt[0], Y: pt[1], RadiusM: r, TTL: sq.HazardSec, DmgPerTick: maxInt(8, int(math.Round(18*dmgMult))),
				})
			}
		}
		z.SoundPings = append(z.SoundPings, SoundPing{ID: w.allocID(), Kind: "explosion", X: tx, Y: ty, TTL: 2.0})
	case "dash_strike":
		dashDist := sq.RadiusM
		if dashDist <= 0 {
			dashDist = 6.5
		}
		dur := 0.22
		b.DashLeft = dur
		b.DashVX = math.Cos(yaw) * (dashDist / dur)
		b.DashVY = math.Sin(yaw) * (dashDist / dur)
		b.ActiveSwings = append(b.ActiveSwings, ActiveMeleeSweep{
			ID: w.allocID(), Kind: "WK", Shape: "sector", Yaw: yaw,
			RangeM: 2.8, ArcDeg: 130, TTL: dur + 0.08,
			Opts:   CombatOpts{WeaponKey: "WK", DmgMult: dmgMult, SourceLabel: sq.ID},
			HitIDs: make(map[uint64]bool),
		})
	case "telegraph_sector":
		r := sq.RadiusM
		if r <= 0 {
			r = 4.0
		}
		arc := sq.ArcDeg
		if arc <= 0 {
			arc = 140
		}
		b.ActiveSwings = append(b.ActiveSwings, ActiveMeleeSweep{
			ID: w.allocID(), Kind: "WK", Shape: "sector", Yaw: yaw,
			RangeM: r, ArcDeg: arc, TTL: 0.20,
			Opts:   CombatOpts{WeaponKey: "WK", DmgMult: dmgMult, SourceLabel: sq.ID},
			HitIDs: make(map[uint64]bool),
		})
	}
}
