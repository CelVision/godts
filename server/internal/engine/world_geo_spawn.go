package engine

import (
	"math"
	"strings"
)

func (w *SimWorld) applyDamage(att, target *Actor, rawDmg, trueDmg int, src, ailment string) {
	w.ResolveCombatHit(att, target, CombatOpts{
		WeaponKey:   w.equippedWeaponKey(att),
		DmgMult:     1.0,
		TrueDmg:     trueDmg,
		ExtraEx:     ailment,
		SourceLabel: src,
	})
}

func (w *SimWorld) effectiveAtt(a *Actor) int {
	att := a.BaseAtt
	if wep := a.Equipment["weapon"]; wep != nil {
		att += wep.Effect / 6
	}
	if strings.Contains(a.Injuries, "a") {
		att = int(float64(att) * 0.8)
	}
	att = int(math.Round(float64(att) * WeatherAttackFactor(w.gd, w.Match.WeatherID)))
	if att < 1 {
		att = 1
	}
	return att
}

func (w *SimWorld) effectiveDef(a *Actor) int {
	def := a.BaseDef + calcClub1WeaponDef(a)
	for _, slot := range []string{"body", "head", "arm", "foot", "accessory"} {
		if eq := a.Equipment[slot]; eq != nil {
			def += eq.Effect / 8
		}
	}
	if strings.Contains(a.Injuries, "b") {
		def = int(float64(def) * 0.8)
	}
	def = int(math.Round(float64(def) * WeatherDefendFactor(w.gd, w.Match.WeatherID)))
	if def < 0 {
		def = 0
	}
	return def
}

func (w *SimWorld) moveActorWithSlide(z *MapZone, a *Actor, dx, dy float64) {
	if dx == 0 && dy == 0 {
		return
	}
	r := a.RadiusM
	if r <= 0 {
		r = ActorRadius
	}
	nx := WrapCoord(a.X+dx, MapSize)
	if !circleHitsAnyObstacle(z, nx, a.Y, r) {
		a.X = nx
	}
	ny := WrapCoord(a.Y+dy, MapSize)
	if !circleHitsAnyObstacle(z, a.X, ny, r) {
		a.Y = ny
	}
}

func (w *SimWorld) findSafeSpawn(z *MapZone) (float64, float64) {
	if z == nil {
		return MapCenter, MapCenter
	}
	isTrapClear := func(x, y float64) bool {
		for _, tr := range z.Traps {
			if TorusDistSq(x, y, tr.X, tr.Y, MapSize) < 2.5*2.5 {
				return false
			}
		}
		return true
	}
	minActorD2 := func(x, y float64) float64 {
		minD2 := math.MaxFloat64
		for _, a := range w.actors {
			if !a.Alive || a.MapID != z.Meta.ID {
				continue
			}
			if d2 := TorusDistSq(x, y, a.X, a.Y, MapSize); d2 < minD2 {
				minD2 = d2
			}
		}
		return minD2
	}

	candidates := [][2]float64{{45, 45}, {16, 45}, {74, 45}, {45, 16}, {45, 74}, {12, 12}, {78, 78}}
	for _, pt := range candidates {
		if minActorD2(pt[0], pt[1]) >= 12.0*12.0 && !circleHitsAnyObstacle(z, pt[0], pt[1], ActorRadius+0.2) && isTrapClear(pt[0], pt[1]) {
			return pt[0], pt[1]
		}
	}

	bestX, bestY := MapCenter, MapCenter
	bestMinD2 := -1.0
	for attempt := 0; attempt < 36; attempt++ {
		x := 6.0 + w.rng.Float64()*(MapSize-12.0)
		y := 6.0 + w.rng.Float64()*(MapSize-12.0)
		if circleHitsAnyObstacle(z, x, y, ActorRadius+0.3) || !isTrapClear(x, y) {
			continue
		}
		d2 := minActorD2(x, y)
		if d2 >= 12.0*12.0 {
			return x, y
		}
		if d2 > bestMinD2 {
			bestMinD2 = d2
			bestX, bestY = x, y
		}
	}
	if bestMinD2 >= 0 {
		return bestX, bestY
	}
	return MapCenter, MapCenter
}

