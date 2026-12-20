package engine

import (
	"fmt"
	"math"

	"dts2d/internal/config"
)

const (
	OrbTierXP           = "xp_orb"
	OrbTierGold         = "gold_orb"
	OrbMagnetRadiusM    = 4.5
	OrbPullSpeedMps     = 11.0
	OrbCollectRadiusM   = 0.95
	WaveKillNoiseThresh = 4
	WaveKillWindowSec   = 12.0
	WaveMinionDefaultHP = 120
)

// TriggerMobWaveLocked spawns a controlled survivor-style wave of low-HP T90 minions around (originX, originY)
// and emits a high-decibel SoundPing ("horde_noise") to draw PvPvE contest. Ready for Phase 3B (#26) alarm consoles.
func (w *SimWorld) TriggerMobWaveLocked(mapID, count int, originX, originY float64) int {
	z := w.zones[mapID]
	if z == nil || count <= 0 {
		return 0
	}
	defs := w.npcDefsByType(90)
	if len(defs) == 0 {
		return 0
	}
	if count > 24 {
		count = 24
	}
	spawned := 0
	for i := 0; i < count; i++ {
		def := defs[i%len(defs)]
		ang := (float64(i) / float64(count)) * math.Pi * 2
		dist := 3.5 + float64(i%3)*1.8
		sx := WrapCoord(originX+math.Cos(ang)*dist, MapSize)
		sy := WrapCoord(originY+math.Sin(ang)*dist, MapSize)
		if circleHitsAnyObstacle(z, sx, sy, 0.55) {
			sx, sy = w.FindOpenActorSpawn(z)
		}
		mob := w.spawnNpcFromDef(mapID, def, sx, sy)
		if mob == nil {
			continue
		}
		mob.MaxHP = WaveMinionDefaultHP
		mob.HP = WaveMinionDefaultHP
		if mob.NPC != nil {
			if mob.NPC.CustomVars == nil {
				mob.NPC.CustomVars = make(map[string]any)
			}
			mob.NPC.CustomVars["isWaveMob"] = true
			mob.NPC.Disposition = DispositionAggressive
		}
		spawned++
	}
	if spawned > 0 {
		z.SoundPings = append(z.SoundPings, SoundPing{
			ID: w.allocID(), Kind: "horde_noise", X: originX, Y: originY, TTL: 4.0,
		})
	}
	return spawned
}

// dropMagneticOrbsLocked spawns reusable GroundItem XP/gold orbs onto z.Items + z.ItemGrid.
func (w *SimWorld) dropMagneticOrbsLocked(target, killer *Actor) {
	if target == nil || !target.IsBot || target.Tier != "minion" || killer == nil || killer.IsBot {
		return
	}
	z := w.zones[target.MapID]
	if z == nil {
		return
	}
	expAmt := maxInt(5, calcLegacyKillExp(killer.Level, target.Level))
	goldAmt := maxInt(30, target.Money/4)
	w.addGroundItemLocked(z, &GroundItem{
		ID:   w.allocID(),
		Item: config.ItemSpec{Name: "经验光球", Kind: "ORB_XP", Effect: expAmt, Stack: 1},
		X:    WrapCoord(target.X-0.35, MapSize),
		Y:    target.Y,
		Tier: OrbTierXP,
	})
	w.addGroundItemLocked(z, &GroundItem{
		ID:   w.allocID(),
		Item: config.ItemSpec{Name: "金币", Kind: "ORB_GOLD", Effect: goldAmt, Stack: 1},
		X:    WrapCoord(target.X+0.35, MapSize),
		Y:    target.Y,
		Tier: OrbTierGold,
	})
	if killer.Player != nil {
		if killer.Player.WaveKillDecayLeft > 0 {
			killer.Player.WaveKillStreak++
		} else {
			killer.Player.WaveKillStreak = 1
		}
		killer.Player.WaveKillDecayLeft = WaveKillWindowSec
		if killer.Player.WaveKillStreak >= WaveKillNoiseThresh {
			z.SoundPings = append(z.SoundPings, SoundPing{
				ID: w.allocID(), Kind: "horde_noise", X: killer.X, Y: killer.Y, TTL: 3.5,
			})
		}
	}
}

func isWaveMobActor(a *Actor) bool {
	if a == nil || a.NPC == nil || a.NPC.CustomVars == nil {
		return false
	}
	v, ok := a.NPC.CustomVars["isWaveMob"].(bool)
	return ok && v
}

// stepMagneticOrbsLocked pulls nearby xp_orb/gold_orb items toward human players in active zones and auto-absorbs them.
func (w *SimWorld) stepMagneticOrbsLocked(z *MapZone) {
	if z == nil || len(z.Items) == 0 {
		return
	}
	var moved []uint64
	var collected []uint64
	var buf [16]uint64
	for gid, gi := range z.Items {
		if gi == nil || (gi.Tier != OrbTierXP && gi.Tier != OrbTierGold) {
			continue
		}
		var nearest *Actor
		bestD2 := OrbMagnetRadiusM * OrbMagnetRadiusM
		for _, cid := range z.Grid.QueryRadiusInto(gi.X, gi.Y, OrbMagnetRadiusM, buf[:0]) {
			a := w.actors[cid]
			if a == nil || a.IsBot || !a.Alive || a.MapID != z.Meta.ID {
				continue
			}
			if d2 := TorusDistSq(gi.X, gi.Y, a.X, a.Y, MapSize); d2 < bestD2 {
				bestD2 = d2
				nearest = a
			}
		}
		if nearest == nil {
			continue
		}
		dist := math.Sqrt(bestD2)
		if dist <= OrbCollectRadiusM {
			if gi.Tier == OrbTierXP {
				nearest.Exp += gi.Item.Effect
				w.checkLevelUpLocked(nearest)
				z.Floats = append(z.Floats, CombatFloat{
					ID: w.allocID(), X: nearest.X, Y: nearest.Y - 0.65,
					Text: fmt.Sprintf("+%d EXP", gi.Item.Effect), Color: "shield", TTL: 0.75,
				})
			} else {
				nearest.Money += gi.Item.Effect
				z.Floats = append(z.Floats, CombatFloat{
					ID: w.allocID(), X: nearest.X, Y: nearest.Y - 0.65,
					Text: fmt.Sprintf("+￥%d", gi.Item.Effect), Color: "crit", TTL: 0.75,
				})
			}
			collected = append(collected, gid)
			continue
		}
		step := math.Min(dist, OrbPullSpeedMps*Dt)
		dx := WrapDelta(nearest.X-gi.X, MapSize)
		dy := WrapDelta(nearest.Y-gi.Y, MapSize)
		gi.X = WrapCoord(gi.X+(dx/dist)*step, MapSize)
		gi.Y = WrapCoord(gi.Y+(dy/dist)*step, MapSize)
		moved = append(moved, gid)
	}
	for _, gid := range collected {
		w.removeGroundItemLocked(z, gid)
	}
	if len(moved) > 0 {
		z.ItemGrid.Clear()
		for _, gi := range z.Items {
			z.ItemGrid.Insert(gi.ID, gi.X, gi.Y)
		}
	}
}