// findSafeTeleportSpawn selects an obstacle-free, trap-free arrival spot on target map that keeps maximal
// separation from existing NPCs and rival players, preventing fixed-center teleport camping.
func (w *SimWorld) findSafeTeleportSpawn(z *MapZone) (float64, float64) {
	if z == nil {
		return MapCenter, MapCenter
	}
	isClear := func(x, y float64) bool {
		if circleHitsAnyObstacle(z, x, y, ActorRadius+0.4) {
			return false
		}
		for _, tr := range z.Traps {
			if TorusDistSq(x, y, tr.X, tr.Y, MapSize) < 3.0*3.0 {
				return false
			}
		}
		return true
	}
	minHostileD2 := func(x, y float64) float64 {
		minD2 := math.MaxFloat64
		for _, a := range w.actors {
			if !a.Alive || a.MapID != z.Meta.ID {
				continue
			}
			if d2 := TorusDistSq(x, y, a.X, a.Y, MapSize); d2 < minD2 {
				minD2 = d2
			}
		}
		return minD2
	}

	bestX, bestY := MapCenter, MapCenter
	bestMinD2 := -1.0
	for attempt := 0; attempt < 64; attempt++ {
		x := 7.0 + w.rng.Float64()*(MapSize-14.0)
		y := 7.0 + w.rng.Float64()*(MapSize-14.0)
		if !isClear(x, y) {
			continue
		}
		d2 := minHostileD2(x, y)
		if d2 >= 18.5*18.5 {
			return x, y
		}
		if d2 > bestMinD2 {
			bestMinD2 = d2
			bestX, bestY = x, y
		}
	}
	if bestMinD2 >= 0 {
		return bestX, bestY
	}
	return w.findSafeSpawn(z)
}

func circleHitsAnyObstacle(z *MapZone, cx, cy, r float64) bool {
	for _, ob := range z.Obstacles {
		ox := ob.X + ob.W*0.5
		oy := ob.Y + ob.H*0.5
		rx := ox + WrapDelta(cx-ox, MapSize)
		ry := oy + WrapDelta(cy-oy, MapSize)
		closestX := math.Max(ob.X, math.Min(rx, ob.X+ob.W))
		closestY := math.Max(ob.Y, math.Min(ry, ob.Y+ob.H))
		dx := rx - closestX
		dy := ry - closestY
		if dx*dx+dy*dy < r*r {
			return true
		}
	}
	return false
}

func pointInsideObstacle(z *MapZone, px, py float64) bool {
	for _, ob := range z.Obstacles {
		if px >= ob.X && px <= ob.X+ob.W && py >= ob.Y && py <= ob.Y+ob.H {
			return true
		}
	}
	return false
}

func (w *SimWorld) decayFX(z *MapZone) {
	keepSlashes := z.Slashes[:0]
	for i := range z.Slashes {
		s := &z.Slashes[i]
		if owner := w.actors[s.OwnerID]; owner != nil && owner.Alive && owner.MapID == z.Meta.ID && !isStaticSlashKind(s.Kind) {
			s.X = owner.X
			s.Y = owner.Y
			if s.Kind == "deflect" {
				s.Yaw = owner.AimYaw
			}
		}
		s.TTL -= Dt
		if s.TTL > 0 {
			keepSlashes = append(keepSlashes, *s)
		}
	}
	z.Slashes = keepSlashes

	keepSmokes := z.Smokes[:0]
	for i := range z.Smokes {
		z.Smokes[i].TTL -= Dt
		if z.Smokes[i].TTL > 0 {
			keepSmokes = append(keepSmokes, z.Smokes[i])
		}
	}
	z.Smokes = keepSmokes

	keepPings := z.SoundPings[:0]
	for i := range z.SoundPings {
		z.SoundPings[i].TTL -= Dt
		if z.SoundPings[i].TTL > 0 {
			keepPings = append(keepPings, z.SoundPings[i])
		}
	}
	z.SoundPings = keepPings

	keepFloats := z.Floats[:0]
	for i := range z.Floats {
		z.Floats[i].TTL -= Dt
		if z.Floats[i].TTL > 0 {
			keepFloats = append(keepFloats, z.Floats[i])
		}
	}
	z.Floats = keepFloats

	for cid, cp := range z.Corpses {
		cp.TTL -= Dt
		if cp.TTL <= 0 || (cp.Money <= 0 && len(cp.Items) == 0) {
			delete(z.Corpses, cid)
		}
	}
}

// BuildSnapshotFor produces an AOI-filtered 30Hz snapshot with zero numeric leaks for enemies.
